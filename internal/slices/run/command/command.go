// Package command translates run's invocation and refusals at the CLI boundary.
package command

import (
	"context"
	"errors"
	"fmt"

	approvalport "github.com/donvargax/itos-container/internal/engine/approval/port"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	terminal "github.com/donvargax/itos-container/internal/engine/terminal/port"
	"github.com/donvargax/itos-container/internal/slices/run/port"
	"strconv"
	"strings"
	"time"

	"github.com/donvargax/itos-container/internal/cli"
	"github.com/donvargax/itos-container/internal/slices/run/domain"
)

var errWorkloadExitUnknown = errors.New("workload exit is unknown; cleanup is complete")

// errTTYUnsupported is --tty: the devcontainer CLI path gives its command no terminal yet.
var errTTYUnsupported = errors.New("run does not support --tty yet: the command reads no standard input and has no terminal")

// codeNeedsApproval is the exit code of a run that found its approval missing or
// changed and had no terminal to ask at. A workload can exit 77 itself; the line on
// standard error tells the two apart.
const codeNeedsApproval = 77

// CLI lets Kong retain the first separator and every subsequent literal word.
type CLI struct {
	TTY           bool                   `name:"tty" help:"Attach terminal stdin and stdout to the workload."`
	Mount         []string               `name:"mount" placeholder:"DIR" sep:"none" help:"Bind this absolute host directory read-write at the same path in the container; repeatable."`
	Env           []string               `name:"env" placeholder:"NAME" sep:"none" help:"Pass NAME from run's own environment to the command; repeatable."`
	Terminal      terminal.Provider      `kong:"-"`
	Context       context.Context        `kong:"-"`
	Snapshots     approvalport.Snapshots `kong:"-"`
	Approval      port.Approval          `kong:"-"`
	Consent       port.Consent           `kong:"-"`
	Runner        port.Runner            `kong:"-"`
	Project       string                 `name:"project" help:"Absolute path of the main clone whose approval this checkout uses."`
	JSON          bool                   `name:"json" negatable:"" help:"Request JSON (refused by run)."`
	Args          []string               `arg:"" optional:"" passthrough:"partial" sep:"none" help:"-- followed by a nonempty executable and its arguments."`
	InheritedJSON bool                   `kong:"-"`
	Result        string                 `name:"result" help:"Write one schema-1 result object to this file before exiting."`
	Results       port.Results           `kong:"-"`
}

