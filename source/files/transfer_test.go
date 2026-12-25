package files

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func captureRunTransfer(t *testing.T, ctx context.Context, op string, args []string) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := runTransfer(ctx, op, args)
	_ = w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

func TestUniqTarget(t *testing.T) {
	dst := t.TempDir()
	if got := uniqTarget(dst, "foo.txt"); got != filepath.Join(dst, "foo.txt") {
		t.Fatalf("free target = %q", got)
	}
	writeFile(t, filepath.Join(dst, "foo.txt"), "1", 0644)
	if got := uniqTarget(dst, "foo.txt"); got != filepath.Join(dst, "foo-2.txt") {
		t.Fatalf("dup target = %q", got)
	}
	writeFile(t, filepath.Join(dst, "foo-2.txt"), "2", 0644)
	if got := uniqTarget(dst, "foo.txt"); got != filepath.Join(dst, "foo-3.txt") {
		t.Fatalf("triple target = %q", got)
	}
	if got := uniqTarget(dst, "notes"); got != filepath.Join(dst, "notes") {
		t.Fatalf("free noext = %q", got)
	}
	writeFile(t, filepath.Join(dst, "notes"), "1", 0644)
	if got := uniqTarget(dst, "notes"); got != filepath.Join(dst, "notes-2") {
		t.Fatalf("dup noext = %q", got)
	}
	writeFile(t, filepath.Join(dst, ".hidden"), "1", 0644)
	if got := uniqTarget(dst, ".hidden"); got != filepath.Join(dst, "-2.hidden") {
		t.Fatalf("dup hidden = %q", got)
	}
}

