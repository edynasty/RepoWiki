//go:build windows

package hooks

import (
	"os/exec"
	"syscall"
)

const detachedProcess = 0x00000008

// detach starts the process without a console, in its own process group.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | detachedProcess}
}
