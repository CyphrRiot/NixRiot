package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func monTruthy(v any) bool {
	if v == nil {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return true
}

func monToString(v any) string {
	return jqToString(v)
}

func monNumber(v any, def float64) float64 {
	if v == nil {
		return def
	}
	if b, ok := v.(bool); ok && !b {
		return def
	}
	switch x := v.(type) {
	case json.Number:
		if f, err := x.Float64(); err == nil {
			return f
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
			return f
		}
	case float64:
		return x
	}
	return def
}

func monFormat(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}

func monValueOr(v any, def string) string {
	if v == nil {
		return def
	}
	if b, ok := v.(bool); ok && !b {
		return def
	}
	if s, ok := v.(string); ok {
		return s
	}
	return jqToString(v)
}

func parseOrderedObject(raw []byte) ([]string, map[string]any) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, nil
	}
	var order []string
	values := map[string]any{}
	for dec.More() {
		ktok, err := dec.Token()
		if err != nil {
			return nil, nil
		}
		key, ok := ktok.(string)
		if !ok {
			return nil, nil
		}
		var val any
		if err := dec.Decode(&val); err != nil {
			return nil, nil
		}
		order = append(order, key)
		values[key] = val
	}
	return order, values
}

func renderMonitors(raw string) []byte {
	order, values := parseOrderedObject([]byte(raw))
	if len(order) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("-- File is generated: nixriot config monitors\n")
	b.WriteString("-- Manual edits are overwritten on the next display settings change.\n")
	b.WriteString("return {\n")
	for _, key := range order {
		var m map[string]any
		if v, ok := values[key]; ok {
			if mm, ok := v.(map[string]any); ok {
				m = mm
			}
		}
		if m == nil {
			m = map[string]any{}
		}
		if enabled, ok := m["enabled"].(bool); ok && !enabled {
			fmt.Fprintf(&b, "    { output = \"%s\", disabled = true },\n", key)
			continue
		}
		w := monToString(m["w"])
		h := monToString(m["h"])
		rr := "null"
		if num, ok := m["rr"].(json.Number); ok {
			rr = num.String()
		} else if rrVal := monNumber(m["rr"], math.NaN()); !math.IsNaN(rrVal) {
			rr = monFormat(rrVal)
		}
		pos := monValueOr(m["pos"], "auto")
		scale := monNumber(m["scale"], 1)
		scale = math.Round(scale*10000) / 10000
		transform := "0"
		if tv, ok := m["transform"]; ok && tv != nil {
			if b, isBool := tv.(bool); !isBool || b {
				transform = monToString(tv)
			}
		}
		vrr := "0"
		if monTruthy(m["vrr"]) {
			vrr = "1"
		}
		fmt.Fprintf(&b, "    { output = \"%s\", mode = \"%sx%s@%s\", position = \"%s\", scale = %s, transform = %s, vrr = %s",
			key, w, h, rr, pos, monFormat(scale), transform, vrr)
		if monTruthy(m["mirror"]) {
			fmt.Fprintf(&b, ", mirror = \"%s\"", monValueOr(m["mirror"], ""))
		}
		b.WriteString(" },\n")
	}
	b.WriteString("}\n")
	return []byte(b.String())
}

func runMonitors() error {
	cfgPath := filepath.Join(homeDir(), ".config/panacea/settings.json")
	cfg, _, err := loadSettings(cfgPath)
	if err != nil {
		return &exitError{code: 1}
	}
	v, ok := cfg["monOverrides"]
	if !ok || v == nil {
		return nil
	}
	if b, isBool := v.(bool); isBool && !b {
		return nil
	}
	raw, ok := jqRaw(v)
	if !ok || raw == "" || raw == "null" {
		return nil
	}
	data := renderMonitors(raw)
	if data == nil {
		return nil
	}
	outPath := filepath.Join(homeDir(), ".config/hypr/lua/monitors_data.lua")
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return &exitError{code: 1}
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
