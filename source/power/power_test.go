package power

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

type fakeEnv struct {
	log   string
	state string
}

func setupFakeBusctl(t *testing.T) *fakeEnv {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for power tests: %v", err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	env := &fakeEnv{
		log:   filepath.Join(root, "busctl.log"),
		state: filepath.Join(root, "profile"),
	}
	script := "#!" + bash + `
printf '%s\n' "$*" >> "$FAKE_POWER_LOG"
if [ "$1" = "--system" ] && [ "$2" = "get-property" ]; then
  if [ "$FAKE_POWER_GET_FAIL" = "1" ]; then exit 1; fi
  if [ -f "$FAKE_POWER_STATE" ]; then
    IFS= read -r p < "$FAKE_POWER_STATE"
    printf 's "%s"\n' "$p"
  fi
  exit 0
fi
if [ "$1" = "--system" ] && [ "$2" = "set-property" ]; then
  if [ "$FAKE_POWER_REJECT" = "1" ]; then exit 1; fi
  if [ "$FAKE_POWER_STICKY" = "1" ]; then exit 0; fi
  printf '%s' "$8" > "$FAKE_POWER_STATE"
fi
exit 0
`
	if err := os.WriteFile(filepath.Join(bin, "busctl"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("FAKE_POWER_LOG", env.log)
	t.Setenv("FAKE_POWER_STATE", env.state)
	t.Setenv("FAKE_POWER_GET_FAIL", "0")
	t.Setenv("FAKE_POWER_REJECT", "0")
	t.Setenv("FAKE_POWER_STICKY", "0")
	return env
}

func writeState(t *testing.T, env *fakeEnv, profile string) {
	t.Helper()
	if err := os.WriteFile(env.state, []byte(profile), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestGetProfile(t *testing.T) {
	env := setupFakeBusctl(t)
	writeState(t, env, "balanced")
	out, err := captureRun([]string{"profile", "get"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "balanced\n" {
		t.Fatalf("get = %q", out)
	}
	log, _ := os.ReadFile(env.log)
	want := "--system get-property net.hadess.PowerProfiles /net/hadess/PowerProfiles net.hadess.PowerProfiles ActiveProfile"
	if strings.TrimSpace(string(log)) != want {
		t.Fatalf("log = %q, want %q", log, want)
	}

	// A failed read prints nothing and exits 0, like the old script.
	t.Setenv("FAKE_POWER_GET_FAIL", "1")
	out, err = captureRun([]string{"profile", "get"})
	if err != nil || out != "" {
		t.Fatalf("failed get = %q err=%v", out, err)
	}
}

func TestSetProfile(t *testing.T) {
	env := setupFakeBusctl(t)
	writeState(t, env, "balanced")
	out, err := captureRun([]string{"profile", "set", "performance"})
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if out != "" {
		t.Fatalf("set output = %q", out)
	}
	state, _ := os.ReadFile(env.state)
	if string(state) != "performance" {
		t.Fatalf("state = %q", state)
	}
	log, _ := os.ReadFile(env.log)
	if !strings.Contains(string(log), "--system set-property net.hadess.PowerProfiles /net/hadess/PowerProfiles net.hadess.PowerProfiles ActiveProfile s performance") {
		t.Fatalf("log missing set:\n%s", log)
	}
	if !strings.Contains(string(log), "get-property") {
		t.Fatalf("set did not poll profile:\n%s", log)
	}
}

func TestSetInvalidProfile(t *testing.T) {
	env := setupFakeBusctl(t)
	writeState(t, env, "balanced")
	_, err := captureRun([]string{"profile", "set", "turbo"})
	if err == nil {
		t.Fatal("invalid profile should fail")
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("error = %T %v", err, err)
	}
	if log, err := os.ReadFile(env.log); err == nil && len(log) > 0 {
		t.Fatalf("invalid profile called busctl: %q", log)
	}
}

func TestSetRejected(t *testing.T) {
	env := setupFakeBusctl(t)
	writeState(t, env, "balanced")
	t.Setenv("FAKE_POWER_REJECT", "1")
	_, err := captureRun([]string{"profile", "set", "balanced"})
	if err == nil {
		t.Fatal("rejected set should fail")
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("error = %T %v", err, err)
	}
}

func TestSetTimeout(t *testing.T) {
	env := setupFakeBusctl(t)
	writeState(t, env, "balanced")
	t.Setenv("FAKE_POWER_STICKY", "1")
	oldAttempts, oldInterval := pollAttempts, pollInterval
	pollAttempts, pollInterval = 2, time.Millisecond
	t.Cleanup(func() { pollAttempts, pollInterval = oldAttempts, oldInterval })

	_, err := captureRun([]string{"profile", "set", "performance"})
	if err == nil {
		t.Fatal("sticky profile should fail")
	}
	if err.Error() != "Power profile did not change to performance" {
		t.Fatalf("error = %q", err.Error())
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("error = %T %v", err, err)
	}
}

func TestUsage(t *testing.T) {
	setupFakeBusctl(t)
	for _, args := range [][]string{
		nil,
		{"profile"},
		{"profile", "bogus"},
		{"profile", "set"},
		{"bogus", "get"},
	} {
		_, err := captureRun(args)
		if err == nil {
			t.Fatalf("%v should fail", args)
		}
		if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
			t.Fatalf("%v error = %T %v", args, err, err)
		}
	}
}
