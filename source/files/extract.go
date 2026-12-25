package files

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func cmdExtract(args []string) error {
	src := arg(args, 0)
	if src == "" {
		return &exitError{code: 1}
	}
	src = expandHome(src)
	fi, err := os.Stat(src)
	if err != nil || !fi.Mode().IsRegular() {
		return &exitError{code: 1}
	}
	dst := arg(args, 1)
	if dst == "" {
		dst = filepath.Dir(src)
	}
	dst = expandHome(dst)
	if err := os.MkdirAll(dst, 0777); err != nil {
		return &exitError{code: 1}
	}

	var name string
	var cmdArgs []string
	switch {
	case toolExists("bsdtar"):
		name, cmdArgs = "bsdtar", []string{"-xf", src, "-C", dst}
	case strings.HasSuffix(src, ".zip") && toolExists("unzip"):
		name, cmdArgs = "unzip", []string{"-q", "-o", src, "-d", dst}
	case strings.HasSuffix(src, ".7z") && toolExists("7z"):
		name, cmdArgs = "7z", []string{"x", "-y", "-o" + dst, src}
	case strings.HasSuffix(src, ".rar") && toolExists("unrar"):
		name, cmdArgs = "unrar", []string{"x", "-y", src, dst + "/"}
	default:
		name, cmdArgs = "tar", []string{"-xf", src, "-C", dst}
	}
	cmd := exec.Command(name, cmdArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return &exitError{code: exitCodeOf(err)}
	}
	return nil
}

func cmdConflicts(args []string) error {
	dst := arg(args, 0)
	if dst == "" {
		return &exitError{code: 1}
	}
	dst = expandHome(dst)
	for _, src := range args[1:] {
		src = expandHome(src)
		name := filepath.Base(src)
		if src == dst+"/"+name {
			continue
		}
		if _, err := os.Stat(dst + "/" + name); err == nil {
			say("%s\n", name)
		}
	}
	return nil
}
