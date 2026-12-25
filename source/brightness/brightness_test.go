package brightness

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func captureRun(args []string) (string, error) {
	oldOut := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	runErr := Run(args)
	_ = w.Close()
	os.Stdout = oldOut
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		t.Fatal("bash not initialized for brightness tests")
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root string
	bin  string
	sys  string
	home string
	run  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for brightness tests: %v", err)
	}
	testBash = bash
	root := t.TempDir()
	env := &testEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		sys:  filepath.Join(root, "sys"),
		home: filepath.Join(root, "home"),
		run:  filepath.Join(root, "run"),
	}
	for _, d := range []string{env.bin, env.sys, env.home, env.run} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_RUNTIME_DIR", env.run)
	t.Setenv("DISPLAY_LABEL", "")
	oldSys, oldProc, oldI2C, oldNow := sysRoot, procInputDevices, i2cDevicePath, nowMillis
	sysRoot = env.sys
	procInputDevices = filepath.Join(root, "input-devices")
	i2cDevicePath = filepath.Join(root, "i2c-0")
	t.Cleanup(func() {
		sysRoot, procInputDevices, i2cDevicePath, nowMillis = oldSys, oldProc, oldI2C, oldNow
	})
	return env
}

func TestDetectBacklightLaptop(t *testing.T) {
	env := newTestEnv(t)
	if err := os.MkdirAll(filepath.Join(env.sys, "class/backlight/intel_backlight"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(env.sys, "class/power_supply/BAT0"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.sys, "class/power_supply/BAT0/type"), []byte("Battery\n"), 0644); err != nil {
		t.Fatal(err)
	}
	writeTool(t, env.bin, "hyprctl", `echo '{"name": "Some Touchpad"}'`)
	writeTool(t, env.bin, "ddcutil", `exit 0`)
	out, err := captureRun([]string{"detect"})
	if err != nil {
		t.Fatal(err)
	}
	want := "backend=backlight\nbattery=1\nchassis=laptop\ntouchpad=1\nddcutil=1\n"
	if out != want {
		t.Fatalf("detect =\n%q\nwant\n%q", out, want)
	}
}

func TestDetectDDCDesktop(t *testing.T) {
	env := newTestEnv(t)
	if err := os.WriteFile(i2cDevicePath, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}
	writeTool(t, env.bin, "ddcutil", `exit 0`)
	out, err := captureRun([]string{"detect"})
	if err != nil {
		t.Fatal(err)
	}
	want := "backend=ddc\nbattery=0\nchassis=desktop\ntouchpad=0\nddcutil=1\n"
	if out != want {
		t.Fatalf("detect =\n%q\nwant\n%q", out, want)
	}
}

func TestTouchpadProcFallback(t *testing.T) {
	env := newTestEnv(t)
	if err := os.WriteFile(procInputDevices, []byte("I: Bus=0018 Vendor=06cb\nN: Name=\"Synaptics Touchpad\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if !hasTouchpad() {
		t.Fatal("expected proc fallback to detect touchpad")
	}
	if err := os.WriteFile(procInputDevices, []byte("N: Name=\"Keyboard\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if hasTouchpad() {
		t.Fatal("unexpected touchpad detection")
	}
	_ = env
}

func TestBacklightListGetSet(t *testing.T) {
	env := newTestEnv(t)
	if err := os.MkdirAll(filepath.Join(env.sys, "class/backlight/intel_backlight"), 0755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(env.root, "bl.log")
	t.Setenv("FAKE_BL_LOG", log)
	writeTool(t, env.bin, "brightnessctl", `
printf '%s\n' "$*" >> "$FAKE_BL_LOG"
if [ "$1" = "-d" ] && [ "$3" = "-m" ]; then
  echo "intel_backlight,backlight,500,50%,1000"
fi
exit 0
`)

	out, err := captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "bl:intel_backlight\tBuilt-in display\t50\n" {
		t.Fatalf("list = %q", out)
	}
	t.Setenv("DISPLAY_LABEL", "Panel\n")
	out, err = captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "bl:intel_backlight\tPanel\t50\n" {
		t.Fatalf("list label = %q", out)
	}
	out, err = captureRun([]string{"get", "bl:intel_backlight"})
	if err != nil || out != "50\n" {
		t.Fatalf("get = %q err=%v", out, err)
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"150", "100\n"},
		{"0", "1\n"},
		{"42", "42\n"},
	} {
		out, err = captureRun([]string{"set", "bl:intel_backlight", tc.in})
		if err != nil || out != tc.want {
			t.Fatalf("set %s = %q err=%v", tc.in, out, err)
		}
	}
	logData, _ := os.ReadFile(log)
	text := string(logData)
	for _, want := range []string{
		"-d intel_backlight -q s 100%",
		"-d intel_backlight -q s 1%",
		"-d intel_backlight -q s 42%",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("brightnessctl log missing %q:\n%s", want, text)
		}
	}
}

func TestDDCListCacheRescanAndSet(t *testing.T) {
	env := newTestEnv(t)
	if err := os.WriteFile(i2cDevicePath, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(env.root, "ddc.log")
	t.Setenv("FAKE_DDC_LOG", log)
	writeTool(t, env.bin, "ddcutil", `
printf '%s\n' "$*" >> "$FAKE_DDC_LOG"
if [ "$1" = "detect" ]; then
  printf '%s\n' 'Display 1' '   I2C bus:  /dev/i2c-8' '   DRM connector:           card1-HDMI-A-1'
  printf '%s\n' 'Display 2' '   I2C bus:  /dev/i2c-9' '   DRM connector:           card0-DP-1'
  exit 0
fi
if [ "$1" = "--bus" ] && [ "$3" = "getvcp" ]; then
  if [ "$2" = "8" ]; then echo "VCP 10 C 60 100"; else echo "VCP 10 C 70 100"; fi
fi
exit 0
`)

	wantList := "ddc:8\tHDMI-A-1\t60\nddc:9\tDP-1\t70\n"
	out, err := captureRun([]string{"list"})
	if err != nil || out != wantList {
		t.Fatalf("list = %q err=%v", out, err)
	}
	cacheData, err := os.ReadFile(cachePath())
	if err != nil {
		t.Fatal(err)
	}
	if string(cacheData) != "8\tHDMI-A-1\n9\tDP-1\n" {
		t.Fatalf("cache = %q", cacheData)
	}
	if fi, err := os.Stat(cachePath()); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("cache mode: %v %v", fi, err)
	}
	// Second list uses the cache.
	out, err = captureRun([]string{"list"})
	if err != nil || out != wantList {
		t.Fatalf("cached list = %q err=%v", out, err)
	}
	logData, _ := os.ReadFile(log)
	if got := strings.Count(string(logData), "detect --brief"); got != 1 {
		t.Fatalf("detect count = %d, want 1:\n%s", got, logData)
	}
	out, err = captureRun([]string{"rescan"})
	if err != nil || out != wantList {
		t.Fatalf("rescan = %q err=%v", out, err)
	}
	logData, _ = os.ReadFile(log)
	if got := strings.Count(string(logData), "detect --brief"); got != 2 {
		t.Fatalf("detect count after rescan = %d, want 2", got)
	}
	out, err = captureRun([]string{"get", "ddc:8"})
	if err != nil || out != "60\n" {
		t.Fatalf("get = %q err=%v", out, err)
	}
	out, err = captureRun([]string{"set", "ddc:8", "42"})
	if err != nil || out != "42\n" {
		t.Fatalf("set = %q err=%v", out, err)
	}
	logData, _ = os.ReadFile(log)
	if !strings.Contains(string(logData), "--bus 8 setvcp 10 42") {
		t.Fatalf("set not logged:\n%s", logData)
	}
}

func TestStepUpDownStreak(t *testing.T) {
	env := newTestEnv(t)
	if err := os.MkdirAll(filepath.Join(env.sys, "class/backlight/intel_backlight"), 0755); err != nil {
		t.Fatal(err)
	}
	blLog := filepath.Join(env.root, "bl.log")
	qsLog := filepath.Join(env.root, "qs.log")
	t.Setenv("FAKE_BL_LOG", blLog)
	t.Setenv("FAKE_QS_LOG", qsLog)
	writeTool(t, env.bin, "brightnessctl", `
printf '%s\n' "$*" >> "$FAKE_BL_LOG"
if [ "$1" = "-d" ] && [ "$3" = "-m" ]; then
  echo "intel_backlight,backlight,500,50%,1000"
fi
exit 0
`)
	writeTool(t, env.bin, "qs", `printf '%s\n' "$*" >> "$FAKE_QS_LOG"`)

	now := int64(1000000)
	nowMillis = func() int64 { return now }
	run := func(args []string) {
		t.Helper()
		if _, err := captureRun(args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	qsWant := func(pct string) string {
		return "-c " + filepath.Join(env.home, ".config/panacea") + " ipc call pill brightness " + pct + "\n"
	}
	blLast := func() string {
		data, _ := os.ReadFile(blLog)
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		return lines[len(lines)-1]
	}
	qsLast := func() string {
		data, _ := os.ReadFile(qsLog)
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		return lines[len(lines)-1] + "\n"
	}

	// Fresh state: 5% step from 50 to 55.
	run([]string{"up"})
	if got := blLast(); !strings.Contains(got, "s 55%") {
		t.Fatalf("fresh up brightnessctl = %q", got)
	}
	if got := qsLast(); got != qsWant("55") {
		t.Fatalf("fresh up qs = %q", got)
	}
	state, err := os.ReadFile(streakPath())
	if err != nil || string(state) != "1000000 0\n" {
		t.Fatalf("streak state = %q err=%v", state, err)
	}
	if fi, err := os.Stat(streakPath()); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("streak mode: %v %v", fi, err)
	}

	// Held key: prev 3 -> streak 4 -> 10% step from 50 to 60.
	now = 1000500
	if err := os.WriteFile(streakPath(), []byte("1000400 3\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run([]string{"up"})
	if got := blLast(); !strings.Contains(got, "s 60%") {
		t.Fatalf("fast up brightnessctl = %q", got)
	}
	if got := qsLast(); got != qsWant("60") {
		t.Fatalf("fast up qs = %q", got)
	}

	// Long hold: prev 9 -> streak 10 -> 20% step down from 50 to 40.
	now = 1001000
	if err := os.WriteFile(streakPath(), []byte("1000900 9\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run([]string{"down"})
	if got := blLast(); !strings.Contains(got, "s 40%") {
		t.Fatalf("held down brightnessctl = %q", got)
	}
	if got := qsLast(); got != qsWant("40") {
		t.Fatalf("held down qs = %q", got)
	}

	// Stale state resets to the 5% step: down from 50 to 45.
	now = 2000000
	if err := os.WriteFile(streakPath(), []byte("1000000 9\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run([]string{"down"})
	if got := blLast(); !strings.Contains(got, "s 45%") {
		t.Fatalf("stale down brightnessctl = %q", got)
	}
	if got := qsLast(); got != qsWant("45") {
		t.Fatalf("stale down qs = %q", got)
	}
	state, _ = os.ReadFile(streakPath())
	if string(state) != "2000000 0\n" {
		t.Fatalf("reset state = %q", state)
	}
}

func TestStepNoBackendAndUsage(t *testing.T) {
	newTestEnv(t)
	_, err := captureRun([]string{"up"})
	if err == nil {
		t.Fatal("up with no backend should fail")
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("up error = %T %v", err, err)
	}
	_, err = captureRun([]string{"bogus"})
	if err == nil {
		t.Fatal("bogus command should fail")
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("usage error = %T %v", err, err)
	}
}
