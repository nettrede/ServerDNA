package collect

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"serverdna/serverdna/report"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	s := System{Private: true, Read: func(p string) string {
		switch p {
		case "/etc/os-release":
			return "PRETTY_NAME=\"Ubuntu 24.04 LTS\""
		case "/proc/uptime":
			return "90000.00 0"
		case "/proc/self/mounts":
			return "disk /confidential ext4 rw 0 0"
		case "/sys/class/dmi/id/sys_vendor", "/sys/class/dmi/id/product_name":
			return "confidential"
		case "/proc/sys/kernel/hostname", "/proc/net/tcp", "/proc/net/tcp6", "/proc/net/route":
			t.Fatal("private read", p)
		}
		return ""
	}}
	var sec report.Section
	s.identity(&sec)
	s.disks(&sec)
	s.listeners(&sec)
	var b bytes.Buffer
	r := report.Report{Sections: []report.Section{sec}}
	r.JSON(&b)
	for _, v := range []string{"confidential", "Hostname", "Boot (UTC)", "Manufacturer", "Time zone"} {
		if strings.Contains(b.String(), v) {
			t.Error(v)
		}
	}
	if !strings.Contains(b.String(), "1d 01h") || !strings.Contains(b.String(), "Ubuntu 24.04 LTS") {
		t.Fatal(b.String())
	}
}
func TestMemory(t *testing.T) {
	var sec report.Section
	memory(&sec, "MemTotal: 100 kB\nMemAvailable: 25 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB")
	if *sec.Rows[0].Percent != 75 || sec.Rows[1].Value != "Disabled" {
		t.Fatal(sec)
	}
	for _, data := range []string{"", "MemTotal: -4 kB", "MemTotal: 3 kB\nMemAvailable: 5 kB", "MemTotal: 999999999999999999999 kB"} {
		sec = report.Section{}
		memory(&sec, data)
		if sec.Rows[0].Value != "Unavailable" {
			t.Error(data)
		}
	}
}
func TestParsing(t *testing.T) {
	if ipv4("0100007F") != "127.0.0.1" || ipv4("xxxxxxxx") != "" {
		t.Fatal("IPv4")
	}
	n, idle, ok := ticks("cpu 10 5 4 40 1 2 3 4 1 2")
	if !ok || n != 69 || idle != 41 {
		t.Fatal(n, idle)
	}
	if _, _, ok = ticks("cpu 9 NaN 1 2"); ok {
		t.Fatal()
	}
	var sec report.Section
	s := System{Read: func(string) string {
		return "sl local_address\n0: 00000000:01BB 0000:0000 0A\n1: 00000000:0050 0000:0000 01"
	}}
	s.listeners(&sec)
	if sec.Rows[0].Value != "443" {
		t.Fatal(sec)
	}
}
func TestBoundedRead(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sample")
	if read(p) != "" {
		t.Fatal()
	}
	if e := os.WriteFile(p, make([]byte, (1<<20)+1), 0600); e != nil {
		t.Fatal(e)
	}
	if read(p) != "" {
		t.Fatal("accepted oversized data")
	}
	if runtime.GOOS == "linux" && os.Geteuid() > 0 {
		if e := os.Chmod(p, 0); e != nil {
			t.Fatal(e)
		}
		if _, e := os.ReadFile(p); !os.IsPermission(e) {
			t.Fatal("fixture should be inaccessible")
		}
		if read(p) != "" {
			t.Fatal()
		}
	}
}
func FuzzMetrics(f *testing.F) {
	f.Add("MemTotal: 15 kB")
	f.Add("cpu 0 0 0 1")
	f.Fuzz(func(t *testing.T, raw string) { ticks(raw); memory(&report.Section{}, raw); ipv4(raw) })
}
func BenchmarkTicks(b *testing.B) {
	for b.Loop() {
		ticks("cpu 30 1 3 345 45 1 2 4")
	}
}
