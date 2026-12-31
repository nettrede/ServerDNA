package collect

import (
	"fmt"
	"serverdna/serverdna/report"
	"strings"
	"syscall"
)

func (s System) disks(o *report.Section) {
	n := 0
	seen := map[string]bool{}
	for line := range strings.SplitSeq(s.Read("/proc/self/mounts"), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || n >= 24 {
			continue
		}
		switch f[2] {
		case "ext2", "ext3", "ext4", "xfs", "btrfs", "vfat", "f2fs", "zfs":
		case "overlay":
			if f[1] != "/" {
				continue
			}
		default:
			continue
		}
		path := strings.NewReplacer(`\040`, " ", `\134`, "\\").Replace(f[1])
		// Docker injects these files as individual mounts on the same backing disk.
		switch path {
		case "/etc/hostname", "/etc/hosts", "/etc/resolv.conf":
			continue
		}
		if !strings.HasPrefix(path, "/") || seen[path] {
			continue
		}
		seen[path] = true
		n++
		var st syscall.Statfs_t
		label := "Disk " + path
		switch path {
		case "/":
			label = "Root /"
		case "/boot":
			label = "Boot /boot"
		case "/boot/efi":
			label = "EFI /boot/efi"
		}
		if s.Private && path != "/" {
			label = fmt.Sprintf("Volume %d", n)
		}
		source := f[2]
		if f[2] == "overlay" {
			source = "overlay | shared backing storage"
		} else if !s.Private && strings.HasPrefix(f[0], "/dev/") {
			source += " | " + f[0]
		}
		o.Add("Filesystem", source)
		if syscall.Statfs(path, &st) != nil || st.Bsize <= 0 || st.Bfree > st.Blocks || st.Bavail > st.Bfree || st.Blocks > ^uint64(0)/uint64(st.Bsize) {
			o.Add(label, "")
			continue
		}
		b := uint64(st.Bsize)
		total, used, avail, reserved := st.Blocks*b, (st.Blocks-st.Bfree)*b, st.Bavail*b, (st.Bfree-st.Bavail)*b
		if total == 0 {
			o.Add(label, "")
			continue
		}
		detail := fmt.Sprintf("%s total | %s used | %s available", size(total), size(used), size(avail))
		if reserved > 0 {
			detail += " | " + size(reserved) + " reserved"
		}
		o.Meter(label, detail, float64(used)*100/float64(total))
	}
	if n == 0 {
		o.Add("Storage", "")
	}
}
