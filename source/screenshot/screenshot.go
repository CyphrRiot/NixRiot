package screenshot

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  `usage: nixriot screenshot | screenshot crop SHOT.ppm "X,Y WxH" FILE.png`,
		code: 1,
	}
}

func Run(args []string) error {
	if len(args) == 0 {
		return capture()
	}
	switch args[0] {
	case "crop":
		if len(args) != 4 {
			return &exitError{
				msg:  `usage: nixriot screenshot crop SHOT.ppm "X,Y WxH" FILE.png`,
				code: 1,
			}
		}
		if err := cropFile(args[1], args[2], args[3]); err != nil {
			return &exitError{msg: err.Error(), code: 1}
		}
		return nil
	default:
		return usageError()
	}
}

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	return filepath.Join(os.TempDir(), "nixriot-"+strconv.Itoa(os.Getuid()))
}

func qsIPC(cfg string, args ...string) error {
	full := append([]string{"-c", cfg, "ipc", "call", "pill"}, args...)
	return exec.Command("qs", full...).Run()
}

func capture() error {
	home, _ := os.UserHomeDir()
	cfg := filepath.Join(home, ".config/panacea")
	pictures := os.Getenv("XDG_PICTURES_DIR")
	if pictures == "" {
		pictures = filepath.Join(home, "Pictures")
	}
	dir := filepath.Join(pictures, "Screenshots")

	if err := os.MkdirAll(runtimeDir(), 0700); err != nil {
		return &exitError{code: 1}
	}
	tmp, err := os.CreateTemp(runtimeDir(), "screenshot-*.ppm")
	if err != nil {
		return &exitError{code: 1}
	}
	shot := tmp.Name()
	_ = tmp.Chmod(0600)
	_ = tmp.Close()
	defer os.Remove(shot)

	frozen := false
	defer func() {
		if frozen {
			_ = qsIPC(cfg, "unfreeze")
		}
	}()

	snap := false
	if err := exec.Command("grim", "-t", "ppm", shot).Run(); err == nil {
		snap = true
	}
	if snap {
		if err := qsIPC(cfg, "freeze", shot); err == nil {
			frozen = true
			time.Sleep(80 * time.Millisecond)
		}
	}

	geomOut, slurpErr := exec.Command("slurp", "-b", "00000060", "-c", "ffffffff", "-w", "1").Output()
	geom := strings.TrimSpace(string(geomOut))
	if slurpErr != nil || geom == "" {
		return nil
	}

	if frozen {
		_ = qsIPC(cfg, "unfreeze")
		frozen = false
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return &exitError{code: 1}
	}
	out := filepath.Join(dir, time.Now().Format("Screenshot_2006-01-02_15-04-05")+".png")

	if snap {
		if err := cropFile(shot, geom, out); err != nil {
			fmt.Fprintf(os.Stderr, "shotcrop: %v\n", err)
			return &exitError{code: 1}
		}
	} else {
		if err := exec.Command("grim", "-g", geom, out).Run(); err != nil {
			return &exitError{code: 1}
		}
	}

	if f, err := os.Open(out); err == nil {
		cmd := exec.Command("wl-copy", "-t", "image/png")
		cmd.Stdin = f
		_ = cmd.Run()
		_ = f.Close()
	}
	_ = qsIPC(cfg, "shotCopied", out)
	return nil
}

func ReadPPM(path string) (int, int, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, nil, err
	}
	if len(data) < 2 || string(data[:2]) != "P6" {
		return 0, 0, nil, fmt.Errorf("shot is not in P6 format")
	}
	var nums []int
	i := 2
	for len(nums) < 3 {
		if i >= len(data) {
			return 0, 0, nil, fmt.Errorf("truncated header")
		}
		c := data[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' {
			i++
			continue
		}
		if c == '#' {
			for i < len(data) && data[i] != '\n' {
				i++
			}
			continue
		}
		j := i
		for j < len(data) && !isSpace(data[j]) {
			j++
		}
		n, err := strconv.Atoi(string(data[i:j]))
		if err != nil {
			return 0, 0, nil, err
		}
		nums = append(nums, n)
		i = j
	}
	i++
	w, h, maxval := nums[0], nums[1], nums[2]
	if maxval != 255 {
		return 0, 0, nil, fmt.Errorf("expected 8 bits per channel, got maxval=%d", maxval)
	}
	if w < 0 || h < 0 || i > len(data) {
		return 0, 0, nil, fmt.Errorf("truncated header")
	}
	pixels := append([]byte(nil), data[i:]...)
	if len(pixels) < w*h*3 {
		return 0, 0, nil, fmt.Errorf("shot is shorter than its header")
	}
	return w, h, pixels, nil
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

