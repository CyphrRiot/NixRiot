package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

const (
	defaultRaw = "https://raw.githubusercontent.com/CyphrRiot/NixRiot/main"
	service    = "nixriot-update.service"
)

var (
	installedFile = "/etc/nixriot/VERSION"
	errorFile     = "/var/lib/nixriot/update-error.txt"
	flakeLockFile = "/etc/nixriot/flake.lock"
	httpClient    = &http.Client{Timeout: 10 * time.Second}
	sleepFn       = time.Sleep
)

func Run(args []string) error {
	op := "check"
	if len(args) > 0 && args[0] != "" {
		op = args[0]
	}
	switch op {
	case "check":
		return check()
	case "apply":
		return apply()
	default:
		return &exitError{
			msg:  "usage: nixriot update check|apply",
			code: 1,
		}
	}
}

func emit(key, value string) {
	fmt.Fprintf(os.Stdout, "%s=%s\n", key, value)
}

func cleanVersion(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\n", "")
	return s
}

func readInstalled() string {
	data, err := os.ReadFile(installedFile)
	if err != nil {
		return ""
	}
	return cleanVersion(string(data))
}

func rawURL() string {
	raw := os.Getenv("NIXRIOT_RAW")
	if raw == "" {
		raw = defaultRaw
	}
	return strings.TrimRight(raw, "/")
}

func fetch(path string) (string, bool) {
	resp, err := httpClient.Get(rawURL() + "/" + path)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", false
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false
	}
	return string(body), true
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// compareVersion compares dotted numeric versions naturally, matching
// `sort -V` for the two-part versions NixRiot uses: 4.9 sorts before 4.44.
func compareVersion(a, b string) int {
	ia, ib := 0, 0
	for ia < len(a) && ib < len(b) {
		ca, cb := a[ia], b[ib]
		if isDigit(ca) && isDigit(cb) {
			ja := ia
			for ja < len(a) && isDigit(a[ja]) {
				ja++
			}
			jb := ib
			for jb < len(b) && isDigit(b[jb]) {
				jb++
			}
			na := strings.TrimLeft(a[ia:ja], "0")
			if na == "" {
				na = "0"
			}
			nb := strings.TrimLeft(b[ib:jb], "0")
			if nb == "" {
				nb = "0"
			}
			if len(na) != len(nb) {
				if len(na) < len(nb) {
					return -1
				}
				return 1
			}
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
			ia, ib = ja, jb
			continue
		}
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
		ia++
		ib++
	}
	if ia < len(a) {
		return 1
	}
	if ib < len(b) {
		return -1
	}
	return 0
}

func firstSubject(changelog, version string) string {
	found := false
	for _, line := range strings.Split(changelog, "\n") {
		if !found {
			if line == "## "+version {
				found = true
			}
			continue
		}
		if strings.HasPrefix(line, "- ") {
			return strings.TrimPrefix(line, "- ")
		}
	}
	return ""
}

type lockNode struct {
	Locked struct {
		Rev string `json:"rev"`
	} `json:"locked"`
}

type lockFile struct {
	Nodes map[string]lockNode `json:"nodes"`
}

func nixpkgsRev(data string) string {
	var lock lockFile
	if err := json.Unmarshal([]byte(data), &lock); err != nil {
		return ""
	}
	return lock.Nodes["nixpkgs"].Locked.Rev
}

func check() error {
	installed := readInstalled()

	availableRaw, ok := fetch("VERSION")
	available := ""
	if ok {
		available = cleanVersion(availableRaw)
	}
	if available == "" {
		emit("status", "offline")
		emit("error", "offline")
		if installed != "" {
			emit("current", installed)
		}
		return nil
	}

	if installed == "" {
		emit("status", "unknown")
		emit("latest", available)
		return nil
	}

	if compareVersion(available, installed) <= 0 {
		emit("current", installed)
		emit("latest", available)
		emit("status", "current")
		return nil
	}

	subject := ""
	if body, ok := fetch("CHANGELOG.md"); ok {
		subject = firstSubject(body, available)
	}
	long := false
	if local, err := os.ReadFile(flakeLockFile); err == nil {
		if remote, ok := fetch("flake.lock"); ok {
			localRev := nixpkgsRev(string(local))
			remoteRev := nixpkgsRev(remote)
			long = localRev != "" && remoteRev != "" && localRev != remoteRev
		}
	}

	emit("current", installed)
	emit("latest", available)
	if subject != "" {
		emit("subject", subject)
	}
	if long {
		emit("long", "1")
	}
	emit("status", "behind")
	return nil
}

func serviceError() string {
	data, err := os.ReadFile(errorFile)
	if err != nil {
		return "install"
	}
	msg := strings.Join(strings.Fields(string(data)), " ")
	if msg == "" {
		return "install"
	}
	return msg
}

func apply() error {
	emit("step", "download")
	if err := exec.Command("systemctl", "start", service).Run(); err != nil {
		emit("error", serviceError())
		return &exitError{code: 1}
	}
	sleepFn(time.Second)
	emit("step", "install")
	for {
		if err := exec.Command("systemctl", "is-active", "--quiet", service).Run(); err != nil {
			break
		}
		sleepFn(time.Second)
	}
	if err := exec.Command("systemctl", "is-failed", "--quiet", service).Run(); err == nil {
		emit("error", serviceError())
		return &exitError{code: 1}
	}
	emit("step", "done")
	return nil
}
