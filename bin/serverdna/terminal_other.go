//go:build !linux

package main

func live(redact, color bool) int { return 2 }

func terminal() (int, bool) { return 88, false }
