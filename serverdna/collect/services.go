package collect

import (
	"os"
	"serverdna/config"
	"serverdna/serverdna/report"
	"strconv"
	"strings"
)

func (s System) services(o *report.Section) {
	procs := map[string]bool{}
	dir, e := os.Open("/proc")
	if e == nil {
		defer dir.Close()
		names, _ := dir.Readdirnames(4096)
		for _, pid := range names {
			if _, err := strconv.ParseUint(pid, 10, 32); err == nil {
				procs[s.Read("/proc/"+pid+"/comm")] = true
			}
		}
	}
	for _, svc := range config.Catalog {
		if o.Name == "security" && !svc.Security {
			continue
		}
		state := "Unit not found"
		uncertain := false
		for _, unit := range strings.Fields(svc.Units) {
			for _, prefix := range []string{"/usr/lib/systemd/system/", "/lib/systemd/system/", "/etc/systemd/system/"} {
				if fi, e := os.Lstat(prefix + unit + ".service"); e == nil && fi.Mode().IsRegular() {
					state = "Installed · state unknown"
				} else if !os.IsNotExist(e) {
					uncertain = true
				}
			}
		}
		if state == "Unit not found" && uncertain {
			state = "Unknown"
		}
		for _, name := range strings.Fields(svc.Process) {
			if procs[name] {
				state = "Running process observed"
				break
			}
		}
		o.Add(svc.Label, state)
	}
	o.Add("Scope", "Local hints only. A process name does not prove service health or configuration.")
}
func (s System) security(o *report.Section) {
	s.services(o)
	s.listeners(o)
	reboot(o)
}

func reboot(o *report.Section) {
	if _, e := os.Stat("/run/reboot-required"); e == nil {
		o.Add("Reboot flag", "Present")
	} else if os.IsNotExist(e) {
		o.Add("Reboot flag", "Not found")
	} else {
		o.Add("Reboot flag", "")
	}
	o.Add("Notice", "Not a security audit. Local listeners do not establish external reachability.")
}
