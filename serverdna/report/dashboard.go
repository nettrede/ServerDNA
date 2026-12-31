package report

import (
	"fmt"
	"math"
	"strings"
)

type Dashboard struct {
	Paused, DiskOnly bool
	Offset           int
	cpu, ram         []float64
	data             Report
}

func history(a []float64, row Row) []float64 {
	if row.Percent == nil {
		return nil
	}
	if len(a) >= 160 {
		a = a[1:]
	}
	return append(a, *row.Percent)
}
func (d *Dashboard) Update(r Report) {
	d.data = r
	for _, s := range r.Sections {
		for _, v := range s.Rows {
			switch v.Label {
			case "CPU busy":
				d.cpu = history(d.cpu, v)
			case "RAM":
				d.ram = history(d.ram, v)
			}
		}
	}
}
func clip(s string, n int) string {
	// Each printable ASCII cell occupies exactly one terminal column.
	s = strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return '?'
		}
		return r
	}, s)
	if len(s) > n {
		return s[:n-3] + "..."
	}
	return s
}
func (d *Dashboard) Frame(width, height int, color bool) string {
	const home = "\033[H"
	if width < 36 || height < 10 {
		return home + "\033[JResize to 36x10 or press q"
	}
	w := min(width-1, 154)
	paint := func(c, s string) string {
		if !color {
			return s
		}
		return "\033[" + c + "m" + s + "\033[0m"
	}
	orange := func(s string) string { return paint("1;38;5;208", s) }
	state := "LIVE  2s"
	if d.Paused {
		state = "PAUSED"
	}
	title := "ServerDNA   /   " + state
	if w > 56 {
		title = "\\=/  ServerDNA by Nettrede     " + state
	}
	clock := d.data.Time
	if len(clock) >= 19 {
		clock = clock[11:19] + " UTC"
		if w < 40 {
			clock = clock[:8]
		}
	}
	head := orange(title) + strings.Repeat(" ", max(0, w-len(title)-len(clock))) + clock
	body := []string{}
	add := func(line string) { body = append(body, line) }
	rule := func(title string) { add(orange(title) + " " + paint("90", strings.Repeat("-", w-len(title)-1))) }
	meter := func(row Row) {
		if row.Percent == nil {
			add(clip(row.Label+"   "+row.Value, w))
			return
		}
		p := *row.Percent
		c := "32"
		if p >= 75 {
			c = "33"
		}
		if p >= 90 {
			c = "31"
		}
		label := clip(row.Label, min(26, w/3))
		n := w - min(26, w/3) - 10
		filled := int(math.Round(p * float64(n) / 100))
		add(fmt.Sprintf("%-*s  ", min(26, w/3), label) + paint(c, strings.Repeat("#", filled)) + paint("90", strings.Repeat("-", n-filled)) + fmt.Sprintf(" %6.1f%%", p))
		if row.Label != "CPU busy" {
			for _, part := range wrapDetails(row.Value, w-2) {
				add("  " + part)
			}
		}
	}
	if len(d.data.Sections) == 0 {
		add("Sampling local resources...")
	} else {
		rows := d.data.Sections[0].Rows
		if !d.DiskOnly {
			rule("CPU / MEMORY")
			for _, r := range rows {
				switch r.Label {
				case "CPU":
					add(clip(r.Value, w))
				case "CPU busy", "RAM", "Swap":
					meter(r)
				case "Load 1/5/15m":
					add(clip("Load 1/5/15m   "+r.Value, w))
				}
			}
			if height >= 20 {
				rule("HISTORY   0-100%")
				for _, series := range []struct {
					label string
					data  []float64
					code  string
				}{{"CPU", d.cpu, "38;5;208"}, {"RAM", d.ram, "36"}} {
					n := w - 6
					values := series.data[max(0, len(series.data)-n):]
					var graph strings.Builder
					for _, p := range values {
						graph.WriteByte(".:-=+*#%@"[int(math.Round(p*8/100))])
					}
					add(series.label + "  " + strings.Repeat(" ", n-len(values)) + paint(series.code, graph.String()))
				}
			}
		}
		rule("DISKS   /   FILESYSTEMS")
		disk := false
		for _, r := range rows {
			if r.Label == "Filesystem" || r.Label == "Storage" {
				disk = true
				add(paint("36", clip(r.Value, w)))
				continue
			}
			if disk {
				meter(r)
			}
		}
	}
	lines := height - 4
	limit := max(0, len(body)-lines)
	d.Offset = min(limit, max(0, d.Offset))
	body = body[d.Offset:min(len(body), d.Offset+lines)]
	footer := "p pause   d disks   j/k scroll   r refresh   q quit"
	if w < 55 {
		footer = "p pause  d disk  j/k move  q quit"
	}
	if d.Paused {
		footer = strings.Replace(footer, "pause", "play ", 1)
	}
	if d.DiskOnly {
		footer = strings.Replace(footer, "disk", "main", 1)
		footer = strings.Replace(footer, "mains", "main ", 1)
	}
	if limit > 0 && w >= 68 {
		footer += fmt.Sprintf("   %d/%d", d.Offset+1, limit+1)
	}
	return home + head + "\033[K\r\n\033[K\r\n" + strings.Join(body, "\033[K\r\n") + "\033[K\r\n\033[K\r\n" + orange(footer) + "\033[J"
}
func wrapDetails(v string, n int) []string {
	var result []string
	line := ""
	for _, part := range strings.Split(v, " | ") {
		if len(line)+len(part)+3 > n && line != "" {
			result = append(result, line)
			line = ""
		}
		if line != "" {
			line += " | "
		}
		line += clip(part, n)
	}
	return append(result, line)
}
