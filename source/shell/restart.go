package shell

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

var execProcess = syscall.Exec

func restartEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env))
	for _, kv := range env {
		key := strings.SplitN(kv, "=", 2)[0]
		if key == "PANACEA_SERVICE_PROCESS" || key == "PANACEA_WEBENGINE_READY" {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func restartShell() error {
	conf := shellConfDir()
	env := restartEnv()

	if _, err := exec.LookPath("hyprctl"); err == nil && os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		cmd := exec.Command("hyprctl", "reload")
		cmd.Env = env
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}

	if _, err := exec.LookPath("systemctl"); err == nil {
		cat := exec.Command("systemctl", "--user", "cat", "panacea-shell.service")
		cat.Env = env
		cat.Stdout = io.Discard
		cat.Stderr = io.Discard
		if err := cat.Run(); err == nil {
			cmd := exec.Command("systemctl", "--user", "restart", "panacea-shell.service")
			cmd.Env = env
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				if ee, ok := err.(*exec.ExitError); ok {
					return &exitError{code: ee.ExitCode()}
				}
				return &exitError{code: 1}
			}
			return nil
		}
	}

	quickshell := exec.Command("quickshell", "kill", "-p", filepath.Join(conf, "shell.qml"))
	quickshell.Env = env
	quickshell.Stdout = io.Discard
	quickshell.Stderr = io.Discard
	_ = quickshell.Run()

	oldSP, hadSP := os.LookupEnv("PANACEA_SERVICE_PROCESS")
	oldWE, hadWE := os.LookupEnv("PANACEA_WEBENGINE_READY")
	_ = os.Unsetenv("PANACEA_SERVICE_PROCESS")
	_ = os.Unsetenv("PANACEA_WEBENGINE_READY")
	err := startShell()
	if hadSP {
		_ = os.Setenv("PANACEA_SERVICE_PROCESS", oldSP)
	} else {
		_ = os.Unsetenv("PANACEA_SERVICE_PROCESS")
	}
	if hadWE {
		_ = os.Setenv("PANACEA_WEBENGINE_READY", oldWE)
	} else {
		_ = os.Unsetenv("PANACEA_WEBENGINE_READY")
	}
	return err
}
