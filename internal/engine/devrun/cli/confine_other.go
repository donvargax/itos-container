//go:build !unix

package cli

import "os/exec"

func confine(*exec.Cmd) {}
