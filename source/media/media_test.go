package media

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		t.Fatal("bash not initialized for media tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root      string
	bin       string
	home      string
	probeLog  string
	ffmpegLog string
	qsLog     string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for media tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root:      root,
		bin:       filepath.Join(root, "bin"),
		home:      filepath.Join(root, "home"),
		probeLog:  filepath.Join(root, "probe.log"),
		ffmpegLog: filepath.Join(root, "ffmpeg.log"),
		qsLog:     filepath.Join(root, "qs.log"),
	}
	for _, d := range []string{env.bin, env.home} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("FAKE_PROBE_LOG", env.probeLog)
	t.Setenv("FAKE_FFMPEG_LOG", env.ffmpegLog)
	t.Setenv("FAKE_QS_LOG", env.qsLog)
	t.Setenv("FAKE_PROBE_OUT", "1920\n1080\n12.5\n")
	t.Setenv("FAKE_AUDIO", "0")
	t.Setenv("FAKE_COPY_FAIL", "0")
	writeTool(t, env.bin, "ffprobe", `
printf '%s\n' "$*" >> "$FAKE_PROBE_LOG"
case "$*" in
  *"select_streams a"*)
    if [ "$FAKE_AUDIO" = "1" ]; then echo "0"; fi
    ;;
  *"stream=width,height"*)
    printf '%s' "$FAKE_PROBE_OUT"
    ;;
esac
exit 0
`)
	writeTool(t, env.bin, "ffmpeg", `
printf '%s\n' "$*" >> "$FAKE_FFMPEG_LOG"
last=""
for a in "$@"; do last="$a"; done
if [ "$FAKE_COPY_FAIL" = "1" ]; then
  case "$*" in *"-c:v copy"*) exit 1 ;; esac
fi
printf 'out' > "$last"
exit 0
`)
	writeTool(t, env.bin, "qs", `
printf '%s\n' "$*" >> "$FAKE_QS_LOG"
`)
	return env
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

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

func TestProbe(t *testing.T) {
	env := newTestEnv(t)
	out, err := captureRun([]string{"probe", "/some/video.mp4"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "12.5|1920|1080\n" {
		t.Fatalf("probe = %q", out)
	}
	log := strings.TrimSpace(readFile(env.probeLog))
	want := "-v error -select_streams v:0 -show_entries stream=width,height -show_entries format=duration -of default=nw=1:nk=1 /some/video.mp4"
	if log != want {
		t.Fatalf("ffprobe log = %q", log)
	}

	t.Setenv("FAKE_PROBE_OUT", "")
	out, err = captureRun([]string{"probe", "/some/bad.mp4"})
	if err != nil || out != "0|0|0\n" {
		t.Fatalf("empty probe = %q err=%v", out, err)
	}
}

func TestCutNoAudioCopy(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "out")
	out, err := captureRun([]string{"cut", "/media/clip.mp4", "1.00", "2.50", dir})
	if err != nil {
		t.Fatal(err)
	}
	wantOut := filepath.Join(dir, "clip-cut.mp4")
	if strings.TrimSpace(out) != wantOut {
		t.Fatalf("cut output = %q, want %q", out, wantOut)
	}
	if got := readFile(wantOut); got != "out" {
		t.Fatalf("output file = %q", got)
	}
	log := readFile(env.ffmpegLog)
	for _, want := range []string{
		"-v error -y -ss 1.00 -to 2.50 -i /media/clip.mp4",
		"-f lavfi -i anullsrc=channel_layout=stereo:sample_rate=48000",
		"-c:v copy -c:a aac -b:a 96k -shortest",
		"-avoid_negative_ts make_zero -movflags +faststart " + wantOut,
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("ffmpeg args missing %q:\n%s", want, log)
		}
	}
}

func TestCutAudioCopyFallbackAndCollision(t *testing.T) {
	env := newTestEnv(t)
	t.Setenv("FAKE_AUDIO", "1")
	t.Setenv("FAKE_COPY_FAIL", "1")
	dir := filepath.Join(env.root, "out")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "clip-cut.mp4"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{"cut", "/media/clip.mp4", "0", "5", dir})
	if err != nil {
		t.Fatal(err)
	}
	wantOut := filepath.Join(dir, "clip-cut-2.mp4")
	if strings.TrimSpace(out) != wantOut {
		t.Fatalf("collision output = %q, want %q", out, wantOut)
	}
	log := readFile(env.ffmpegLog)
	lines := strings.Split(strings.TrimSpace(log), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected copy then reencode, got %d lines:\n%s", len(lines), log)
	}
	if !strings.Contains(lines[0], "-c:a copy") || strings.Contains(lines[0], "anullsrc") {
		t.Fatalf("first cut invocation = %q", lines[0])
	}
	if !strings.Contains(lines[1], "-c:v libx264 -preset veryfast -crf 20 -pix_fmt yuv420p") ||
		!strings.Contains(lines[1], "-c:a copy") {
		t.Fatalf("fallback invocation = %q", lines[1])
	}
	if got := readFile(wantOut); got != "out" {
		t.Fatalf("fallback output = %q", got)
	}
}