func TestTransferCopyModes(t *testing.T) {
	t.Run("keepboth and copy", func(t *testing.T) {
		env := newTestEnv(t)
		writeTool(t, env.bin, "sync", "exit 0")
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		for _, d := range []string{src, dst} {
			if err := os.MkdirAll(d, 0755); err != nil {
				t.Fatal(err)
			}
		}
		a := filepath.Join(src, "a.txt")
		writeFile(t, a, "alpha", 0640)
		fixed := time.Unix(1700000000, 0)
		if err := os.Chtimes(a, fixed, fixed); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(src, "sub", "b.txt"), "beta", 0644)
		writeFile(t, filepath.Join(src, "notes"), "note", 0644)

		out, err := captureRun(t, "copy", dst, "keepboth", a, filepath.Join(src, "sub"), filepath.Join(src, "notes"))
		if err != nil {
			t.Fatalf("copy failed: %v\n%s", err, out)
		}
		if !strings.Contains(out, "FILE a.txt\n") || !strings.Contains(out, "FILE sub\n") ||
			!strings.Contains(out, "FILE notes\n") {
			t.Fatalf("copy output missing FILE lines:\n%s", out)
		}
		if !strings.Contains(out, "PHASE sync\n") {
			t.Fatalf("copy output missing sync phase:\n%s", out)
		}
		if !regexp.MustCompile(`(?m)^PROGRESS 0 0 \d+$`).MatchString(out) ||
			!regexp.MustCompile(`(?m)^PROGRESS 100 \d+ \d+$`).MatchString(out) {
			t.Fatalf("copy output missing progress lines:\n%s", out)
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(data) != "alpha" {
			t.Fatalf("copied content = %q", data)
		}
		fi, err := os.Stat(filepath.Join(dst, "a.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0640 {
			t.Fatalf("copied mode = %o", fi.Mode().Perm())
		}
		if fi.ModTime().Unix() != fixed.Unix() {
			t.Fatalf("copied mtime = %d", fi.ModTime().Unix())
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "sub", "b.txt")); string(data) != "beta" {
			t.Fatalf("copied dir content = %q", data)
		}
		if _, err := os.Stat(a); err != nil {
			t.Fatal("copy removed source")
		}

		if _, err := captureRun(t, "copy", dst, "keepboth", a); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "a-2.txt")); string(data) != "alpha" {
			t.Fatalf("keepboth a-2 content = %q", data)
		}
		if _, err := captureRun(t, "copy", dst, "keepboth", filepath.Join(src, "notes")); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "notes-2")); string(data) != "note" {
			t.Fatalf("keepboth notes-2 content = %q", data)
		}
	})

	t.Run("overwrite", func(t *testing.T) {
		env := newTestEnv(t)
		writeTool(t, env.bin, "sync", "exit 0")
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		for _, d := range []string{src, dst} {
			if err := os.MkdirAll(d, 0755); err != nil {
				t.Fatal(err)
			}
		}
		a := filepath.Join(src, "a.txt")
		writeFile(t, a, "new", 0644)
		writeFile(t, filepath.Join(dst, "a.txt"), "old", 0644)
		if _, err := captureRun(t, "copy", dst, "overwrite", a); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(data) != "new" {
			t.Fatalf("overwrite content = %q", data)
		}
		if _, err := os.Stat(filepath.Join(dst, "a-2.txt")); !os.IsNotExist(err) {
			t.Fatal("overwrite created keepboth copy")
		}
	})

	t.Run("skip", func(t *testing.T) {
		env := newTestEnv(t)
		writeTool(t, env.bin, "sync", "exit 0")
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		for _, d := range []string{src, dst} {
			if err := os.MkdirAll(d, 0755); err != nil {
				t.Fatal(err)
			}
		}
		a := filepath.Join(src, "a.txt")
		writeFile(t, a, "new", 0644)
		writeFile(t, filepath.Join(dst, "a.txt"), "old", 0644)
		if _, err := captureRun(t, "copy", dst, "skip", a); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(data) != "old" {
			t.Fatalf("skip overwrote file: %q", data)
		}
		if _, err := os.Stat(filepath.Join(dst, "a-2.txt")); !os.IsNotExist(err) {
			t.Fatal("skip created keepboth copy")
		}
	})

	t.Run("move same filesystem", func(t *testing.T) {
		env := newTestEnv(t)
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		for _, d := range []string{src, dst} {
			if err := os.MkdirAll(d, 0755); err != nil {
				t.Fatal(err)
			}
		}
		srcFile := filepath.Join(src, "m.txt")
		writeFile(t, srcFile, "move", 0644)
		out, err := captureRun(t, "move", dst, "keepboth", srcFile)
		if err != nil {
			t.Fatalf("move failed: %v\n%s", err, out)
		}
		if strings.Contains(out, "PHASE sync") {
			t.Fatalf("same-device move should not sync:\n%s", out)
		}
		if !strings.Contains(out, "PROGRESS 100 0 0\n") {
			t.Fatalf("same-device move progress:\n%s", out)
		}
		if _, err := os.Stat(srcFile); !os.IsNotExist(err) {
			t.Fatal("move left source behind")
		}
		if data, _ := os.ReadFile(filepath.Join(dst, "m.txt")); string(data) != "move" {
			t.Fatalf("moved content = %q", data)
		}
	})

	t.Run("errors", func(t *testing.T) {
		env := newTestEnv(t)
		writeTool(t, env.bin, "sync", "exit 0")
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		if err := os.MkdirAll(src, 0755); err != nil {
			t.Fatal(err)
		}
		a := filepath.Join(src, "a.txt")
		writeFile(t, a, "a", 0644)

		out, err := captureRun(t, "copy", filepath.Join(env.home, "missing"), "keepboth", a)
		if out != "ERROR no-dir\n" || exitCode(err) != 1 {
			t.Fatalf("no-dir = %q, exit %d", out, exitCode(err))
		}

		if err := os.MkdirAll(dst, 0755); err != nil {
			t.Fatal(err)
		}
		oldWritable := writablePath
		writablePath = func(string) bool { return false }
		out, err = captureRun(t, "copy", dst, "keepboth", a)
		writablePath = oldWritable
		if out != "ERROR no-write\n" || exitCode(err) != 1 {
			t.Fatalf("no-write = %q, exit %d", out, exitCode(err))
		}

		folder := filepath.Join(env.home, "folder")
		inner := filepath.Join(folder, "inner")
		if err := os.MkdirAll(inner, 0755); err != nil {
			t.Fatal(err)
		}
		out, err = captureRun(t, "copy", inner, "keepboth", folder)
		if err != nil || out != "ERROR into-self\nPROGRESS 100 0 0\n" {
			t.Fatalf("into-self = %q, %v", out, err)
		}
		if entries, _ := os.ReadDir(inner); len(entries) != 0 {
			t.Fatalf("into-self created entries: %v", entries)
		}
	})

	t.Run("no space", func(t *testing.T) {
		env := newTestEnv(t)
		writeTool(t, env.bin, "sync", "exit 0")
		writeTool(t, env.bin, "df", `printf 'Avail\n1\n'`)
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		if err := os.MkdirAll(src, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dst, 0755); err != nil {
			t.Fatal(err)
		}
		a := filepath.Join(src, "a.txt")
		writeFile(t, a, "this is larger than one byte", 0644)
		out, err := captureRun(t, "copy", dst, "keepboth", a)
		if exitCode(err) != 1 || !strings.HasPrefix(out, "ERROR no-space ") || !strings.HasSuffix(out, " 1\n") {
			t.Fatalf("no-space = %q, exit %d", out, exitCode(err))
		}
		if _, err := os.Stat(filepath.Join(dst, "a.txt")); !os.IsNotExist(err) {
			t.Fatal("no-space copied file")
		}
	})

	t.Run("fat size limit", func(t *testing.T) {
		env := newTestEnv(t)
		writeTool(t, env.bin, "sync", "exit 0")
		realStat, err := exec.LookPath("stat")
		if err != nil {
			t.Fatal(err)
		}
		writeTool(t, env.bin, "stat", `
if [ "$1" = "-f" ] && [ "$2" = "-c" ] && [ "$3" = "%T" ]; then echo vfat; exit 0; fi
exec "`+realStat+`" "$@"
`)
		writeTool(t, env.bin, "find", `printf '%s\n' "$FAKE_BIG_FILE"`)
		src := filepath.Join(env.home, "src")
		dst := filepath.Join(env.home, "dst")
		if err := os.MkdirAll(src, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dst, 0755); err != nil {
			t.Fatal(err)
		}
		a := filepath.Join(src, "a.txt")
		writeFile(t, a, "small", 0644)
		t.Setenv("FAKE_BIG_FILE", "/some/where/big.bin")
		out, runErr := captureRun(t, "copy", dst, "keepboth", a)
		if exitCode(runErr) != 1 || out != "ERROR fat-4g big.bin\n" {
			t.Fatalf("fat-4g = %q, exit %d", out, exitCode(runErr))
		}
	})
}

