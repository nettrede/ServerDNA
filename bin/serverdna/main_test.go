package main

import "testing"

func TestRejectsUnexpectedArguments(t *testing.T) {
	for _, args := range [][]string{{"identity", "network"}, {"--output", "/tmp/example"}, {"--unknown"}, {"export", "services"}, {"--json", "--execute"}} {
		if run(args) != 2 {
			t.Errorf("accepted %v", args)
		}
	}
}
func TestInformation(t *testing.T) {
	for _, arg := range []string{"--version", "--help"} {
		if run([]string{arg}) != 0 {
			t.Error(arg)
		}
	}
}
