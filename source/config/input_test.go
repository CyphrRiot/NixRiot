package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type inputEnv struct {
	root    string
	bin     string
	home    string
	hyprLog string
}

func newInputEnv(t *testing.T) *inputEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for config tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &inputEnv{
		root:    root,
		bin:     filepath.Join(root, "bin"),
		home:    filepath.Join(root, "home"),
		hyprLog: filepath.Join(root, "hyprctl.log"),
	}
	for _, d := range []string{env.bin, env.home, filepath.Join(env.home, ".config/panacea")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	t.Setenv("PANACEA_DRYRUN", "1")
	t.Setenv("FAKE_HYPR_LOG", env.hyprLog)
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
`)
	return env
}

func inputSettings(t *testing.T, env *inputEnv, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(env.home, ".config/panacea/settings.json"),
		[]byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func inputLua(env *inputEnv) string {
	return filepath.Join(env.home, ".config/hypr/lua/input_data.lua")
}

func inputConf(env *inputEnv) string {
	return filepath.Join(env.home, ".config/hypr/input_data.conf")
}

func wantInput(layouts, variants, options string) (string, string) {
	lua := `return { layouts = "` + layouts + `", variants = "` + variants +
		`", options = "` + options + "\" }\n"
	conf := "input {\n    kb_layout = \"" + layouts + "\"\n    kb_variant = \"" +
		variants + "\"\n    kb_options = \"" + options + "\"\n}\n"
	return lua, conf
}

func TestInputDefaults(t *testing.T) {
	env := newInputEnv(t)
	inputSettings(t, env, `{}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	wantLua, wantConf := wantInput("us", "", "grp:alt_shift_toggle")
	if got := readFile(inputLua(env)); got != wantLua {
		t.Fatalf("lua = %q, want %q", got, wantLua)
	}
	if got := readFile(inputConf(env)); got != wantConf {
		t.Fatalf("conf = %q, want %q", got, wantConf)
	}
	if got := readFile(env.hyprLog); got != "" {
		t.Fatalf("dryrun reloaded: %q", got)
	}
}

func TestInputWhitespaceAndMultiLayout(t *testing.T) {
	env := newInputEnv(t)
	inputSettings(t, env, `{"keyboardLayouts":" us, de ","keyboardVariants":" , intl ","keyboardOptions":" grp:alt_shift_toggle "}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	wantLua, wantConf := wantInput("us,de", ",intl", "grp:alt_shift_toggle")
	if got := readFile(inputLua(env)); got != wantLua {
		t.Fatalf("lua = %q, want %q", got, wantLua)
	}
	if got := readFile(inputConf(env)); got != wantConf {
		t.Fatalf("conf = %q, want %q", got, wantConf)
	}
}

func TestInputCommaOnlyVariantExpansion(t *testing.T) {
	env := newInputEnv(t)
	inputSettings(t, env, `{"keyboardLayouts":"us,de","keyboardVariants":""}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	wantLua, wantConf := wantInput("us,de", ",", "grp:alt_shift_toggle")
	if got := readFile(inputLua(env)); got != wantLua {
		t.Fatalf("empty variants lua = %q, want %q", got, wantLua)
	}
	if got := readFile(inputConf(env)); got != wantConf {
		t.Fatalf("empty variants conf = %q, want %q", got, wantConf)
	}

	// A single comma already matches two layouts and stays as-is.
	inputSettings(t, env, `{"keyboardLayouts":"us,de","keyboardVariants":","}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(inputLua(env)); got != wantLua {
		t.Fatalf("comma variants lua = %q, want %q", got, wantLua)
	}
}

func TestInputVariantMismatch(t *testing.T) {
	env := newInputEnv(t)
	inputSettings(t, env, `{"keyboardLayouts":"us,de","keyboardVariants":"intl"}`)
	err := Run([]string{"input"})
	if err == nil {
		t.Fatal("mismatched variants should fail")
	}
	if err.Error() != "Keyboard variant count must match layout count" {
		t.Fatalf("error = %q", err.Error())
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("error = %T %v", err, err)
	}
	if _, err := os.Stat(inputLua(env)); !os.IsNotExist(err) {
		t.Fatalf("mismatch wrote lua: %v", err)
	}
}

func TestInputValidation(t *testing.T) {
	cases := []string{
		`{"keyboardLayouts":"us!"}`,
		`{"keyboardVariants":"us!"}`,
		`{"keyboardOptions":"grp:bad!"}`,
		`{"keyboardLayouts":",us"}`,
		`{"keyboardLayouts":"us,"}`,
		`{"keyboardLayouts":"us,,de","keyboardVariants":","}`,
	}
	for _, content := range cases {
		env := newInputEnv(t)
		inputSettings(t, env, content)
		if err := Run([]string{"input"}); err == nil {
			t.Fatalf("%s should fail", content)
		} else if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
			t.Fatalf("%s error = %T %v", content, err, err)
		}
		if _, err := os.Stat(inputLua(env)); !os.IsNotExist(err) {
			t.Fatalf("%s wrote lua: %v", content, err)
		}
	}
}

func TestInputReloadRules(t *testing.T) {
	env := newInputEnv(t)
	inputSettings(t, env, `{"keyboardLayouts":"us"}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	// Unchanged no reload, even with dryrun off.
	t.Setenv("PANACEA_DRYRUN", "0")
	_ = os.Remove(env.hyprLog)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(env.hyprLog); got != "" {
		t.Fatalf("unchanged reloaded: %q", got)
	}

	// Changed reloads when signature is set and not dryrun.
	inputSettings(t, env, `{"keyboardLayouts":"de"}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(env.hyprLog)); got != "reload" {
		t.Fatalf("changed hyprctl log = %q", got)
	}

	// Dryrun blocks reload.
	_ = os.Remove(env.hyprLog)
	t.Setenv("PANACEA_DRYRUN", "1")
	inputSettings(t, env, `{"keyboardLayouts":"fr"}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(env.hyprLog); got != "" {
		t.Fatalf("dryrun reloaded: %q", got)
	}

	// Missing Hyperland env blocks reload.
	_ = os.Remove(env.hyprLog)
	t.Setenv("PANACEA_DRYRUN", "0")
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	inputSettings(t, env, `{"keyboardLayouts":"us"}`)
	if err := Run([]string{"input"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(env.hyprLog); got != "" {
		t.Fatalf("missing signature reloaded: %q", got)
	}
}

func TestInputMissingOrInvalidSettings(t *testing.T) {
	env := newInputEnv(t)
	if err := Run([]string{"input"}); err == nil {
		t.Fatal("missing settings should fail")
	}
	inputSettings(t, env, "{bad")
	if err := Run([]string{"input"}); err == nil {
		t.Fatal("invalid settings should fail")
	}
}
