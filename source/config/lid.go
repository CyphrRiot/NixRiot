package config

import (
	"fmt"
	"path/filepath"
)

func runLid() error {
	cfgPath := filepath.Join(homeDir(), ".config/panacea/settings.json")
	cfg, _, err := loadSettings(cfgPath)
	if err != nil {
		return &exitError{code: 1}
	}
	suspend := true
	if v, ok := cfg["lidSuspend"]; ok {
		suspend = false
		if s, ok := jqRaw(v); ok && s == "true" {
			suspend = true
		}
	}
	outPath := filepath.Join(homeDir(), ".config/hypr/lua/lid_data.lua")
	data := []byte(fmt.Sprintf("return { suspend = %t }\n", suspend))
	if err := writeOutput(outPath, data); err != nil {
		return &exitError{code: 1}
	}
	return nil
}
