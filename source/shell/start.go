package shell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func startEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if strings.HasPrefix(kv, "QSG_RENDER_LOOP=") {
			continue
		}
		out = append(out, kv)
	}
	loop := os.Getenv("QSG_RENDER_LOOP")
	if loop == "" {
		loop = "threaded"
	}
	out = append(out, "QSG_RENDER_LOOP="+loop)
	return out
}

func pruneQuickshellRuntime() {
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		runtime = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	root := filepath.Join(runtime, "quickshell")
	byID := filepath.Join(root, "by-id")
	entries, err := os.ReadDir(byID)
	if err != nil {
		return
	}

	live := map[string]bool{}
	pidDir := filepath.Join(root, "by-pid")
	pidEntries, _ := os.ReadDir(pidDir)
	for _, entry := range pidEntries {
		pid := entry.Name()
		if _, err := os.Stat(filepath.Join(procRoot, pid)); err != nil {
			_ = os.Remove(filepath.Join(pidDir, pid))
			continue
		}
		if target, err := os.Readlink(filepath.Join(pidDir, pid)); err == nil {
			live[filepath.Base(target)] = true
		}
	}

	for _, entry := range entries {
		if !entry.IsDir() || live[entry.Name()] {
			continue
		}
		_ = os.RemoveAll(filepath.Join(byID, entry.Name()))
	}
	shellDir := filepath.Join(root, "by-shell")
	shells, _ := os.ReadDir(shellDir)
	for _, shell := range shells {
		full := filepath.Join(shellDir, shell.Name())
		if !shell.IsDir() {
			if _, err := os.Stat(full); err != nil {
				_ = os.Remove(full)
			}
			continue
		}
		links, _ := os.ReadDir(full)
		for _, link := range links {
			target := filepath.Join(full, link.Name())
			if _, err := os.Stat(target); err != nil {
				_ = os.Remove(target)
			}
		}
		_ = os.Remove(full)
	}
	pathDir := filepath.Join(root, "by-path")
	paths, _ := os.ReadDir(pathDir)
	for _, link := range paths {
		full := filepath.Join(pathDir, link.Name())
		if _, err := os.Stat(full); err != nil {
			_ = os.Remove(full)
		}
	}
}

func startShell() error {
	conf := shellConfDir()
	env := os.Environ()
	systemctl, systemctlErr := exec.LookPath("systemctl")
	unitSrc := filepath.Join(conf, "panacea-shell.service")
	_, srcErr := os.Stat(unitSrc)

	if systemctlErr == nil && srcErr == nil {
		units := filepath.Join(shellConfigBase(), "systemd/user")
		_ = os.MkdirAll(units, 0755)
		dst := filepath.Join(units, "panacea-shell.service")
		differ := true
		if srcData, err := os.ReadFile(unitSrc); err == nil {
			if dstData, derr := os.ReadFile(dst); derr == nil && string(dstData) == string(srcData) {
				differ = false
			}
			if differ {
				mode := os.FileMode(0644)
				if fi, err := os.Stat(unitSrc); err == nil {
					mode = fi.Mode().Perm()
				}
				_ = os.WriteFile(dst, srcData, mode)
			}
		}
		if differ {
			cmd := exec.Command(systemctl, "--user", "daemon-reload")
			cmd.Env = env
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
		}
	}

	if os.Getenv("PANACEA_SERVICE_PROCESS") != "1" && systemctlErr == nil && srcErr == nil {
		imp := exec.Command(systemctl, "--user", "import-environment",
			"WAYLAND_DISPLAY", "DISPLAY", "HYPRLAND_INSTANCE_SIGNATURE", "XDG_CURRENT_DESKTOP")
		imp.Env = env
		imp.Stdout = io.Discard
		imp.Stderr = io.Discard
		_ = imp.Run()
		start := exec.Command(systemctl, "--user", "start", "panacea-shell.service")
		start.Env = env
		start.Stdout = os.Stdout
		start.Stderr = os.Stderr
		if err := start.Run(); err == nil {
			return nil
		}
	}

	pruneQuickshellRuntime()

	qs, err := exec.LookPath("qs")
	if err != nil {
		return &exitError{code: 127}
	}
	if err := execProcess(qs, []string{"qs", "-p", conf}, startEnv()); err != nil {
		return &exitError{code: 1}
	}
	return nil
}
