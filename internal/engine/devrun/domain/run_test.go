package domain

import (
	"bytes"
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	"github.com/donvargax/itos-container/internal/engine/devrun/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

type entropy struct{ outcome session.Outcome }

func (e entropy) Token() (string, session.Outcome) {
	return strings.Repeat("0123456789abcdef", 4), e.outcome
}

const wantLabel = "itos-container.run=0123456789abcdef0123456789abcdef"

type rig struct {
	files  *porttest.Files
	cli    *porttest.CLI
	engine *porttest.Engine
	runner Runner
}

func newRig() *rig {
	r := &rig{
		files:  &porttest.Files{PlanValue: port.Plan{Root: "/checkout", Config: "/checkout/.devcontainer/devcontainer.json", Endpoint: "unix:///sock", UID: "1001", GID: "1002", Workspace: "/workspace", Project: map[string]any{"image": "x"}}},
		cli:    &porttest.CLI{},
		engine: &porttest.Engine{},
	}
	r.runner = Runner{Files: r.files, CLI: r.cli, Engine: r.engine, Entropy: entropy{}}
	return r
}

func (r *rig) run(ctx context.Context, streams session.Streams, argv ...string) session.RunResult {
	return r.runner.Run(ctx, approval.Durable{Frozen: approval.Frozen{Settings: "settings", Checkout: readiness.CheckoutIdentity{Root: "/checkout"}}}, argv, streams)
}

func options(override string) []string {
	return []string{"--workspace-folder", "/checkout", "--config", "/checkout/.devcontainer/devcontainer.json", "--override-config", override, "--id-label", wantLabel}
}

func TestRunCallsUpTheCheckAndTheCommandInOrder(t *testing.T) {
	r := newRig()
	var out, errs bytes.Buffer
	r.cli.Do = func(_ context.Context, call port.Call) port.Result {
		if call.Args[0] == "exec" && call.Args[len(call.Args)-1] == "git" {
			_, _ = call.Out.Write([]byte("out"))
			_, _ = call.Err.Write([]byte("err"))
			return port.Result{Code: 3}
		}
		return port.Result{}
	}
	got := r.run(context.Background(), session.Streams{Out: &out, Err: &errs}, "git")
	override := "/state/runs/0123456789abcdef0123456789abcdef/override.json"
	want := [][]string{
		append([]string{"up"}, options(override)...),
		append(append([]string{"exec"}, options(override)...), "true"),
		append(append([]string{"exec"}, options(override)...), "--", "git"),
	}
	if len(r.cli.Calls) != 3 {
		t.Fatalf("calls = %v", r.cli.Calls)
	}
	for i, call := range r.cli.Calls {
		if !slices.Equal(call.Args, want[i]) || call.Endpoint != "unix:///sock" {
			t.Errorf("call %d = %v at %q, want %v", i, call.Args, call.Endpoint, want[i])
		}
	}
	if r.files.SettingsSeen != "settings" || r.files.RootSeen != "/checkout" || r.files.DirToken != "0123456789abcdef0123456789abcdef" {
		t.Errorf("settings %q, token %q", r.files.SettingsSeen, r.files.DirToken)
	}
	if out.String() != "out" || errs.String() != "err" {
		t.Errorf("streams = %q, %q", out.String(), errs.String())
	}
	if r.cli.Calls[0].Out != nil || r.cli.Calls[1].Out != nil {
		t.Error("up and the check wrote to the command's output")
	}
	if !got.Exited || got.Exit != 3 || !got.Started || got.Outcome != "" || got.Reference != wantLabel || got.Cleanup != session.Complete {
		t.Errorf("result = %+v", got)
	}
}

func TestRunCleansEveryEnding(t *testing.T) {
	cancelled, cancel := context.WithCancelCause(context.Background())
	cancel(session.Interrupt{Signal: "SIGINT"})
	for name, c := range map[string]struct {
		script  func(*rig)
		ctx     context.Context
		outcome session.Outcome
	}{
		"exit":        {func(*rig) {}, context.Background(), ""},
		"up fails":    {func(r *rig) { r.cli.Do = failVerb("up", 3) }, context.Background(), session.UpFailed},
		"check fails": {func(r *rig) { r.cli.Do = failVerb("check", 1) }, context.Background(), session.CheckFailed},
		"interrupted": {func(*rig) {}, cancelled, ""},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig()
			c.script(r)
			got := r.run(c.ctx, session.Streams{}, "git")
			if got.Outcome != c.outcome {
				t.Errorf("outcome = %q, want %q", got.Outcome, c.outcome)
			}
			if !slices.Equal(r.engine.Labels, []string{wantLabel}) || !slices.Equal(r.engine.Endpoints, []string{"unix:///sock"}) || !r.files.Removed || got.Cleanup != session.Complete {
				t.Errorf("cleanup: labels %v endpoints %v removed %v result %q", r.engine.Labels, r.engine.Endpoints, r.files.Removed, got.Cleanup)
			}
			if !r.engine.LiveCtx[0] {
				t.Error("the removal ran on a context that had ended")
			}
		})
	}
}

