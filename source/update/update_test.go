package update

import (
	"io"
	"net/http"
	"net/http/httptest"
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
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

func testServer(t *testing.T, version, changelog string, versionStatus int, flakeLock ...string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/VERSION", func(w http.ResponseWriter, r *http.Request) {
		if versionStatus >= 400 {
			http.Error(w, "error", versionStatus)
			return
		}
		_, _ = io.WriteString(w, version)
	})
	mux.HandleFunc("/CHANGELOG.md", func(w http.ResponseWriter, r *http.Request) {
		if changelog == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, changelog)
	})
	mux.HandleFunc("/flake.lock", func(w http.ResponseWriter, r *http.Request) {
		if len(flakeLock) == 0 || flakeLock[0] == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, flakeLock[0])
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func setInstalled(t *testing.T, content string) {
	t.Helper()
	old := installedFile
	path := filepath.Join(t.TempDir(), "VERSION")
	installedFile = path
	t.Cleanup(func() { installedFile = old })
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCheckStates(t *testing.T) {
	cases := []struct {
		name       string
		version    string
		changelog  string
		installed  string
		want       string
		versionSt  int
		closeFirst bool
	}{
		{
			name:      "behind with subject",
			version:   " 4.45 \n",
			changelog: "## 4.45\n\n> the machines\n\n- First bullet\n- Second\n\n## 4.44\n- Old\n",
			installed: "4.44\n",
			want:      "current=4.44\nlatest=4.45\nsubject=First bullet\nstatus=behind\n",
		},
		{
			name:      "current equal",
			version:   "4.44\n",
			changelog: "## 4.44\n- bullet\n",
			installed: "4.44\n",
			want:      "current=4.44\nlatest=4.44\nstatus=current\n",
		},
		{
			name:      "natural current older available",
			version:   "4.9\n",
			installed: "4.44\n",
			want:      "current=4.44\nlatest=4.9\nstatus=current\n",
		},
		{
			name:      "natural behind",
			version:   "4.100\n",
			changelog: "## 4.100\n- big jump\n",
			installed: "4.44\n",
			want:      "current=4.44\nlatest=4.100\nsubject=big jump\nstatus=behind\n",
		},
		{
			name:      "installed newer",
			version:   "4.43\n",
			installed: "4.44",
			want:      "current=4.44\nlatest=4.43\nstatus=current\n",
		},
		{
			name:      "installed missing",
			version:   "4.45",
			installed: "",
			want:      "status=unknown\nlatest=4.45\n",
		},
		{
			name:      "behind without changelog",
			version:   "4.45",
			installed: "4.44",
			want:      "current=4.44\nlatest=4.45\nstatus=behind\n",
		},
		{
			name:      "changelog missing heading",
			version:   "4.45",
			changelog: "## 4.44\n- wrong\n",
			installed: "4.44",
			want:      "current=4.44\nlatest=4.45\nstatus=behind\n",
		},
		{
			name:      "server error",
			version:   "4.45",
			versionSt: 500,
			installed: "4.44",
			want:      "status=offline\nerror=offline\ncurrent=4.44\n",
		},
		{
			name:      "server error no installed",
			version:   "4.45",
			versionSt: 500,
			installed: "",
			want:      "status=offline\nerror=offline\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setInstalled(t, tc.installed)
			srv := testServer(t, tc.version, tc.changelog, tc.versionSt)
			t.Setenv("NIXRIOT_RAW", srv.URL)
			out, err := captureRun([]string{"check"})
			if err != nil || out != tc.want {
				t.Fatalf("check = %q err=%v, want %q", out, err, tc.want)
			}
		})
	}
}

func TestCheckUnreachableAndDefaultArg(t *testing.T) {
	setInstalled(t, "4.44")
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	t.Setenv("NIXRIOT_RAW", url)
	out, err := captureRun(nil)
	want := "status=offline\nerror=offline\ncurrent=4.44\n"
	if err != nil || out != want {
		t.Fatalf("unreachable check = %q err=%v, want %q", out, err, want)
	}

	srv2 := testServer(t, "4.45", "## 4.45\n- Subject\n", 0)
	t.Setenv("NIXRIOT_RAW", srv2.URL)
	out, err = captureRun([]string{""})
	want = "current=4.44\nlatest=4.45\nsubject=Subject\nstatus=behind\n"
	if err != nil || out != want {
		t.Fatalf("empty arg check = %q err=%v, want %q", out, err, want)
	}
}

func TestCheckLongUpdate(t *testing.T) {
	setInstalled(t, "5.12\n")
	oldLock := flakeLockFile
	lockPath := filepath.Join(t.TempDir(), "flake.lock")
	flakeLockFile = lockPath
	t.Cleanup(func() { flakeLockFile = oldLock })
	if err := os.WriteFile(lockPath, []byte(`{"nodes":{"nixpkgs":{"locked":{"rev":"old"}}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	srv := testServer(t, "5.13", "## 5.13\n- Subject\n", 0,
		`{"nodes":{"nixpkgs":{"locked":{"rev":"new"}}}}`)
	t.Setenv("NIXRIOT_RAW", srv.URL)
	out, err := captureRun([]string{"check"})
	want := "current=5.12\nlatest=5.13\nsubject=Subject\nlong=1\nstatus=behind\n"
	if err != nil || out != want {
		t.Fatalf("long update check = %q err=%v, want %q", out, err, want)
	}
	if err := os.WriteFile(lockPath, []byte(`{"nodes":{"nixpkgs":{"locked":{"rev":"new"}}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"check"})
	want = "current=5.12\nlatest=5.13\nsubject=Subject\nstatus=behind\n"
	if err != nil || out != want {
		t.Fatalf("same pin check = %q err=%v, want %q", out, err, want)
	}
}

func TestApplySequence(t *testing.T) {
	oldSleep := sleepFn
	var sleeps []time.Duration
	sleepFn = func(d time.Duration) { sleeps = append(sleeps, d) }
	t.Cleanup(func() { sleepFn = oldSleep })

	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required: %v", err)
	}
	testBash = bash

	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	oldErrorFile := errorFile
	errorFile = filepath.Join(root, "update-error.txt")
	t.Cleanup(func() { errorFile = oldErrorFile })
	t.Setenv("PATH", bin)
	logPath := filepath.Join(root, "systemctl.log")
	statePath := filepath.Join(root, "active-state")
	t.Setenv("FAKE_SYSTEMCTL_LOG", logPath)
	t.Setenv("FAKE_ACTIVE_STATE", statePath)
	t.Setenv("FAKE_START_FAIL", "0")
	t.Setenv("FAKE_ACTIVE_ONCE", "0")
	t.Setenv("FAKE_FAILED", "0")
	writeTool(t, bin, "systemctl", `
printf '%s\n' "$*" >> "$FAKE_SYSTEMCTL_LOG"
case "$1" in
  start)
    [ "$FAKE_START_FAIL" = "1" ] && exit 1
    exit 0 ;;
  is-active)
    if [ "$FAKE_ACTIVE_ONCE" = "1" ]; then
      if [ -f "$FAKE_ACTIVE_STATE" ]; then exit 3; fi
      : > "$FAKE_ACTIVE_STATE"
      exit 0
    fi
    exit 3 ;;
  is-failed)
    [ "$FAKE_FAILED" = "1" ] && exit 0
    exit 1 ;;
esac
exit 1
`)

	readLog := func() string {
		data, _ := os.ReadFile(logPath)
		return string(data)
	}
	reset := func() {
		_ = os.Remove(logPath)
		_ = os.Remove(statePath)
		_ = os.Remove(errorFile)
		sleeps = nil
	}

	// Success with one immediate inactive poll.
	out, err := captureRun([]string{"apply"})
	if err != nil || out != "step=download\nstep=install\nstep=done\n" {
		t.Fatalf("apply = %q err=%v", out, err)
	}
	if len(sleeps) != 1 || sleeps[0] != time.Second {
		t.Fatalf("sleeps = %v", sleeps)
	}
	wantLog := "start nixriot-update.service\nis-active --quiet nixriot-update.service\nis-failed --quiet nixriot-update.service\n"
	if got := readLog(); got != wantLog {
		t.Fatalf("systemctl log = %q, want %q", got, wantLog)
	}

	// Active once, then inactive.
	reset()
	t.Setenv("FAKE_ACTIVE_ONCE", "1")
	out, err = captureRun([]string{"apply"})
	if err != nil || out != "step=download\nstep=install\nstep=done\n" {
		t.Fatalf("active apply = %q err=%v", out, err)
	}
	if len(sleeps) != 2 {
		t.Fatalf("active sleeps = %v", sleeps)
	}
	if got := strings.Count(readLog(), "is-active --quiet nixriot-update.service"); got != 2 {
		t.Fatalf("is-active calls = %d log=%q", got, readLog())
	}

	// Start failure.
	reset()
	t.Setenv("FAKE_ACTIVE_ONCE", "0")
	t.Setenv("FAKE_START_FAIL", "1")
	out, err = captureRun([]string{"apply"})
	if err == nil || err.Error() != "" || exitCode(err) != 1 {
		t.Fatalf("start failure err = %v", err)
	}
	if out != "step=download\nerror=install\n" {
		t.Fatalf("start failure out = %q", out)
	}
	if len(sleeps) != 0 {
		t.Fatalf("start failure slept: %v", sleeps)
	}
	if got := readLog(); got != "start nixriot-update.service\n" {
		t.Fatalf("start failure log = %q", got)
	}

	// Start failure with a saved build error.
	reset()
	t.Setenv("FAKE_START_FAIL", "1")
	if err := os.WriteFile(errorFile, []byte("Cannot build 'ollama-0.40.26.drv'.\nReason: builder failed with exit code 2.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"apply"})
	if err == nil || exitCode(err) != 1 {
		t.Fatalf("saved error err = %v", err)
	}
	if out != "step=download\nerror=Cannot build 'ollama-0.40.26.drv'. Reason: builder failed with exit code 2.\n" {
		t.Fatalf("saved error out = %q", out)
	}

	// Unit failed after start.
	reset()
	t.Setenv("FAKE_START_FAIL", "0")
	t.Setenv("FAKE_FAILED", "1")
	out, err = captureRun([]string{"apply"})
	if err == nil || exitCode(err) != 1 {
		t.Fatalf("failed unit err = %v", err)
	}
	if out != "step=download\nstep=install\nerror=install\n" {
		t.Fatalf("failed unit out = %q", out)
	}
	if len(sleeps) != 1 {
		t.Fatalf("failed unit sleeps = %v", sleeps)
	}
}

func exitCode(err error) int {
	if ec, ok := err.(interface{ ExitCode() int }); ok {
		return ec.ExitCode()
	}
	return -1
}

func TestUsage(t *testing.T) {
	out, err := captureRun([]string{"bogus"})
	if err == nil || exitCode(err) != 1 || out != "" {
		t.Fatalf("bogus = %q err=%v", out, err)
	}
	if err.Error() != "usage: nixriot update check|apply" {
		t.Fatalf("usage error = %q", err.Error())
	}
}
