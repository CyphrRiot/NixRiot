package record

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

type recState struct {
	PID         int      `json:"pid"`
	Started     int64    `json:"started"`
	PausedAt    int64    `json:"paused_at"`
	PausedTotal int64    `json:"paused_total"`
	File        string   `json:"file"`
	Modules     []string `json:"modules"`
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "start":
		return start(args)
	case "pause":
		return pause()
	case "stop":
		return stop()
	case "status":
		return status()
	case "mics":
		return mics()
	case "ensure-dir":
		return ensureDir(args)
	default:
		return usageError()
	}
}

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot record start FPS DIR SYS MIC [MIC_DEV] [OUTPUT] [GEOM] | pause | stop | status | mics | ensure-dir DIR",
		code: 1,
	}
}

func expandHome(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, strings.TrimPrefix(path, "~"))
}

func ensureDir(args []string) error {
	dir := arg(args, 1, "")
	if dir == "" {
		return usageError()
	}
	if err := os.MkdirAll(expandHome(dir), 0755); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	return nil
}

func arg(args []string, i int, def string) string {
	if i < len(args) && args[i] != "" {
		return args[i]
	}
	return def
}

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "nixriot")
	}
	return filepath.Join(os.TempDir(), "nixriot-"+strconv.Itoa(os.Getuid()))
}

func statePath() string { return filepath.Join(runtimeDir(), "record.json") }
func logPath() string   { return filepath.Join(runtimeDir(), "record.log") }

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func readStateFile() (recState, bool) {
	var st recState
	data, err := os.ReadFile(statePath())
	if err != nil {
		return st, false
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, false
	}
	return st, true
}

func activeState() (recState, bool) {
	st, ok := readStateFile()
	if !ok || !processAlive(st.PID) {
		return st, false
	}
	return st, true
}

func writeState(st recState) error {
	dir := runtimeDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".record-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_ = tmp.Chmod(0600)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, statePath())
}

