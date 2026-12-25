package themes

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot themes thumbs thumb <path> | lockbg <path> | path <path> | all | list | warm | set <path> | restore | add <file> | del <name> | live dir|list|set|stop|state|warm",
		code: 1,
	}
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "thumbs":
		return runThumbs(args[1:])
	case "list":
		return listWalls()
	case "warm":
		return makeAll()
	case "set":
		return setWall(arg(args, 1))
	case "restore":
		return restoreWall()
	case "add":
		return addWall(arg(args, 1))
	case "del":
		return delWall(arg(args, 1))
	case "live":
		return runLive(args[1:])
	default:
		return usageError()
	}
}

func arg(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

func cacheRoot() string {
	if d := os.Getenv("XDG_CACHE_HOME"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "nixriot")
}

func thumbDir() string { return filepath.Join(cacheRoot(), "thumbs") }
func lockDir() string  { return filepath.Join(cacheRoot(), "lockbg") }

func wallpaperDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config/hypr/wallpaper")
}

func runThumbs(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "thumb":
		dst, err := makeThumb(arg(args, 1))
		if err != nil {
			return &exitError{code: 1}
		}
		fmt.Println(dst)
		return nil
	case "lockbg":
		dst, err := makeLockbg(arg(args, 1))
		if err != nil {
			return &exitError{code: 1}
		}
		fmt.Println(dst)
		return nil
	case "path":
		return printPath(arg(args, 1))
	case "all":
		return makeAll()
	default:
		return usageError()
	}
}

func cacheKey(src string) (string, error) {
	fi, err := os.Stat(src)
	if err != nil || !fi.Mode().IsRegular() {
		return "", fmt.Errorf("not a file")
	}
	base := filepath.Base(src)
	if idx := strings.LastIndex(base, "."); idx >= 0 {
		base = base[:idx]
	}
	return fmt.Sprintf("%s-%d-%d.jpg", base, fi.ModTime().Unix(), fi.Size()), nil
}

func makeCached(src, dir, scale, quality string) (string, error) {
	key, err := cacheKey(src)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(dir, key)
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	cmd := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-i", src,
		"-vf", scale, "-q:v", quality, dst)
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return dst, nil
}

func makeThumb(src string) (string, error) {
	return makeCached(src, thumbDir(), "scale=1100:-1", "5")
}

func makeLockbg(src string) (string, error) {
	return makeCached(src, lockDir(), "scale='min(1920,iw)':-2", "2")
}

func printPath(src string) error {
	key, err := cacheKey(src)
	if err != nil {
		return &exitError{code: 1}
	}
	dst := filepath.Join(thumbDir(), key)
	if fi, err := os.Stat(dst); err == nil && fi.Mode().IsRegular() {
		fmt.Println(dst)
		return nil
	}
	return &exitError{code: 1}
}

func makeAll() error {
	if err := os.MkdirAll(thumbDir(), 0755); err != nil {
		return &exitError{code: 1}
	}
	keep := make(map[string]bool)
	walls := wallpaperDir()
	_ = filepath.WalkDir(walls, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == walls {
			return nil
		}
		rel, relErr := filepath.Rel(walls, path)
		if relErr != nil {
			return nil
		}
		depth := strings.Count(rel, string(os.PathSeparator)) + 1
		if d.IsDir() {
			if depth >= 2 {
				return fs.SkipDir
			}
			return nil
		}
		if depth > 2 || !d.Type().IsRegular() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			return nil
		}
		if dst, err := makeThumb(path); err == nil {
			keep[dst] = true
		}
		return nil
	})

	entries, _ := os.ReadDir(thumbDir())
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jpg") ||
			!entry.Type().IsRegular() {
			continue
		}
		full := filepath.Join(thumbDir(), entry.Name())
		if !keep[full] {
			_ = os.Remove(full)
		}
	}
	return nil
}
