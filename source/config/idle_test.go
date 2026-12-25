package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type idleEnv struct {
	root    string
	bin     string
	config  string
	hyprLog string
	proc    string
}

func newIdleEnv(t *testing.T) *idleEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for config tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &idleEnv{
		root:    root,
		bin:     filepath.Join(root, "bin"),
		config:  filepath.Join(root, "config"),
		hyprLog: filepath.Join(root, "hyprctl.log"),
		proc:    filepath.Join(root, "proc"),
	}
	for _, d := range []string{env.bin, env.config, env.proc} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("XDG_CONFIG_HOME", env.config)
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("FAKE_HYPR_LOG", env.hyprLog)
	oldProc := idleProcRoot
	idleProcRoot = env.proc
	t.Cleanup(func() { idleProcRoot = oldProc })
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
`)
	return env
}

func idleSettings(t *testing.T, env *idleEnv, content string) {
	t.Helper()
	dir := filepath.Join(env.config, "panacea")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func idleOut(env *idleEnv) string {
	return filepath.Join(env.config, "hypr", "hypridle.conf")
}

func defaultIdleBody(lock, blankAt, sleep int, withBlank, withLock bool) string {
	var b strings.Builder
	b.WriteString(`general {
    lock_cmd = /run/current-system/sw/bin/nixriot shell lock
    before_sleep_cmd = /run/current-system/sw/bin/nixriot shell lock
    after_sleep_cmd = /run/current-system/sw/bin/nixriot nightlight reapply
    ignore_dbus_inhibit = false
}
`)
	if withLock {
		b.WriteString(strings.ReplaceAll(`
listener {
    timeout = LOCK
    on-timeout = /run/current-system/sw/bin/nixriot shell lock
}
`, "LOCK", strconv.Itoa(lock)))
	}
	if withBlank {
		b.WriteString(strings.ReplaceAll(`
listener {
    timeout = BLANK
    on-timeout = hyprctl dispatch 'hl.dsp.dpms(off)'
    on-resume = hyprctl dispatch 'hl.dsp.dpms(on)'
}
`, "BLANK", strconv.Itoa(blankAt)))
	}
	b.WriteString(strings.ReplaceAll(`
