package collect

import (
	"encoding/binary"
	"fmt"
	"net"
	"serverdna/serverdna/report"
	"sort"
	"strconv"
	"strings"
)

func ipv4(hex string) string {
	if len(hex) != 8 {
		return ""
	}
	n, e := strconv.ParseUint(hex, 16, 32)
	if e != nil {
		return ""
	}
	ip := make(net.IP, 4)
	binary.NativeEndian.PutUint32(ip, uint32(n))
	return ip.String()
}
func (s System) network(o *report.Section) {
	list, err := net.Interfaces()
	if err != nil || len(list) == 0 {
		o.Add("Interfaces", "")
	} else {
		o.Add("Interfaces", strconv.Itoa(len(list)))
		if s.Private {
			return
		}
		for _, it := range list[:min(len(list), 32)] {
			state := "down"
			if it.Flags&net.FlagUp != 0 {
				state = "up"
			}
			ips, e := it.Addrs()
			if e != nil {
				state += " · Addresses unavailable"
			} else {
				for _, ip := range ips[:min(len(ips), 12)] {
					state += " · " + ip.String()
				}
			}
			o.Add(it.Name, state)
			if strings.ContainsAny(it.Name, "/") || it.Name == "." || it.Name == ".." {
				continue
			}
			path := "/sys/class/net/" + it.Name + "/statistics/"
			rx, e1 := strconv.ParseUint(s.Read(path+"rx_bytes"), 10, 64)
			tx, e2 := strconv.ParseUint(s.Read(path+"tx_bytes"), 10, 64)
			if e1 == nil && e2 == nil {
				o.Add("RX / TX", size(rx)+" / "+size(tx))
			} else {
				o.Add("RX / TX", "")
			}
		}
	}
	if s.Private {
		return
	}
	count := 0
	for line := range strings.SplitSeq(s.Read("/proc/net/route"), "\n") {
		f := strings.Fields(line)
		if len(f) < 8 || count >= 32 {
			continue
		}
		dst, gw, mask := ipv4(f[1]), ipv4(f[2]), ipv4(f[7])
		if dst == "" || gw == "" || mask == "" {
			continue
		}
		if dst == "0.0.0.0" && mask == "0.0.0.0" {
			dst = "default"
		} else {
			dst += "/" + mask
		}
		if gw == "0.0.0.0" {
			gw = "on-link"
		}
		o.Add("IPv4 route", dst+" via "+gw+" · "+f[0])
		count++
	}
	if count == 0 {
		o.Add("IPv4 routes", "")
	}
	s.listeners(o)
}
func (s System) listeners(o *report.Section) {
	if s.Private {
		return
	}
	for _, proto := range []string{"tcp", "tcp6"} {
		data := s.Read("/proc/net/" + proto)
		ports := map[int]bool{}
		for line := range strings.SplitSeq(data, "\n") {
			f := strings.Fields(line)
			if len(f) < 4 || f[3] != "0A" {
				continue
			}
			_, p, ok := strings.Cut(f[1], ":")
			if !ok || len(p) != 4 {
				continue
			}
			n, e := strconv.ParseUint(p, 16, 16)
			if e == nil && n > 0 {
				ports[int(n)] = true
			}
		}
		nums := []int{}
		for n := range ports {
			nums = append(nums, n)
		}
		sort.Ints(nums)
		result := []string{}
		for _, n := range nums[:min(len(nums), 64)] {
			result = append(result, strconv.Itoa(n))
		}
		if len(nums) > 64 {
			result = append(result, fmt.Sprintf("+%d more", len(nums)-64))
		}
		if len(result) == 0 && strings.Contains(data, "local_address") {
			result = append(result, "None observed")
		}
		o.Add(strings.ToUpper(proto)+" listen", strings.Join(result, ", "))
	}
}
