package files

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var testBash string

func needBash(t *testing.T) string {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for files tests: %v", err)
		}
		testBash = bash
	}
	return testBash
}

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	bash := needBash(t)
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+bash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root string
	bin  string
	home string
	data string
	orig string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	needBash(t)
	root := t.TempDir()
	env := &testEnv{
		root: root,
		bin:  filepath.Join(root, "bin"),
		home: filepath.Join(root, "home"),
		data: filepath.Join(root, "data"),
		orig: os.Getenv("PATH"),
	}
	for _, d := range []string{env.bin, env.home, env.data} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", env.home)
	t.Setenv("XDG_DATA_HOME", env.data)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "usr-share"))
	t.Setenv("PATH", env.bin+string(os.PathListSeparator)+env.orig)
	oldApp := systemAppDirs
	systemAppDirs = []string{filepath.Join(root, "sys-apps")}
	t.Cleanup(func() { systemAppDirs = oldApp })
	return env
}

func captureRun(t *testing.T, args ...string) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := Run(args)
	_ = w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

func exitCode(err error) int {
	if ec, ok := err.(interface{ ExitCode() int }); ok {
		return ec.ExitCode()
	}
	if err == nil {
		return 0
	}
	return -1
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func desktopFile(name, body string) string {
	return "[Desktop Entry]\n" + body
}

func waitFor(t *testing.T, path, want string) string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		data, _ := os.ReadFile(path)
		if strings.Contains(string(data), want) {
			return string(data)
		}
		time.Sleep(10 * time.Millisecond)
	}
	data, _ := os.ReadFile(path)
	t.Fatalf("timed out waiting for %q in %s; got %q", want, path, string(data))
	return ""
}

func TestList(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.home, "dir")
	for _, name := range []string{"sub", "b.txt", "A.txt", "image.png", "noext", ".hidden"} {
		if name == "sub" {
			if err := os.MkdirAll(filepath.Join(dir, name), 0755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		content := "hello"
		if name == "A.txt" {
			content = "a"
		}
		writeFile(t, filepath.Join(dir, name), content, 0644)
	}
	writeFile(t, filepath.Join(dir, "archive.zip"), "zip", 0644)
	if err := os.Chtimes(filepath.Join(dir, "b.txt"), time.Unix(1700000000, 0), time.Unix(1700000000, 0)); err != nil {
		t.Fatal(err)
	}
	out, err := captureRun(t, "list", dir)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 6 {
		t.Fatalf("list lines = %v", lines)
	}
	if !strings.HasPrefix(lines[0], "d|sub|0|") || !strings.HasSuffix(lines[0], "|inode/directory") {
		t.Fatalf("dir line = %q", lines[0])
	}
	wantOrder := []string{"A.txt", "archive.zip", "b.txt", "image.png", "noext"}
	for i, name := range wantOrder {
		fields := strings.Split(lines[i+1], "|")
		if len(fields) != 5 || fields[0] != "f" || fields[1] != name {
			t.Fatalf("line %d = %q, want file %s", i+1, lines[i+1], name)
		}
	}
	if lines[3] != "f|b.txt|5|1700000000|text/plain" {
		t.Fatalf("b.txt line = %q", lines[3])
	}
	if !strings.HasSuffix(lines[2], "|application/zip") || !strings.HasSuffix(lines[4], "|image/png") ||
		!strings.HasSuffix(lines[5], "|application/octet-stream") {
		t.Fatalf("mime lines = %q", lines)
	}

	out, err = captureRun(t, "list", "~/dir", "hidden")
	if err != nil {
		t.Fatal(err)
	}
	lines = strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 7 || !strings.HasPrefix(lines[1], "f|.hidden|") {
		t.Fatalf("hidden list lines = %v", lines)
	}
	out, err = captureRun(t, "list", filepath.Join(env.home, "missing"))
	if err != nil || out != "" {
		t.Fatalf("missing list = %q, %v", out, err)
	}
}

func TestApps(t *testing.T) {
	env := newTestEnv(t)
	dataApps := filepath.Join(env.data, "applications")
	sysApps := filepath.Join(env.root, "usr-share", "applications")
	writeTool(t, env.bin, "xdg-mime", `
if [ "$1" = "query" ] && [ "$2" = "filetype" ]; then echo image/png; exit 0; fi
if [ "$1" = "query" ] && [ "$2" = "default" ]; then echo default.desktop; exit 0; fi
exit 1
`)
	writeFile(t, filepath.Join(dataApps, "default.desktop"), desktopFile("default", "Type=Application\nName=Default Viewer\nIcon=img-default\nMimeType=image/png;\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "zeta.desktop"), desktopFile("zeta", "Type=Application\nName=Zeta\nMimeType=image/jpeg;\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "alpha.desktop"), desktopFile("alpha", "Type=Application\nName=alpha\nMimeType=image/webp;\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "beta.desktop"), desktopFile("beta", "Type=Application\nName=Beta\nMimeType=text/plain;\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "dup.desktop"), desktopFile("dup", "Type=Application\nName=Data Duck\nMimeType=text/plain;\n"), 0644)
	writeFile(t, filepath.Join(sysApps, "dup.desktop"), desktopFile("dup", "Type=Application\nName=Sys Duck\nMimeType=text/plain;\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "hidden.desktop"), desktopFile("hidden", "Type=Application\nName=Hidden\nNoDisplay=true\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "link.desktop"), desktopFile("link", "Type=Link\nName=Link\n"), 0644)
	writeFile(t, filepath.Join(dataApps, "bad.desktop"), "[Other]\nName=Bad\n", 0644)

	out, err := captureRun(t, "apps", "~/image.png")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"default.desktop|Default Viewer|img-default",
		"alpha.desktop|alpha|",
		"zeta.desktop|Zeta|",
		"beta.desktop|Beta|",
		"dup.desktop|Data Duck|",
	}, "\n") + "\n"
	if out != want {
		t.Fatalf("apps output:\n%s\nwant:\n%s", out, want)
	}
	if _, err := captureRun(t, "apps"); exitCode(err) != 1 {
		t.Fatalf("apps without path exit = %d (%v)", exitCode(err), err)
	}
}

