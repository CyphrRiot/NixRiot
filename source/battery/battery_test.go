package battery

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureRun(args []string) (string, error) {
	oldOut := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	runErr := Run(args)
	_ = w.Close()
	os.Stdout = oldOut
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

type testEnv struct {
	root  string
	sys   string
	state string
	home  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	root := t.TempDir()
	env := &testEnv{
		root:  root,
		sys:   filepath.Join(root, "power_supply"),
		state: filepath.Join(root, "state"),
		home:  filepath.Join(root, "home"),
	}
	for _, d := range []string{env.sys, env.state, env.home} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PANACEA_POWER_SUPPLY", env.sys)
	t.Setenv("XDG_STATE_HOME", env.state)
	t.Setenv("HOME", env.home)
	oldNow := nowUnix
	nowUnix = func() int64 { return 1000000 }
	t.Cleanup(func() { nowUnix = oldNow })
	return env
}

func addBattery(t *testing.T, env *testEnv, name, typ string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(env.sys, name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "type"), []byte(typ+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for k, v := range files {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func decodeOut(t *testing.T, out string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("invalid output %q: %v", out, err)
	}
	return m
}

func TestNoBattery(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "AC", "Mains", nil)
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "{}\n" {
		t.Fatalf("no battery output = %q", out)
	}
	if _, err := os.Stat(filepath.Join(env.state, "nixriot")); !os.IsNotExist(err) {
		t.Fatalf("no battery should not create state dir: %v", err)
	}
}

func TestAllFieldsAndCadence(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "AC", "Mains", nil)
	addBattery(t, env, "BAT0", "Battery", map[string]string{
		"capacity":                       "85",
		"cycle_count":                    "42",
		"charge_control_start_threshold": "20",
		"charge_control_end_threshold":   "80",
	})
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	m := decodeOut(t, out)
	if m["name"] != "BAT0" || m["cycle"] != float64(42) ||
		m["start"] != float64(20) || m["end"] != float64(80) {
		t.Fatalf("fields = %v", m)
	}
	hist, ok := m["history"].([]any)
	if !ok || len(hist) != 1 {
		t.Fatalf("history = %v", m["history"])
	}
	pt := hist[0].([]any)
	if pt[0] != float64(1000000) || pt[1] != float64(85) {
		t.Fatalf("history point = %v", pt)
	}
	path := filepath.Join(env.state, "nixriot", "battery-history.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "[[1000000,85]]" {
		t.Fatalf("state file = %q", data)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("state mode: %v %v", fi, err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}

	// After 300s a new point is appended.
	nowUnix = func() int64 { return 1000500 }
	if err := os.WriteFile(filepath.Join(env.sys, "BAT0", "capacity"), []byte("80\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	hist = decodeOut(t, out)["history"].([]any)
	if len(hist) != 2 {
		t.Fatalf("history after 300s = %v", hist)
	}

	// Within 300s the list is not extended.
	nowUnix = func() int64 { return 1000600 }
	if err := os.WriteFile(filepath.Join(env.sys, "BAT0", "capacity"), []byte("70\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	hist = decodeOut(t, out)["history"].([]any)
	if len(hist) != 2 || hist[1].([]any)[1] != float64(80) {
		t.Fatalf("history within cadence = %v", hist)
	}
}

func TestMissingAndInvalidFields(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "BAT0", "Battery", map[string]string{
		"capacity":    "not-a-number",
		"cycle_count": "",
	})
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	m := decodeOut(t, out)
	if m["name"] != "BAT0" {
		t.Fatalf("name = %v", m["name"])
	}
	for _, key := range []string{"cycle", "start", "end"} {
		if v, ok := m[key]; !ok || v != nil {
			t.Fatalf("%s = %v (present=%v), want null", key, v, ok)
		}
	}
	hist, ok := m["history"].([]any)
	if !ok || len(hist) != 0 {
		t.Fatalf("invalid capacity history = %v", m["history"])
	}
}

func TestHistoryFiltering(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "BAT0", "Battery", map[string]string{"capacity": "50"})
	dir := filepath.Join(env.state, "nixriot")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	in := `[[800000,10],[913600,20],[999000,30],[1000001,40],"bad",[999100],[999200,"x"]]`
	if err := os.WriteFile(filepath.Join(dir, "battery-history.json"), []byte(in), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	hist := decodeOut(t, out)["history"].([]any)
	want := []struct {
		t, p float64
	}{{913600, 20}, {999000, 30}, {1000000, 50}}
	if len(hist) != len(want) {
		t.Fatalf("history = %v", hist)
	}
	for i, w := range want {
		pt := hist[i].([]any)
		if pt[0] != w.t || pt[1] != w.p {
			t.Fatalf("point %d = %v, want %v", i, pt, w)
		}
	}
}

func TestHistoryTrim(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "BAT0", "Battery", map[string]string{"capacity": "50"})
	dir := filepath.Join(env.state, "nixriot")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var entries [][2]int64
	for i := 0; i < 300; i++ {
		entries = append(entries, [2]int64{1000000 - 86400 + int64(i*200), 40 + int64(i%50)})
	}
	data, _ := json.Marshal(entries)
	if err := os.WriteFile(filepath.Join(dir, "battery-history.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	hist := decodeOut(t, out)["history"].([]any)
	if len(hist) != 288 {
		t.Fatalf("trimmed history length = %d, want 288", len(hist))
	}
	last := hist[287].([]any)
	if last[0] != float64(1000000) || last[1] != float64(50) {
		t.Fatalf("last trimmed point = %v", last)
	}
	stateData, _ := os.ReadFile(filepath.Join(dir, "battery-history.json"))
	var saved [][]float64
	if err := json.Unmarshal(stateData, &saved); err != nil || len(saved) != 288 {
		t.Fatalf("saved history = %q err=%v", stateData, err)
	}
}

func TestLegacyFallback(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "BAT0", "Battery", map[string]string{"capacity": "60"})
	legacyDir := filepath.Join(env.state, "panacea")
	if err := os.MkdirAll(legacyDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "battery-history.json"),
		[]byte("[[999000,77]]"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	hist := decodeOut(t, out)["history"].([]any)
	if len(hist) != 2 || hist[0].([]any)[1] != float64(77) ||
		hist[1].([]any)[1] != float64(60) {
		t.Fatalf("legacy history = %v", hist)
	}
	if _, err := os.Stat(filepath.Join(env.state, "nixriot", "battery-history.json")); err != nil {
		t.Fatalf("new history file missing: %v", err)
	}
}

func TestSortedSelectionAndUsage(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "BAT1", "Battery", map[string]string{"capacity": "10"})
	addBattery(t, env, "BAT0", "Battery", map[string]string{"capacity": "20"})
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	if decodeOut(t, out)["name"] != "BAT0" {
		t.Fatalf("selected %v, want BAT0", decodeOut(t, out)["name"])
	}
	for _, args := range [][]string{nil, {"bogus"}} {
		_, err := captureRun(args)
		if err == nil {
			t.Fatalf("%v should fail", args)
		}
		if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
			t.Fatalf("%v error = %T %v", args, err, err)
		}
	}
}

func TestInvalidHistoryFile(t *testing.T) {
	env := newTestEnv(t)
	addBattery(t, env, "BAT0", "Battery", map[string]string{"capacity": "50"})
	dir := filepath.Join(env.state, "nixriot")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "battery-history.json"), []byte("not json"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun([]string{"info"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"history":[[1000000,50]]`) {
		t.Fatalf("output = %q", out)
	}
}