listener {
    timeout = SLEEP
    on-timeout = /run/current-system/sw/bin/nixriot shell suspend-if-away
}
`, "SLEEP", strconv.Itoa(sleep)))
	return b.String()
}

func TestIdleDefault(t *testing.T) {
	env := newIdleEnv(t)
	if err := Run([]string{"idle"}); err != nil {
		t.Fatal(err)
	}
	want := defaultIdleBody(900, 600, 1200, true, true)
	if got := readFile(idleOut(env)); got != want {
		t.Fatalf("default idle =\n%s\nwant\n%s", got, want)
	}
	if got := readFile(env.hyprLog); got != "" {
		t.Fatalf("idle without reload called hyprctl: %q", got)
	}
}

func TestIdleSettings(t *testing.T) {
	cases := []struct {
		name      string
		json      string
		lock      int
		blankAt   int
		sleep     int
		withBlank bool
		withLock  bool
	}{
		{"five", `{"lockMinutes":5,"blankScreen":false,"featLock":true}`, 300, 60, 600, false, true},
		{"sixty", `{"lockMinutes":60,"blankScreen":true,"featLock":false}`, 3600, 3300, 3900, true, false},
		{"twenty", `{"lockMinutes":20}`, 1200, 900, 1500, true, true},
		{"low clamp", `{"lockMinutes":1}`, 300, 60, 600, true, true},
		{"high clamp", `{"lockMinutes":115}`, 3600, 3300, 3900, true, true},
		{"string digits", `{"lockMinutes":"25"}`, 1500, 1200, 1800, true, true},
		{"bad string", `{"lockMinutes":"abc"}`, 900, 600, 1200, true, true},
		{"null", `{"lockMinutes":null}`, 900, 600, 1200, true, true},
		{"false", `{"lockMinutes":false}`, 900, 600, 1200, true, true},
		{"string false flags", `{"lockMinutes":10,"blankScreen":"false","featLock":"false"}`, 600, 300, 900, false, false},
		{"malformed", `{bad`, 900, 600, 1200, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newIdleEnv(t)
			idleSettings(t, env, tc.json)
			if err := Run([]string{"idle"}); err != nil {
				t.Fatal(err)
			}
			want := defaultIdleBody(tc.lock, tc.blankAt, tc.sleep, tc.withBlank, tc.withLock)
			if got := readFile(idleOut(env)); got != want {
				t.Fatalf("idle =\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestIdleReload(t *testing.T) {
	env := newIdleEnv(t)
	// Fake proc entries: one live hypridle, one zombie, one other process.
	for _, p := range []struct {
		pid  string
		comm string
		stat string
	}{
		{"123", "hypridle\n", "123 (hypridle) S 1 1 1 0 -1\n"},
		{"124", "hypridle\n", "124 (hypridle) Z 1 1 1 0 -1\n"},
		{"125", "other\n", "125 (other) S 1 1 1 0 -1\n"},
	} {
		dir := filepath.Join(env.proc, p.pid)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(p.comm), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(p.stat), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if pids := hypridlePIDs(); len(pids) != 1 || pids[0] != 123 {
		t.Fatalf("hypridlePIDs = %v, want [123]", pids)
	}
	if err := Run([]string{"idle", "--reload"}); err != nil {
		t.Fatal(err)
	}
	want := `dispatch hl.dsp.exec_cmd("hypridle")`
	if got := strings.TrimSpace(readFile(env.hyprLog)); got != want {
		t.Fatalf("hyprctl log = %q, want %q", got, want)
	}
}

func TestIdleReloadFindsHyprSignature(t *testing.T) {
	env := newIdleEnv(t)
	runDir := filepath.Join(env.root, "run")
	if err := os.MkdirAll(filepath.Join(runDir, "hypr", "testsig"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", runDir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	logPath := filepath.Join(env.root, "hypr-env.log")
	writeTool(t, env.bin, "hyprctl", `
printf '%s|%s\n' "$*" "${HYPRLAND_INSTANCE_SIGNATURE:-}" >> "$FAKE_HYPR_ENV_LOG"`)
	t.Setenv("FAKE_HYPR_ENV_LOG", logPath)
	if err := Run([]string{"idle", "--reload"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(logPath)); got != `dispatch hl.dsp.exec_cmd("hypridle")|testsig` {
		t.Fatalf("hyprctl env log = %q", got)
	}
}

func TestIdleReloadWithoutHyprctlInPath(t *testing.T) {
	env := newIdleEnv(t)
	emptyBin := filepath.Join(env.root, "empty-bin")
	if err := os.MkdirAll(emptyBin, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", emptyBin)
	runDir := filepath.Join(env.root, "run")
	if err := os.MkdirAll(filepath.Join(runDir, "hypr", "testsig"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", runDir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	logPath := filepath.Join(env.root, "fallback.log")
	fake := filepath.Join(env.root, "fallback-hyprctl")
	if err := os.WriteFile(fake, []byte("#!/"+testBash+`
printf '%s|%s\n' "$*" "${HYPRLAND_INSTANCE_SIGNATURE:-}" >> "$FAKE_FALLBACK_LOG"`), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_FALLBACK_LOG", logPath)
	oldFallback := hyprctlFallback
	hyprctlFallback = fake
	t.Cleanup(func() { hyprctlFallback = oldFallback })
	if err := Run([]string{"idle", "--reload"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(logPath)); got != `dispatch hl.dsp.exec_cmd("hypridle")|testsig` {
		t.Fatalf("fallback hyprctl env log = %q", got)
	}
}

func TestIdleUsage(t *testing.T) {
	newIdleEnv(t)
	if err := Run([]string{"idle", "--bogus"}); err == nil {
		t.Fatal("unknown idle flag should fail")
	}
}
