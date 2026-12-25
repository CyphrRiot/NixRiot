package themes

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

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		t.Fatal("bash not initialized for themes tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root      string
	bin       string
	home      string
	cache     string
	ffmpegLog string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for themes tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root:      root,
		bin:       filepath.Join(root, "bin"),
		home:      filepath.Join(root, "home"),
		cache:     filepath.Join(root, "cache"),
		ffmpegLog: filepath.Join(root, "ffmpeg.log"),
	}
	for _, d := range []string{env.bin, env.home, env.cache} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_CACHE_HOME", env.cache)
	t.Setenv("FAKE_FFMPEG_LOG", env.ffmpegLog)
	t.Setenv("FAKE_FFMPEG_FAIL", "0")
	writeTool(t, env.bin, "ffmpeg", `
printf '%s\n' "$*" >> "$FAKE_FFMPEG_LOG"
last=""
for a in "$@"; do last="$a"; done
if [ "$FAKE_FFMPEG_FAIL" = "1" ]; then exit 1; fi
printf 'thumb' > "$last"
exit 0
`)
	return env
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func writeWall(t *testing.T, path, content string, mtime int64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	ts := time.Unix(mtime, 0)
	if err := os.Chtimes(path, ts, ts); err != nil {
		t.Fatal(err)
	}
}

func TestThumbAndCacheReuse(t *testing.T) {
	env := newTestEnv(t)
	src := filepath.Join(env.root, "wall", "pic.webp")
	writeWall(t, src, "one", 1700000000)
	out, err := captureRun([]string{"thumbs", "thumb", src})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(env.cache, "nixriot", "thumbs", "pic-1700000000-3.jpg")
	if strings.TrimSpace(out) != want {
		t.Fatalf("thumb output = %q, want %q", out, want)
	}
	if got := readFile(want); got != "thumb" {
		t.Fatalf("thumb file = %q", got)
	}
	log := strings.TrimSpace(readFile(env.ffmpegLog))
	wantArgs := "-loglevel error -y -i " + src + " -vf scale=1100:-1 -q:v 5 " + want
	if log != wantArgs {
		t.Fatalf("ffmpeg args = %q, want %q", log, wantArgs)
	}

	// Cached thumb is reused without another ffmpeg call.
	_ = os.Remove(env.ffmpegLog)
	out, err = captureRun([]string{"thumbs", "thumb", src})
	if err != nil || strings.TrimSpace(out) != want {
		t.Fatalf("cached output = %q err=%v", out, err)
	}
	if got := readFile(env.ffmpegLog); got != "" {
		t.Fatalf("cache hit ran ffmpeg: %q", got)
	}

	// Size change creates a new cache key.
	writeWall(t, src, "longer", 1700000000)
	out, err = captureRun([]string{"thumbs", "thumb", src})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "pic-1700000000-6.jpg") {
		t.Fatalf("size invalidation output = %q", out)
	}

	// Mtime change creates a new cache key.
	writeWall(t, src, "longer", 1700000100)
	out, err = captureRun([]string{"thumbs", "thumb", src})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "pic-1700000100-6.jpg") {
		t.Fatalf("mtime invalidation output = %q", out)
	}
}

func TestLockbg(t *testing.T) {
	env := newTestEnv(t)
	src := filepath.Join(env.root, "wall", "video.mp4")
	writeWall(t, src, "clip", 1700000000)
	out, err := captureRun([]string{"thumbs", "lockbg", src})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(env.cache, "nixriot", "lockbg", "video-1700000000-4.jpg")
	if strings.TrimSpace(out) != want {
		t.Fatalf("lockbg output = %q, want %q", out, want)
	}
	log := strings.TrimSpace(readFile(env.ffmpegLog))
	if !strings.Contains(log, "-vf scale='min(1920,iw)':-2 -q:v 2 "+want) {
		t.Fatalf("lockbg ffmpeg args = %q", log)
	}
}

