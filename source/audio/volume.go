package audio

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
	defaultSink = "@DEFAULT_AUDIO_SINK@"
	volumeGapMs = int64(280)
)

var nowMillis = func() int64 { return time.Now().UnixMilli() }

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	return filepath.Join(os.TempDir(), "nixriot-"+strconv.Itoa(os.Getuid()))
}

func volumeLockPath() string   { return filepath.Join(runtimeDir(), "volume.lock") }
func volumeStreakPath() string { return filepath.Join(runtimeDir(), "volume.streak") }

func wpctl(args ...string) error {
	cmd := exec.Command("wpctl", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func smartStep(args []string) error {
	op := arg(args, 0)
	if op != "up" && op != "down" && op != "mute" {
		return &exitError{msg: "usage: nixriot audio smart-step up|down|mute", code: 1}
	}
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		return &exitError{code: 1}
	}
	lock, err := os.OpenFile(volumeLockPath(), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return &exitError{code: 1}
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return &exitError{code: 1}
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)

	now := nowMillis()
	streak := 0
	if data, err := os.ReadFile(volumeStreakPath()); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 2 {
			last, errLast := strconv.ParseInt(fields[0], 10, 64)
			prev, errPrev := strconv.ParseInt(fields[1], 10, 64)
			if errLast == nil && now-last < volumeGapMs {
				if errPrev != nil {
					prev = 0
				}
				streak = int(prev) + 1
			}
		}
	}
	_ = os.WriteFile(volumeStreakPath(), []byte(fmt.Sprintf("%d %d\n", now, streak)), 0600)

	step := "2.5"
	switch {
	case streak < 4:
		step = "2.5"
	case streak < 10:
		step = "5"
	default:
		step = "10"
	}

	switch op {
	case "up":
		_ = wpctl("set-volume", defaultSink, step+"%+")
		if err := wpctl("set-mute", defaultSink, "0"); err != nil {
			return &exitError{code: 1}
		}
	case "down":
		if err := wpctl("set-volume", defaultSink, step+"%-"); err != nil {
			return &exitError{code: 1}
		}
	case "mute":
		if err := wpctl("set-mute", defaultSink, "toggle"); err != nil {
			return &exitError{code: 1}
		}
	}
	return nil
}
