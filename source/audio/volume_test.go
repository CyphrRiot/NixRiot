package audio

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func setupFakeWpctl(t *testing.T) (logPath string) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for audio tests: %v", err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "wpctl.log")
	run := filepath.Join(dir, "run")
	if err := os.MkdirAll(run, 0700); err != nil {
		t.Fatal(err)
	}
	script := "#!/" + bash + `
printf '%s\n' "$*" >> "$FAKE_WPCTL_LOG"
if [ "$FAKE_WPCTL_FAIL" = "1" ]; then exit 1; fi
if [ "$FAKE_WPCTL_FAIL_SETVOL" = "1" ] && [ "$1" = "set-volume" ]; then exit 1; fi
exit 0
`
	if err := os.WriteFile(filepath.Join(bin, "wpctl"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("XDG_RUNTIME_DIR", run)
	t.Setenv("FAKE_WPCTL_LOG", log)
	t.Setenv("FAKE_WPCTL_FAIL", "0")
	t.Setenv("FAKE_WPCTL_FAIL_SETVOL", "0")
	oldNow := nowMillis
	t.Cleanup(func() { nowMillis = oldNow })
	return log
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestSmartStepAccelerationAndReset(t *testing.T) {
	logPath := setupFakeWpctl(t)
	now := int64(1000000)
	nowMillis = func() int64 { return now }

	// First press: streak 0, 2.5% up and unmute.
	if err := Run([]string{"smart-step", "up"}); err != nil {
		t.Fatal(err)
	}
	if got := readLines(t, logPath); len(got) != 2 ||
		got[0] != "set-volume @DEFAULT_AUDIO_SINK@ 2.5%+" ||
		got[1] != "set-mute @DEFAULT_AUDIO_SINK@ 0" {
		t.Fatalf("first press calls = %v", got)
	}
	state, err := os.ReadFile(volumeStreakPath())
	if err != nil || string(state) != "1000000 0\n" {
		t.Fatalf("state = %q err=%v", state, err)
	}
	if fi, err := os.Stat(volumeStreakPath()); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("state mode: %v err=%v", fi, err)
	}

	// A pause longer than 280 ms resets the streak.
	_ = os.Remove(logPath)
	now = 1000500
	if err := Run([]string{"smart-step", "down"}); err != nil {
		t.Fatal(err)
	}
	if got := readLines(t, logPath); len(got) != 1 || got[0] != "set-volume @DEFAULT_AUDIO_SINK@ 2.5%-" {
		t.Fatalf("paused down calls = %v", got)
	}

	// Consecutive presses accelerate: 4 -> 5%.
	_ = os.Remove(logPath)
	if err := os.WriteFile(volumeStreakPath(), []byte("1000500 3\n"), 0600); err != nil {
		t.Fatal(err)
	}
	now = 1000600
	if err := Run([]string{"smart-step", "down"}); err != nil {
		t.Fatal(err)
	}
	if got := readLines(t, logPath); len(got) != 1 || got[0] != "set-volume @DEFAULT_AUDIO_SINK@ 5%-" {
		t.Fatalf("streak 4 calls = %v", got)
	}

	// Long hold: 10 -> 10%.
	_ = os.Remove(logPath)
	if err := os.WriteFile(volumeStreakPath(), []byte("1000600 9\n"), 0600); err != nil {
		t.Fatal(err)
	}
	now = 1000700
	if err := Run([]string{"smart-step", "down"}); err != nil {
		t.Fatal(err)
	}
	if got := readLines(t, logPath); len(got) != 1 || got[0] != "set-volume @DEFAULT_AUDIO_SINK@ 10%-" {
		t.Fatalf("streak 10 calls = %v", got)
	}
	state, _ = os.ReadFile(volumeStreakPath())
	if string(state) != "1000700 10\n" {
		t.Fatalf("held state = %q", state)
	}
}

func TestSmartStepMuteAndErrors(t *testing.T) {
	logPath := setupFakeWpctl(t)
	nowMillis = func() int64 { return 1000 }
	if err := Run([]string{"smart-step", "mute"}); err != nil {
		t.Fatal(err)
	}
	if got := readLines(t, logPath); len(got) != 1 || got[0] != "set-mute @DEFAULT_AUDIO_SINK@ toggle" {
		t.Fatalf("mute calls = %v", got)
	}

	_ = os.Remove(logPath)
	for _, args := range [][]string{
		{"smart-step"},
		{"smart-step", "louder"},
		{"bogus"},
	} {
		if _, err := captureRun(args); err == nil {
			t.Fatalf("%v should fail", args)
		}
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		// Unknown operations must not call wpctl.
		data, _ := os.ReadFile(logPath)
		if strings.TrimSpace(string(data)) != "" {
			t.Fatalf("invalid args ran wpctl: %q", data)
		}
	}

	// Up still runs set-mute if set-volume fails; down reports failure.
	t.Setenv("FAKE_WPCTL_FAIL_SETVOL", "1")
	_ = os.Remove(logPath)
	if err := Run([]string{"smart-step", "up"}); err != nil {
		t.Fatalf("up with failed set-volume should continue: %v", err)
	}
	if got := readLines(t, logPath); len(got) != 2 {
		t.Fatalf("up calls = %v", got)
	}
	if err := Run([]string{"smart-step", "down"}); err == nil {
		t.Fatal("down should report wpctl failure")
	}
}

func TestSmartStepLock(t *testing.T) {
	logPath := setupFakeWpctl(t)
	nowMillis = func() int64 { return 2000 }
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(volumeLockPath(), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- Run([]string{"smart-step", "mute"})
	}()
	select {
	case err := <-done:
		t.Fatalf("smart-step did not wait for lock: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = f.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("locked smart-step: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("smart-step did not proceed after unlock")
	}
	if got := readLines(t, logPath); len(got) != 1 || got[0] != "set-mute @DEFAULT_AUDIO_SINK@ toggle" {
		t.Fatalf("locked calls = %v", got)
	}
}
