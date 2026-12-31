package themes

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	procRoot  = "/proc"
	sddmDir   = "/var/lib/nixriot/greeter"
	sleepFn   = time.Sleep
	versionRe = regexp.MustCompile(`[0-9]+\.[0-9]+\.[0-9]+`)
)

func expandTilde(path string) string {
	if strings.HasPrefix(path, "~") {
		home, _ := os.UserHomeDir()
		return home + path[1:]
	}
	return path
}

func stateFilePath() string {
	return homePath(".config/hypr/wallpaper.conf")
}

func processRunning(name string) bool {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(procRoot, entry.Name(), "comm"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(data)) == name {
			return true
		}
	}
	return false
}

func liveState() string {
	data, err := os.ReadFile(stateFilePath())
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "$live") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			return ""
		}
		return strings.Trim(line[idx+1:], " ")
	}
	return ""
}

func hasLiveState() bool {
	data, err := os.ReadFile(stateFilePath())
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "$live") {
			return true
		}
	}
	return false
}

func resolveWallTarget(name string) (string, error) {
	name = expandTilde(name)
	if fi, err := os.Stat(name); err == nil && fi.Mode().IsRegular() {
		return name, nil
	}
	root := wallpaperDir()
	var found string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || found != "" || path == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil
		}
		depth := strings.Count(rel, string(os.PathSeparator)) + 1
		if d.IsDir() {
			if depth >= 2 {
				return filepath.SkipDir
			}
			return nil
		}
		if depth > 2 || !d.Type().IsRegular() {
			return nil
		}
		base := filepath.Base(path)
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
			if strings.EqualFold(base, name+ext) {
				found = path
				return filepath.SkipAll
			}
		}
		return nil
	})
	if found == "" {
		return "", fmt.Errorf("not found")
	}
	return found, nil
}

func restoreWall() error {
	live := expandTilde(liveState())
	if live != "" {
		if fi, err := os.Stat(live); err == nil && fi.Mode().IsRegular() {
			return setLive(live)
		}
	}
	wall := expandTilde(currentWallpaper())
	if wall == "" {
		root := wallpaperDir()
		entries, _ := os.ReadDir(root)
		var names []string
		for _, entry := range entries {
			if entry.IsDir() || !entry.Type().IsRegular() {
				continue
			}
			ext := filepath.Ext(entry.Name())
			if ext == ".jpg" || ext == ".png" || ext == ".webp" {
				names = append(names, filepath.Join(root, entry.Name()))
			}
		}
		sort.Strings(names)
		if len(names) > 0 {
			wall = names[0]
		}
	}
	if wall == "" {
		fmt.Fprintln(os.Stderr, "wallpaper not found: --restore")
		return &exitError{code: 1}
	}
	if fi, err := os.Stat(wall); err != nil || !fi.Mode().IsRegular() {
		fmt.Fprintln(os.Stderr, "wallpaper not found: --restore")
		return &exitError{code: 1}
	}
	if err := applyWall(wall); err != nil {
		return &exitError{code: 1}
	}
	return nil
}

func setWall(target string) error {
	if target == "" {
		return &exitError{code: 1}
	}
	wall, err := resolveWallTarget(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wallpaper not found: %s\n", target)
		return &exitError{code: 1}
	}
	wall = expandTilde(wall)
	if fi, err := os.Stat(wall); err != nil || !fi.Mode().IsRegular() {
		fmt.Fprintf(os.Stderr, "wallpaper not found: %s\n", target)
		return &exitError{code: 1}
	}
	if err := applyWall(wall); err != nil {
		return &exitError{code: 1}
	}
	return nil
}

func hyprpaperNewFormat() bool {
	out, err := exec.Command("hyprpaper", "--version").Output()
	if err != nil {
		return false
	}
	v := versionRe.FindString(string(out))
	if v == "" {
		return false
	}
	parts := strings.Split(v, ".")
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return false
	}
	return major > 0 || minor >= 8
}

func monitorNames() []string {
	out, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return nil
	}
	var mons []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(out, &mons); err != nil {
		return nil
	}
	names := make([]string, 0, len(mons))
	for _, m := range mons {
		if m.Name != "" {
			names = append(names, m.Name)
		}
	}
	return names
}

func applyWall(wall string) error {
	state := stateFilePath()
	if hasLiveState() || processRunning("mpvpaper") {
		cmd := exec.Command("pkill", "-x", "mpvpaper")
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}

	_ = os.MkdirAll(filepath.Dir(state), 0755)
	stateText := "# This file is written automatically when the wallpaper changes.\n" +
		"# Hyprland does not include it: changing the picture must not touch the config.\n" +
		"$wallpaper = " + wall + "\n"
	if err := os.WriteFile(state, []byte(stateText), 0644); err != nil {
		return err
	}

	var hp strings.Builder
	if hyprpaperNewFormat() {
		hp.WriteString("wallpaper {\n")
		hp.WriteString("    monitor =\n")
		hp.WriteString("    path = " + wall + "\n")
		hp.WriteString("    fit_mode = cover\n")
		hp.WriteString("}\n")
	} else {
		hp.WriteString("preload = " + wall + "\n")
		for _, m := range monitorNames() {
			hp.WriteString("wallpaper = " + m + "," + wall + "\n")
		}
	}
	hp.WriteString("splash = false\nipc = on\n")
	hpTmp := homePath(".config/hypr/hyprpaper.conf.tmp")
	hpDst := homePath(".config/hypr/hyprpaper.conf")
	if err := os.WriteFile(hpTmp, []byte(hp.String()), 0644); err == nil {
		_ = os.Rename(hpTmp, hpDst)
	}

	if !processRunning("hyprpaper") {
		cmd := exec.Command("setsid", "hyprpaper")
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		if err := cmd.Start(); err == nil && cmd.Process != nil {
			_ = cmd.Process.Release()
		}
		sleepFn(time.Second)
	}
	preload := exec.Command("hyprctl", "hyprpaper", "preload", wall)
	preload.Stdout = io.Discard
	preload.Stderr = io.Discard
	_ = preload.Run()
	for _, m := range monitorNames() {
		cmd := exec.Command("hyprctl", "hyprpaper", "wallpaper", m+","+wall)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}

	if fi, err := os.Stat(sddmDir); err == nil && fi.IsDir() && syscall.Access(sddmDir, 2) == nil {
		if _, err := exec.LookPath("ffmpeg"); err == nil {
			dst := filepath.Join(sddmDir, "sddm-bg.jpg")
			cmd := exec.Command("ffmpeg", "-y", "-loglevel", "error", "-i", wall,
				"-vf", "scale=1280:-1,gblur=sigma=28,eq=saturation=0.9",
				"-frames:v", "1", dst)
			cmd.Stdout = io.Discard
			cmd.Stderr = io.Discard
			if err := cmd.Run(); err == nil {
				_ = os.Chmod(dst, 0644)
			}
		}
	}
	return nil
}
