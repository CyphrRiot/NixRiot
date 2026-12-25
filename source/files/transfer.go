package files

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type transferItem struct {
	src    string
	target string
}

type progressReporter struct {
	stopCh chan struct{}
	once   sync.Once
	wg     sync.WaitGroup
}

func (p *progressReporter) stop() {
	p.once.Do(func() { close(p.stopCh) })
	p.wg.Wait()
}

func cmdTransfer(op string, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runTransfer(ctx, op, args)
}

func runTransfer(ctx context.Context, op string, args []string) error {
	dst := arg(args, 0)
	if dst == "" {
		return &exitError{code: 1}
	}
	mode := arg(args, 1)
	if mode == "" {
		mode = "keepboth"
	}
	var srcArgs []string
	if len(args) > 2 {
		srcArgs = args[2:]
	}
	dst = expandHome(dst)
	if len(srcArgs) == 0 {
		return nil
	}
	if !isDir(dst) {
		say("ERROR no-dir\n")
		return &exitError{code: 1}
	}
	if !writablePath(dst) {
		say("ERROR no-write\n")
		return &exitError{code: 1}
	}

	fsType := runTrim("stat", "-f", "-c", "%T", dst)
	preserve := true
	switch fsType {
	case "msdos", "vfat", "exfat", "ntfs", "ntfs3", "udf", "fuseblk", "fuse":
		preserve = false
	default:
		if strings.HasPrefix(fsType, "fuse.") {
			preserve = false
		}
	}
	dstDev := runTrim("stat", "-c", "%d", dst)

	items := make([]transferItem, 0, len(srcArgs))
	for _, s := range srcArgs {
		s = expandHome(s)
		s = strings.TrimSuffix(s, "/")
		if _, err := os.Stat(s); err != nil {
			continue
		}
		name := pathBase(s)
		if strings.HasPrefix(dst+"/", s+"/") {
			say("ERROR into-self\n")
			continue
		}
		var target string
		switch mode {
		case "overwrite":
			target = dst + "/" + name
		case "skip":
			target = dst + "/" + name
			if _, err := os.Stat(target); err == nil && s != target {
				continue
			}
		default:
			target = uniqTarget(dst, name)
		}
		if s == target {
			continue
		}
		items = append(items, transferItem{src: s, target: target})
	}
	if len(items) == 0 {
		say("PROGRESS 100 0 0\n")
		return nil
	}

	cross := false
	for _, item := range items {
		if statDevice(item.src) != dstDev {
			cross = true
			break
		}
	}
	srcs := make([]string, len(items))
	targets := make([]string, len(items))
	for i, item := range items {
		srcs[i] = item.src
		targets[i] = item.target
	}

	var needBytes int64
	var prog *progressReporter
	defer func() {
		if prog != nil {
			prog.stop()
		}
	}()
	if op == "copy" || cross {
		totalRaw := duLastSize(srcs)
		var total int64
		if totalRaw != "" {
			if n, err := strconv.ParseInt(totalRaw, 10, 64); err == nil {
				total = n
			}
		}
		avail := dfAvail(dst)
		if avail != "" {
			if a, err := strconv.ParseInt(avail, 10, 64); err == nil && total > a {
				say("ERROR no-space %s %s\n", totalRaw, avail)
				return &exitError{code: 1}
			}
		}
		if fsType == "msdos" || fsType == "vfat" {
			if big := findBig(srcs); big != "" {
				say("ERROR fat-4g %s\n", pathBase(big))
				return &exitError{code: 1}
			}
		}
		needBytes = total
		say("PROGRESS 0 0 %d\n", needBytes)
		prog = startProgress(needBytes, targets)
	}

	failed := false
	currentTarget := ""
	cancelTransfer := func() error {
		if prog != nil {
			prog.stop()
		}
		if currentTarget != "" && (op == "copy" || cross) {
			_ = os.RemoveAll(currentTarget)
		}
		say("CANCELLED\n")
		return &exitError{code: 130}
	}
	for _, item := range items {
		if ctx.Err() != nil {
			return cancelTransfer()
		}
		say("FILE %s\n", pathBase(item.src))
		if mode == "overwrite" && pathExists(item.target) {
			_ = os.RemoveAll(item.target)
		}
		currentTarget = item.target
		srcDev := statDevice(item.src)
		var errBuf bytes.Buffer
		var runErr error
		if op == "move" && (preserve || srcDev == dstDev) {
			runErr = runChild(ctx, "mv", []string{"-n", "--", item.src, item.target}, &errBuf)
		} else {
			cpArgs := []string{"-r", "--no-clobber"}
			if preserve {
				cpArgs = append(cpArgs, "--preserve=mode,timestamps")
			}
			cpArgs = append(cpArgs, "--", item.src, item.target)
			runErr = runChild(ctx, "cp", cpArgs, &errBuf)
			if runErr != nil && ctx.Err() == nil {
				failed = true
				say("ERROR fail %s\n", firstErrorLine(errBuf.String()))
				currentTarget = ""
				continue
			}
			if ctx.Err() == nil && op == "move" {
				_ = os.RemoveAll(item.src)
			}
		}
		if ctx.Err() != nil {
			return cancelTransfer()
		}
		if runErr != nil {
			failed = true
			say("ERROR fail %s\n", firstErrorLine(errBuf.String()))
		}
		currentTarget = ""
	}

	if prog != nil {
		prog.stop()
	}
	if ctx.Err() != nil {
		say("CANCELLED\n")
		return &exitError{code: 130}
	}
	if needBytes > 0 {
		if canceled := flushToDisk(ctx, dst); canceled {
			say("CANCELLED\n")
			return &exitError{code: 130}
		}
	}
	say("PROGRESS 100 %d %d\n", needBytes, needBytes)
	if failed {
		return &exitError{code: 1}
	}
	return nil
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func firstErrorLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i] + " "
	}
	return s
}

