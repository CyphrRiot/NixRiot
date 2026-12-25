package focusapp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		t.Fatal("bash not initialized for focusapp tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root       string
	bin        string
	home       string
	hyprLog    string
	gioLog     string
	markerFile string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for focusapp tests: %v", err)
	}
	testBash = bash
	root := t.TempDir()
	env := &testEnv{
		root:       root,
		bin:        filepath.Join(root, "bin"),
		home:       filepath.Join(root, "home"),
		hyprLog:    filepath.Join(root, "hypr.log"),
		gioLog:     filepath.Join(root, "gio.log"),
		markerFile: filepath.Join(root, "marker"),
	}
	for _, d := range []string{env.bin, env.home, filepath.Join(env.home, ".local/share/applications")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_CURRENT_DESKTOP", "Hyprland")
	t.Setenv("FAKE_HYPR_LOG", env.hyprLog)
	t.Setenv("FAKE_GIO_LOG", env.gioLog)
	t.Setenv("FAKE_HYPR_CLIENTS", "[]")
	t.Setenv("FAKE_HYPR_DISPATCH", "ok")
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
if [ "$1" = "-j" ] && [ "$2" = "clients" ]; then
  printf '%s' "$FAKE_HYPR_CLIENTS"
  exit 0
fi
if [ "$1" = "dispatch" ]; then
  case "$*" in
    *"hl.dsp.focus"*) printf '%s\n' "$FAKE_HYPR_DISPATCH" ;;
  esac
fi
exit 0
`)
	writeTool(t, env.bin, "gio", `
printf '%s\n' "$*" >> "$FAKE_GIO_LOG"
`)
	return env
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func waitForFile(t *testing.T, path string) string {
	t.Helper()
	for i := 0; i < 100; i++ {
		if data, err := os.ReadFile(path); err == nil && len(data) > 0 {
			return string(data)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return readFile(path)
}

func TestEmptyHint(t *testing.T) {
	env := newTestEnv(t)
	for _, args := range [][]string{nil, {""}, {"   "}} {
		if err := Run(args); err != nil {
			t.Fatal(err)
		}
	}
	if readFile(env.hyprLog) != "" || readFile(env.gioLog) != "" {
		t.Fatal("empty hint should not call tools")
	}
}

func TestHyprFocusAndFallback(t *testing.T) {
	env := newTestEnv(t)
	t.Setenv("FAKE_HYPR_CLIENTS", `[
		{"class": "Alacritty", "initialClass": "Alacritty", "title": "term", "address": "0xaaa"},
		{"class": "firefox", "initialClass": "firefox", "title": "YouTube", "address": "0x123"}
	]`)
	if err := Run([]string{"Firefox.desktop"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(readFile(env.hyprLog)), "\n")
	if len(lines) != 2 || lines[0] != "-j clients" ||
		lines[1] != `dispatch hl.dsp.focus({ window = "address:0x123" })` {
		t.Fatalf("hypr log = %v", lines)
	}

	// Failing eval dispatch falls back to legacy focuswindow.
	if err := os.Remove(env.hyprLog); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_HYPR_DISPATCH", "error")
	if err := Run([]string{"firefox"}); err != nil {
		t.Fatal(err)
	}
	lines = strings.Split(strings.TrimSpace(readFile(env.hyprLog)), "\n")
	if len(lines) != 3 || lines[2] != "dispatch focuswindow address:0x123" {
		t.Fatalf("fallback hypr log = %v", lines)
	}
}

func TestTitleMatchUsesShortSegment(t *testing.T) {
	env := newTestEnv(t)
	t.Setenv("FAKE_HYPR_CLIENTS",
		`[{"class": "", "initialClass": "", "title": "My Firefox Window", "address": "0x99"}]`)
	if err := Run([]string{"org.mozilla.firefox.desktop"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(readFile(env.hyprLog)), "\n")
	if lines[len(lines)-1] != `dispatch hl.dsp.focus({ window = "address:0x99" })` {
		t.Fatalf("title match log = %v", lines)
	}
}

func TestDesktopLaunch(t *testing.T) {
	env := newTestEnv(t)
	desktop := filepath.Join(env.home, ".local/share/applications/foo.desktop")
	if err := os.WriteFile(desktop, []byte("[Desktop Entry]\nName=Foo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"foo.desktop"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(waitForFile(t, env.gioLog)); got != "launch "+desktop {
		t.Fatalf("gio log = %q", got)
	}
}

func TestCommandFallback(t *testing.T) {
	env := newTestEnv(t)
	writeTool(t, env.bin, "myapp", `
printf 'launched\n' > "$FAKE_MARKER"
`)
	t.Setenv("FAKE_MARKER", env.markerFile)
	if err := Run([]string{"myapp.desktop"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(waitForFile(t, env.markerFile)); got != "launched" {
		t.Fatalf("command fallback marker = %q", got)
	}

	// Dotted hint falls back to the last segment executable.
	_ = os.Remove(env.markerFile)
	writeTool(t, env.bin, "tool", `
printf 'short\n' > "$FAKE_MARKER"
`)
	if err := Run([]string{"org.example.tool.desktop"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(waitForFile(t, env.markerFile)); got != "short" {
		t.Fatalf("short command fallback marker = %q", got)
	}
}

func TestNoMatch(t *testing.T) {
	env := newTestEnv(t)
	if err := Run([]string{"nothing"}); err != nil {
		t.Fatal(err)
	}
	if readFile(env.gioLog) != "" || strings.Contains(readFile(env.hyprLog), "dispatch") {
		t.Fatal("no-match should not focus or launch anything")
	}
}
