package vault

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func captureRun(input string, args []string) (string, error) {
	oldIn, oldOut := os.Stdin, os.Stdout
	rIn, wIn, err := os.Pipe()
	if err != nil {
		return "", err
	}
	if _, err := io.WriteString(wIn, input); err != nil {
		_ = wIn.Close()
		_ = rIn.Close()
		return "", err
	}
	_ = wIn.Close()
	rOut, wOut, err := os.Pipe()
	if err != nil {
		_ = rIn.Close()
		return "", err
	}
	os.Stdin = rIn
	os.Stdout = wOut
	runErr := Run(args)
	_ = wOut.Close()
	os.Stdout = oldOut
	os.Stdin = oldIn
	out, _ := io.ReadAll(rOut)
	_ = rOut.Close()
	_ = rIn.Close()
	return string(out), runErr
}

var testBash, testCat, testTail string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root       string
	bin        string
	home       string
	runtime    string
	store      string
	gpgLog     string
	opensslLog string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		var err error
		if testBash, err = exec.LookPath("bash"); err != nil {
			t.Fatalf("bash required for vault tests: %v", err)
		}
		if testCat, err = exec.LookPath("cat"); err != nil {
			t.Fatalf("cat required for vault tests: %v", err)
		}
		if testTail, err = exec.LookPath("tail"); err != nil {
			t.Fatalf("tail required for vault tests: %v", err)
		}
	}
	root := t.TempDir()
	env := &testEnv{
		root:       root,
		bin:        filepath.Join(root, "bin"),
		home:       filepath.Join(root, "home"),
		runtime:    filepath.Join(root, "run"),
		gpgLog:     filepath.Join(root, "gpg.log"),
		opensslLog: filepath.Join(root, "openssl.log"),
	}
	env.store = filepath.Join(env.home, ".local/share/panacea/vault.enc")
	for _, d := range []string{env.bin, env.home, env.runtime} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_RUNTIME_DIR", env.runtime)
	t.Setenv("FAKE_GPG_LOG", env.gpgLog)
	t.Setenv("FAKE_OPENSSL_LOG", env.opensslLog)
	t.Setenv("FAKE_GPG_FAIL", "0")
	t.Setenv("FAKE_GPG_SAVE_FAIL", "0")
	t.Setenv("FAKE_OPENSSL_FAIL", "0")
	writeTool(t, env.bin, "gpg", `
pwfile=""; out=""; decrypt=0; symmetric=0
args=("$@")
for ((i=0; i<${#args[@]}; i++)); do
  case "${args[i]}" in
    --passphrase-file) pwfile="${args[i+1]}" ;;
    --output) out="${args[i+1]}" ;;
    --decrypt) decrypt=1 ;;
    --symmetric) symmetric=1 ;;
  esac
done
printf '%s\n' "$*" >> "$FAKE_GPG_LOG"
pw=""
if [ -n "$pwfile" ]; then IFS= read -r pw < "$pwfile" || true; fi
if [ "$symmetric" = 1 ]; then
  [ "$FAKE_GPG_SAVE_FAIL" = "1" ] && exit 1
  printf 'GPG %s\n' "$pw" > "$out"
  `+testCat+` >> "$out"
  exit 0
fi
if [ "$decrypt" = 1 ]; then
  [ "$FAKE_GPG_FAIL" = "1" ] && exit 2
  store="${args[-1]}"
  IFS= read -r header < "$store" || true
  case "$header" in
    "GPG "*) body_pw="${header#GPG }" ;;
    *) exit 2 ;;
  esac
  if [ "$body_pw" != "$pw" ]; then exit 2; fi
  `+testTail+` -n +2 "$store"
  exit 0
fi
exit 2
`)
	writeTool(t, env.bin, "openssl", `
infile=""; passarg=""
args=("$@")
for ((i=0; i<${#args[@]}; i++)); do
  case "${args[i]}" in
    -in) infile="${args[i+1]}" ;;
    -pass) passarg="${args[i+1]}" ;;
  esac
done
printf '%s\n' "$*" >> "$FAKE_OPENSSL_LOG"
[ "$FAKE_OPENSSL_FAIL" = "1" ] && exit 1
pwfile="${passarg#file:}"
pw=""
IFS= read -r pw < "$pwfile" || true
IFS= read -r header < "$infile" || true
case "$header" in
  "OPENSSL "*) body_pw="${header#OPENSSL }" ;;
  *) exit 1 ;;
esac
if [ "$body_pw" != "$pw" ]; then exit 1; fi
`+testTail+` -n +2 "$infile"
`)
	return env
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func exitCode(err error) int {
	if ec, ok := err.(interface{ ExitCode() int }); ok {
		return ec.ExitCode()
	}
	return -1
}