func uniqTarget(dst, name string) string {
	target := dst + "/" + name
	if !pathExists(target) {
		return target
	}
	lastDot := strings.LastIndex(name, ".")
	base := name
	ext := name
	if lastDot >= 0 {
		base = name[:lastDot]
		ext = name[lastDot+1:]
	}
	n := 2
	for pathExists(target) {
		if base == name {
			target = dst + "/" + name + "-" + strconv.Itoa(n)
		} else {
			target = dst + "/" + base + "-" + strconv.Itoa(n) + "." + ext
		}
		n++
	}
	return target
}

func statDevice(path string) string {
	return runTrim("stat", "-c", "%d", path)
}

func duLastSize(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	args := append([]string{"-sbc"}, paths...)
	out := runOutput("du", args...)
	if out == "" {
		return ""
	}
	s := strings.TrimRight(out, "\n")
	lines := strings.Split(s, "\n")
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func dfAvail(dst string) string {
	out := runOutput("df", "-B1", "--output=avail", dst)
	s := strings.TrimRight(out, "\n")
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	last := strings.ReplaceAll(lines[len(lines)-1], " ", "")
	last = strings.ReplaceAll(last, "\t", "")
	return last
}

func findBig(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	args := append([]string{}, paths...)
	args = append(args, "-type", "f", "-size", "+4194303k", "-print", "-quit")
	out := runOutput("find", args...)
	return strings.TrimRight(out, "\n")
}

func startProgress(total int64, targets []string) *progressReporter {
	p := &progressReporter{stopCh: make(chan struct{})}
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			curRaw := duLastSize(targets)
			if curRaw != "" {
				if cur, err := strconv.ParseInt(curRaw, 10, 64); err == nil {
					if cur > total {
						cur = total
					}
					pct := cur * 100 / total
					if pct > 99 {
						pct = 99
					}
					say("PROGRESS %d %d %d\n", pct, cur, total)
				}
			}
			select {
			case <-p.stopCh:
				return
			case <-ticker.C:
			}
		}
	}()
	return p
}

func runChild(ctx context.Context, name string, args []string, stderr io.Writer) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		_, _ = fmt.Fprintln(stderr, err.Error())
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
		return ctx.Err()
	}
}

func dirtyKB() int64 {
	data, err := os.ReadFile(meminfoPath)
	if err != nil {
		return 0
	}
	var total int64
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "Dirty:") && !strings.HasPrefix(line, "Writeback:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			if n, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
				total += n
			}
		}
	}
	return total
}

func flushToDisk(ctx context.Context, dst string) bool {
	say("PHASE sync\n")
	start := dirtyKB()
	cmd := exec.Command("sync", "-f", dst)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return false
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	for {
		select {
		case <-done:
			return false
		case <-ctx.Done():
			_ = cmd.Process.Signal(syscall.SIGTERM)
			<-done
			return true
		default:
		}
		now := dirtyKB()
		if start > 0 {
			left := now
			if left > start {
				left = start
			}
			say("SYNC %d %d\n", (start-left)*100/start, left*1024)
		}
		timer := time.NewTimer(300 * time.Millisecond)
		select {
		case <-done:
			timer.Stop()
			return false
		case <-ctx.Done():
			timer.Stop()
			_ = cmd.Process.Signal(syscall.SIGTERM)
			<-done
			return true
		case <-timer.C:
		}
	}
}