// failVerb makes one call of the run fail with code: "up", "check" (exec of true) or "exec".
func failVerb(verb string, code int) func(context.Context, port.Call) port.Result {
	return func(_ context.Context, call port.Call) port.Result {
		last := call.Args[len(call.Args)-1]
		match := call.Args[0] == verb || (verb == "check" && call.Args[0] == "exec" && last == "true")
		if match {
			_, _ = call.Err.Write([]byte("boom"))
			return port.Result{Code: code}
		}
		return port.Result{}
	}
}

func TestFailedUpAndCheckShowTheCLIsErrorAndNeverRunTheCommand(t *testing.T) {
	for _, c := range []struct {
		verb    string
		outcome session.Outcome
		calls   int
	}{{"up", session.UpFailed, 1}, {"check", session.CheckFailed, 2}} {
		r := newRig()
		r.cli.Do = failVerb(c.verb, 1)
		var errs bytes.Buffer
		got := r.run(context.Background(), session.Streams{Err: &errs}, "git")
		if got.Outcome != c.outcome || len(r.cli.Calls) != c.calls || errs.String() != "boom" || got.Started || got.Exited {
			t.Errorf("%s: %+v, %d calls, stderr %q", c.verb, got, len(r.cli.Calls), errs.String())
		}
		if got.Reference != wantLabel {
			t.Errorf("%s: reference %q", c.verb, got.Reference)
		}
	}
}

func TestAFailureWithNoStderrWriterStillRefuses(t *testing.T) {
	r := newRig()
	r.cli.Do = failVerb("up", 1)
	if got := r.run(context.Background(), session.Streams{}, "git"); got.Outcome != session.UpFailed {
		t.Errorf("outcome = %q", got.Outcome)
	}
}

func TestACLIThatCannotStartIsExecutionFailed(t *testing.T) {
	for _, verb := range []string{"up", "check", "exec"} {
		r := newRig()
		r.cli.Do = func(_ context.Context, call port.Call) port.Result {
			last := call.Args[len(call.Args)-1]
			if call.Args[0] == verb || (verb == "check" && last == "true") || (verb == "exec" && last == "git") {
				return port.Result{Code: -1, Err: port.ErrUnavailable}
			}
			return port.Result{}
		}
		got := r.run(context.Background(), session.Streams{}, "git")
		if got.Outcome != session.ExecutionFailed || got.Exited {
			t.Errorf("%s: %+v", verb, got)
		}
	}
}

func TestACommandEndedBySignalHasNoKnownExit(t *testing.T) {
	r := newRig()
	r.cli.Do = func(_ context.Context, call port.Call) port.Result {
		if call.Args[len(call.Args)-1] == "git" {
			return port.Result{Code: -1}
		}
		return port.Result{}
	}
	if got := r.run(context.Background(), session.Streams{}, "git"); got.Exited || !got.Started || got.Outcome != "" {
		t.Errorf("result = %+v", got)
	}
}

