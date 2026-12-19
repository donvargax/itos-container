// Package porttest holds in-memory fakes of the run's ports. They do no I/O.
package porttest

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// Files is an in-memory port.Files.
type Files struct {
	PlanValue              port.Plan
	RootSeen               string
	PlanErr                error
	CreateErr, WriteErr    error
	SocketsErr             error
	PrepareErr             error
	Prepared               []port.Plan
	FoldersValue           port.Folders
	RemoveErr              error
	Created                []string
	Written                map[string]any
	Removed                bool
	SettingsSeen, DirToken string
	// TokenValue and TokenErr answer Token; Tokens counts the reads.
	TokenValue string
	TokenErr   error
	Tokens     int
}

func (f *Files) Token(port.Plan) (string, error) {
	f.Tokens++
	return f.TokenValue, f.TokenErr
}

func (f *Files) Plan(settings, root string) (port.Plan, error) {
	f.SettingsSeen, f.RootSeen = settings, root
	return f.PlanValue, f.PlanErr
}

func (f *Files) Sockets(port.Plan) error { return f.SocketsErr }

// Prepare answers FoldersValue, or the checkout and its file when none is set.
func (f *Files) Prepare(plan port.Plan) (port.Folders, error) {
	f.Prepared = append(f.Prepared, plan)
	if f.PrepareErr != nil {
		return port.Folders{}, f.PrepareErr
	}
	if f.FoldersValue != (port.Folders{}) {
		return f.FoldersValue, nil
	}
	return port.Folders{Workspace: plan.Root, Config: plan.Config}, nil
}

func (f *Files) Create(token string) (port.Dir, error) {
	if f.CreateErr != nil {
		return nil, f.CreateErr
	}
	f.DirToken = token
	f.Created = append(f.Created, token)
	return &dir{files: f, path: "/state/runs/" + token}, nil
}

type dir struct {
	files *Files
	path  string
}

func (d *dir) Environment() string { return d.path + "/environment" }

func (d *dir) Write(config map[string]any) (string, error) {
	if d.files.WriteErr != nil {
		return "", d.files.WriteErr
	}
	d.files.Written = config
	return d.path + "/override.json", nil
}

func (d *dir) Remove() error {
	d.files.Removed = true
	return d.files.RemoveErr
}

// CLI is a scripted port.CLI: Do answers each call.
type CLI struct {
	mu    sync.Mutex
	Calls []port.Call
	Do    func(context.Context, port.Call) port.Result
}

func (c *CLI) Run(ctx context.Context, call port.Call) port.Result {
	c.mu.Lock()
	c.Calls = append(c.Calls, call)
	do := c.Do
	c.mu.Unlock()
	if do == nil {
		return port.Result{}
	}
	return do(ctx, call)
}

// Engine records what it was asked to list and to remove. Found is what a list returns; Delay
// is how long each call takes, ending early when its context does.
type Engine struct {
	Err       error // fails every list
	RemoveErr error // fails every removal
	Found     []string
	Delay     time.Duration
	Endpoints []string
	Labels    []string
	LiveCtx   []bool          // whether each list's context was still live
	Removed   []string        // the IDs removed
	Left      []time.Duration // the time each call's context had left when it was made
	Log       *[]string       // shared with an Egress, to see the order of removals
}

func (e *Engine) wait(ctx context.Context) {
	if deadline, ok := ctx.Deadline(); ok {
		e.Left = append(e.Left, time.Until(deadline))
	}
	select {
	case <-time.After(e.Delay):
	case <-ctx.Done():
	}
}

func (e *Engine) List(ctx context.Context, endpoint, label string) ([]string, error) {
	e.Endpoints, e.Labels = append(e.Endpoints, endpoint), append(e.Labels, label)
	e.LiveCtx = append(e.LiveCtx, ctx.Err() == nil)
	e.wait(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return e.Found, e.Err
}

func (e *Engine) Remove(ctx context.Context, _, id string) error {
	e.wait(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	e.Removed = append(e.Removed, id)
	if e.Log != nil {
		*e.Log = append(*e.Log, "remove-container")
	}
	return e.RemoveErr
}

// Egress records an open run's network and proxy: what Start was given, what Remove was asked to
// delete, and in what order the two happened relative to the Engine's removals, which share Log.
type Egress struct {
	StartErr, RemoveErr error
	Route               port.Route
	Opens               []port.Open
	Endpoints, Labels   []string
	Log                 *[]string
	// Wait, when set, runs inside Start with the call's context; its error is Start's.
	Wait func(context.Context) error
}

func (e *Egress) note(entry string) {
	if e.Log != nil {
		*e.Log = append(*e.Log, entry)
	}
}

func (e *Egress) Start(ctx context.Context, endpoint string, open port.Open) (port.Route, error) {
	e.Opens, e.Endpoints = append(e.Opens, open), append(e.Endpoints, endpoint)
	e.note("start")
	if e.Wait != nil {
		return port.Route{}, e.Wait(ctx)
	}
	return e.Route, e.StartErr
}

func (e *Egress) Remove(_ context.Context, _, label string) error {
	e.Labels = append(e.Labels, label)
	e.note("remove-networks")
	return e.RemoveErr
}

// ErrFailure is an error for a fake to return.
var ErrFailure = errors.New("fixture failure")
