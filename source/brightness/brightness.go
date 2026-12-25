package brightness

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot brightness detect|list|rescan|get <id>|set <id> <pct>|up|down",
		code: 1,
	}
}

// Overridable paths and clock for tests.
var (
	sysRoot           = "/sys"
	procInputDevices  = "/proc/bus/input/devices"
	i2cDevicePath     = "/dev/i2c-0"
	nowMillis         = func() int64 { return time.Now().UnixMilli() }
	touchpadHyprRegex = regexp.MustCompile(`(?i)"name": *"[^"]*(touchpad|synaptics|trackpad)`)
	touchpadProcRegex = regexp.MustCompile(`(?i)touchpad|synaptics`)
)

const (
	minBright = 1
	maxBright = 100
)

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "detect":
		return runDetect()
	case "list":
		return runList()
	case "rescan":
		return runRescan()
	case "get":
		return runGet(arg(args, 1))
	case "set":
		return runSet(arg(args, 1), arg(args, 2))
	case "up":
		return runStep("up")
	case "down":
		return runStep("down")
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

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	return filepath.Join(os.TempDir(), "nixriot-"+strconv.Itoa(os.Getuid()))
}

func cachePath() string  { return filepath.Join(runtimeDir(), "brightness.map") }
func streakPath() string { return filepath.Join(runtimeDir(), "brightness.streak") }

func have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runCmd(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func hasBattery() bool {
	entries, err := os.ReadDir(filepath.Join(sysRoot, "class/power_supply"))
	if err != nil {
		return false
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(sysRoot, "class/power_supply", entry.Name(), "type"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(data)) == "Battery" {
			return true
		}
	}
	return false
}

func hasTouchpad() bool {
	if have("hyprctl") {
		if out, err := runCmd("hyprctl", "-j", "devices"); err == nil && touchpadHyprRegex.MatchString(out) {
			return true
		}
	}
	data, err := os.ReadFile(procInputDevices)
	return err == nil && touchpadProcRegex.Match(data)
}

func backlightDev() string {
	entries, err := os.ReadDir(filepath.Join(sysRoot, "class/backlight"))
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		full := filepath.Join(sysRoot, "class/backlight", entry.Name())
		st, err := os.Stat(full)
		if err != nil || !st.IsDir() {
			continue
		}
		return entry.Name()
	}
	return ""
}

func backend() string {
	if backlightDev() != "" {
		return "backlight"
	}
	if have("ddcutil") {
		if _, err := os.Stat(i2cDevicePath); err == nil {
			return "ddc"
		}
	}
	return "none"
}

func runDetect() error {
	fmt.Printf("backend=%s\n", backend())
	if hasBattery() {
		fmt.Println("battery=1")
		fmt.Println("chassis=laptop")
	} else {
		fmt.Println("battery=0")
		fmt.Println("chassis=desktop")
	}
	if hasTouchpad() {
		fmt.Println("touchpad=1")
	} else {
		fmt.Println("touchpad=0")
	}
	if have("ddcutil") {
		fmt.Println("ddcutil=1")
	} else {
		fmt.Println("ddcutil=0")
	}
	return nil
}

func blGet(dev string) string {
	out, err := runCmd("brightnessctl", "-d", dev, "-m")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(line, ",")
		if len(fields) >= 4 {
			return strings.TrimSpace(strings.ReplaceAll(fields[3], "%", ""))
		}
	}
	return ""
}

func blSet(dev string, pct int) {
	_, _ = runCmd("brightnessctl", "-d", dev, "-q", "s", strconv.Itoa(pct)+"%")
}

func parseDdcScan(out string) string {
	var b strings.Builder
	bus := ""
	conn := ""
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.Contains(line, "I2C bus:"):
			if idx := strings.LastIndex(line, "/dev/i2c-"); idx >= 0 {
				bus = strings.TrimSpace(line[idx+len("/dev/i2c-"):])
			}
		case strings.Contains(line, "DRM connector:"):
			if idx := strings.LastIndex(line, ": "); idx >= 0 {
				conn = line[idx+2:]
			}
			conn = strings.Map(func(r rune) rune {
				if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
					return -1
				}
				return r
			}, conn)
			if strings.HasPrefix(conn, "card") {
				if idx := strings.Index(conn, "-"); idx >= 0 {
					conn = conn[idx+1:]
				}
			}
			if bus != "" && conn != "" {
				fmt.Fprintf(&b, "%s\t%s\n", bus, conn)
			}
			bus = ""
			conn = ""
		}
	}
	return b.String()
}