// Help describes foreground execution and the wrapper/workload boundary.
func (CLI) Help() string {
	return "\nUse itos container run -- <command> [arguments...].\n\n" +
		"    Wrapper --json or ITOS_JSON=1 returns one schema-1 refusal object.\n" +
		"    Arguments after -- belong only to the workload.\n" +
		"    --mount DIR binds an absolute host directory read-write at its own path; a checkout inside it works there.\n" +
		"    --env NAME sets NAME in the container from run's environment, over the project's remoteEnv.\n" +
		"    These names are the product's: HOME becomes the container home, PATH replaces the container search path\n" +
		"    with the host PATH, DOCKER_HOST is the inspected local endpoint, BUILDX_NO_DEFAULT_ATTESTATIONS is always 1,\n" +
		"    and the proxy names and the approved token variable keep the product's values.\n" +
		"    Neither flag changes the approval.\n" +
		"    Run the literal command in one approved offline or allowlist worker.\n" +
		"    Foreground streams remain separate unless --tty selects terminal stdin and stdout.\n" +
		"    With --tty, stdout carries the raw merged worker terminal; diagnostics stay on stderr.\n" +
		"    Stdin supplies window size; control keys are workload input. Disconnect stops owned work.\n" +
		"    The worker uses the frozen workspace, host UID:GID and temporary HOME/TMPDIR.\n" +
		"    A Unix socket anywhere in the checkout, including .git, refuses startup before worker creation.\n" +
		"    Host sockets created or swapped into the checkout after inspection remain reachable during a run.\n" +
		"    Such sockets can expose host actions or networking despite the offline network namespace.\n" +
		"    Exit codes:\n" +
		"      2  missing command/separator or unsupported JSON request\n" +
		"      1  approval invalid or superseded, or declined at the review; use itos container approve\n" +
		"      77 approval missing or changed with no review terminal, or under --tty: run printed the\n" +
		"         review and started nothing; approve at a terminal and run again\n" +
		"      1  control state exposed to a worker checkout or at an unsafe path (approval.state.exposed,\n" +
		"         approval.state.path); approve cannot fix it: choose another state location or finish\n" +
		"         recovery from the blocking worker's checkout\n" +
		"      1  control state unavailable or unsafe, such as a lost state location, an account without a\n" +
		"         local /etc/passwd home, or records with no catalog (run.approval-invalid); approve\n" +
		"         cannot fix it, see docs/CONFIG.md\n" +
		"      1  isolation unverified, including a checkout Unix socket\n" +
		"      3  required local environment unavailable\n" +
		"      75 temporary controller or cleanup failure, or a control-state wait that exceeded the\n" +
		"         call budget (run.call-timeout; retry the same command)\n" +
		"      3  --result path cannot be opened (run.result-unwritable); nothing started\n" +
		"    An observed nonzero workload exit wins over a separate cleanup failure.\n" +
		"    --result <path> writes one schema-1 object before run exits: started (the command was\n" +
		"    invoked), exit (run's own), command_exit (observed, else null) and problems. A caller reads\n" +
		"    started to tell a refusal before the command from the command's own exit, including 77.\n" +
		"    Pass a fresh path in a caller-private directory for every run, outside the checkout and every\n" +
		"    mount the workload can write. run does not enforce this: it follows a symbolic link and can\n" +
		"    truncate its target, and a workload that can write the path can replace the result.\n"
}

// Run writes the --result file, when asked for, around the run itself. The destination opens
// first, so a refusal of the invocation also leaves its result.
func (c CLI) Run(ui *cli.UI) int {
	ctx := c.Context
	if ctx == nil {
		ctx = context.Background()
	}
	rec, failure := c.openResult(ctx)
	if failure != nil {
		if interrupted, ok := context.Cause(ctx).(session.Interrupt); ok {
			return reportRunError(ui, nil, session.RunResult{Signal: interrupted.Signal, Deadline: time.Now().Add(30 * time.Second)}, nil)
		}
		return refuse(ui, failure)
	}
	code := c.execute(ctx, ui, rec)
	rec.write(ui, code)
	return code
}

// execute validates before preflight, then delegates the owned foreground lifecycle.
func (c CLI) execute(ctx context.Context, ui *cli.UI, rec *record) int {
	args := c.Args
	separated := len(args) > 0 && args[0] == "--"
	if separated {
		args = args[1:]
	}
	withJSON := c.JSON || c.InheritedJSON
	failure := domain.Refuse(domain.Invocation{JSON: withJSON, Separated: separated, Argv: args})
	if failure != nil {
		return rec.fail(ui, failure, withJSON)
	}
	if c.TTY {
		return rec.fail(ui, errTTYUnsupported, false)
	}
	if c.Approval == nil || c.Snapshots == nil || c.Runner == nil {
		return rec.fail(ui, errors.New("run assembly is incomplete"), false)
	}
	if interrupted, ok := context.Cause(ctx).(session.Interrupt); ok {
		return reportRunError(ui, rec, session.RunResult{Signal: interrupted.Signal, Deadline: time.Now().Add(30 * time.Second)}, nil)
	}
	return c.foreground(ctx, ui, rec, args)
}

