package porttest

import (
	"context"
	"sync"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

// RunEngine is an in-memory lifecycle fake, including explicit boundary faults.
type RunEngine struct {
	CredentialMounts   []port.CredentialMount
	CredentialAcquired []byte
	OpenNil            bool
	AfterProxyWait     func()
	Networks           map[string]port.NetworkObservation
	EgressFault        string
	ProxyOutput        string
	ProxyExit          <-chan struct{}
	ProxyID            string
	Anchors            map[string]port.AnchorObservation
	eventMu            sync.Mutex
	*Engine
	WaitFailure, OpenFailure, SignalFailure port.Outcome
	Exit                                    int
	Events                                  []string
	After                                   func(string)
	AfterWait, AfterCancelledWait           func()
	WaitUntilCancel, IgnoreSignal           bool
	WaitRelease                             <-chan struct{}
}
type runConnection struct {
	*memoryConnection
	run *RunEngine
}

func (e *RunEngine) event(name string) {
	e.eventMu.Lock()
	e.Events = append(e.Events, name)
	e.eventMu.Unlock()
	if e.After != nil {
		e.After(name)
	}
}
func (e *RunEngine) OpenRun(ctx context.Context, b port.Binding) (port.RunConnection, port.Outcome) {
	if e.OpenNil {
		return nil, ""
	}
	if e.OpenFailure != "" {
		return nil, e.OpenFailure
	}
	c, f := e.Open(ctx, b)
	if f != "" {
		return nil, f
	}
	e.event("open")
	return &runConnection{memoryConnection: c.(*memoryConnection), run: e}, ""
}
func (c *runConnection) Wait(ctx context.Context, id string) (int, port.Outcome) {
	if c.isProxy(id) {
		return c.waitProxy(ctx, id)
	}
	c.run.event("wait")
	if c.run.WaitRelease != nil {
		select {
		case <-c.run.WaitRelease:
		case <-ctx.Done():
		}
	}
	c.engine.resourcesMu.Lock()
	running := c.engine.Resources[id].Running
	c.engine.resourcesMu.Unlock()
	if c.run.WaitUntilCancel && running {
		<-ctx.Done()
	}
	if ctx.Err() != nil {
		if c.run.AfterCancelledWait != nil {
			c.run.AfterCancelledWait()
		}
		return 0, port.ExecutionFailed
	}
	c.engine.resourcesMu.Lock()
	o := c.engine.Resources[id]
	o.Status = "exited"
	o.Running = false
	o.PID = 0
	c.engine.Resources[id] = o
	c.engine.resourcesMu.Unlock()
	if c.run.AfterWait != nil {
		c.run.AfterWait()
	}
	return c.run.Exit, c.run.WaitFailure
}
func (c *runConnection) Remove(ctx context.Context, id string) {
	c.memoryConnection.Remove(ctx, id)
	c.engine.resourcesMu.Lock()
	_, present := c.engine.Resources[id]
	c.engine.resourcesMu.Unlock()
	if !present {
		clear(c.run.CredentialAcquired)
		c.run.CredentialAcquired = nil
	}
}
func (c *runConnection) RemoveRun(ctx context.Context, id string) {
	if c.isProxy(id) {
		c.removeProxy(ctx, id)
		return
	}
	c.run.event("remove")
	c.Remove(ctx, id)
	if _, status := c.Inspect(ctx, id); status == port.NotFound {
		clear(c.run.CredentialAcquired)
		c.run.CredentialAcquired = nil
	}
}
func (c *runConnection) Signal(ctx context.Context, id, signal string) port.Outcome {
	if c.isProxy(id) {
		return c.signalProxy(ctx, id, signal)
	}
	c.run.event(signal)
	if ctx.Err() != nil {
		return port.ExecutionFailed
	}
	if c.run.SignalFailure != "" {
		return c.run.SignalFailure
	}
	if c.run.IgnoreSignal && signal != "SIGKILL" {
		return ""
	}
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	o := c.engine.Resources[id]
	o.Running, o.Status, o.PID = false, "exited", 0
	c.engine.Resources[id] = o
	return ""
}

// RunEngineContract observes, signals, waits for and removes a worker the fixture seeded as
// running, against the memory implementation and the SDK HTTP fixture.
func RunEngineContract(t Reporter, open func() (port.RunEngine, port.Binding, string)) {
	t.Helper()
	e, b, id := open()
	ctx := context.Background()
	c, f := e.OpenRun(ctx, b)
	if f != "" {
		t.Errorf("open: %s", f)
		return
	}
	defer c.Close()
	if o, status := c.Inspect(ctx, id); status != port.Observed || o.ID != id || !o.Running {
		t.Errorf("bad running observation: %#v %v", o, status)
	}
	if f = c.Signal(ctx, id, "SIGKILL"); f != "" {
		t.Errorf("signal: %s", f)
	}
	if exit, f := c.Wait(ctx, id); f != "" || exit != 7 {
		t.Errorf("wait: %d %s", exit, f)
	}
	c.RemoveRun(ctx, id)
	if _, status := c.Inspect(ctx, id); status != port.NotFound {
		t.Errorf("worker remains after removal")
	}
}
