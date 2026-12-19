package command_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/slices/run/command"
	"github.com/donvargax/itos-container/internal/slices/run/domain"
	"github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

func TestRunReportsRefusals(t *testing.T) {
	for _, tc := range []struct {
		name    string
		request command.CLI
		code    int
		message string
		json    bool
	}{
		{"no command", command.CLI{}, 2, "run requires a nonempty command after --", false},
		{"no separator", command.CLI{Args: []string{"git", "status"}}, 2, "itos container run -- <command>", false},
		{"empty executable", command.CLI{Args: []string{"--", "", "git"}}, 2, "run requires a nonempty command after --", false},
		{"incomplete assembly", command.CLI{Args: []string{"--", "git", "--json"}}, 70, "run assembly is incomplete", false},
		{"wrapper JSON", command.CLI{JSON: true, Args: []string{"--", "git", "--no-json"}}, 2, "run does not support wrapper JSON", true},
		{"inherited JSON", command.CLI{InheritedJSON: true}, 2, "run does not support wrapper JSON", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			ui := &cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}
			if got := tc.request.Run(ui); got != tc.code {
				t.Fatalf("code = %d, want %d", got, tc.code)
			}
			if !strings.Contains(stderr.String(), tc.message) || !strings.HasPrefix(stderr.String(), "itos-container:") {
				t.Fatalf("stderr = %q", stderr.String())
			}
			if !tc.json {
				if stdout.Len() != 0 {
					t.Fatalf("unexpected stdout: %q", stdout.String())
				}
				return
			}
			var result struct {
				Schema   int           `json:"schema"`
				OK       bool          `json:"ok"`
				Problems []cli.Problem `json:"problems"`
			}
			if err := json.Unmarshal([]byte(stdout.String()), &result); err != nil {
				t.Fatal(err)
			}
			if result.Schema != 1 || result.OK || len(result.Problems) != 1 {
				t.Fatalf("incorrect refusal: %s", stdout.String())
			}
			p := result.Problems[0]
			if p.Rule != "run.json-unsupported" || p.Exit != tc.code ||
				!strings.Contains(p.Fix, "--json") || !strings.Contains(p.Fix, "ITOS_JSON=1") {
				t.Fatalf("incorrect problem: %+v", p)
			}
		})
	}
}

func TestRunRefusesEachMissingDependencyBeforePreflight(t *testing.T) {
	for _, missing := range []string{"approval", "snapshots", "runner"} {
		t.Run(missing, func(t *testing.T) {
			a := &porttest.Approval{View: approval.View{
				Status: "matching", Inspection: af.Ready(),
				Candidate: approval.Candidate{Project: "p", Fingerprint: "hash", Canonical: "selected"},
				Record:    approval.Record{Generation: "1"},
			}}
			snapshots := &af.Snapshots{}
			runner := &porttest.Runner{}
			request := command.CLI{
				Args:     []string{"--", "git", "status"},
				Approval: a, Snapshots: snapshots, Runner: runner,
			}
			switch missing {
			case "approval":
				request.Approval = nil
			case "snapshots":
				request.Snapshots = nil
			case "runner":
				request.Runner = nil
			}
			var stdout, stderr strings.Builder
			ui := &cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}
			if code := request.Run(ui); code != cli.CodeInternal {
				t.Fatalf("incomplete assembly exit = %d, want %d", code, cli.CodeInternal)
			}
			if stdout.Len() != 0 || !strings.Contains(stderr.String(), "run assembly is incomplete") {
				t.Fatalf("incomplete assembly output = %q, %q", stdout.String(), stderr.String())
			}
			if a.Inspections != 0 || a.Selections != 0 || len(snapshots.Values) != 0 || len(runner.Argv) != 0 {
				t.Fatal("incomplete assembly reached preflight or execution")
			}
		})
	}
}

