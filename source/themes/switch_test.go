package themes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type switchTestEnv struct {
	env       *testEnv
	proc      string
	sddm      string
	hyprLog   string
	setsidLog string
	pkillLog  string
	mpvLog    string
	sleeps    []time.Duration
}

func newSwitchTestEnv(t *testing.T) *switchTestEnv {
	t.Helper()
	base := newTestEnv(t)
	se := &switchTestEnv{
		env:       base,
		proc:      filepath.Join(base.root, "proc"),
		sddm:      filepath.Join(base.root, "sddm"),
		hyprLog:   filepath.Join(base.root, "hyprctl.log"),
		setsidLog: filepath.Join(base.root, "setsid.log"),
		pkillLog:  filepath.Join(base.root, "pkill.log"),
		mpvLog:    filepath.Join(base.root, "mpvpaper.log"),
	}
	for _, d := range []string{se.proc} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeTool(t, base.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPRCTL_LOG"
if [ "$FAKE_HYPRCTL_FAIL" = "1" ]; then exit 1; fi
case "$1" in
  monitors) printf '%s' "$FAKE_MONITORS" ;;
esac
exit 0
`)
	writeTool(t, base.bin, "hyprpaper", `
printf '%s\n' "${FAKE_HYPRPAPER_VERSION:-0.7.0}"
`)
	writeTool(t, base.bin, "setsid", `
printf '%s\n' "$*" >> "$FAKE_SETSID_LOG"
exit 0
`)
	writeTool(t, base.bin, "pkill", `
printf '%s\n' "$*" >> "$FAKE_PKILL_LOG"
exit 0
`)
	writeTool(t, base.bin, "mpvpaper", `
printf '%s\n' "$*" >> "$FAKE_MPV_LOG"
exit 0
`)
	writeTool(t, base.bin, "ffprobe", `
printf '%s\n' "${FAKE_FFPROBE_DUR:-10.0}"
`)
	t.Setenv("FAKE_HYPRCTL_LOG", se.hyprLog)
	t.Setenv("FAKE_SETSID_LOG", se.setsidLog)
	t.Setenv("FAKE_PKILL_LOG", se.pkillLog)
	t.Setenv("FAKE_MPV_LOG", se.mpvLog)
	t.Setenv("FAKE_FFPROBE_DUR", "10.0")
	t.Setenv("FAKE_MONITORS", `[{"name":"eDP-1"},{"name":"DP-1"}]`)
	t.Setenv("FAKE_HYPRCTL_FAIL", "0")
	t.Setenv("FAKE_HYPRPAPER_VERSION", "0.7.0")

	oldProc, oldSddm, oldSleep := procRoot, sddmDir, sleepFn
	procRoot, sddmDir = se.proc, se.sddm
	sleepFn = func(d time.Duration) { se.sleeps = append(se.sleeps, d) }
	t.Cleanup(func() {
		procRoot, sddmDir, sleepFn = oldProc, oldSddm, oldSleep
	})
	return se
}

func (se *switchTestEnv) writeProc(t *testing.T, pid, name string) {
	t.Helper()
	dir := filepath.Join(se.proc, pid)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(name+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestSwitchOldFormatAndNameResolution(t *testing.T) {
	se := newSwitchTestEnv(t)
	walls := filepath.Join(se.env.home, ".config/hypr/wallpaper")
	wall := filepath.Join(walls, "pic.webp")
	writeWall(t, wall, "img", 1700000000)
	if err := Run([]string{"set", "pic"}); err != nil {
		t.Fatal(err)
	}
	wantState := "# This file is written automatically when the wallpaper changes.\n" +
		"# Hyprland does not include it: changing the picture must not touch the config.\n" +
		"$wallpaper = " + wall + "\n"
	if got := readFile(filepath.Join(se.env.home, ".config/hypr/wallpaper.conf")); got != wantState {
		t.Fatalf("wallpaper.conf = %q, want %q", got, wantState)
	}
	wantHP := "preload = " + wall + "\n" +
		"wallpaper = eDP-1," + wall + "\n" +
		"wallpaper = DP-1," + wall + "\n" +
		"splash = false\nipc = on\n"
	if got := readFile(filepath.Join(se.env.home, ".config/hypr/hyprpaper.conf")); got != wantHP {
		t.Fatalf("hyprpaper.conf = %q, want %q", got, wantHP)
	}
	wantHypr := "monitors -j\n" +
		"hyprpaper preload " + wall + "\n" +
		"monitors -j\n" +
		"hyprpaper wallpaper eDP-1," + wall + "\n" +
		"hyprpaper wallpaper DP-1," + wall + "\n"
	if got := readFile(se.hyprLog); got != wantHypr {
		t.Fatalf("hyprctl log = %q, want %q", got, wantHypr)
	}
	if got := strings.TrimSpace(readFile(se.setsidLog)); got != "hyprpaper" {
		t.Fatalf("setsid log = %q", got)
	}
	if len(se.sleeps) != 1 || se.sleeps[0] != time.Second {
		t.Fatalf("sleeps = %v", se.sleeps)
	}
	if got := readFile(se.pkillLog); got != "" {
		t.Fatalf("pkill called unexpectedly: %q", got)
	}
	if got := readFile(se.env.ffmpegLog); got != "" {
		t.Fatalf("ffmpeg called without sddm dir: %q", got)
	}
}

func TestSwitchNewFormatExistingProcessesAndLiveState(t *testing.T) {
	se := newSwitchTestEnv(t)
	se.writeProc(t, "123", "hyprpaper")
	se.writeProc(t, "456", "mpvpaper")
	walls := filepath.Join(se.env.home, ".config/hypr/wallpaper")
	wall := filepath.Join(walls, "new.jpg")
	writeWall(t, wall, "img", 1700000000)
	conf := filepath.Join(se.env.home, ".config/hypr/wallpaper.conf")
	if err := os.WriteFile(conf, []byte("$wallpaper = old\n$live = /old/video.mp4\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_HYPRPAPER_VERSION", "0.8.1")
	t.Setenv("FAKE_MONITORS", `[{"name":"eDP-1"}]`)
	if err := Run([]string{"set", wall}); err != nil {
		t.Fatal(err)
	}
	wantHP := "wallpaper {\n" +
		"    monitor =\n" +
		"    path = " + wall + "\n" +
		"    fit_mode = cover\n" +
		"}\n" +
		"splash = false\nipc = on\n"
	if got := readFile(filepath.Join(se.env.home, ".config/hypr/hyprpaper.conf")); got != wantHP {
		t.Fatalf("hyprpaper.conf = %q, want %q", got, wantHP)
	}
	if got := strings.TrimSpace(readFile(se.pkillLog)); got != "-x mpvpaper" {
		t.Fatalf("pkill log = %q", got)
	}
	if got := readFile(se.setsidLog); got != "" {
		t.Fatalf("hyprpaper already running but setsid called: %q", got)
	}
	if len(se.sleeps) != 0 {
		t.Fatalf("sleeps = %v", se.sleeps)
	}
	wantHypr := "hyprpaper preload " + wall + "\n" +
		"monitors -j\n" +
		"hyprpaper wallpaper eDP-1," + wall + "\n"
	if got := readFile(se.hyprLog); got != wantHypr {
		t.Fatalf("hyprctl log = %q, want %q", got, wantHypr)
	}
	state := readFile(conf)
	if strings.Contains(state, "$live") || !strings.Contains(state, "$wallpaper = "+wall+"\n") {
		t.Fatalf("state = %q", state)
	}

	// A live state alone also kills mpvpaper even with no process entry.
	se2 := newSwitchTestEnv(t)
	wall2 := filepath.Join(se2.env.home, ".config/hypr/wallpaper", "w.png")
	writeWall(t, wall2, "img", 1700000000)
	if err := os.WriteFile(filepath.Join(se2.env.home, ".config/hypr/wallpaper.conf"),
		[]byte("$wallpaper = old\n$live = /old/v.mp4\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"set", wall2}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(se2.pkillLog)); got != "-x mpvpaper" {
		t.Fatalf("live-state pkill log = %q", got)
	}
}

func TestSwitchRestore(t *testing.T) {
	se := newSwitchTestEnv(t)
	walls := filepath.Join(se.env.home, ".config/hypr/wallpaper")
	conf := filepath.Join(se.env.home, ".config/hypr/wallpaper.conf")
	live := filepath.Join(se.env.home, "Videos/bg.mp4")
	writeWall(t, live, "vid", 1700000000)
	if err := os.MkdirAll(filepath.Dir(conf), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(conf, []byte("$wallpaper = "+filepath.Join(walls, "old.jpg")+"\n$live = ~/Videos/bg.mp4\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"restore"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(se.pkillLog); !strings.Contains(got, "-x hyprpaper") ||
		!strings.Contains(got, "-x mpvpaper") {
		t.Fatalf("live restore pkill log = %q", got)
	}
	mpv := readFile(se.mpvLog)
	if !strings.Contains(mpv, "-f -p -l background -o loop-file=inf keep-open=yes no-audio hwdec=auto-safe vo=gpu eDP-1 "+live) ||
		!strings.Contains(mpv, "DP-1 "+live) {
		t.Fatalf("live restore mpvpaper log = %q", mpv)
	}
	if got := readFile(filepath.Join(se.env.home, ".config/hypr/wallpaper.conf")); !strings.Contains(got, "$live = "+live+"\n") {
		t.Fatalf("live restore state = %q", got)
	}
	if len(se.sleeps) != 1 || se.sleeps[0] != 200*time.Millisecond {
		t.Fatalf("live restore sleeps = %v", se.sleeps)
	}

	// Static restore uses current wallpaper.
	se2 := newSwitchTestEnv(t)
	walls2 := filepath.Join(se2.env.home, ".config/hypr/wallpaper")
	wall := filepath.Join(walls2, "cur.jpg")
	writeWall(t, wall, "img", 1700000000)
	if err := os.WriteFile(filepath.Join(se2.env.home, ".config/hypr/wallpaper.conf"),
		[]byte("$wallpaper = "+wall+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"restore"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(se2.env.home, ".config/hypr/hyprpaper.conf")); err != nil {
		t.Fatalf("restore did not write hyprpaper.conf: %v", err)
	}

	// No current state picks the first root image.
	se3 := newSwitchTestEnv(t)
	walls3 := filepath.Join(se3.env.home, ".config/hypr/wallpaper")
	writeWall(t, filepath.Join(walls3, "b.jpg"), "b", 1700000000)
	first := filepath.Join(walls3, "a.png")
	writeWall(t, first, "a", 1700000000)
	if err := Run([]string{"restore"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(filepath.Join(se3.env.home, ".config/hypr/wallpaper.conf")); !strings.Contains(got, "$wallpaper = "+first+"\n") {
		t.Fatalf("restore default state = %q", got)
	}

	// Nothing to restore.
	newSwitchTestEnv(t)
	if err := Run([]string{"restore"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("restore empty = %v", err)
	}
}

func TestSwitchSDDMAndErrors(t *testing.T) {
	se := newSwitchTestEnv(t)
	if err := os.MkdirAll(se.sddm, 0755); err != nil {
		t.Fatal(err)
	}
	wall := filepath.Join(se.env.home, ".config/hypr/wallpaper", "w.webp")
	writeWall(t, wall, "img", 1700000000)
	if err := Run([]string{"set", wall}); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(se.sddm, "sddm-bg.jpg")
	want := "-y -loglevel error -i " + wall +
		" -vf scale=1280:-1,gblur=sigma=28,eq=saturation=0.9 -frames:v 1 " + dst
	if got := strings.TrimSpace(readFile(se.env.ffmpegLog)); got != want {
		t.Fatalf("ffmpeg log = %q, want %q", got, want)
	}
	fi, err := os.Stat(dst)
	if err != nil || fi.Mode().Perm() != 0644 {
		t.Fatalf("sddm bg mode=%v err=%v", fi, err)
	}

	if err := Run([]string{"set"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("set missing arg = %v", err)
	}
	if err := Run([]string{"set", "does-not-exist"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("set missing target = %v", err)
	}
}
