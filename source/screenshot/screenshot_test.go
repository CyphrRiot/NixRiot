package screenshot

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testBash string
var testCP string

func makePPM(t *testing.T, path string, w, h int, pixels []byte) {
	t.Helper()
	if len(pixels) != w*h*3 {
		t.Fatalf("pixel length %d, want %d", len(pixels), w*h*3)
	}
	data := append([]byte("P6\n"+itoa(w)+" "+itoa(h)+"\n255\n"), pixels...)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func testPixels(w, h int) []byte {
	p := make([]byte, w*h*3)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 3
			p[i] = byte((x*13 + y*7) % 256)
			p[i+1] = byte((x*5 + y*11 + 3) % 256)
			p[i+2] = byte((x*3 + y*17 + 9) % 256)
		}
	}
	return p
}

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root     string
	bin      string
	home     string
	runtime  string
	pictures string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for screenshot tests: %v", err)
		}
		testBash = bash
		cp, err := exec.LookPath("cp")
		if err != nil {
			t.Fatalf("cp required for screenshot tests: %v", err)
		}
		testCP = cp
	}
	root := t.TempDir()
	env := &testEnv{
		root:     root,
		bin:      filepath.Join(root, "bin"),
		home:     filepath.Join(root, "home"),
		runtime:  filepath.Join(root, "run"),
		pictures: filepath.Join(root, "pictures"),
	}
	for _, d := range []string{env.bin, env.home, env.runtime, env.pictures} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_RUNTIME_DIR", env.runtime)
	t.Setenv("XDG_PICTURES_DIR", env.pictures)
	t.Setenv("FAKE_GRIM_LOG", filepath.Join(root, "grim.log"))
	t.Setenv("FAKE_SLURP_LOG", filepath.Join(root, "slurp.log"))
	t.Setenv("FAKE_QS_LOG", filepath.Join(root, "qs.log"))
	t.Setenv("FAKE_HYPR_LOG", filepath.Join(root, "hypr.log"))
	t.Setenv("FAKE_COPY_LOG", filepath.Join(root, "copy.log"))
	t.Setenv("FAKE_MONITORS", `[{"x":0,"y":0,"width":10,"height":10,"scale":1}]`)
	t.Setenv("FAKE_SLURP_GEOM", "")
	t.Setenv("FAKE_GRIM_SNAP_FAIL", "0")
	t.Setenv("FAKE_GRIM_GEOM_FAIL", "0")
	t.Setenv("FAKE_SLURP_FAIL", "0")
	t.Setenv("FAKE_QS_FREEZE_FAIL", "0")
	writeTool(t, env.bin, "hyprctl", `
printf '%s\n' "$*" >> "$FAKE_HYPR_LOG"
printf '%s' "$FAKE_MONITORS"
`)
	writeTool(t, env.bin, "grim", `
printf '%s\n' "$*" >> "$FAKE_GRIM_LOG"
if [ "$1" = "-t" ] && [ "$2" = "ppm" ]; then
  if [ "$FAKE_GRIM_SNAP_FAIL" = "1" ]; then exit 1; fi
  `+testCP+` "$FAKE_PPM_FILE" "$3"
  exit 0
fi
if [ "$1" = "-g" ]; then
  if [ "$FAKE_GRIM_GEOM_FAIL" = "1" ]; then exit 1; fi
  printf 'fallbackpng' > "$3"
  exit 0
fi
exit 1
`)
	writeTool(t, env.bin, "slurp", `
printf '%s\n' "$*" >> "$FAKE_SLURP_LOG"
if [ "$FAKE_SLURP_FAIL" = "1" ]; then exit 1; fi
if [ -n "$FAKE_SLURP_GEOM" ]; then printf '%s\n' "$FAKE_SLURP_GEOM"; fi
`)
	writeTool(t, env.bin, "qs", `
printf '%s\n' "$*" >> "$FAKE_QS_LOG"
if [ "$FAKE_QS_FREEZE_FAIL" = "1" ]; then
  case "$*" in *"pill freeze "*) exit 1 ;; esac
fi
exit 0
`)
	writeTool(t, env.bin, "wl-copy", `
printf '%s\n' "$*" >> "$FAKE_COPY_LOG"
exit 0
`)
	return env
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestCropSingleMonitor(t *testing.T) {
	env := newTestEnv(t)
	t.Setenv("FAKE_MONITORS", `[{"x":0,"y":0,"width":10,"height":10,"scale":1}]`)
	ppm := filepath.Join(env.root, "shot.ppm")
	pix := testPixels(10, 10)
	makePPM(t, ppm, 10, 10, pix)
	out := filepath.Join(env.root, "out.png")
	if err := Run([]string{"crop", ppm, "2,1 3x2", out}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 3 || img.Bounds().Dy() != 2 {
		t.Fatalf("bounds = %v", img.Bounds())
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			srcIdx := ((y+1)*10 + (x + 2)) * 3
			if byte(r>>8) != pix[srcIdx] || byte(g>>8) != pix[srcIdx+1] || byte(b>>8) != pix[srcIdx+2] {
				t.Fatalf("pixel %d,%d = %d,%d,%d want %d,%d,%d", x, y, byte(r>>8), byte(g>>8), byte(b>>8), pix[srcIdx], pix[srcIdx+1], pix[srcIdx+2])
			}
		}
	}
	if readFile(filepath.Join(env.root, "hypr.log")) == "" {
		t.Fatal("hyprctl not called")
	}
}

