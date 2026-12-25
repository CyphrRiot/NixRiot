package battery

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	historyInterval = 300
	historyWindow   = 86400
	historyMax      = 288
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{msg: "usage: nixriot battery info", code: 1}
}

var nowUnix = func() int64 { return time.Now().Unix() }

func Run(args []string) error {
	if len(args) == 0 || args[0] != "info" {
		return usageError()
	}
	return info()
}

type pair [2]json.Number

type output struct {
	Name    string `json:"name"`
	Cycle   *int   `json:"cycle"`
	Start   *int   `json:"start"`
	End     *int   `json:"end"`
	History []pair `json:"history"`
}

func powerSupplyRoot() string {
	if v := os.Getenv("PANACEA_POWER_SUPPLY"); v != "" {
		return v
	}
	return "/sys/class/power_supply"
}

func findBattery(root string) string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(root, name, "type"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(data)) == "Battery" {
			return filepath.Join(root, name)
		}
	}
	return ""
}

func number(dir, name string) *int {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return nil
	}
	return &v
}

func stateDir() string {
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "nixriot")
}

func historyPath() string {
	return filepath.Join(stateDir(), "battery-history.json")
}

func legacyHistoryPath() string {
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "panacea", "battery-history.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "panacea", "battery-history.json")
}

func loadHistory() []pair {
	for _, path := range []string{historyPath(), legacyHistoryPath()} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var raw []any
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		if err := dec.Decode(&raw); err != nil {
			return []pair{}
		}
		out := []pair{}
		for _, item := range raw {
			arr, ok := item.([]any)
			if !ok || len(arr) != 2 {
				continue
			}
			t, ok1 := arr[0].(json.Number)
			p, ok2 := arr[1].(json.Number)
			if !ok1 || !ok2 {
				continue
			}
			if _, err := t.Float64(); err != nil {
				continue
			}
			if _, err := p.Float64(); err != nil {
				continue
			}
			out = append(out, pair{t, p})
		}
		return out
	}
	return []pair{}
}

func filterHistory(entries []pair, now int64) []pair {
	out := []pair{}
	for _, entry := range entries {
		t, err := entry[0].Float64()
		if err != nil {
			continue
		}
		if _, err := entry[1].Float64(); err != nil {
			continue
		}
		if float64(now-historyWindow) <= t && t <= float64(now) {
			out = append(out, entry)
		}
	}
	return out
}

func writeHistory(entries []pair) {
	dir := stateDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	f, err := os.CreateTemp(dir, "battery-history-*")
	if err != nil {
		return
	}
	name := f.Name()
	_ = f.Chmod(0600)
	data, err := json.Marshal(entries)
	if err == nil {
		_, err = f.Write(data)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, historyPath())
	}
	if err != nil {
		_ = os.Remove(name)
	}
}

func info() error {
	battery := findBattery(powerSupplyRoot())
	if battery == "" {
		fmt.Println("{}")
		return nil
	}

	now := nowUnix()
	history := filterHistory(loadHistory(), now)
	percent := number(battery, "capacity")
	appendPoint := percent != nil && *percent >= 0 && *percent <= 100
	if appendPoint && len(history) > 0 {
		last, err := history[len(history)-1][0].Float64()
		if err == nil && float64(now)-last < historyInterval {
			appendPoint = false
		}
	}
	if appendPoint {
		history = append(history, pair{
			json.Number(strconv.FormatInt(now, 10)),
			json.Number(strconv.Itoa(*percent)),
		})
		if len(history) > historyMax {
			history = history[len(history)-historyMax:]
		}
		writeHistory(history)
	}

	out := output{
		Name:    filepath.Base(battery),
		Cycle:   number(battery, "cycle_count"),
		Start:   number(battery, "charge_control_start_threshold"),
		End:     number(battery, "charge_control_end_threshold"),
		History: history,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}
