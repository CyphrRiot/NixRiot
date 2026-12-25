package shell

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type restartTestEnv struct {
	root     string
	bin      string
	conf     string
	hyprLog  string
	sysLog   string
	qsLog    string
	startArg string
}

func newRestartTestEnv(t *testing.T) *restartTestEnv {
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
	env := &restartTestEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		conf: filepath.Join(xdg, "panacea"),
	}
	env.hyprLog = filepath.Join(root, "hypr.log")
	env.sysLog = filepath.Join(root, "systemctl.log")
	env.qsLog = filepath.Join(root, "qs.log")
	for _, d := range []string{
		env.bin, xdg,
		filepath.Join(env.conf, "scripts"),
	} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	env.startArg = filepath.Join(env.bin, "qs")
	writeLockTool(t, env.bin, "qs", `exit 0`)
	writeLockTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
exit 0
`)
	writeLockTool(t, env.bin, "systemctl", `
printf '%s|%s|%s\n' "$*" "${PANACEA_SERVICE_PROCESS:-unset}" "${PANACEA_WEBENGINE_READY:-unset}" >> "$FAKE_SYS_LOG"
if [ "$1" = "--user" ] && [ "$2" = "cat" ]; then
  [ "$FAKE_CAT_FAIL" = "1" ] && exit 1
  exit 0
fi
if [ "$1" = "--user" ] && [ "$2" = "restart" ]; then
  [ "$FAKE_RESTART_EXIT" != "" ] && exit "$FAKE_RESTART_EXIT"
  exit 0
fi
exit 0
`)
	writeLockTool(t, env.bin, "quickshell", `
printf '%s\n' "$*" >> "$FAKE_QS_LOG"
exit 0
`)
	t.Setenv("PATH", env.bin)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test-sig")
	t.Setenv("PANACEA_SERVICE_PROCESS", "1")
	t.Setenv("PANACEA_WEBENGINE_READY", "yes")
	t.Setenv("KEEP_ME", "kept")
	t.Setenv("FAKE_HYPR_LOG", env.hyprLog)
	t.Setenv("FAKE_SYS_LOG", env.sysLog)
	t.Setenv("FAKE_QS_LOG", env.qsLog)
	t.Setenv("FAKE_CAT_FAIL", "0")
	t.Setenv("FAKE_RESTART_EXIT", "")
	return env
}

func readRestartFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestShellRestartViaSystemd(t *testing.T) {
	env := newRestartTestEnv(t)
	oldExec := execProcess
	execProcess = func(path string, argv, env []string) error {
		t.Fatalf("execProcess unexpectedly called: %s %v", path, argv)
		return nil
	}
	t.Cleanup(func() { execProcess = oldExec })

	if err := Run([]string{"restart"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readRestartFile(env.hyprLog)); got != "reload" {
		t.Fatalf("hyprctl log = %q", got)
	}
	want := "--user cat panacea-shell.service|unset|unset\n" +
		"--user restart panacea-shell.service|unset|unset\n"
	if got := readRestartFile(env.sysLog); got != want {
		t.Fatalf("systemctl log = %q, want %q", got, want)
	}
	if got := readRestartFile(env.qsLog); got != "" {
		t.Fatalf("quickshell killed during systemd restart: %q", got)
	}

	// systemctl restart failure propagates its exit code.
	t.Setenv("FAKE_RESTART_EXIT", "3")
	if err := Run([]string{"restart"}); err == nil || exitCode(err) != 3 {
		t.Fatalf("restart failure = %v code=%d", err, exitCode(err))
	}
}

func TestShellRestartFallbackStart(t *testing.T) {
	env := newRestartTestEnv(t)
	t.Setenv("FAKE_CAT_FAIL", "1")
	var gotPath string
	var gotArgv, gotEnv []string
	oldExec := execProcess
	execProcess = func(path string, argv, env []string) error {
		gotPath, gotArgv, gotEnv = path, argv, env
		return nil
	}
	t.Cleanup(func() { execProcess = oldExec })

	if err := Run([]string{"restart"}); err != nil {
		t.Fatal(err)
	}
	if gotPath != env.startArg || len(gotArgv) != 3 || gotArgv[0] != "qs" ||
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
	if _, exists := envMap["PANACEA_SERVICE_PROCESS"]; exists {
		t.Fatalf("PANACEA_SERVICE_PROCESS leaked: %v", gotEnv)
	}
	if _, exists := envMap["PANACEA_WEBENGINE_READY"]; exists {
		t.Fatalf("PANACEA_WEBENGINE_READY leaked: %v", gotEnv)
	}
	if envMap["KEEP_ME"] != "kept" {
		t.Fatalf("unrelated env lost: %v", gotEnv)
	}
	if got := strings.TrimSpace(readRestartFile(env.hyprLog)); got != "reload" {
		t.Fatalf("hyprctl log = %q", got)
	}
	wantQS := "kill -p " + filepath.Join(env.conf, "shell.qml")
	if got := strings.TrimSpace(readRestartFile(env.qsLog)); got != wantQS {
		t.Fatalf("quickshell log = %q, want %q", got, wantQS)
	}
	if sysLog := readRestartFile(env.sysLog); !strings.Contains(sysLog, "--user stop dunst.service|unset|unset") {
		t.Fatalf("fallback did not stop dunst: %q", sysLog)
	}

	// No Hyprland signature: hyprctl is skipped, fallback still runs.
	_ = os.Remove(env.hyprLog)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	if err := Run([]string{"restart"}); err != nil {
		t.Fatal(err)
	}
	if got := readRestartFile(env.hyprLog); got != "" {
		t.Fatalf("hyprctl called without signature: %q", got)
	}

	// exec failure is reported.
	execProcess = func(path string, argv, env []string) error {
		return errors.New("exec failed")
	}
	if err := Run([]string{"restart"}); err == nil || exitCode(err) != 1 {
		t.Fatalf("exec failure = %v code=%d", err, exitCode(err))
	}
}
