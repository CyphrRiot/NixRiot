package sysload

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Sample struct {
	CPU     string
	Mem     string
	GPU     string
	TempCPU string
	TempGPU string
	Disk    string
}

func Run(args []string) error {
	fast := len(args) > 0 && (args[0] == "--fast" || args[0] == "--desktop")
	fmt.Println(Format(Collect(fast)))
	return nil
}

func Collect(fast bool) Sample {
	var s Sample

	if !fast {
		prevTotal, prevIdle, ok := readProcStat("/proc/stat")
		if ok {
			time.Sleep(300 * time.Millisecond)
			total, idle, ok2 := readProcStat("/proc/stat")
			if ok2 && total > prevTotal && idle >= prevIdle {
				dt := total - prevTotal
				di := idle - prevIdle
				if di <= dt {
					s.CPU = strconv.FormatUint((dt-di)*100/dt, 10)
				}
			}
		}
	}

	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		s.Mem = parseMeminfo(string(data))
	}

	s.Disk = readDisk()

	if !fast {
		s.TempCPU = readHwmonTemp(map[string]bool{
			"k10temp":     true,
			"coretemp":    true,
			"zenpower":    true,
			"cpu_thermal": true,
			"acpitz_cpu":  true,
		})
		s.GPU = readGPUBusy()
		s.TempGPU = readHwmonTemp(map[string]bool{
			"amdgpu":  true,
			"nouveau": true,
			"radeon":  true,
			"i915":    true,
			"nvidia":  true,
		})
		if s.GPU == "" || s.TempGPU == "" {
			nvidiaGPU, nvidiaTemp := readNvidia()
			if s.GPU == "" {
				s.GPU = nvidiaGPU
			}
			if s.TempGPU == "" {
				s.TempGPU = nvidiaTemp
			}
		}
	}

	return s
}

func Format(s Sample) string {
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		s.CPU, s.Mem, s.GPU, s.TempCPU, s.TempGPU, s.Disk)
}

func parseProcStat(data []byte) (total, idle uint64, ok bool) {
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 {
		return 0, 0, false
	}
	fields := strings.Fields(lines[0])
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, false
	}
	values := make([]uint64, 0, len(fields)-1)
	for _, f := range fields[1:] {
		v, err := strconv.ParseUint(f, 10, 64)
		if err != nil {
			return 0, 0, false
		}
		values = append(values, v)
	}
	if len(values) < 4 {
		return 0, 0, false
	}
	for _, v := range values {
		total += v
	}
	return total, values[3], true
}

func readProcStat(path string) (total, idle uint64, ok bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, false
	}
	return parseProcStat(data)
}

func parseMeminfo(data string) string {
	var total, avail int64
	haveTotal := false
	haveAvail := false
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		v, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			total = v
			haveTotal = true
		case "MemAvailable:":
			avail = v
			haveAvail = true
		}
	}
	if !haveTotal || total <= 0 {
		return ""
	}
	if !haveAvail {
		avail = 0
	}
	return strconv.FormatInt((total-avail)*100/total, 10)
}

func readDisk() string {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil || st.Blocks <= 0 {
		return ""
	}
	used := st.Blocks - st.Bfree
	return strconv.FormatUint(used*100/st.Blocks, 10)
}

func readHwmonTemp(names map[string]bool) string {
	dirs, err := filepath.Glob("/sys/class/hwmon/hwmon*")
	if err != nil {
		return ""
	}
	for _, dir := range dirs {
		nameBytes, err := os.ReadFile(filepath.Join(dir, "name"))
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(nameBytes))
		if !names[name] {
			continue
		}
		valueBytes, err := os.ReadFile(filepath.Join(dir, "temp1_input"))
		if err != nil {
			return ""
		}
		v, err := strconv.ParseInt(strings.TrimSpace(string(valueBytes)), 10, 64)
		if err != nil {
			return ""
		}
		return strconv.FormatInt(v/1000, 10)
	}
	return ""
}

func readGPUBusy() string {
	matches, err := filepath.Glob("/sys/class/drm/card*/device/gpu_busy_percent")
	if err != nil {
		return ""
	}
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		return strings.TrimSpace(string(data))
	}
	return ""
}

func readNvidia() (gpu, temp string) {
	path, err := exec.LookPath("nvidia-smi")
	if err != nil {
		return "", ""
	}
	out, err := exec.Command(path, "--query-gpu=utilization.gpu,temperature.gpu",
		"--format=csv,noheader,nounits").Output()
	if err != nil {
		return "", ""
	}
	return parseNvidiaOutput(string(out))
}

func parseNvidiaOutput(out string) (gpu, temp string) {
	line := strings.TrimSpace(out)
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	parts := strings.SplitN(line, ",", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}
