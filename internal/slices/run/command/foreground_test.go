package command_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/slices/run/command"
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

func TestForegroundExitPrecedenceAndSeparateDiagnostics(t *testing.T) {
	for _, exit := range []int{0, 1, 2, 3, 7, 70, 75} {
		for _, tc := range []struct {
			outcome session.Outcome
			code    int
			cause   string
		}{
			{session.Complete, 0, ""},
			{session.Refused, 1, "ownership"},
			{session.Unsafe, 1, "ownership"},
			{session.Invalid, 2, "configuration"},
			{session.ConfigurationInvalid, 2, "configuration"},
			{session.EnvironmentMissing, 3, "environment"},
			{session.IdentityFailed, 70, "internal"},
			{session.Outcome("private-unclassified-failure"), 70, "internal"},
			{session.IntentWrite, 75, "temporary"},
			{session.OwnershipWrite, 75, "temporary"},
			{session.CompletionWrite, 75, "temporary"},
			{session.Uncertain, 75, "temporary"},
			{session.Incomplete, 75, "temporary"},
			{session.IsolationInspection, 75, "temporary"},
			{session.ExecutionFailed, 75, "temporary"},
		} {
			cleanup := tc.outcome
			a := &rf.Approval{View: approval.View{Status: "matching", Inspection: af.Ready(), Candidate: approval.Candidate{Project: "p", Fingerprint: "hash", Canonical: "selected"}, Record: approval.Record{Generation: "1"}}}
			r := &rf.Runner{Result: session.RunResult{Result: session.Result{Reference: "intents/safe.json", Cleanup: cleanup}, Exited: true, Exit: exit}, Output: []byte("out\x00\xff"), ErrorOutput: []byte("err\x00\xfe")}
			var out, errout strings.Builder
			c := command.CLI{Args: []string{"--", "probe", "", "two words", "--json"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: r}
			code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
			want := exit
			if exit == 0 {
				want = tc.code
			}
			if code != want || out.String() != "out\x00\xff" || !strings.HasPrefix(errout.String(), "err\x00\xfe") {
				t.Fatalf("%d/%s: exit=%d out=%q err=%q", exit, cleanup, code, out.String(), errout.String())
			}
			if !slices.Equal(r.Argv, c.Args[1:]) || r.Frozen.Frozen.Settings != "selected" {
				t.Fatal("handoff changed")
			}
			if (cleanup != session.Complete) != strings.Contains(errout.String(), "run.cleanup-") {
				t.Fatal("lost cleanup outcome")
			}
			if (tc.cause != "" && !strings.Contains(errout.String(), "run.cleanup-"+tc.cause+" ")) || strings.Contains(errout.String(), "private-unclassified-failure") {
				t.Fatal("lost cleanup cause or exposed raw adapter failure", errout.String())
			}
		}
	}
}

func TestForegroundProxyFailurePreservesWorkloadExitAndCleanup(t *testing.T) {
	for _, outcome := range []session.Outcome{session.ProxyFailed, session.ProxyExited} {
		for _, tc := range []struct {
			name       string
			exited     bool
			exit, code int
		}{
			{"unobserved workload exit", false, 17, 1},
			{"successful workload", true, 0, 1},
			{"failed workload", true, 17, 17},
		} {
			t.Run(string(outcome)+"/"+tc.name, func(t *testing.T) {
				a := &rf.Approval{View: approval.View{Status: "matching", Inspection: af.Ready(), Candidate: approval.Candidate{Project: "p", Canonical: "selected"}, Record: approval.Record{Generation: "1"}}}
				r := &rf.Runner{Result: session.RunResult{
					Result: session.Result{Outcome: outcome, Reference: "intents/safe.json", Cleanup: session.Incomplete},
					Exited: tc.exited, Exit: tc.exit,
				}}
				var out, errout strings.Builder
				c := command.CLI{Args: []string{"--", "probe"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: r}
				code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
				if code != tc.code || out.Len() != 0 {
					t.Fatalf("exit = %d, want %d; stdout = %q; stderr = %q", code, tc.code, out.String(), errout.String())
				}
				for _, rule := range []string{"run." + string(outcome), "run.cleanup-temporary"} {
					if !strings.Contains(errout.String(), rule) {
						t.Fatalf("missing %s diagnostic: %s", rule, errout.String())
					}
				}
				if strings.Contains(errout.String(), "run.workload-exit-unknown") {
					t.Fatal("unknown-exit fallback obscured the proxy failure", errout.String())
				}
			})
		}
	}
}

func TestForegroundStartupFailureWinsOverCleanup(t *testing.T) {
	a := &rf.Approval{View: approval.View{Status: "matching", Inspection: af.Ready(), Candidate: approval.Candidate{Project: "p", Canonical: "selected"}, Record: approval.Record{Generation: "1"}}}
	r := &rf.Runner{Result: session.RunResult{Result: session.Result{Outcome: session.IsolationUnverified, Reference: "intents/safe.json", Cleanup: session.Incomplete}}}
	var out, errout strings.Builder
	c := command.CLI{Args: []string{"--", "probe"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: r}
	if code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify}); code != 1 || !strings.Contains(errout.String(), "run.isolation-unverified") || !strings.Contains(errout.String(), "run.cleanup-temporary") {
		t.Fatal(code, errout.String())
	}
	a.View.Status = "missing"
	r.Argv = nil
	if code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify}); code != 1 || r.Argv != nil {
		t.Fatal("started without approval")
	}
}

func TestUnknownExitDoesNotReplaceOtherFailures(t *testing.T) {
	for _, tc := range []struct {
		outcome session.Outcome
		cleanup session.Outcome
		code    int
		rule    string
	}{
		{"", session.Complete, 75, "run.workload-exit-unknown"},
		{session.ExecutionFailed, session.Complete, 75, "run.execution-unavailable"},
		{session.IsolationUnverified, session.Complete, 1, "run.isolation-unverified"},
		{session.Refused, session.Complete, 1, "run.ownership-refused"},
		{session.EnvironmentMissing, session.Complete, 3, "run.engine-environment-missing"},
		{"", session.Incomplete, 75, "run.cleanup-temporary"},
		{"", session.Refused, 1, "run.cleanup-ownership"},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			a := &rf.Approval{View: approval.View{Status: "matching", Inspection: af.Ready(), Candidate: approval.Candidate{Project: "p", Canonical: "selected"}, Record: approval.Record{Generation: "1"}}}
			// A numeric value without Exited is not an observed child result.
			r := &rf.Runner{Result: session.RunResult{Result: session.Result{Reference: "intents/safe.json", ID: strings.Repeat("a", 64), Outcome: tc.outcome, Cleanup: tc.cleanup}, Exit: 7}}
			var out, errout strings.Builder
			c := command.CLI{Args: []string{"--", "probe"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: r}
			code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout, Classify: command.Classify})
			if code != tc.code || out.Len() != 0 || !strings.Contains(errout.String(), tc.rule) {
				t.Fatal(code, out.String(), errout.String())
			}
			if tc.rule != "run.workload-exit-unknown" && strings.Contains(errout.String(), "run.workload-exit-unknown") {
				t.Fatal("unknown-result fallback replaced an existing failure", errout.String())
			}
		})
	}
}