// foreground owns startup and terminal restoration after invocation checks.
// The devcontainer CLI currently rejects --tty before reaching this point.
func (c CLI) foreground(ctx context.Context, ui *cli.UI, rec *record, args []string) int {
	startup, end := budget.Start(ctx, budget.StartupDuration, "startup")
	defer end()
	var lease terminal.Lease
	if c.TTY {
		var err error
		lease, err = acquireTerminal(startup, c.Terminal)
		if err != nil {
			if interrupted, ok := context.Cause(ctx).(session.Interrupt); ok {
				// A host signal that landed during acquisition keeps the
				// run.cancelled result every later startup phase reports.
				result := session.RunResult{Signal: interrupted.Signal, Deadline: time.Now().Add(30 * time.Second)}
				if terminalRollbackFailed(err) {
					result.Restore = session.TerminalRestore
				}
				return reportRunError(ui, rec, result, nil)
			}
			return reportRunError(ui, rec, session.RunResult{}, err)
		}
	}
	result, err := c.run(ctx, startup, ui, args, session.Streams{In: ui.In, Out: ui.Stdout, Err: ui.Stderr, Terminal: lease})
	if result.Deadline.IsZero() {
		result.Deadline = time.Now().Add(30 * time.Second)
	}
	// The runner restores after its bounded drain. The command also owns the
	// lease on preflight returns; Close retains the same restoration result.
	if lease != nil && lease.Close().RestoreErr != nil {
		result.Restore = session.TerminalRestore
	}
	c.showReview(ui, err)
	return reportRunError(ui, rec, result, err)
}

func (c CLI) run(ctx, startup context.Context, ui *cli.UI, args []string, streams session.Streams) (session.RunResult, error) {
	frozen, err := c.preflight(startup, ui)
	err = c.complete(startup, err)
	var refusal domain.ApprovalRefusal
	if errors.As(err, &refusal) && refusal.View != nil && c.Consent != nil {
		var end func()
		startup, frozen, end, err = c.consent(ctx, ui, refusal)
		defer end()
	}
	if err != nil {
		if interrupted, ok := context.Cause(ctx).(session.Interrupt); ok {
			return session.RunResult{Signal: interrupted.Signal}, nil
		}
		var timed budget.Failure
		if errors.As(err, &timed) {
			outcome := session.CallTimeout
			if timed.Phase != "" {
				outcome = session.StartupTimeout
			}
			return session.RunResult{Result: session.Result{Outcome: outcome}, Operation: timed.Operation}, nil
		}
		return session.RunResult{}, err
	}
	if interrupted, ok := context.Cause(ctx).(session.Interrupt); ok {
		return session.RunResult{Signal: interrupted.Signal}, nil
	}
	return c.Runner.Run(budget.WithStartup(ctx, startup), frozen, args, streams), nil
}

// preflight selects the approval, printing the scan-cap warning as soon as the
// inspection returns.
func (c CLI) preflight(startup context.Context, ui *cli.UI) (approvalport.Durable, error) {
	return domain.PreflightObserved(startup, c.Approval, c.Snapshots, func(view approvalport.View) {
		if line := view.Inspection.ScanCapWarning(); line != "" {
			ui.Line(line)
		}
	})
}

func reportRun(ui *cli.UI, result session.RunResult) int {
	return reportRunError(ui, nil, result, nil)
}

