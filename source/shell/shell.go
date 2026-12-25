package shell

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
		msg:  "usage: nixriot shell start|lock|restart|suspend-if-away",
		code: 1,
	}
}

var (
	sysRoot           = "/sys"
	internalMonitorRe = regexp.MustCompile(`^(eDP|LVDS|DSI)`)
)

func shellConfigBase() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return xdg
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config")
}

func shellConfDir() string {
	return filepath.Join(shellConfigBase(), "panacea")
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "start":
		return startShell()
	case "suspend-if-away":
		return suspendIfAway()
	case "lock":
		return lockScreen()
	case "restart":
		return restartShell()
	default:
		return usageError()
	}
}

func hasBattery() bool {
	entries, err := os.ReadDir(filepath.Join(sysRoot, "class/power_supply"))
	if err != nil {
		return false
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(sysRoot, "class/power_supply", entry.Name(), "type"))
		if err != nil {
			continue
		}
		if strings.TrimRight(string(data), "\n") == "Battery" {
			return true
		}
	}
	return false
}

func hasAC() bool {
	entries, err := os.ReadDir(filepath.Join(sysRoot, "class/power_supply"))
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, "AC") && !strings.HasPrefix(name, "ADP") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(sysRoot, "class/power_supply", name, "online"))
		if err != nil {
			continue
		}
		if strings.TrimRight(string(data), "\n") == "1" {
			return true
		}
	}
	return false
}

func hasExternalMonitor() bool {
	out, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return false
	}
	var monitors []struct {
		Name     string `json:"name"`
		Disabled bool   `json:"disabled"`
	}
	if err := json.Unmarshal(out, &monitors); err != nil {
		return false
	}
	for _, m := range monitors {
		if m.Disabled || m.Name == "" {
			continue
		}
		if !internalMonitorRe.MatchString(m.Name) {
			return true
		}
	}
	return false
}

func suspendIfAway() error {
	if !hasBattery() {
		return nil
	}
	if hasAC() && hasExternalMonitor() {
		return nil
	}
	cmd := exec.Command("systemctl", "suspend")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return &exitError{code: 1}
	}
	return nil
}