func TestUpHasItsOwnBoundAndTheCheckHasTheCallLimit(t *testing.T) {
	r := newRig()
	r.runner.Up = 20 * time.Millisecond
	r.cli.Do = func(ctx context.Context, call port.Call) port.Result {
		<-ctx.Done()
		return port.Result{Code: -1}
	}
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.StartupTimeout || got.Operation != "devcontainer up" || len(r.cli.Calls) != 1 || got.Cleanup != session.Complete {
		t.Errorf("up: %+v after %d calls", got, len(r.cli.Calls))
	}
	// The bound of up is 600 seconds and the check's the call limit: a live deadline shows both.
	r = newRig()
	var deadlines []time.Duration
	r.cli.Do = func(ctx context.Context, call port.Call) port.Result {
		if d, ok := ctx.Deadline(); ok {
			deadlines = append(deadlines, time.Until(d))
		}
		return port.Result{}
	}
	r.run(context.Background(), session.Streams{}, "git")
	if len(deadlines) != 2 || deadlines[0] < budget.UpDuration-5*time.Second || deadlines[0] > budget.UpDuration || deadlines[1] > budget.CallDuration || deadlines[1] < budget.CallDuration-5*time.Second {
		t.Errorf("deadlines of up, check and command = %v", deadlines)
	}
}

func TestACheckThatOutlastsItsBoundIsACallTimeout(t *testing.T) {
	r := newRig()
	r.runner.Check = 20 * time.Millisecond
	r.cli.Do = func(ctx context.Context, call port.Call) port.Result {
		if call.Args[len(call.Args)-1] == "true" {
			<-ctx.Done()
			return port.Result{Code: -1}
		}
		return port.Result{}
	}
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.CallTimeout || got.Operation != "devcontainer exec check" || len(r.cli.Calls) != 2 || got.Cleanup != session.Complete {
		t.Errorf("result %+v after %d calls", got, len(r.cli.Calls))
	}
}

func TestAnInterruptDuringAnyCallKeepsTheSignalAndCleans(t *testing.T) {
	for _, verb := range []string{"up", "check", "exec"} {
		ctx, cancel := context.WithCancelCause(context.Background())
		r := newRig()
		r.cli.Do = func(c context.Context, call port.Call) port.Result {
			last := call.Args[len(call.Args)-1]
			if call.Args[0] == verb || (verb == "check" && last == "true") || (verb == "exec" && last == "git") {
				cancel(session.Interrupt{Signal: "SIGTERM"})
				<-c.Done()
				return port.Result{Code: -1}
			}
			return port.Result{}
		}
		got := r.run(ctx, session.Streams{}, "git")
		if got.Signal != "SIGTERM" || got.Outcome != "" || got.Exited || got.Cleanup != session.Complete {
			t.Errorf("%s: %+v", verb, got)
		}
	}
}

func TestCleanupFailuresAreIncomplete(t *testing.T) {
	r := newRig()
	r.engine.Err = porttest.ErrFailure
	if got := r.run(context.Background(), session.Streams{}, "git"); got.Cleanup != session.Incomplete || !r.files.Removed {
		t.Errorf("engine failure: cleanup %q, directory removed %v", got.Cleanup, r.files.Removed)
	}
	r = newRig()
	r.files.RemoveErr = porttest.ErrFailure
	if got := r.run(context.Background(), session.Streams{}, "git"); got.Cleanup != session.Incomplete || len(r.engine.Labels) != 1 {
		t.Errorf("directory failure: cleanup %q, removals %d", got.Cleanup, len(r.engine.Labels))
	}
}

func TestRefusalsBeforeAnythingIsCreated(t *testing.T) {
	for name, c := range map[string]struct {
		set     func(*rig)
		outcome session.Outcome
	}{
		"plan":    {func(r *rig) { r.files.PlanErr = porttest.ErrFailure }, session.Invalid},
		"entropy": {func(r *rig) { r.runner.Entropy = entropy{outcome: session.IdentityFailed} }, session.IdentityFailed},
		"create":  {func(r *rig) { r.files.CreateErr = porttest.ErrFailure }, session.IntentWrite},
	} {
		r := newRig()
		c.set(r)
		got := r.run(context.Background(), session.Streams{}, "git")
		if got.Outcome != c.outcome || got.Reference != "" || len(r.cli.Calls) != 0 || len(r.engine.Labels) != 0 {
			t.Errorf("%s: %+v, %d calls, %d removals", name, got, len(r.cli.Calls), len(r.engine.Labels))
		}
	}
}

