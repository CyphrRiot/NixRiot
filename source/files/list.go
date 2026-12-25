package files

import (
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type listEntry struct {
	name string
	size int64
	time int64
	mime string
}

// mimeFallback mirrors the common entries of Python's mimetypes table so the
// file manager keeps classifying files the same way without Python. An empty
// value marks extensions Python leaves untyped.
var mimeFallback = map[string]string{
	".txt": "text/plain", ".md": "text/markdown", ".markdown": "text/markdown",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".bmp": "image/bmp",
	".tif": "image/tiff", ".tiff": "image/tiff", ".svg": "image/svg+xml",
	".ico": "image/vnd.microsoft.icon",
	".mp4": "video/mp4", ".m4v": "video/mp4", ".mkv": "video/x-matroska",
	".webm": "video/webm", ".avi": "video/x-msvideo", ".mov": "video/quicktime",
	".mpg": "video/mpeg", ".mpeg": "video/mpeg",
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".flac": "audio/x-flac",
	".ogg": "audio/ogg", ".oga": "audio/ogg", ".wav": "audio/x-wav",
	".opus": "audio/ogg",
	".pdf":  "application/pdf", ".zip": "application/zip",
	".tar": "application/x-tar", ".tgz": "application/x-tar",
	".tbz2": "application/x-tar", ".txz": "application/x-tar",
	".zst": "application/zstd", ".7z": "application/x-7z-compressed",
	".rar": "application/vnd.rar", ".json": "application/json",
	".csv": "text/csv", ".tsv": "text/tab-separated-values",
	".xml": "text/xml", ".html": "text/html", ".htm": "text/html",
	".css": "text/css", ".js": "text/javascript", ".mjs": "text/javascript",
	".sh": "application/x-sh", ".py": "text/x-python",
	".c": "text/plain", ".h": "text/plain",
	".rs":   "application/rls-services+xml",
	".yaml": "application/yaml", ".yml": "application/yaml",
	".conf": "text/plain", ".log": "text/plain",
	".iso":  "application/octet-stream",
	".deb":  "application/vnd.debian.binary-package",
	".rpm":  "application/x-rpm",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".odt":  "application/vnd.oasis.opendocument.text",
	".ods":  "application/vnd.oasis.opendocument.spreadsheet",
	".odp":  "application/vnd.oasis.opendocument.presentation",
	".rtf":  "application/rtf", ".epub": "application/epub+zip",
	".apk":  "application/vnd.android.package-archive",
	".wasm": "application/wasm", ".sqlite": "application/vnd.sqlite3",
	".ttf": "font/ttf", ".otf": "font/otf",
	".woff": "font/woff", ".woff2": "font/woff2",
	".gz": "", ".bz2": "", ".xz": "", ".bash": "", ".cpp": "",
	".go": "", ".ini": "", ".cfg": "", ".db": "", ".lua": "",
	".qml": "", ".nix": "", ".toml": "",
}

var mimeEncodings = []string{".gz", ".bz2", ".xz", ".br"}

func guessMime(name string) string {
	lower := strings.ToLower(name)
	for _, enc := range mimeEncodings {
		if strings.HasSuffix(lower, enc) {
			lower = strings.TrimSuffix(lower, enc)
			break
		}
	}
	ext := ""
	if i := strings.LastIndex(lower, "."); i >= 0 {
		ext = lower[i:]
	}
	if v, ok := mimeFallback[ext]; ok {
		if v == "" {
			return "application/octet-stream"
		}
		return v
	}
	if ext != "" {
		if m := mime.TypeByExtension(ext); m != "" {
			if i := strings.Index(m, ";"); i >= 0 {
				m = strings.TrimSpace(m[:i])
			}
			return m
		}
	}
	return "application/octet-stream"
}

func cmdList(args []string) error {
	dir := arg(args, 0)
	if dir == "" {
		dir = homeDir()
	}
	dir = expandHome(dir)
	showHidden := arg(args, 1) == "hidden"

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	dirs := make([]listEntry, 0)
	regular := make([]listEntry, 0)
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !showHidden {
			continue
		}
		fi, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if fi.IsDir() {
			dirs = append(dirs, listEntry{
				name: name, size: 0, time: fi.ModTime().Unix(),
				mime: "inode/directory",
			})
			continue
		}
		regular = append(regular, listEntry{
			name: name, size: fi.Size(), time: fi.ModTime().Unix(),
			mime: guessMime(name),
		})
	}
	byName := func(list []listEntry) {
		sort.SliceStable(list, func(i, j int) bool {
			return strings.ToLower(list[i].name) < strings.ToLower(list[j].name)
		})
	}
	byName(dirs)
	byName(regular)
	for _, e := range dirs {
		say("d|%s|%d|%d|%s\n", e.name, e.size, e.time, e.mime)
	}
	for _, e := range regular {
		say("f|%s|%d|%d|%s\n", e.name, e.size, e.time, e.mime)
	}
	return nil
}
