package files

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type lsblkNode struct {
	Path       string      `json:"path"`
	KName      string      `json:"kname"`
	Type       string      `json:"type"`
	RM         any         `json:"rm"`
	Hotplug    any         `json:"hotplug"`
	Tran       string      `json:"tran"`
	Subsystems string      `json:"subsystems"`
	Size       int64       `json:"size"`
	Fstype     string      `json:"fstype"`
	Label      string      `json:"label"`
	Mountpoint string      `json:"mountpoint"`
	PKName     string      `json:"pkname"`
	Model      string      `json:"model"`
	Children   []lsblkNode `json:"children"`
}

func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	case nil:
		return false
	default:
		return true
	}
}

func parseLsblkJSON(data string) []lsblkNode {
	var root struct {
		Blockdevices []lsblkNode `json:"blockdevices"`
	}
	if err := json.Unmarshal([]byte(data), &root); err != nil {
		return nil
	}
	return root.Blockdevices
}

func flattenNodes(nodes []lsblkNode) []lsblkNode {
	out := make([]lsblkNode, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n)
		if len(n.Children) > 0 {
			out = append(out, flattenNodes(n.Children)...)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func containsOneInFirstTwo(s string) bool {
	fields := strings.Fields(s)
	for i := 0; i < len(fields) && i < 2; i++ {
		if fields[i] == "1" {
			return true
		}
	}
	return false
}

var (
	gvfsHostRe  = regexp.MustCompile(`^[a-zA-Z0-9+.-]*:host=`)
	gvfsShareRe = regexp.MustCompile(`%2C.*$`)
	volumeRe    = regexp.MustCompile(`^[ \t]*Volume\([0-9]+\):[ \t]*(.+)$`)
	udisksRe    = regexp.MustCompile(`^Mounted .* at (.*)\.$`)
)

func cmdDisks() error {
	results := make([]string, 0, 8)
	seen := make(map[string]bool)

	// Mounted filesystems from df.
	trimmed := strings.TrimSpace(runOutput("df", "-B1", "--output=source,target,size,used",
		"-x", "tmpfs", "-x", "devtmpfs", "-x", "squashfs", "-x", "overlay",
		"-x", "efivarfs", "-x", "ramfs"))
	if trimmed != "" {
		lines := strings.Split(trimmed, "\n")
		for _, line := range lines[1:] {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			src, target, size, used := fields[0], fields[1], fields[2], fields[3]
			if !strings.HasPrefix(src, "/dev/") {
				continue
			}
			skip := false
			for _, prefix := range []string{"/boot", "/efi", "/var/lib/docker", "/snap"} {
				if strings.HasPrefix(target, prefix) {
					skip = true
					break
				}
			}
			if skip || seen[src] {
				continue
			}
			seen[src] = true

			lbl := strings.TrimSpace(runOutput("lsblk", "-d", "-no", "LABEL", src))
			if lbl == "" {
				if target == "/" {
					lbl = "System"
				} else {
					lbl = pathBase(target)
				}
			}
			info := strings.ToLower(strings.TrimSpace(runOutput("lsblk", "-d", "-no", "RM,HOTPLUG,TRAN,SUBSYSTEMS", src)))
			pk := strings.TrimSpace(runOutput("lsblk", "-no", "PKNAME", src))
			pInfo := ""
			if pk != "" {
				pInfo = strings.ToLower(strings.TrimSpace(runOutput("lsblk", "-d", "-no", "RM,HOTPLUG,TRAN,SUBSYSTEMS", "/dev/"+pk)))
			}
			isRem := strings.HasPrefix(target, "/run/media/") ||
				strings.HasPrefix(target, "/media/") ||
				strings.Contains(info, "usb") ||
				strings.Contains(pInfo, "usb") ||
				strings.Contains(info, "mmc") ||
				containsOneInFirstTwo(info)
			kind := "disk"
			if isRem {
				kind = "removable"
			}
			results = append(results, fmt.Sprintf("%s|%s|%s|%s|%s|%s",
				kind, target, lbl, size, used, src))
		}
	}

	// Unmounted removable devices from lsblk JSON.
	all := flattenNodes(parseLsblkJSON(runOutput("lsblk", "-J", "-b", "-o",
		"PATH,KNAME,TYPE,RM,HOTPLUG,TRAN,SUBSYSTEMS,SIZE,FSTYPE,LABEL,MOUNTPOINT,PKNAME,MODEL")))
	devMap := make(map[string]int)
	for i, d := range all {
		key := d.KName
		if key == "" {
			key = strings.ReplaceAll(d.Path, "/dev/", "")
		}
		devMap[key] = i
	}
	for _, d := range all {
		p := d.Path
		if !strings.HasPrefix(p, "/dev/") ||
			strings.HasPrefix(p, "/dev/zram") ||
			strings.HasPrefix(p, "/dev/loop") ||
			strings.HasPrefix(p, "/dev/sr") {
			continue
		}
		if d.Fstype == "" || d.Fstype == "swap" {
			continue
		}
		if d.Mountpoint != "" || seen[p] {
			continue
		}
		tran := strings.ToLower(d.Tran)
		subs := strings.ToLower(d.Subsystems)
		rm := truthy(d.RM)
		hp := truthy(d.Hotplug)
		pTran, pSubs, pModel := "", "", ""
		pRM := false
		if idx, ok := devMap[d.PKName]; ok && d.PKName != "" {
			pdev := &all[idx]
			pTran = strings.ToLower(pdev.Tran)
			pSubs = strings.ToLower(pdev.Subsystems)
			pRM = truthy(pdev.RM)
			pModel = pdev.Model
		}
		isRem := tran == "usb" || pTran == "usb" ||
			strings.Contains(subs, "usb") || strings.Contains(pSubs, "usb") ||
			rm || hp || pRM
		if !isRem {
			continue
		}
		seen[p] = true
		lbl := firstNonEmpty(d.Label, d.Model, pModel, pathBase(p))
		results = append(results, fmt.Sprintf("removable||%s|%d|0|%s", lbl, d.Size, p))
	}

	// MTP and GVFS mounts in /proc/mounts.
	if data, err := os.ReadFile(procMountsPath); err == nil {
		mtpFS := map[string]bool{
			"fuse.mtpfs": true, "mtpfs": true, "jmtpfs": true, "simple-mtpfs": true,
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 3 {
				continue
			}
			target, fsType := fields[1], fields[2]
			if mtpFS[fsType] {
				if isDir(target) {
					results = append(results, fmt.Sprintf("removable|%s|%s|0|0|mtp", target, pathBase(target)))
				}
				continue
			}
			if fsType != "fuse.gvfsd-fuse" || !isDir(target) {
				continue
			}
			entries, err := os.ReadDir(target)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				devName := entry.Name()
				devPath := target + "/" + devName
				if !isDir(devPath) {
					continue
				}
				pretty := gvfsHostRe.ReplaceAllString(devName, "")
				pretty = gvfsShareRe.ReplaceAllString(pretty, "")
				pretty = strings.ReplaceAll(pretty, "%20", " ")
				pretty = strings.ReplaceAll(pretty, "_", " ")
				if pretty == "" {
					pretty = devName
				}
				results = append(results, fmt.Sprintf("removable|%s|%s|0|0|gvfs", devPath, pretty))
			}
		}
	}

	// Unmounted MTP volumes reported by gio.
	gioOut := runOutput("gio", "mount", "-li")
	name, usb := "", ""
	isMTP, mounted := false, false
	addMTP := func() {
		if isMTP && usb != "" && name != "" && !mounted {
			results = append(results, fmt.Sprintf("removable||%s|0|0|mtp:%s", name, usb))
		}
	}
	for _, line := range strings.Split(gioOut, "\n") {
		if m := volumeRe.FindStringSubmatch(line); m != nil {
			addMTP()
			name = strings.TrimSpace(m[1])
			usb = ""
			isMTP = false
			mounted = false
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "Mount(") {
			mounted = true
		}
		if strings.Contains(line, "GProxyVolumeMonitorMTP") {
			isMTP = true
		}
		if idx := strings.Index(line, "unix-device:"); idx >= 0 {
			val := strings.TrimSpace(line[idx+len("unix-device:"):])
			usb = strings.Trim(val, "'\"")
		}
	}
	addMTP()

	for _, r := range results {
		say("%s\n", r)
	}
	return nil
}

func firstOutputLine(out string) string {
	if out == "" {
		return ""
	}
	line := strings.SplitN(out, "\n", 2)[0]
	return strings.TrimRight(line, "\r")
}

func findmntTarget(dev string) string {
	return firstOutputLine(runOutput("findmnt", "-n", "-o", "TARGET", dev))
}

func parseUdisksMount(out string) string {
	var matches []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if m := udisksRe.FindStringSubmatch(line); m != nil {
			matches = append(matches, strings.TrimSuffix(m[1], "."))
		}
	}
	return strings.Join(matches, "\n")
}

