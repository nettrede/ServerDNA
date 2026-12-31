package main

import (
	"syscall"
	"unsafe"
)

func terminal() (int, bool) {
	var size [4]uint16
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, 1, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size)))
	if err != 0 || size[1] == 0 {
		return 88, false
	}
	return int(size[1]), true
}