func layoutFrame(imgW int) (float64, float64, float64) {
	fallback := [3]float64{0, 0, 1.0}
	out, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return fallback[0], fallback[1], fallback[2]
	}
	var mons []struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
		Scale  float64 `json:"scale"`
	}
	if err := json.Unmarshal(out, &mons); err != nil || len(mons) == 0 {
		return fallback[0], fallback[1], fallback[2]
	}
	minX := math.Inf(1)
	minY := math.Inf(1)
	maxX := math.Inf(-1)
	for _, m := range mons {
		if m.Scale == 0 {
			return fallback[0], fallback[1], fallback[2]
		}
		minX = math.Min(minX, m.X)
		minY = math.Min(minY, m.Y)
		maxX = math.Max(maxX, m.X+m.Width/m.Scale)
	}
	span := maxX - minX
	scale := 1.0
	if span > 0 {
		scale = float64(imgW) / span
	}
	return minX, minY, scale
}

func parseGeom(text string) (int, int, int, int, error) {
	parts := strings.Split(strings.TrimSpace(text), " ")
	if len(parts) != 2 {
		return 0, 0, 0, 0, fmt.Errorf("cannot parse the region: %q", text)
	}
	xy := strings.Split(parts[0], ",")
	wh := strings.Split(parts[1], "x")
	if len(xy) != 2 || len(wh) != 2 {
		return 0, 0, 0, 0, fmt.Errorf("cannot parse the region: %q", text)
	}
	x, err1 := strconv.Atoi(xy[0])
	y, err2 := strconv.Atoi(xy[1])
	w, err3 := strconv.Atoi(wh[0])
	h, err4 := strconv.Atoi(wh[1])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return 0, 0, 0, 0, fmt.Errorf("cannot parse the region: %q", text)
	}
	return x, y, w, h, nil
}

func pngChunk(tag string, payload []byte) []byte {
	body := append([]byte(tag), payload...)
	out := make([]byte, 0, 12+len(payload))
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(payload)))
	out = append(out, lenBuf[:]...)
	out = append(out, body...)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc32.ChecksumIEEE(body))
	out = append(out, crcBuf[:]...)
	return out
}

func encodePNG(w, h int, rows [][]byte) []byte {
	var raw bytes.Buffer
	for _, row := range rows {
		raw.WriteByte(0)
		raw.Write(row)
	}
	var compressed bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&compressed, zlib.DefaultCompression)
	_, _ = zw.Write(raw.Bytes())
	_ = zw.Close()

	var header [13]byte
	binary.BigEndian.PutUint32(header[0:4], uint32(w))
	binary.BigEndian.PutUint32(header[4:8], uint32(h))
	header[8] = 8
	header[9] = 2
	header[10] = 0
	header[11] = 0
	header[12] = 0

	var out bytes.Buffer
	out.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	out.Write(pngChunk("IHDR", header[:]))
	out.Write(pngChunk("IDAT", compressed.Bytes()))
	out.Write(pngChunk("IEND", nil))
	return out.Bytes()
}

func cropFile(src, geomText, dst string) error {
	imgW, imgH, pixels, err := ReadPPM(src)
	if err != nil {
		return err
	}
	offX, offY, scale := layoutFrame(imgW)
	gx, gy, gw, gh, err := parseGeom(geomText)
	if err != nil {
		return err
	}
	x := int(math.RoundToEven((float64(gx) - offX) * scale))
	y := int(math.RoundToEven((float64(gy) - offY) * scale))
	w := int(math.RoundToEven(float64(gw) * scale))
	h := int(math.RoundToEven(float64(gh) * scale))

	x0 := max(0, x)
	y0 := max(0, y)
	x1 := min(imgW, x+w)
	y1 := min(imgH, y+h)
	if x1 <= x0 || y1 <= y0 {
		return fmt.Errorf("the selection is outside the shot")
	}
	rows := make([][]byte, 0, y1-y0)
	for row := y0; row < y1; row++ {
		start := (row*imgW + x0) * 3
		rows = append(rows, pixels[start:start+(x1-x0)*3])
	}
	data := encodePNG(x1-x0, y1-y0, rows)
	if err := os.WriteFile(dst, data, 0644); err != nil {
		return err
	}
	return nil
}