func TestPath(t *testing.T) {
	env := newTestEnv(t)
	src := filepath.Join(env.root, "wall", "pic.webp")
	writeWall(t, src, "one", 1700000000)
	out, err := captureRun([]string{"thumbs", "path", src})
	if err == nil || out != "" {
		t.Fatalf("path before thumb = %q err=%v", out, err)
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("path error = %T %v", err, err)
	}
	if _, err := captureRun([]string{"thumbs", "thumb", src}); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"thumbs", "path", src})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(env.cache, "nixriot", "thumbs", "pic-1700000000-3.jpg")
	if strings.TrimSpace(out) != want {
		t.Fatalf("path output = %q, want %q", out, want)
	}
	if _, err := captureRun([]string{"thumbs", "path", filepath.Join(env.root, "missing.webp")}); err == nil {
		t.Fatal("missing file path should fail")
	}
}

func TestAllDepthCleanup(t *testing.T) {
	env := newTestEnv(t)
	walls := filepath.Join(env.home, ".config/hypr/wallpaper")
	writeWall(t, filepath.Join(walls, "a.webp"), "a", 1700000000)
	writeWall(t, filepath.Join(walls, "custom/b.PNG"), "bb", 1700000001)
	writeWall(t, filepath.Join(walls, "custom/skip.txt"), "txt", 1700000002)
	writeWall(t, filepath.Join(walls, "custom/sub/c.jpg"), "ccc", 1700000003)
	cache := filepath.Join(env.cache, "nixriot", "thumbs")
	if err := os.MkdirAll(cache, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "stale.jpg"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "live.gif"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}

	out, err := captureRun([]string{"thumbs", "all"})
	if err != nil || out != "" {
		t.Fatalf("all output = %q err=%v", out, err)
	}
	aDst := filepath.Join(cache, "a-1700000000-1.jpg")
	bDst := filepath.Join(cache, "b-1700000001-2.jpg")
	cDst := filepath.Join(cache, "c-1700000003-3.jpg")
	if _, err := os.Stat(aDst); err != nil {
		t.Fatalf("a thumb missing: %v", err)
	}
	if _, err := os.Stat(bDst); err != nil {
		t.Fatalf("b thumb missing: %v", err)
	}
	if _, err := os.Stat(cDst); !os.IsNotExist(err) {
		t.Fatalf("depth 3 thumb should not be created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cache, "stale.jpg")); !os.IsNotExist(err) {
		t.Fatalf("stale thumb not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cache, "live.gif")); err != nil {
		t.Fatalf("non-jpg cache file removed: %v", err)
	}
	log := strings.TrimSpace(readFile(env.ffmpegLog))
	if lines := strings.Split(log, "\n"); len(lines) != 2 {
		t.Fatalf("expected 2 ffmpeg calls, got %d:\n%s", len(lines), log)
	}
}

func TestFailuresAndUsage(t *testing.T) {
	env := newTestEnv(t)
	src := filepath.Join(env.root, "wall", "pic.webp")
	writeWall(t, src, "one", 1700000000)
	t.Setenv("FAKE_FFMPEG_FAIL", "1")
	out, err := captureRun([]string{"thumbs", "thumb", src})
	if err == nil || out != "" {
		t.Fatalf("failed thumb = %q err=%v", out, err)
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("thumb error = %T %v", err, err)
	}
	out, err = captureRun([]string{"thumbs", "lockbg", src})
	if err == nil || out != "" {
		t.Fatalf("failed lockbg = %q err=%v", out, err)
	}
	if _, err := captureRun([]string{"thumbs", "thumb", filepath.Join(env.root, "missing")}); err == nil {
		t.Fatal("missing source should fail")
	}
	cache := filepath.Join(env.cache, "nixriot", "thumbs")
	if err := os.MkdirAll(cache, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "stale.jpg"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := captureRun([]string{"thumbs", "all"}); err != nil || out != "" {
		t.Fatalf("all with failed thumbs = %q err=%v", out, err)
	}
	if _, err := os.Stat(filepath.Join(cache, "stale.jpg")); !os.IsNotExist(err) {
		t.Fatalf("stale not cleaned when source failed: %v", err)
	}

	for _, args := range [][]string{
		nil,
		{"bogus"},
		{"thumbs"},
		{"thumbs", "bogus"},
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
