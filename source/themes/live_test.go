package themes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLiveDirStateListWarm(t *testing.T) {
	se := newSwitchTestEnv(t)
	live := liveDir()
	out, err := captureRun([]string{"live", "dir"})
	if err != nil || strings.TrimSpace(out) != live {
		t.Fatalf("live dir = %q err=%v", out, err)
	}
	if fi, err := os.Stat(live); err != nil || !fi.IsDir() {
		t.Fatalf("live dir not created: %v", err)
	}
	out, err = captureRun([]string{"live", "state"})
	if err != nil || out != "" {
		t.Fatalf("empty live state = %q err=%v", out, err)
	}

	a := filepath.Join(live, "a.webm")
	b := filepath.Join(live, "b.MKV")
	z := filepath.Join(live, "z.mp4")
	writeWall(t, a, "a", 1700000000)
	writeWall(t, b, "b", 1700000000)
	writeWall(t, z, "z", 1700000000)
	writeWall(t, filepath.Join(live, "notes.txt"), "txt", 1700000000)
	writeWall(t, filepath.Join(thumbDir(), "a.jpg"), "poster-a", 1700000001)
	writeWall(t, filepath.Join(thumbDir(), "b.jpg"), "stale-b", 1699999999)
	state := filepath.Join(se.env.home, ".config/hypr/wallpaper.conf")
	if err := os.WriteFile(state, []byte("$wallpaper = /old\n$live = "+z+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"live", "list"})
	if err != nil {
		t.Fatal(err)
	}
	want := "a|" + filepath.Join(thumbDir(), "a.jpg") + "|no|" + a + "\n" +
		"b||no|" + b + "\n" +
		"z||yes|" + z + "\n"
	if out != want {
		t.Fatalf("live list:\n%s\nwant:\n%s", out, want)
	}
	out, err = captureRun([]string{"live", "state"})
	if err != nil || strings.TrimSpace(out) != z {
		t.Fatalf("live state = %q err=%v", out, err)
	}

	// Warm generates a middle-frame poster and reuses it when fresh.
	se2 := newSwitchTestEnv(t)
	c := filepath.Join(liveDir(), "c.mp4")
	writeWall(t, c, "vid", 1700000000)
	t.Setenv("FAKE_FFPROBE_DUR", "10.0")
	out, err = captureRun([]string{"live", "warm"})
	if err != nil || out != "" {
		t.Fatalf("warm = %q err=%v", out, err)
	}
	poster := filepath.Join(thumbDir(), "c.jpg")
	wantFF := "-loglevel error -y -ss 5.0 -i " + c +
		" -frames:v 1 -vf scale=1100:-1 -q:v 5 " + poster
	if got := strings.TrimSpace(readFile(se2.env.ffmpegLog)); got != wantFF {
		t.Fatalf("warm ffmpeg = %q, want %q", got, wantFF)
	}
	if _, err := os.Stat(poster); err != nil {
		t.Fatalf("poster missing: %v", err)
	}
	_ = os.Remove(se2.env.ffmpegLog)
	// Mark the poster newer than the video so warm skips it.
	ts := time.Unix(1800000000, 0)
	if err := os.Chtimes(poster, ts, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun([]string{"live", "warm"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(se2.env.ffmpegLog); got != "" {
		t.Fatalf("fresh poster regenerated: %q", got)
	}
}

func TestLiveSetAndStop(t *testing.T) {
	se := newSwitchTestEnv(t)
	wall := filepath.Join(se.env.home, ".config/hypr/wallpaper", "still.jpg")
	writeWall(t, wall, "img", 1700000000)
	vid := filepath.Join(liveDir(), "vid.mp4")
	writeWall(t, vid, "video", 1700000000)
	state := filepath.Join(se.env.home, ".config/hypr/wallpaper.conf")
	if err := os.WriteFile(state, []byte("$wallpaper = "+wall+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"live", "set", "vid"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(se.pkillLog); got != "-x hyprpaper\n-x mpvpaper\n" {
		t.Fatalf("set pkill log = %q", got)
	}
	if len(se.sleeps) != 1 || se.sleeps[0] != 200*time.Millisecond {
		t.Fatalf("set sleeps = %v", se.sleeps)
	}
	opts := "loop-file=inf keep-open=yes no-audio hwdec=auto-safe vo=gpu"
	wantMPV := "-f -p -l background -o " + opts + " eDP-1 " + vid + "\n" +
		"-f -p -l background -o " + opts + " DP-1 " + vid + "\n"
	if got := readFile(se.mpvLog); got != wantMPV {
		t.Fatalf("mpvpaper log = %q, want %q", got, wantMPV)
	}
	wantState := "# This file is written automatically when the wallpaper changes.\n" +
		"# Hyprland does not include it: changing the picture must not touch the config.\n" +
		"$wallpaper = " + wall + "\n$live = " + vid + "\n"
	if got := readFile(state); got != wantState {
		t.Fatalf("state = %q, want %q", got, wantState)
	}
	out, err := captureRun([]string{"live", "state"})
	if err != nil || strings.TrimSpace(out) != vid {
		t.Fatalf("state command = %q err=%v", out, err)
	}

	// Stop kills mpvpaper, removes $live, and restores the still wallpaper.
	_ = os.Remove(se.pkillLog)
	_ = os.Remove(se.hyprLog)
	if err := Run([]string{"live", "stop"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(se.pkillLog); got != "-x mpvpaper\n" {
		t.Fatalf("stop pkill log = %q", got)
	}
	stateText := readFile(state)
	if strings.Contains(stateText, "$live") || !strings.Contains(stateText, "$wallpaper = "+wall+"\n") {
		t.Fatalf("stop state = %q", stateText)
	}
	if _, err := os.Stat(filepath.Join(se.env.home, ".config/hypr/hyprpaper.conf")); err != nil {
		t.Fatalf("stop did not restore static background: %v", err)
	}

	// Missing argument, missing video, and unknown subcommand fail.
	for _, args := range [][]string{
		{"live", "set"},
		{"live", "set", "missing"},
		{"live", "bogus"},
	} {
		if _, err := captureRun(args); err == nil {
			t.Fatalf("%v should fail", args)
		}
	}
}
