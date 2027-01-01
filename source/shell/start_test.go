package shell

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type startTestEnv struct {
	root    string
	bin     string
	xdg     string
	conf    string
	units   string
	unitSrc string
	sysLog  string
	qsPath  string
}

func newStartTestEnv(t *testing.T) *startTestEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for shell tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	xdg := filepath.Join(root, "xdg")
	env := &startTestEnv{
		root:    root,
		bin:     filepath.Join(root, "bin"),
		xdg:     xdg,
		conf:    filepath.Join(xdg, "panacea"),
		units:   filepath.Join(xdg, "systemd/user"),
		unitSrc: filepath.Join(xdg, "panacea", "panacea-shell.service"),
	}
	env.sysLog = filepath.Join(root, "systemctl.log")
	env.qsPath = filepath.Join(env.bin, "qs")
	for _, d := range []string{env.bin, xdg, env.conf, filepath.Join(root, "home")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(env.unitSrc, []byte("[Service]\nExecStart=unit-v1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	writeLockTool(t, env.bin, "qs", `exit 0`)
	writeLockTool(t, env.bin, "systemctl", `
printf '%s\n' "$*" >> "$FAKE_SYS_LOG"
if [ "$1" = "--user" ] && [ "$2" = "start" ]; then
  [ "$FAKE_START_FAIL" = "1" ] && exit 1
  exit 0
fi
exit 0
`)
	t.Setenv("PATH", env.bin)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("PANACEA_SERVICE_PROCESS", "")
	t.Setenv("QSG_RENDER_LOOP", "")
	t.Setenv("FAKE_SYS_LOG", env.sysLog)
	t.Setenv("FAKE_START_FAIL", "0")
	return env
}

func readStartFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestShellStartServiceMode(t *testing.T) {
	env := newStartTestEnv(t)
	oldExec := execProcess
	execProcess = func(path string, argv, env []string) error {
		t.Fatalf("execProcess called: %s %v", path, argv)
		return nil
	}
	t.Cleanup(func() { execProcess = oldExec })
	t.Setenv("PANACEA_SERVICE_PROCESS", "")

	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	if got := readStartFile(env.sysLog); !strings.Contains(got, "--user daemon-reload") ||
		!strings.Contains(got, "--user start panacea-shell.service") {
		t.Fatalf("systemctl log = %q", got)
	}
	if !strings.Contains(readStartFile(env.sysLog), "import-environment WAYLAND_DISPLAY DISPLAY HYPRLAND_INSTANCE_SIGNATURE XDG_CURRENT_DESKTOP") {
		t.Fatalf("import-environment missing: %q", readStartFile(env.sysLog))
	}
	if readStartFile(filepath.Join(env.units, "panacea-shell.service")) != "[Service]\nExecStart=unit-v1\n" {
		t.Fatalf("unit not synced")
	}

	// Second run with same unit content does not daemon-reload again.
	_ = os.Remove(env.sysLog)
	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readStartFile(env.sysLog), "daemon-reload") {
		t.Fatalf("unchanged unit reloaded: %q", readStartFile(env.sysLog))
	}

	// Failed service start falls through to quickshell exec.
	_ = os.Remove(env.sysLog)
	t.Setenv("FAKE_START_FAIL", "1")
	execProcess = func(path string, argv, env []string) error {
		return nil
	}
	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
}

func TestShellStartPrunesQuickshellRuntime(t *testing.T) {
	env := newStartTestEnv(t)
	runtime := filepath.Join(env.root, "runtime")
	proc := filepath.Join(env.root, "proc")
	byID := filepath.Join(runtime, "quickshell/by-id")
	byPID := filepath.Join(runtime, "quickshell/by-pid")
	byPath := filepath.Join(runtime, "quickshell/by-path")
	byShell := filepath.Join(runtime, "quickshell/by-shell")
	for _, d := range []string{
		filepath.Join(byID, "live"),
		filepath.Join(byID, "dead"),
		proc + "/12345",
		byPath,
		byShell,
	} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"live", "dead"} {
		if err := os.WriteFile(filepath.Join(byID, name, "log.qslog"), []byte("log"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(byPID, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "live"), filepath.Join(byPID, "12345")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "dead"), filepath.Join(byPID, "99999")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "live"), filepath.Join(byPath, "live")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "dead"), filepath.Join(byPath, "dead")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "dead"), filepath.Join(byShell, "dead")); err != nil {
		t.Fatal(err)
	}
	deadShellDir := filepath.Join(byShell, "hash-dead")
	liveShellDir := filepath.Join(byShell, "hash-live")
	for _, d := range []string{deadShellDir, liveShellDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(byID, "dead"), filepath.Join(deadShellDir, "dead")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "live"), filepath.Join(liveShellDir, "live")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(byID, "dead"), filepath.Join(liveShellDir, "dead")); err != nil {
		t.Fatal(err)
	}

	oldExec, oldProc := execProcess, procRoot
	execProcess = func(path string, argv, env []string) error { return nil }
	procRoot = proc
	t.Cleanup(func() {
		execProcess, procRoot = oldExec, oldProc
	})
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	t.Setenv("PANACEA_SERVICE_PROCESS", "1")

	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(byID, "dead")); !os.IsNotExist(err) {
		t.Fatalf("dead instance not pruned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(byID, "live", "log.qslog")); err != nil {
		t.Fatalf("live instance removed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(byPID, "99999")); !os.IsNotExist(err) {
		t.Fatalf("dead pid link not pruned: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(byPID, "12345")); err != nil {
		t.Fatalf("live pid link removed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(byPath, "dead")); !os.IsNotExist(err) {
		t.Fatalf("dead path link not pruned: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(byPath, "live")); err != nil {
		t.Fatalf("live path link removed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(byShell, "dead")); !os.IsNotExist(err) {
		t.Fatalf("dead shell link not pruned: %v", err)
	}
	if _, err := os.Stat(deadShellDir); !os.IsNotExist(err) {
		t.Fatalf("empty shell dir not pruned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(liveShellDir, "dead")); !os.IsNotExist(err) {
		t.Fatalf("dead nested shell link not pruned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(liveShellDir, "live")); err != nil {
		t.Fatalf("live nested shell link removed: %v", err)
	}
}

func TestShellStartExec(t *testing.T) {
	env := newStartTestEnv(t)
	var gotPath string
	var gotArgv, gotEnv []string
	oldExec := execProcess
	execProcess = func(path string, argv, env []string) error {
		gotPath, gotArgv, gotEnv = path, argv, env
		return nil
	}
	t.Cleanup(func() { execProcess = oldExec })
	t.Setenv("PANACEA_SERVICE_PROCESS", "1")

	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	if gotPath != env.qsPath || len(gotArgv) != 3 || gotArgv[0] != "qs" ||
		gotArgv[1] != "-p" || gotArgv[2] != env.conf {
		t.Fatalf("exec = %q argv=%v", gotPath, gotArgv)
	}
	envMap := map[string]string{}
	for _, kv := range gotEnv {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}
	if envMap["QSG_RENDER_LOOP"] != "threaded" {
		t.Fatalf("QSG_RENDER_LOOP = %q", envMap["QSG_RENDER_LOOP"])
	}
	if strings.Contains(readStartFile(env.sysLog), "--user start panacea-shell.service") {
		t.Fatalf("service mode started service: %q", readStartFile(env.sysLog))
	}

	// Preexisting QSG loop is preserved.
	t.Setenv("QSG_RENDER_LOOP", "basic")
	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, kv := range gotEnv {
		if kv == "QSG_RENDER_LOOP=basic" {
			found = true
		}
	}
	if !found {
		t.Fatalf("QSG_RENDER_LOOP not preserved: %v", gotEnv)
	}

	// Missing quickshell: exit 127.
	if err := os.Remove(env.qsPath); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"start"}); err == nil || exitCode(err) != 127 {
		t.Fatalf("missing qs = %v code=%d", err, exitCode(err))
	}

	// exec failure: exit 1.
	writeLockTool(t, env.bin, "qs", `exit 0`)
	execProcess = func(path string, argv, env []string) error {
		return errors.New("exec failed")
	}
	if err := Run([]string{"start"}); err == nil || exitCode(err) != 1 {
		t.Fatalf("exec failure = %v code=%d", err, exitCode(err))
	}
}

func TestShellStartWithoutSystemctl(t *testing.T) {
	env := newStartTestEnv(t)
	oldExec := execProcess
	called := false
	execProcess = func(path string, argv, env []string) error {
		called = true
		return nil
	}
	t.Cleanup(func() { execProcess = oldExec })
	if err := os.Remove(filepath.Join(env.bin, "systemctl")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PANACEA_SERVICE_PROCESS", "")
	if err := Run([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("quickshell exec not called")
	}
	if got := readStartFile(env.sysLog); got != "" {
		t.Fatalf("systemctl log = %q", got)
	}
	if _, err := os.Stat(filepath.Join(env.units, "panacea-shell.service")); !os.IsNotExist(err) {
		t.Fatalf("unit synced without systemctl: %v", err)
	}
}
