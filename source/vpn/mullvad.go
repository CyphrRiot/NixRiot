package vpn

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func contextWithTimeout(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

func nm(args ...string) (string, error) {
	out, err := runTimeout(15*time.Second, "nmcli", args...)
	if err != nil {
		return "", err
	}
	return out, nil
}

func profiles() []map[string]any {
	result := []map[string]any{}
	if !have("nmcli") {
		return result
	}
	out, err := nm("-g", "UUID", "connection", "show")
	if err != nil {
		return result
	}
	activeOut, err := nm("-g", "UUID", "connection", "show", "--active")
	if err != nil {
		activeOut = ""
	}
	active := map[string]bool{}
	for _, line := range lines(activeOut) {
		active[line] = true
	}
	for _, uid := range lines(out) {
		info, err := nm("-g", "connection.id,connection.type", "connection", "show", "uuid", uid)
		if err != nil {
			continue
		}
		parts := lines(info)
		if len(parts) >= 2 && (parts[1] == "vpn" || parts[1] == "wireguard") {
			result = append(result, map[string]any{
				"id": uid, "name": parts[0], "active": active[uid],
			})
		}
	}
	return result
}

func tunnelActive() bool {
	if !have("ip") {
		return false
	}
	out, err := runTimeout(3*time.Second, "ip", "-j", "-d", "link", "show", "up")
	if err != nil {
		return false
	}
	var links []map[string]any
	if err := json.Unmarshal([]byte(out), &links); err != nil {
		return false
	}
	for _, link := range links {
		name := strings.ToLower(fmt.Sprint(valueOr(link["ifname"], "")))
		kind := ""
		if li, ok := link["linkinfo"].(map[string]any); ok {
			kind = strings.ToLower(fmt.Sprint(valueOr(li["info_kind"], "")))
		}
		if kind == "tun" || kind == "wireguard" || kind == "ppp" {
			return true
		}
		for _, prefix := range []string{"tun", "tap", "utun", "ppp", "wg", "proton", "mullvad", "tailscale", "warp", "nordlynx", "amnezia", "awgtun"} {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
	}
	return false
}

func profileToggle(op, uid string) (any, error) {
	found := false
	for _, p := range profiles() {
		if p["id"] == uid {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("VPN profile not found")
	}
	if _, err := nm("connection", op, "uuid", uid); err != nil {
		return nil, err
	}
	return map[string]any{
		"ok":           true,
		"profiles":     profiles(),
		"tunnelActive": tunnelActive(),
	}, nil
}

func mullvadOut(args ...string) string {
	out, err := runTimeout(10*time.Second, "mullvad", args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func mullvadState() string {
	if !have("mullvad") {
		return ""
	}
	out, err := runTimeout(10*time.Second, "mullvad", "status")
	if err != nil {
		return ""
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "disconnected") || strings.Contains(low, "blocked") {
		return "disconnected"
	}
	if strings.Contains(low, "connecting") || strings.Contains(low, "disconnecting") {
		return "busy"
	}
	if strings.Contains(low, "connected") {
		return "connected"
	}
	return ""
}

func splitOnce(s, sep string) string {
	parts := strings.SplitN(s, sep, 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return s
}

func mullvadInfo() map[string]any {
	if !have("mullvad") {
		return map[string]any{"available": false}
	}
	status, _ := runTimeout(10*time.Second, "mullvad", "status")
	low := strings.ToLower(status)
	state := "disconnected"
	if strings.HasPrefix(low, "connected") {
		state = "connected"
	} else if strings.Contains(low, "connecting") || strings.Contains(low, "disconnecting") {
		state = "busy"
	}
	relay := ""
	location := ""
	for _, line := range strings.Split(status, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "Relay:") {
			relay = strings.TrimSpace(splitOnce(s, ":"))
		}
		if strings.HasPrefix(s, "Visible location:") {
			val := strings.TrimSpace(splitOnce(s, ":"))
			val = strings.SplitN(val, ". IPv4", 2)[0]
			location = strings.TrimSpace(val)
		}
	}
	ac := strings.Contains(strings.ToLower(mullvadOut("auto-connect", "get")), "on")
	lock := strings.HasSuffix(strings.ToLower(mullvadOut("lockdown-mode", "get")), "on")
	lan := strings.Contains(strings.ToLower(mullvadOut("lan", "get")), "allow")
	account := ""
	expiry := ""
	acc := mullvadOut("account", "get")
	for _, line := range strings.Split(acc, "\n") {
		s := strings.TrimSpace(line)
		lowS := strings.ToLower(s)
		if strings.HasPrefix(lowS, "mullvad account:") {
			account = strings.TrimSpace(splitOnce(s, ":"))
		} else if strings.HasPrefix(lowS, "expires at:") {
			expiry = strings.TrimSpace(splitOnce(s, ":"))
		} else if strings.Contains(lowS, "not logged in") || strings.Contains(lowS, "no account") {
			account = ""
		}
	}
	country := ""
	city := ""
	for _, line := range strings.Split(mullvadOut("relay", "get"), "\n") {
		s := strings.TrimSpace(line)
		if !strings.HasPrefix(s, "Location:") {
			continue
		}
		val := strings.TrimSpace(splitOnce(s, ":"))
		parts := strings.Split(val, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		if len(parts) > 0 && strings.HasPrefix(parts[0], "city ") {
			fields := strings.Fields(parts[0])
			if len(fields) > 1 {
				city = fields[1]
			}
			if len(parts) > 1 {
				country = parts[1]
			}
		} else if len(parts) > 0 && strings.HasPrefix(parts[0], "country ") {
			fields := strings.Fields(parts[0])
			if len(fields) > 1 {
				country = fields[1]
			}
		}
		break
	}
	var digits strings.Builder
	for _, r := range account {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	masked := ""
	d := digits.String()
	if len(d) >= 4 {
		masked = "•••• •••• •••• " + d[len(d)-4:]
	} else if len(d) > 0 {
		masked = "••••"
	}
	expired := false
	if account != "" {
		lowAcc := strings.ToLower(acc)
		if strings.Contains(lowAcc, "no time left") || strings.Contains(lowAcc, "expired") {
			expired = true
		} else if expiry != "" && strings.ToLower(expiry) != "never" {
			parsed := false
			for _, layout := range []string{
				"2006-01-02 15:04:05 -07:00",
				"2006-01-02 15:04:05Z07:00",
				"2006-01-02 15:04:05",
				"2006-01-02T15:04:05",
				"2006-01-02",
			} {
				var t time.Time
				var err error
				if strings.Contains(layout, "07:00") || strings.Contains(layout, "Z07") {
					t, err = time.Parse(layout, expiry)
				} else {
					t, err = time.ParseInLocation(layout, expiry, time.UTC)
				}
				if err == nil {
					expired = !t.After(time.Now().UTC())
					parsed = true
					break
				}
			}
			if !parsed {
				expired = false
			}
		}
	}
	return map[string]any{
		"available": true, "state": state, "relay": relay, "location": location,
		"autoConnect": ac, "lockdown": lock, "lan": lan,
		"account": masked, "expiry": expiry, "expired": expired,
		"country": country, "city": city,
	}
}

func mullvadAccount() map[string]any {
	if !have("mullvad") {
		return map[string]any{"account": ""}
	}
	for _, line := range strings.Split(mullvadOut("account", "get"), "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "mullvad account:") {
			return map[string]any{"account": strings.TrimSpace(splitOnce(line, ":"))}
		}
	}
	return map[string]any{"account": ""}
}

func rsplit(s, sep string) (string, string, bool) {
	idx := strings.LastIndex(s, sep)
	if idx < 0 {
		return s, "", false
	}
	return s[:idx], s[idx+len(sep):], true
}

func mullvadRelays() map[string]any {
	countries := []map[string]any{}
	for _, line := range strings.Split(mullvadOut("relay", "list"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, " ") {
			trimmed := strings.TrimSpace(line)
			name, tail, ok := rsplit(trimmed, " (")
			if ok && strings.HasSuffix(tail, ")") {
				cities := []map[string]any{}
				countries = append(countries, map[string]any{
					"code": tail[:len(tail)-1], "name": name, "cities": cities,
				})
			}
		} else if strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, "\t\t") && len(countries) > 0 {
			part := strings.SplitN(strings.TrimSpace(line), " @ ", 2)[0]
			name, tail, ok := rsplit(part, " (")
			if ok && strings.HasSuffix(tail, ")") {
				countries = addCity(countries, map[string]any{
					"code": tail[:len(tail)-1], "name": name, "hostnames": []string{},
				})
			}
		} else if strings.HasPrefix(line, "\t\t") {
			fields := strings.Fields(line)
			if len(fields) == 0 || len(countries) == 0 {
				continue
			}
			host := fields[0]
			if strings.Contains(host, "-wg-") || strings.Count(host, "-") >= 3 {
				addHost(countries, host)
			}
		}
	}
	return map[string]any{"countries": countries}
}

func addCity(countries []map[string]any, city map[string]any) []map[string]any {
	last := countries[len(countries)-1]
	cities, _ := last["cities"].([]map[string]any)
	last["cities"] = append(cities, city)
	return countries
}

func addHost(countries []map[string]any, host string) {
	last := countries[len(countries)-1]
	cities, _ := last["cities"].([]map[string]any)
	if len(cities) == 0 {
		return
	}
	city := cities[len(cities)-1]
	hosts, _ := city["hostnames"].([]string)
	city["hostnames"] = append(hosts, host)
}

func mullvadNextRelay() map[string]any {
	info := mullvadInfo()
	country := fmt.Sprint(valueOr(info["country"], ""))
	city := fmt.Sprint(valueOr(info["city"], ""))
	if country == "" || city == "" {
		return map[string]any{"ok": false, "error": "No city constraint set"}
	}
	data := mullvadRelays()
	hosts := []string{}
	if cs, ok := data["countries"].([]map[string]any); ok {
		for _, c := range cs {
			if c["code"] != country {
				continue
			}
			if cities, ok := c["cities"].([]map[string]any); ok {
				for _, ci := range cities {
					if ci["code"] == city {
						hosts, _ = ci["hostnames"].([]string)
					}
				}
			}
		}
	}
	if len(hosts) == 0 {
		return map[string]any{"ok": false, "error": "No relays found for the current city"}
	}
	cur := fmt.Sprint(valueOr(info["relay"], ""))
	idx := -1
	for i, h := range hosts {
		if h == cur {
			idx = i
			break
		}
	}
	next := hosts[(idx+1)%len(hosts)]
	if _, err := runTimeout(30*time.Second, "mullvad", "relay", "set", "location", next); err != nil {
		return map[string]any{"ok": false, "error": "Mullvad did not switch relay"}
	}
	if info["state"] == "connected" {
		if _, err := runTimeout(30*time.Second, "mullvad", "reconnect"); err != nil {
			return map[string]any{"ok": false, "error": "Mullvad did not switch relay"}
		}
	}
	return map[string]any{"ok": true, "relay": next}
}
