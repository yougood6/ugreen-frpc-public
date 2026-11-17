//go:build linux

package main

import "syscall"

func killProcessSIGKILL(pid int) error {
	return syscall.Kill(pid, syscall.SIGKILL)
}

func signalProcess0(pid int) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}
