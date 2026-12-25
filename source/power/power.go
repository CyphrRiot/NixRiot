package power

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	bus    = "net.hadess.PowerProfiles"
	object = "/net/hadess/PowerProfiles"
	iface  = bus
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot power profile get | set <power-saver|balanced|performance>",
		code: 1,
	}
}

// Overridable polling behavior for tests.
var (
	pollAttempts = 50
	pollInterval = 100 * time.Millisecond
)

func Run(args []string) error {
	if len(args) < 2 || args[0] != "profile" {
		return usageError()
	}
	switch args[1] {
	case "get":
		return getProfile()
	case "set":
		name := ""
		if len(args) > 2 {
			name = args[2]
		}
		return setProfile(name)
	default:
		return usageError()
	}
}

func parseProfile(out string) string {
	s := strings.TrimSpace(out)
	if strings.HasPrefix(s, "s ") {
		s = strings.TrimSpace(s[2:])
	}
	s = strings.ReplaceAll(s, `"`, "")
	return strings.TrimSpace(s)
}

func readProfile() string {
	out, err := exec.Command("busctl", "--system", "get-property", bus, object, iface, "ActiveProfile").Output()
	if err != nil {
		return ""
	}
	return parseProfile(string(out))
}

func getProfile() error {
	if profile := readProfile(); profile != "" {
		fmt.Println(profile)
	}
	return nil
}

func validProfile(name string) bool {
	return name == "power-saver" || name == "balanced" || name == "performance"
}

func setProfile(name string) error {
	if !validProfile(name) {
		return &exitError{code: 1}
	}
	if err := exec.Command("busctl", "--system", "set-property", bus, object, iface, "ActiveProfile", "s", name).Run(); err != nil {
		return &exitError{code: 1}
	}
	// tlp-pd applies profiles asynchronously; an immediate read can be stale.
	for i := 0; i < pollAttempts; i++ {
		if readProfile() == name {
			return nil
		}
		time.Sleep(pollInterval)
	}
	return &exitError{msg: fmt.Sprintf("Power profile did not change to %s", name), code: 1}
}
