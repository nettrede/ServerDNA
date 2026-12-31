package main

import (
	"fmt"
	"os"
	"os/signal"
	"serverdna/serverdna/collect"
	"serverdna/serverdna/report"
	"syscall"
	"time"
	"unsafe"
)

func ttyMode(op uintptr, t *syscall.Termios) bool {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, 0, op, uintptr(unsafe.Pointer(t)))
	return e == 0
}

func live(redact, color bool) int {
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGWINCH, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGTSTP)
	defer signal.Stop(signals)
	var original syscall.Termios
	if !ttyMode(syscall.TCGETS, &original) {
		fmt.Fprintln(os.Stderr, "Interactive input required.")
		return 2
	}
	mode := original
	mode.Lflag &^= syscall.ICANON | syscall.ECHO
	mode.Cc[syscall.VMIN] = 1
	mode.Cc[syscall.VTIME] = 0
	if !ttyMode(syscall.TCSETS, &mode) {
		return 1
	}
	defer ttyMode(syscall.TCSETS, &original)
	fmt.Print("\033[?1049h\033[?25l")
	defer fmt.Print("\033[0m\033[?25h\033[?1049l")
	keys := make(chan byte, 4)
	go func() {
		defer close(keys)
		var b [1]byte
		for {
			n, err := os.Stdin.Read(b[:])
			if n > 0 {
				keys <- b[0]
			}
			if err != nil {
				return
			}
		}
	}()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	samples := make(chan report.Report, 1)
	var deadline <-chan time.Time
	request := func() {
		if deadline != nil {
			return
		}
		deadline = time.After(5 * time.Second)
		go func() {
			r := collect.Collect("hardware", redact, version)
			r.Normalize()
			samples <- r
		}()
	}
	var view report.Dashboard
	request()
	for {
		var sz [4]uint16
		syscall.Syscall(syscall.SYS_IOCTL, 1, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&sz)))
		if _, err := fmt.Print(view.Frame(int(sz[1]), int(sz[0]), color)); err != nil {
			return 1
		}
		select {
		case sig := <-signals:
			if sig != syscall.SIGWINCH {
				return 0
			}
		case key, ok := <-keys:
			if !ok || key == 'q' || key == 'Q' || key == 3 {
				return 0
			}
			switch key {
			case 'p', ' ':
				view.Paused = !view.Paused
				if !view.Paused {
					request()
				}
			case 'd':
				view.DiskOnly = !view.DiskOnly
				view.Offset = 0
			case 'j':
				view.Offset++
			case 'k':
				view.Offset = max(0, view.Offset-1)
			case 'r':
				if !view.Paused {
					request()
				}
			}
		case r := <-samples:
			deadline = nil
			if !view.Paused {
				view.Update(r)
			}
		case <-ticker.C:
			if !view.Paused {
				request()
			}
		case <-deadline:
			fmt.Fprintln(os.Stderr, "Sampling timed out.")
			return 1
		}
	}
}