func TestCutCrop(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "out")
	out, err := captureRun([]string{"cut", "/media/clip.mp4", "0", "5", dir, "10", "20", "300", "200"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != filepath.Join(dir, "clip-cut.mp4") {
		t.Fatalf("crop cut output = %q", out)
	}
	log := readFile(env.ffmpegLog)
	for _, want := range []string{
		"-vf crop=300:200:10:20",
		"-c:v libx264 -preset veryfast -crf 20 -pix_fmt yuv420p",
		"-movflags +faststart " + filepath.Join(dir, "clip-cut.mp4"),
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("crop cut args missing %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "-c:v copy") {
		t.Fatalf("crop cut unexpectedly used copy: %s", log)
	}
}

func TestCutTildeDir(t *testing.T) {
	newTestEnv(t)
	out, err := captureRun([]string{"cut", "/media/clip.mp4", "0", "1", "~/clips"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(os.Getenv("HOME"), "clips", "clip-cut.mp4")
	if strings.TrimSpace(out) != want {
		t.Fatalf("tilde output = %q, want %q", out, want)
	}
	if _, err := os.Stat(filepath.Dir(want)); err != nil {
		t.Fatalf("tilde dir not created: %v", err)
	}
}

func TestCropExtensions(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "out")
	out, err := captureRun([]string{"crop", "/media/photo.webp", "1", "2", "30", "40", dir})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != filepath.Join(dir, "photo-crop.webp") {
		t.Fatalf("webp crop output = %q", out)
	}
	log := readFile(env.ffmpegLog)
	if !strings.Contains(log, "-v error -y -i /media/photo.webp -vf crop=30:40:1:2 "+filepath.Join(dir, "photo-crop.webp")) {
		t.Fatalf("webp crop args = %q", log)
	}
	if strings.Contains(log, "-loop") {
		t.Fatalf("webp crop added gif loop: %q", log)
	}

	_ = os.Remove(env.ffmpegLog)
	out, err = captureRun([]string{"crop", "/media/anim.gif", "0", "0", "10", "10", dir})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != filepath.Join(dir, "anim-crop.gif") {
		t.Fatalf("gif crop output = %q", out)
	}
	log = readFile(env.ffmpegLog)
	if !strings.Contains(log, "-vf crop=10:10:0:0 -loop 0 "+filepath.Join(dir, "anim-crop.gif")) {
		t.Fatalf("gif crop args = %q", log)
	}

	_ = os.Remove(env.ffmpegLog)
	out, err = captureRun([]string{"crop", "/media/unknown.xyz", "0", "0", "10", "10", dir})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != filepath.Join(dir, "unknown-crop.png") {
		t.Fatalf("unknown crop output = %q", out)
	}
}

func TestOpen(t *testing.T) {
	env := newTestEnv(t)
	if _, err := captureRun([]string{"open", "file:///home/grendel/My%20Video.mp4"}); err != nil {
		t.Fatalf("open file uri: %v", err)
	}
	want := "-p " + filepath.Join(env.home, ".config/panacea") +
		" ipc call pill media /home/grendel/My Video.mp4"
	if got := strings.TrimSpace(readFile(env.qsLog)); got != want {
		t.Fatalf("qs log = %q, want %q", got, want)
	}

	_ = os.Remove(env.qsLog)
	if _, err := captureRun([]string{"open", "/plain/file.png"}); err != nil {
		t.Fatal(err)
	}
	want = "-p " + filepath.Join(env.home, ".config/panacea") +
		" ipc call pill media /plain/file.png"
	if got := strings.TrimSpace(readFile(env.qsLog)); got != want {
		t.Fatalf("plain qs log = %q, want %q", got, want)
	}

	_, err := captureRun([]string{"open"})
	if err == nil {
		t.Fatal("empty open path should fail")
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("empty open error = %T %v", err, err)
	}
}

func TestRequiredArgsAndUsage(t *testing.T) {
	newTestEnv(t)
	for _, args := range [][]string{
		nil,
		{"bogus"},
		{"probe"},
		{"cut", "/a.mp4", "0"},
		{"crop", "/a.png", "0", "0", "10"},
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
