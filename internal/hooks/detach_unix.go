//go:build unix

package hooks

import (
	"os/exec"
	"syscall"
)

// detach starts the process in a new session without a controlling
// terminal.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
