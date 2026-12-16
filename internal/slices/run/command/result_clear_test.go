package command_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/slices/run/command"
	"github.com/donvargax/itos-container/internal/slices/run/port"
)

// clearing is a result destination that counts how often it was cleared, and whether the command
// had started when it was. Its Open completes only once release is closed, when it blocks.
type clearing struct {
	blocks   bool
	release  chan struct{}
	clears   int
	clearErr error
}

func (c *clearing) Open(string) (port.ResultFile, error) {
	if c.blocks {
		<-c.release
	}
	return c, nil
}
func (c *clearing) Write(port.Result) error { return nil }
func (c *clearing) Close() error            { return nil }
func (c *clearing) Clear() error            { c.clears++; return c.clearErr }

// clearWatcher is a run whose command records whether the destination was cleared before it began.
type clearWatcher struct {
	results *clearing
	cleared int
}

func (w *clearWatcher) Run(context.Context, approval.Durable, []string, session.Streams) session.RunResult {
	w.cleared = w.results.clears
	return session.RunResult{Started: true, Exited: true, Result: session.Result{Cleanup: session.Complete}}
}

// The caller must not read the previous run's result once this run has accepted the destination and
// begun: the destination is cleared after it is accepted, and before the command starts.
func TestTheAcceptedDestinationIsClearedOnceBeforeTheCommandStarts(t *testing.T) {
	results := &clearing{}
	watcher := &clearWatcher{results: results}
	var out, errout strings.Builder
	c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: watcher, Result: resultPath, Results: results}
	if code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify}); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errout.String())
	}
	if watcher.cleared != 1 || results.clears != 1 {
		t.Errorf("cleared %d times before the command started and %d in all, want once", watcher.cleared, results.clears)
	}
}

// An open that completes after the run gave up on it only closes: it is never cleared.
func TestAnAbandonedOpenIsNeverCleared(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := &clearing{blocks: true, release: make(chan struct{})}
		var out, errout strings.Builder
		c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: &clearWatcher{results: results}, Result: resultPath, Results: results}
		start := time.Now()
		code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
		close(results.release)
		synctest.Wait()
		if code != 75 || time.Since(start) != budget.CallDuration || results.clears != 0 {
			t.Errorf("code %d after %s, cleared %d times", code, time.Since(start), results.clears)
		}
	})
}

// A destination that cannot be cleared is the same exit 3 as one that cannot be opened, and the
// command never starts.
func TestADestinationThatCannotBeClearedIsExitThreeAndNothingStarts(t *testing.T) {
	results := &clearing{clearErr: errors.New("read-only file system")}
	watcher := &clearWatcher{results: results}
	var out, errout strings.Builder
	c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: watcher, Result: resultPath, Results: results}
	code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
	if code != 3 || !strings.Contains(errout.String(), "run.result-unwritable") || watcher.cleared != 0 || results.clears != 1 {
		t.Errorf("code %d, stderr %q, cleared %d", code, errout.String(), results.clears)
	}
}
