package main

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	sf "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

type lifecycleEvent struct {
	name, target string
	at           time.Time
	remaining    time.Duration
}

// lifecycleLocal is seeded session state behind recorded, interruptible port calls.
type lifecycleLocal struct {
	m        publicMemory
	registry sp.Registry
	eventMu  sync.Mutex
	events   []lifecycleEvent
	hook     func(context.Context, string)
}

func lifecycleLocalFixture(t *testing.T, backend string) *lifecycleLocal {
	m := publicMemoryFixture(t)
	l := &lifecycleLocal{m: m, registry: m.registry}
	if backend == "ports" {
		memory := &sf.Store{Codec: m.registry.Store.Codec, UID: "1000", GID: "1000", Root: m.c.Root,
			Snapshots: map[string][]byte{"snapshots/" + m.c.Project + "/1.json": m.storage.Directories["snapshots/"+m.c.Project].Files["1.json"]}}
		l.registry = &sf.Registry{Store: memory, Project: m.c.Project}
	}
	l.m.e.WaitFailure = ""
	// An independently seeded resource must survive every recovery.
	l.m.e.Resources[strings.Repeat("f", 64)] = sp.Observation{ID: strings.Repeat("f", 64), Name: "unrelated", ImageID: "unrelated"}
	return l
}

func (l *lifecycleLocal) event(ctx context.Context, name, target string) {
	d, _ := ctx.Deadline()
	l.eventMu.Lock()
	l.events = append(l.events, lifecycleEvent{name, target, time.Now(), time.Until(d)})
	l.eventMu.Unlock()
	if l.hook != nil {
		l.hook(ctx, name)
	}
}

func (l *lifecycleLocal) count(name string) int {
	l.eventMu.Lock()
	defer l.eventMu.Unlock()
	n := 0
	for _, e := range l.events {
		if e.name == name {
			n++
		}
	}
	return n
}

type lifecycleRegistry struct {
	sp.Registry
	l *lifecycleLocal
}

func (r lifecycleRegistry) Open(ctx context.Context, id string, ro bool) (sp.Session, sp.Outcome) {
	r.l.event(ctx, "session-open", id)
	s, f := r.Registry.Open(ctx, id, ro)
	if s == nil {
		return nil, f
	}
	return lifecycleSession{s, r.l, ctx}, f
}

type lifecycleSession struct {
	sp.Session
	l   *lifecycleLocal
	ctx context.Context
}

type lifecycleEngine struct{ l *lifecycleLocal }

func (e lifecycleEngine) OpenRun(ctx context.Context, b sp.Binding) (sp.RunConnection, sp.Outcome) {
	e.l.event(ctx, "open", b.EngineID)
	c, f := e.l.m.e.OpenRun(ctx, b)
	if c == nil {
		return nil, f
	}
	return lifecycleConnection{c, e.l}, f
}

type lifecycleConnection struct {
	sp.RunConnection
	l *lifecycleLocal
}

func (c lifecycleConnection) Check(ctx context.Context) sp.Outcome {
	c.l.event(ctx, "check", "")
	return c.RunConnection.Check(ctx)
}

func (c lifecycleConnection) Inspect(ctx context.Context, id string) (sp.Observation, sp.Inspection) {
	c.l.event(ctx, "inspect", id)
	return c.RunConnection.Inspect(ctx, id)
}

func (c lifecycleConnection) Wait(ctx context.Context, id string) (int, sp.Outcome) {
	c.l.event(ctx, "wait", id)
	return c.RunConnection.Wait(ctx, id)
}

func (c lifecycleConnection) Signal(ctx context.Context, id, signal string) sp.Outcome {
	c.l.event(ctx, signal, id)
	return c.RunConnection.Signal(ctx, id, signal)
}

func (c lifecycleConnection) Remove(ctx context.Context, id string) {
	c.l.event(ctx, "remove", id)
	c.RunConnection.Remove(ctx, id)
}