func reportRunError(ui *cli.UI, rec *record, result session.RunResult, err error) int {
	code := 0
	if err != nil {
		code = cli.Code(err, ui.Classify)
	}
	if result.Outcome != "" {
		code, _ = Classify(runFailure{result.Outcome, result.Reference, result.SessionID, false})
	}
	if result.Teardown != "" && code == 0 {
		code, _ = Classify(runFailure{result.Teardown, result.Reference, result.SessionID, false})
	}
	if result.Stream != "" && code == 0 {
		code, _ = Classify(runFailure{result.Stream, result.Reference, result.SessionID, false})
	}
	if result.Reference != "" && result.Cleanup != session.Complete && code == 0 {
		code, _ = Classify(runFailure{result.Cleanup, result.Reference, result.SessionID, true})
	}
	if result.Signal != "" && !result.Exited {
		code = 130
		if result.Signal == "SIGTERM" {
			code = 143
		}
	}
	if result.Restore != "" {
		code, _ = Classify(runFailure{result.Restore, result.Reference, result.SessionID, false})
	}
	if result.Exited && result.Exit != 0 {
		code = result.Exit
	}
	unknownExit := code == 0 && !result.Exited
	if unknownExit {
		code, _ = Classify(errWorkloadExitUnknown)
	}
	// Diagnostic output is a finite external operation within teardown. Keep
	// its ten-second call limit even when cleanup leaves more time available.
	// An abandoned caller-owned writer is neither closed nor joined.
	ctx := context.Background()
	if !result.Deadline.IsZero() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, result.Deadline)
		defer cancel()
	}
	// The failures are fixed here, before the bounded writer starts, so the result file never
	// reads what an abandoned writer is still changing.
	var failures []error
	if err != nil {
		failures = append(failures, err)
	}
	if result.Signal != "" {
		failures = append(failures, cancelFailure{result.Signal, workloadOutcome(result)})
	}
	if result.Stream != "" {
		failures = append(failures, runFailure{result.Stream, result.Reference, result.SessionID, false})
	}
	if result.Outcome != "" {
		failure := runFailure{result.Outcome, result.Reference, result.SessionID, false}
		if session.HexID(result.HomeID) && (result.Outcome == session.HomeRefused || result.Outcome == session.HomeUnavailable) {
			failures = append(failures, homeFailure{failure, result.HomeID})
		} else if result.MountDiagnostic.Check != "" {
			failures = append(failures, mountFailure{failure, result.MountDiagnostic})
		} else if result.Operation != "" {
			failures = append(failures, operationFailure{failure, result.Operation})
		} else {
			failures = append(failures, failure)
		}
	}
	if result.Teardown != "" {
		failures = append(failures, runFailure{result.Teardown, result.Reference, result.SessionID, false})
	}
	if result.Restore != "" {
		failures = append(failures, runFailure{result.Restore, result.Reference, result.SessionID, false})
	}
	if result.Reference != "" && result.Cleanup != session.Complete {
		failures = append(failures, runFailure{result.Cleanup, result.Reference, result.SessionID, true})
	}
	if unknownExit {
		failures = append(failures, errWorkloadExitUnknown)
	}
	rec.observe(ui, result, failures)
	_, _ = budget.Call(ctx, "diagnostic output", func(context.Context) struct{} {
		for _, failure := range failures {
			ui.Fail(failure, false)
		}
		return struct{}{}
	})
	return code
}

func workloadOutcome(r session.RunResult) string {
	if r.Exited {
		return strconv.Itoa(r.Exit)
	}
	if !r.Started {
		return "not-started"
	}
	return "unknown"
}

type operationFailure struct {
	runFailure
	operation string
}

type homeFailure struct {
	runFailure
	id string
}

func (f homeFailure) Unwrap() error { return f.runFailure }

func (f operationFailure) Unwrap() error { return f.runFailure }

type cancelFailure struct{ signal, workload string }

func (cancelFailure) Error() string { return "run cancelled" }

type runFailure struct {
	outcome   session.Outcome
	reference string
	sessionID string
	cleanup   bool
}

func (runFailure) Error() string { return "owned run could not be completed" }

