//go:build unix

package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// A descendant that keeps the copied output streams open after the CLI has exited must not hold the
// call: Run returns once the drain deadline (cmd.WaitDelay) passes, with the CLI's own output and
// exit code. Without that deadline Wait would block until the descendant closes its streams.
func TestRunReturnsAfterTheCLIExitsWhileADescendantStillHoldsItsStreams(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	getenv := program(t, `echo early; echo early-err >&2; sleep 60 & echo $! > `+pidFile+`; exit 3`)
	var out, errs bytes.Buffer
	finished := make(chan port.Result, 1)
	start := time.Now()
	go func() {
		finished <- CLI{Getenv: getenv}.Run(context.Background(), port.Call{Out: &out, Err: &errs})
	}()
	// Whatever happens, the descendant dies with the test, so nothing outlives it and a Run blocked on
	// its streams is released.
	t.Cleanup(func() {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	var got port.Result
	select {
	case got = <-finished:
	case <-time.After(20 * time.Second):
		t.Fatal("Run was still waiting for the descendant's streams 20 seconds after the CLI exited")
	}
	elapsed := time.Since(start)
	if got.Code != 3 || got.Err != nil {
		t.Errorf("result = %+v, want the CLI's own exit code 3", got)
	}
	if out.String() != "early\n" || errs.String() != "early-err\n" {
		t.Errorf("output %q and %q, want the CLI's own lines", out.String(), errs.String())
	}
	// The stream was still held when Run returned: the descendant is alive, and Run waited for the
	// drain deadline instead of returning the moment the CLI exited.
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the CLI did not record its descendant: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, 0); err != nil {
		t.Errorf("the descendant was gone when Run returned (%v), so it held nothing", err)
	}
	if elapsed < time.Second || elapsed > 15*time.Second {
		t.Errorf("Run returned after %v, want about the 2 second drain deadline", elapsed)
	}
}