func TestCropMultiMonitorNegativeAndRounding(t *testing.T) {
	env := newTestEnv(t)
	t.Setenv("FAKE_MONITORS", `[{"x":-10,"y":-5,"width":20,"height":10,"scale":1},{"x":10,"y":0,"width":20,"height":10,"scale":1}]`)
	ppm := filepath.Join(env.root, "shot.ppm")
	pix := testPixels(80, 20)
	makePPM(t, ppm, 80, 20, pix)
	out := filepath.Join(env.root, "out.png")
	if err := Run([]string{"crop", ppm, "-10,-5 2x2", out}); err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(out)
	img, err := png.Decode(f)
	_ = f.Close()
	if err != nil || img.Bounds().Dx() != 4 || img.Bounds().Dy() != 4 {
		t.Fatalf("negative origin bounds = %v err=%v", img.Bounds(), err)
	}

	t.Setenv("FAKE_MONITORS", `[{"x":0,"y":0,"width":20,"height":10,"scale":1}]`)
	ppm2 := filepath.Join(env.root, "half.ppm")
	makePPM(t, ppm2, 10, 10, testPixels(10, 10))
	for _, tc := range []struct {
		geom string
		w, h int
	}{
		{"1,1 4x4", 2, 2}, // 0.5 and 1.5 round to even: x=0
		{"3,1 4x4", 2, 2}, // x=round(1.5)=2
	} {
		if err := Run([]string{"crop", ppm2, tc.geom, out}); err != nil {
			t.Fatal(err)
		}
		f, _ := os.Open(out)
		img, err := png.Decode(f)
		_ = f.Close()
		if err != nil || img.Bounds().Dx() != tc.w || img.Bounds().Dy() != tc.h {
			t.Fatalf("%s bounds = %v err=%v", tc.geom, img.Bounds(), err)
		}
	}
}

func TestCropErrors(t *testing.T) {
	env := newTestEnv(t)
	cases := []struct {
		name string
		ppm  []byte
		geom string
		want string
	}{
		{"not p6", []byte("P3\n1 1\n255\n0 0 0\n"), "0,0 1x1", "shot is not in P6 format"},
		{"maxval", append([]byte("P6\n1 1\n100\n"), 1, 2, 3), "0,0 1x1", "expected 8 bits per channel, got maxval=100"},
		{"truncated", []byte("P6\n1 1"), "0,0 1x1", "truncated header"},
		{"short", append([]byte("P6\n2 2\n255\n"), 1, 2, 3), "0,0 1x1", "shot is shorter than its header"},
		{"geom", append([]byte("P6\n2 2\n255\n"), make([]byte, 12)...), "bad", "cannot parse the region"},
		{"outside", append([]byte("P6\n2 2\n255\n"), make([]byte, 12)...), "50,50 1x1", "the selection is outside the shot"},
	}
	for _, tc := range cases {
		path := filepath.Join(env.root, strings.ReplaceAll(tc.name, " ", "_")+".ppm")
		if err := os.WriteFile(path, tc.ppm, 0644); err != nil {
			t.Fatal(err)
		}
		err := Run([]string{"crop", path, tc.geom, filepath.Join(env.root, "bad.png")})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s error = %v, want %q", tc.name, err, tc.want)
		}
	}

	// Comments in the PPM header are ignored.
	path := filepath.Join(env.root, "comment.ppm")
	body := append([]byte("P6\n# hello\n2 1\n255\n"), 1, 2, 3, 4, 5, 6)
	if err := os.WriteFile(path, body, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_MONITORS", `[{"x":0,"y":0,"width":2,"height":1,"scale":1}]`)
	if err := Run([]string{"crop", path, "0,0 2x1", filepath.Join(env.root, "ok.png")}); err != nil {
		t.Fatalf("comment ppm: %v", err)
	}

	for _, args := range [][]string{{"bogus"}, {"crop"}, {"crop", "a", "b", "c", "d"}} {
		if err := Run(args); err == nil {
			t.Fatalf("%v should fail", args)
		}
	}
}

