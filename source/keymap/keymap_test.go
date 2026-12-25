package keymap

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
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root string
	bin  string
	home string
	log  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for keymap tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		home: filepath.Join(root, "home"),
		log:  filepath.Join(root, "tools.log"),
	}
	for _, d := range []string{env.bin, env.home} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("FAKE_LOG", env.log)
	t.Setenv("FAKE_HYPR_FAIL", "0")
	t.Setenv("FAKE_QS_FAIL", "0")
	writeTool(t, env.bin, "hyprctl", `
printf 'hyprctl %s\n' "$*" >> "$FAKE_LOG"
[ "$FAKE_HYPR_FAIL" = "1" ] && exit 1
echo ok
`)
	writeTool(t, env.bin, "qs", `
printf 'qs %s\n' "$*" >> "$FAKE_LOG"
[ "$FAKE_QS_FAIL" = "1" ] && exit 1
exit 0
`)
	return env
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

func TestCaptureOn(t *testing.T) {
	env := newTestEnv(t)
	if err := Run([]string{"capture", "on"}); err != nil {
		t.Fatal(err)
	}
	want := "hyprctl dispatch hl.dsp.submap(\"capture\")\n"
	if got := readFile(env.log); got != want {
		t.Fatalf("log = %q, want %q", got, want)
	}
	if got := readFile(env.log); strings.Contains(got, "qs ") {
		t.Fatalf("capture on called qs: %q", got)
	}

	t.Setenv("FAKE_HYPR_FAIL", "1")
	if err := Run([]string{"capture", "on"}); err == nil || exitCode(err) != 1 {
		t.Fatalf("hyprctl failure = %v code=%d", err, exitCode(err))
	}
}

func TestCaptureOff(t *testing.T) {
	env := newTestEnv(t)
	if err := Run([]string{"capture", "off"}); err != nil {
		t.Fatal(err)
	}
	want := "hyprctl dispatch hl.dsp.submap(\"reset\")\n" +
		"qs -c " + filepath.Join(env.home, ".config/panacea") + " ipc call pill cancelCapture\n"
	if got := readFile(env.log); got != want {
		t.Fatalf("log = %q, want %q", got, want)
	}

	// A hyprctl failure is ignored if qs succeeds.
	_ = os.Remove(env.log)
	t.Setenv("FAKE_HYPR_FAIL", "1")
	if err := Run([]string{"capture", "off"}); err != nil {
		t.Fatalf("hyprctl failure should be ignored: %v", err)
	}
	if got := readFile(env.log); !strings.Contains(got, "qs -c ") {
		t.Fatalf("qs not called after hyprctl failure: %q", got)
	}

	// A qs failure is reported.
	t.Setenv("FAKE_HYPR_FAIL", "0")
	t.Setenv("FAKE_QS_FAIL", "1")
	if err := Run([]string{"capture", "off"}); err == nil || exitCode(err) != 1 {
		t.Fatalf("qs failure = %v code=%d", err, exitCode(err))
	}
}

func TestUsageErrors(t *testing.T) {
	env := newTestEnv(t)
	for _, args := range [][]string{
		nil,
		{"capture"},
		{"capture", "maybe"},
		{"other"},
	} {
		out, err := captureRun(args)
		if err == nil || exitCode(err) != 1 || out != "" {
			t.Fatalf("%v = %q err=%v code=%d", args, out, err, exitCode(err))
		}
	}
	if got := readFile(env.log); got != "" {
		t.Fatalf("invalid args called tools: %q", got)
	}
}
