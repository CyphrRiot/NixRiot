package themes

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var nowUnix = func() int64 { return time.Now().Unix() }

func homePath(parts ...string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(append([]string{home}, parts...)...)
}

func customDir() string {
	return filepath.Join(wallpaperDir(), "custom")
}

var wallSwitcher = applyWall

func currentWallpaper() string {
	data, err := os.ReadFile(homePath(".config/hypr/wallpaper.conf"))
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
		return strings.Trim(line[idx+1:], " ")
	}
	return ""
}

func shellStem(base string) string {
	if idx := strings.LastIndex(base, "."); idx >= 0 {
		return base[:idx]
	}
	return base
}

func shellExt(base string) string {
	if idx := strings.LastIndex(base, "."); idx >= 0 {
		return base[idx+1:]
	}
	return base
}

func switchQuiet(path string) {
	_ = wallSwitcher(path)
}

func listWalls() error {
	current := currentWallpaper()
	custom := customDir() + string(os.PathSeparator)
	root := wallpaperDir()
	var walls []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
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
			walls = append(walls, path)
		}
		return nil
	})
	sort.Strings(walls)
	for _, w := range walls {
		base := filepath.Base(w)
		name := shellStem(base)
		act := "no"
		if w == current {
			act = "yes"
		}
		own := "no"
		if strings.HasPrefix(w, custom) {
			own = "yes"
		}
		thumb := w
		if dst, err := makeThumb(w); err == nil {
			if fi, err := os.Stat(dst); err == nil && fi.Mode().IsRegular() {
				thumb = dst
			}
		}
		fmt.Printf("%s|%s|%s|%s|%s\n", name, thumb, act, own, w)
	}
	return nil
}

func slugify(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
		case r == ' ':
			b.WriteRune('_')
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-':
			b.WriteRune(r)
		}
	}
	return b.String()
}

func addWall(src string) error {
	fi, err := os.Stat(src)
	if src == "" || err != nil || !fi.Mode().IsRegular() {
		fmt.Fprintln(os.Stderr, "error")
		return &exitError{code: 1}
	}
	custom := customDir()
	if err := os.MkdirAll(custom, 0755); err != nil {
		return &exitError{code: 1}
	}
	srcData, err := os.ReadFile(src)
	if err != nil {
		return &exitError{code: 1}
	}

	if entries, err := os.ReadDir(custom); err == nil {
		for _, entry := range entries {
			existing := filepath.Join(custom, entry.Name())
			info, err := os.Stat(existing)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if data, err := os.ReadFile(existing); err == nil && bytes.Equal(data, srcData) {
				switchQuiet(existing)
				fmt.Println(shellStem(entry.Name()))
				return nil
			}
		}
	}

	base := filepath.Base(src)
	slug := slugify(shellStem(base))
	if slug == "" {
		slug = fmt.Sprintf("wall_%d", nowUnix())
	}
	ext := shellExt(base)
	dest := filepath.Join(custom, slug+"."+ext)
	if _, err := os.Stat(dest); err == nil {
		dest = filepath.Join(custom, fmt.Sprintf("%s_%d.%s", slug, nowUnix(), ext))
	}
	mode := fi.Mode().Perm()
	if err := os.WriteFile(dest, srcData, mode); err != nil {
		return &exitError{code: 1}
	}
	switchQuiet(dest)
	fmt.Println(shellStem(filepath.Base(dest)))
	return nil
}

func delWall(name string) error {
	if name == "" {
		return &exitError{code: 1}
	}
	prefix := name + "."
	entries, _ := os.ReadDir(customDir())
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		_ = os.Remove(filepath.Join(customDir(), entry.Name()))
	}
	return nil
}
