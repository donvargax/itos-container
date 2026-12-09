//go:build !unix

package devcontainer

import "os/exec"

const nonblock = 0

// confine has no process group to kill here; the deadline kills the CLI itself.
func confine(*exec.Cmd) {}
