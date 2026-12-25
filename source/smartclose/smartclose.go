package smartclose

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Run(args []string) error {
	home, _ := os.UserHomeDir()
	if closePanaceaFirst(home) {
		out, _ := exec.Command("qs", "-c", filepath.Join(home, ".config/panacea"),
			"ipc", "call", "pill", "smartClose").Output()
		if strings.TrimSpace(string(out)) == "closed_overlay" {
			return nil
		}
	}
	_ = exec.Command("hyprctl", "dispatch", "hl.dsp.window.close()").Run()
	return nil
}

func closePanaceaFirst(home string) bool {
	data, err := os.ReadFile(filepath.Join(home, ".config/panacea/settings.json"))
	if err != nil {
		return true
	}
	var cfg struct {
		ClosePanaceaFirst *bool `json:"closePanaceaFirst"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil || cfg.ClosePanaceaFirst == nil {
		return true
	}
	return *cfg.ClosePanaceaFirst
}
