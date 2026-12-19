// Package domain runs one command through the devcontainer CLI: it generates the
// run's configuration, brings the container up, checks it, runs the command and
// removes what it labeled, on every ending.
package domain

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"time"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

// stderrBound is the most of the CLI's standard error a failed up or check shows.
const stderrBound = 64 << 10

// Runner is the run slice's port.Runner for the CLI path.
type Runner struct {
	Files  port.Files
	CLI    port.CLI
	Engine port.Engine
	// Egress makes an open run's network and proxy; offline runs never call it.
	Egress  port.Egress
	Entropy session.Entropy
	// Turn is what the caller named for this run: its mounts and the variables it passes.
	Turn port.Turn
	// Up bounds devcontainer up alone; zero is budget.UpDuration.
	Up time.Duration
	// Check bounds the check alone; zero is budget.CallDuration.
	Check time.Duration
	// Call bounds each engine call of the cleanup; zero is budget.CallDuration.
	Call time.Duration
}

// Run follows the run's six steps. Whatever ends it, the labeled container and the
// run's directory are removed within the call limit.
func (r Runner) Run(ctx context.Context, durable approval.Durable, argv []string, streams session.Streams) (result session.RunResult) {
	refuse := func(outcome session.Outcome) session.RunResult {
		return session.RunResult{Result: session.Result{Outcome: outcome}}
	}
	plan, err := r.Files.Plan(durable.Frozen.Settings, durable.Frozen.Checkout.Root)
	if err != nil {
		return refuse(session.Invalid)
	}
	// Milestone one refuses any Unix socket in the checkout at startup, before anything is created.
	if err := r.Files.Sockets(plan); errors.Is(err, port.ErrSocket) {
		return refuse(session.IsolationUnverified)
	} else if err != nil {
		return refuse(session.IsolationInspection)
	}
	// The grant's current bytes, read before anything is created: a source that cannot give a token
	// now ends the run here. The caller's variables come first and the token last, so the token wins
	// a name they share.
	var secret []string
	for _, variable := range r.Turn.Variables {
		secret = append(secret, variable.Name+"="+variable.Value)
	}
	if plan.Token != "" {
		value, err := r.Files.Token(plan)
		if err != nil {
			return refuse(session.CredentialRefused)
		}
		secret = append(secret, port.TokenVariable+"="+value)
	}
	token, outcome := r.Entropy.Token()
	if outcome != "" {
		return refuse(outcome)
	}
	token = token[:32]
	label := port.LabelKey + "=" + token
	dir, err := r.Files.Create(token)
	if err != nil {
		return refuse(session.IntentWrite)
	}
	result.Reference = label
	defer func() { result.Cleanup = r.cleanup(ctx, plan, label, dir) }()
	folders, err := r.Files.Prepare(plan)
	if errors.Is(err, port.ErrChanged) {
		result.Outcome = session.ApprovalChanged
		return result
	}
	if err != nil {
		result.Outcome = session.Invalid
		return result
	}
	project := plan.Project
	if folders.Workspace != plan.Root {
		// The CLI resolves these two against its workspace folder, which is the kept copy.
		project = Substitute(project, plan.Root)
	}
	// A bind source the approval resolved through a link is mounted at the place it approved.
	project, err = Redirect(project, plan.Root, plan.MountSources, plan.EnvFiles, plan.Inherited)
	if err != nil {
		if streams.Err != nil {
			_, _ = streams.Err.Write([]byte(err.Error() + "\n"))
		}
		result.Outcome = session.ConfigurationInvalid
		return result
	}
	var route *port.Route
	if plan.Open {
		started, err := r.start(ctx, plan, durable, token, label)
		if err != nil {
			// a host signal that cut the start short ends the run as the signal does, not as a failed up
			if stopped, done := r.stopped(ctx, false, "", result); done {
				return stopped
			}
			if streams.Err != nil {
				_, _ = streams.Err.Write([]byte(err.Error() + "\n"))
			}
			result.Outcome = session.UpFailed
			return result
		}
		route = &started
	}
	config := Compose(project, dir.Environment(), plan.UID+":"+plan.GID, plan.Root, plan.Workspace, route, plan.Token != "", r.Turn)
	ready := antigravity(plan, config)
	// The check also makes each harness's folder, in the run's own home, before the command starts.
	var setup []string
	if plan.AntigravityData != "" {
		setup = append(setup, antigravityLink)
	}
	if plan.CodexLogin != "" {
		config = WithCodexLogin(config, plan.CodexLogin)
		setup = append(setup, codexHome)
	}
	if plan.PiLogin != "" {
		config = withPiLogin(config, plan.PiLogin)
		setup = append(setup, linkPiLogin)
	}
	if plan.CodexLogin != "" || plan.PiLogin != "" {
		ready = []string{"--", "sh", "-c", strings.Join(setup, " && ")}
	}
	override, err := dir.Write(config)
	if err != nil {
		result.Outcome = session.IntentWrite
		return result
	}
	options := []string{"--workspace-folder", folders.Workspace, "--config", folders.Config, "--override-config", override, "--id-label", label}
	call := func(ctx context.Context, verb string, rest []string, in port.Reader, out, errs port.Writer) port.Result {
		args := append(append([]string{verb}, options...), rest...)
		// Only up builds the container, so only up is given the feature the product adds.
		if verb == "up" && plan.Additional != "" {
			args = append(args, "--additional-features", plan.Additional)
		}
		// The token is only for exec, which expands the reference in remoteEnv from its own environment.
		// Up would expand it anywhere the configuration names the variable (a container environment
		// entry, a runArgs env flag, a feature option) and show it to lifecycle hooks.
		var env []string
		if verb != "up" {
			env = secret
		}
		return r.CLI.Run(ctx, port.Call{Args: args, Endpoint: plan.Endpoint, Env: env, In: in, Out: out, Err: errs})
	}

	up := r.Up
	if up == 0 {
		up = budget.UpDuration
	}
	upCtx, end := context.WithTimeout(ctx, up)
	var shown tail
	// Ahead of up, whose lifecycle commands already find the login mounted.
	if plan.PiLogin != "" && streams.Err != nil {
		_, _ = streams.Err.Write([]byte(piLoginWarning))
	}
	started := call(upCtx, "up", nil, nil, nil, &shown)
	timedOut := upCtx.Err() != nil
	end()
	if stopped, done := r.stopped(ctx, timedOut, "devcontainer up", result); done {
		return stopped
	}
	if failed := r.failure(started, session.UpFailed, &shown, streams, result); failed != nil {
		return *failed
	}

	check := r.Check
	if check == 0 {
		check = budget.CallDuration
	}
	checkCtx, end := context.WithTimeout(ctx, check)
	shown = tail{}
	checked := call(checkCtx, "exec", ready, nil, nil, &shown)
	timedOut = checkCtx.Err() != nil
	end()
	if stopped, done := r.stopped(ctx, timedOut, "devcontainer exec check", result); done {
		return stopped
	}
	if failed := r.failure(checked, session.CheckFailed, &shown, streams, result); failed != nil {
		return *failed
	}

	// "--" ends the CLI's own options, so a command whose first word starts with "-" is the command's.
	finished := call(ctx, "exec", append([]string{"--"}, argv...), streams.In, streams.Out, streams.Err)
	result.Started = true
	if interrupt, ok := context.Cause(ctx).(session.Interrupt); ok {
		result.Signal = interrupt.Signal
		return result
	}
	if finished.Err != nil {
		result.Outcome = session.ExecutionFailed
		return result
	}
	if finished.Code >= 0 {
		result.Exited, result.Exit = true, finished.Code
	}
	return result
}

