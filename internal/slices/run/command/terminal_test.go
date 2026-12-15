package command

import (
	"context"
	"errors"
	"fmt"
	"github.com/donvargax/itos-container/internal/cli"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	terminal "github.com/donvargax/itos-container/internal/engine/terminal/port"
	tf "github.com/donvargax/itos-container/internal/engine/terminal/port/porttest"
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type lateTerminal struct {
	provider terminal.Provider
	release  <-chan struct{}
	closed   chan struct{}
}

func (p lateTerminal) Acquire(context.Context) (terminal.Lease, error) {
	<-p.release
	l, e := p.provider.Acquire(context.Background())
	return observedTerminal{Lease: l, closed: p.closed}, e
}

type observedTerminal struct {
	terminal.Lease
	closed chan struct{}
}

func (l observedTerminal) Close() terminal.Result { r := l.Lease.Close(); close(l.closed); return r }

type partialTerminal struct {
	terminal.Provider
	failure error
}

func (p partialTerminal) Acquire(ctx context.Context) (terminal.Lease, error) {
	lease, err := p.Provider.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	return lease, p.failure
}

func TestTerminalAcquisitionRestoresPartialLeaseOnError(t *testing.T) {
	fake := &tf.Fake{Size: terminal.Dimensions{Columns: 113, Rows: 37}, State: 9}
	before := fake.Snapshot()
	failure := &terminal.Failure{Kind: terminal.AcquisitionFailed}
	lease, err := acquireTerminal(t.Context(), partialTerminal{fake, failure})
	if lease != nil || !errors.Is(err, failure) || fake.Snapshot() != before {
		t.Fatalf("partial acquisition returned lease %v, error %v, terminal state %v", lease, err, fake.Snapshot())
	}
}

func TestTerminalAcquisitionRefusesAlreadyCancelledStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	fake := &tf.Fake{Size: terminal.Dimensions{Columns: 113, Rows: 37}}
	lease, err := acquireTerminal(ctx, fake)
	if lease != nil || !errors.Is(err, context.Canceled) || fake.Raw() {
		t.Fatalf("cancelled acquisition returned lease %v, error %v, raw %t", lease, err, fake.Raw())
	}
}

func TestTerminalAcquisitionFailureClosesLateLeaseBeforeReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fake := &tf.Fake{Size: terminal.Dimensions{Columns: 113, Rows: 37}}
		release, closed := make(chan struct{}), make(chan struct{})
		go func() {
			// The acquisition finishes after the finite call budget expires.
			time.Sleep(15 * time.Second)
			close(release)
		}()
		ctx, end := budget.Start(context.Background(), time.Hour, "startup")
		defer end()
		l, err := acquireTerminal(ctx, lateTerminal{fake, release, closed})
		var failure budget.Failure
		var problems []string
		if l != nil || !errors.As(err, &failure) {
			problems = append(problems, fmt.Sprintf("late acquisition admitted: %v %v", l, err))
		}
		select {
		case <-closed:
		default:
			problems = append(problems, "acquireTerminal returned before the late lease was closed")
			// Release the acquisition this return did not join so cleanup settles.
			close(release)
		}
		synctest.Wait()
		if fake.Raw() {
			problems = append(problems, "late lease retained raw state")
		}
		if len(problems) > 0 {
			t.Fatal(strings.Join(problems, "; "))
		}
	})
}

type interruptingTerminal struct {
	cancel     context.CancelCauseFunc
	restoreErr error
}

func (p interruptingTerminal) Acquire(context.Context) (terminal.Lease, error) {
	p.cancel(session.Interrupt{Signal: "SIGINT"})
	return nil, &terminal.Failure{Kind: terminal.Cancelled, RestoreErr: p.restoreErr}
}

// Test the foreground lifecycle directly. The devcontainer CLI rejects --tty
// at invocation, before any provider is asked for a terminal.
func TestForegroundRecordsTerminalAcquisitionFailures(t *testing.T) {
	for _, tc := range []struct {
		name       string
		interrupt  bool
		restoreErr error
		code       int
		rules      []string
	}{
		{"unavailable", false, nil, 3, []string{"run.terminal-unavailable"}},
		{"interrupt", true, nil, 130, []string{"run.cancelled"}},
		{"rollback", true, errors.New("rollback failed"), 75, []string{"run.cancelled", "run.terminal-restore"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			c := CLI{TTY: true, Terminal: &tf.Fake{Invalid: terminal.AcquisitionFailed}}
			if tc.interrupt {
				c.Terminal = interruptingTerminal{cancel, tc.restoreErr}
			}
			var out, diagnostics strings.Builder
			ui := &cli.UI{Stdout: &out, Stderr: &diagnostics, Classify: Classify}
			rec := &record{}
			code := c.foreground(ctx, ui, rec, []string{"probe"})
			if code != tc.code || rec.started || rec.commandExit != nil || len(rec.problems) != len(tc.rules) || out.Len() != 0 {
				t.Fatalf("exit %d, result %+v, stdout %q", code, rec, out.String())
			}
			for i, rule := range tc.rules {
				if rec.problems[i].Rule != rule {
					t.Errorf("problem %d = %+v, want %s", i, rec.problems[i], rule)
				}
			}
		})
	}
}

func TestForegroundRecordsTerminalRestorationAfterCommandExit(t *testing.T) {
	for _, tc := range []struct {
		restoreErr error
		code       int
	}{
		{nil, 0},
		{errors.New("restore failed"), 75},
	} {
		term := &tf.Fake{Size: terminal.Dimensions{Columns: 80, Rows: 24}, RestoreError: tc.restoreErr}
		runner := &rf.Runner{Result: session.RunResult{Started: true, Exited: true, Result: session.Result{Cleanup: session.Complete}}}
		c := CLI{TTY: true, Terminal: term, Runner: runner, Approval: startupApprovalFixture(), Snapshots: &af.Snapshots{}}
		var out, diagnostics strings.Builder
		ui := &cli.UI{Stdout: &out, Stderr: &diagnostics, Classify: Classify}
		rec := &record{}
		code := c.foreground(t.Context(), ui, rec, []string{"probe"})
		if code != tc.code || !rec.started || rec.commandExit == nil || *rec.commandExit != 0 {
			t.Fatalf("exit %d, result %+v", code, rec)
		}
		if tc.restoreErr == nil && len(rec.problems) != 0 {
			t.Fatalf("successful restoration reported %+v", rec.problems)
		}
		if tc.restoreErr != nil && (len(rec.problems) != 1 || rec.problems[0].Rule != "run.terminal-restore") {
			t.Fatalf("failed restoration reported %+v", rec.problems)
		}
	}
}

func TestTerminalAcquisitionAndRollbackDiagnostics(t *testing.T) {
	if l, e := acquireTerminal(context.Background(), nil); l != nil || e == nil {
		t.Fatal("missing terminal admitted")
	}
	for _, tc := range []struct {
		kind    terminal.FailureKind
		restore bool
		code    int
		rule    string
	}{
		{terminal.InvalidTerminal, false, 2, "run.terminal-required"},
		{terminal.AcquisitionFailed, false, 3, "run.terminal-unavailable"},
		{terminal.Unsupported, false, 3, "run.terminal-unavailable"},
		{terminal.AcquisitionFailed, true, 75, "run.terminal-restore"},
	} {
		err := &terminal.Failure{Kind: tc.kind}
		if tc.restore {
			err.RestoreErr = errors.New("private rollback payload")
		}
		code, problems := Classify(err)
		if code != tc.code || problems[len(problems)-1].Rule != tc.rule {
			t.Fatal(code, problems)
		}
	}
}
