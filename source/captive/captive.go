package captive

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const defaultPortalURL = "http://connectivitycheck.gstatic.com/generate_204"

// Overridable for tests.
var (
	probeURL      = defaultPortalURL
	probeAttempts = 4
	probeDelay    = 3 * time.Second
	probeTimeout  = 5 * time.Second
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func Run(args []string) error {
	ssid := ""
	if len(args) > 0 {
		ssid = args[0]
	}
	url, portal := detectPortal()
	if !portal {
		return nil
	}
	if url == "" {
		url = defaultPortalURL
	}
	fmt.Println(url)
	notify(ssid, url)
	return nil
}

func probeOnce() (int, string) {
	client := &http.Client{
		Timeout: probeTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get(probeURL)
	if err != nil {
		return 0, ""
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	url := ""
	if loc, err := resp.Location(); err == nil {
		url = loc.String()
	}
	return resp.StatusCode, url
}

func detectPortal() (string, bool) {
	for i := 0; i < probeAttempts; i++ {
		code, url := probeOnce()
		if code == http.StatusNoContent {
			return "", false
		}
		if code != 0 {
			return url, true
		}
		if i < probeAttempts-1 {
			time.Sleep(probeDelay)
		}
	}
	return "", false
}

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func notify(ssid, url string) {
	title := envOr("PANACEA_CAPTIVE_TITLE", "Network sign-in required")
	body := envOr("PANACEA_CAPTIVE_BODY", "Open the sign-in page to get internet access")
	btn := envOr("PANACEA_CAPTIVE_BTN", "Sign in")
	if ssid != "" {
		body = ssid + " " + "\u2014" + " " + body
	}
	out, err := exec.Command("notify-send", "-a", "Wi-Fi", "-i", "network-wireless",
		"-u", "critical", "-A", "open="+btn, title, body).Output()
	if err != nil {
		return
	}
	if strings.TrimSpace(string(out)) == "open" {
		openURL(url)
	}
}

func openURL(url string) {
	cmd := exec.Command("xdg-open", url)
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err == nil {
		cmd.Stdin = devNull
		cmd.Stdout = devNull
		cmd.Stderr = devNull
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		if devNull != nil {
			_ = devNull.Close()
		}
		return
	}
	if devNull != nil {
		_ = devNull.Close()
	}
	go func() { _ = cmd.Wait() }()
}