func TestOpen(t *testing.T) {
	env := newTestEnv(t)
	apps := filepath.Join(env.data, "applications")
	writeFile(t, filepath.Join(apps, "viewer.desktop"), desktopFile("viewer", "Type=Application\nName=Viewer\n"), 0644)
	logPath := filepath.Join(env.root, "open.log")
	t.Setenv("FAKE_OPEN_LOG", logPath)
	writeTool(t, env.bin, "gio", `printf 'gio %s\n' "$*" >> "$FAKE_OPEN_LOG"`)
	writeTool(t, env.bin, "xdg-open", `printf 'xdg %s\n' "$*" >> "$FAKE_OPEN_LOG"`)

	if _, err := captureRun(t, "open", "~/doc.txt", "viewer.desktop"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, logPath, "gio launch "+filepath.Join(apps, "viewer.desktop")+" "+filepath.Join(env.home, "doc.txt"))

	if err := os.WriteFile(logPath, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := captureRun(t, "open", "/some/file.txt", "missing.desktop"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, logPath, "xdg /some/file.txt")
}

func TestMkdirRename(t *testing.T) {
	env := newTestEnv(t)
	if _, err := captureRun(t, "mkdir", "~/dest", "New Folder"); err != nil {
		t.Fatal(err)
	}
	if !isDir(filepath.Join(env.home, "dest", "New Folder")) {
		t.Fatal("mkdir did not create folder")
	}
	if _, err := captureRun(t, "mkdir", filepath.Join(env.home, "dest"), "a/b"); err != nil {
		t.Fatal(err)
	}
	if !isDir(filepath.Join(env.home, "dest", "a", "b")) {
		t.Fatal("mkdir did not create nested folder")
	}

	oldPath := filepath.Join(env.home, "old.txt")
	writeFile(t, oldPath, "old", 0644)
	if _, err := captureRun(t, "rename", "~/old.txt", "new.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatal("rename left source behind")
	}
	if data, _ := os.ReadFile(filepath.Join(env.home, "new.txt")); string(data) != "old" {
		t.Fatalf("rename content = %q", data)
	}

	writeFile(t, filepath.Join(env.home, "a.txt"), "A", 0644)
	writeFile(t, filepath.Join(env.home, "b.txt"), "B", 0644)
	if _, err := captureRun(t, "rename", filepath.Join(env.home, "a.txt"), "b.txt"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(env.home, "a.txt")); string(data) != "A" {
		t.Fatal("rename overwrote existing destination source")
	}
	if data, _ := os.ReadFile(filepath.Join(env.home, "b.txt")); string(data) != "B" {
		t.Fatal("rename overwrote existing destination")
	}
	if _, err := captureRun(t, "mkdir", env.home); exitCode(err) != 1 {
		t.Fatalf("mkdir missing name exit = %d", exitCode(err))
	}
	if _, err := captureRun(t, "rename", env.home+"/gone.txt", "x.txt"); exitCode(err) != 1 {
		t.Fatalf("rename missing source exit = %d", exitCode(err))
	}
}

func TestPlaces(t *testing.T) {
	env := newTestEnv(t)
	for _, name := range []string{"Downloads", "Documents", "Music", "Recordings", "Code"} {
		if err := os.MkdirAll(filepath.Join(env.home, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	out, err := captureRun(t, "places")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"home|" + env.home + "|Home",
		"downloads|" + env.home + "/Downloads|Downloads",
		"documents|" + env.home + "/Documents|Documents",
		"recordings|" + env.home + "/Recordings|Recordings",
		"music|" + env.home + "/Music|Music",
		"code|" + env.home + "/Code|Code",
		"root|/|System",
		"trash|" + env.data + "/Trash/files|Trash",
	}, "\n") + "\n"
	if out != want {
		t.Fatalf("places:\n%s\nwant:\n%s", out, want)
	}
}

func TestConflicts(t *testing.T) {
	env := newTestEnv(t)
	dest := filepath.Join(env.home, "dest")
	writeFile(t, filepath.Join(dest, "foo.txt"), "old", 0644)
	writeFile(t, filepath.Join(env.home, "other", "foo.txt"), "new", 0644)
	writeFile(t, filepath.Join(env.home, "other", "none.txt"), "new", 0644)
	out, err := captureRun(t, "conflicts", "~/dest",
		filepath.Join(dest, "foo.txt"),
		filepath.Join(env.home, "other", "foo.txt"),
		filepath.Join(env.home, "other", "none.txt"),
		"~/other/foo.txt")
	if err != nil {
		t.Fatal(err)
	}
	if out != "foo.txt\nfoo.txt\n" {
		t.Fatalf("conflicts = %q", out)
	}
}

func TestTrash(t *testing.T) {
	env := newTestEnv(t)
	writeTool(t, env.bin, "findmnt", `
last=""
p=""
prev=""
for a in "$@"; do
  last="$a"
  if [ "$prev" = "-T" ]; then p="$a"; fi
  prev="$a"
done
if [ "$last" = "FSTYPE" ]; then
  case "$p" in
    *gvfs*) echo fuse.gvfsd-fuse ;;
    *mtp*) echo fuse.mtpfs ;;
    *) echo ext4 ;;
  esac
else
  echo /dev/sda1
fi
`)
	logPath := filepath.Join(env.root, "gio.log")
	t.Setenv("FAKE_GIO_LOG", logPath)
	writeTool(t, env.bin, "gio", `
printf 'gio %s\n' "$*" >> "$FAKE_GIO_LOG"
if [ "$1" = "trash" ]; then
  if [ "${FAKE_GIO_FAIL:-0}" = "1" ]; then exit 1; fi
  rm -rf -- "$2"
fi
exit 0
`)
	gvfsFile := filepath.Join(env.root, "gvfs", "file.txt")
	mtpFile := filepath.Join(env.root, "mtp", "file.txt")
	normal := filepath.Join(env.root, "normal.txt")
	writeFile(t, gvfsFile, "g", 0644)
	writeFile(t, mtpFile, "m", 0644)
	writeFile(t, normal, "n", 0644)

	out, err := captureRun(t, "trash", gvfsFile, mtpFile, normal)
	if err != nil {
		t.Fatal(err)
	}
	wantOut := "FILE " + gvfsFile + "\nFILE " + mtpFile + "\nFILE " + normal + "\n"
	if out != wantOut {
		t.Fatalf("trash output = %q", out)
	}
	logData, _ := os.ReadFile(logPath)
	if strings.TrimSpace(string(logData)) != "gio trash "+normal {
		t.Fatalf("gio log = %q", string(logData))
	}
	for _, p := range []string{gvfsFile, mtpFile, normal} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s still exists", p)
		}
	}

	fallback := filepath.Join(env.root, "fallback.txt")
	writeFile(t, fallback, "f", 0644)
	t.Setenv("FAKE_GIO_FAIL", "1")
	if _, err := captureRun(t, "trash", fallback); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fallback); !os.IsNotExist(err) {
		t.Fatal("trash fallback did not remove file")
	}
}