func TestSaveLoadAndWipe(t *testing.T) {
	env := newTestEnv(t)
	out, err := captureRun("pw\n[{\"id\":\"1\",\"label\":\"x\"}]\n\n\n", []string{"save"})
	if err != nil || out != "" {
		t.Fatalf("save = %q err=%v", out, err)
	}
	fi, err := os.Stat(env.store)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0600 {
		t.Fatalf("store mode = %o", fi.Mode().Perm())
	}
	dirInfo, err := os.Stat(filepath.Dir(env.store))
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0700 {
		t.Fatalf("vault dir mode = %o", dirInfo.Mode().Perm())
	}
	if got := readFile(env.store); got != "GPG pw\n[{\"id\":\"1\",\"label\":\"x\"}]" {
		t.Fatalf("stored body = %q", got)
	}
	gpgLog := readFile(env.gpgLog)
	for _, want := range []string{
		"--batch", "--no-tty", "--quiet", "--yes", "--pinentry-mode loopback",
		"--passphrase-file", "--symmetric", "--cipher-algo AES256",
		"--s2k-digest-algo SHA512", "--s2k-count 65011712",
	} {
		if !strings.Contains(gpgLog, want) {
			t.Fatalf("gpg args missing %q: %s", want, gpgLog)
		}
	}
	leftovers, _ := filepath.Glob(filepath.Join(env.runtime, "nixriot", "vault-*.pw"))
	if len(leftovers) != 0 {
		t.Fatalf("password temp files left: %v", leftovers)
	}

	out, err = captureRun("pw\n", []string{"load"})
	if err != nil || out != `[{"id":"1","label":"x"}]` {
		t.Fatalf("load = %q err=%v", out, err)
	}

	out, err = captureRun("wrong\n", []string{"load"})
	if err == nil || exitCode(err) != 2 || out != "" {
		t.Fatalf("wrong password load = %q err=%v code=%d", out, err, exitCode(err))
	}

	if _, err := captureRun("", []string{"wipe"}); err != nil {
		t.Fatalf("wipe: %v", err)
	}
	if _, err := os.Stat(env.store); !os.IsNotExist(err) {
		t.Fatalf("store still exists: %v", err)
	}
	if _, err := captureRun("", []string{"wipe"}); err != nil {
		t.Fatalf("wipe missing: %v", err)
	}
}

func TestEmptyStoreAndLegacyOpenSSL(t *testing.T) {
	env := newTestEnv(t)
	out, err := captureRun("pw\n", []string{"load"})
	if err != nil || out != "[]\n" {
		t.Fatalf("empty load = %q err=%v", out, err)
	}
	if readFile(env.gpgLog) != "" || readFile(env.opensslLog) != "" {
		t.Fatal("empty store ran crypto tools")
	}

	if err := os.WriteFile(env.store, []byte("OPENSSL pw\n[{\"id\":\"old\"}]"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun("pw\n", []string{"load"})
	if err != nil || out != `[{"id":"old"}]` {
		t.Fatalf("legacy load = %q err=%v", out, err)
	}
	opensslLog := readFile(env.opensslLog)
	for _, want := range []string{"enc -d -aes-256-cbc -pbkdf2 -iter 240000", "-pass file:"} {
		if !strings.Contains(opensslLog, want) {
			t.Fatalf("openssl args missing %q: %s", want, opensslLog)
		}
	}

	if err := os.WriteFile(env.store, []byte("OPENSSL other\n[{\"id\":\"old\"}]"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun("pw\n", []string{"load"})
	if err == nil || exitCode(err) != 2 || out != "" {
		t.Fatalf("legacy wrong password = %q err=%v", out, err)
	}
}

func TestInvalidJSONAndSaveFailure(t *testing.T) {
	env := newTestEnv(t)
	if err := os.MkdirAll(filepath.Dir(env.store), 0700); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		"{\"a\":1}",
		"null",
		"not json",
		"[] trailing",
		"",
	} {
		if err := os.WriteFile(env.store, []byte("GPG pw\n"+body), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := captureRun("pw\n", []string{"load"})
		if err == nil || exitCode(err) != 2 || out != "" {
			t.Fatalf("load %q = %q err=%v code=%d", body, out, err, exitCode(err))
		}
	}

	_ = os.Remove(env.store)
	for _, input := range []string{"pw\n{\"a\":1}", "pw\n\n", "pw\nnot json"} {
		out, err := captureRun(input, []string{"save"})
		if err == nil || exitCode(err) != 1 || out != "" {
			t.Fatalf("save %q = %q err=%v code=%d", input, out, err, exitCode(err))
		}
		if _, err := os.Stat(env.store); !os.IsNotExist(err) {
			t.Fatalf("invalid save created store")
		}
	}
	if _, err := os.Stat(env.store + ".new"); !os.IsNotExist(err) {
		t.Fatalf("invalid save left temp: %v", err)
	}

	t.Setenv("FAKE_GPG_SAVE_FAIL", "1")
	out, err := captureRun("pw\n[]", []string{"save"})
	if err == nil || exitCode(err) != 1 || out != "" {
		t.Fatalf("gpg save failure = %q err=%v code=%d", out, err, exitCode(err))
	}
	if _, err := os.Stat(env.store + ".new"); !os.IsNotExist(err) {
		t.Fatalf("failed gpg left temp: %v", err)
	}
	leftovers, _ := filepath.Glob(filepath.Join(env.runtime, "nixriot", "vault-*.pw"))
	if len(leftovers) != 0 {
		t.Fatalf("password temp files left: %v", leftovers)
	}
}

func TestInputAndUsageErrors(t *testing.T) {
	env := newTestEnv(t)
	for _, args := range [][]string{nil, {"bogus"}} {
		out, err := captureRun("", args)
		if err == nil || exitCode(err) != 1 || out != "" {
			t.Fatalf("%v = %q err=%v code=%d", args, out, err, exitCode(err))
		}
	}
	for _, op := range []string{"load", "save"} {
		out, err := captureRun("pw", []string{op})
		if err == nil || exitCode(err) != 1 || out != "" {
			t.Fatalf("%s without newline = %q err=%v code=%d", op, out, err, exitCode(err))
		}
	}
	leftovers, _ := filepath.Glob(filepath.Join(env.runtime, "nixriot", "vault-*.pw"))
	if len(leftovers) != 0 {
		t.Fatalf("password temp files left: %v", leftovers)
	}
}
