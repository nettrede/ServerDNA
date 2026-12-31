// Package update checks public release metadata only on explicit request.
package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://api.github.com/repos/nettrede/ServerDNA/releases?per_page=30"
const base = "https://github.com/nettrede/ServerDNA/releases/tag/v"

type Result struct {
	Installed string `json:"installed"`
	Latest    string `json:"latest"`
	Available bool   `json:"update_available"`
	URL       string `json:"release_url"`
}
type release struct {
	Tag     string `json:"tag_name"`
	Draft   bool   `json:"draft"`
	Preview bool   `json:"prerelease"`
}

var pattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(-dev)?$`)

type number [4]int

func parse(v string) (number, bool) {
	parts := pattern.FindStringSubmatch(v)
	var n number
	if parts == nil {
		return n, false
	}
	for i := 0; i < 3; i++ {
		n[i], _ = strconv.Atoi(parts[i+1])
	}
	if parts[4] == "" {
		n[3] = 1
	}
	return n, true
}
func (a number) newer(b number) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}
func choose(current string, data []byte) (Result, error) {
	installed, ok := parse(current)
	if !ok {
		return Result{}, errors.New("invalid installed version")
	}
	var items []release
	if json.Unmarshal(data, &items) != nil {
		return Result{}, errors.New("invalid release metadata")
	}
	var best number
	var latest string
	for _, r := range items {
		if r.Draft || !strings.HasPrefix(r.Tag, "v") {
			continue
		}
		v := r.Tag[1:]
		n, valid := parse(v)
		if !valid || installed[3] == 1 && (r.Preview || n[3] == 0) {
			continue
		}
		if latest == "" || n.newer(best) {
			best = n
			latest = v
		}
	}
	if latest == "" {
		return Result{}, errors.New("no compatible release found")
	}
	return Result{current, latest, best.newer(installed), base + latest}, nil
}
func Check(current string) (Result, error) {
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return fetch(client, current)
}
func fetch(c *http.Client, current string) (Result, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", "ServerDNA-update-check")
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := c.Do(req)
	if err != nil {
		return Result{}, errors.New("cannot reach GitHub within the time limit or verify HTTPS")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return Result{}, fmt.Errorf("GitHub HTTP %d. Try again later", res.StatusCode)
	}
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(data) > limit {
		return Result{}, errors.New("incomplete or oversized response")
	}
	return choose(current, data)
}
