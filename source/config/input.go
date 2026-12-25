package config

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var (
	layoutRe    = regexp.MustCompile(`^[A-Za-z0-9_,+-]+$`)
	variantRe   = regexp.MustCompile(`^[A-Za-z0-9_,+-]*$`)
	optionRe    = regexp.MustCompile(`^[A-Za-z0-9_,:+-]*$`)
	commaOnlyRe = regexp.MustCompile(`^,*$`)
)

func stripWhitespace(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

func jqDefault(cfg map[string]any, key, def string) string {
	v, ok := cfg[key]
	if !ok || v == nil {
		return def
	}
	if b, isBool := v.(bool); isBool && !b {
		return def
	}
	s, ok := jqRaw(v)
	if !ok {
		return def
	}
	return stripWhitespace(s)
}

func commaFields(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, ",") + 1
}

func writeOutput(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_ = tmp.Chmod(0644)
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(name, path)
	}
	if werr != nil {
		_ = os.Remove(name)
	}
	return werr
}

func runInput() error {
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".config/panacea/settings.json")
	cfg, _, err := loadSettings(cfgPath)
	if err != nil {
		return &exitError{code: 1}
	}
	layouts := jqDefault(cfg, "keyboardLayouts", "us")
	variants := jqDefault(cfg, "keyboardVariants", ",")
	options := jqDefault(cfg, "keyboardOptions", "grp:alt_shift_toggle")

	if !layoutRe.MatchString(layouts) || !variantRe.MatchString(variants) ||
		!optionRe.MatchString(options) {
		return &exitError{code: 1}
	}
	if strings.HasPrefix(layouts, ",") || strings.HasSuffix(layouts, ",") ||
		strings.Contains(layouts, ",,") {
		return &exitError{code: 1}
	}
	layoutCount := commaFields(layouts)
	if layoutCount != commaFields(variants) {
		if commaOnlyRe.MatchString(variants) {
			variants = strings.Repeat(",", layoutCount-1)
		} else {
			return &exitError{msg: "Keyboard variant count must match layout count", code: 1}
		}
	}

	luaData := []byte(fmt.Sprintf("return { layouts = %s, variants = %s, options = %s }\n",
		jsonString(layouts), jsonString(variants), jsonString(options)))
	confData := []byte(fmt.Sprintf("input {\n    kb_layout = \"%s\"\n    kb_variant = \"%s\"\n    kb_options = \"%s\"\n}\n",
		layouts, variants, options))

	luaOut := filepath.Join(home, ".config/hypr/lua/input_data.lua")
	confOut := filepath.Join(home, ".config/hypr/input_data.conf")
	changed := false
	if old, err := os.ReadFile(luaOut); err != nil || !bytes.Equal(old, luaData) {
		changed = true
	}
	if old, err := os.ReadFile(confOut); err != nil || !bytes.Equal(old, confData) {
		changed = true
	}
	if err := writeOutput(luaOut, luaData); err != nil {
		return &exitError{code: 1}
	}
	if err := writeOutput(confOut, confData); err != nil {
		return &exitError{code: 1}
	}
	if changed && os.Getenv("PANACEA_DRYRUN") != "1" &&
		os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		_ = exec.Command("hyprctl", "reload").Run()
	}
	return nil
}
