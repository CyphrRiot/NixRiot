package config

import (
	"os"
	"path/filepath"
	"testing"
)

func newLookEnv(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(filepath.Join(home, ".config/panacea"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	return home
}

func lookOut(home string) string {
	return filepath.Join(home, ".config/hypr/lua/look_data.lua")
}

func writeLookSettings(t *testing.T, home, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(home, ".config/panacea/settings.json"),
		[]byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLookRendersOrderedOverrides(t *testing.T) {
	home := newLookEnv(t)
	writeLookSettings(t, home, `{
		"winGapsIn": 12,
		"winBlur": false,
		"winShadow": true,
		"winBorderStyle": "teal",
		"winBorderAngle": 90,
		"winLayout": "master",
		"winFocusOnActivate": false,
		"winActiveOpacity": 0.95,
		"winInactiveOpacity": 0.8
	}`)
	if err := Run([]string{"look"}); err != nil {
		t.Fatal(err)
	}
	// active_opacity is equal to the default and should not be emitted.
	want := `return {
    gaps_in = 12,
    inactive_opacity = 0.8,
    blur_enabled = false,
    shadow_enabled = true,
    border_style = "teal",
    border_angle = 90,
    layout = "master",
    focus_on_activate = false,
}

`
	if got := readFile(lookOut(home)); got != want {
		t.Fatalf("look output =\n%s\nwant\n%s", got, want)
	}
	if _, err := os.Stat(lookOut(home) + ".new"); !os.IsNotExist(err) {
		t.Fatalf("temp file remains: %v", err)
	}
}

func TestLookDefaultsRemoveFile(t *testing.T) {
	home := newLookEnv(t)
	out := lookOut(home)
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	writeLookSettings(t, home, `{
		"winGapsIn": 0,
		"winBlur": true,
		"winShadow": false,
		"winActiveOpacity": 0.95,
		"winInactiveOpacity": 0.9,
		"winBorderStyle": "gradient",
		"winLayout": "dwindle",
		"winFocusOnActivate": true
	}`)
	if err := Run([]string{"look"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("defaults should remove look_data.lua: %v", err)
	}
	if _, err := os.Stat(out + ".new"); !os.IsNotExist(err) {
		t.Fatalf("temp file left behind: %v", err)
	}
}

func TestLookEmptySettingsAndInvalid(t *testing.T) {
	home := newLookEnv(t)
	writeLookSettings(t, home, `{}`)
	if err := Run([]string{"look"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lookOut(home)); !os.IsNotExist(err) {
		t.Fatalf("empty settings should not write output: %v", err)
	}

	if err := os.Remove(filepath.Join(home, ".config/panacea/settings.json")); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"look"}); err == nil {
		t.Fatal("missing settings should fail")
	}
	writeLookSettings(t, home, "{bad")
	if err := Run([]string{"look"}); err == nil {
		t.Fatal("invalid settings should fail")
	}
}

func TestLookOverwrite(t *testing.T) {
	home := newLookEnv(t)
	writeLookSettings(t, home, `{"winGapsIn": 5}`)
	if err := Run([]string{"look"}); err != nil {
		t.Fatal(err)
	}
	writeLookSettings(t, home, `{"winGapsOut": 7}`)
	if err := Run([]string{"look"}); err != nil {
		t.Fatal(err)
	}
	want := "return {\n    gaps_out = 7,\n}\n\n"
	if got := readFile(lookOut(home)); got != want {
		t.Fatalf("overwritten look = %q, want %q", got, want)
	}
}
