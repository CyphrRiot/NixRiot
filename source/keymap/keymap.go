package keymap

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot keymap capture on|off",
		code: 1,
	}
}

func Run(args []string) error {
	if len(args) < 2 || args[0] != "capture" {
		return usageError()
	}
	switch args[1] {
	case "on":
		return captureOn()
	case "off":
		return captureOff()
	default:
		return usageError()
	}
}

func captureOn() error {
	cmd := exec.Command("hyprctl", "dispatch", `hl.dsp.submap("capture")`)
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return &exitError{code: 1}
	}
	return nil
}

func captureOff() error {
	cmd := exec.Command("hyprctl", "dispatch", `hl.dsp.submap("reset")`)
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr
	_ = cmd.Run()

	home, _ := os.UserHomeDir()
	cmd = exec.Command("qs", "-c", filepath.Join(home, ".config/panacea"),
		"ipc", "call", "pill", "cancelCapture")
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return &exitError{code: 1}
	}
	return nil
}