func TestPrerequisiteWithoutProblemsUsesInternalFallback(t *testing.T) {
	// A prerequisite error without a diagnostic is an internal defect; it must
	// not become a silent refusal merely because its error type is recognized.
	err := fmt.Errorf("preflight: %w", domain.Prerequisite{})
	var stdout, stderr strings.Builder
	ui := &cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}
	if code := ui.Fail(err, false); code != cli.CodeInternal {
		t.Fatalf("empty prerequisite exit = %d, want %d", code, cli.CodeInternal)
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), err.Error()) {
		t.Fatalf("empty prerequisite output = %q, %q", stdout.String(), stderr.String())
	}
}

func TestClassifierHandlesWrappedAndUnknownFailures(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code int
		rule string
	}{
		{domain.ErrJSONUnsupported, 2, "run.json-unsupported"},
		{domain.ErrCommandRequired, 2, "run.command-required"},
		{domain.ApprovalRefusal{Reason: "missing"}, 1, "run.approval-missing"},
		{domain.ApprovalRefusal{Reason: "changed"}, 1, "run.approval-changed"},
		{domain.ApprovalRefusal{Reason: "invalid"}, 1, "run.approval-invalid"},
	} {
		code, problems := command.Classify(fmt.Errorf("context: %w", tc.err))
		if code != tc.code || len(problems) != 1 {
			t.Fatalf("classification = %d, %+v", code, problems)
		}
		p := problems[0]
		if p.Rule != tc.rule || p.Exit != code || p.Message == "" || p.Fix == "" {
			t.Fatalf("incorrect problem: %+v", p)
		}
	}
	if code, problems := command.Classify(errors.New("unexpected failure")); code != 0 || problems != nil {
		t.Fatalf("unknown failure was classified: %d, %+v", code, problems)
	}
}

func TestHelpExplainsForegroundScope(t *testing.T) {
	help := (command.CLI{}).Help()
	for _, text := range []string{"itos container run -- <command>", "ITOS_JSON=1", "schema-1", "offline or allowlist worker", "streams remain separate", "2 ", "3 ",
		"approval.state.exposed", "approve cannot fix it", "run.call-timeout", "records with no catalog"} {
		if !strings.Contains(help, text) {
			t.Errorf("help lacks %q", text)
		}
	}
}

func TestPrerequisiteNamesTheChangedPathAsItsSubject(t *testing.T) {
	view := approval.View{Failure: approval.PathFailure(approval.PathChange{Changed: "/state/p", Repair: "/fixed"})}
	view.Inspection.Ready = true
	code, problems := command.Classify(domain.Prerequisite{View: view})
	if code != 1 || len(problems) != 1 {
		t.Fatalf("classification = %d, %+v", code, problems)
	}
	want := `approval.state.path "/state/p": Approval state path "/state/p" no longer has the identity the control-state catalog recorded; `
	if p := problems[0]; p.Rule != "approval.state.path" || !strings.HasPrefix(p.Message, want) || !strings.Contains(p.Message, `move "/fixed" aside`) {
		t.Fatalf("problem = %+v", p)
	}
}

func consentRequest(status string, consent *porttest.Consent, tty bool) (command.CLI, *porttest.Approval, *porttest.Runner) {
	view := approval.View{
		Status: status, Inspection: af.Ready(),
		Candidate: approval.Candidate{Project: "p", Fingerprint: "hash", Canonical: "selected"},
	}
	if status == "changed" {
		view.Record = approval.Record{Generation: "1"}
		view.ChangedPaths = []string{"/devcontainer"}
	}
	a := &porttest.Approval{View: view}
	runner := &porttest.Runner{Result: session.RunResult{Exited: true}}
	return command.CLI{Args: []string{"--", "git", "status"}, TTY: tty, Approval: a, Snapshots: &af.Snapshots{}, Runner: runner, Consent: consent}, a, runner
}

