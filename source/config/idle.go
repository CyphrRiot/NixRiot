package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

var (
	idleProcRoot    = "/proc"
	hyprctlFallback = "/run/current-system/sw/bin/hyprctl"
)

func xdgConfigHome() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config")
}

func loadIdleSettings(path string) map[string]any {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var cfg map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&cfg); err != nil {
		return nil
	}
	return cfg
}

func jqRaw(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", false
	case string:
		return x, true
	case json.Number:
		return x.String(), true
	case bool:
		if x {
			return "true", true
		}
		return "false", true
	default:
		data, err := encodeJSON(v, false)
		if err != nil {
			return "", false
		}
		return strings.TrimRight(string(data), "\n"), true
	}
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func idleValues(cfg map[string]any) (minutes int, blank, dolock bool) {
	minutes = 15
	blank = true
	dolock = true
	if cfg == nil {
		minutes = clampIdleMinutes(minutes)
		return
	}
	if v, ok := cfg["lockMinutes"]; ok && v != nil {
		// jq's // treats false like null.
		if b, isBool := v.(bool); !isBool || b {
			if s, ok := jqRaw(v); ok && allDigits(s) {
				if n, err := strconv.Atoi(s); err == nil {
					minutes = n
				}
			}
		}
	}
	minutes = clampIdleMinutes(minutes)
	if v, ok := cfg["blankScreen"]; ok {
		if s, ok := jqRaw(v); ok && s == "false" {
			blank = false
		}
	}
	if v, ok := cfg["featLock"]; ok {
		if s, ok := jqRaw(v); ok && s == "false" {
			dolock = false
		}
	}
	return
}

func clampIdleMinutes(m int) int {
	if m < 5 {
		return 5
	}
	if m > 60 {
		return 60
	}
	return m
}

func renderIdle(minutes int, blank, dolock bool) []byte {
	lock := minutes * 60
	blankAt := (minutes - 5) * 60
	if blankAt < 60 {
		blankAt = 60
	}
	sleepAt := (minutes + 5) * 60
	var b strings.Builder
	b.WriteString("general {\n")
	b.WriteString("    lock_cmd = /run/current-system/sw/bin/nixriot shell lock\n")
	b.WriteString("    before_sleep_cmd = /run/current-system/sw/bin/nixriot shell lock\n")
	b.WriteString("    after_sleep_cmd = /run/current-system/sw/bin/nixriot nightlight reapply\n")
	b.WriteString("    ignore_dbus_inhibit = false\n")
	b.WriteString("}\n")
	if dolock {
		fmt.Fprintf(&b, "\nlistener {\n    timeout = %d\n    on-timeout = /run/current-system/sw/bin/nixriot shell lock\n}\n", lock)
	}
	if blank {
		fmt.Fprintf(&b, "\nlistener {\n    timeout = %d\n    on-timeout = hyprctl dispatch 'hl.dsp.dpms(off)'\n    on-resume = hyprctl dispatch 'hl.dsp.dpms(on)'\n}\n", blankAt)
	}
	fmt.Fprintf(&b, "\nlistener {\n    timeout = %d\n    on-timeout = /run/current-system/sw/bin/nixriot shell suspend-if-away\n}\n", sleepAt)
	return []byte(b.String())
}

func hypridlePIDs() []int {
	entries, err := os.ReadDir(idleProcRoot)
	if err != nil {
		return nil
	}
	var pids []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		comm, err := os.ReadFile(filepath.Join(idleProcRoot, entry.Name(), "comm"))
		if err != nil || strings.TrimSpace(string(comm)) != "hypridle" {
			continue
		}
		if stat, err := os.ReadFile(filepath.Join(idleProcRoot, entry.Name(), "stat")); err == nil {
			if idx := strings.LastIndex(string(stat), ") "); idx >= 0 && idx+2 < len(stat) &&
				stat[idx+2] == 'Z' {
				continue
			}
		}
		pids = append(pids, pid)
	}
	return pids
}

func hyprEnv() []string {
	env := os.Environ()
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		runtime = fmt.Sprintf("/run/user/%d", os.Getuid())
		env = append(env, "XDG_RUNTIME_DIR="+runtime)
	}
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		return env
	}
	entries, err := os.ReadDir(filepath.Join(runtime, "hypr"))
	if err != nil {
		return env
	}
	for _, entry := range entries {
		if entry.IsDir() {
			return append(env, "HYPRLAND_INSTANCE_SIGNATURE="+entry.Name())
		}
	}
	return env
}

func hyprctlCommand(args ...string) *exec.Cmd {
	if p, err := exec.LookPath("hyprctl"); err == nil {
		return exec.Command(p, args...)
	}
	if _, err := os.Stat(hyprctlFallback); err == nil {
		return exec.Command(hyprctlFallback, args...)
	}
	return exec.Command("hyprctl", args...)
}

func restartHypridle() {
	for _, pid := range hypridlePIDs() {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	cmd := hyprctlCommand("dispatch", `hl.dsp.exec_cmd("hypridle")`)
	cmd.Env = hyprEnv()
	_ = cmd.Run()
}

func runIdle(args []string) error {
	reload := false
	for _, a := range args {
		if a == "--reload" {
			reload = true
		} else {
			return usageError()
		}
	}
	cfgPath := filepath.Join(xdgConfigHome(), "panacea", "settings.json")
	minutes, blank, dolock := idleValues(loadIdleSettings(cfgPath))
	outPath := filepath.Join(xdgConfigHome(), "hypr", "hypridle.conf")
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return &exitError{code: 1}
	}
	if err := os.WriteFile(outPath, renderIdle(minutes, blank, dolock), 0644); err != nil {
		return &exitError{code: 1}
	}
	if reload {
		restartHypridle()
	}
	return nil
}
