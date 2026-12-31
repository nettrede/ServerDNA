package report

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"unicode"
)

func clean(s string) string {
	var b strings.Builder
	for _, c := range s {
		if b.Len() >= 512 {
			b.WriteString("...")
			break
		}
		if c < 32 || c > 126 && !unicode.IsLetter(c) && !unicode.IsNumber(c) && c != '·' {
			c = ' '
		}
		if c == '·' {
			c = '|'
		}
		b.WriteRune(c)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
func (r *Report) Normalize() {
	for i := range r.Sections {
		for j := range r.Sections[i].Rows {
			row := &r.Sections[i].Rows[j]
			row.Label = clean(row.Label)
			row.Value = clean(row.Value)
			if row.Value == "" {
				row.Value = "Unavailable"
			}
		}
	}
}
func (r Report) JSON(w io.Writer) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(r)
}
func (r Report) Text(w io.Writer, width int, color bool) error {
	width = max(24, min(width, 110))
	paint := func(code, v string) string {
		if !color {
			return v
		}
		return "\033[" + code + "m" + v + "\033[0m"
	}
	accent := "38;5;208;1"
	var b strings.Builder
	line := func(x string) { b.WriteString(x + "\n") }
	write := func(prefix, body string, pad int) {
		rest := []rune(body)
		for len(rest) > width-pad {
			n := width - pad
			for i := n; i > n/2; i-- {
				if rest[i] == ' ' {
					n = i
					break
				}
			}
			line(prefix + string(rest[:n]))
			rest = rest[n:]
			if len(rest) > 0 && rest[0] == ' ' {
				rest = rest[1:]
			}
			prefix = strings.Repeat(" ", pad)
		}
		line(prefix + string(rest))
	}
	if width >= 48 {
		line(paint(accent, `  \=/    ServerDNA`) + "  /  by Nettrede")
		line(paint(accent, `  /=\`) + "    Know your server.   " + r.Version)
	} else {
		line(paint(accent, "ServerDNA") + " / Nettrede")
		line(r.Version)
	}
	if r.Redacted {
		line(paint("33", "Identifiers omitted"))
	}
	number := 0
	heading := func(name string) {
		number++
		title := fmt.Sprintf("%02d  %s", number, strings.ToUpper(name))
		line("\n" + paint(accent, title) + " " + paint("90", strings.Repeat("-", max(0, width-len(title)-1))))
	}
	for _, s := range r.Sections {
		heading(s.Name)
		storage := false
		for _, v := range s.Rows {
			if s.Name == "hardware" && !storage && (v.Label == "Filesystem" || v.Label == "Storage") {
				heading("disks")
				storage = true
			}
			label := v.Label
			pad := 18
			if width < 56 || len([]rune(label)) > 16 {
				write("", label, 0)
				label = ""
				pad = 2
			}
			write(paint("1", fmt.Sprintf("%-*s", pad, label)), v.Value, pad)
			if v.Percent != nil {
				p := *v.Percent
				code := "32"
				if p >= 90 {
					code = "31"
				} else if p >= 75 {
					code = "33"
				}
				span := min(36, width-pad-10)
				filled := int(math.Round(p * float64(span) / 100))
				line(strings.Repeat(" ", pad) + paint(code, strings.Repeat("#", filled)) + paint("90", strings.Repeat("-", span-filled)) + fmt.Sprintf(" %5.1f%%", p))
			}
		}
	}
	line("\n" + paint("90", r.Time))
	_, e := io.WriteString(w, b.String())
	return e
}