func ddcMap() string {
	if data, err := os.ReadFile(cachePath()); err == nil && len(data) > 0 {
		return string(data)
	}
	out, _ := runCmd("ddcutil", "detect", "--brief")
	mapped := parseDdcScan(out)
	if err := os.MkdirAll(runtimeDir(), 0700); err == nil {
		_ = os.WriteFile(cachePath(), []byte(mapped), 0600)
	}
	return mapped
}

func ddcGet(bus string) string {
	out, err := runCmd("ddcutil", "--bus", bus, "getvcp", "10", "--brief")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 4 {
			return fields[3]
		}
	}
	return ""
}

func ddcSet(bus string, pct int) {
	_, _ = runCmd("ddcutil", "--bus", bus, "setvcp", "10", strconv.Itoa(pct))
}

type entry struct {
	id   string
	name string
	pct  string
}

func listEntries() []entry {
	switch backend() {
	case "backlight":
		dev := backlightDev()
		if dev == "" {
			return nil
		}
		label := os.Getenv("DISPLAY_LABEL")
		if label == "" {
			label = "Built-in display"
		}
		label = strings.ReplaceAll(label, "\n", "")
		return []entry{{id: "bl:" + dev, name: label, pct: blGet(dev)}}
	case "ddc":
		var out []entry
		for _, line := range strings.Split(ddcMap(), "\n") {
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "\t", 2)
			bus := parts[0]
			conn := ""
			if len(parts) > 1 {
				conn = parts[1]
			}
			if bus == "" {
				continue
			}
			pct := ddcGet(bus)
			if pct == "" {
				continue
			}
			out = append(out, entry{id: "ddc:" + bus, name: conn, pct: pct})
		}
		return out
	}
	return nil
}

func runList() error {
	for _, item := range listEntries() {
		fmt.Printf("%s\t%s\t%s\n", item.id, item.name, item.pct)
	}
	return nil
}

func runRescan() error {
	_ = os.Remove(cachePath())
	_ = ddcMap()
	return runList()
}

func getValue(id string) string {
	switch {
	case strings.HasPrefix(id, "bl:"):
		return blGet(strings.TrimPrefix(id, "bl:"))
	case strings.HasPrefix(id, "ddc:"):
		return ddcGet(strings.TrimPrefix(id, "ddc:"))
	}
	return ""
}

func runGet(id string) error {
	if v := getValue(id); v != "" {
		fmt.Println(v)
	}
	return nil
}

func clamp(pct int) int {
	if pct < minBright {
		return minBright
	}
	if pct > maxBright {
		return maxBright
	}
	return pct
}

func setValue(id string, pct int) int {
	pct = clamp(pct)
	switch {
	case strings.HasPrefix(id, "bl:"):
		blSet(strings.TrimPrefix(id, "bl:"), pct)
	case strings.HasPrefix(id, "ddc:"):
		ddcSet(strings.TrimPrefix(id, "ddc:"), pct)
	}
	return pct
}

func runSet(id, pctStr string) error {
	pct, err := strconv.Atoi(strings.TrimSpace(pctStr))
	if err != nil {
		pct = 0
	}
	pct = setValue(id, pct)
	fmt.Println(pct)
	return nil
}

func stepNow() int {
	now := nowMillis()
	streak := 0
	if data, err := os.ReadFile(streakPath()); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 2 {
			last, err1 := strconv.ParseInt(fields[0], 10, 64)
			prev, err2 := strconv.Atoi(fields[1])
			if err1 == nil && err2 == nil && now-last < 280 {
				streak = prev + 1
			}
		}
	}
	if err := os.MkdirAll(runtimeDir(), 0700); err == nil {
		_ = os.WriteFile(streakPath(), []byte(fmt.Sprintf("%d %d\n", now, streak)), 0600)
	}
	switch {
	case streak < 4:
		return 5
	case streak < 10:
		return 10
	default:
		return 20
	}
}

func runStep(dir string) error {
	entries := listEntries()
	if len(entries) == 0 {
		return &exitError{code: 1}
	}
	id := entries[0].id
	curStr := getValue(id)
	if curStr == "" {
		return &exitError{code: 1}
	}
	cur, err := strconv.Atoi(strings.TrimSpace(curStr))
	if err != nil {
		return &exitError{code: 1}
	}
	step := stepNow()
	var pct int
	if dir == "up" {
		pct = (cur/step)*step + step
	} else {
		pct = ((cur+step-1)/step)*step - step
	}
	pct = setValue(id, pct)
	home, _ := os.UserHomeDir()
	_, _ = runCmd("qs", "-c", filepath.Join(home, ".config/panacea"),
		"ipc", "call", "pill", "brightness", strconv.Itoa(pct))
	return nil
}
