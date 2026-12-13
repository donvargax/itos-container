package command

import (
	"context"
	"errors"

	"github.com/donvargax/itos-container/internal/cli"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/slices/run/port"
)

// codeResultUnwritable is the exit of a --result destination that cannot be opened: required
// local environment unavailable.
const codeResultUnwritable = 3

// resultFailure is a --result destination run could not open. Nothing has started.
type resultFailure struct{ err error }

func (f resultFailure) Error() string { return "run cannot open its result file: " + f.err.Error() }
func (f resultFailure) Unwrap() error { return f.err }

// record gathers what the result file says as the run goes. A nil record is a run without
// --result, and every method then does nothing.
type record struct {
	file        port.ResultFile
	problems    []port.Problem
	started     bool
	commandExit *int
}

// opened is what Results.Open returned, kept together so a late one can be closed.
type opened struct {
	file port.ResultFile
	err  error
}

// openResult opens the destination before anything else; without --result there is none. The open
// is a finite call under the call limit and ends with the host signal: a destination that never
// opens, such as a FIFO with no reader, ends the run as a timeout or a cancellation, and a file
// that opens after that is closed.
func (c CLI) openResult(ctx context.Context) (*record, error) {
	if c.Result == "" {
		return nil, nil
	}
	if c.Results == nil {
		return nil, resultFailure{errors.New("run assembly is incomplete")}
	}
	got, err := budget.Acquire(ctx, "result open", func(context.Context) opened {
		file, err := c.Results.Open(c.Result)
		return opened{file, err}
	}, func(late opened) {
		if late.file != nil {
			_ = late.file.Close()
		}
	})
	if err != nil {
		return nil, err
	}
	if got.err != nil {
		return nil, resultFailure{got.err}
	}
	// The destination is accepted: empty it, before the command starts, under the same bounds. An
	// open the run gave up on is never cleared; it only closes.
	cleared, err := budget.Acquire(ctx, "result clear", func(context.Context) error { return got.file.Clear() }, func(error) {})
	if err == nil && cleared != nil {
		err = resultFailure{cleared}
	}
	if err != nil {
		// Closed once, under the call limit and not under the run's context, so a signal that ended
		// the clear still closes the file and a close that stalls cannot hold the run.
		_, _ = budget.Call(context.Background(), "result close", func(context.Context) error { return got.file.Close() })
		return nil, err
	}
	return &record{file: got.file}, nil
}

// fail is ui.Fail, and notes the failure's problems for the result.
func (r *record) fail(ui *cli.UI, err error, withJSON bool) int {
	r.problemsOf(ui, err)
	return ui.Fail(err, withJSON)
}

func (r *record) problemsOf(ui *cli.UI, err error) {
	if r == nil {
		return
	}
	for _, p := range cli.Problems(err, ui.Classify) {
		r.problems = append(r.problems, port.Problem{Rule: p.Rule, Exit: p.Exit, Message: p.Message, Fix: p.Fix})
	}
}

// observe notes how the run ended: whether its command was invoked, the exit it was seen to
// have, and the diagnostics run reports. Started is the invocation of the command's exec; Exited
// is its observed exit, which a run killed mid-command never has.
func (r *record) observe(ui *cli.UI, result session.RunResult, failures []error) {
	if r == nil {
		return
	}
	r.started = result.Started
	if result.Exited {
		exit := result.Exit
		r.commandExit = &exit
	}
	for _, failure := range failures {
		r.problemsOf(ui, failure)
	}
}

// write is the one result of a run that exits with code, written and closed under the call limit.
// It does not follow the run's context: a signalled run still writes its 130. A file that cannot
// be written or closed in time is a line on standard error; the run's own exit stands.
func (r *record) write(ui *cli.UI, code int) {
	if r == nil {
		return
	}
	result := port.Result{Started: r.started, Exit: code, CommandExit: r.commandExit, Problems: r.problems}
	err, timed := budget.Call(context.Background(), "result write", func(context.Context) error {
		return errors.Join(r.file.Write(result), r.file.Close())
	})
	if timed != nil {
		say(ui, func() { ui.Line(cli.Message(timed, ui.Classify)) })
	} else if err != nil {
		say(ui, func() { ui.Line("run.result-unwritable: " + err.Error()) })
	}
}

// refuse reports a failure that ends the run, with the exit it classifies to, delivering the
// diagnostic as say does.
func refuse(ui *cli.UI, err error) int {
	code := cli.Code(err, ui.Classify)
	say(ui, func() { ui.Fail(err, false) })
	return code
}

// say delivers diagnostic output under the call limit, as reportRunError does: a standard error
// that blocks is abandoned, neither closed nor joined, and the run's exit stands.
func say(ui *cli.UI, deliver func()) {
	_, _ = budget.Call(context.Background(), "diagnostic output", func(context.Context) struct{} {
		deliver()
		return struct{}{}
	})
}
