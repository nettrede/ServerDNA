package collect

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"serverdna/serverdna/report"
	"strconv"
	"strings"
	"time"
)

type Reader func(string) string
type System struct {
	Read    Reader
	Private bool // omit identifying fields at collection time
}

func read(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return ""
	}
	return strings.TrimSpace(string(data))
}
func Collect(name string, redact bool, version string) report.Report {
	sys := System{read, redact}
	r := report.Report{Schema: 1, Version: version, Time: time.Now().UTC().Format(time.RFC3339), Redacted: redact}
	if name == "disks" {
		section := report.Section{Name: "disks"}
		sys.disks(&section)
		r.Sections = append(r.Sections, section)
		return r
	}
	for _, m := range []struct {
		name    string
		collect func(*report.Section)
	}{
		{"identity", sys.identity}, {"hardware", sys.hardware}, {"network", sys.network}, {"services", sys.services}, {"security", sys.security},
	} {
		if name != "" && name != m.name {
			continue
		}
		section := report.Section{Name: m.name}
		if name == "" && m.name == "security" {
			// The full report already includes service and listener observations.
			section.Add("Checks", "See Services for SSH, firewall and update hints. See Network for local listeners.")
			reboot(&section)
		} else {
			m.collect(&section)
		}
		r.Sections = append(r.Sections, section)
	}
	return r
}
func field(data, key, sep string) string {
	for line := range strings.SplitSeq(data, "\n") {
		k, v, ok := strings.Cut(line, sep)
		if ok && strings.TrimSpace(k) == key {
			return strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	return ""
}
func (s System) identity(o *report.Section) {
	if !s.Private {
		o.Add("Hostname", s.Read("/proc/sys/kernel/hostname"))
		zone, _ := time.Now().Zone()
		o.Add("Time zone", zone)
	}
	release := s.Read("/etc/os-release")
	if release == "" {
		release = s.Read("/usr/lib/os-release")
	}
	o.Add("Linux", field(release, "PRETTY_NAME", "="))
	o.Add("Kernel", s.Read("/proc/sys/kernel/osrelease"))
	o.Add("Architecture", runtime.GOARCH)
	up := ""
	if f := strings.Fields(s.Read("/proc/uptime")); len(f) > 0 {
		if seconds, e := strconv.ParseFloat(f[0], 64); e == nil && seconds >= 0 && seconds < 1e10 {
			n := int64(seconds)
			up = fmt.Sprintf("%dd %02dh %02dm", n/86400, n/3600%24, n/60%60)
			if !s.Private {
				o.Add("Boot (UTC)", time.Now().UTC().Add(-time.Duration(n)*time.Second).Format(time.RFC3339))
			}
		}
	}
	o.Add("Uptime", up)
	vendor, model := s.Read("/sys/class/dmi/id/sys_vendor"), s.Read("/sys/class/dmi/id/product_name")
	if !s.Private {
		o.Add("Manufacturer", vendor)
		o.Add("Model", model)
	}
	kind := "Unknown"
	for _, hint := range []string{"KVM", "VMware", "VirtualBox", "QEMU", "Virtual Machine", "Xen", "Amazon EC2", "OpenStack"} {
		if strings.Contains(strings.ToLower(vendor+" "+model), strings.ToLower(hint)) {
			kind = "Virtualization hint: " + hint
			break
		}
	}
	if s.Read("/run/systemd/container") != "" {
		kind = "Container"
	}
	o.Add("Environment", kind)
}
func size(n uint64) string {
	v := float64(n)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
		if v < 1024 {
			return fmt.Sprintf("%.1f %s", v, unit)
		}
		v /= 1024
	}
	return "Unavailable"
}
func usage(o *report.Section, k string, total, used, avail uint64) {
	if total == 0 || used > total || avail > total-used {
		o.Add(k, "")
		return
	}
	o.Meter(k, fmt.Sprintf("%s used / %s · %s available", size(used), size(total), size(avail)), float64(used)*100/float64(total))
}
func memory(o *report.Section, data string) {
	get := func(k string) (uint64, bool) {
		f := strings.Fields(field(data, k, ":"))
		if len(f) != 2 || f[1] != "kB" {
			return 0, false
		}
		n, e := strconv.ParseUint(f[0], 10, 54)
		return n * 1024, e == nil
	}
	for _, kv := range [][3]string{{"RAM", "MemTotal", "MemAvailable"}, {"Swap", "SwapTotal", "SwapFree"}} {
		total, a := get(kv[1])
		avail, b := get(kv[2])
		if !a || !b || avail > total {
			o.Add(kv[0], "")
			continue
		}
		if total == 0 && kv[0] == "Swap" {
			o.Add("Swap", "Disabled")
			continue
		}
		usage(o, kv[0], total, total-avail, avail)
	}
}
func ticks(raw string) (uint64, uint64, bool) {
	f := strings.Fields(strings.SplitN(raw, "\n", 2)[0])
	if len(f) < 5 || f[0] != "cpu" {
		return 0, 0, false
	}
	var total, idle uint64
	for i, v := range f[1:min(len(f), 9)] {
		n, e := strconv.ParseUint(v, 10, 60)
		if e != nil {
			return 0, 0, false
		}
		total += n
		if i == 3 || i == 4 {
			idle += n
		}
	}
	return total, idle, true
}
func (s System) hardware(o *report.Section) {
	start, idle, ok := ticks(s.Read("/proc/stat"))
	data := s.Read("/proc/cpuinfo")
	model := field(data, "model name", ":")
	if model == "" {
		model = field(data, "Hardware", ":")
	}
	o.Add("CPU", model)
	o.Add("Logical CPUs", strconv.Itoa(runtime.NumCPU()))
	cores := map[string]bool{}
	for block := range strings.SplitSeq(data, "\n\n") {
		id, pkg := field(block, "core id", ":"), field(block, "physical id", ":")
		if id != "" && pkg != "" {
			cores[pkg+"/"+id] = true
		}
	}
	if len(cores) > 0 {
		o.Add("Visible cores", strconv.Itoa(len(cores)))
	} else {
		o.Add("Visible cores", "")
	}
	o.Add("CPU MHz (first)", field(data, "cpu MHz", ":"))
	if f := strings.Fields(s.Read("/proc/loadavg")); len(f) >= 3 {
		o.Add("Load 1/5/15m", strings.Join(f[:3], "  "))
	} else {
		o.Add("Load 1/5/15m", "")
	}
	if ok {
		time.Sleep(150 * time.Millisecond)
		end, last, valid := ticks(s.Read("/proc/stat"))
		if valid && end > start && last >= idle && last-idle <= end-start {
			p := 100 * (1 - float64(last-idle)/float64(end-start))
			o.Meter("CPU busy", fmt.Sprintf("%.1f%%", p), p)
		} else {
			ok = false
		}
	}
	if !ok {
		o.Add("CPU busy", "")
	}
	memory(o, s.Read("/proc/meminfo"))
	s.disks(o)
}
