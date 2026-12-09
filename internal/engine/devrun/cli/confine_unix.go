//go:build unix

package cli

import (
	"os/exec"
	"syscall"
)

// confine puts the CLI in a process group of its own and makes the end of the call
// kill the whole group, so nothing the CLI started outlives it.
func confine(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
