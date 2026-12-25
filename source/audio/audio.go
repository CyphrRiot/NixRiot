package audio

import (
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
)

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{
		msg:  "usage: nixriot audio streams list | set-volume ID PCT | toggle-mute ID | set-mute ID MUTE | smart-step up|down|mute",
		code: 1,
	}
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "streams":
		return streams(args[1:])
	case "smart-step":
		return smartStep(args[1:])
	default:
		return usageError()
	}
}

// Stream is the JSON shape AudioView.qml consumes for each app playback stream.
type Stream struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Binary    string  `json:"binary"`
	Icon      string  `json:"icon"`
	Muted     bool    `json:"muted"`
	Volume    float64 `json:"volume"`
	VolumePct int     `json:"volume_pct"`
}

type sinkInput struct {
	id         int
	hasID      bool
	muted      bool
	volume     float64
	volumePct  int
	appName    string
	nodeName   string
	devDesc    string
	binary     string
	icon       string
	mediaName  string
	windowName string
}

func streams(args []string) error {
	sub := "list"
	if len(args) > 0 && args[0] != "" {
		sub = args[0]
	}
	switch sub {
	case "list":
		return listStreams()
	case "set-volume":
		return setVolume(args)
	case "toggle-mute":
		return toggleMute(args)
	case "set-mute":
		return setMute(args)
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

func pactl(args ...string) (string, error) {
	cmd := exec.Command("pactl", args...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func fieldValue(line, marker string) (string, bool) {
	if !strings.Contains(line, marker) {
		return "", false
	}
	parts := strings.SplitN(line, "=", 2)
	if len(parts) < 2 {
		return "", false
	}
	return strings.Trim(strings.TrimSpace(parts[1]), `"`), true
}

func parseSinkInputs(text string) []sinkInput {
	var inputs []sinkInput
	var cur *sinkInput
	flush := func() {
		if cur != nil && cur.hasID {
			inputs = append(inputs, *cur)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Sink Input #") {
			flush()
			rest := strings.TrimSpace(strings.TrimPrefix(line, "Sink Input #"))
			id, err := strconv.Atoi(rest)
			cur = &sinkInput{
				volume:    1.0,
				volumePct: 100,
				hasID:     err == nil,
			}
			if err == nil {
				cur.id = id
			}
			continue
		}
		if cur == nil {
			continue
		}
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "Mute:"):
			cur.muted = strings.Contains(strings.ToLower(t), "yes")
		case strings.HasPrefix(t, "Volume:") && strings.Contains(t, "%"):
			before := strings.SplitN(t, "%", 2)[0]
			parts := strings.Split(before, "/")
			pctStr := strings.TrimSpace(parts[len(parts)-1])
			if pct, err := strconv.Atoi(pctStr); err == nil {
				cur.volumePct = pct
				cur.volume = float64(pct) / 100.0
			}
		case strings.Contains(t, "application.name ="):
			if v, ok := fieldValue(t, "application.name ="); ok {
				cur.appName = v
			}
		case strings.Contains(t, "device.description ="):
			if v, ok := fieldValue(t, "device.description ="); ok {
				cur.devDesc = v
			}
		case strings.Contains(t, "node.name ="):
			if v, ok := fieldValue(t, "node.name ="); ok {
				cur.nodeName = v
			}
		case strings.Contains(t, "application.icon_name =") || strings.Contains(t, "application.icon-name ="):
			if v, ok := fieldValue(t, "application.icon_name ="); ok {
				cur.icon = v
			} else if v, ok := fieldValue(t, "application.icon-name ="); ok {
				cur.icon = v
			}
		case strings.Contains(t, "application.process.binary ="):
			if v, ok := fieldValue(t, "application.process.binary ="); ok {
				cur.binary = v
			}
		case strings.Contains(t, "media.name ="):
			if v, ok := fieldValue(t, "media.name ="); ok {
				cur.mediaName = v
			}
		case strings.Contains(t, "window.name =") || strings.Contains(t, "window.title ="):
			if v, ok := fieldValue(t, "window.name ="); ok {
				cur.windowName = v
			} else if v, ok := fieldValue(t, "window.title ="); ok {
				cur.windowName = v
			}
		}
	}
	flush()
	return inputs
}

func titleWords(s string) string {
	var b strings.Builder
	newWord := true
	for _, r := range s {
		if unicode.IsSpace(r) {
			b.WriteRune(r)
			newWord = true
			continue
		}
		if newWord {
			b.WriteRune(unicode.ToUpper(r))
			newWord = false
		} else {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func displayName(item sinkInput) string {
	rejected := map[string]bool{
		"playback stream": true,
		"alsa playback":   true,
		"alsa stream":     true,
		"audio stream":    true,
	}
	for _, candidate := range []string{item.appName, item.devDesc, item.nodeName} {
		if candidate != "" && !rejected[strings.ToLower(candidate)] {
			return candidate
		}
	}
	if item.mediaName != "" && strings.ToLower(item.mediaName) != "playback stream" &&
		strings.ToLower(item.mediaName) != "alsa playback" {
		return item.mediaName
	}
	if item.binary != "" {
		return titleWords(strings.ReplaceAll(item.binary, "-", " "))
	}
	return "Audio"
}

func cleanStreams(inputs []sinkInput) []Stream {
	out := make([]Stream, 0, len(inputs))
	for _, item := range inputs {
		check := strings.ToLower(item.appName + " " + item.nodeName + " " + item.binary)
		if strings.Contains(check, "cava") || strings.Contains(check, "quickshell") ||
			strings.Contains(check, "speech-dispatcher") {
			continue
		}
		binary := item.binary
		if binary == "" {
			binary = item.nodeName
		}
		icon := item.icon
		if icon == "" {
			icon = item.nodeName
		}
		out = append(out, Stream{
			ID:        item.id,
			Name:      displayName(item),
			Binary:    binary,
			Icon:      icon,
			Muted:     item.muted,
			Volume:    item.volume,
			VolumePct: item.volumePct,
		})
	}
	return out
}

func listStreams() error {
	text, err := pactl("list", "sink-inputs")
	var out []Stream
	if err != nil {
		out = []Stream{}
	} else {
		out = cleanStreams(parseSinkInputs(text))
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}

func setVolume(args []string) error {
	id := arg(args, 1)
	vol := arg(args, 2)
	if id != "" && vol != "" {
		_, _ = pactl("set-sink-input-volume", id, vol+"%")
	}
	return nil
}

func toggleMute(args []string) error {
	id := arg(args, 1)
	if id != "" {
		_, _ = pactl("set-sink-input-mute", id, "toggle")
	}
	return nil
}

func setMute(args []string) error {
	id := arg(args, 1)
	mute := arg(args, 2)
	if id != "" && mute != "" {
		_, _ = pactl("set-sink-input-mute", id, mute)
	}
	return nil
}
