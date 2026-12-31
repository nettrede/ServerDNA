package report

type Report struct {
	Schema   int       `json:"schema"`
	Version  string    `json:"version"`
	Time     string    `json:"captured_utc"`
	Redacted bool      `json:"redacted"`
	Sections []Section `json:"sections"`
}
type Section struct {
	Name string `json:"name"`
	Rows []Row  `json:"rows"`
}
type Row struct {
	Label   string   `json:"label"`
	Value   string   `json:"value"`
	Percent *float64 `json:"percent,omitempty"`
}

func (s *Section) Add(k, v string) {
	if v == "" {
		v = "Unavailable"
	}
	s.Rows = append(s.Rows, Row{k, v, nil})
}
func (s *Section) Meter(k, v string, p float64) {
	if p < 0 || p > 100 {
		return
	}
	s.Rows = append(s.Rows, Row{k, v, &p})
}
