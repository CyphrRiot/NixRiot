package media

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot media probe PATH | cut PATH START END [DIR] [X Y W H] | crop PATH X Y W H [DIR] | open PATH",
		code: 1,
	}
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "probe":
		return probe(args)
	case "cut":
		return cut(args)
	case "crop":
		return crop(args)
	case "open":
		return open(args)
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

func expandHome(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

func fileExt(p string) string {
	base := filepath.Base(p)
	if idx := strings.LastIndex(base, "."); idx >= 0 {
		return base[idx+1:]
	}
	return ""
}

func outName(src, dir, suffix, ext string) string {
	base := filepath.Base(src)
	if idx := strings.LastIndex(base, "."); idx >= 0 {
		base = base[:idx]
	}
	out := filepath.Join(dir, base+suffix+"."+ext)
	n := 2
	for {
		if _, err := os.Stat(out); os.IsNotExist(err) {
			return out
		} else if err != nil {
			return out
		}
		out = filepath.Join(dir, fmt.Sprintf("%s%s-%d.%s", base, suffix, n, ext))
		n++
	}
}

func runFFmpeg(args []string) error {
	return exec.Command("ffmpeg", args...).Run()
}

func probe(args []string) error {
	p := arg(args, 1)
	if p == "" {
		return &exitError{msg: "media probe: PATH is required", code: 1}
	}
	out, _ := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height", "-show_entries", "format=duration",
		"-of", "default=nw=1:nk=1", p).Output()
	var lines []string
	if len(out) > 0 {
		lines = strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	}
	w, h, d := "0", "0", "0"
	if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
		w = strings.TrimSpace(lines[0])
	}
	if len(lines) > 1 && strings.TrimSpace(lines[1]) != "" {
		h = strings.TrimSpace(lines[1])
	}
	if len(lines) > 2 && strings.TrimSpace(lines[2]) != "" {
		d = strings.TrimSpace(lines[2])
	}
	fmt.Printf("%s|%s|%s\n", d, w, h)
	return nil
}

func cut(args []string) error {
	p := arg(args, 1)
	start := arg(args, 2)
	end := arg(args, 3)
	if p == "" || start == "" || end == "" {
		return &exitError{msg: "media cut: PATH, START and END are required", code: 1}
	}
	audioOut, _ := exec.Command("ffprobe", "-v", "error", "-select_streams", "a",
		"-show_entries", "stream=index", "-of", "csv=p=0", p).Output()
	hasAudio := strings.TrimSpace(strings.SplitN(string(audioOut), "\n", 2)[0]) != ""

	var silence, aenc []string
	if hasAudio {
		aenc = []string{"-c:a", "copy"}
	} else {
		silence = []string{"-f", "lavfi", "-i", "anullsrc=channel_layout=stereo:sample_rate=48000"}
		aenc = []string{"-c:a", "aac", "-b:a", "96k", "-shortest"}
	}

	dir := arg(args, 4)
	if dir == "" {
		dir = filepath.Dir(p)
	}
	dir = expandHome(dir)
	x, y, w, h := arg(args, 5), arg(args, 6), arg(args, 7), arg(args, 8)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	outPath := outName(p, dir, "-cut", fileExt(p))
	base := []string{"-v", "error", "-y", "-ss", start, "-to", end, "-i", p}

	if w != "" && w != "0" {
		a := append([]string{}, base...)
		a = append(a, silence...)
		a = append(a, "-vf", fmt.Sprintf("crop=%s:%s:%s:%s", w, h, x, y),
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p")
		a = append(a, aenc...)
		a = append(a, "-movflags", "+faststart", outPath)
		if err := runFFmpeg(a); err != nil {
			return &exitError{code: 1}
		}
	} else {
		a := append([]string{}, base...)
		a = append(a, silence...)
		a = append(a, "-c:v", "copy")
		a = append(a, aenc...)
		a = append(a, "-avoid_negative_ts", "make_zero", "-movflags", "+faststart", outPath)
		if err := runFFmpeg(a); err != nil {
			b := append([]string{}, base...)
			b = append(b, silence...)
			b = append(b, "-c:v", "libx264", "-preset", "veryfast", "-crf", "20",
				"-pix_fmt", "yuv420p")
			b = append(b, aenc...)
			b = append(b, "-movflags", "+faststart", outPath)
			if err := runFFmpeg(b); err != nil {
				return &exitError{code: 1}
			}
		}
	}
	fmt.Println(outPath)
	return nil
}

func crop(args []string) error {
	p := arg(args, 1)
	x, y, w, h := arg(args, 2), arg(args, 3), arg(args, 4), arg(args, 5)
	if p == "" || x == "" || y == "" || w == "" || h == "" {
		return &exitError{msg: "media crop: PATH, X, Y, W and H are required", code: 1}
	}
	dir := arg(args, 6)
	if dir == "" {
		dir = filepath.Dir(p)
	}
	dir = expandHome(dir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	ext := fileExt(p)
	switch strings.ToLower(ext) {
	case "gif", "png", "jpg", "jpeg", "webp", "bmp":
	default:
		ext = "png"
	}
	outPath := outName(p, dir, "-crop", ext)
	a := []string{"-v", "error", "-y", "-i", p, "-vf", fmt.Sprintf("crop=%s:%s:%s:%s", w, h, x, y)}
	if strings.EqualFold(ext, "gif") {
		a = append(a, "-loop", "0")
	}
	a = append(a, outPath)
	if err := runFFmpeg(a); err != nil {
		return &exitError{code: 1}
	}
	fmt.Println(outPath)
	return nil
}

func open(args []string) error {
	f := arg(args, 1)
	if strings.HasPrefix(f, "file://") {
		raw := strings.TrimPrefix(f, "file://")
		if dec, err := url.PathUnescape(raw); err == nil {
			f = dec
		} else {
			f = raw
		}
	}
	if f == "" {
		return &exitError{code: 1}
	}
	home, _ := os.UserHomeDir()
	if err := exec.Command("qs", "-p", filepath.Join(home, ".config/panacea"),
		"ipc", "call", "pill", "media", f).Run(); err != nil {
		return &exitError{code: 1}
	}
	return nil
}