func TestRunWithoutATerminalPrintsTheReviewAndExits77(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status string
		tty    bool
		term   bool
	}{{"missing", "missing", false, false}, {"changed", "changed", false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			consent := &porttest.Consent{IsTerminal: tc.term, Yes: true}
			request, _, runner := consentRequest(tc.status, consent, tc.tty)
			var stdout, stderr strings.Builder
			if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 77 {
				t.Fatalf("exit %d\n%s", code, stderr.String())
			}
			if len(consent.Shown) != 1 || len(consent.Reviewed) != 0 || len(consent.Asked) != 0 || len(runner.Argv) != 0 {
				t.Fatalf("shown %d reviewed %d asked %d argv %v", len(consent.Shown), len(consent.Reviewed), len(consent.Asked), runner.Argv)
			}
			if !strings.Contains(stdout.String(), "Approve it at a terminal: itos container approve") ||
				!strings.Contains(stderr.String(), "run.approval-"+tc.status) || !strings.Contains(stderr.String(), "needs approval (exit 77)") {
				t.Fatalf("stdout %q stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunAtATerminalRecordsAYesAndThenRuns(t *testing.T) {
	consent := &porttest.Consent{IsTerminal: true, Yes: true}
	request, a, runner := consentRequest("missing", consent, false)
	consent.OnApprove = func() { a.View.Status = "matching"; a.View.Record = approval.Record{Generation: "1"} }
	var stdout, stderr strings.Builder
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if len(consent.Reviewed) != 1 || len(consent.Asked) != 1 || len(consent.Shown) != 0 || len(runner.Argv) == 0 || a.Inspections != 2 {
		t.Fatalf("reviewed %d asked %d shown %d inspections %d", len(consent.Reviewed), len(consent.Asked), len(consent.Shown), a.Inspections)
	}
}

func TestRunAtATerminalThatDoesNotSayYesStartsNothing(t *testing.T) {
	consent := &porttest.Consent{IsTerminal: true}
	request, _, runner := consentRequest("changed", consent, false)
	var stdout, stderr strings.Builder
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if len(consent.Asked) != 0 || len(runner.Argv) != 0 || !strings.Contains(stderr.String(), "run.approval-declined") || !strings.Contains(stderr.String(), "no worker started") {
		t.Fatalf("asked %d argv %v stderr %q", len(consent.Asked), runner.Argv, stderr.String())
	}
}

func TestRunStopsWhenThePublicationAfterAYesIsRefused(t *testing.T) {
	published := approval.View{Failure: "approve.conflict", Status: "changed"}
	consent := &porttest.Consent{IsTerminal: true, Yes: true, Published: published}
	request, _, runner := consentRequest("missing", consent, false)
	var stdout, stderr strings.Builder
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code == 0 || code == 77 || len(runner.Argv) != 0 {
		t.Fatalf("exit %d argv %v", code, runner.Argv)
	}
	if len(consent.Reviewed) != 1 || len(consent.Asked) != 1 || len(consent.Shown) != 0 {
		t.Fatalf("the yes was not asked for and published: reviewed %d asked %d shown %d", len(consent.Reviewed), len(consent.Asked), len(consent.Shown))
	}
}

func TestRunCompletesALocallyDecidedChangeBeforeItsReview(t *testing.T) {
	complete := approval.View{Status: "changed", Candidate: approval.Candidate{Canonical: "completed"}}
	failed, missing, empty := complete, complete, complete
	failed.Failure, missing.Status, empty.Candidate = "identity.unavailable", "missing", approval.Candidate{}
	for name, tc := range map[string]struct {
		completed   approval.View
		code, shown int
	}{"candidate": {complete, 77, 1}, "failed": {failed, 1, 0}, "no longer changed": {missing, 1, 0}, "no candidate": {empty, 1, 0}} {
		t.Run(name, func(t *testing.T) {
			consent := &porttest.Consent{Completed: tc.completed}
			request, a, runner := consentRequest("changed", consent, false)
			a.View.Candidate, a.View.ChangedPaths = approval.Candidate{}, []string{"/credentials"}
			var stdout, stderr strings.Builder
			if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != tc.code {
				t.Fatalf("exit %d\n%s", code, stderr.String())
			}
			if consent.Completions != 1 || len(consent.Shown) != tc.shown || len(runner.Argv) != 0 || !strings.Contains(stderr.String(), "run.approval-changed") || !strings.Contains(stderr.String(), "/credentials") {
				t.Fatalf("completions %d shown %d stderr %q", consent.Completions, len(consent.Shown), stderr.String())
			}
		})
	}
}

func TestRunCancelledWhileCompletingItsReviewShowsNothing(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	consent := &porttest.Consent{IsTerminal: true, Yes: true}
	consent.OnComplete = func() { cancel(session.Interrupt{Signal: "SIGINT"}) }
	request, a, runner := consentRequest("changed", consent, false)
	a.View.Candidate, request.Context = approval.Candidate{}, ctx
	var stdout, stderr strings.Builder
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 130 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if len(consent.Shown)+len(consent.Reviewed)+len(consent.Asked) != 0 || len(runner.Argv) != 0 {
		t.Fatalf("shown %d reviewed %d", len(consent.Shown), len(consent.Reviewed))
	}
}

func TestRunCancellationReleasesABlockedInspectionAfterAYes(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	blocked := make(chan struct{})
	defer close(blocked)
	consent := &porttest.Consent{IsTerminal: true, Yes: true}
	consent.OnApprove = func() {
		cancel(session.Interrupt{Signal: "SIGINT"})
		<-blocked
	}
	request, a, runner := consentRequest("missing", consent, false)
	request.Context = ctx
	var stdout, stderr strings.Builder
	code := make(chan int, 1)
	go func() { code <- request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}) }()
	select {
	case got := <-code:
		if got != 130 || len(runner.Argv) != 0 || a.Inspections != 1 {
			t.Fatalf("exit %d argv %v inspections %d\n%s", got, runner.Argv, a.Inspections, stderr.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the cancellation did not release the inspection after the yes")
	}
}

func TestRunStartupDeadlineEndsABlockedInspectionAfterAYes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		blocked := make(chan struct{})
		defer close(blocked)
		consent := &porttest.Consent{IsTerminal: true, Yes: true, OnApprove: func() { <-blocked }}
		request, a, runner := consentRequest("missing", consent, false)
		var stdout, stderr strings.Builder
		began := time.Now()
		code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr})
		if code == 0 || time.Since(began) != budget.StartupDuration || !strings.Contains(stderr.String(), "run.startup-timeout") || len(runner.Argv) != 0 || a.Inspections != 1 {
			t.Fatalf("exit %d after %s\n%s", code, time.Since(began), stderr.String())
		}
	})
}

