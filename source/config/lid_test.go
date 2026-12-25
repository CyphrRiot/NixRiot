package config

import (
	"os"
	"path/filepath"
	"testing"
)

func newLidEnv(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(filepath.Join(home, ".config/panacea"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	return home
}

func lidOut(home string) string {
	return filepath.Join(home, ".config/hypr/lua/lid_data.lua")
}

func TestLidValues(t *testing.T) {
	cases := []struct {
		name string
		json string
		want string
	}{
		{"default", `{}`, "return { suspend = true }\n"},
		{"true", `{"lidSuspend":true}`, "return { suspend = true }\n"},
		{"false", `{"lidSuspend":false}`, "return { suspend = false }\n"},
		{"null", `{"lidSuspend":null}`, "return { suspend = false }\n"},
		{"string true", `{"lidSuspend":"true"}`, "return { suspend = true }\n"},
		{"string other", `{"lidSuspend":"yes"}`, "return { suspend = false }\n"},
		{"number", `{"lidSuspend":1}`, "return { suspend = false }\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := newLidEnv(t)
			if err := os.WriteFile(filepath.Join(home, ".config/panacea/settings.json"),
				[]byte(tc.json), 0644); err != nil {
				t.Fatal(err)
			}
			if err := Run([]string{"lid"}); err != nil {
				t.Fatal(err)
			}
			if got := readFile(lidOut(home)); got != tc.want {
				t.Fatalf("lid = %q, want %q", got, tc.want)
			}
			if _, err := os.Stat(lidOut(home) + ".new"); !os.IsNotExist(err) {
				t.Fatalf("temp file remains: %v", err)
			}
		})
	}
}

func TestLidMissingAndInvalidSettings(t *testing.T) {
	home := newLidEnv(t)
	if err := Run([]string{"lid"}); err == nil {
		t.Fatal("missing settings should fail")
	}
	if _, err := os.Stat(lidOut(home)); !os.IsNotExist(err) {
		t.Fatalf("missing settings wrote output: %v", err)
	}
	if err := os.WriteFile(filepath.Join(home, ".config/panacea/settings.json"),
		[]byte("{bad"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"lid"}); err == nil {
		t.Fatal("invalid settings should fail")
	}
}