func TestEmptyTrashAndCount(t *testing.T) {
	env := newTestEnv(t)
	out, err := captureRun(t, "trashcount")
	if err != nil || out != "0\n" {
		t.Fatalf("empty trashcount = %q, %v", out, err)
	}
	trash := filepath.Join(env.data, "Trash")
	writeFile(t, filepath.Join(trash, "files", "a.txt"), "a", 0644)
	writeFile(t, filepath.Join(trash, "files", ".hidden"), "h", 0644)
	writeFile(t, filepath.Join(trash, "info", "a.trashinfo"), "i", 0644)
	writeFile(t, filepath.Join(trash, "expunged", "e"), "e", 0644)
	writeFile(t, filepath.Join(trash, "keepme"), "k", 0644)

	out, err = captureRun(t, "trashcount")
	if err != nil || out != "2\n" {
		t.Fatalf("trashcount = %q, %v", out, err)
	}
	if _, err := captureRun(t, "emptytrash"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"files", "info", "expunged"} {
		entries, err := os.ReadDir(filepath.Join(trash, d))
		if err != nil || len(entries) != 0 {
			t.Fatalf("%s after emptytrash = %v, %v", d, entries, err)
		}
	}
	if _, err := os.Stat(filepath.Join(trash, "keepme")); err != nil {
		t.Fatal("emptytrash removed unrelated file")
	}
	out, err = captureRun(t, "trashcount")
	if err != nil || out != "0\n" {
		t.Fatalf("trashcount after empty = %q, %v", out, err)
	}
}

