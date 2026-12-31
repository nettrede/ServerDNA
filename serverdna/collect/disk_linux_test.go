package collect

import (
	"serverdna/serverdna/report"
	"testing"
)

func TestSkipRemoteAndHidePaths(t *testing.T) {
	s := System{Private: true, Read: func(string) string {
		return "remote /remote nfs4 rw 0 0\nshare /private cifs rw 0 0\n/dev/x /etc/hosts ext4 rw 0 0\n/dev/x /private ext4 rw 0 0"
	}}
	var sec report.Section
	s.disks(&sec)
	if len(sec.Rows) != 2 || sec.Rows[1].Label != "Volume 1" || sec.Rows[0].Value != "ext4" {
		t.Fatal(sec)
	}
}
