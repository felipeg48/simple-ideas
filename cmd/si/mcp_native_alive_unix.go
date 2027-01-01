//go:build !windows

package main

import "syscall"

// processAlive reports whether a process with pid runs on this machine (one
// of another user counts).
func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
