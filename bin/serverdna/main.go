package main

import (
	"encoding/json"
	"fmt"
	"os"
	"serverdna/serverdna/collect"
	"serverdna/serverdna/report"
	"serverdna/serverdna/update"
	"time"
)

const version = "0.1.1-dev"
const help = `ServerDNA by Nettrede | Know your server.

Usage: serverdna [identity|hardware|disks|network|services|security|export|live|update-check] [options]

No command     Display the local overview
live           Interactive resource view (q quit, p pause, d disks, j/k scroll)
disks          Show mounted storage, capacity, usage and reserved space
export         Redacted JSON to stdout. Review before sharing.
update-check   Check GitHub for a newer version. Never installs anything.
--json         Machine-readable output
--redact       Omit identifiers, addresses, routes and listeners
--no-color     Disable ANSI styling (also respects NO_COLOR)
--version      Show build version
--help         Show this help

Only update-check contacts GitHub. No telemetry or background services.
Ordinary output may contain private data. Use --redact when sharing.`

func run(args []string) int {
	var jsonMode, redact bool
	width, tty := terminal()
	_, noColor := os.LookupEnv("NO_COLOR")
	color := tty && !noColor && os.Getenv("TERM") != "dumb"
	name := ""
	for _, arg := range args {
		switch arg {
		case "--help", "-h":
			fmt.Println(help)
			return 0
		case "--version":
			fmt.Println("ServerDNA", version)
			return 0
		case "--json":
			jsonMode = true
		case "--redact":
			redact = true
		case "--no-color":
			color = false
		case "identity", "hardware", "disks", "network", "services", "security", "export", "live", "update-check":
			if name != "" {
				fmt.Fprintln(os.Stderr, "Choose one command.")
				return 2
			}
			name = arg
		default:
			fmt.Fprintln(os.Stderr, "Unknown option or command. See serverdna --help.")
			return 2
		}
	}
	if name == "update-check" {
		r, err := update.Check(version)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Update check failed:", err)
			return 1
		}
		if jsonMode {
			if json.NewEncoder(os.Stdout).Encode(r) != nil {
				return 1
			}
			return 0
		}
		status := "Up to date"
		if r.Available {
			status = "Update available"
		} else if r.Installed != r.Latest {
			status = "Ahead of published releases"
		}
		fmt.Printf("ServerDNA / by Nettrede\n\nInstalled   %s\nLatest      %s\nStatus      %s\n", version, r.Latest, status)
		if r.Available {
			fmt.Println(r.URL)
		}
		return 0
	}
	if name == "live" {
		if jsonMode || !tty || os.Getenv("TERM") == "dumb" {
			fmt.Fprintln(os.Stderr, "Live mode requires an interactive terminal. Use --json without live for scripts.")
			return 2
		}
		return live(redact, color)
	}
	if name == "export" {
		name = ""
		jsonMode = true
		redact = true
		fmt.Fprintln(os.Stderr, "Review this report before sharing.")
	}
	done := make(chan report.Report, 1)
	go func() { done <- collect.Collect(name, redact, version) }()
	select {
	case r := <-done:
		r.Normalize()
		var e error
		if jsonMode {
			e = r.JSON(os.Stdout)
		} else {
			e = r.Text(os.Stdout, width, color)
		}
		if e != nil {
			fmt.Fprintln(os.Stderr, "Cannot write report.")
			return 1
		}
	case <-time.After(5 * time.Second):
		fmt.Fprintln(os.Stderr, "Local collection timed out.")
		return 1
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:])) }
