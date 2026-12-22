package main

import (
	"os/exec"
	"syscall"
)

// detachedProcess starts a program without the console of this one, which
// would close it along with itself.
const detachedProcess = 0x00000008

func detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | syscall.CREATE_NEW_PROCESS_GROUP}
}