func TestExtract(t *testing.T) {
	t.Run("bsdtar", func(t *testing.T) {
		env := newTestEnv(t)
		t.Setenv("PATH", env.bin)
		logPath := filepath.Join(env.root, "extract.log")
		t.Setenv("FAKE_EXTRACT_LOG", logPath)
		writeTool(t, env.bin, "bsdtar", `printf 'bsdtar %s\n' "$*" >> "$FAKE_EXTRACT_LOG"`)
		writeTool(t, env.bin, "unzip", `printf 'unzip %s\n' "$*" >> "$FAKE_EXTRACT_LOG"`)
		src := filepath.Join(env.home, "archive.zip")
		writeFile(t, src, "zip", 0644)
		dst := filepath.Join(env.home, "out")
		if _, err := captureRun(t, "extract", src, dst); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(logPath)
		want := "bsdtar -xf " + src + " -C " + dst + "\n"
		if string(data) != want {
			t.Fatalf("extract log = %q, want %q", data, want)
		}
		if !isDir(dst) {
			t.Fatal("extract did not create destination")
		}
	})

	t.Run("unzip", func(t *testing.T) {
		env := newTestEnv(t)
		t.Setenv("PATH", env.bin)
		logPath := filepath.Join(env.root, "extract.log")
		t.Setenv("FAKE_EXTRACT_LOG", logPath)
		writeTool(t, env.bin, "unzip", `printf 'unzip %s\n' "$*" >> "$FAKE_EXTRACT_LOG"`)
		src := filepath.Join(env.home, "archive.zip")
		writeFile(t, src, "zip", 0644)
		dst := filepath.Join(env.home, "out")
		if _, err := captureRun(t, "extract", src, dst); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(logPath)
		want := "unzip -q -o " + src + " -d " + dst + "\n"
		if string(data) != want {
			t.Fatalf("extract log = %q, want %q", data, want)
		}
	})

	t.Run("7z", func(t *testing.T) {
		env := newTestEnv(t)
		t.Setenv("PATH", env.bin)
		logPath := filepath.Join(env.root, "extract.log")
		t.Setenv("FAKE_EXTRACT_LOG", logPath)
		writeTool(t, env.bin, "7z", `printf '7z %s\n' "$*" >> "$FAKE_EXTRACT_LOG"`)
		src := filepath.Join(env.home, "archive.7z")
		writeFile(t, src, "7z", 0644)
		dst := filepath.Join(env.home, "out")
		if _, err := captureRun(t, "extract", src, dst); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(logPath)
		want := "7z x -y -o" + dst + " " + src + "\n"
		if string(data) != want {
			t.Fatalf("extract log = %q, want %q", data, want)
		}
	})

	t.Run("unrar", func(t *testing.T) {
		env := newTestEnv(t)
		t.Setenv("PATH", env.bin)
		logPath := filepath.Join(env.root, "extract.log")
		t.Setenv("FAKE_EXTRACT_LOG", logPath)
		writeTool(t, env.bin, "unrar", `printf 'unrar %s\n' "$*" >> "$FAKE_EXTRACT_LOG"`)
		src := filepath.Join(env.home, "archive.rar")
		writeFile(t, src, "rar", 0644)
		dst := filepath.Join(env.home, "out")
		if _, err := captureRun(t, "extract", src, dst); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(logPath)
		want := "unrar x -y " + src + " " + dst + "/\n"
		if string(data) != want {
			t.Fatalf("extract log = %q, want %q", data, want)
		}
	})

	t.Run("tar default destination", func(t *testing.T) {
		env := newTestEnv(t)
		t.Setenv("PATH", env.bin)
		logPath := filepath.Join(env.root, "extract.log")
		t.Setenv("FAKE_EXTRACT_LOG", logPath)
		writeTool(t, env.bin, "tar", `printf 'tar %s\n' "$*" >> "$FAKE_EXTRACT_LOG"`)
		dir := filepath.Join(env.home, "archives")
		src := filepath.Join(dir, "file.tar")
		writeFile(t, src, "tar", 0644)
		if _, err := captureRun(t, "extract", src); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(logPath)
		want := "tar -xf " + src + " -C " + dir + "\n"
		if string(data) != want {
			t.Fatalf("extract log = %q, want %q", data, want)
		}
	})

	t.Run("missing source", func(t *testing.T) {
		env := newTestEnv(t)
		t.Setenv("PATH", env.bin)
		if _, err := captureRun(t, "extract", filepath.Join(env.home, "missing.zip")); exitCode(err) != 1 {
			t.Fatalf("extract missing source exit = %d (%v)", exitCode(err), err)
		}
	})
}