func TestTransferCancel(t *testing.T) {
	env := newTestEnv(t)
	writeTool(t, env.bin, "sync", "exit 0")
	logPath := filepath.Join(env.root, "cp.log")
	t.Setenv("FAKE_CP_LOG", logPath)
	writeTool(t, env.bin, "cp", `
printf 'cp-start\n' >> "$FAKE_CP_LOG"
last=""
for a in "$@"; do last="$a"; done
printf 'partial' > "$last" || exit 1
trap 'exit 143' TERM
while :; do sleep 0.05; done
`)
	src := filepath.Join(env.home, "src")
	dst := filepath.Join(env.home, "dst")
	for _, d := range []string{src, dst} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	a := filepath.Join(src, "a.txt")
	writeFile(t, a, "original", 0644)
	target := filepath.Join(dst, "a.txt")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(target); err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()
	out, err := captureRunTransfer(t, ctx, "copy", []string{dst, "keepboth", a})
	if exitCode(err) != 130 {
		t.Fatalf("cancel exit = %d (%v), out:\n%s", exitCode(err), err, out)
	}
	if !strings.Contains(out, "CANCELLED\n") {
		t.Fatalf("cancel output missing CANCELLED:\n%s", out)
	}
	logData, _ := os.ReadFile(logPath)
	if !strings.Contains(string(logData), "cp-start") {
		t.Fatalf("fake cp did not start: %q", logData)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("cancel did not remove partial target")
	}
	if _, err := os.Stat(a); err != nil {
		t.Fatal("cancel removed source")
	}
}

func TestFirstErrorLine(t *testing.T) {
	if got := firstErrorLine("boom\nmore\n"); got != "boom " {
		t.Fatalf("firstErrorLine = %q", got)
	}
	if got := firstErrorLine("one-line"); got != "one-line" {
		t.Fatalf("firstErrorLine no newline = %q", got)
	}
}
