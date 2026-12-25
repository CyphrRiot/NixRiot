package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type lookField struct {
	name string
	key  string
	def  any
}

var lookFields = []lookField{
	{"gaps_in", "winGapsIn", 0},
	{"gaps_out", "winGapsOut", 0},
	{"border_size", "winBorderSize", 1},
	{"rounding", "winRounding", 8},
	{"rounding_power", "winRoundingPower", 4},
	{"active_opacity", "winActiveOpacity", 0.95},
	{"inactive_opacity", "winInactiveOpacity", 0.9},
	{"blur_enabled", "winBlur", true},
	{"blur_size", "winBlurSize", 6},
	{"blur_passes", "winBlurPasses", 2},
	{"blur_vibrancy", "winBlurVibrancy", 0.17},
	{"shadow_enabled", "winShadow", false},
	{"shadow_range", "winShadowRange", 4},
	{"shadow_render_power", "winShadowPower", 3},
	{"shadow_darkness", "winShadowDarkness", 93},
	{"border_style", "winBorderStyle", "gradient"},
	{"border_angle", "winBorderAngle", 45},
	{"inactive_border_opacity", "winInactiveBorderOpacity", 67},
	{"layout", "winLayout", "dwindle"},
	{"focus_on_activate", "winFocusOnActivate", true},
	{"resize_on_border", "winResizeOnBorder", true},
	{"allow_tearing", "winTearing", false},
	{"cursor_inactive_timeout", "winCursorIdle", 5},
}

func lookEqual(v, def any) bool {
	switch d := def.(type) {
	case int:
		n, ok := v.(json.Number)
		if !ok {
			return false
		}
		f, err := n.Float64()
		return err == nil && f == float64(d)
	case float64:
		n, ok := v.(json.Number)
		if !ok {
			return false
		}
		f, err := n.Float64()
		return err == nil && f == d
	case bool:
		b, ok := v.(bool)
		return ok && b == d
	case string:
		s, ok := v.(string)
		return ok && s == d
	}
	return false
}

func lookValue(v any) string {
	switch x := v.(type) {
	case string:
		return `"` + x + `"`
	case json.Number:
		if f, err := strconv.ParseFloat(x.String(), 64); err == nil {
			return strconv.FormatFloat(f, 'g', -1, 64)
		}
		return x.String()
	default:
		return jqToString(v)
	}
}

func renderLook(cfg map[string]any) []byte {
	var b strings.Builder
	b.WriteString("return {\n")
	for _, f := range lookFields {
		v, ok := cfg[f.key]
		if !ok || lookEqual(v, f.def) {
			continue
		}
		fmt.Fprintf(&b, "    %s = %s,\n", f.name, lookValue(v))
	}
	b.WriteString("}\n\n")
	return []byte(b.String())
}

func runLook() error {
	cfgPath := filepath.Join(homeDir(), ".config/panacea/settings.json")
	cfg, _, err := loadSettings(cfgPath)
	if err != nil {
		return &exitError{code: 1}
	}
	data := renderLook(cfg)
	outPath := filepath.Join(homeDir(), ".config/hypr/lua/look_data.lua")
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return &exitError{code: 1}
	}
	if !bytes.Contains(data, []byte("\n    ")) {
		_ = os.Remove(outPath + ".new")
		_ = os.Remove(outPath)
		return nil
	}
	tmp := outPath + ".new"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return &exitError{code: 1}
	}
	if err := os.Rename(tmp, outPath); err != nil {
		_ = os.Remove(tmp)
		return &exitError{code: 1}
	}
	return nil
}
