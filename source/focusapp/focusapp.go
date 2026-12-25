package focusapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func Run(args []string) error {
	hint := ""
	if len(args) > 0 {
		hint = strings.TrimSpace(args[0])
	}
	if hint == "" {
		return nil
	}
	base := strings.TrimSuffix(hint, ".desktop")
	lower := strings.ToLower(base)
	short := lower
	if i := strings.LastIndex(lower, "."); i >= 0 {
		short = lower[i+1:]
	}

	if addr := hyprWindow(lower, short); addr != "" {
		expr := fmt.Sprintf(`hl.dsp.focus({ window = "address:%s" })`, addr)
		out, _ := exec.Command("hyprctl", "dispatch", expr).CombinedOutput()
		if !strings.HasPrefix(string(out), "ok") {
			_ = exec.Command("hyprctl", "dispatch", "focuswindow", "address:"+addr).Run()
		}
		return nil
	}

	home, _ := os.UserHomeDir()
	dirs := []string{
		filepath.Join(home, ".local/share/applications"),
		"/usr/share/applications",
		"/var/lib/flatpak/exports/share/applications",
		filepath.Join(home, ".local/share/flatpak/exports/share/applications"),
	}
	for _, d := range dirs {
		f := filepath.Join(d, base+".desktop")
		if fi, err := os.Stat(f); err == nil && !fi.IsDir() {
			startDetached("gio", "launch", f)
			return nil
		}
	}

	baseShort := base
	if i := strings.LastIndex(base, "."); i >= 0 {
		baseShort = base[i+1:]
	}
	for _, c := range []string{base, baseShort} {
		if p, err := exec.LookPath(c); err == nil {
			startDetached(p)
			return nil
		}
	}
	return nil
}

func field(row map[string]any, key string) string {
	v, ok := row[key]
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	default:
		return fmt.Sprint(x)
	}
}

func decodeRows(data []byte) []map[string]any {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var rows []map[string]any
	if err := dec.Decode(&rows); err != nil {
		return nil
	}
	return rows
}

func hyprWindow(lower, short string) string {
	out, err := exec.Command("hyprctl", "-j", "clients").Output()
	if err != nil {
		return ""
	}
	for _, row := range decodeRows(out) {
		class := strings.ToLower(field(row, "class"))
		iclass := strings.ToLower(field(row, "initialClass"))
		title := strings.ToLower(field(row, "title"))
		if strings.Contains(class, lower) || strings.Contains(iclass, lower) ||
			strings.Contains(class, short) || strings.Contains(iclass, short) ||
			strings.Contains(title, short) {
			return field(row, "address")
		}
	}
	return ""
}

func startDetached(name string, args ...string) {
	cmd := exec.Command(name, args...)
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err == nil {
		cmd.Stdin = devNull
		cmd.Stdout = devNull
		cmd.Stderr = devNull
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		if devNull != nil {
			_ = devNull.Close()
		}
		return
	}
	if devNull != nil {
		_ = devNull.Close()
	}
	go func() { _ = cmd.Wait() }()
}
