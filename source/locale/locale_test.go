package locale

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func captureRun(args []string) (string, error) {
	oldOut := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	runErr := Run(args)
	_ = w.Close()
	os.Stdout = oldOut
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

var testBash string

func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for locale tests: %v", err)
		}
		testBash = bash
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!"+testBash+"\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
}

type testEnv struct {
	root       string
	bin        string
	conf       string
	gen        string
	localeList string
	log        string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	if testBash == "" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash required for locale tests: %v", err)
		}
		testBash = bash
	}
	root := t.TempDir()
	env := &testEnv{
		root:       root,
		bin:        filepath.Join(root, "bin"),
		conf:       filepath.Join(root, "locale.conf"),
		gen:        filepath.Join(root, "locale.gen"),
		localeList: filepath.Join(root, "locale-list"),
		log:        filepath.Join(root, "commands.log"),
	}
	for _, d := range []string{env.bin, root} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(env.localeList, []byte("C\nC.utf8\nen_US.utf8\nPOSIX\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", env.bin)
	t.Setenv("LANG", "")
	t.Setenv("FAKE_LOCALE_LIST", env.localeList)
	t.Setenv("FAKE_LOCALE_LOG", env.log)
	t.Setenv("FAKE_LOCALE_GEN_FAIL", "0")
	writeTool(t, env.bin, "locale", `
printf 'locale %s\n' "$*" >> "$FAKE_LOCALE_LOG"
if [ "$1" = "-a" ]; then
  while IFS= read -r line; do printf '%s\n' "$line"; done < "$FAKE_LOCALE_LIST"
fi
`)
	writeTool(t, env.bin, "locale-gen", `
printf 'locale-gen\n' >> "$FAKE_LOCALE_LOG"
if [ "$FAKE_LOCALE_GEN_FAIL" = "1" ]; then exit 1; fi
printf 'tr_TR.utf8\n' >> "$FAKE_LOCALE_LIST"
`)
	oldConf, oldGen := localeConf, localeGen
	localeConf, localeGen = env.conf, env.gen
	t.Cleanup(func() { localeConf, localeGen = oldConf, oldGen })
	return env
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestGet(t *testing.T) {
	env := newTestEnv(t)
	out, err := captureRun([]string{"get"})
	if err != nil || out != "en\n" {
		t.Fatalf("default get = %q err=%v", out, err)
	}
	writeFile(t, env.conf, "LANG=tr_TR.UTF-8\nLC_TIME=tr_TR.UTF-8\n")
	out, err = captureRun([]string{"get"})
	if err != nil || out != "tr\n" {
		t.Fatalf("tr get = %q err=%v", out, err)
	}
	writeFile(t, env.conf, "LANG=de_DE.UTF-8\n")
	out, err = captureRun([]string{"get"})
	if err != nil || out != "de_DE\n" {
		t.Fatalf("de get = %q err=%v", out, err)
	}
	if err := os.Remove(env.conf); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LANG", "fr_FR.UTF-8")
	out, err = captureRun([]string{"get"})
	if err != nil || out != "fr_FR\n" {
		t.Fatalf("env get = %q err=%v", out, err)
	}
}

func TestListFromGen(t *testing.T) {
	env := newTestEnv(t)
	writeFile(t, env.gen, "# comment\nen_US.UTF-8 UTF-8\n#en_GB.UTF-8 UTF-8\nde_DE.UTF-8 UTF-8\nde_DE.UTF-8 UTF-8\nfr_FR.UTF-8 ISO-8859-1\n")
	out, err := captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	want := "en|English\ntr|Türkçe\nde_DE|de_DE\nen_GB|en_GB\nen_US|en_US\n"
	if out != want {
		t.Fatalf("list gen = %q, want %q", out, want)
	}
}

func TestListFallback(t *testing.T) {
	env := newTestEnv(t)
	writeFile(t, env.localeList, "C\nC.utf8\nen_US.utf8\nde_DE.UTF-8\nPOSIX\nxx.utf8\n")
	out, err := captureRun([]string{"list"})
	if err != nil {
		t.Fatal(err)
	}
	want := "en|English\ntr|Türkçe\nde_DE|de_DE\nen_US|en_US\n"
	if out != want {
		t.Fatalf("list fallback = %q, want %q", out, want)
	}
}

func TestSetExistingLocaleAndConf(t *testing.T) {
	env := newTestEnv(t)
	writeFile(t, env.conf, "LANG=fr_FR.UTF-8\nLC_TIME=de_DE.UTF-8\n")
	out, err := captureRun([]string{"set", "en"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "en\n" {
		t.Fatalf("set output = %q", out)
	}
	want := "LANG=en_US.UTF-8\nLC_TIME=en_US.UTF-8\n"
	if got := readFile(env.conf); got != want {
		t.Fatalf("conf = %q, want %q", got, want)
	}
	if strings.Contains(readFile(env.log), "locale-gen") {
		t.Fatalf("locale-gen ran when locale already available")
	}

	// Missing conf is created with both keys.
	if err := os.Remove(env.conf); err != nil {
		t.Fatal(err)
	}
	out, err = captureRun([]string{"set", "en_US"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "en_US\n" {
		t.Fatalf("set direct output = %q", out)
	}
	if got := readFile(env.conf); got != "LANG=en_US.UTF-8\nLC_TIME=en_US.UTF-8\n" {
		t.Fatalf("new conf = %q", got)
	}
}

func TestSetUncommentsAndGenerates(t *testing.T) {
	env := newTestEnv(t)
	writeFile(t, env.gen, "# tr_TR.UTF-8 UTF-8\nen_US.UTF-8 UTF-8\n")
	writeFile(t, env.conf, "LANG=en_US.UTF-8")
	out, err := captureRun([]string{"set", "tr"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "tr\n" {
		t.Fatalf("set tr output = %q", out)
	}
	if got := readFile(env.gen); got != "tr_TR.UTF-8 UTF-8\nen_US.UTF-8 UTF-8\n" {
		t.Fatalf("gen = %q", got)
	}
	log := readFile(env.log)
	if !strings.Contains(log, "locale-gen") {
		t.Fatalf("locale-gen not called:\n%s", log)
	}
	if got := readFile(env.conf); got != "LANG=tr_TR.UTF-8\nLC_TIME=tr_TR.UTF-8\n" {
		t.Fatalf("conf = %q", got)
	}
}

func TestSetUnsupportedAndFailures(t *testing.T) {
	env := newTestEnv(t)
	_, err := captureRun([]string{"set", "zz"})
	if err == nil || err.Error() != "Unsupported locale: zz" {
		t.Fatalf("unsupported error = %v", err)
	}
	if ec, ok := err.(interface{ ExitCode() int }); !ok || ec.ExitCode() != 1 {
		t.Fatalf("unsupported = %T %v", err, err)
	}

	writeFile(t, env.gen, "en_US.UTF-8 UTF-8\n")
	_, err = captureRun([]string{"set", "tr"})
	if err == nil || err.Error() != "Unsupported locale: tr" {
		t.Fatalf("not listed error = %v", err)
	}

	// Locale-gen failure exits 1 without updating locale.conf.
	writeFile(t, env.gen, "# tr_TR.UTF-8 UTF-8\nen_US.UTF-8 UTF-8\n")
	writeFile(t, env.conf, "LANG=en_US.UTF-8\n")
	t.Setenv("FAKE_LOCALE_GEN_FAIL", "1")
	_, err = captureRun([]string{"set", "tr"})
	if err == nil {
		t.Fatal("locale-gen failure should fail")
	}
	if got := readFile(env.conf); got != "LANG=en_US.UTF-8\n" {
		t.Fatalf("conf changed on failure: %q", got)
	}

	// Missing settings/usage.
	for _, args := range [][]string{nil, {"bogus"}} {
		if _, err := captureRun(args); err == nil {
			t.Fatalf("%v should fail", args)
		}
	}
}
