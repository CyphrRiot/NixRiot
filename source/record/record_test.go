package record

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type fakeEnv struct {
	binDir     string
	wfLog      string
	pactlLog   string
	notifyLog  string
	home       string
	runtimeDir string
}

func writeScript(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
}

func setupFakeTools(t *testing.T) *fakeEnv {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for record tests: %v", err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "home")
	runtimeDir := filepath.Join(root, "run")
	if err := os.MkdirAll(home, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		t.Fatal(err)
	}
	env := &fakeEnv{
		binDir:     bin,
		wfLog:      filepath.Join(root, "wf.log"),
		pactlLog:   filepath.Join(root, "pactl.log"),
		notifyLog:  filepath.Join(root, "notify.log"),
		home:       home,
		runtimeDir: runtimeDir,
	}
	micsFile := filepath.Join(root, "mics.json")
	mics := `[
		{"name":"alsa_input.fake","description":"Fake Mic"},
		{"name":"alsa_output.fake.monitor","description":"Monitor","monitor_source_name":"alsa_output.fake"},
		{"name":"panacea_mix.monitor","description":"PanaceaMix","monitor_source_name":"panacea_mix"},
		{"name":"nodev","description":""}
	]`
	if err := os.WriteFile(micsFile, []byte(mics), 0644); err != nil {
		t.Fatal(err)
	}

	writeScript(t, bin, "pactl", "#!"+bash+`
LOG="$FAKE_PACTL_LOG"
case "$1" in
  get-default-sink) echo "fake_sink" ;;
  get-default-source) echo "fake_mic" ;;
  load-module)
    n=$(wc -l < "$LOG" 2>/dev/null || echo 0)
    id=$((100 + n))
    printf 'load %s %s\n' "$2" "$id" >> "$LOG"
    echo "$id"
    ;;
  unload-module)
    printf 'unload %s\n' "$2" >> "$LOG"
    ;;
  -f)
    cat "$FAKE_MICS_FILE"
    ;;
esac
`)
	writeScript(t, bin, "wf-recorder", "#!"+bash+`
printf '%s\n' "$*" >> "$FAKE_WF_LOG"
file=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-f" ]; then file="$a"; fi
  prev="$a"
done
if [ -n "$file" ]; then printf 'fakevideo' > "$file"; fi
trap 'exit 0' INT TERM
while true; do sleep 0.05; done
`)
	writeScript(t, bin, "ffmpeg", "#!"+bash+`
case " $* " in
  *" -encoders "*) echo " V....D libx264 ..."; exit 0 ;;
esac
last=""
for a in "$@"; do last="$a"; done
if [ -n "$last" ]; then printf 'encoded' > "$last"; fi
exit 0
`)
	writeScript(t, bin, "ffprobe", "#!"+bash+`
echo "0"
`)
	writeScript(t, bin, "notify-send", "#!"+bash+`
printf '%s\n' "$*" >> "$FAKE_NOTIFY_LOG"
`)

	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("HOME", home)
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	t.Setenv("FAKE_WF_LOG", env.wfLog)
	t.Setenv("FAKE_PACTL_LOG", env.pactlLog)
	t.Setenv("FAKE_NOTIFY_LOG", env.notifyLog)
	t.Setenv("FAKE_MICS_FILE", micsFile)
	return env
}

func captureRun(args []string) (string, string, error) {
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, _ := os.Pipe()
	rErr, wErr, _ := os.Pipe()
	os.Stdout, os.Stderr = wOut, wErr
	err := Run(args)
	_ = wOut.Close()
	_ = wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	out, _ := io.ReadAll(rOut)
	errOut, _ := io.ReadAll(rErr)
	_ = rOut.Close()
	_ = rErr.Close()
	return string(out), string(errOut), err
}

