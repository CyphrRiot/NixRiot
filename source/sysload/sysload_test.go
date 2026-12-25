package sysload

import "testing"

func TestParseProcStat(t *testing.T) {
	data := []byte("cpu  10 2 30 400 5 1 2 3 0 0\ncpu0 1 2 3 4\n")
	total, idle, ok := parseProcStat(data)
	if !ok {
		t.Fatal("parseProcStat failed")
	}
	wantTotal := uint64(10 + 2 + 30 + 400 + 5 + 1 + 2 + 3)
	if total != wantTotal {
		t.Fatalf("total = %d, want %d", total, wantTotal)
	}
	if idle != 400 {
		t.Fatalf("idle = %d, want 400", idle)
	}
}

func TestParseProcStatRejectsBadInput(t *testing.T) {
	for _, data := range [][]byte{
		[]byte(""),
		[]byte("intr 123 456\n"),
		[]byte("cpu 1 2 x 4\n"),
	} {
		if _, _, ok := parseProcStat(data); ok {
			t.Fatalf("parseProcStat(%q) should fail", data)
		}
	}
}

func TestParseMeminfo(t *testing.T) {
	got := parseMeminfo("MemTotal:       1000 kB\nMemFree: 100 kB\nMemAvailable:    400 kB\n")
	if got != "60" {
		t.Fatalf("mem = %q, want 60", got)
	}
}

func TestParseMeminfoMissingAvailable(t *testing.T) {
	got := parseMeminfo("MemTotal: 1000 kB\n")
	if got != "100" {
		t.Fatalf("mem = %q, want 100", got)
	}
}

func TestParseMeminfoMissingTotal(t *testing.T) {
	if got := parseMeminfo("MemAvailable: 100 kB\n"); got != "" {
		t.Fatalf("mem = %q, want empty", got)
	}
}

func TestFormat(t *testing.T) {
	got := Format(Sample{CPU: "12", Mem: "34", Disk: "56"})
	if got != "12|34||||56" {
		t.Fatalf("Format = %q", got)
	}
	if got := Format(Sample{}); got != "|||||" {
		t.Fatalf("empty Format = %q", got)
	}
}

func TestParseNvidiaOutput(t *testing.T) {
	gpu, temp := parseNvidiaOutput("87, 65\n")
	if gpu != "87" || temp != "65" {
		t.Fatalf("got %q, %q", gpu, temp)
	}
	gpu, temp = parseNvidiaOutput("  42 ,  55 \nsecond line\n")
	if gpu != "42" || temp != "55" {
		t.Fatalf("got %q, %q", gpu, temp)
	}
	gpu, temp = parseNvidiaOutput("bad\n")
	if gpu != "" || temp != "" {
		t.Fatalf("bad input got %q, %q", gpu, temp)
	}
}

func TestCollectFast(t *testing.T) {
	s := Collect(true)
	if s.CPU != "" || s.GPU != "" || s.TempCPU != "" || s.TempGPU != "" {
		t.Fatalf("fast mode should omit CPU/GPU fields: %+v", s)
	}
}
