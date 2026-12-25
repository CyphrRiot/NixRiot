package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	procRoot       = "/proc"
	nixriotCommand = "/run/current-system/sw/bin/nixriot"
	lockProcRe     = regexp.MustCompile(`quickshell --path .*lock\.qml`)
)

func lockPaths() (qml, logPath string) {
	home, _ := os.UserHomeDir()
	qml = filepath.Join(home, ".config/panacea/lock.qml")
	cache := os.Getenv("XDG_CACHE_HOME")
	if cache == "" {
		cache = filepath.Join(home, ".cache")
	}
	logPath = filepath.Join(cache, "panacea", "lock.log")
	return qml, logPath
}

func lockStep(logPath, msg string) {
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(time.Now().Format("15:04:05") + " " + msg + "\n")
}

func lockAlreadyRunning() bool {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(procRoot, entry.Name(), "cmdline"))
		if err != nil {
			continue
		}
		cmdline := strings.TrimSpace(strings.ReplaceAll(string(data), "\x00", " "))
		if lockProcRe.MatchString(cmdline) {
			return true
		}
	}
	return false
}

func lockWallpaper(home string) string {
	data, err := os.ReadFile(filepath.Join(home, ".config/hypr/wallpaper.conf"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "$wallpaper") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			return ""
		}
		value := strings.Trim(line[idx+1:], " ")
		if strings.HasPrefix(value, "~") {
			value = home + value[1:]
		}
		return value
	}
	return ""
}

func lockBackground(wallpaper string) string {
	out, err := exec.Command(nixriotCommand, "themes", "thumbs", "lockbg", wallpaper).Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\n")
}

func lockEnv(lockBG string) []string {
	env := os.Environ()
	out := make([]string, 0, len(env)+2)
	for _, kv := range env {
		key := strings.SplitN(kv, "=", 2)[0]
		if key == "QSG_RENDER_LOOP" || key == "PANACEA_LOCK_BG" {
			continue
		}
		out = append(out, kv)
	}
	loop := os.Getenv("QSG_RENDER_LOOP")
	if loop == "" {
		loop = "threaded"
	}
	out = append(out, "QSG_RENDER_LOOP="+loop)
	if lockBG != "" {
		out = append(out, "PANACEA_LOCK_BG="+lockBG)
	}
	return out
}

func lockScreen() error {
	qml, logPath := lockPaths()
	_ = os.MkdirAll(filepath.Dir(logPath), 0755)
	_ = os.WriteFile(logPath, nil, 0644)
	lockStep(logPath, "starting, PATH="+os.Getenv("PATH"))

	if lockAlreadyRunning() {
		lockStep(logPath, "already locked, exiting")
		return nil
	}

	home, _ := os.UserHomeDir()
	lockBG := os.Getenv("PANACEA_LOCK_BG")
	wallpaper := lockWallpaper(home)
	if wallpaper != "" && wallpaper != "black" {
		if fi, err := os.Stat(wallpaper); err == nil && !fi.IsDir() {
			if bg := lockBackground(wallpaper); bg != "" {
				lockBG = bg
			}
		}
	}
	if lockBG == "" {
		lockStep(logPath, "background ready: none")
	} else {
		lockStep(logPath, "background ready: "+lockBG)
	}

	if _, err := exec.LookPath("quickshell"); err != nil {
		lockStep(logPath, "quickshell not found in PATH")
		lockStep(logPath, "starting "+qml)
		return &exitError{code: 127}
	}

	lockStep(logPath, "starting "+qml)
	cmd := exec.Command("quickshell", "--path", qml)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Env = lockEnv(lockBG)
	if logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
		defer logFile.Close()
		cmd.Stderr = logFile
	}
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return &exitError{code: ee.ExitCode()}
		}
		return &exitError{code: 1}
	}
	return nil
}