func cmdMountDisk(args []string) error {
	dev := arg(args, 0)
	if dev == "" {
		return &exitError{code: 1}
	}
	if strings.HasPrefix(dev, "mtp:") {
		_ = exec.Command("gio", "mount", "-d", strings.TrimPrefix(dev, "mtp:")).Run()
		matches, _ := filepath.Glob(gvfsMtpGlob)
		if len(matches) > 0 && isDir(matches[0]) {
			say("%s\n", matches[0])
			return nil
		}
	}
	if mp := findmntTarget(dev); mp != "" && isDir(mp) {
		say("%s\n", mp)
		return nil
	}
	out, err := exec.Command("udisksctl", "mount", "-b", dev).CombinedOutput()
	if err == nil {
		mp := parseUdisksMount(string(out))
		if mp != "" && isDir(mp) {
			say("%s\n", mp)
			return nil
		}
	}
	_ = exec.Command("gio", "mount", "-d", dev).Run()
	if mp := findmntTarget(dev); mp != "" && isDir(mp) {
		say("%s\n", mp)
		return nil
	}
	return nil
}

func cmdUnmountDisk(args []string) error {
	target := arg(args, 0)
	if target == "" {
		return &exitError{code: 1}
	}
	if blockDeviceCheck(target) {
		if err := exec.Command("udisksctl", "unmount", "-b", target).Run(); err == nil {
			return nil
		}
		if err := exec.Command("gio", "mount", "-u", target).Run(); err == nil {
			return nil
		}
		return &exitError{code: 1}
	}
	if err := exec.Command("udisksctl", "unmount", "-p", target).Run(); err == nil {
		return nil
	}
	source := strings.TrimRight(runOutput("findmnt", "-n", "-o", "SOURCE", target), "\n")
	if err := exec.Command("udisksctl", "unmount", "-b", source).Run(); err == nil {
		return nil
	}
	if err := exec.Command("gio", "mount", "-u", target).Run(); err == nil {
		return nil
	}
	return &exitError{code: 1}
}

