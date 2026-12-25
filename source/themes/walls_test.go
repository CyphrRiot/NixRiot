package themes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func wallConf(t *testing.T, env *testEnv, path string) {
	t.Helper()
	conf := filepath.Join(env.home, ".config/hypr/wallpaper.conf")
	if err := os.MkdirAll(filepath.Dir(conf), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(conf, []byte("# wallpaper\n$wallpaper = "+path+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestThemesList(t *testing.T) {
	env := newTestEnv(t)
	walls := filepath.Join(env.home, ".config/hypr/wallpaper")
	writeWall(t, filepath.Join(walls, "a.jpg"), "aa", 1700000001)
	writeWall(t, filepath.Join(walls, "custom/own.png"), "own", 1700000002)
	writeWall(t, filepath.Join(walls, "sub/nested.jpeg"), "nest", 1700000003)
	writeWall(t, filepath.Join(walls, "z.webp"), "z", 1700000000)
	writeWall(t, filepath.Join(walls, "custom/sub/skip.webp"), "skip", 1700000004)
	writeWall(t, filepath.Join(walls, "notes.txt"), "txt", 1700000005)
	wallConf(t, env, filepath.Join(walls, "a.jpg"))

	out, err := captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	thumb := func(name string, mtime int64, size int) string {
		return filepath.Join(env.cache, "nixriot", "thumbs",
			fmt.Sprintf("%s-%d-%d.jpg", name, mtime, size))
	}
	want := fmt.Sprintf(
		"a|%s|yes|no|%s\n"+
			"own|%s|no|yes|%s\n"+
			"nested|%s|no|no|%s\n"+
			"z|%s|no|no|%s\n",
		thumb("a", 1700000001, 2), filepath.Join(walls, "a.jpg"),
		thumb("own", 1700000002, 3), filepath.Join(walls, "custom/own.png"),
		thumb("nested", 1700000003, 4), filepath.Join(walls, "sub/nested.jpeg"),
		thumb("z", 1700000000, 1), filepath.Join(walls, "z.webp"),
	)
	if out != want {
		t.Fatalf("list output:\n%s\nwant:\n%s", out, want)
	}

	// Thumbnail failure falls back to the wallpaper path.
	if err := os.RemoveAll(filepath.Join(env.cache, "nixriot")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_FFMPEG_FAIL", "1")
	out, err = captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "a|"+filepath.Join(walls, "a.jpg")+"|yes|no|") {
		t.Fatalf("fallback output:\n%s", out)
	}
}

func TestThemesWarmSetAndDel(t *testing.T) {
	env := newTestEnv(t)
	walls := filepath.Join(env.home, ".config/hypr/wallpaper")
	writeWall(t, filepath.Join(walls, "a.webp"), "a", 1700000000)
	writeWall(t, filepath.Join(walls, "custom/a.webp"), "ca", 1700000001)
	writeWall(t, filepath.Join(walls, "custom/a.jpg"), "cj", 1700000002)
	writeWall(t, filepath.Join(walls, "custom/ab.webp"), "cab", 1700000003)

	out, err := captureRun([]string{"warm"})
	if err != nil || out != "" {
		t.Fatalf("warm = %q err=%v", out, err)
	}
	if _, err := os.Stat(filepath.Join(env.cache, "nixriot", "thumbs", "a-1700000000-1.jpg")); err != nil {
		t.Fatalf("warm thumb missing: %v", err)
	}

	if err := Run([]string{"set"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("set missing arg = %v", err)
	}
	if err := Run([]string{"set", "missing.webp"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("set missing target = %v", err)
	}

	if err := Run([]string{"del", "a"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"custom/a.webp", "custom/a.jpg"} {
		if _, err := os.Stat(filepath.Join(walls, p)); !os.IsNotExist(err) {
			t.Fatalf("%s not deleted: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(walls, "custom/ab.webp")); err != nil {
		t.Fatalf("ab.webp deleted: %v", err)
	}
	if err := Run([]string{"del"}); err == nil || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("del missing arg = %v", err)
	}
}

func TestThemesAdd(t *testing.T) {
	env := newTestEnv(t)
	oldNow := nowUnix
	nowUnix = func() int64 { return 1700000000 }
	t.Cleanup(func() { nowUnix = oldNow })
	oldSwitch := wallSwitcher
	var switched []string
	wallSwitcher = func(path string) error {
		switched = append(switched, path)
		return nil
	}
	t.Cleanup(func() { wallSwitcher = oldSwitch })

	pics := filepath.Join(env.root, "Pictures")
	src := filepath.Join(pics, "My Cool Photo.JPG")
	writeWall(t, src, "img1", 1700000000)
	custom := filepath.Join(env.home, ".config/hypr/wallpaper/custom")

	out, err := captureRun([]string{"add", src})
	if err != nil || out != "my_cool_photo\n" {
		t.Fatalf("add = %q err=%v", out, err)
	}
	dest := filepath.Join(custom, "my_cool_photo.JPG")
	if readFile(dest) != "img1" {
		t.Fatalf("dest content = %q", readFile(dest))
	}
	if len(switched) != 1 || switched[0] != dest {
		t.Fatalf("switch calls = %v", switched)
	}

	// Duplicate content reuses the existing file and prints its stem.
	switched = nil
	out, err = captureRun([]string{"add", src})
	if err != nil || out != "my_cool_photo\n" {
		t.Fatalf("duplicate add = %q err=%v", out, err)
	}
	if len(switched) != 1 || switched[0] != dest {
		t.Fatalf("duplicate switch calls = %v", switched)
	}
	entries, _ := os.ReadDir(custom)
	if len(entries) != 1 {
		t.Fatalf("duplicate created files: %v", entries)
	}

	// Same name with different content gets a timestamped destination.
	writeWall(t, src, "img2", 1700000000)
	out, err = captureRun([]string{"add", src})
	if err != nil || out != "my_cool_photo_1700000000\n" {
		t.Fatalf("collision add = %q err=%v", out, err)
	}
	dest2 := filepath.Join(custom, "my_cool_photo_1700000000.JPG")
	if readFile(dest2) != "img2" {
		t.Fatalf("collision content = %q", readFile(dest2))
	}
	if len(switched) != 2 || switched[1] != dest2 {
		t.Fatalf("collision switch calls = %v", switched)
	}

	// Empty slug falls back to wall_<timestamp>.
	odd := filepath.Join(pics, "%%%.png")
	writeWall(t, odd, "odd", 1700000000)
	out, err = captureRun([]string{"add", odd})
	if err != nil || out != "wall_1700000000\n" {
		t.Fatalf("empty slug add = %q err=%v", out, err)
	}

	// Missing source fails with no stdout.
	out, err = captureRun([]string{"add", filepath.Join(pics, "missing.png")})
	if err == nil || out != "" || err.(interface{ ExitCode() int }).ExitCode() != 1 {
		t.Fatalf("missing add = %q err=%v", out, err)
	}
}

func TestThemesWallUsage(t *testing.T) {
	newTestEnv(t)
	for _, args := range [][]string{
		{"bogus"},
		{"add"},
	} {
		if _, err := captureRun(args); err == nil {
			t.Fatalf("%v should fail", args)
		}
	}
}
