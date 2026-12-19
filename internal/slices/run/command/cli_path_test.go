package command_test

import (
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/slices/run/command"
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

func ready() *rf.Approval {
	return &rf.Approval{View: approval.View{Status: "matching", Inspection: af.Ready(), Candidate: approval.Candidate{Project: "p", Canonical: "selected"}, Record: approval.Record{Generation: "1"}}}
}

func TestAFailedUpOrCheckExitsOneWithItsOwnRule(t *testing.T) {
	for _, outcome := range []session.Outcome{session.UpFailed, session.CheckFailed, session.CredentialRefused} {
		r := &rf.Runner{Result: session.RunResult{Result: session.Result{Outcome: outcome, Reference: "itos-container.run=x", Cleanup: session.Complete}}}
		var out, errout strings.Builder
		c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: r}
		code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
		if code != 1 || out.Len() != 0 || !strings.Contains(errout.String(), "run."+string(outcome)) || strings.Contains(errout.String(), "cleanup-") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", outcome, code, out.String(), errout.String())
		}
	}
}

func TestTTYIsRefusedBeforeApprovalOrRunner(t *testing.T) {
	a, r := ready(), &rf.Runner{}
	var out, errout strings.Builder
	c := command.CLI{TTY: true, Args: []string{"--", "probe"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: r}
	code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
	if code != 2 || out.Len() != 0 || !strings.Contains(errout.String(), "run.tty-unsupported") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errout.String())
	}
	if a.Inspections != 0 || a.Selections != 0 || len(r.Argv) != 0 {
		t.Error("--tty reached preflight or the runner")
	}
}

func TestASocketCheckoutRefusalExitsOneWithTheIsolationRule(t *testing.T) {
	r := &rf.Runner{Result: session.RunResult{Result: session.Result{Outcome: session.IsolationUnverified}}}
	var out, errout strings.Builder
	c := command.CLI{Args: []string{"--", "probe"}, Approval: ready(), Snapshots: &af.Snapshots{}, Runner: r}
	code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
	if code != 1 || out.Len() != 0 || !strings.Contains(errout.String(), "run.isolation-unverified") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errout.String())
	}
}
