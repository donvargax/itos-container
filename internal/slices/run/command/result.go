package command

import (
	"errors"

	"github.com/donvargax/itos-container/internal/cli"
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

// openResult opens the destination before anything else; without --result there is none.
func (c CLI) openResult() (*record, error) {
	if c.Result == "" {
		return nil, nil
	}
	if c.Results == nil {
		return nil, resultFailure{errors.New("run assembly is incomplete")}
	}
	file, err := c.Results.Open(c.Result)
	if err != nil {
		return nil, resultFailure{err}
	}
	return &record{file: file}, nil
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

// write is the one result of a run that exits with code. A file that cannot be written is a line
// on standard error; the run's own exit stands.
func (r *record) write(ui *cli.UI, code int) {
	if r == nil {
		return
	}
	if err := r.file.Write(port.Result{Started: r.started, Exit: code, CommandExit: r.commandExit, Problems: r.problems}); err != nil {
		ui.Line("run.result-unwritable: " + err.Error())
	}
}
