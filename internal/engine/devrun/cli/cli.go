// Package cli runs the devcontainer CLI found on the process's own PATH for a run:
// built environment, standard input only when it is a pipe, a socket or a file, and a process group killed with the call.
// Scenarios answer for it with features/testdata/devcontainer, which takes any
// arguments: try a changed call against the real CLI.
package cli

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// CLI is the product's devcontainer CLI.
type CLI struct {
	// Getenv reads the product's own environment; nil is os.Getenv.
	Getenv func(string) string
}

var _ port.CLI = CLI{}

// Run starts the CLI with call's arguments from "/", with PATH and HOME as the
// product has them and DOCKER_HOST the engine it inspected: nothing else reaches
// it, so what was approved is what runs.
func (c CLI) Run(ctx context.Context, call port.Call) port.Result {
	getenv := c.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	program, err := lookPath("devcontainer", getenv("PATH"))
	if err != nil {
		return port.Result{Code: -1, Err: port.ErrUnavailable}
	}
	cmd := exec.CommandContext(ctx, program, call.Args...) // #nosec G204 -- the person's pinned CLI with arguments the run built.
	cmd.Dir, cmd.Env = "/", append(environment(getenv, call.Endpoint), callerOwn(call.Env)...)
	cmd.Stdout, cmd.Stderr = writer(call.Out), writer(call.Err)
	cmd.Stdin = stdin(call.In)
	confine(cmd)
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return port.Result{Code: -1, Err: port.ErrUnavailable}
	}
	_ = cmd.Wait()
	return port.Result{Code: cmd.ProcessState.ExitCode()}
}

// stdin is the call's input when it is a pipe, a socket or a regular file, handed on as the same
// descriptor so the command reads it as it arrives (slice-105). A socket is what a Node caller's stdio
// "pipe" is on Linux (slice-116). A terminal, a closed descriptor, /dev/null, no
// input and any other reader give nil, which the process reads as /dev/null.
func stdin(in port.Reader) io.Reader {
	file, ok := in.(*os.File)
	if !ok || file == nil {
		return nil
	}
	info, err := file.Stat()
	if err != nil || (info.Mode()&(os.ModeNamedPipe|os.ModeSocket) == 0 && !info.Mode().IsRegular()) {
		return nil
	}
	return file
}

func writer(w port.Writer) io.Writer {
	if w == nil {
		return io.Discard
	}
	return w
}

// environment is built from nothing: PATH and HOME as the product has them, the engine endpoint
// the product inspected, and BUILDX_NO_DEFAULT_ATTESTATIONS=1. Without that a Docker engine with
// the containerd image store gives every build a provenance attestation whose build reference and
// time are part of the image's identity, so the features image the CLI builds under a stable tag
// got a new ID on every run although its configuration and layers were the same (measured with
// Docker 29.10 and the containerd snapshotter).
func environment(getenv func(string) string, endpoint string) []string {
	env := []string{"BUILDX_NO_DEFAULT_ATTESTATIONS=1"}
	for _, name := range []string{"PATH", "HOME"} {
		if value := getenv(name); value != "" {
			env = append(env, name+"="+value)
		}
	}
	if endpoint != "" {
		env = append(env, "DOCKER_HOST="+endpoint)
	}
	return env
}

// owned are the names the product sets for every call. An entry of a call's own environment with one
// of them is dropped, so a variable a caller passes can never replace what the product gave the CLI.
var owned = []string{"BUILDX_NO_DEFAULT_ATTESTATIONS", "PATH", "HOME", "DOCKER_HOST"}

// callerOwn is the call's environment entries that do not name a variable the product owns.
func callerOwn(entries []string) []string {
	var out []string
	for _, entry := range entries {
		if name, _, _ := strings.Cut(entry, "="); !slices.Contains(owned, name) {
			out = append(out, entry)
		}
	}
	return out
}

// lookPath finds name on path, as the person's own shell would, without the
// current directory.
func lookPath(name, path string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}
