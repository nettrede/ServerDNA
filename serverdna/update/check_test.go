package update

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestVersions(t *testing.T) {
	data := []byte(`[{"tag_name":"v0.1.10-dev","prerelease":true},{"tag_name":"v0.1.9"},{"tag_name":"v0.1.8"},{"tag_name":"v3.0.0","draft":true},{"tag_name":"v9.0.0;bad"}]`)
	for _, c := range []struct {
		current, latest string
		update          bool
	}{{"0.1.8-dev", "0.1.10-dev", true}, {"0.1.9", "0.1.9", false}, {"0.1.10-dev", "0.1.10-dev", false}, {"1.0.0", "0.1.9", false}} {
		r, err := choose(c.current, data)
		if err != nil || r.Latest != c.latest || r.Available != c.update {
			t.Fatal(r, err)
		}
	}
	r, e := choose("0.1.1-dev", []byte(`[{"tag_name":"v0.1.1"}]`))
	if e != nil || !r.Available {
		t.Fatal(r)
	}
}
func TestRequest(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
		good bool
	}{{200, `[{"tag_name":"v0.1.1-dev","prerelease":true}]`, true}, {200, "[]", false}, {200, "{", false}, {200, strings.Repeat("x", 1048577), false}, {403, "", false}, {302, "", false}} {
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != endpoint || r.Method != "GET" || r.Body != nil || len(r.Header) != 2 || r.Header.Get("Authorization") != "" {
				t.Fatal("unexpected request")
			}
			return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		_, err := fetch(client, "0.1.0-dev")
		if (err == nil) != tc.good {
			t.Fatal(tc.code, err)
		}
	}
}
