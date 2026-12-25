package nightlight

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
		t.Fatal("bash not initialized for nightlight tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root string
	bin  string
	proc string
	run  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for nightlight tests: %v", err)
	}
	testBash = bash
	root := t.TempDir()
	env := &testEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		proc: filepath.Join(root, "proc"),
		run:  filepath.Join(root, "run"),
	}
	for _, d := range []string{env.bin, env.proc, env.run} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("XDG_RUNTIME_DIR", env.run)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	t.Setenv("FAKE_HYPRCTL_LOG", filepath.Join(root, "hyprctl.log"))
	t.Setenv("FAKE_SUNSET_LOG", filepath.Join(root, "sunset.log"))
	t.Setenv("FAKE_HYPRCTL_FAIL", "0")
	oldProc, oldWait := procRoot, daemonWait
	procRoot, daemonWait = env.proc, 20*time.Millisecond
	t.Cleanup(func() { procRoot, daemonWait = oldProc, oldWait })
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPRCTL_LOG"
if [ "$FAKE_HYPRCTL_FAIL" = "1" ]; then exit 1; fi
exit 0
`)
	writeTool(t, env.bin, "hyprsunset", `
printf 'started\n' >> "$FAKE_SUNSET_LOG"
exit 0
`)
	return env
}

func addRunningProc(t *testing.T, env *testEnv, pid string) {
	t.Helper()
	dir := filepath.Join(env.proc, pid)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "comm"), []byte("hyprsunset\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestClampTemp(t *testing.T) {
	cases := map[string]int{
		"":           4000,
		"4000":       4000,
		"999":        1000,
		"1000":       1000,
		"6500":       6500,
		"20000":      20000,
		"25000":      20000,
		"0":          1000,
		"050":        1000,
		"abc":        4000,
		"-500":       4000,
		"12x":        4000,
		" 4000":      4000,
		"9999999999": 20000,
	}
	for in, want := range cases {
		if got := clampTemp(in); got != want {
			t.Fatalf("clampTemp(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestOnStartsDaemonAndStatusOff(t *testing.T) {
	env := newTestEnv(t)
	if _, err := captureRun([]string{"on", "4500"}); err != nil {
		t.Fatalf("on: %v", err)
	}
	state, err := os.ReadFile(statePath())
	if err != nil || string(state) != "4500\n" {
		t.Fatalf("state = %q err=%v", state, err)
	}
	if fi, err := os.Stat(statePath()); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("state mode: %v %v", fi, err)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))); got != "hyprsunset temperature 4500" {
		t.Fatalf("hyprctl log = %q", got)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_SUNSET_LOG"))); got != "started" {
		t.Fatalf("hyprsunset start log = %q", got)
	}

	// Status requires the daemon to be running.
	out, err := captureRun([]string{"status"})
	if err != nil || out != "off\n" {
		t.Fatalf("status without daemon = %q err=%v", out, err)
	}
	addRunningProc(t, env, "123")
	out, err = captureRun([]string{"status"})
	if err != nil || out != "on\n" {
		t.Fatalf("status with daemon = %q err=%v", out, err)
	}
	if _, err := captureRun([]string{"off"}); err != nil {
		t.Fatalf("off: %v", err)
	}
	if _, err := os.Stat(statePath()); !os.IsNotExist(err) {
		t.Fatalf("state still exists: %v", err)
	}
	logLines := strings.Split(strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))), "\n")
	if logLines[len(logLines)-1] != "hyprsunset identity" {
		t.Fatalf("last hyprctl line = %q", logLines[len(logLines)-1])
	}
	out, err = captureRun([]string{"status"})
	if err != nil || out != "off\n" {
		t.Fatalf("status after off = %q err=%v", out, err)
	}
}

func TestOnAlreadyRunningAndClamp(t *testing.T) {
	env := newTestEnv(t)
	addRunningProc(t, env, "42")
	if _, err := captureRun([]string{"on"}); err != nil {
		t.Fatalf("on default: %v", err)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))); got != "hyprsunset temperature 4000" {
		t.Fatalf("default temp log = %q", got)
	}
	if got := readFile(os.Getenv("FAKE_SUNSET_LOG")); got != "" {
		t.Fatalf("daemon started when already running: %q", got)
	}
	if _, err := captureRun([]string{"on", "500"}); err != nil {
		t.Fatalf("on low: %v", err)
	}
	if got := readFile(statePath()); got != "1000\n" {
		t.Fatalf("low state = %q", got)
	}
	if _, err := captureRun([]string{"on", "abc"}); err != nil {
		t.Fatalf("on invalid: %v", err)
	}
	if got := readFile(statePath()); got != "4000\n" {
		t.Fatalf("invalid state = %q", got)
	}
	if _, err := captureRun([]string{"on", "25000"}); err != nil {
		t.Fatalf("on high: %v", err)
	}
	if got := readFile(statePath()); got != "20000\n" {
		t.Fatalf("high state = %q", got)
	}
}

func TestReapply(t *testing.T) {
	env := newTestEnv(t)
	addRunningProc(t, env, "42")

	// Missing state is a no-op.
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(os.Getenv("FAKE_HYPRCTL_LOG")); got != "" {
		t.Fatalf("reapply without state called hyprctl: %q", got)
	}

	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath(), []byte("3000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))); got != "hyprsunset temperature 3000" {
		t.Fatalf("reapply log = %q", got)
	}

	// Garbage falls back to default; out-of-range clamps.
	if err := os.WriteFile(statePath(), []byte("garbage\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatal(err)
	}
	logLines := strings.Split(strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))), "\n")
	if logLines[len(logLines)-1] != "hyprsunset temperature 4000" {
		t.Fatalf("garbage reapply = %q", logLines[len(logLines)-1])
	}
	if err := os.WriteFile(statePath(), []byte("500\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatal(err)
	}
	logLines = strings.Split(strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))), "\n")
	if logLines[len(logLines)-1] != "hyprsunset temperature 1000" {
		t.Fatalf("low reapply = %q", logLines[len(logLines)-1])
	}

	// Empty state is a no-op.
	before := readFile(os.Getenv("FAKE_HYPRCTL_LOG"))
	if err := os.WriteFile(statePath(), []byte("\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(os.Getenv("FAKE_HYPRCTL_LOG")); got != before {
		t.Fatalf("empty state called hyprctl: %q", got)
	}
}

func TestReapplyStartsDaemon(t *testing.T) {
	newTestEnv(t)
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath(), []byte("3500\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_SUNSET_LOG"))); got != "started" {
		t.Fatalf("reapply did not start daemon: %q", got)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_HYPRCTL_LOG"))); got != "hyprsunset temperature 3500" {
		t.Fatalf("reapply log = %q", got)
	}
}

func TestUsableAndFailure(t *testing.T) {
	env := newTestEnv(t)
	addRunningProc(t, env, "42")

	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	if _, err := captureRun([]string{"on"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("on without HYPRLAND env should fail: %v", err)
	}
	if _, err := captureRun([]string{"off"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("off without HYPRLAND env should fail: %v", err)
	}
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath(), []byte("3000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatalf("reapply without HYPRLAND env should be a no-op: %v", err)
	}

	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	t.Setenv("FAKE_HYPRCTL_FAIL", "1")
	_ = os.Remove(statePath())
	if _, err := captureRun([]string{"on"}); err == nil {
		t.Fatal("on with failing hyprctl should fail")
	}
	if _, err := os.Stat(statePath()); !os.IsNotExist(err) {
		t.Fatalf("state written despite hyprctl failure: %v", err)
	}
	if err := os.WriteFile(statePath(), []byte("3000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"off"}); err == nil {
		t.Fatal("off with failing hyprctl should fail")
	}
	if _, err := os.Stat(statePath()); err != nil {
		t.Fatalf("off failure should leave state: %v", err)
	}

	// Missing tools make usable false.
	empty := filepath.Join(env.root, "empty")
	if err := os.MkdirAll(empty, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", empty)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	if _, err := captureRun([]string{"on"}); err == nil {
		t.Fatal("on without tools should fail")
	}
	if _, err := captureRun([]string{"reapply"}); err != nil {
		t.Fatalf("reapply without tools should be a no-op: %v", err)
	}
}

func TestStatusProcScan(t *testing.T) {
	env := newTestEnv(t)
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath(), []byte("4000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	addRunningProc(t, env, "200")
	// A zombie hyprsunset does not count as running.
	if err := os.WriteFile(filepath.Join(env.proc, "200", "stat"), []byte("200 (hyprsunset) Z 1 1 1 0 -1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{"status"})
	if err != nil || out != "off\n" {
		t.Fatalf("zombie status = %q err=%v", out, err)
	}
	if err := os.WriteFile(filepath.Join(env.proc, "200", "stat"), []byte("200 (hyprsunset) S 1 1 1 0 -1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	addRunningProc(t, env, "201")
	// Non-numeric proc entries are ignored.
	_ = os.MkdirAll(filepath.Join(env.proc, "self"), 0755)
	out, err = captureRun([]string{"status"})
	if err != nil || out != "on\n" {
		t.Fatalf("running status = %q err=%v", out, err)
	}
}

func TestUsage(t *testing.T) {
	newTestEnv(t)
	for _, args := range [][]string{nil, {"bogus"}} {
		_, err := captureRun(args)
		if err == nil {
			t.Fatalf("%v should fail", args)
		}
		if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
			t.Fatalf("%v error = %T %v", args, err, err)
		}
	}
}