// Classify supplies run's stable rules and human guidance to the generic UI.
func Classify(err error) (int, []cli.Problem) {
	var terminalFailure *terminal.Failure
	if errors.As(err, &terminalFailure) {
		code, rule := 3, "run.terminal-unavailable"
		fix := "Repair the host terminal and retry."
		if terminalFailure.Kind == terminal.InvalidTerminal {
			code, rule = 2, "run.terminal-required"
			fix = "Use terminal stdin and stdout, or omit --tty."
		}
		problems := []cli.Problem{{Rule: rule, Exit: code, Message: rule + ": " + fix, Fix: fix}}
		if terminalFailure.RestoreErr != nil {
			code = 75
			problems = append(problems, cli.Problem{Rule: "run.terminal-restore", Exit: 75, Message: "run.terminal-restore: terminal rollback failed", Fix: fix})
		}
		return code, problems
	}
	var timed budget.Failure
	if errors.As(err, &timed) {
		rule := "run.call-timeout"
		if timed.Phase != "" {
			rule = "run." + timed.Phase + "-timeout"
		}
		return 75, []cli.Problem{{Rule: rule, Exit: 75, Message: rule + "; operation " + timed.Operation, Fix: "Inspect protected recovery state before retrying."}}
	}
	var cancelled cancelFailure
	if errors.As(err, &cancelled) {
		code := 130
		if cancelled.signal == "SIGTERM" {
			code = 143
		}
		return code, []cli.Problem{{Rule: "run.cancelled", Exit: code, Message: "run.cancelled " + cancelled.signal + "; workload outcome " + cancelled.workload, Fix: "Inspect the retained session if cleanup is incomplete."}}
	}
	var unwritable resultFailure
	if errors.As(err, &unwritable) {
		rule := "run.result-unwritable"
		fix := "Choose a result path in a directory that exists and can be written."
		return codeResultUnwritable, []cli.Problem{{Rule: rule, Exit: codeResultUnwritable, Message: rule + ": " + unwritable.Error(), Fix: fix}}
	}
	var run runFailure
	if errors.As(err, &run) {
		if run.outcome == session.CheckoutOverlap {
			guidance := "Finish the other session, or inspect/stop it from its original checkout."
			return 1, []cli.Problem{{Rule: "run.checkout-overlap", Exit: 1,
				Message: "run.checkout-overlap: this checkout overlaps another unfinished session; " + guidance, Fix: guidance}}
		}
		if run.outcome == session.ApprovalChanged {
			return codeNeedsApproval, []cli.Problem{{Rule: "run.approval-changed", Exit: codeNeedsApproval,
				Message: "run.approval-changed: run approval changed at /devcontainer/features; use itos container approve; needs approval (exit 77)",
				Fix:     "Approve it at a terminal with itos container approve, then run again."}}
		}
		code, cause := 75, "temporary"
		switch run.outcome {
		case session.HomeRefused, session.Refused, session.Unsafe, session.RegistrationOwnership, session.MountRefused:
			code, cause = 1, "ownership"
		case session.Invalid, session.ConfigurationInvalid:
			code, cause = 2, "configuration"
		case session.IdentityFailed, session.RegistrationInternal, session.Internal:
			code, cause = 70, "internal"
		case session.Environment, session.EnvironmentMissing, session.MountUnavailable:
			code, cause = 3, "environment"
		case session.ProxyFailed, session.ProxyExited, session.UpFailed, session.CheckFailed, session.CredentialRefused:
			code = 1
		case session.IsolationUnverified:
			code = 1
		case session.HomeUnavailable, session.IntentWrite, session.OwnershipWrite, session.CompletionWrite,
			session.MountWrite, session.MountUncertain,
			session.Uncertain, session.Incomplete, session.IsolationInspection, session.ExecutionFailed, session.StreamTimeout, session.EngineLost, session.TeardownTimeout:
			// Known transient failures retain their temporary classification.
		default:
			if run.cleanup {
				code, cause = 70, "internal"
			}
		}
		rule := "run." + string(run.outcome)
		if run.cleanup {
			rule = "run.cleanup-" + cause
		}
		fix := "Have the host user inspect the protected intent and original engine; cleanup is not confirmed."
		message := rule + " " + strconv.QuoteToASCII(run.reference) + ": " + run.Error()
		var operation operationFailure
		if errors.As(err, &operation) {
			message += "; operation " + operation.operation
		}
		var mount mountFailure
		if errors.As(err, &mount) {
			message += "; " + mountDiagnosticText(mount.diagnostic)
		}
		if run.outcome == session.EngineLost {
			message += "; workload outcome unknown unless separately observed"
		}
		if session.HexID(run.sessionID) {
			fix = "Use the same effective project: itos container stop " + run.sessionID
			message += "; " + fix
		}
		var home homeFailure
		if errors.As(err, &home) {
			guidance := "Retained home " + home.id + "; inspect with itos container status --homes. After session cleanup, the person may consent to discarding its state with: itos container stop --home " + home.id + " --reset"
			fix += ". " + guidance
			message += "; " + guidance
		}
		return code, []cli.Problem{{Rule: rule, Exit: code, Message: message, Fix: fix}}
	}
	var needs domain.NeedsApproval
	if errors.As(err, &needs) {
		rule := "run.approval-" + needs.Reason
		return codeNeedsApproval, []cli.Problem{{Rule: rule, Exit: codeNeedsApproval, Message: rule + ": " + needs.Error() + "; needs approval (exit 77)", Fix: "Approve it at a terminal with itos container approve, then run again."}}
	}
	var declined domain.ApprovalDeclined
	if errors.As(err, &declined) {
		return 1, []cli.Problem{{Rule: "run.approval-declined", Exit: 1, Message: "run.approval-declined: " + declined.Error(), Fix: "Review the settings with itos container approve when ready."}}
	}
	var approval domain.ApprovalRefusal
	if errors.As(err, &approval) {
		return 1, []cli.Problem{{Rule: "run.approval-" + approval.Reason, Exit: 1, Message: "run.approval-" + approval.Reason + ": " + approval.Error(), Fix: "Review current settings with itos container approve."}}
	}
	var prerequisite domain.Prerequisite
	if errors.As(err, &prerequisite) {
		problems := []cli.Problem{}
		code := 0
		for _, p := range approvalport.Problems(prerequisite.View) {
			subject := p.File + p.Field + p.Image
			if p.Path != nil && p.Field != "" {
				// A problem that names the changed path is about that path alone.
				subject = *p.Path
			} else if p.Path != nil {
				subject += *p.Path
			}
			problems = append(problems, cli.Problem{Rule: p.Rule, Exit: p.Exit, Message: p.Rule + " " + strconv.QuoteToASCII(subject) + ": " + p.Message + "; " + p.Fix, Fix: p.Fix})
			code = max(code, p.Exit)
		}
		return code, problems
	}
	var snapshot domain.SnapshotRefusal
	if errors.As(err, &snapshot) {
		rule := "run." + string(snapshot.Failure)
		code := 1
		message := "Snapshot state is unsafe"
		fix := "Have the host user inspect protected state outside the checkout; use owned 0700 directories and regular 0600 files without links."
		if strings.HasSuffix(rule, "invalid") {
			message = "Snapshot state is invalid or conflicts with selected settings"
		}
		if strings.HasSuffix(rule, "write") {
			code = 75
			message = "Snapshot publication could not be confirmed durable"
			fix = "Have the host user inspect protected state before retrying the full run preflight."
		}
		return code, []cli.Problem{{Rule: rule, Exit: code, Message: rule + " " + strconv.QuoteToASCII(snapshot.Reference) + ": " + message + "; " + fix, Fix: fix}}
	}
	switch {
	case errors.Is(err, errWorkloadExitUnknown):
		return 75, []cli.Problem{{
			Rule: "run.workload-exit-unknown", Exit: 75,
			Message: "run.workload-exit-unknown: " + errWorkloadExitUnknown.Error(),
		}}
	case errors.Is(err, errTTYUnsupported):
		return cli.CodeUsage, []cli.Problem{{
			Rule: "run.tty-unsupported", Exit: cli.CodeUsage,
			Message: "run.tty-unsupported: " + errTTYUnsupported.Error(),
			Fix:     "Run without --tty.",
		}}
	case errors.Is(err, domain.ErrJSONUnsupported):
		return cli.CodeUsage, []cli.Problem{{
			Rule: "run.json-unsupported", Exit: cli.CodeUsage,
			Message: "run does not support wrapper JSON mode; remove the wrapper --json option and the inherited ITOS_JSON=1 request.",
			Fix:     "Remove the wrapper --json option and the inherited ITOS_JSON=1 request.",
		}}
	case errors.Is(err, domain.ErrCommandRequired):
		return cli.CodeUsage, []cli.Problem{{
			Rule: "run.command-required", Exit: cli.CodeUsage,
			Message: "run requires a nonempty command after --; use itos container run -- <command>",
			Fix:     "Supply a nonempty executable after --.",
		}}
	default:
		return 0, nil
	}
}

