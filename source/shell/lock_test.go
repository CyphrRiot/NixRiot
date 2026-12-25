package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type lockTestEnv struct {
	root        string
	home        string
	bin         string
	cache       string
	proc        string
	qsLog       string
	lockbgLog   string
	wallpaper   string
	lockLogPath string
}

func newLockEnv(t *testing.T) *lockTestEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for shell tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &lockTestEnv{
		root:  root,
		home:  filepath.Join(root, "home"),
		bin:   filepath.Join(root, "bin"),
		cache: filepath.Join(root, "cache"),
		proc:  filepath.Join(root, "proc"),
		qsLog: filepath.Join(root, "qs.log"),
	}
	env.lockbgLog = filepath.Join(root, "lockbg.log")
	env.lockLogPath = filepath.Join(env.cache, "panacea", "lock.log")
	for _, d := range []string{
		env.home, env.bin, env.cache, env.proc,
		filepath.Join(env.cache, "panacea"),
		filepath.Join(env.home, ".config/panacea"),
		filepath.Join(env.home, ".config/hypr"),
		filepath.Join(env.home, "Pictures"),
	} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	env.wallpaper = filepath.Join(env.home, "Pictures/wall.webp")
	if err := os.WriteFile(env.wallpaper, []byte("img"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.home, ".config/hypr/wallpaper.conf"),
		[]byte("$wallpaper = ~/Pictures/wall.webp\n"), 0644); err != nil {
		t.Fatal(err)
	}
	writeLockTool(t, env.bin, "quickshell", `
printf '%s\n' "$*" >> "$FAKE_QS_LOG"
printf 'BG=%s\nQSG=%s\n' "${PANACEA_LOCK_BG:-}" "${QSG_RENDER_LOOP:-}" >> "$FAKE_QS_LOG"
printf 'lock stderr\n' >&2
exit "${FAKE_QS_EXIT:-0}"
`)
	nixriotPath := filepath.Join(env.bin, "fake-nixriot")
	writeLockTool(t, env.bin, "fake-nixriot", `
printf '%s\n' "$*" >> "$FAKE_LOCKBG_LOG"
if [ "$FAKE_LOCKBG_FAIL" = "1" ]; then exit 1; fi
printf '%s\n' "${FAKE_LOCKBG_OUT:-/cache/lockbg.jpg}"
`)
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_CACHE_HOME", env.cache)
	t.Setenv("FAKE_QS_LOG", env.qsLog)
	t.Setenv("FAKE_LOCKBG_LOG", env.lockbgLog)
	t.Setenv("FAKE_LOCKBG_OUT", "/cache/lockbg.jpg")
	t.Setenv("FAKE_LOCKBG_FAIL", "0")
	t.Setenv("FAKE_QS_EXIT", "0")
	t.Setenv("QSG_RENDER_LOOP", "")
	t.Setenv("PANACEA_LOCK_BG", "")
	oldProc, oldBin := procRoot, nixriotCommand
	procRoot = env.proc
	nixriotCommand = nixriotPath
	t.Cleanup(func() {
		procRoot, nixriotCommand = oldProc, oldBin
	})
	return env
}

func writeLockTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

func readLockFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestShellLockLaunch(t *testing.T) {
	env := newLockEnv(t)
	if err := os.WriteFile(env.lockLogPath, []byte("OLD\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"lock"}); err != nil {
		t.Fatal(err)
	}
	lockLog := readLockFile(env.lockLogPath)
	qml := filepath.Join(env.home, ".config/panacea/lock.qml")
	for _, want := range []string{
		"starting, PATH=",
		"background ready: /cache/lockbg.jpg",
		"starting " + qml,
		"lock stderr",
	} {
		if !strings.Contains(lockLog, want) {
			t.Fatalf("lock log missing %q:\n%s", want, lockLog)
		}
	}
	if strings.Contains(lockLog, "OLD") {
		t.Fatalf("lock log was not truncated:\n%s", lockLog)
	}
	qsLog := readLockFile(env.qsLog)
	if !strings.Contains(qsLog, "--path "+qml) ||
		!strings.Contains(qsLog, "BG=/cache/lockbg.jpg") ||
		!strings.Contains(qsLog, "QSG=threaded") {
		t.Fatalf("quickshell log:\n%s", qsLog)
	}
	if got := strings.TrimSpace(readLockFile(env.lockbgLog)); got != "themes thumbs lockbg "+env.wallpaper {
		t.Fatalf("lockbg args = %q", got)
	}

	// Existing QSG_RENDER_LOOP is preserved.
	t.Setenv("QSG_RENDER_LOOP", "basic")
	if err := os.Remove(env.qsLog); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"lock"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readLockFile(env.qsLog), "QSG=basic") {
		t.Fatalf("QSG_RENDER_LOOP not preserved:\n%s", readLockFile(env.qsLog))
	}
}

