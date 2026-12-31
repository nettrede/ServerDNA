package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestFormats(t *testing.T) {
	s := Section{Name: "hardware"}
	s.Add("label", "\x1b[31m\nunsafe\u202e")
	s.Meter("RAM", strings.Repeat("x", 200), 92)
	r := Report{Schema: 1, Version: "0.1.0-dev", Sections: []Section{s}}
	r.Normalize()
	var b bytes.Buffer
	for _, w := range []int{24, 42, 80, 110} {
		b.Reset()
		if err := r.Text(&b, w, false); err != nil {
			t.Fatal(err)
		}
		if strings.ContainsAny(b.String(), "\x1b\u202e") {
			t.Fatal("unsafe controls")
		}
		for _, line := range strings.Split(b.String(), "\n") {
			if len(line) > w {
				t.Errorf("%d: %q", w, line)
			}
		}
	}
	b.Reset()
	if r.JSON(&b) != nil || !json.Valid(b.Bytes()) || !strings.Contains(b.String(), "\"percent\": 92") {
		t.Fatal(b.String())
	}
}

func TestDiskNumbering(t *testing.T) {
	for _, label := range []string{"Filesystem", "Storage"} {
		r := Report{Sections: []Section{{Name: "identity"}, {Name: "hardware", Rows: []Row{{Label: label}, {Label: label}}}, {Name: "network"}, {Name: "services"}, {Name: "security"}}}
		var b bytes.Buffer
		if err := r.Text(&b, 80, false); err != nil {
			t.Fatal(err)
		}
		for _, heading := range []string{"01  IDENTITY", "02  HARDWARE", "03  DISKS", "04  NETWORK", "05  SERVICES", "06  SECURITY"} {
			if strings.Count(b.String(), heading) != 1 {
				t.Fatal(b.String())
			}
		}
	}
}