// complete gives a changed refusal that only local facts decided the candidate a
// person reviews, by reading the engine and the CLI as approve does. An inspection
// that yields no candidate leaves the refusal as it was: exit 1, the local paths.
func (c CLI) complete(startup context.Context, err error) error {
	var refusal domain.ApprovalRefusal
	if c.Consent == nil || !errors.As(err, &refusal) || refusal.View != nil || refusal.Reason != "changed" {
		return err
	}
	view, failed := await(startup, func() approvalport.View { return c.Consent.Complete(startup) })
	if failed != nil {
		return failed
	}
	if view.Failure == "" && view.Status == "changed" && view.Candidate.Canonical != "" {
		refusal.View = &view
	}
	return refusal
}

// consent is slice-97's G5: a new or changed fingerprint runs only after a yes at a
// terminal. With stdin and stdout both terminals, and not --tty, which hands the
// terminal to the workload, run shows the review, asks once and publishes the
// exact candidate as approve does; it then goes on as if the approval had matched,
// under a startup budget of its own, since the person's reading time is not run's.
// Otherwise it stops with exit 77 and Run prints the review without a prompt.
func (c CLI) consent(ctx context.Context, ui *cli.UI, refusal domain.ApprovalRefusal) (context.Context, approvalport.Durable, func(), error) {
	none := func() {}
	if c.TTY || !c.Consent.Terminal() {
		return ctx, approvalport.Durable{}, none, domain.NeedsApproval{ApprovalRefusal: refusal}
	}
	// run captures SIGINT and SIGTERM, so a signal does not end the blocked read:
	// the wait for the answer ends with the invocation instead.
	answer := make(chan bool, 1)
	go func() { answer <- c.Consent.Review(*refusal.View) }()
	select {
	case <-ctx.Done():
		return ctx, approvalport.Durable{}, none, context.Cause(ctx)
	case yes := <-answer:
		if !yes {
			return ctx, approvalport.Durable{}, none, domain.ApprovalDeclined{}
		}
	}
	startup, end := budget.Start(ctx, budget.StartupDuration, "startup")
	published, err := await(startup, func() approvalport.View { return c.Consent.Approve(startup, *refusal.View) })
	if err == nil && published.Failure != "" {
		err = domain.Prerequisite{View: published}
	}
	if err != nil {
		return startup, approvalport.Durable{}, end, err
	}
	frozen, err := c.preflight(startup, ui)
	return startup, frozen, end, err
}

// await ends run's wait for inspect with startup: run captures SIGINT and SIGTERM,
// and a filesystem call that blocks cannot be interrupted. A call that ran out of
// time ends startup too, so its cause wins over whatever view came back.
func await(startup context.Context, inspect func() approvalport.View) (approvalport.View, error) {
	done := make(chan approvalport.View, 1)
	go func() { done <- inspect() }()
	select {
	case <-startup.Done():
		return approvalport.View{}, budget.Cause(startup)
	case view := <-done:
		return view, budget.Cause(startup)
	}
}

// showReview prints what a run that needs approval found, once each host terminal is
// back in its saved state: the review without a prompt, then where to approve.
func (c CLI) showReview(ui *cli.UI, err error) {
	var needs domain.NeedsApproval
	if !errors.As(err, &needs) || needs.View == nil || c.Consent == nil {
		return
	}
	c.Consent.Show(*needs.View)
	_, _ = fmt.Fprintln(ui.Stdout, "Approve it at a terminal: itos container approve")
}
