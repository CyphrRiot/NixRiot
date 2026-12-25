package audio

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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

func setupFakePactl(t *testing.T) (logPath string) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash required for audio tests: %v", err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "pactl.log")
	listFile := filepath.Join(dir, "output.txt")
	script := "#!/" + bash + `
printf '%s\n' "$*" >> "$FAKE_PACTL_LOG"
if [ "$1" = "list" ] && [ "$2" = "sink-inputs" ]; then
  if [ "$FAKE_PACTL_FAIL" = "1" ]; then exit 1; fi
  cat "$FAKE_PACTL_LIST"
fi
`
	if err := os.WriteFile(filepath.Join(bin, "pactl"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("FAKE_PACTL_LOG", log)
	t.Setenv("FAKE_PACTL_LIST", listFile)
	t.Setenv("FAKE_PACTL_FAIL", "0")
	return log
}

func setPactlList(t *testing.T, content string) {
	t.Helper()
	path := os.Getenv("FAKE_PACTL_LIST")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestParseAndCleanStreams(t *testing.T) {
	t.Setenv("FAKE_PACTL_FAIL", "0")
	sample := `Sink Input #41
	Driver: PipeWire
	Mute: no
	Volume: front-left: 65536 / 100% / 0.00 dB,   front-right: 65536 / 100% / 0.00 dB
	        balance 0.00
	application.name = "Firefox"
	application.icon_name = "firefox"
	application.process.binary = "firefox"
	device.description = "Playback stream"
	node.name = "alsa_playback.firefox"
	media.name = "Playback Stream"
	window.title = "YouTube"

Sink Input #42
	Mute: yes
	Volume: front-left: 32768 / 50% / -18.06 dB,   front-right: 32768 / 50% / -18.06 dB
	application.name = ""
	device.description = ""
	node.name = ""
	application.process.binary = "my-player"

Sink Input #43
	Mute: no
	Volume: front-left: 16384 / 25% / -36.12 dB
	application.name = "cava"
	node.name = "cava"
	application.process.binary = "cava"

Sink Input #44
	Mute: no
	Volume: front-left: 32768 / 50% / -18.06 dB
	application.name = "Speech Dispatcher"
	node.name = "speech-dispatcher"
	application.process.binary = "speech-dispatcher"

Sink Input #45
	Mute: no
	Volume: front-left: 32768 / 40% / -24.00 dB
	application.name = "Playback Stream"
	device.description = "alsa playback"
	node.name = "node-only"
	application.icon_name = "fallback-icon"
`
	inputs := parseSinkInputs(sample)
	if len(inputs) != 5 {
		t.Fatalf("parsed %d inputs, want 5", len(inputs))
	}
	got := cleanStreams(inputs)
	want := []Stream{
		{
			ID: 41, Name: "Firefox", Binary: "firefox", Icon: "firefox",
			Muted: false, Volume: 1.0, VolumePct: 100,
		},
		{
			ID: 42, Name: "My Player", Binary: "my-player", Icon: "",
			Muted: true, Volume: 0.5, VolumePct: 50,
		},
		{
			ID: 45, Name: "node-only", Binary: "node-only", Icon: "fallback-icon",
			Muted: false, Volume: 0.4, VolumePct: 40,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cleaned streams:\n got %#v\nwant %#v", got, want)
	}
}

func TestListStreamsJSON(t *testing.T) {
	logPath := setupFakePactl(t)
	sample := `Sink Input #7
	Mute: no
	Volume: front-left: 65536 / 75% / 0.00 dB
	application.name = "mpv"
	application.icon_name = "mpv"
	application.process.binary = "mpv"
	node.name = "playback"
`
	setPactlList(t, sample)
	out, err := captureRun([]string{"streams", "list"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var got []Stream
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	want := []Stream{{
		ID: 7, Name: "mpv", Binary: "mpv", Icon: "mpv",
		Muted: false, Volume: 0.75, VolumePct: 75,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	log, _ := os.ReadFile(logPath)
	if strings.TrimSpace(string(log)) != "list sink-inputs" {
		t.Fatalf("pactl log = %q", log)
	}
}

func TestListEmptyAndFailure(t *testing.T) {
	setupFakePactl(t)
	setPactlList(t, "")
	out, err := captureRun([]string{"streams", "list"})
	if err != nil {
		t.Fatalf("list empty: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty list = %q", out)
	}

	t.Setenv("FAKE_PACTL_FAIL", "1")
	out, err = captureRun([]string{"streams", "list"})
	if err != nil {
		t.Fatalf("list failure: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Fatalf("failed list = %q", out)
	}
}

func TestStreamActions(t *testing.T) {
	logPath := setupFakePactl(t)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"streams", "set-volume", "41", "55"}, "set-sink-input-volume 41 55%"},
		{[]string{"streams", "toggle-mute", "41"}, "set-sink-input-mute 41 toggle"},
		{[]string{"streams", "set-mute", "41", "yes"}, "set-sink-input-mute 41 yes"},
	}
	for _, tc := range cases {
		if _, err := captureRun(tc.args); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
	}
	log, _ := os.ReadFile(logPath)
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) != len(cases) {
		t.Fatalf("pactl log = %q", log)
	}
	for i, tc := range cases {
		if lines[i] != tc.want {
			t.Fatalf("line %d = %q, want %q", i, lines[i], tc.want)
		}
	}

	// Missing arguments are no-ops and do not call pactl.
	_ = os.Remove(logPath)
	for _, args := range [][]string{
		{"streams", "set-volume", "41"},
		{"streams", "toggle-mute"},
		{"streams", "set-mute", "41"},
	} {
		if _, err := captureRun(args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if data, err := os.ReadFile(logPath); err == nil && len(data) > 0 {
		t.Fatalf("no-op actions called pactl: %q", data)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"bogus"},
		{"streams", "bogus"},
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
