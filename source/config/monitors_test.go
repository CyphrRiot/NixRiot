package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func newMonEnv(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(filepath.Join(home, ".config/panacea"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	return home
}

func monOut(home string) string {
	return filepath.Join(home, ".config/hypr/lua/monitors_data.lua")
}

func writeMonSettings(t *testing.T, home string, cfg map[string]any) {
	t.Helper()
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".config/panacea/settings.json"),
		data, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestMonitorsEmptyLeavesFile(t *testing.T) {
	home := newMonEnv(t)
	out := monOut(home)
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, cfg := range []map[string]any{
		{},
		{"monOverrides": ""},
		{"monOverrides": nil},
		{"monOverrides": "null"},
		{"monOverrides": "{}"},
	} {
		writeMonSettings(t, home, cfg)
		if err := Run([]string{"monitors"}); err != nil {
			t.Fatalf("%v: %v", cfg, err)
		}
		if got := readFile(out); got != "keep" {
			t.Fatalf("%v modified output: %q", cfg, got)
		}
	}
}

func TestMonitorsOrderedRender(t *testing.T) {
	home := newMonEnv(t)
	raw := `{"zeta":{"w":1920,"h":1080,"rr":60,"pos":"auto","scale":1.25,"transform":0,"vrr":true},` +
		`"alpha":{"w":2560,"h":1440,"rr":59.951,"scale":1.00004,"transform":1,"vrr":false,"mirror":"zeta"},` +
		`"off":{"enabled":false}}`
	writeMonSettings(t, home, map[string]any{"monOverrides": raw})
	if err := Run([]string{"monitors"}); err != nil {
		t.Fatal(err)
	}
	want := `-- File is generated: nixriot config monitors
-- Manual edits are overwritten on the next display settings change.
return {
    { output = "zeta", mode = "1920x1080@60", position = "auto", scale = 1.25, transform = 0, vrr = 1 },
    { output = "alpha", mode = "2560x1440@59.951", position = "auto", scale = 1, transform = 1, vrr = 0, mirror = "zeta" },
    { output = "off", disabled = true },
}
`
	if got := readFile(monOut(home)); got != want {
		t.Fatalf("monitors output =\n%s\nwant\n%s", got, want)
	}
	if _, err := os.Stat(monOut(home) + ".new"); !os.IsNotExist(err) {
		t.Fatalf("temp file remains: %v", err)
	}
}

func TestMonitorsDefaultsAndOverwrite(t *testing.T) {
	home := newMonEnv(t)
	raw := `{"DP-1":{"w":3840,"h":2160,"rr":60,"pos":"1x0","scale":1.23456,"vrr":0}}`
	writeMonSettings(t, home, map[string]any{"monOverrides": raw})
	if err := Run([]string{"monitors"}); err != nil {
		t.Fatal(err)
	}
	want := `-- File is generated: nixriot config monitors
-- Manual edits are overwritten on the next display settings change.
return {
    { output = "DP-1", mode = "3840x2160@60", position = "1x0", scale = 1.2346, transform = 0, vrr = 1 },
}
`
	if got := readFile(monOut(home)); got != want {
		t.Fatalf("defaults output =\n%s\nwant\n%s", got, want)
	}

	writeMonSettings(t, home, map[string]any{
		"monOverrides": `{"HDMI-A-1":{"w":1920,"h":1080,"rr":"59.951","scale":1,"transform":0,"vrr":false}}`,
	})
	if err := Run([]string{"monitors"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(monOut(home)); got != `-- File is generated: nixriot config monitors
-- Manual edits are overwritten on the next display settings change.
return {
    { output = "HDMI-A-1", mode = "1920x1080@59.951", position = "auto", scale = 1, transform = 0, vrr = 0 },
}
` {
		t.Fatalf("overwrite output =\n%s", got)
	}
}

func TestMonitorsNumericLiterals(t *testing.T) {
	home := newMonEnv(t)
	raw := `{"eDP-1":{"w":1920.0,"h":1080.0,"rr":60.0,"pos":"auto","scale":1.2300,"transform":0,"vrr":true,"mirror":""},` +
		`"HDMI-A-1":{"w":3840,"h":2160,"rr":"59.951","pos":"1920x0","scale":1,"transform":0,"vrr":false}}`
	writeMonSettings(t, home, map[string]any{"monOverrides": raw})
	if err := Run([]string{"monitors"}); err != nil {
		t.Fatal(err)
	}
	want := `-- File is generated: nixriot config monitors
-- Manual edits are overwritten on the next display settings change.
return {
    { output = "eDP-1", mode = "1920.0x1080.0@60.0", position = "auto", scale = 1.23, transform = 0, vrr = 1, mirror = "" },
    { output = "HDMI-A-1", mode = "3840x2160@59.951", position = "1920x0", scale = 1, transform = 0, vrr = 0 },
}
`
	if got := readFile(monOut(home)); got != want {
		t.Fatalf("numeric literal output =\n%s\nwant\n%s", got, want)
	}
}

func TestMonitorsInvalid(t *testing.T) {
	home := newMonEnv(t)
	if err := Run([]string{"monitors"}); err == nil {
		t.Fatal("missing settings should fail")
	}
	if err := os.WriteFile(filepath.Join(home, ".config/panacea/settings.json"),
		[]byte("{bad"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"monitors"}); err == nil {
		t.Fatal("invalid settings should fail")
	}
	// Malformed monOverrides JSON is treated as empty and leaves output alone.
	writeMonSettings(t, home, map[string]any{"monOverrides": "{bad"})
	if err := Run([]string{"monitors"}); err != nil {
		t.Fatalf("malformed overrides: %v", err)
	}
	if _, err := os.Stat(monOut(home)); !os.IsNotExist(err) {
		t.Fatalf("malformed overrides wrote output: %v", err)
	}
}
