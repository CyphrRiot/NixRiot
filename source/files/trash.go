package files

import (
	"os"
	"os/exec"
	"strings"
)

func findmntValue(args ...string) string {
	return runTrim("findmnt", args...)
}

func cmdTrash(args []string) error {
	var lastErr error
	for _, p := range args {
		p = expandHome(p)
		say("FILE %s\n", p)
		fsType := findmntValue("-T", p, "-no", "FSTYPE")
		source := findmntValue("-T", p, "-no", "SOURCE")
		combined := fsType + " " + source
		if strings.Contains(combined, "gvfs") || strings.Contains(combined, "mtp") ||
			strings.Contains(combined, "gvfsd") {
			lastErr = os.RemoveAll(p)
			continue
		}
		cmd := exec.Command("gio", "trash", p)
		cmd.Stdout = os.Stdout
		if err := cmd.Run(); err != nil {
			lastErr = os.RemoveAll(p)
		} else {
			lastErr = nil
		}
	}
	if lastErr != nil {
		return &exitError{code: 1}
	}
	return nil
}

func cmdEmptyTrash() error {
	base := xdgDataHome() + "/Trash"
	if !strings.HasSuffix(base, "/Trash") {
		return &exitError{code: 1}
	}
	for _, d := range []string{"files", "info", "expunged"} {
		dir := base + "/" + d
		if !isDir(dir) {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			_ = os.RemoveAll(dir + "/" + entry.Name())
		}
	}
	return nil
}

func cmdTrashCount() error {
	dir := xdgDataHome() + "/Trash/files"
	if !isDir(dir) {
		say("0\n")
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		say("0\n")
		return nil
	}
	say("%d\n", len(entries))
	return nil
}