// start makes an open run's network and proxy, the engine calls bounded together by the startup
// budget's call limit for each of the four it makes.
func (r Runner) start(ctx context.Context, plan port.Plan, durable approval.Durable, token, label string) (port.Route, error) {
	limit := r.Call
	if limit == 0 {
		limit = budget.CallDuration
	}
	call, end := context.WithTimeout(ctx, 4*limit)
	defer end()
	return r.Egress.Start(call, plan.Endpoint, port.Open{Label: label, Token: token, UID: plan.UID, GID: plan.GID, ProxyImageID: durable.ProxyImageID})
}

// stopped is an ending the caller did not choose: the host signal, or the bound of one call.
func (r Runner) stopped(ctx context.Context, timedOut bool, operation string, result session.RunResult) (session.RunResult, bool) {
	if interrupt, ok := context.Cause(ctx).(session.Interrupt); ok {
		result.Signal = interrupt.Signal
		return result, true
	}
	if !timedOut || ctx.Err() != nil {
		return result, false
	}
	result.Operation = operation
	result.Outcome = session.CallTimeout
	if operation == "devcontainer up" {
		result.Outcome = session.StartupTimeout
	}
	return result, true
}

// failure is a call that did not end with exit zero: its standard error is shown
// before the run's own refusal, and the command is never run.
func (r Runner) failure(done port.Result, outcome session.Outcome, shown *tail, streams session.Streams, result session.RunResult) *session.RunResult {
	if done.Err == nil && done.Code == 0 {
		return nil
	}
	if streams.Err != nil {
		_, _ = streams.Err.Write(shown.bytes())
	}
	result.Outcome = outcome
	if done.Err != nil {
		result.Outcome = session.ExecutionFailed
	}
	return &result
}

// cleanup removes the labeled containers, then the run's directory. It runs even
// after the run's context ended, and each engine call has the call limit to itself, so a
// slow list leaves every removal its own time.
func (r Runner) cleanup(ctx context.Context, plan port.Plan, label string, dir port.Dir) session.Outcome {
	limit := r.Call
	if limit == 0 {
		limit = budget.CallDuration
	}
	bounded := func(do func(context.Context) error) error {
		call, end := context.WithTimeout(context.WithoutCancel(ctx), limit)
		defer end()
		return do(call)
	}
	outcome := session.Complete
	var ids []string
	// An open run's proxy container carries its own label, so it is listed by that one too.
	labels := []string{label}
	if plan.Open {
		labels = append(labels, port.ProxyLabelKey+"="+strings.TrimPrefix(label, port.LabelKey+"="))
	}
	for _, each := range labels {
		if bounded(func(call context.Context) (err error) {
			found, err := r.Engine.List(call, plan.Endpoint, each)
			ids = append(ids, found...)
			return err
		}) != nil {
			outcome = session.Incomplete
		}
	}
	for _, id := range ids {
		if bounded(func(call context.Context) error { return r.Engine.Remove(call, plan.Endpoint, id) }) != nil {
			outcome = session.Incomplete
		}
	}
	// The networks go after the containers on them: an engine refuses to remove one that has an endpoint.
	if plan.Open && bounded(func(call context.Context) error { return r.Egress.Remove(call, plan.Endpoint, label) }) != nil {
		outcome = session.Incomplete
	}
	if dir.Remove() != nil {
		outcome = session.Incomplete
	}
	return outcome
}

// tail keeps the last stderrBound bytes written to it.
type tail struct{ data []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if len(t.data) > stderrBound {
		t.data = bytes.Clone(t.data[len(t.data)-stderrBound:])
	}
	return len(p), nil
}

func (t *tail) bytes() []byte { return t.data }