func findRecorder() string {
	if p, err := exec.LookPath("wf-recorder"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		"/usr/bin/wf-recorder",
		"/usr/local/bin/wf-recorder",
		filepath.Join(home, ".local/bin/wf-recorder"),
	}
	for _, p := range candidates {
		if isExec(p) {
			return p
		}
	}
	globs := []string{
		"/opt/*/bin/wf-recorder",
		"/var/lib/flatpak/exports/bin/*wf-recorder*",
		filepath.Join(home, ".local/share/flatpak/exports/bin/*wf-recorder*"),
	}
	for _, g := range globs {
		matches, _ := filepath.Glob(g)
		for _, p := range matches {
			if isExec(p) {
				return p
			}
		}
	}
	for _, root := range []string{"/usr", "/opt", filepath.Join(home, ".local")} {
		var found string
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			depth := 0
			if rel != "." {
				depth = strings.Count(rel, string(os.PathSeparator)) + 1
			}
			if d.IsDir() {
				if depth >= 5 {
					return fs.SkipDir
				}
				return nil
			}
			if d.Name() == "wf-recorder" && isExec(path) {
				found = path
				return fs.SkipAll
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func isExec(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir() && st.Mode()&0111 != 0
}

func pactl(args ...string) string {
	cmd := exec.Command("pactl", args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func defaultMonitor() string {
	sink := pactl("get-default-sink")
	if sink == "" {
		return ""
	}
	return sink + ".monitor"
}

func defaultMic() string { return pactl("get-default-source") }

func unloadModules(modules []string) {
	for _, id := range modules {
		if id == "" {
			continue
		}
		_ = exec.Command("pactl", "unload-module", id).Run()
	}
}

func notify(title, body string) {
	if _, err := exec.LookPath("notify-send"); err != nil {
		return
	}
	_ = exec.Command("notify-send", "-a", "NixRiot", "-u", "critical", title, body).Run()
}

func haveEncoder(name string) bool {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return false
	}
	out, _ := exec.Command(ffmpeg, "-hide_banner", "-encoders").Output()
	for _, line := range strings.Split(string(out), "\n") {
		for _, token := range strings.Fields(line) {
			if token == name {
				return true
			}
		}
	}
	return false
}

func attemptStart(recorder string, base []string, extra ...string) (int, bool) {
	dir := runtimeDir()
	_ = os.MkdirAll(dir, 0700)
	log, err := os.OpenFile(logPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return 0, false
	}
	cmd := exec.Command(recorder, append(append([]string{}, base...), extra...)...)
	cmd.Stdout = log
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		_ = log.Close()
		return 0, false
	}
	_ = log.Close()
	pid := cmd.Process.Pid
	go func() { _ = cmd.Wait() }()
	time.Sleep(500 * time.Millisecond)
	return pid, processAlive(pid)
}

func tailLines(path string, n int) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

func start(args []string) error {
	if _, ok := activeState(); ok {
		return &exitError{msg: "already", code: 1}
	}

	recorder := findRecorder()
	if recorder == "" {
		notify("Recording unavailable", "wf-recorder is not installed")
		return &exitError{msg: "no-recorder", code: 1}
	}

	fps := arg(args, 1, "60")
	home, _ := os.UserHomeDir()
	dir := expandHome(arg(args, 2, filepath.Join(home, "Recordings")))
	sysAudio := arg(args, 3, "0")
	mic := arg(args, 4, "0")
	micDev := arg(args, 5, "")
	output := arg(args, 6, "")
	geom := arg(args, 7, "")

	if err := os.MkdirAll(dir, 0755); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	file := filepath.Join(dir, "nixriot-"+time.Now().Format("20060102-150405")+".mp4")

	if micDev == "" {
		micDev = defaultMic()
	}
	sysDev := defaultMonitor()

	var modules []string
	audioDev := ""

	if sysAudio == "1" && mic == "1" {
		m := pactl("load-module", "module-null-sink", "sink_name=panacea_mix",
			"sink_properties=device.description=PanaceaMix")
		if m != "" {
			modules = append(modules, m)
			if l1 := pactl("load-module", "module-loopback", "source="+sysDev,
				"sink=panacea_mix", "latency_msec=40"); l1 != "" {
				modules = append(modules, l1)
			}
			if l2 := pactl("load-module", "module-loopback", "source="+micDev,
				"sink=panacea_mix", "latency_msec=40"); l2 != "" {
				modules = append(modules, l2)
			}
			audioDev = "panacea_mix.monitor"
		} else {
			audioDev = sysDev
		}
	} else if sysAudio == "1" {
		audioDev = sysDev
	} else if mic == "1" {
		audioDev = micDev
	}

	base := []string{"-f", file, "-r", fps}
	if audioDev != "" {
		base = append(base, "--audio="+audioDev)
	}
	if output != "" {
		base = append(base, "-o", output)
	}
	if geom != "" {
		base = append(base, "-g", geom)
	}

	started := false
	pid := 0
	if haveEncoder("libx264") {
		if p, ok := attemptStart(recorder, base, "-c", "libx264", "-p", "preset=veryfast", "-p", "crf=23"); ok {
			pid, started = p, true
		}
		if !started {
			if p, ok := attemptStart(recorder, base, "-c", "libx264"); ok {
				pid, started = p, true
			}
		}
	}
	if !started && haveEncoder("libvpx-vp9") {
		if p, ok := attemptStart(recorder, base, "-c", "libvpx-vp9"); ok {
			pid, started = p, true
		}
	}
	if !started && haveEncoder("libvpx") {
		if p, ok := attemptStart(recorder, base, "-c", "libvpx"); ok {
			pid, started = p, true
		}
	}
	if !started {
		if p, ok := attemptStart(recorder, base); ok {
			pid, started = p, true
		}
	}

	if !started {
		unloadModules(modules)
		tail := tailLines(logPath(), 4)
		msg := "failed"
		if len(tail) > 0 {
			msg += "\n" + strings.Join(tail, "\n")
		}
		last2 := tail
		if len(last2) > 2 {
			last2 = last2[len(last2)-2:]
		}
		notify("Recording did not start", strings.Join(last2, " "))
		return &exitError{msg: msg, code: 1}
	}

	st := recState{
		PID:     pid,
		Started: time.Now().Unix(),
		File:    file,
		Modules: modules,
	}
	if err := writeState(st); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	fmt.Println(file)
	return nil
}

func pause() error {
	st, ok := activeState()
	if !ok {
		return &exitError{msg: "idle", code: 1}
	}
	now := time.Now().Unix()
	if st.PausedAt != 0 {
		if err := syscall.Kill(st.PID, syscall.SIGCONT); err != nil {
			return &exitError{msg: "idle", code: 1}
		}
		st.PausedTotal += now - st.PausedAt
		st.PausedAt = 0
	} else {
		if err := syscall.Kill(st.PID, syscall.SIGSTOP); err != nil {
			return &exitError{msg: "idle", code: 1}
		}
		st.PausedAt = now
	}
	if err := writeState(st); err != nil {
		return &exitError{msg: err.Error(), code: 1}
	}
	return nil
}

func stop() error {
	st, ok := activeState()
	if !ok {
		return &exitError{msg: "idle", code: 1}
	}
	if st.PausedAt != 0 {
		_ = syscall.Kill(st.PID, syscall.SIGCONT)
	}
	_ = syscall.Kill(st.PID, syscall.SIGINT)
	for i := 0; i < 50; i++ {
		if !processAlive(st.PID) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if processAlive(st.PID) {
		_ = syscall.Kill(st.PID, syscall.SIGTERM)
	}
	unloadModules(st.Modules)
	_ = os.Remove(statePath())
	finalize(st.File)
	fmt.Println(st.File)
	return nil
}

func status() error {
	if st, ok := activeState(); ok {
		now := time.Now().Unix()
		if st.PausedAt != 0 {
			fmt.Printf("paused|%d|%d|%d|%s\n", st.PID, st.Started,
				st.PausedTotal+now-st.PausedAt, st.File)
		} else {
			fmt.Printf("rec|%d|%d|%d|%s\n", st.PID, st.Started, st.PausedTotal, st.File)
		}
		return nil
	}
	if st, exists := readStateFile(); exists {
		unloadModules(st.Modules)
		_ = os.Remove(statePath())
	}
	fmt.Println("idle")
	return nil
}

func mics() error {
	out, err := exec.Command("pactl", "-f", "json", "list", "sources").Output()
	if err != nil {
		return nil
	}
	var sources []struct {
		Name              string `json:"name"`
		Description       string `json:"description"`
		MonitorSourceName string `json:"monitor_source_name"`
	}
	if err := json.Unmarshal(out, &sources); err != nil {
		return nil
	}
	for _, s := range sources {
		if strings.HasSuffix(s.Name, ".monitor") || s.MonitorSourceName != "" ||
			strings.HasPrefix(s.Name, "panacea_mix") {
			continue
		}
		desc := s.Description
		if desc == "" {
			desc = s.Name
		}
		fmt.Printf("%s|%s\n", s.Name, desc)
	}
	return nil
}

func finalize(file string) {
	st, err := os.Stat(file)
	if err != nil || st.Size() == 0 {
		return
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return
	}

	hasAudio := false
	if ffprobe, err := exec.LookPath("ffprobe"); err == nil {
		out, _ := exec.Command(ffprobe, "-v", "error", "-select_streams", "a",
			"-show_entries", "stream=index", "-of", "csv=p=0", file).Output()
		first := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]
		hasAudio = first != ""
	}

	tmp := strings.TrimSuffix(file, ".mp4") + ".tmp.mp4"
	var cmd *exec.Cmd
	if hasAudio {
		cmd = exec.Command(ffmpeg, "-y", "-v", "error", "-i", file,
			"-c", "copy", "-movflags", "+faststart", tmp)
	} else {
		cmd = exec.Command(ffmpeg, "-y", "-v", "error", "-i", file,
			"-f", "lavfi", "-i", "anullsrc=channel_layout=stereo:sample_rate=48000",
			"-shortest", "-c:v", "copy", "-c:a", "aac", "-b:a", "96k",
			"-movflags", "+faststart", tmp)
	}
	_ = cmd.Run()
	if st, err := os.Stat(tmp); err == nil && st.Size() > 0 {
		_ = os.Rename(tmp, file)
	} else {
		_ = os.Remove(tmp)
	}
}
