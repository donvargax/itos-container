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
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

// stalled is a result destination whose open or write never returns until released, as a FIFO
// with no reader or a full pipe does. It records what a late return would have done.
type stalled struct {
	openBlocks, writeBlocks bool
	release                 chan struct{}
	opened, closed, wrote   chan struct{}
}

func newStalled(open, write bool) *stalled {
	return &stalled{openBlocks: open, writeBlocks: write, release: make(chan struct{}), opened: make(chan struct{}, 1), closed: make(chan struct{}, 4), wrote: make(chan struct{}, 1)}
}

func (s *stalled) Open(string) (port.ResultFile, error) {
	if s.openBlocks {
		<-s.release
	}
	s.opened <- struct{}{}
	return s, nil
}

func (s *stalled) Write(port.Result) error {
	if s.writeBlocks {
		<-s.release
	}
	s.wrote <- struct{}{}
	return nil
}

func (s *stalled) Close() error { s.closed <- struct{}{}; return nil }
func (s *stalled) Clear() error { return nil }

// stalledRun is Run, given two call limits to end: a Run that has not returned by then reports
// exit -1, so a hang is an assertion failure and not a deadlock.
func stalledRun(ctx context.Context, results port.Results, runner *rf.Runner) (int, string, string) {
	var out, errout strings.Builder
	c := command.CLI{Context: ctx, Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: runner, Result: resultPath, Results: results}
	done := make(chan int, 1)
	go func() { done <- c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify}) }()
	select {
	case code := <-done:
		return code, out.String(), errout.String()
	case <-time.After(2 * budget.CallDuration):
		return -1, "", "run did not return"
	}
}

func TestAStalledOpenEndsAtTheCallLimitWithExit75(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := newStalled(true, false)
		runner := &rf.Runner{}
		start := time.Now()
		code, _, errout := stalledRun(context.Background(), results, runner)
		if code != 75 || time.Since(start) != budget.CallDuration || !strings.Contains(errout, "run.call-timeout") || !strings.Contains(errout, "result open") || len(runner.Argv) != 0 {
			t.Errorf("code %d after %s, stderr %q, runner argv %v", code, time.Since(start), errout, runner.Argv)
		}
		close(results.release)
		synctest.Wait()
		if len(results.closed) != 1 {
			t.Errorf("a file that opened late was closed %d times, want once", len(results.closed))
		}
	})
}

func TestAnInterruptEndsAStalledOpenWithExit130(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := newStalled(true, false)
		runner := &rf.Runner{}
		ctx, cancel := context.WithCancelCause(context.Background())
		go func() { time.Sleep(time.Second); cancel(session.Interrupt{Signal: "SIGINT"}) }()
		start := time.Now()
		code, _, errout := stalledRun(ctx, results, runner)
		if code != 130 || time.Since(start) != time.Second || !strings.Contains(errout, "run.cancelled") || len(runner.Argv) != 0 {
			t.Errorf("code %d after %s, stderr %q, runner argv %v", code, time.Since(start), errout, runner.Argv)
		}
		close(results.release)
		synctest.Wait()
	})
}

func TestAStalledWriteEndsAtTheCallLimitAndKeepsTheRunsExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := newStalled(false, true)
		runner := &rf.Runner{Result: session.RunResult{Started: true, Exited: true, Exit: 42, Result: session.Result{Cleanup: session.Complete}}}
		start := time.Now()
		code, _, errout := stalledRun(context.Background(), results, runner)
		if code != 42 || time.Since(start) != budget.CallDuration || !strings.Contains(errout, "result write") {
			t.Errorf("code %d after %s, stderr %q", code, time.Since(start), errout)
		}
		close(results.release)
		synctest.Wait()
	})
}

func TestTheResultIsWrittenAfterTheRunContextWasCancelled(t *testing.T) {
	results := &rf.Results{}
	ctx, cancel := context.WithCancelCause(context.Background())
	runner := &cancellingRunner{cancel: func() { cancel(session.Interrupt{Signal: "SIGINT"}) }}
	var out, errout strings.Builder
	c := command.CLI{Context: ctx, Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: runner, Result: resultPath, Results: results}
	code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
	got := results.Written[resultPath]
	if code != 130 || !got.Started || got.Exit != 130 || got.CommandExit != nil || len(got.Problems) != 1 || got.Problems[0].Rule != "run.cancelled" {
		t.Errorf("code %d, result %+v", code, got)
	}
}

// cancellingRunner is a run whose command started and was then ended by a host signal.
type cancellingRunner struct{ cancel func() }

func (r *cancellingRunner) Run(context.Context, approval.Durable, []string, session.Streams) session.RunResult {
	r.cancel()
	return session.RunResult{Started: true, Signal: "SIGINT", Result: session.Result{Cleanup: session.Complete}}
}

// blockedSink is a standard error that takes no write until released, as a full pipe or a hung
// terminal does.
type blockedSink struct{ release chan struct{} }

func (b blockedSink) Write(p []byte) (int, error) { <-b.release; return len(p), nil }

// brokenResults opens fine and fails to write, or fails to open.
type brokenResults struct{ openFails bool }

func (b brokenResults) Open(string) (port.ResultFile, error) {
	if b.openFails {
		return nil, errors.New("no such directory")
	}
	return failingWrite{}, nil
}

// silentRunner ends with a result and writes nothing to the command's streams, which the
// blocked sink would stall: only run's own diagnostics may reach it.
type silentRunner struct{ result session.RunResult }

func (r silentRunner) Run(context.Context, approval.Durable, []string, session.Streams) session.RunResult {
	return r.result
}

func blockedDiagnosticRun(results port.Results, runner port.Runner) (code int, returned bool) {
	sink := blockedSink{make(chan struct{})}
	defer close(sink.release)
	c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: runner, Result: resultPath, Results: results}
	done := make(chan int, 1)
	go func() { done <- c.Run(&cli.UI{Stdout: &strings.Builder{}, Stderr: sink, Classify: command.Classify}) }()
	select {
	case code := <-done:
		return code, true
	case <-time.After(2 * budget.CallDuration):
		return -1, false
	}
}

func TestABlockedErrorOutputDoesNotHangAFailedResultWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runner := silentRunner{session.RunResult{Started: true, Exited: true, Exit: 42, Result: session.Result{Cleanup: session.Complete}}}
		code, returned := blockedDiagnosticRun(brokenResults{}, runner)
		if !returned || code != 42 {
			t.Errorf("returned %v with code %d, want the command's 42 after the call limit", returned, code)
		}
	})
}

func TestABlockedErrorOutputDoesNotHangAFailedResultOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		code, returned := blockedDiagnosticRun(brokenResults{openFails: true}, silentRunner{})
		if !returned || code != 3 {
			t.Errorf("returned %v with code %d, want 3 after the call limit", returned, code)
		}
	})
}
