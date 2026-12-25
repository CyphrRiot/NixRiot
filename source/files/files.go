package files

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot files list DIR | disks | apps P | open P [D] | mkdir D N | rename P N | trash P | extract SRC [DST] | conflicts DST SRC... | copy DST MODE SRC... | move DST MODE SRC... | copypath P | places | mountdisk DEV | unmountdisk TARGET | ejectdisk TARGET | automount | emptytrash | trashcount",
		code: 1,
	}
}

var (
	stdoutMu sync.Mutex

	// Test seams for host state that tests cannot safely use directly.
	procMountsPath = "/proc/mounts"
	meminfoPath    = "/proc/meminfo"
	systemAppDirs  = []string{
		"/run/current-system/sw/share/applications",
		"/usr/local/share/applications",
		"/usr/share/applications",
	}
	gvfsMtpGlob  = fmt.Sprintf("/run/user/%d/gvfs/mtp:*", os.Getuid())
	writablePath = func(path string) bool {
		return accessWritable(path)
	}
	blockDeviceCheck = isBlockDevice
)

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "list":
		return cmdList(args[1:])
	case "apps":
		return cmdApps(args[1:])
	case "open":
		return cmdOpen(args[1:])
	case "mkdir":
		return cmdMkdir(args[1:])
	case "rename":
		return cmdRename(args[1:])
	case "trash":
		return cmdTrash(args[1:])
	case "extract":
		return cmdExtract(args[1:])
	case "conflicts":
		return cmdConflicts(args[1:])
	case "copy":
		return cmdTransfer("copy", args[1:])
	case "move":
		return cmdTransfer("move", args[1:])
	case "copypath":
		return cmdCopyPath(args[1:])
	case "places":
		return cmdPlaces()
	case "disks":
		return cmdDisks()
	case "mountdisk":
		return cmdMountDisk(args[1:])
	case "unmountdisk":
		return cmdUnmountDisk(args[1:])
	case "ejectdisk":
		return cmdEjectDisk(args[1:])
	case "automount":
		return cmdAutomount()
	case "emptytrash":
		return cmdEmptyTrash()
	case "trashcount":
		return cmdTrashCount()
	default:
		return usageError()
	}
}

func arg(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

func homeDir() string {
	if home := os.Getenv("HOME"); home != "" {
		return home
	}
	home, _ := os.UserHomeDir()
	return home
}

func xdgDataHome() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return d
	}
	return homeDir() + "/.local/share"
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~") {
		return homeDir() + strings.TrimPrefix(p, "~")
	}
	return p
}

func say(format string, a ...any) {
	stdoutMu.Lock()
	fmt.Fprintf(os.Stdout, format, a...)
	stdoutMu.Unlock()
}

func runOutput(name string, args ...string) string {
	out, _ := exec.Command(name, args...).Output()
	return string(out)
}

func runTrim(name string, args ...string) string {
	return strings.TrimSpace(runOutput(name, args...))
}

func toolExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		if code := ee.ExitCode(); code >= 0 {
			return code
		}
	}
	return 1
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func pathBase(path string) string {
	return filepath.Base(path)
}
