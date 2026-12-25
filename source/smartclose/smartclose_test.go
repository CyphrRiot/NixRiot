package smartclose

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
	if testBash == "" {
		t.Fatal("bash not initialized for smartclose tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root    string
	bin     string
	home    string
	qsLog   string
	hyprLog string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for smartclose tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root:    root,
		bin:     filepath.Join(root, "bin"),
		home:    filepath.Join(root, "home"),
		qsLog:   filepath.Join(root, "qs.log"),
		hyprLog: filepath.Join(root, "hypr.log"),
	}
	for _, d := range []string{env.bin, env.home, filepath.Join(env.home, ".config/panacea")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_CURRENT_DESKTOP", "Hyprland")
	t.Setenv("FAKE_QS_LOG", env.qsLog)
	t.Setenv("FAKE_HYPR_LOG", env.hyprLog)
	t.Setenv("FAKE_QS_OUT", "closed_overlay")
	writeTool(t, env.bin, "qs", `
printf '%s\n' "$*" >> "$FAKE_QS_LOG"
printf '%s\n' "$FAKE_QS_OUT"
`)
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
`)
	return env
}

func writeSettings(t *testing.T, env *testEnv, content string) {
	t.Helper()
	path := filepath.Join(env.home, ".config/panacea/settings.json")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestDefaultOverlayClosed(t *testing.T) {
	env := newTestEnv(t)
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	wantQS := "-c " + filepath.Join(env.home, ".config/panacea") + " ipc call pill smartClose"
	if got := strings.TrimSpace(readFile(env.qsLog)); got != wantQS {
		t.Fatalf("qs log = %q, want %q", got, wantQS)
	}
	if got := readFile(env.hyprLog); got != "" {
		t.Fatalf("overlay close also closed window: %q", got)
	}
}

func TestOverlayNotClosedFallsThrough(t *testing.T) {
	env := newTestEnv(t)
	t.Setenv("FAKE_QS_OUT", "disabled")
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(env.hyprLog)); got != "dispatch hl.dsp.window.close()" {
		t.Fatalf("hypr log = %q", got)
	}
}

func TestPreferenceFalseSkipsPill(t *testing.T) {
	env := newTestEnv(t)
	writeSettings(t, env, `{"closePanaceaFirst": false}`)
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	if got := readFile(env.qsLog); got != "" {
		t.Fatalf("disabled preference still called qs: %q", got)
	}
	if got := strings.TrimSpace(readFile(env.hyprLog)); got != "dispatch hl.dsp.window.close()" {
		t.Fatalf("hypr log = %q", got)
	}
}

func TestPreferenceDefaults(t *testing.T) {
	for _, content := range []string{
		`{"closePanaceaFirst": true}`,
		`{"closePanaceaFirst": null}`,
		`{}`,
		`{not json`,
	} {
		env := newTestEnv(t)
		if content != "" {
			writeSettings(t, env, content)
		}
		t.Setenv("FAKE_QS_OUT", "closed_overlay")
		if err := Run(nil); err != nil {
			t.Fatal(err)
		}
		if got := readFile(env.qsLog); got == "" {
			t.Fatalf("settings %q should call qs", content)
		}
		if got := readFile(env.hyprLog); got != "" {
			t.Fatalf("settings %q should not close window", content)
		}
	}
}

func TestMissingQsFallsThrough(t *testing.T) {
	env := newTestEnv(t)
	if err := os.Remove(filepath.Join(env.bin, "qs")); err != nil {
		t.Fatal(err)
	}
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(env.hyprLog)); got != "dispatch hl.dsp.window.close()" {
		t.Fatalf("hypr log = %q", got)
	}
}
