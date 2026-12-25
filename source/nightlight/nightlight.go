package nightlight

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultTemp = 4000
	minTemp     = 1000
	maxTemp     = 20000
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot nightlight on [temperature] | off | status | reapply",
		code: 1,
	}
}

// Overridable for tests.
var (
	procRoot   = "/proc"
	daemonWait = 400 * time.Millisecond
)

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "on":
		temp := ""
		if len(args) > 1 {
			temp = args[1]
		}
		return turnOn(temp)
	case "off":
		return turnOff()
	case "status":
		return printStatus()
	case "reapply":
		return reapply()
	default:
		return usageError()
	}
}

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	return filepath.Join(os.TempDir(), "nixriot-"+strconv.Itoa(os.Getuid()))
}

func statePath() string { return filepath.Join(runtimeDir(), "nightlight") }

func clampTemp(s string) int {
	t := defaultTemp
	if s != "" {
		digits := true
		for _, r := range s {
			if r < '0' || r > '9' {
				digits = false
				break
			}
		}
		if digits {
			if v, err := strconv.Atoi(s); err == nil {
				t = v
			}
		}
	}
	if t < minTemp {
		t = minTemp
	}
	if t > maxTemp {
		t = maxTemp
	}
	return t
}

func usable() bool {
	if _, err := exec.LookPath("hyprctl"); err != nil {
		return false
	}
	if _, err := exec.LookPath("hyprsunset"); err != nil {
		return false
	}
	return os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != ""
}

func hyprsunsetRunning() bool {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "" {
			continue
		}
		numeric := true
		for _, r := range name {
			if r < '0' || r > '9' {
				numeric = false
				break
			}
		}
		if !numeric {
			continue
		}
		comm, err := os.ReadFile(filepath.Join(procRoot, name, "comm"))
		if err != nil || strings.TrimSpace(string(comm)) != "hyprsunset" {
			continue
		}
		if stat, err := os.ReadFile(filepath.Join(procRoot, name, "stat")); err == nil {
			if idx := strings.LastIndex(string(stat), ") "); idx >= 0 && idx+2 < len(stat) &&
				stat[idx+2] == 'Z' {
				continue
			}
		}
		return true
	}
	return false
}

func startDaemon() {
	cmd := exec.Command("hyprsunset")
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err == nil {
		cmd.Stdin = devNull
		cmd.Stdout = devNull
		cmd.Stderr = devNull
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		if devNull != nil {
			_ = devNull.Close()
		}
		return
	}
	if devNull != nil {
		_ = devNull.Close()
	}
	go func() { _ = cmd.Wait() }()
}

func ensureDaemon() {
	if !hyprsunsetRunning() {
		startDaemon()
		time.Sleep(daemonWait)
	}
}

func hyprctl(args ...string) error {
	return exec.Command("hyprctl", args...).Run()
}

func writeState(temp int) error {
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		return err
	}
	return os.WriteFile(statePath(), []byte(strconv.Itoa(temp)+"\n"), 0600)
}

func turnOn(tempArg string) error {
	if !usable() {
		return &exitError{code: 1}
	}
	temp := clampTemp(tempArg)
	ensureDaemon()
	if err := hyprctl("hyprsunset", "temperature", strconv.Itoa(temp)); err != nil {
		return &exitError{code: 1}
	}
	if err := writeState(temp); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	return nil
}

func turnOff() error {
	if !usable() {
		return &exitError{code: 1}
	}
	if err := hyprctl("hyprsunset", "identity"); err != nil {
		return &exitError{code: 1}
	}
	_ = os.Remove(statePath())
	return nil
}

func printStatus() error {
	if _, err := os.Stat(statePath()); err == nil && hyprsunsetRunning() {
		fmt.Println("on")
	} else {
		fmt.Println("off")
	}
	return nil
}

func reapply() error {
	data, err := os.ReadFile(statePath())
	if err != nil {
		return nil
	}
	saved := strings.TrimSpace(string(data))
	if saved == "" {
		return nil
	}
	if !usable() {
		return nil
	}
	ensureDaemon()
	_ = hyprctl("hyprsunset", "temperature", strconv.Itoa(clampTemp(saved)))
	return nil
}
