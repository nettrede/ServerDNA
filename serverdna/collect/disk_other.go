//go:build !linux

package collect

import "serverdna/serverdna/report"

func (s System) disks(o *report.Section) { o.Add("Storage", "") }
