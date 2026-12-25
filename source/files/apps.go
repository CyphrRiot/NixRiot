package files

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unicode/utf8"
)

func appDirs() []string {
	raw := make([]string, 0, 8)
	raw = append(raw, filepath.Join(xdgDataHome(), "applications"))
	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	for _, d := range strings.Split(dataDirs, ":") {
		if d == "" {
			raw = append(raw, "/applications")
		} else {
			raw = append(raw, filepath.Join(d, "applications"))
		}
	}
	raw = append(raw, systemAppDirs...)

	seen := make(map[string]bool)
	dirs := make([]string, 0, len(raw))
	for _, d := range raw {
		if seen[d] {
			continue
		}
		seen[d] = true
		if isDir(d) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

type appItem struct {
	file string
	name string
	icon string
}

func parseDesktopFile(path, filename string) (appItem, []string, bool) {
	data, err := os.ReadFile(path)
	if err != nil || !utf8.Valid(data) {
		return appItem{}, nil, false
	}
	inSection := false
	found := false
	values := make(map[string]string)
	lastKey := ""
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			name := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			inSection = name == "Desktop Entry"
			if inSection {
				found = true
			}
			lastKey = ""
			continue
		}
		if !inSection {
			continue
		}
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && lastKey != "" {
			values[lastKey] += "\n" + trimmed
			continue
		}
		idx := keyValueIndex(line)
		if idx < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		value := strings.TrimSpace(line[idx+1:])
		values[key] = value
		lastKey = key
	}
	if !found {
		return appItem{}, nil, false
	}
	if strings.ToLower(values["nodisplay"]) == "true" {
		return appItem{}, nil, false
	}
	typ := values["type"]
	if typ == "" {
		typ = "Application"
	}
	if typ != "Application" {
		return appItem{}, nil, false
	}
	name := values["name"]
	if name == "" {
		name = filename
	}
	var mimes []string
	for _, m := range strings.Split(values["mimetype"], ";") {
		if m != "" {
			mimes = append(mimes, m)
		}
	}
	return appItem{file: filename, name: name, icon: values["icon"]}, mimes, true
}

func keyValueIndex(line string) int {
	eq := strings.Index(line, "=")
	colon := strings.Index(line, ":")
	switch {
	case eq >= 0 && (colon < 0 || eq < colon):
		return eq
	case colon >= 0:
		return colon
	default:
		return -1
	}
}

func cmdApps(args []string) error {
	p := arg(args, 0)
	if p == "" {
		return &exitError{code: 1}
	}
	p = expandHome(p)
	mimeType := runTrim("xdg-mime", "query", "filetype", p)
	defaultApp := runTrim("xdg-mime", "query", "default", mimeType)
	return listApps(mimeType, defaultApp)
}

func listApps(mimeType, defaultApp string) error {
	dirs := appDirs()
	group := ""
	if i := strings.Index(mimeType, "/"); i >= 0 {
		group = mimeType[:i+1]
	}
	exact := make([]appItem, 0)
	similar := make([]appItem, 0)
	rest := make([]appItem, 0)
	seen := make(map[string]bool)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			fn := entry.Name()
			if !strings.HasSuffix(fn, ".desktop") || seen[fn] {
				continue
			}
			item, mimes, ok := parseDesktopFile(filepath.Join(dir, fn), fn)
			if !ok {
				continue
			}
			seen[fn] = true
			isExact := false
			isSimilar := false
			for _, m := range mimes {
				if mimeType != "" && m == mimeType {
					isExact = true
				}
				if group != "" && strings.HasPrefix(m, group) {
					isSimilar = true
				}
			}
			switch {
			case isExact:
				exact = append(exact, item)
			case isSimilar:
				similar = append(similar, item)
			default:
				rest = append(rest, item)
			}
		}
	}

	tables := [][]appItem{exact, similar, rest}
	find := func(list []appItem, fn string) (appItem, bool) {
		for _, item := range list {
			if item.file == fn {
				return item, true
			}
		}
		return appItem{}, false
	}
	for _, table := range tables {
		if item, ok := find(table, defaultApp); ok {
			say("%s|%s|%s\n", item.file, item.name, item.icon)
			break
		}
	}
	for _, table := range tables {
		items := append([]appItem(nil), table...)
		sort.SliceStable(items, func(i, j int) bool {
			return strings.ToLower(items[i].name) < strings.ToLower(items[j].name)
		})
		for _, item := range items {
			if item.file == defaultApp {
				continue
			}
			say("%s|%s|%s\n", item.file, item.name, item.icon)
		}
	}
	return nil
}

func detachedStart(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return
	}
	go func() { _ = cmd.Wait() }()
}

func cmdOpen(args []string) error {
	p := arg(args, 0)
	if p == "" {
		return &exitError{code: 1}
	}
	p = expandHome(p)
	desktop := arg(args, 1)
	if desktop != "" {
		for _, dir := range appDirs() {
			full := strings.TrimRight(dir, "/") + "/" + desktop
			if fi, err := os.Stat(full); err == nil && fi.Mode().IsRegular() {
				detachedStart("gio", "launch", full, p)
				return nil
			}
		}
	}
	detachedStart("xdg-open", p)
	return nil
}
