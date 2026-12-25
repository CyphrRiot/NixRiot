package vpn

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

var (
	appDirs []string
	geoURL  = "https://ipwho.is/"
)

func Run(args []string) error {
	result, err := dispatch(args)
	if err != nil {
		printJSON(map[string]any{"error": err.Error()})
		return &exitError{code: 1}
	}
	printJSON(result)
	if m, ok := result.(map[string]any); ok {
		if e, exists := m["error"]; exists && e != nil && fmt.Sprint(e) != "" {
			return &exitError{code: 1}
		}
	}
	return nil
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func dispatch(args []string) (any, error) {
	op := "list"
	if len(args) > 0 && args[0] != "" {
		op = args[0]
	}
	arg := func(i int) string {
		if i < len(args) {
			return args[i]
		}
		return ""
	}
	switch op {
	case "mullvad-info":
		return mullvadInfo(), nil
	case "mullvad-account":
		return mullvadAccount(), nil
	case "mullvad-relays":
		return mullvadRelays(), nil
	case "mullvad-next-relay":
		return mullvadNextRelay(), nil
	case "client-status":
		return clientStatus(arg(1))
	case "client-toggle":
		return clientToggle(arg(1))
	case "up", "down":
		return profileToggle(op, arg(1))
	case "geo":
		return geo()
	default:
		return listAll(), nil
	}
}

func have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runTimeout(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := contextWithTimeout(timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.Output()
	return string(out), err
}

func lines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func geo() (any, error) {
	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequest("GET", geoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Panacea VPN indicator")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	if success, _ := data["success"].(bool); !success {
		return nil, fmt.Errorf("Location unavailable")
	}
	country := strings.ToUpper(fmt.Sprint(valueOr(data["country_code"], "")))
	name := fmt.Sprint(valueOr(data["country"], ""))
	city := fmt.Sprint(valueOr(data["city"], ""))
	return map[string]any{"country": country, "name": name, "city": city}, nil
}

func valueOr(v any, def any) any {
	if v == nil {
		return def
	}
	if s, ok := v.(string); ok && s == "" {
		return def
	}
	return v
}

func applicationDirs() []string {
	if appDirs != nil {
		return appDirs
	}
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(home, ".local/share/applications"),
		"/run/current-system/sw/share/applications",
		"/usr/local/share/applications",
		"/usr/share/applications",
	}
}

var vpnAppTokens = []string{
	"vpn", "hiddify", "nekoray", "nekobox", "v2ray", "v2raya", "qv2ray",
	"clash", "mihomo", "sing-box", "singbox", "amnezia", "wireguard", "openconnect",
	"openvpn", "tailscale", "zerotier", "windscribe", "mullvad", "proton", "nordvpn",
	"outline", "shadowsocks", "surfshark", "expressvpn", "tunnelbear", "ivpn", "psiphon",
	"browsec", "forticlient", "cisco anyconnect", "pritunl", "softether",
}

func parseDesktop(path string) map[string]string {
	data := map[string]string{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return data
	}
	keep := map[string]bool{
		"Name": true, "Exec": true, "Hidden": true, "NoDisplay": true,
		"TryExec": true, "GenericName": true, "Comment": true, "Keywords": true,
		"Categories": true,
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "[") && line != "[Desktop Entry]" {
			break
		}
		if idx := strings.Index(line, "="); idx >= 0 {
			key := line[:idx]
			if keep[key] {
				data[key] = line[idx+1:]
			}
		}
	}
	return data
}

func shellSplit(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	escaped := false
	has := false
	for _, r := range s {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			has = true
			continue
		}
		if r == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
				has = true
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			has = true
			continue
		}
		if r == ' ' || r == '\t' || r == '\n' {
			if has {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
			continue
		}
		cur.WriteRune(r)
		has = true
	}
	if has {
		out = append(out, cur.String())
	}
	return out
}

func discoverApps() []map[string]any {
	apps := []map[string]any{}
	seen := map[string]bool{}
	for _, folder := range applicationDirs() {
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".desktop") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, file := range names {
			path := filepath.Join(folder, file)
			data := parseDesktop(path)
			stem := strings.TrimSuffix(file, ".desktop")
			name := data["Name"]
			searchable := strings.ToLower(strings.Join([]string{
				stem, name, data["Exec"], data["GenericName"], data["Comment"],
				data["Keywords"], data["Categories"],
			}, " "))
			matched := false
			for _, token := range vpnAppTokens {
				if strings.Contains(searchable, token) {
					matched = true
					break
				}
			}
			if !matched || data["Hidden"] == "true" || data["NoDisplay"] == "true" {
				continue
			}
			argv := shellSplit(data["Exec"])
			executable := data["TryExec"]
			if executable == "" && len(argv) > 0 {
				executable = argv[0]
			}
			if executable == "" || !have(executable) {
				continue
			}
			key := strings.ToLower(name)
			stemLower := strings.ToLower(stem)
			if strings.Contains(key, "mullvad") || strings.Contains(stemLower, "mullvad") ||
				strings.Contains(key, "happ") || strings.Contains(stemLower, "happ") {
				continue
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			apps = append(apps, map[string]any{"name": name, "desktop": path})
		}
	}
	if have("mullvad") {
		apps = append(apps, map[string]any{"name": "Mullvad", "desktop": "mullvad"})
	}
	return apps
}

func listAll() map[string]any {
	return map[string]any{
		"profiles":       profiles(),
		"apps":           discoverApps(),
		"networkManager": have("nmcli"),
		"tunnelActive":   tunnelActive(),
		"mullvad":        have("mullvad"),
	}
}

func clientStatus(client string) (any, error) {
	stem := strings.ToLower(strings.TrimSuffix(filepath.Base(client), filepath.Ext(filepath.Base(client))))
	if strings.Contains(stem, "mullvad") {
		state := mullvadState()
		if state == "" {
			if tunnelActive() {
				state = "connected"
			} else {
				state = "disconnected"
			}
		}
		return map[string]any{"clientState": state}, nil
	}
	return nil, fmt.Errorf("This VPN client has no direct-control adapter yet. Open its controls from VPN settings.")
}

func clientToggle(client string) (any, error) {
	stem := strings.ToLower(strings.TrimSuffix(filepath.Base(client), filepath.Ext(filepath.Base(client))))
	if strings.Contains(stem, "mullvad") {
		state := mullvadState()
		if state == "busy" {
			return map[string]any{"ok": false, "error": "Mullvad is changing state"}, nil
		}
		action := "up"
		if state == "connected" {
			action = "down"
		}
		cmd := "connect"
		if action == "down" {
			cmd = "disconnect"
		}
		if _, err := runTimeout(30*time.Second, "mullvad", cmd); err != nil {
			return map[string]any{"ok": false, "error": "Mullvad did not change state"}, nil
		}
		next := mullvadState()
		if next == "" {
			next = "unknown"
		}
		return map[string]any{"ok": true, "clientState": next, "action": action}, nil
	}
	return nil, fmt.Errorf("This VPN client has no direct-control adapter yet. Open its controls from VPN settings.")
}
