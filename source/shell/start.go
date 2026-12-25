package shell

import (
	"encoding/json"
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

func startShouldStopDunst(conf string) bool {
	data, err := os.ReadFile(filepath.Join(conf, "settings.json"))
	if err != nil {
		return true
	}
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		return true
	}
	v, ok := cfg["featNotifications"].(bool)
	return !(ok && !v)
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

	if systemctlErr == nil && startShouldStopDunst(conf) {
		cmd := exec.Command(systemctl, "--user", "stop", "dunst.service")
		cmd.Env = env
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}

	qs, err := exec.LookPath("qs")
	if err != nil {
		return &exitError{code: 127}
	}
	if err := execProcess(qs, []string{"qs", "-p", conf}, startEnv()); err != nil {
		return &exitError{code: 1}
	}
	return nil
}