func TestCaptureFrozen(t *testing.T) {
	env := newTestEnv(t)
	ppm := filepath.Join(env.root, "shot.ppm")
	makePPM(t, ppm, 10, 10, testPixels(10, 10))
	t.Setenv("FAKE_PPM_FILE", ppm)
	t.Setenv("FAKE_SLURP_GEOM", "2,1 3x2")
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(env.pictures, "Screenshots", "Screenshot_*.png"))
	if len(files) != 1 {
		t.Fatalf("screenshot files = %v", files)
	}
	f, err := os.Open(files[0])
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(f)
	_ = f.Close()
	if err != nil || img.Bounds().Dx() != 3 || img.Bounds().Dy() != 2 {
		t.Fatalf("saved png = %v err=%v", img.Bounds(), err)
	}
	qsLog := readFile(os.Getenv("FAKE_QS_LOG"))
	if !strings.Contains(qsLog, "ipc call pill freeze ") ||
		!strings.Contains(qsLog, "ipc call pill unfreeze") ||
		!strings.Contains(qsLog, "ipc call pill shotCopied "+files[0]) {
		t.Fatalf("qs log:\n%s", qsLog)
	}
	grimLog := readFile(os.Getenv("FAKE_GRIM_LOG"))
	if !strings.HasPrefix(grimLog, "-t ppm "+filepath.Join(env.runtime, "nixriot", "screenshot-")) {
		t.Fatalf("grim log = %q", grimLog)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_SLURP_LOG"))); got != "-b 00000060 -c ffffffff -w 1" {
		t.Fatalf("slurp log = %q", got)
	}
	if got := strings.TrimSpace(readFile(os.Getenv("FAKE_COPY_LOG"))); got != "-t image/png" {
		t.Fatalf("wl-copy log = %q", got)
	}
	leftovers, _ := filepath.Glob(filepath.Join(env.runtime, "nixriot", "screenshot-*.ppm"))
	if len(leftovers) != 0 {
		t.Fatalf("temp ppm left: %v", leftovers)
	}
}

func TestCaptureCancel(t *testing.T) {
	env := newTestEnv(t)
	ppm := filepath.Join(env.root, "shot.ppm")
	makePPM(t, ppm, 10, 10, testPixels(10, 10))
	t.Setenv("FAKE_PPM_FILE", ppm)
	t.Setenv("FAKE_SLURP_FAIL", "1")
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(env.pictures, "Screenshots", "*.png"))
	if len(files) != 0 {
		t.Fatalf("cancel saved files: %v", files)
	}
	qsLog := readFile(os.Getenv("FAKE_QS_LOG"))
	if !strings.Contains(qsLog, "ipc call pill unfreeze") {
		t.Fatalf("cancel did not unfreeze:\n%s", qsLog)
	}
	leftovers, _ := filepath.Glob(filepath.Join(env.runtime, "nixriot", "screenshot-*.ppm"))
	if len(leftovers) != 0 {
		t.Fatalf("temp ppm left: %v", leftovers)
	}
}

func TestCaptureFallbackAndFreezeFailure(t *testing.T) {
	env := newTestEnv(t)
	ppm := filepath.Join(env.root, "shot.ppm")
	makePPM(t, ppm, 10, 10, testPixels(10, 10))
	t.Setenv("FAKE_PPM_FILE", ppm)
	t.Setenv("FAKE_SLURP_GEOM", "1,1 2x2")
	t.Setenv("FAKE_GRIM_SNAP_FAIL", "1")
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(env.pictures, "Screenshots", "Screenshot_*.png"))
	if len(files) != 1 || readFile(files[0]) != "fallbackpng" {
		t.Fatalf("fallback files = %v content=%q", files, func() string {
			if len(files) == 1 {
				return readFile(files[0])
			}
			return ""
		}())
	}
	grimLog := readFile(os.Getenv("FAKE_GRIM_LOG"))
	if !strings.Contains(grimLog, "-g 1,1 2x2 "+files[0]) {
		t.Fatalf("fallback grim log = %q", grimLog)
	}
	if strings.Contains(readFile(os.Getenv("FAKE_QS_LOG")), "pill freeze") {
		t.Fatalf("snapshot failure still froze:\n%s", readFile(os.Getenv("FAKE_QS_LOG")))
	}

	// If freeze fails but the snapshot exists, crop the snapshot without unfreezing.
	env2 := newTestEnv(t)
	ppm2 := filepath.Join(env2.root, "shot.ppm")
	makePPM(t, ppm2, 10, 10, testPixels(10, 10))
	t.Setenv("FAKE_PPM_FILE", ppm2)
	t.Setenv("FAKE_SLURP_GEOM", "2,1 3x2")
	t.Setenv("FAKE_QS_FREEZE_FAIL", "1")
	if err := Run(nil); err != nil {
		t.Fatal(err)
	}
	files, _ = filepath.Glob(filepath.Join(env2.pictures, "Screenshots", "Screenshot_*.png"))
	if len(files) != 1 {
		t.Fatalf("freeze-fail files = %v", files)
	}
	if strings.Contains(readFile(os.Getenv("FAKE_QS_LOG")), "pill unfreeze") {
		t.Fatalf("failed freeze still unfroze:\n%s", readFile(os.Getenv("FAKE_QS_LOG")))
	}
	f, _ := os.Open(files[0])
	img, err := png.Decode(f)
	_ = f.Close()
	if err != nil || img.Bounds().Dx() != 3 || img.Bounds().Dy() != 2 {
		t.Fatalf("freeze-fail png = %v err=%v", img.Bounds(), err)
	}
}
