//go:build windows

package generate

import "os/exec"

// setProcessGroup keeps the default: cancellation kills the agent process.
func setProcessGroup(cmd *exec.Cmd) {}
