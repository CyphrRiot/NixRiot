package locale

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	localeConf = "/etc/locale.conf"
	localeGen  = "/etc/locale.gen"
)

var (
	codeRe         = regexp.MustCompile(`^[a-z]{2,3}_[A-Z]{2}$`)
	genLineRe      = regexp.MustCompile(`^#?[a-z]{2,3}_[A-Z]{2}\.UTF-8$`)
	genUncommentRe = regexp.MustCompile(`(?m)^#\s*([a-z]{2,3}_[A-Z]{2}\.UTF-8) UTF-8`)
	localeALineRe  = regexp.MustCompile(`^([a-z]{2,3}_[A-Z]{2})\.(utf8|UTF-8)$`)
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{msg: "usage: nixriot locale get|list|set <locale>", code: 1}
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "get":
		return get()
	case "list":
		return list()
	case "set":
		code := "en"
		if len(args) > 1 && args[1] != "" {
			code = args[1]
		}
		return set(code)
	default:
		return usageError()
	}
}

func get() error {
	cur := ""
	if data, err := os.ReadFile(localeConf); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "LANG=") {
				cur = strings.TrimPrefix(line, "LANG=")
				break
			}
		}
	}
	if cur == "" {
		cur = os.Getenv("LANG")
	}
	if cur == "" {
		cur = "en_US.UTF-8"
	}
	if idx := strings.Index(cur, "."); idx >= 0 {
		cur = cur[:idx]
	}
	switch cur {
	case "en_US":
		cur = "en"
	case "tr_TR":
		cur = "tr"
	}
	os.Stdout.WriteString(cur + "\n")
	return nil
}

func list() error {
	var b strings.Builder
	b.WriteString("en|English\ntr|Türkçe\n")
	seen := map[string]bool{}
	if data, err := os.ReadFile(localeGen); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[1] != "UTF-8" || !genLineRe.MatchString(fields[0]) {
				continue
			}
			code := strings.TrimPrefix(fields[0], "#")
			code = strings.TrimSuffix(code, ".UTF-8")
			seen[code] = true
		}
	} else {
		out, _ := exec.Command("locale", "-a").Output()
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			m := localeALineRe.FindStringSubmatch(line)
			if len(m) == 3 {
				seen[m[1]] = true
			}
		}
	}
	codes := make([]string, 0, len(seen))
	for code := range seen {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		b.WriteString(code + "|" + code + "\n")
	}
	os.Stdout.WriteString(b.String())
	return nil
}

func wantLocale(code string) (string, bool) {
	switch code {
	case "en":
		code = "en_US"
	case "tr":
		code = "tr_TR"
	}
	if !codeRe.MatchString(code) {
		return "", false
	}
	loc := code + ".UTF-8"
	if data, err := os.ReadFile(localeGen); err == nil {
		text := string(data)
		if !hasExactLine(text, loc+" UTF-8") && !hasExactLine(text, "# "+loc+" UTF-8") {
			return "", false
		}
	}
	return loc, true
}

func hasExactLine(text, want string) bool {
	for _, line := range strings.Split(text, "\n") {
		if line == want {
			return true
		}
	}
	return false
}

func localeAvailable(loc string) bool {
	out, err := exec.Command("locale", "-a").Output()
	if err != nil {
		return false
	}
	code := strings.TrimSuffix(loc, ".UTF-8")
	re := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(code) + `\.?utf-?8$`)
	for _, line := range strings.Split(string(out), "\n") {
		if re.MatchString(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

func writeReplace(path string, data []byte) error {
	mode := os.FileMode(0644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_ = tmp.Chmod(mode)
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(name, path)
	}
	if werr != nil {
		_ = os.Remove(name)
	}
	return werr
}

func setConfKey(text, key, val string) string {
	prefix := key + "="
	lines := strings.Split(text, "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			lines[i] = prefix + val
			found = true
		}
	}
	if found {
		return strings.Join(lines, "\n")
	}
	if text == "" {
		return prefix + val + "\n"
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + prefix + val + "\n"
}

func set(code string) error {
	loc, ok := wantLocale(code)
	if !ok {
		return &exitError{msg: "Unsupported locale: " + code, code: 1}
	}

	if !localeAvailable(loc) {
		if data, err := os.ReadFile(localeGen); err == nil {
			text := string(data)
			updated := genUncommentRe.ReplaceAllString(text, "$1 UTF-8")
			if !hasExactLine(updated, loc+" UTF-8") {
				if updated != "" && !strings.HasSuffix(updated, "\n") {
					updated += "\n"
				}
				updated += loc + " UTF-8\n"
			}
			if updated != text {
				if err := writeReplace(localeGen, []byte(updated)); err != nil {
					return &exitError{code: 1}
				}
			}
			if err := exec.Command("locale-gen").Run(); err != nil {
				return &exitError{code: 1}
			}
		}
	}
	if !localeAvailable(loc) {
		return &exitError{code: 1}
	}

	confData, _ := os.ReadFile(localeConf)
	conf := setConfKey(string(confData), "LANG", loc)
	conf = setConfKey(conf, "LC_TIME", loc)
	if err := writeReplace(localeConf, []byte(conf)); err != nil {
		return &exitError{code: 1}
	}
	os.Stdout.WriteString(code + "\n")
	return nil
}