func fuserCount(path string) int {
	out, _ := exec.Command("fuser", "-m", path).Output()
	return len(strings.Fields(string(out)))
}

func cmdEjectDisk(args []string) error {
	target := arg(args, 0)
	if target == "" {
		return &exitError{code: 1}
	}
	var dev string
	if blockDeviceCheck(target) {
		dev = target
	} else {
		dev = firstOutputLine(runOutput("findmnt", "-n", "-o", "SOURCE", "--target", target))
	}
	if dev != "" && blockDeviceCheck(dev) {
		_ = exec.Command("sync").Run()
		parent := firstOutputLine(runOutput("lsblk", "-no", "PKNAME", dev))
		whole := "/dev/" + parent
		if parent == "" {
			whole = "/dev/" + pathBase(dev)
		}
		out := runOutput("lsblk", "-lnpo", "NAME,MOUNTPOINT", whole)
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) <= 1 {
				continue
			}
			part := fields[0]
			if err := exec.Command("udisksctl", "unmount", "-b", part).Run(); err != nil {
				if err2 := exec.Command("umount", part).Run(); err2 != nil {
					busy := fuserCount(part)
					say("ERROR busy %d\n", busy)
					return &exitError{code: 1}
				}
			}
		}
		_ = exec.Command("udisksctl", "power-off", "-b", whole).Run()
		say("OK\n")
		return nil
	}
	if err := exec.Command("gio", "mount", "-e", target).Run(); err != nil {
		if err2 := exec.Command("gio", "mount", "-u", target).Run(); err2 == nil {
			say("OK\n")
			return nil
		}
		say("ERROR fail\n")
		return &exitError{code: 1}
	}
	say("OK\n")
	return nil
}

func cmdAutomount() error {
	out := runOutput("lsblk", "-J", "-o", "PATH,TYPE,FSTYPE,MOUNTPOINT,RM,HOTPLUG,TRAN")
	nodes := parseLsblkJSON(out)
	skip := map[string]bool{
		"": true, "swap": true, "crypto_LUKS": true,
		"LVM2_member": true, "linux_raid_member": true,
	}
	rem := func(n *lsblkNode) bool {
		if n == nil {
			return false
		}
		return truthy(n.RM) || truthy(n.Hotplug) || n.Tran == "usb" || n.Tran == "mmc"
	}
	var walk func([]lsblkNode, *lsblkNode)
	walk = func(list []lsblkNode, parent *lsblkNode) {
		for i := range list {
			n := &list[i]
			if (n.Type == "part" || n.Type == "disk") &&
				!skip[n.Fstype] && n.Mountpoint == "" && (rem(n) || rem(parent)) {
				_ = exec.Command("udisksctl", "mount", "-b", n.Path, "--no-user-interaction").Run()
			}
			next := parent
			if parent == nil {
				next = n
			}
			walk(n.Children, next)
		}
	}
	walk(nodes, nil)
	return nil
}
