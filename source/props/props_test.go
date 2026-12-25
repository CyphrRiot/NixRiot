package props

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

func parseProps(out string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			m[parts[0]] = parts[1]
		}
	}
	return m
}

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		t.Fatal("bash not initialized for props tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

func newTestEnv(t *testing.T) (root, bin string) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for props tests: %v", err)
	}
	testBash = bash
	root = t.TempDir()
	bin = filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("FAKE_FILE_MIME", "text/plain")
	return root, bin
}

func TestHumanSize(t *testing.T) {
	cases := map[int64]string{
		0:          "0B",
		607:        "607B",
		1023:       "1023B",
		1024:       "1.0KB",
		1536:       "1.5KB",
		4096:       "4.0KB",
		52624:      "52KB",
		1048576:    "1.0MB",
		11534336:   "11MB",
		1073741824: "1.0GB",
	}
	for n, want := range cases {
		if got := humanSize(n); got != want {
			t.Fatalf("humanSize(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestMissingPath(t *testing.T) {
	newTestEnv(t)
	for _, args := range [][]string{nil, {}, {filepath.Join(t.TempDir(), "nope")}} {
		out, err := captureRun(args)
		if err == nil {
			t.Fatalf("%v should fail", args)
		}
		if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
			t.Fatalf("%v error = %T %v", args, err, err)
		}
		if out != "error\tno such file\n" {
			t.Fatalf("%v output = %q", args, out)
		}
	}
}

func TestDirectoryProps(t *testing.T) {
	root, _ := newTestEnv(t)
	dir := filepath.Join(root, "folder with space")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt", ".hidden"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dir, 0750); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	p := parseProps(out)
	if p["name"] != "folder with space" || p["path"] != dir {
		t.Fatalf("name/path = %q / %q", p["name"], p["path"])
	}
	if p["kind"] != "inode/directory" {
		t.Fatalf("kind = %q", p["kind"])
	}
	if p["items"] != "3" {
		t.Fatalf("items = %q, want 3", p["items"])
	}
	if p["perms"] != "drwxr-x---" {
		t.Fatalf("perms = %q", p["perms"])
	}
	if p["size_bytes"] == "" || p["size_human"] == "" || p["modified"] == "" {
		t.Fatalf("missing stat fields: %v", p)
	}
	if !strings.Contains(p["owner"], ":") {
		t.Fatalf("owner = %q", p["owner"])
	}
	if _, ok := p["created"]; ok {
		t.Fatalf("created should be absent without stat tool: %v", p)
	}
	if _, ok := p["resolution"]; ok {
		t.Fatalf("directory should not have resolution: %v", p)
	}
}

func TestRegularFileAndStatBirth(t *testing.T) {
	root, bin := newTestEnv(t)
	file := filepath.Join(root, "note.txt")
	if err := os.WriteFile(file, []byte("hello"), 0640); err != nil {
		t.Fatal(err)
	}
	writeTool(t, bin, "file", `
printf '%s\n' "$*" >> "$FAKE_FILE_LOG"
printf '%s\n' "$FAKE_FILE_MIME"
`)
	writeTool(t, bin, "stat", `printf '2026-12-24 21:00:00.123456789 -0800\n'`)
	t.Setenv("FAKE_FILE_LOG", filepath.Join(root, "file.log"))
	t.Setenv("FAKE_FILE_MIME", "text/plain")

	out, err := captureRun([]string{file})
	if err != nil {
		t.Fatal(err)
	}
	p := parseProps(out)
	if p["name"] != "note.txt" || p["path"] != file || p["kind"] != "text/plain" {
		t.Fatalf("basic props = %v", p)
	}
	if p["size_bytes"] != "5" || p["size_human"] != "5B" {
		t.Fatalf("size = %q / %q", p["size_bytes"], p["size_human"])
	}
	if p["perms"] != "-rw-r-----" {
		t.Fatalf("perms = %q", p["perms"])
	}
	if p["created"] != "2026-12-24 21:00:00" {
		t.Fatalf("created = %q", p["created"])
	}
	if !strings.Contains(p["modified"], "-") || strings.Contains(p["modified"], ".") {
		t.Fatalf("modified = %q", p["modified"])
	}
	log, _ := os.ReadFile(os.Getenv("FAKE_FILE_LOG"))
	if strings.TrimSpace(string(log)) != "-b --mime-type "+file {
		t.Fatalf("file log = %q", log)
	}
	if _, ok := p["resolution"]; ok {
		t.Fatalf("text file should not have resolution")
	}
}

func TestMediaMetadata(t *testing.T) {
	root, bin := newTestEnv(t)
	writeTool(t, bin, "file", `printf '%s\n' "$FAKE_FILE_MIME"`)
	writeTool(t, bin, "ffprobe", `
printf '%s\n' "$*" >> "$FAKE_FFPROBE_LOG"
case "$*" in
  *"stream=width,height"*) printf '%s\n' "$FAKE_WH" ;;
  *"format=duration"*) printf '%s\n' "$FAKE_DUR" ;;
esac
`)
	t.Setenv("FAKE_FFPROBE_LOG", filepath.Join(root, "ffprobe.log"))
	t.Setenv("FAKE_WH", "1920x1080")
	t.Setenv("FAKE_DUR", "12.345000")

	cases := []struct {
		mime    string
		wantRes bool
		wantDur bool
	}{
		{"image/png", true, false},
		{"video/mp4", true, true},
		{"audio/flac", false, true},
		{"text/plain", false, false},
	}
	for _, tc := range cases {
		file := filepath.Join(root, "media-"+strings.ReplaceAll(tc.mime, "/", "_"))
		if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FAKE_FILE_MIME", tc.mime)
		_ = os.Remove(os.Getenv("FAKE_FFPROBE_LOG"))
		out, err := captureRun([]string{file})
		if err != nil {
			t.Fatalf("%s: %v", tc.mime, err)
		}
		p := parseProps(out)
		if p["kind"] != tc.mime {
			t.Fatalf("%s kind = %q", tc.mime, p["kind"])
		}
		res, hasRes := p["resolution"]
		dur, hasDur := p["duration"]
		if hasRes != tc.wantRes || (hasRes && res != "1920x1080") {
			t.Fatalf("%s resolution = %q, has=%v", tc.mime, res, hasRes)
		}
		if hasDur != tc.wantDur || (hasDur && dur != "12.345000") {
			t.Fatalf("%s duration = %q, has=%v", tc.mime, dur, hasDur)
		}
		log, _ := os.ReadFile(os.Getenv("FAKE_FFPROBE_LOG"))
		if tc.wantRes || tc.wantDur {
			if len(log) == 0 {
				t.Fatalf("%s did not call ffprobe", tc.mime)
			}
		} else if len(log) != 0 {
			t.Fatalf("%s called ffprobe: %q", tc.mime, log)
		}
		if tc.wantDur && !strings.Contains(string(log), "format=duration") {
			t.Fatalf("%s ffprobe log = %q", tc.mime, log)
		}
	}
}

func TestMissingTools(t *testing.T) {
	root, _ := newTestEnv(t)
	file := filepath.Join(root, "unknown.bin")
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{file})
	if err != nil {
		t.Fatal(err)
	}
	p := parseProps(out)
	if p["kind"] != "unknown" {
		t.Fatalf("kind without file tool = %q", p["kind"])
	}
	if _, ok := p["resolution"]; ok {
		t.Fatalf("resolution without ffprobe: %v", p)
	}
	if _, ok := p["created"]; ok {
		t.Fatalf("created without stat: %v", p)
	}
}
