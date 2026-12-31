package files

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func accessWritable(path string) bool {
	return syscall.Access(path, 2) == nil
}

func isBlockDevice(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeDevice != 0 && fi.Mode()&os.ModeCharDevice == 0
}

func cmdMkdir(args []string) error {
	d := arg(args, 0)
	name := arg(args, 1)
	if d == "" || name == "" {
		return &exitError{code: 1}
	}
	d = expandHome(d)
	if err := os.MkdirAll(d+"/"+name, 0777); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	return nil
}

func cmdRename(args []string) error {
	p := arg(args, 0)
	name := arg(args, 1)
	if p == "" || name == "" {
		return &exitError{code: 1}
	}
	p = expandHome(p)
	if _, err := os.Lstat(p); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	dest := filepath.Dir(p) + "/" + name
	if _, err := os.Lstat(dest); err == nil {
		return nil
	}
	if err := os.Rename(p, dest); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	return nil
}

func cmdCopyPath(args []string) error {
	p := arg(args, 0)
	if p == "" {
		return &exitError{code: 1}
	}
	p = expandHome(p)
	cmd := exec.Command("wl-copy")
	cmd.Stdin = strings.NewReader(p)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return &exitError{code: exitCodeOf(err)}
	}
	return nil
}

func cmdPlaces() error {
	home := homeDir()
	say("home|%s|Home\n", home)
	for _, name := range []string{"Downloads", "Documents", "Pictures", "Videos", "Music", "Desktop"} {
		path := home + "/" + name
		if isDir(path) {
			say("%s|%s|%s\n", strings.ToLower(name), path, name)
		}
	}
	codePath := home + "/Code"
	if isDir(codePath) {
		say("code|%s|Code\n", codePath)
	}
	recordingsPath := home + "/Recordings"
	if isDir(recordingsPath) {
		say("recordings|%s|Recordings\n", recordingsPath)
	}
	say("root|/|System\n")
	say("trash|%s/Trash/files|Trash\n", xdgDataHome())
	return nil
}
