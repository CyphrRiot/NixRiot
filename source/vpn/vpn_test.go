package vpn

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func captureRun(args []string) (string, error) {
	oldOut := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	runErr := Run(args)
	_ = w.Close()
	os.Stdout = oldOut
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		t.Fatal("bash not initialized for vpn tests")
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root string
	bin  string
	home string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for vpn tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		home: filepath.Join(root, "home"),
	}
	for _, d := range []string{env.bin, env.home} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	oldDirs, oldGeo := appDirs, geoURL
	t.Cleanup(func() {
		appDirs, geoURL = oldDirs, oldGeo
	})
	return env
}

func decode(t *testing.T, out string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	return m
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func emitFileFn() string {
	return `
emit_file() {
  while IFS= read -r l || [ -n "$l" ]; do printf '%s\n' "$l"; done < "$1"
}
`
}

func TestMullvadInfoRelaysNextRelay(t *testing.T) {
	env := newTestEnv(t)
	status := filepath.Join(env.root, "status")
	account := filepath.Join(env.root, "account")
	relayGet := filepath.Join(env.root, "relayget")
	relayList := filepath.Join(env.root, "relays")
	log := filepath.Join(env.root, "mullvad.log")
	writeFile(t, status, "Connected\nVisible location: New York, NY, US. IPv4: 1.2.3.4\nRelay: us-nyc-wg-101\n")
	writeFile(t, account, "Mullvad account: 1234567890123456\nExpires at: 2099-01-01T00:00:00Z\n")
	writeFile(t, relayGet, "Location: city nyc, us\n")
	writeFile(t, relayList, `United States (us)
	New York, NY (nyc)
		us-nyc-wg-101
		us-nyc-wg-102
		us-nyc-wg-103
Germany (de)
	Berlin (ber)
		de-ber-wg-101
`)
	t.Setenv("FAKE_STATUS", status)
	t.Setenv("FAKE_ACCOUNT", account)
	t.Setenv("FAKE_RELAYGET", relayGet)
	t.Setenv("FAKE_RELAY_LIST", relayList)
	t.Setenv("FAKE_MULLVAD_LOG", log)
	writeTool(t, env.bin, "mullvad", emitFileFn()+`
printf '%s\n' "$*" >> "$FAKE_MULLVAD_LOG"
case "$*" in
  status) emit_file "$FAKE_STATUS" ;;
  "auto-connect get") echo "Auto-connect: on" ;;
  "lockdown-mode get") echo "Lockdown mode: off" ;;
  "lan get") echo "Local network sharing: allow" ;;
  "account get") emit_file "$FAKE_ACCOUNT" ;;
  "relay get") emit_file "$FAKE_RELAYGET" ;;
  "relay list") emit_file "$FAKE_RELAY_LIST" ;;
esac
`)

	out, err := captureRun([]string{"mullvad-info"})
	if err != nil {
		t.Fatalf("mullvad-info: %v (%s)", err, out)
	}
	m := decode(t, out)
	if m["available"] != true || m["state"] != "connected" ||
		m["relay"] != "us-nyc-wg-101" || m["location"] != "New York, NY, US" ||
		m["autoConnect"] != true || m["lockdown"] != false || m["lan"] != true ||
		m["account"] != "•••• •••• •••• 3456" ||
		m["expiry"] != "2099-01-01T00:00:00Z" || m["expired"] != false ||
		m["country"] != "us" || m["city"] != "nyc" {
		t.Fatalf("mullvad-info = %v", m)
	}

	out, err = captureRun([]string{"mullvad-account"})
	if err != nil || decode(t, out)["account"] != "1234567890123456" {
		t.Fatalf("mullvad-account = %q err=%v", out, err)
	}

	out, err = captureRun([]string{"mullvad-relays"})
	if err != nil {
		t.Fatalf("mullvad-relays: %v", err)
	}
	relays := decode(t, out)
	countries := relays["countries"].([]any)
	if len(countries) != 2 {
		t.Fatalf("countries = %v", countries)
	}
	us := countries[0].(map[string]any)
	if us["code"] != "us" || us["name"] != "United States" {
		t.Fatalf("us = %v", us)
	}
	cities := us["cities"].([]any)
	nyc := cities[0].(map[string]any)
	hosts := nyc["hostnames"].([]any)
	if len(hosts) != 3 || hosts[0] != "us-nyc-wg-101" || hosts[2] != "us-nyc-wg-103" {
		t.Fatalf("hosts = %v", hosts)
	}

	out, err = captureRun([]string{"mullvad-next-relay"})
	if err != nil {
		t.Fatalf("next relay: %v (%s)", err, out)
	}
	next := decode(t, out)
	if next["ok"] != true || next["relay"] != "us-nyc-wg-102" {
		t.Fatalf("next relay = %v", next)
	}
	logText, _ := os.ReadFile(log)
	if !strings.Contains(string(logText), "relay set location us-nyc-wg-102") ||
		!strings.Contains(string(logText), "reconnect") {
		t.Fatalf("mullvad log =\n%s", logText)
	}

	// No city constraint is an error dict with exit 1.
	writeFile(t, relayGet, "Location: country us\n")
	out, err = captureRun([]string{"mullvad-next-relay"})
	if err == nil {
		t.Fatal("next relay without city should fail")
	}
	if decode(t, out)["error"] != "No city constraint set" {
		t.Fatalf("no city output = %q", out)
	}
}

func TestMullvadUnavailable(t *testing.T) {
	newTestEnv(t)
	out, err := captureRun([]string{"mullvad-info"})
	if err != nil {
		t.Fatalf("info unavailable: %v", err)
	}
	if decode(t, out)["available"] != false {
		t.Fatalf("info unavailable = %q", out)
	}
	out, err = captureRun([]string{"mullvad-account"})
	if err != nil {
		t.Fatal(err)
	}
	if decode(t, out)["account"] != "" {
		t.Fatalf("account unavailable = %q", out)
	}
}

func TestMullvadClientToggle(t *testing.T) {
	env := newTestEnv(t)
	state := filepath.Join(env.root, "state")
	writeFile(t, state, "Disconnected\n")
	t.Setenv("FAKE_STATE", state)
	writeTool(t, env.bin, "mullvad", `
case "$1" in
  status)
    IFS= read -r s < "$FAKE_STATE"
    printf '%s\n' "$s"
    ;;
  connect) printf 'Connected\n' > "$FAKE_STATE" ;;
  disconnect) printf 'Disconnected\n' > "$FAKE_STATE" ;;
esac
`)
	out, err := captureRun([]string{"client-status", "/apps/mullvad.desktop"})
	if err != nil || decode(t, out)["clientState"] != "disconnected" {
		t.Fatalf("status = %q err=%v", out, err)
	}
	out, err = captureRun([]string{"client-toggle", "/apps/mullvad.desktop"})
	if err != nil {
		t.Fatalf("toggle up: %v (%s)", err, out)
	}
	m := decode(t, out)
	if m["ok"] != true || m["action"] != "up" || m["clientState"] != "connected" {
		t.Fatalf("toggle up = %v", m)
	}
	out, err = captureRun([]string{"client-toggle", "mullvad"})
	if err != nil {
		t.Fatalf("toggle down: %v (%s)", err, out)
	}
	m = decode(t, out)
	if m["ok"] != true || m["action"] != "down" || m["clientState"] != "disconnected" {
		t.Fatalf("toggle down = %v", m)
	}

	writeFile(t, state, "Connecting\n")
	out, err = captureRun([]string{"client-toggle", "mullvad"})
	if err == nil {
		t.Fatal("busy toggle should fail")
	}
	m = decode(t, out)
	if m["ok"] != false || m["error"] != "Mullvad is changing state" {
		t.Fatalf("busy toggle = %v", m)
	}

	out, err = captureRun([]string{"client-status", "/apps/other.desktop"})
	if err == nil || decode(t, out)["error"] != "This VPN client has no direct-control adapter yet. Open its controls from VPN settings." {
		t.Fatalf("unknown client = %q err=%v", out, err)
	}
}

func TestProfileListAppsGeo(t *testing.T) {
	env := newTestEnv(t)
	nmLog := filepath.Join(env.root, "nm.log")
	t.Setenv("FAKE_NM_LOG", nmLog)
	writeTool(t, env.bin, "nmcli", `
printf '%s\n' "$*" >> "$FAKE_NM_LOG"
case "$*" in
  "-g UUID connection show") printf 'uuid-vpn\nuuid-wg\nuuid-eth\n' ;;
  "-g UUID connection show --active") printf 'uuid-vpn\n' ;;
  "-g connection.id,connection.type connection show uuid uuid-vpn") printf 'Work VPN\nvpn\n' ;;
  "-g connection.id,connection.type connection show uuid uuid-wg") printf 'Home WG\nwireguard\n' ;;
  "-g connection.id,connection.type connection show uuid uuid-eth") printf 'Ethernet\n802-3-ethernet\n' ;;
esac
`)
	writeTool(t, env.bin, "ip", `
echo '[{"ifname":"wg0-mullvad","linkinfo":{"info_kind":"wireguard"}}]'
`)
	writeTool(t, env.bin, "mullvad", `exit 0`)
	writeTool(t, env.bin, "protonvpn", `exit 0`)
	writeTool(t, env.bin, "foo", `exit 0`)
	appsDir := filepath.Join(env.root, "apps")
	writeFile(t, filepath.Join(appsDir, "proton.desktop"), "[Desktop Entry]\nName=Proton VPN\nExec=protonvpn %u\nCategories=Network;\n")
	writeFile(t, filepath.Join(appsDir, "hidden.desktop"), "[Desktop Entry]\nName=Hidden VPN\nExec=protonvpn\nHidden=true\n")
	writeFile(t, filepath.Join(appsDir, "nodisplay.desktop"), "[Desktop Entry]\nName=No Display VPN\nExec=protonvpn\nNoDisplay=true\n")
	writeFile(t, filepath.Join(appsDir, "mullvad.desktop"), "[Desktop Entry]\nName=Mullvad VPN\nExec=protonvpn\n")
	writeFile(t, filepath.Join(appsDir, "editor.desktop"), "[Desktop Entry]\nName=Editor\nExec=foo\n")
	writeFile(t, filepath.Join(appsDir, "missing.desktop"), "[Desktop Entry]\nName=Missing VPN\nExec=does-not-exist\n")
	appDirs = []string{appsDir}

	out, err := captureRun([]string{"list"})
	if err != nil {
		t.Fatalf("list: %v (%s)", err, out)
	}
	m := decode(t, out)
	if m["networkManager"] != true || m["tunnelActive"] != true || m["mullvad"] != true {
		t.Fatalf("list flags = %v", m)
	}
	profiles := m["profiles"].([]any)
	if len(profiles) != 2 {
		t.Fatalf("profiles = %v", profiles)
	}
	first := profiles[0].(map[string]any)
	if first["id"] != "uuid-vpn" || first["name"] != "Work VPN" || first["active"] != true {
		t.Fatalf("first profile = %v", first)
	}
	apps := m["apps"].([]any)
	names := []string{}
	for _, a := range apps {
		names = append(names, a.(map[string]any)["name"].(string))
	}
	if len(names) != 2 || names[0] != "Proton VPN" || names[1] != "Mullvad" {
		t.Fatalf("apps = %v", names)
	}

	out, err = captureRun([]string{"up", "uuid-vpn"})
	if err != nil {
		t.Fatalf("up: %v (%s)", err, out)
	}
	if decode(t, out)["ok"] != true {
		t.Fatalf("up = %q", out)
	}
	log, _ := os.ReadFile(nmLog)
	if !strings.Contains(string(log), "connection up uuid uuid-vpn") {
		t.Fatalf("nm log = %q", log)
	}
	out, err = captureRun([]string{"up", "missing"})
	if err == nil || decode(t, out)["error"] != "VPN profile not found" {
		t.Fatalf("missing profile = %q err=%v", out, err)
	}

	// Geo success and failure.
	var agent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
		w.Write([]byte(`{"success":true,"country_code":"us","country":"United States","city":"Las Vegas"}`))
	}))
	defer srv.Close()
	geoURL = srv.URL
	out, err = captureRun([]string{"geo"})
	if err != nil {
		t.Fatalf("geo: %v (%s)", err, out)
	}
	g := decode(t, out)
	if g["country"] != "US" || g["name"] != "United States" || g["city"] != "Las Vegas" || agent != "Panacea VPN indicator" {
		t.Fatalf("geo = %v agent=%q", g, agent)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"success":false}`))
	}))
	defer bad.Close()
	geoURL = bad.URL
	out, err = captureRun([]string{"geo"})
	if err == nil || decode(t, out)["error"] != "Location unavailable" {
		t.Fatalf("bad geo = %q err=%v", out, err)
	}
}

func TestListNoTools(t *testing.T) {
	env := newTestEnv(t)
	emptyApps := filepath.Join(env.root, "empty-apps")
	if err := os.MkdirAll(emptyApps, 0755); err != nil {
		t.Fatal(err)
	}
	appDirs = []string{emptyApps}
	out, err := captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	m := decode(t, out)
	if m["networkManager"] != false || m["tunnelActive"] != false || m["mullvad"] != false {
		t.Fatalf("flags = %v", m)
	}
	if len(m["profiles"].([]any)) != 0 || len(m["apps"].([]any)) != 0 {
		t.Fatalf("list no tools = %q", out)
	}
}
