package browser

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

func writeDesktop(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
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
			t.Fatalf("bash required for browser tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		home: filepath.Join(root, "home"),
		log:  filepath.Join(root, "xdg.log"),
	}
	for _, d := range []string{env.bin, env.home} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	oldFixed := fixedAppDirs
	fixedAppDirs = nil
	t.Cleanup(func() { fixedAppDirs = oldFixed })
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", "")
	t.Setenv("FAKE_LOG", env.log)
	t.Setenv("FAKE_SETTINGS_VALUE", "firefox.desktop")
	t.Setenv("FAKE_MIME_VALUE", "firefox.desktop")
	t.Setenv("FAKE_SETTINGS_FAIL", "0")
	t.Setenv("FAKE_SETTINGS_SET_FAIL", "0")
	t.Setenv("FAKE_MIME_QUERY_FAIL", "0")
	t.Setenv("FAKE_MIME_SET_FAIL", "0")
	writeTool(t, env.bin, "xdg-settings", `
if [ "$1" = "get" ]; then
  if [ "$FAKE_SETTINGS_FAIL" = "1" ]; then exit 1; fi
  printf '%s\n' "$FAKE_SETTINGS_VALUE"
  exit 0
fi
printf '%s\n' "$*" >> "$FAKE_LOG"
if [ "$1" = "set" ] && [ "$FAKE_SETTINGS_SET_FAIL" = "1" ]; then exit 1; fi
exit 0
`)
	writeTool(t, env.bin, "xdg-mime", `
if [ "$1" = "query" ]; then
  if [ "$FAKE_MIME_QUERY_FAIL" = "1" ]; then exit 1; fi
  printf '%s\n' "$FAKE_MIME_VALUE"
  exit 0
fi
printf '%s\n' "$*" >> "$FAKE_LOG"
if [ "$FAKE_MIME_SET_FAIL" = "1" ]; then exit 1; fi
exit 0
`)
	return env
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestProfilesScanAndSort(t *testing.T) {
	env := newTestEnv(t)
	userDir := filepath.Join(env.home, ".local/share/applications")
	sysShare := filepath.Join(env.root, "sys", "share")
	sysDir := filepath.Join(sysShare, "applications")
	t.Setenv("XDG_DATA_DIRS", sysShare)

	writeDesktop(t, userDir, "firefox.desktop", "[Desktop Entry]\nName=Firefox\nCategories=Network;WebBrowser;\n")
	writeDesktop(t, userDir, "hidden.desktop", "[Desktop Entry]\nName=Hidden\nNoDisplay=true\nCategories=WebBrowser;\n")
	writeDesktop(t, userDir, "broken.desktop", "Not a desktop file\n")
	writeDesktop(t, userDir, "dup.desktop", "[Desktop Entry]\nName=User Dupe\nCategories=WebBrowser;\n")
	writeDesktop(t, userDir, "zed.desktop", "[Desktop Entry]\nName: Zed\nMimeType=x-scheme-handler/https;\n")
	writeDesktop(t, filepath.Join(env.home, ".local/share/flatpak/exports/share/applications"), "flat.desktop", "[Desktop Entry]\nName=Flat Browser\nCategories=WebBrowser;\n")
	writeDesktop(t, sysDir, "dup.desktop", "[Desktop Entry]\nName=System Dupe\nCategories=WebBrowser;\n")
	writeDesktop(t, sysDir, "firefox.desktop", "[Desktop Entry]\nName=System Firefox\nCategories=WebBrowser;\n")
	writeDesktop(t, sysDir, "brave.desktop", "[Desktop Entry]\nName=Brave\nCategories=Network;\nMimeType=text/html;x-scheme-handler/https;\n")
	writeDesktop(t, sysDir, "mystery.desktop", "[Desktop Entry]\nCategories=WebBrowser;\n")

	out, err := captureRun([]string{"profiles"})
	if err != nil {
		t.Fatal(err)
	}
	want := "brave.desktop|Brave\n" +
		"firefox.desktop|Firefox\n" +
		"flat.desktop|Flat Browser\n" +
		"mystery.desktop|mystery.desktop\n" +
		"dup.desktop|User Dupe\n" +
		"zed.desktop|Zed\n"
	if out != want {
		t.Fatalf("profiles output:\n%s\nwant:\n%s", out, want)
	}
}

func TestProfilesXDGDataHomeAndContinuation(t *testing.T) {
	env := newTestEnv(t)
	xdgHome := filepath.Join(env.root, "xdgdata")
	t.Setenv("XDG_DATA_HOME", xdgHome)
	writeDesktop(t, filepath.Join(xdgHome, "applications"), "one.desktop",
		"[DEFAULT]\nCategories=WebBrowser;\n[Desktop Entry]\nName=One\n")
	writeDesktop(t, filepath.Join(env.home, ".local/share/applications"), "two.desktop",
		"[Desktop Entry]\nName=Two\nCategories=Network;\n  WebBrowser\n")
	writeDesktop(t, filepath.Join(env.home, ".local/share/applications"), "three.desktop",
		"[Desktop Entry]\nName=NoBrowser\nCategories=Office;\n")

	out, err := captureRun([]string{"profiles"})
	if err != nil {
		t.Fatal(err)
	}
	want := "one.desktop|One\ntwo.desktop|Two\n"
	if out != want {
		t.Fatalf("profiles output = %q, want %q", out, want)
	}
}

func TestGetDefaultAndFallback(t *testing.T) {
	newTestEnv(t)
	t.Setenv("FAKE_SETTINGS_VALUE", "firefox.desktop")
	out, err := captureRun([]string{"get"})
	if err != nil || out != "firefox.desktop\n" {
		t.Fatalf("get = %q err=%v", out, err)
	}

	t.Setenv("FAKE_SETTINGS_FAIL", "1")
	t.Setenv("FAKE_MIME_VALUE", "brave.desktop")
	out, err = captureRun([]string{"get"})
	if err != nil || out != "brave.desktop\n" {
		t.Fatalf("fallback get = %q err=%v", out, err)
	}

	t.Setenv("FAKE_MIME_QUERY_FAIL", "1")
	out, err = captureRun([]string{"get"})
	if err == nil || out != "" {
		t.Fatalf("failed get = %q err=%v", out, err)
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("failed get error = %v", err)
	}
}

func TestSetDefault(t *testing.T) {
	env := newTestEnv(t)
	if _, err := captureRun([]string{"set", "firefox.desktop"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(readFile(env.log)), "\n")
	if len(lines) != 1+len(mimeTypes) {
		t.Fatalf("xdg log lines = %v", lines)
	}
	if lines[0] != "set default-web-browser firefox.desktop" {
		t.Fatalf("first call = %q", lines[0])
	}
	for i, m := range mimeTypes {
		want := "default firefox.desktop " + m
		if lines[i+1] != want {
			t.Fatalf("mime call %d = %q, want %q", i, lines[i+1], want)
		}
	}

	// xdg-settings failure is ignored when xdg-mime succeeds.
	_ = os.Remove(env.log)
	t.Setenv("FAKE_SETTINGS_SET_FAIL", "1")
	if _, err := captureRun([]string{"set", "brave.desktop"}); err != nil {
		t.Fatalf("settings failure should be ignored: %v", err)
	}

	// The last xdg-mime failure is reported.
	t.Setenv("FAKE_MIME_SET_FAIL", "1")
	if _, err := captureRun([]string{"set", "brave.desktop"}); err == nil {
		t.Fatal("mime failure should fail")
	}

	// Missing or non-desktop argument is rejected before running tools.
	_ = os.Remove(env.log)
	for _, args := range [][]string{{"set"}, {"set", "firefox"}, {"bogus"}, nil} {
		if _, err := captureRun(args); err == nil {
			t.Fatalf("%v should fail", args)
		}
	}
	if readFile(env.log) != "" {
		t.Fatalf("invalid arguments ran tools: %q", readFile(env.log))
	}
}
