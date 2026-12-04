//go:build unix

package generate

import (
	"os/exec"
	"syscall"
)

// setProcessGroup runs the agent in its own process group so cancellation
// and timeouts also stop the tools and subprocesses it started.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
