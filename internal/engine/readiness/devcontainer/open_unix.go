//go:build unix

package devcontainer

import (
	"os/exec"
	"syscall"
)

// nonblock keeps an open of a pipe from blocking.
const nonblock = syscall.O_NONBLOCK

// confine puts the CLI in a process group of its own and makes the deadline kill
// the whole group, so nothing the CLI started outlives the call.
func confine(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
