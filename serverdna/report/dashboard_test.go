package report

import (
	"strings"
	"testing"
)

func TestDashboard(t *testing.T) {
	var d Dashboard
	s := Section{Name: "hardware"}
	s.Meter("RAM", "2 GiB used | 3 GiB available", 45)
	s.Meter("CPU busy", "10%", 10)
	s.Add("Filesystem", "overlay | shared backing storage")
	s.Meter("Root /", "454 GiB total | 150 GiB used | 270 GiB available | 34 GiB reserved", 33)
	for i := 0; i < 200; i++ {
		d.Update(Report{Time: "2026-12-31T10:00:00Z", Sections: []Section{s}})
	}
	if len(d.cpu) != 160 {
		t.Fatal(len(d.cpu))
	}
	for _, w := range []int{36, 56, 80, 108, 170} {
		for _, h := range []int{10, 20, 36} {
			f := d.Frame(w, h, false)
			lines := strings.Split(f, "\r\n")
			if len(lines) > h {
				t.Fatal(len(lines))
			}
			for _, line := range lines {
				v := strings.NewReplacer("\033[H", "", "\033[K", "", "\033[J", "").Replace(line)
				if len(v) >= w {
					t.Fatalf("%d: %q", w, v)
				}
			}
		}
	}
	d.Paused = true
	d.DiskOnly = true
	f := d.Frame(100, 24, false)
	if !strings.Contains(f, "reserved") || strings.Contains(f, "CPU busy") || !strings.Contains(f, "PAUSED") {
		t.Fatal(f)
	}
}