func TestCopyPath(t *testing.T) {
	env := newTestEnv(t)
	logPath := filepath.Join(env.root, "wl.log")
	t.Setenv("FAKE_WL_LOG", logPath)
	writeTool(t, env.bin, "wl-copy", `cat > "$FAKE_WL_LOG"`)
	if _, err := captureRun(t, "copypath", "~/a b.txt"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(logPath)
	if string(data) != filepath.Join(env.home, "a b.txt") {
		t.Fatalf("wl-copy input = %q", data)
	}
}

func TestMimeFallback(t *testing.T) {
	if got := guessMime("a.txt"); got != "text/plain" {
		t.Fatalf("txt mime = %q", got)
	}
	if got := guessMime("a.tar.gz"); got != "application/x-tar" {
		t.Fatalf("tar.gz mime = %q", got)
	}
	if got := guessMime("a.unknown"); got != "application/octet-stream" {
		t.Fatalf("unknown mime = %q", got)
	}
}

func TestDirtyKB(t *testing.T) {
	old := meminfoPath
	t.Cleanup(func() { meminfoPath = old })
	path := filepath.Join(t.TempDir(), "meminfo")
	writeFile(t, path, "MemTotal: 100 kB\nDirty: 12 kB\nWriteback: 3 kB\nOther: 4 kB\n", 0644)
	meminfoPath = path
	if got := dirtyKB(); got != 15 {
		t.Fatalf("dirtyKB = %d", got)
	}
	meminfoPath = filepath.Join(t.TempDir(), "missing")
	if got := dirtyKB(); got != 0 {
		t.Fatalf("missing dirtyKB = %d", got)
	}
}

func TestUsage(t *testing.T) {
	if _, err := captureRun(t); exitCode(err) != 1 {
		t.Fatalf("no args exit = %d", exitCode(err))
	}
	if _, err := captureRun(t, "bogus"); exitCode(err) != 1 {
		t.Fatalf("unknown subcommand exit = %d", exitCode(err))
	}
}