func TestRecordLifecycle(t *testing.T) {
	env := setupFakeTools(t)
	vidDir := filepath.Join(t.TempDir(), "videos")

	out, _, err := captureRun([]string{
		"start", "30", vidDir, "1", "1", "micdev", "HDMI-A-1", "10,20 300x200",
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	file := strings.TrimSpace(out)
	if !strings.HasPrefix(filepath.Base(file), "nixriot-") || !strings.HasSuffix(file, ".mp4") {
		t.Fatalf("unexpected file name: %q", file)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "fakevideo" {
		t.Fatalf("recording file = %q, err %v", data, err)
	}

	st, ok := readStateFile()
	if !ok {
		t.Fatal("state file missing")
	}
	if st.PID <= 0 || !processAlive(st.PID) || st.File != file || st.Started <= 0 {
		t.Fatalf("bad state: %+v", st)
	}
	if len(st.Modules) != 3 {
		t.Fatalf("modules = %v, want 3", st.Modules)
	}
	if fi, err := os.Stat(statePath()); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("state mode: %v %v", fi, err)
	}

	wfArgs, _ := os.ReadFile(env.wfLog)
	wantParts := []string{"-f " + file, "-r 30", "--audio=panacea_mix.monitor",
		"-o HDMI-A-1", "-g 10,20 300x200", "-c libx264", "preset=veryfast", "crf=23"}
	for _, part := range wantParts {
		if !strings.Contains(string(wfArgs), part) {
			t.Fatalf("wf-recorder args missing %q: %s", part, wfArgs)
		}
	}
	pactlLog, _ := os.ReadFile(env.pactlLog)
	for _, part := range []string{"load module-null-sink", "load module-loopback"} {
		if !strings.Contains(string(pactlLog), part) {
			t.Fatalf("pactl log missing %q: %s", part, pactlLog)
		}
	}

	out, _, err = captureRun([]string{"status"})
	if err != nil || !strings.HasPrefix(out, "rec|") {
		t.Fatalf("status = %q err %v", out, err)
	}
	fields := strings.Split(strings.TrimSpace(out), "|")
	if len(fields) != 5 || fields[4] != file {
		t.Fatalf("status fields = %v", fields)
	}

	if _, _, err := captureRun([]string{"pause"}); err != nil {
		t.Fatalf("pause: %v", err)
	}
	out, _, err = captureRun([]string{"status"})
	if err != nil || !strings.HasPrefix(out, "paused|") {
		t.Fatalf("paused status = %q err %v", out, err)
	}
	if _, _, err := captureRun([]string{"pause"}); err != nil {
		t.Fatalf("resume: %v", err)
	}
	out, _, err = captureRun([]string{"status"})
	if err != nil || !strings.HasPrefix(out, "rec|") {
		t.Fatalf("resumed status = %q err %v", out, err)
	}

	out, _, err = captureRun([]string{"mics"})
	if err != nil {
		t.Fatalf("mics: %v", err)
	}
	if out != "alsa_input.fake|Fake Mic\nnodev|nodev\n" {
		t.Fatalf("mics = %q", out)
	}

	ensure := filepath.Join(t.TempDir(), "new", "dir")
	if _, _, err := captureRun([]string{"ensure-dir", ensure}); err != nil {
		t.Fatalf("ensure-dir: %v", err)
	}
	if fi, err := os.Stat(ensure); err != nil || !fi.IsDir() {
		t.Fatalf("ensure-dir did not create directory: %v", err)
	}
	homeDir := filepath.Join(env.home, "tilde-dir")
	if _, _, err := captureRun([]string{"ensure-dir", "~/tilde-dir"}); err != nil {
		t.Fatalf("ensure-dir ~: %v", err)
	}
	if _, err := os.Stat(homeDir); err != nil {
		t.Fatalf("ensure-dir ~ did not expand: %v", err)
	}

	out, _, err = captureRun([]string{"stop"})
	if err != nil {
		t.Fatalf("stop: %v", err)
	}
	if strings.TrimSpace(out) != file {
		t.Fatalf("stop output = %q, want %q", out, file)
	}
	if _, err := os.Stat(statePath()); !os.IsNotExist(err) {
		t.Fatalf("state file still exists: %v", err)
	}
	if processAlive(st.PID) {
		t.Fatalf("recorder process %d still alive", st.PID)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "encoded" {
		t.Fatalf("finalized file = %q, err %v", data, err)
	}
	if _, err := os.Stat(strings.TrimSuffix(file, ".mp4") + ".tmp.mp4"); !os.IsNotExist(err) {
		t.Fatalf("tmp file remains: %v", err)
	}
	unloaded, _ := os.ReadFile(env.pactlLog)
	if strings.Count(string(unloaded), "unload ") != 3 {
		t.Fatalf("expected 3 unloads: %s", unloaded)
	}

	out, _, err = captureRun([]string{"status"})
	if err != nil || strings.TrimSpace(out) != "idle" {
		t.Fatalf("idle status = %q err %v", out, err)
	}
}

func TestStartAlreadyRecording(t *testing.T) {
	setupFakeTools(t)
	dir := t.TempDir()
	if _, _, err := captureRun([]string{"start", "60", dir, "0", "0"}); err != nil {
		t.Fatal(err)
	}
	_, _, err := captureRun([]string{"start", "60", dir, "0", "0"})
	if err == nil || err.Error() != "already" {
		t.Fatalf("second start err = %v", err)
	}
	if _, _, err := captureRun([]string{"stop"}); err != nil {
		t.Fatal(err)
	}
}

func TestIdleOperations(t *testing.T) {
	setupFakeTools(t)
	for _, cmd := range []string{"pause", "stop"} {
		_, _, err := captureRun([]string{cmd})
		if err == nil || err.Error() != "idle" {
			t.Fatalf("%s idle err = %v", cmd, err)
		}
	}
	if _, _, err := captureRun([]string{"bogus"}); err == nil {
		t.Fatal("bogus command should fail")
	}
	if _, _, err := captureRun([]string{"ensure-dir"}); err == nil {
		t.Fatal("ensure-dir without dir should fail")
	}
}

func TestStatusCleansStaleState(t *testing.T) {
	setupFakeTools(t)
	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		t.Fatal(err)
	}
	st := recState{PID: 99999999, Started: 1, File: "/tmp/gone.mp4", Modules: []string{"42"}}
	data, _ := json.Marshal(st)
	if err := os.WriteFile(statePath(), data, 0600); err != nil {
		t.Fatal(err)
	}
	out, _, err := captureRun([]string{"status"})
	if err != nil || strings.TrimSpace(out) != "idle" {
		t.Fatalf("status = %q err %v", out, err)
	}
	if _, err := os.Stat(statePath()); !os.IsNotExist(err) {
		t.Fatalf("stale state not removed: %v", err)
	}
}

func TestProcessAlive(t *testing.T) {
	if processAlive(0) || processAlive(99999999) {
		t.Fatal("invalid pids should not be alive")
	}
	if !processAlive(os.Getpid()) {
		t.Fatal("current process should be alive")
	}
}

func TestFinalizeNoAudio(t *testing.T) {
	// A fake ffprobe that reports no audio exercises the anullsrc branch.
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash unavailable")
	}
	setupFakeTools(t)
	// Rewrite ffprobe to emit nothing and make ffmpeg record its args.
	ffmpegArgs := filepath.Join(t.TempDir(), "ffmpeg.args")
	writeScript(t, filepath.Join(os.Getenv("PATH")[:strings.Index(os.Getenv("PATH"), ":")], ""), "ffprobe", "#!"+bash+`
cat >/dev/null
`)
	writeScript(t, filepath.Join(os.Getenv("PATH")[:strings.Index(os.Getenv("PATH"), ":")], ""), "ffmpeg", "#!"+bash+`
printf '%s\n' "$*" >> "$FAKE_FFMPEG_ARGS"
last=""
for a in "$@"; do last="$a"; done
if [ -n "$last" ]; then printf 'encoded' > "$last"; fi
`)
	t.Setenv("FAKE_FFMPEG_ARGS", ffmpegArgs)
	file := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(file, []byte("video"), 0644); err != nil {
		t.Fatal(err)
	}
	finalize(file)
	args, _ := os.ReadFile(ffmpegArgs)
	if !strings.Contains(string(args), "anullsrc") {
		t.Fatalf("expected anullsrc args, got: %s", args)
	}
	if data, _ := os.ReadFile(file); string(data) != "encoded" {
		t.Fatalf("finalized content = %q", data)
	}
}

func TestPauseStopsProcess(t *testing.T) {
	setupFakeTools(t)
	dir := t.TempDir()
	if _, _, err := captureRun([]string{"start", "60", dir, "0", "0"}); err != nil {
		t.Fatal(err)
	}
	st, _ := readStateFile()
	if _, _, err := captureRun([]string{"pause"}); err != nil {
		t.Fatal(err)
	}
	// SIGSTOP state shows up as T (stopped) in /proc/<pid>/stat on Linux.
	stat, err := os.ReadFile("/proc/" + strings.TrimSpace(strconv.Itoa(st.PID)) + "/stat")
	if err == nil && len(stat) > 0 {
		// Give the kernel a moment to reflect the stop.
		time.Sleep(50 * time.Millisecond)
		stat, _ = os.ReadFile("/proc/" + strings.TrimSpace(strconv.Itoa(st.PID)) + "/stat")
		fields := strings.Fields(string(stat))
		if len(fields) > 2 && fields[2] != "T" && fields[2] != "t" {
			t.Fatalf("process state = %s, want T", fields[2])
		}
	}
	if _, _, err := captureRun([]string{"stop"}); err != nil {
		t.Fatal(err)
	}
	if processAlive(st.PID) {
		_ = syscall.Kill(st.PID, syscall.SIGKILL)
		t.Fatal("paused process was not stopped")
	}
}