func TestRunKeepsItsOldRefusalForInvalidApprovalAndForNoConsentAssembly(t *testing.T) {
	consent := &porttest.Consent{IsTerminal: true, Yes: true}
	request, _, runner := consentRequest("invalid", consent, false)
	var stdout, stderr strings.Builder
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 1 || len(consent.Shown)+len(consent.Reviewed) != 0 || len(runner.Argv) != 0 {
		t.Fatalf("exit %d", code)
	}
	request, _, _ = consentRequest("missing", nil, false)
	request.Consent = nil
	stdout.Reset()
	stderr.Reset()
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 1 || !strings.Contains(stderr.String(), "run.approval-missing") || strings.Contains(stderr.String(), "exit 77") {
		t.Fatalf("exit %d %q", code, stderr.String())
	}
	// Only an assembled consent turns that refusal into a review and exit 77.
	assembled := &porttest.Consent{}
	request, _, _ = consentRequest("missing", assembled, false)
	stdout.Reset()
	stderr.Reset()
	if code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}); code != 77 || len(assembled.Shown) != 1 {
		t.Fatalf("exit %d shown %d", code, len(assembled.Shown))
	}
}

func TestClassifierNamesNeedsApprovalAndDeclined(t *testing.T) {
	code, problems := command.Classify(fmt.Errorf("w: %w", domain.NeedsApproval{ApprovalRefusal: domain.ApprovalRefusal{Reason: "changed", Paths: []string{"/a"}}}))
	if code != 77 || len(problems) != 1 || problems[0].Rule != "run.approval-changed" || problems[0].Exit != 77 || !strings.Contains(problems[0].Message, "/a") {
		t.Fatalf("%d %+v", code, problems)
	}
	code, problems = command.Classify(domain.ApprovalDeclined{})
	if code != 1 || len(problems) != 1 || problems[0].Rule != "run.approval-declined" {
		t.Fatalf("%d %+v", code, problems)
	}
}