func TestAConfigurationThatCannotBeWrittenStartsNothingAndCleans(t *testing.T) {
	r := newRig()
	r.files.WriteErr = porttest.ErrFailure
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.IntentWrite || len(r.cli.Calls) != 0 || !r.files.Removed || got.Reference != wantLabel || got.Cleanup != session.Complete {
		t.Errorf("result %+v, %d calls, removed %v", got, len(r.cli.Calls), r.files.Removed)
	}
}

func TestTheGeneratedConfigurationIsTheProjectsPlusTheLayer(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Project = map[string]any{"image": "x", "remoteUser": "vscode", "runArgs": []any{"--label=a=b"}}
	r.run(context.Background(), session.Streams{}, "git")
	want := map[string]any{
		"image": "x", "remoteUser": "1001:1002", "containerUser": "1001:1002", "updateRemoteUserUID": false,
		"workspaceMount": "type=bind,source=/checkout,target=/workspace", "workspaceFolder": "/workspace", "remoteEnv": map[string]any{"HOME": "/home/vscode"},
		"runArgs": []any{"--label=a=b", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=4096", "--read-only", "--network=none", "--tmpfs=/tmp:rw,exec,nosuid,nodev,mode=1777", "--tmpfs=/var/devcontainer", "--tmpfs=/home/vscode:rw,exec,nosuid,nodev,mode=1777", "--mount=type=bind,source=/state/runs/0123456789abcdef0123456789abcdef/environment,target=/etc/environment"},
	}
	if !reflect.DeepEqual(r.files.Written, want) {
		t.Errorf("written = %v\nwant %v", r.files.Written, want)
	}
}

func TestASocketInTheCheckoutIsRefusedBeforeAnythingIsCreated(t *testing.T) {
	r := newRig()
	r.files.SocketsErr = port.ErrSocket
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.IsolationUnverified || got.Reference != "" || got.Started || len(r.cli.Calls) != 0 || len(r.engine.Labels) != 0 || len(r.files.Created) != 0 {
		t.Errorf("result %+v, %d calls, %d removals, %d directories", got, len(r.cli.Calls), len(r.engine.Labels), len(r.files.Created))
	}
}

func TestAScanThatCannotFinishIsAnInspectionFailureBeforeAnythingIsCreated(t *testing.T) {
	r := newRig()
	r.files.SocketsErr = porttest.ErrFailure
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.IsolationInspection || len(r.cli.Calls) != 0 || len(r.files.Created) != 0 {
		t.Errorf("result %+v, %d calls, %d directories", got, len(r.cli.Calls), len(r.files.Created))
	}
}

func TestEveryCallRunsAsTheApprovedUserAndGroup(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Project = map[string]any{"image": "x", "containerUser": "1001", "remoteUser": "1001"}
	var overrides []string
	r.cli.Do = func(_ context.Context, call port.Call) port.Result {
		for i, a := range call.Args {
			if a == "--override-config" {
				overrides = append(overrides, call.Args[i+1])
			}
		}
		return port.Result{}
	}
	r.run(context.Background(), session.Streams{}, "id")
	if len(overrides) != 3 || r.files.Written["containerUser"] != "1001:1002" || r.files.Written["remoteUser"] != "1001:1002" {
		t.Errorf("%d calls with the generated configuration, users %v and %v", len(overrides), r.files.Written["containerUser"], r.files.Written["remoteUser"])
	}
}

// onlyTheCommand answers the call that runs the command, and nothing else.
func onlyTheCommand(answer func(context.Context, port.Call) port.Result) func(context.Context, port.Call) port.Result {
	return func(ctx context.Context, call port.Call) port.Result {
		if call.Args[0] == "exec" && call.Args[len(call.Args)-1] == "git" {
			return answer(ctx, call)
		}
		return port.Result{}
	}
}

func TestACommandThatCannotStartIsExecutionFailedAfterItWasStarted(t *testing.T) {
	r := newRig()
	r.cli.Do = onlyTheCommand(func(context.Context, port.Call) port.Result {
		return port.Result{Code: -1, Err: port.ErrUnavailable}
	})
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.ExecutionFailed || !got.Started || got.Exited || got.Cleanup != session.Complete {
		t.Errorf("result %+v", got)
	}
}

func TestAHostSignalDuringTheCommandIsReportedAndStillCleansUp(t *testing.T) {
	r := newRig()
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	r.cli.Do = onlyTheCommand(func(context.Context, port.Call) port.Result {
		cancel(session.Interrupt{Signal: "interrupt"})
		return port.Result{Code: 130}
	})
	got := r.run(ctx, session.Streams{}, "git")
	if got.Signal != "interrupt" || !got.Started || got.Exited || got.Outcome != "" || got.Cleanup != session.Complete || !r.files.Removed {
		t.Errorf("result %+v, removed %v", got, r.files.Removed)
	}
}

func TestOnlyTheLastOfTheCLIsStandardErrorIsShown(t *testing.T) {
	r := newRig()
	r.cli.Do = func(_ context.Context, call port.Call) port.Result {
		if call.Args[0] != "up" {
			return port.Result{}
		}
		_, _ = call.Err.Write(bytes.Repeat([]byte("a"), 40000))
		_, _ = call.Err.Write(bytes.Repeat([]byte("b"), 40000))
		return port.Result{Code: 1}
	}
	var errs bytes.Buffer
	r.run(context.Background(), session.Streams{Err: &errs}, "git")
	want := strings.Repeat("a", stderrBound-40000) + strings.Repeat("b", 40000)
	if errs.String() != want {
		t.Errorf("shown %d bytes, want the last %d", errs.Len(), len(want))
	}
}

func TestEveryCallWorksInTheApprovedWorkspaceFolderOfTheBoundCheckout(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Workspace = "/workspace/nested"
	r.run(context.Background(), session.Streams{}, "git")
	if r.files.Written["workspaceMount"] != "type=bind,source=/checkout,target=/workspace" || r.files.Written["workspaceFolder"] != "/workspace/nested" {
		t.Errorf("workspace = %v, %v", r.files.Written["workspaceMount"], r.files.Written["workspaceFolder"])
	}
}

func TestEachCleanupCallHasItsOwnTimeAfterASlowList(t *testing.T) {
	r := newRig()
	r.runner.Call = 400 * time.Millisecond
	r.engine.Found = []string{"one", "two"}
	r.engine.Delay = 150 * time.Millisecond
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Cleanup != session.Complete || !slices.Equal(r.engine.Removed, []string{"one", "two"}) {
		t.Fatalf("cleanup %q, removed %v", got.Cleanup, r.engine.Removed)
	}
	// The list used 150ms of 400, and each removal still began with nearly all of its own 400ms.
	if len(r.engine.Left) != 3 {
		t.Fatalf("calls with a deadline: %v", r.engine.Left)
	}
	for i, left := range r.engine.Left {
		if left < 300*time.Millisecond {
			t.Errorf("call %d had %v left of 400ms", i+1, left)
		}
	}
}

func TestACleanupRemovalThatFailsDoesNotStopTheOthers(t *testing.T) {
	r := newRig()
	r.engine.Found = []string{"one", "two"}
	r.engine.RemoveErr = porttest.ErrFailure
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Cleanup != session.Incomplete || !slices.Equal(r.engine.Removed, []string{"one", "two"}) || !r.files.Removed {
		t.Errorf("cleanup %q, removed %v, directory removed %v", got.Cleanup, r.engine.Removed, r.files.Removed)
	}
}

func TestTheCommandIsGivenToExecAfterASeparatorThatTheCheckDoesNotNeed(t *testing.T) {
	for _, argv := range [][]string{{"git", "status"}, {"--help"}, {"-x", "--", "b"}} {
		r := newRig()
		r.run(context.Background(), session.Streams{}, argv...)
		if len(r.cli.Calls) != 3 {
			t.Fatalf("%d calls", len(r.cli.Calls))
		}
		got := r.cli.Calls[2].Args
		n := len(argv)
		if got[0] != "exec" || got[len(got)-n-1] != "--" || !slices.Equal(got[len(got)-n:], argv) {
			t.Errorf("%q: command call %q", argv, got)
		}
	}
}

func TestALocalFeatureFolderThatChangedIsAnApprovalChangeBeforeTheCLIIsCalled(t *testing.T) {
	r := newRig()
	r.files.PrepareErr = port.ErrChanged
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.ApprovalChanged || len(r.cli.Calls) != 0 || r.files.Written != nil || !r.files.Removed || got.Cleanup != session.Complete {
		t.Errorf("result %+v, %d calls, written %v, removed %v", got, len(r.cli.Calls), r.files.Written, r.files.Removed)
	}
}

func TestACopyThatCannotBePreparedIsInvalidAndStartsNothing(t *testing.T) {
	r := newRig()
	r.files.PrepareErr = porttest.ErrFailure
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.Invalid || len(r.cli.Calls) != 0 || !r.files.Removed {
		t.Errorf("result %+v, %d calls, removed %v", got, len(r.cli.Calls), r.files.Removed)
	}
}

func TestTheCLIIsGivenThePreparedFoldersAndThePlanIsPrepared(t *testing.T) {
	r := newRig()
	r.files.FoldersValue = port.Folders{Workspace: "/state/features/k", Config: "/state/features/k/.devcontainer/devcontainer.json"}
	r.files.PlanValue.Project = map[string]any{"image": "x", "mounts": []any{"source=${localWorkspaceFolder},target=/m", "${localWorkspaceFolderBasename}"}}
	r.run(context.Background(), session.Streams{}, "git")
	if len(r.files.Prepared) != 1 || r.files.Prepared[0].Root != "/checkout" {
		t.Errorf("prepared %+v", r.files.Prepared)
	}
	if len(r.cli.Calls) == 0 || !slices.Equal(r.cli.Calls[0].Args[1:5], []string{"--workspace-folder", "/state/features/k", "--config", "/state/features/k/.devcontainer/devcontainer.json"}) {
		t.Fatalf("calls %+v", r.cli.Calls)
	}
	mounts, _ := r.files.Written["mounts"].([]any)
	if len(mounts) != 2 || mounts[0] != "source=/checkout,target=/m" || mounts[1] != "checkout" {
		t.Errorf("mounts %v: the checkout's variables must point at the checkout", mounts)
	}
}

func TestTheProjectIsLeftAloneWhenTheCLIWorksInTheCheckout(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Project = map[string]any{"image": "x", "mounts": []any{"${localWorkspaceFolder}"}}
	r.run(context.Background(), session.Streams{}, "git")
	mounts, _ := r.files.Written["mounts"].([]any)
	if len(mounts) == 0 || mounts[0] != "${localWorkspaceFolder}" {
		t.Errorf("mounts %v", mounts)
	}
}

// slice-105: the run's standard input goes to the command's exec alone; up and the check read nothing.
func TestOnlyTheCommandIsGivenTheRunsStandardInput(t *testing.T) {
	r := newRig()
	in := strings.NewReader("one\ntwo\n")
	got := r.run(context.Background(), session.Streams{In: in}, "cat")
	if !got.Exited || len(r.cli.Calls) != 3 {
		t.Fatalf("result %+v after %d calls", got, len(r.cli.Calls))
	}
	for i, want := range []port.Reader{nil, nil, in} {
		if r.cli.Calls[i].In != want {
			t.Errorf("call %d was given input %v, want %v", i, r.cli.Calls[i].In, want)
		}
	}
}

// A volume the approved configuration cannot give the engine ends the run before the engine is called,
// as a configuration the run cannot use, with the way on written for the person; the directory made for
// the run is removed.
func TestAVolumeThatCannotBeWrittenEndsTheRunBeforeUpWithTheWayOn(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Project = map[string]any{"image": "x", "runArgs": []any{"--volume=${localWorkspaceFolder}/shared:/opt/shared:z"}}
	r.files.PlanValue.MountSources = []port.MountSource{{Source: "shared", Resolved: "/srv/a:b"}}
	var errs bytes.Buffer
	got := r.run(context.Background(), session.Streams{Err: &errs}, "git")
	if got.Outcome != session.ConfigurationInvalid || len(r.cli.Calls) != 0 || !strings.Contains(errs.String(), "rename the folder or drop the option") {
		t.Errorf("outcome %q, %d calls, error output %q", got.Outcome, len(r.cli.Calls), errs.String())
	}
	if got.Cleanup != session.Complete {
		t.Errorf("cleanup %q, want %q", got.Cleanup, session.Complete)
	}
}
