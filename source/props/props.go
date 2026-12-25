package props

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func Run(args []string) error {
	path := ""
	if len(args) > 0 {
		path = args[0]
	}
	fi, err := os.Stat(path)
	if path == "" || err != nil {
		fmt.Println("error\tno such file")
		return &exitError{code: 1}
	}

	emit("name", filepath.Base(path))
	emit("path", path)

	mime := ""
	if fi.IsDir() {
		emit("kind", "inode/directory")
		entries, _ := os.ReadDir(path)
		emit("items", strconv.Itoa(len(entries)))
	} else {
		mime = mimeType(path)
		if mime == "" {
			mime = "unknown"
		}
		emit("kind", mime)
	}

	bytes := fi.Size()
	emit("size_bytes", strconv.FormatInt(bytes, 10))
	emit("size_human", humanSize(bytes))
	emit("modified", fi.ModTime().Format("2006-01-02 15:04:05"))
	if created := birthTime(path); created != "" {
		emit("created", created)
	}
	emit("perms", fi.Mode().String())
	emit("owner", owner(fi))

	switch {
	case strings.HasPrefix(mime, "image/"):
		if have("ffprobe") {
			if wh := ffprobeResolution(path); wh != "" {
				emit("resolution", wh)
			}
		}
	case strings.HasPrefix(mime, "video/") || strings.HasPrefix(mime, "audio/"):
		if have("ffprobe") {
			if strings.HasPrefix(mime, "video/") {
				if wh := ffprobeResolution(path); wh != "" {
					emit("resolution", wh)
				}
			}
			if dur := ffprobeDuration(path); dur != "" {
				emit("duration", dur)
			}
		}
	}
	return nil
}

func emit(key, value string) {
	fmt.Printf("%s\t%s\n", key, value)
}

func have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func mimeType(path string) string {
	out, err := exec.Command("file", "-b", "--mime-type", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func birthTime(path string) string {
	if !have("stat") {
		return ""
	}
	out, err := exec.Command("stat", "-c", "%w", path).Output()
	if err != nil {
		return ""
	}
	s := strings.TrimRight(string(out), "\n")
	if s == "" || s == "-" {
		return ""
	}
	if idx := strings.Index(s, "."); idx >= 0 {
		s = s[:idx]
	}
	return s
}

func owner(fi os.FileInfo) string {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	uid := strconv.FormatUint(uint64(st.Uid), 10)
	gid := strconv.FormatUint(uint64(st.Gid), 10)
	uname := uid
	if u, err := user.LookupId(uid); err == nil && u.Username != "" {
		uname = u.Username
	}
	gname := gid
	if g, err := user.LookupGroupId(gid); err == nil && g.Name != "" {
		gname = g.Name
	}
	return uname + ":" + gname
}

func ffprobeResolution(path string) string {
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height", "-of", "csv=p=0:s=x", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func ffprobeDuration(path string) string {
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration",
		"-of", "default=nw=1:nk=1", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func humanSize(n int64) string {
	if n < 1024 {
		return strconv.FormatInt(n, 10) + "B"
	}
	units := []string{"KB", "MB", "GB", "TB", "PB", "EB"}
	v := float64(n)
	idx := -1
	for v >= 1024 && idx < len(units)-1 {
		v /= 1024
		idx++
	}
	// Match numfmt --to=iec: one decimal below 10, integer at 10 and above,
	// rounding away from zero.
	if v < 10 {
		return fmt.Sprintf("%.1f%s", math.Ceil(v*10)/10, units[idx])
	}
	return fmt.Sprintf("%.0f%s", math.Ceil(v), units[idx])
}
