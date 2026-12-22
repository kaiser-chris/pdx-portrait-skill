//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// detach starts a program in a session of its own, which the end of the
// terminal's does not end.
func detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