func TestRunPrintsTheScanCapWarningFirst(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		a := &porttest.Approval{View: approval.View{
			Status: "matching", Inspection: af.Ready(),
			Candidate: approval.Candidate{Project: "p", Fingerprint: "hash", Canonical: "selected"},
			Record:    approval.Record{Generation: "1"},
		}}
		request := command.CLI{Args: []string{"--", "git", "status"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: &porttest.Runner{Result: session.RunResult{Exited: true}}}
		var stdout, stderr strings.Builder
		request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr})
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %q", stderr.String())
		}
	})
	for _, status := range []string{"matching", "missing"} {
		t.Run(status, func(t *testing.T) {
			ready := af.Ready()
			ready.ScanCaps, ready.ScanRoot = readiness.ScanDepth|readiness.ScanTime, "/checkout"
			a := &porttest.Approval{View: approval.View{
				Status: status, Inspection: ready,
				Candidate: approval.Candidate{Project: "p", Fingerprint: "hash", Canonical: "selected"},
				Record:    approval.Record{Generation: "1"},
			}}
			runner := &porttest.Runner{ErrorOutput: []byte("workload\n")}
			request := command.CLI{Args: []string{"--", "git", "status"}, Approval: a, Snapshots: &af.Snapshots{}, Runner: runner}
			var stdout, stderr strings.Builder
			ui := &cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr}
			request.Run(ui)
			warning := "itos-container: " + readiness.ScanCapWarningLine("/checkout", ready.ScanCaps) + "\n"
			if !strings.HasPrefix(stderr.String(), warning) || strings.Count(stderr.String(), "scan-cap") != 1 {
				t.Fatalf("stderr = %q", stderr.String())
			}
			if status == "missing" && !strings.Contains(stderr.String(), "run.approval-missing") {
				t.Fatalf("refusal lost: %q", stderr.String())
			}
		})
	}
}

// signalledConsent delivers a host signal while the question is open and never
// gets an answer, as a blocked read of the terminal does not.
type signalledConsent struct {
	porttest.Consent
	signal func()
	answer chan struct{}
}

func (c *signalledConsent) Review(approval.View) bool {
	c.signal()
	<-c.answer
	return true
}

func TestRunSignalAtTheApprovalQuestionCancelsAndApprovesNothing(t *testing.T) {
	for signal, want := range map[string]int{"SIGINT": 130, "SIGTERM": 143} {
		t.Run(signal, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			consent := &signalledConsent{
				Consent: porttest.Consent{IsTerminal: true},
				signal:  func() { cancel(session.Interrupt{Signal: signal}) },
				answer:  make(chan struct{}),
			}
			t.Cleanup(func() { close(consent.answer) })
			request, _, runner := consentRequest("missing", nil, false)
			request.Consent, request.Context = consent, ctx
			var stdout, stderr strings.Builder
			code := request.Run(&cli.UI{Classify: command.Classify, Stdout: &stdout, Stderr: &stderr})
			if code != want || !strings.Contains(stderr.String(), "run.cancelled "+signal) {
				t.Fatalf("exit %d stderr %q", code, stderr.String())
			}
			if len(consent.Asked) != 0 || len(runner.Argv) != 0 {
				t.Fatalf("asked %d argv %v", len(consent.Asked), runner.Argv)
			}
		})
	}
}
