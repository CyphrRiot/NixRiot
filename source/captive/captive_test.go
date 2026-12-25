package captive

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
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
	if testBash == "" {
		t.Fatal("bash not initialized for captive tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root      string
	bin       string
	notifyLog string
	openLog   string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for captive tests: %v", err)
	}
	testBash = bash
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	env := &testEnv{
		root:      root,
		bin:       bin,
		notifyLog: filepath.Join(root, "notify.log"),
		openLog:   filepath.Join(root, "open.log"),
	}
	t.Setenv("PATH", bin)
	t.Setenv("FAKE_NOTIFY_LOG", env.notifyLog)
	t.Setenv("FAKE_OPEN_LOG", env.openLog)
	t.Setenv("FAKE_NOTIFY_OUT", "open")
	t.Setenv("PANACEA_CAPTIVE_TITLE", "")
	t.Setenv("PANACEA_CAPTIVE_BODY", "")
	t.Setenv("PANACEA_CAPTIVE_BTN", "")
	oldURL, oldAttempts, oldDelay, oldTimeout := probeURL, probeAttempts, probeDelay, probeTimeout
	probeAttempts, probeDelay, probeTimeout = 2, time.Millisecond, 500*time.Millisecond
	t.Cleanup(func() {
		probeURL, probeAttempts, probeDelay, probeTimeout = oldURL, oldAttempts, oldDelay, oldTimeout
	})
	writeTool(t, bin, "notify-send", `
printf 'arg:%s\n' "$@" >> "$FAKE_NOTIFY_LOG"
printf '%s\n' "$FAKE_NOTIFY_OUT"
`)
	writeTool(t, bin, "xdg-open", `
printf '%s\n' "$1" >> "$FAKE_OPEN_LOG"
`)
	return env
}

func readLog(path string) string {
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
	return readLog(path)
}

func TestSuccess204(t *testing.T) {
	env := newTestEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	probeURL = srv.URL

	out, err := captureRun([]string{"HomeWiFi"})
	if err != nil || out != "" {
		t.Fatalf("out = %q err=%v", out, err)
	}
	if got := readLog(env.notifyLog); got != "" {
		t.Fatalf("unexpected notification: %q", got)
	}
	if got := readLog(env.openLog); got != "" {
		t.Fatalf("unexpected xdg-open: %q", got)
	}
}

func TestRedirectPortalAndOpen(t *testing.T) {
	env := newTestEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://portal.example/login", http.StatusFound)
	}))
	defer srv.Close()
	probeURL = srv.URL

	out, err := captureRun([]string{"HotelWiFi"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "http://portal.example/login\n" {
		t.Fatalf("stdout = %q", out)
	}
	notify := readLog(env.notifyLog)
	for _, want := range []string{
		"arg:-a\narg:Wi-Fi\n",
		"arg:-i\narg:network-wireless\n",
		"arg:-u\narg:critical\n",
		"arg:-A\narg:open=Sign in\n",
		"arg:Network sign-in required\n",
		"arg:HotelWiFi \u2014 Open the sign-in page to get internet access\n",
	} {
		if !strings.Contains(notify, want) {
			t.Fatalf("notify log missing %q:\n%s", want, notify)
		}
	}
	if got := waitForFile(t, env.openLog); strings.TrimSpace(got) != "http://portal.example/login" {
		t.Fatalf("xdg-open log = %q", got)
	}
}

func TestDismissedAndFallback(t *testing.T) {
	env := newTestEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	probeURL = srv.URL
	t.Setenv("FAKE_NOTIFY_OUT", "")
	t.Setenv("PANACEA_CAPTIVE_TITLE", "Title")
	t.Setenv("PANACEA_CAPTIVE_BODY", "Body")
	t.Setenv("PANACEA_CAPTIVE_BTN", "Go")

	out, err := captureRun(nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != defaultPortalURL+"\n" {
		t.Fatalf("fallback stdout = %q", out)
	}
	notify := readLog(env.notifyLog)
	for _, want := range []string{"arg:open=Go\n", "arg:Title\n", "arg:Body\n"} {
		if !strings.Contains(notify, want) {
			t.Fatalf("notify log missing %q:\n%s", want, notify)
		}
	}
	if got := readLog(env.openLog); got != "" {
		t.Fatalf("dismissed notification opened URL: %q", got)
	}
}

func TestUnreachable(t *testing.T) {
	env := newTestEnv(t)
	probeURL = "http://127.0.0.1:1/"
	probeAttempts = 2
	probeDelay = time.Millisecond
	probeTimeout = 200 * time.Millisecond

	out, err := captureRun([]string{"x"})
	if err != nil || out != "" {
		t.Fatalf("out = %q err=%v", out, err)
	}
	if got := readLog(env.notifyLog); got != "" {
		t.Fatalf("unreachable notified: %q", got)
	}
}

func TestRetryThen204(t *testing.T) {
	newTestEnv(t)
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&count, 1)
		if n == 1 {
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
					return
				}
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	probeURL = srv.URL
	probeAttempts = 3
	probeDelay = time.Millisecond

	out, err := captureRun([]string{"retry"})
	if err != nil || out != "" {
		t.Fatalf("out = %q err=%v", out, err)
	}
	if got := atomic.LoadInt32(&count); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}
