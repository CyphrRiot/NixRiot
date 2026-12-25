package browser

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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
		msg:  "usage: nixriot browser profiles|get|set <desktop>",
		code: 1,
	}
}

var fixedAppDirs = []string{
	"/var/lib/flatpak/exports/share/applications",
	"/usr/local/share/applications",
	"/usr/share/applications",
}

var mimeTypes = []string{
	"x-scheme-handler/http",
	"x-scheme-handler/https",
	"text/html",
	"application/xhtml+xml",
	"x-scheme-handler/about",
	"x-scheme-handler/unknown",
}

type profile struct {
	id   string
	name string
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "profiles":
		return printProfiles()
	case "get":
		return printDefault()
	case "set":
		return setDefault(arg(args, 1))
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

func applicationDirs() []string {
	home, _ := os.UserHomeDir()
	var dirs []string
	seen := map[string]bool{}
	add := func(d string) {
		if d == "" {
			return
		}
		d = filepath.Clean(d)
		if seen[d] {
			return
		}
		seen[d] = true
		dirs = append(dirs, d)
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		add(filepath.Join(xdg, "applications"))
	}
	add(filepath.Join(home, ".local/share/applications"))
	add(filepath.Join(home, ".local/share/flatpak/exports/share/applications"))
	for _, d := range fixedAppDirs {
		add(d)
	}
	for _, d := range filepath.SplitList(os.Getenv("XDG_DATA_DIRS")) {
		if d = strings.TrimSpace(d); d != "" {
			add(filepath.Join(d, "applications"))
		}
	}
	return dirs
}

func profiles() []profile {
	seen := map[string]string{}
	var order []string
	for _, dir := range applicationDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			fn := entry.Name()
			if !strings.HasSuffix(fn, ".desktop") || entry.IsDir() {
				continue
			}
			if _, ok := seen[fn]; ok {
				continue
			}
			values, ok := parseDesktop(filepath.Join(dir, fn))
			if !ok {
				continue
			}
			if strings.ToLower(values["NoDisplay"]) == "true" {
				continue
			}
			if !strings.Contains(values["Categories"], "WebBrowser") &&
				!strings.Contains(values["MimeType"], "x-scheme-handler/https") {
				continue
			}
			name, ok := values["Name"]
			if !ok {
				name = fn
			}
			seen[fn] = name
			order = append(order, fn)
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		return strings.ToLower(seen[order[i]]) < strings.ToLower(seen[order[j]])
	})
	out := make([]profile, 0, len(order))
	for _, fn := range order {
		out = append(out, profile{id: fn, name: seen[fn]})
	}
	return out
}

func parseDesktop(path string) (map[string]string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	defaults := map[string]string{}
	entry := map[string]string{}
	hasEntry := false
	section := ""
	lastKey := ""
	failed := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if lastKey != "" && !failed {
				trimmed := strings.TrimSpace(line)
				var dest map[string]string
				if section == "DEFAULT" {
					dest = defaults
				} else if section == "Desktop Entry" {
					dest = entry
				}
				if dest != nil {
					dest[lastKey] += "\n" + trimmed
				}
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			lastKey = ""
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = trimmed[1 : len(trimmed)-1]
			if section == "Desktop Entry" {
				hasEntry = true
			}
			lastKey = ""
			continue
		}
		if section != "Desktop Entry" && section != "DEFAULT" {
			lastKey = ""
			continue
		}
		sep := strings.IndexAny(line, "=:")
		if sep < 0 {
			failed = true
			break
		}
		key := strings.TrimSpace(line[:sep])
		if key == "" {
			failed = true
			break
		}
		value := strings.TrimSpace(line[sep+1:])
		if section == "DEFAULT" {
			defaults[key] = value
		} else {
			entry[key] = value
		}
		lastKey = key
	}
	if failed || !hasEntry {
		return nil, false
	}
	merged := map[string]string{}
	for k, v := range defaults {
		merged[k] = v
	}
	for k, v := range entry {
		merged[k] = v
	}
	return merged, true
}

func printProfiles() error {
	for _, p := range profiles() {
		fmt.Printf("%s|%s\n", p.id, p.name)
	}
	return nil
}

func getDefault() ([]byte, error) {
	out, err := exec.Command("xdg-settings", "get", "default-web-browser").Output()
	if err == nil {
		return out, nil
	}
	out, err = exec.Command("xdg-mime", "query", "default", "x-scheme-handler/https").Output()
	if err != nil {
		return nil, err
	}
	return out, nil
}

func printDefault() error {
	out, err := getDefault()
	if err != nil {
		return &exitError{code: 1}
	}
	_, _ = os.Stdout.Write(out)
	return nil
}

func setDefault(d string) error {
	if d == "" || !strings.HasSuffix(d, ".desktop") {
		return &exitError{code: 1}
	}
	cmd := exec.Command("xdg-settings", "set", "default-web-browser", d)
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.Discard
	_ = cmd.Run()
	var lastErr error
	for _, m := range mimeTypes {
		cmd = exec.Command("xdg-mime", "default", d, m)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		lastErr = cmd.Run()
	}
	if lastErr != nil {
		return &exitError{code: 1}
	}
	return nil
}