func TestShellLockAlreadyLocked(t *testing.T) {
	env := newLockEnv(t)
	pidDir := filepath.Join(env.proc, "1234")
	if err := os.MkdirAll(pidDir, 0755); err != nil {
		t.Fatal(err)
	}
	cmdline := "quickshell\x00--path\x00" + filepath.Join(env.home, ".config/panacea/lock.qml") + "\x00"
	if err := os.WriteFile(filepath.Join(pidDir, "cmdline"), []byte(cmdline), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"lock"}); err != nil {
		t.Fatal(err)
	}
	if log := readLockFile(env.lockLogPath); !strings.Contains(log, "already locked, exiting") {
		t.Fatalf("lock log = %q", log)
	}
	if got := readLockFile(env.qsLog); got != "" {
		t.Fatalf("already locked launched quickshell: %q", got)
	}
	if got := readLockFile(env.lockbgLog); got != "" {
		t.Fatalf("already locked ran lockbg: %q", got)
	}
}

func TestShellLockWallpaperVariants(t *testing.T) {
	cases := []struct {
		name       string
		wallpaper  string
		create     bool
		lockbgFail bool
		lockbgOut  string
		wantBG     string
		wantLogbg  bool
	}{
		{"black", "black", false, false, "", "", false},
		{"missing file", "~/Pictures/nope.webp", false, false, "", "", false},
		{"absent config", "", false, false, "", "", false},
		{"lockbg failure", "~/Pictures/wall.webp", true, true, "", "", true},
		{"lockbg empty", "~/Pictures/wall.webp", true, false, "", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newLockEnv(t)
			confPath := filepath.Join(env.home, ".config/hypr/wallpaper.conf")
			if tc.name == "absent config" {
				_ = os.Remove(confPath)
			} else {
				if err := os.WriteFile(confPath, []byte("$wallpaper = "+tc.wallpaper+"\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.lockbgFail {
				t.Setenv("FAKE_LOCKBG_FAIL", "1")
			}
			if tc.name == "lockbg empty" {
				writeLockTool(t, env.bin, "fake-nixriot", `
printf '%s\n' "$*" >> "$FAKE_LOCKBG_LOG"
exit 0
`)
			}
			if err := Run([]string{"lock"}); err != nil {
				t.Fatal(err)
			}
			qsLog := readLockFile(env.qsLog)
			if !strings.Contains(qsLog, "BG="+tc.wantBG+"\n") {
				t.Fatalf("quickshell env:\n%s", qsLog)
			}
			lockbgLog := readLockFile(env.lockbgLog)
			if tc.wantLogbg && !strings.Contains(lockbgLog, "themes thumbs lockbg") {
				t.Fatalf("lockbg was not called: %q", lockbgLog)
			}
			if !tc.wantLogbg && lockbgLog != "" {
				t.Fatalf("lockbg called unexpectedly: %q", lockbgLog)
			}
			log := readLockFile(env.lockLogPath)
			if tc.wantBG == "" && !strings.Contains(log, "background ready: none") {
				t.Fatalf("lock log = %q", log)
			}
		})
	}
}

func TestShellLockNoQuickshellAndExitCode(t *testing.T) {
	env := newLockEnv(t)
	if err := os.Remove(filepath.Join(env.bin, "quickshell")); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"lock"})
	if err == nil || exitCode(err) != 127 {
		t.Fatalf("missing quickshell = %v code=%d", err, exitCode(err))
	}
	log := readLockFile(env.lockLogPath)
	if !strings.Contains(log, "quickshell not found in PATH") || !strings.Contains(log, "starting ") {
		t.Fatalf("lock log = %q", log)
	}

	// Propagate quickshell's exit code.
	newLockEnv(t)
	t.Setenv("FAKE_QS_EXIT", "7")
	err = Run([]string{"lock"})
	if err == nil || exitCode(err) != 7 {
		t.Fatalf("quickshell exit = %v code=%d", err, exitCode(err))
	}
}
