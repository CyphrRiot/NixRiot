package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root      string
	bin       string
	sys       string
	hyprLog   string
	systemLog string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for shell tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root:      root,
		bin:       filepath.Join(root, "bin"),
		sys:       filepath.Join(root, "sys"),
		hyprLog:   filepath.Join(root, "hypr.log"),
		systemLog: filepath.Join(root, "systemctl.log"),
	}
	for _, d := range []string{env.bin, env.sys, filepath.Join(env.sys, "class/power_supply")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("FAKE_HYPR_LOG", env.hyprLog)
	t.Setenv("FAKE_SYSTEMCTL_LOG", env.systemLog)
	t.Setenv("FAKE_MONITORS", `[{"name":"eDP-1","disabled":false}]`)
	t.Setenv("FAKE_HYPR_FAIL", "0")
	t.Setenv("FAKE_SYSTEMCTL_FAIL", "0")
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
[ "$FAKE_HYPR_FAIL" = "1" ] && exit 1
printf '%s' "$FAKE_MONITORS"
`)
	writeTool(t, env.bin, "systemctl", `
printf '%s\n' "$*" >> "$FAKE_SYSTEMCTL_LOG"
[ "$FAKE_SYSTEMCTL_FAIL" = "1" ] && exit 1
exit 0
`)
	old := sysRoot
	sysRoot = env.sys
	t.Cleanup(func() { sysRoot = old })
	return env
}

func writePS(t *testing.T, env *testEnv, name, file, content string) {
	t.Helper()
	dir := filepath.Join(env.sys, "class/power_supply", name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func exitCode(err error) int {
	if ec, ok := err.(interface{ ExitCode() int }); ok {
		return ec.ExitCode()
	}
	return -1
}

func assertSuspended(t *testing.T, env *testEnv, want bool) {
	t.Helper()
	got := strings.TrimSpace(readFile(env.systemLog))
	if want && got != "suspend" {
		t.Fatalf("systemctl log = %q, want suspend", got)
	}
	if !want && got != "" {
		t.Fatalf("systemctl was called: %q", got)
	}
}

func resetLogs(env *testEnv) {
	_ = os.Remove(env.hyprLog)
	_ = os.Remove(env.systemLog)
}

func TestSuspendIfAway(t *testing.T) {
	// No battery: mains-powered desktop or mini, never suspend.
	env := newTestEnv(t)
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, false)
	if readFile(env.hyprLog) != "" {
		t.Fatalf("no-battery run called hyprctl: %q", readFile(env.hyprLog))
	}

	// Battery without AC: suspend.
	resetLogs(env)
	writePS(t, env, "BAT0", "type", "Battery\n")
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, true)
	if readFile(env.hyprLog) != "" {
		t.Fatalf("no-AC run called hyprctl: %q", readFile(env.hyprLog))
	}

	// Battery on AC with only an internal panel: suspend.
	resetLogs(env)
	writePS(t, env, "AC", "online", "1\n")
	t.Setenv("FAKE_MONITORS", `[{"name":"eDP-1","disabled":false}]`)
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, true)
	if got := strings.TrimSpace(readFile(env.hyprLog)); got != "monitors -j" {
		t.Fatalf("hyprctl log = %q", got)
	}

	// Battery on AC with an enabled external display: stay awake.
	resetLogs(env)
	t.Setenv("FAKE_MONITORS", `[{"name":"eDP-1","disabled":false},{"name":"HDMI-A-1","disabled":false}]`)
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, false)

	// Disabled external display does not count.
	resetLogs(env)
	t.Setenv("FAKE_MONITORS", `[{"name":"DP-1","disabled":true},{"name":"LVDS-1","disabled":false}]`)
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, true)

	// ADP adapter counts as AC; hyprctl failure falls back to suspend.
	resetLogs(env)
	if err := os.RemoveAll(filepath.Join(env.sys, "class/power_supply/AC")); err != nil {
		t.Fatal(err)
	}
	writePS(t, env, "ADP1", "online", "1\n")
	t.Setenv("FAKE_MONITORS", `[{"name":"DP-1","disabled":false}]`)
	t.Setenv("FAKE_HYPR_FAIL", "1")
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, true)

	// Invalid JSON also falls back to suspend.
	resetLogs(env)
	t.Setenv("FAKE_HYPR_FAIL", "0")
	t.Setenv("FAKE_MONITORS", `not json`)
	if err := Run([]string{"suspend-if-away"}); err != nil {
		t.Fatal(err)
	}
	assertSuspended(t, env, true)

	// Suspended systemctl failure is reported.
	resetLogs(env)
	t.Setenv("FAKE_MONITORS", `[{"name":"eDP-1","disabled":false}]`)
	t.Setenv("FAKE_SYSTEMCTL_FAIL", "1")
	if err := Run([]string{"suspend-if-away"}); err == nil || exitCode(err) != 1 {
		t.Fatalf("systemctl failure = %v code=%d", err, exitCode(err))
	}
}

func TestUsageErrors(t *testing.T) {
	newTestEnv(t)
	for _, args := range [][]string{nil, {"bogus"}} {
		if err := Run(args); err == nil || exitCode(err) != 1 {
			t.Fatalf("%v = %v code=%d", args, err, exitCode(err))
		}
	}
}
