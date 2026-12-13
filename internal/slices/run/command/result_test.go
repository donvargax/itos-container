package command_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/slices/run/command"
	"github.com/donvargax/itos-container/internal/slices/run/port"
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

const resultPath = "result.json"

func runWithResult(args []string, runner *rf.Runner, results port.Results) (int, string, string) {
	var out, errout strings.Builder
	c := command.CLI{Args: args, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: runner, Result: resultPath, Results: results}
	code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
	return code, out.String(), errout.String()
}

func TestResultSaysTheCommandStartedAndItsExit(t *testing.T) {
	for _, exit := range []int{0, 42, 77} {
		results := &rf.Results{}
		runner := &rf.Runner{Result: session.RunResult{Started: true, Exited: true, Exit: exit, Result: session.Result{Cleanup: session.Complete}}}
		code, _, _ := runWithResult([]string{"--", "probe"}, runner, results)
		got := results.Written[resultPath]
		if code != exit || !got.Started || got.Exit != exit || got.CommandExit == nil || *got.CommandExit != exit || len(got.Problems) != 0 {
			t.Errorf("exit %d: code %d, result %+v", exit, code, got)
		}
	}
}

func TestResultKeepsTheCommandExitBesideARunProblem(t *testing.T) {
	results := &rf.Results{}
	runner := &rf.Runner{Result: session.RunResult{Started: true, Exited: true, Exit: 0, Result: session.Result{Reference: "itos-container.run=x", Cleanup: session.Incomplete}}}
	code, _, errout := runWithResult([]string{"--", "probe"}, runner, results)
	got := results.Written[resultPath]
	if code != 75 || got.Exit != 75 || got.CommandExit == nil || *got.CommandExit != 0 || len(got.Problems) != 1 || got.Problems[0].Rule != "run.cleanup-temporary" || got.Problems[0].Exit != 75 {
		t.Errorf("code %d, result %+v", code, got)
	}
	if !strings.Contains(errout, "run.cleanup-temporary") {
		t.Errorf("stderr %q", errout)
	}
}

func TestResultHasNoCommandExitWhenNoneWasObserved(t *testing.T) {
	results := &rf.Results{}
	runner := &rf.Runner{Result: session.RunResult{Started: true, Signal: "SIGINT", Result: session.Result{Cleanup: session.Complete}}}
	code, _, _ := runWithResult([]string{"--", "probe"}, runner, results)
	got := results.Written[resultPath]
	if code != 130 || !got.Started || got.Exit != 130 || got.CommandExit != nil || len(got.Problems) != 1 || got.Problems[0].Rule != "run.cancelled" {
		t.Errorf("code %d, result %+v", code, got)
	}
}

func TestResultSaysNotStartedForARefusalBeforeTheCommand(t *testing.T) {
	results := &rf.Results{}
	runner := &rf.Runner{Result: session.RunResult{Result: session.Result{Outcome: session.UpFailed, Reference: "itos-container.run=x", Cleanup: session.Complete}}}
	code, _, _ := runWithResult([]string{"--", "probe"}, runner, results)
	got := results.Written[resultPath]
	if code != 1 || got.Started || got.Exit != 1 || got.CommandExit != nil || len(got.Problems) != 1 || got.Problems[0].Rule != "run.up-failed" {
		t.Errorf("code %d, result %+v", code, got)
	}
}

func TestResultIsWrittenForARefusedInvocation(t *testing.T) {
	results := &rf.Results{}
	runner := &rf.Runner{}
	code, out, errout := runWithResult(nil, runner, results)
	got := results.Written[resultPath]
	if code != 2 || got.Started || got.Exit != 2 || len(got.Problems) != 1 || got.Problems[0].Rule != "run.command-required" || got.Problems[0].Exit != 2 {
		t.Errorf("code %d, result %+v", code, got)
	}
	if out != "" || !strings.Contains(errout, "requires a nonempty command after --") {
		t.Errorf("stdout %q, stderr %q", out, errout)
	}
}

func TestADestinationThatCannotOpenIsExitThreeAndNothingStarts(t *testing.T) {
	results := &rf.Results{Unopenable: map[string]bool{resultPath: true}}
	a := ready()
	runner := &rf.Runner{}
	var out, errout strings.Builder
	c := command.CLI{Args: []string{"--", "probe"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: runner, Result: resultPath, Results: results}
	code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
	if code != 3 || !strings.Contains(errout.String(), "run.result-unwritable") || out.Len() != 0 {
		t.Errorf("code %d, stdout %q, stderr %q", code, out.String(), errout.String())
	}
	if a.Inspections != 0 || len(runner.Argv) != 0 || len(results.Written) != 0 {
		t.Error("run went on after the result destination failed to open")
	}
}

func TestAResultFlagWithoutAnAdapterIsExitThree(t *testing.T) {
	code, _, errout := runWithResult([]string{"--", "probe"}, &rf.Runner{}, nil)
	if code != 3 || !strings.Contains(errout, "run.result-unwritable") {
		t.Errorf("code %d, stderr %q", code, errout)
	}
}

type failingWrite struct{}

func (failingWrite) Open(string) (port.ResultFile, error) { return failingWrite{}, nil }
func (failingWrite) Write(port.Result) error              { return errors.New("disk full") }
func (failingWrite) Close() error                         { return nil }
func (failingWrite) Clear() error                         { return nil }

func TestAResultThatCannotBeWrittenIsALineAndKeepsTheRunsExit(t *testing.T) {
	runner := &rf.Runner{Result: session.RunResult{Started: true, Exited: true, Exit: 42, Result: session.Result{Cleanup: session.Complete}}}
	code, _, errout := runWithResult([]string{"--", "probe"}, runner, failingWrite{})
	if code != 42 || !strings.Contains(errout, "run.result-unwritable: disk full") {
		t.Errorf("code %d, stderr %q", code, errout)
	}
}

func TestWithoutTheFlagNothingIsOpened(t *testing.T) {
	results := &rf.Results{}
	var out, errout strings.Builder
	c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: &rf.Runner{Result: session.RunResult{Started: true, Exited: true, Result: session.Result{Cleanup: session.Complete}}}, Results: results}
	if code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify}); code != 0 || len(results.Opened) != 0 {
		t.Errorf("code %d, opened %v", code, results.Opened)
	}
}
