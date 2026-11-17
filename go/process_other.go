//go:build !linux && !windows

package main

import (
	"os/exec"
	"strconv"
)

func killProcessSIGKILL(pid int) error {
	return exec.Command("kill", "-9", strconv.Itoa(pid)).Run()
}

func signalProcess0(pid int) bool {
	if pid <= 0 {
		return false
	}
	return exec.Command("kill", "-0", strconv.Itoa(pid)).Run() == nil
}
