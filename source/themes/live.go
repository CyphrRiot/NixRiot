package themes

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func liveDir() string {
	return filepath.Join(wallpaperDir(), "live")
}

func saveLive(v string) {
	state := stateFilePath()
	_ = os.MkdirAll(filepath.Dir(state), 0755)
	var b strings.Builder
	b.WriteString("# This file is written automatically when the wallpaper changes.\n")
	b.WriteString("# Hyprland does not include it: changing the picture must not touch the config.\n")
	b.WriteString("$wallpaper = " + currentWallpaper() + "\n")
	if v != "" {
		b.WriteString("$live = " + v + "\n")
	}
	_ = os.WriteFile(state, []byte(b.String()), 0644)
}

func liveVideos() []string {
	entries, err := os.ReadDir(liveDir())
	if err != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() || !entry.Type().IsRegular() {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".mp4", ".webm", ".mkv", ".mov":
			out = append(out, filepath.Join(liveDir(), entry.Name()))
		}
	}
	sort.Strings(out)
	return out
}

func resolveVideo(name string) (string, error) {
	name = expandTilde(name)
	if fi, err := os.Stat(name); err == nil && fi.Mode().IsRegular() {
		return name, nil
	}
	entries, err := os.ReadDir(liveDir())
	if err != nil {
		return "", fmt.Errorf("not found")
	}
	prefix := strings.ToLower(name) + "."
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasPrefix(strings.ToLower(entry.Name()), prefix) {
			return filepath.Join(liveDir(), entry.Name()), nil
		}
	}
	return "", fmt.Errorf("not found")
}

func livePoster(src string) (string, error) {
	base := filepath.Base(src)
	name := shellStem(base) + ".jpg"
	dst := filepath.Join(thumbDir(), name)
	srcInfo, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	if fi, err := os.Stat(dst); err == nil && fi.Mode().IsRegular() && !srcInfo.ModTime().After(fi.ModTime()) {
		return dst, nil
	}
	_ = os.MkdirAll(thumbDir(), 0755)
	durOut, _ := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration",
		"-of", "default=nw=1:nk=1", src).Output()
	dur, _ := strconv.ParseFloat(strings.TrimSpace(string(durOut)), 64)
	pos := "0"
	if dur > 2 {
		pos = fmt.Sprintf("%.1f", dur/2)
	}
	cmd := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-ss", pos, "-i", src,
		"-frames:v", "1", "-vf", "scale=1100:-1", "-q:v", "5", dst)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return dst, nil
}

func setLive(vid string) error {
	for _, name := range []string{"hyprpaper", "mpvpaper"} {
		cmd := exec.Command("pkill", "-x", name)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}
	sleepFn(200 * time.Millisecond)
	opts := "loop-file=inf keep-open=yes no-audio hwdec=auto-safe vo=gpu"
	names := monitorNames()
	if len(names) == 0 {
		names = []string{"*"}
	}
	for _, m := range names {
		cmd := exec.Command("mpvpaper", "-f", "-p", "-l", "background", "-o", opts, m, vid)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}
	saveLive(vid)
	return nil
}

func runLive(args []string) error {
	_ = os.MkdirAll(liveDir(), 0755)
	sub := arg(args, 0)
	switch sub {
	case "dir":
		fmt.Println(liveDir())
		return nil
	case "state":
		if state := liveState(); state != "" {
			fmt.Println(state)
		}
		return nil
	case "list":
		current := liveState()
		for _, v := range liveVideos() {
			name := shellStem(filepath.Base(v))
			act := "no"
			if v == current {
				act = "yes"
			}
			poster := ""
			p := filepath.Join(thumbDir(), name+".jpg")
			if pi, err := os.Stat(p); err == nil && pi.Mode().IsRegular() {
				if vi, err := os.Stat(v); err == nil && !vi.ModTime().After(pi.ModTime()) {
					poster = p
				}
			}
			fmt.Printf("%s|%s|%s|%s\n", name, poster, act, v)
		}
		return nil
	case "warm":
		for _, v := range liveVideos() {
			_, _ = livePoster(v)
		}
		return nil
	case "set":
		target := arg(args, 1)
		if target == "" {
			return &exitError{code: 1}
		}
		vid, err := resolveVideo(target)
		if err != nil {
			fmt.Fprintf(os.Stderr, "video not found: %s\n", target)
			return &exitError{code: 1}
		}
		return setLive(vid)
	case "stop":
		cmd := exec.Command("pkill", "-x", "mpvpaper")
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
		saveLive("")
		_ = restoreWall()
		return nil
	default:
		return &exitError{
			msg:  "usage: nixriot themes live dir|list|set <video>|stop|state|warm",
			code: 1,
		}
	}
}
