package vault

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot vault load|save|wipe",
		code: 1,
	}
}

func Run(args []string) error {
	op := ""
	if len(args) > 0 {
		op = args[0]
	}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".local/share/panacea")
	_ = os.MkdirAll(dir, 0700)
	_ = os.Chmod(dir, 0700)
	store := filepath.Join(dir, "vault.enc")
	switch op {
	case "load":
		return load(store)
	case "save":
		return save(store)
	case "wipe":
		return wipe(store)
	default:
		return usageError()
	}
}

func readPassword(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(line, "\n"), nil
}

func passwordFile(pw string) (string, error) {
	dir := ""
	if runtime := os.Getenv("XDG_RUNTIME_DIR"); runtime != "" {
		dir = filepath.Join(runtime, "nixriot")
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
		_ = os.Chmod(dir, 0700)
	} else if fi, err := os.Stat("/dev/shm"); err == nil && fi.IsDir() {
		dir = "/dev/shm"
	} else {
		dir = os.TempDir()
	}
	f, err := os.CreateTemp(dir, "vault-*.pw")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if err := f.Chmod(0600); err != nil {
		_ = f.Close()
		_ = os.Remove(name)
		return "", err
	}
	if _, err := f.WriteString(pw); err != nil {
		_ = f.Close()
		_ = os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

func isArray(data []byte) bool {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return false
	}
	_, ok := v.([]any)
	return ok
}

func gpgDecrypt(store, pwfile string) ([]byte, error) {
	cmd := exec.Command("gpg", "--batch", "--no-tty", "--quiet", "--yes",
		"--pinentry-mode", "loopback", "--passphrase-file", pwfile,
		"--decrypt", store)
	return cmd.Output()
}

func opensslDecrypt(store, pwfile string) ([]byte, error) {
	cmd := exec.Command("openssl", "enc", "-d", "-aes-256-cbc", "-pbkdf2",
		"-iter", "240000", "-in", store, "-pass", "file:"+pwfile)
	return cmd.Output()
}

func load(store string) error {
	r := bufio.NewReader(os.Stdin)
	pw, err := readPassword(r)
	if err != nil {
		return &exitError{code: 1}
	}
	pwfile, err := passwordFile(pw)
	if err != nil {
		return &exitError{code: 1}
	}
	defer os.Remove(pwfile)

	fi, err := os.Stat(store)
	if err != nil || fi.Size() == 0 {
		fmt.Println("[]")
		return nil
	}
	out, err := gpgDecrypt(store, pwfile)
	if err != nil {
		out, err = opensslDecrypt(store, pwfile)
		if err != nil {
			return &exitError{code: 2}
		}
	}
	if !isArray(out) {
		return &exitError{code: 2}
	}
	_, _ = os.Stdout.Write(out)
	return nil
}

func save(store string) error {
	r := bufio.NewReader(os.Stdin)
	pw, err := readPassword(r)
	if err != nil {
		return &exitError{code: 1}
	}
	pwfile, err := passwordFile(pw)
	if err != nil {
		return &exitError{code: 1}
	}
	defer os.Remove(pwfile)

	rest, err := io.ReadAll(r)
	if err != nil {
		return &exitError{code: 1}
	}
	body := strings.TrimRight(string(rest), "\n")
	if !isArray([]byte(body)) {
		return &exitError{code: 1}
	}
	tmp := store + ".new"
	cmd := exec.Command("gpg", "--batch", "--no-tty", "--yes", "--quiet",
		"--pinentry-mode", "loopback", "--passphrase-file", pwfile,
		"--symmetric", "--cipher-algo", "AES256",
		"--s2k-digest-algo", "SHA512", "--s2k-count", "65011712",
		"--output", tmp)
	cmd.Stdin = strings.NewReader(body)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmp)
		return &exitError{code: 1}
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		_ = os.Remove(tmp)
		return &exitError{code: 1}
	}
	if err := os.Rename(tmp, store); err != nil {
		_ = os.Remove(tmp)
		return &exitError{code: 1}
	}
	return nil
}

func wipe(store string) error {
	if err := os.Remove(store); err != nil && !os.IsNotExist(err) {
		return &exitError{code: 1}
	}
	return nil
}
