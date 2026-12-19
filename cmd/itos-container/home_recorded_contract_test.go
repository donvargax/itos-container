package main

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	sf "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// Home cases that start from recorded homes and sessions, with no run by this launcher.

func recordedHomeBudget(t *testing.T, operation string) {
	homeContractClock(t, func(t *testing.T) {
		f := newHomeLocalFixture(t, "1000", "1000")
		var cancel context.CancelFunc
		f.ctx, cancel = context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		release := make(chan struct{})
		go func() { <-f.ctx.Done(); close(release) }()
		switch operation {
		case "home inspection during status", "reconciliation during stop":
			f.seedHomeSession(t, "unstarted")
			f.engine.HomeBefore = func(event string) {
				if event == "inspect" {
					<-release
				}
			}
		default:
			t.Fatal(operation)
		}
		start := time.Now()
		code := 0
		switch operation {
		case "home inspection during status":
			code, _, _ = f.command(t, "status", "--json")
		case "reconciliation during stop":
			code, _, _ = f.command(t, "stop", strings.Repeat("b", 64), "--json")
		default:
			t.Fatal(operation)
		}
		if code != 75 || time.Since(start) > 31*time.Second {
			t.Fatal("home budget restarted", code, time.Since(start))
		}
		var events []string
		if f.disk == nil {
			synctest.Wait()
			events = f.engine.Events
		} else {
			events = f.sdk.workerEvents()
		}
		for _, event := range events {
			if event == "start" {
				t.Fatal("late home observation started worker")
			}
		}
	})
}

func recordedHomeReset(t *testing.T, condition string) {
	homeManagementControl(t, "reset")
	f := newHomeLocalFixture(t, "1000", "1000")
	g := f.seedHome(t)
	switch condition {
	case "missing after external removal":
		delete(f.engine.Homes, g.Name)
	case "deleted by prior consent":
		delete(f.engine.Homes, g.Name)
		s := f.scope()
		s.Generations[0].Stage = "deleted"
		f.putScope(s)
	case "present with a retained marker":
	default:
		t.Fatal(condition)
	}
	f.consent = homeLocalConsent{yes: true}
	before := len(f.engine.Events)
	e := f.retire(t, g.ID, "reset", 0)
	for _, event := range f.engine.Events[before:] {
		if event == "create" || event == "start" || event == "signal" {
			t.Fatal("reset changed session", event)
		}
	}
	if e.Successor == nil || len(f.engine.Homes) != 0 {
		t.Fatal("reset allocated successor", e)
	}
	f.consent = homeLocalConsent{}
	again := f.retire(t, g.ID, "reset", 0)
	if again.Successor == nil || *again.Successor != *e.Successor || len(f.engine.Homes) != 0 {
		t.Fatal("old-ID reset changed successor")
	}
}

func recordedHomeDeletion(t *testing.T, identity string) {
	homeManagementControl(t, "delete")
	f := newHomeLocalFixture(t, "1000", "1000")
	g := f.seedHome(t)
	original := f.scope()
	other := original
	switch identity {
	case "host GID":
		other.GID = "3001"
	case "checkout identity":
		other.Project = strings.Repeat("e", 64)
	case "local daemon":
		other.Engine.ID = "other"
	default:
		t.Fatal(identity)
	}
	b := other.Binding()
	b.Frozen.Project = other.Project
	other.Scope = homeFixtureCodec{}.Scope(b)
	other.Current = strings.Repeat("f", 64)
	other.Generations = []sp.HomeGeneration{{ID: other.Current, Name: "itos-container-home-" + other.Current, Created: "other-created", Stage: "retained", Initialized: true, Claims: []sp.HomeClaim{}}}
	f.putScope(other)
	og := other.Generations[0]
	f.engine.Homes[og.Name] = homeObservation(og, other.Scope)
	f.consent = homeLocalConsent{yes: true}
	f.retire(t, g.ID, "delete", 0)
	if !hasVolume(f.engine, og.Name) || len(f.engine.Homes) != 1 || f.scope().Generations[0].Stage != "deleted" {
		t.Fatal("deletion crossed scope")
	}
	before := len(f.engine.HomeEvents)
	f.retire(t, g.ID, "delete", 0)
	f.noHomeMutation(t, before)
	e := f.retire(t, g.ID, "reset", 0)
	if e.Successor == nil || len(f.engine.Homes) != 1 {
		t.Fatal("deleted scope reset allocated or removed storage", e)
	}
}

func recordedHomeClaimFence(t *testing.T, reference string) {
	for _, action := range []string{"reset", "delete"} {
		homeManagementControl(t, action)
		f := newHomeLocalFixture(t, "1000", "1000")
		id, worker, g := f.seedHomeSession(t, reference)
		manager := homeOtherState(t, f)
		manager.consent = homeLocalConsent{yes: true}
		var entry sp.Intent
		if reference == "running with a held session operation lock" {
			// The claiming session's operation holds its intents entry lock
			// for the operation's whole lifetime, as a live run, stop or
			// status of that project does. Claim evidence must be judged
			// without that lock: the consented action names the in-use home
			// within the operation budget, never the lock as a temporary
			// failure, and the home stays intact.
			opened, failure := f.m.registry.Store.Open(context.Background(), sp.Reference(f.m.c.Project, strings.Repeat("b", 63)+"1"))
			if failure != "" || opened == nil {
				t.Fatal("held session entry", failure)
			}
			entry = opened
		}
		before := len(f.engine.Events)
		start := time.Now()
		e := manager.retire(t, g.ID, action, 1)
		if manager.lastRule != "recovery.home-in-use" {
			t.Fatal("known claim lost its diagnosis", manager.lastRule)
		}
		if entry != nil && time.Since(start) > 10*time.Second {
			t.Fatal("claim judgment waited out the operation budget")
		}
		if entry != nil {
			entry.Close()
		}
		wantWorkers := 1
		if reference == "uncertain worker create" || reference == "paused launch before worker create" {
			wantWorkers = 0
		}
		if !slices.Equal(e.References, []string{id}) || len(f.engine.Resources) != wantWorkers {
			t.Fatal("home claim not retained", e)
		}
		for _, event := range f.engine.Events[before:] {
			if event == "signal" || event == "remove" {
				t.Fatal("management stopped worker")
			}
		}
		if _, ok := f.engine.Resources[worker]; !ok && wantWorkers != 0 {
			t.Fatal("worker removed")
		}
		if reference == "uncertain worker create" {
			// The delayed engine create becomes observable before stop. Name-only
			// absence above must not have been treated as release evidence.
			token := strings.Repeat("b", 63) + "1"
			i := f.m.b.Intent(token)
			f.engine.Resources[worker] = sp.Observation{ID: worker, Name: i.Name, ImageID: i.ImageID, Token: token, Project: i.Project, Fingerprint: i.Fingerprint, StatePresent: true, Status: "created", HomeName: g.Name, HomeExact: true, AnchorName: "itos-container-anchor-" + token, AnchorExact: true}
		}
		code, out, d := f.command(t, "stop", id, "--json")
		if code != 0 || len(f.scope().Generations[0].Claims) != 0 {
			t.Fatal("session did not release claim", code, out, d)
		}
		manager.retire(t, g.ID, action, 0)
		// A launch claiming while the terminal waits invalidates that review.
		f = newHomeLocalFixture(t, "1000", "1000")
		g = f.seedHome(t)
		f.consent = homeLocalConsent{yes: true, before: func(sp.HomeEntry, string) { f.seedHomeSession(t, reference) }}
		f.retire(t, g.ID, action, 1)
		if f.lastRule != "recovery.home-in-use" {
			t.Fatal("claim during consent lost its diagnosis", f.lastRule)
		}
		f.noHomeMutation(t, 0)
	}
}

func recordedHomeRetirementFault(t *testing.T, fault string) {
	for _, action := range []string{"reset", "delete"} {
		homeManagementControl(t, action)
		run := func(t *testing.T) {
			f := newHomeLocalFixture(t, "1000", "1000")
			g := f.seedHome(t)
			f.consent = homeLocalConsent{yes: true}
			var cancel context.CancelFunc
			release := make(chan struct{})
			switch fault {
			case "completion publication fsync fails":
				f.homes.BeforeSave = func(s sp.HomeScope) sp.Outcome {
					if s.Generations[0].Stage == "reset" || s.Generations[0].Stage == "deleted" {
						return sp.IntentWrite
					}
					return ""
				}
			case "controller dies after durable action intent":
				f.homes.BeforeSave = func(s sp.HomeScope) sp.Outcome {
					if strings.HasSuffix(s.Generations[0].Stage, "-pending") {
						f.engine.HomeFault = "inspect"
					}
					return ""
				}
			case "controller dies after removal", "removal reply lost and absence inspection unavailable":
				f.engine.HomeBefore = func(event string) {
					if event == "remove" {
						f.engine.HomeFault = "inspect"
					}
				}
			case "engine reports volume in use":
				f.engine.HomeFault = "remove"
			case "engine removal consumes remaining budget":
				f.ctx, cancel = context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				f.engine.HomeBefore = func(event string) {
					if event == "remove" {
						<-release
					}
				}
			default:
				t.Fatal(fault)
			}
			e := f.retire(t, g.ID, action, 75)
			if e.Disposition != action+"-pending" || !slices.Equal(e.Retry, []string{"itos", "container", "stop", "--home", g.ID, "--" + action}) {
				t.Fatal("missing pending action", e)
			}
			if cancel != nil {
				close(release)
				if f.disk == nil {
					synctest.Wait()
				} else {
					// The canceled HTTP reply can still be leaving the recorder.
					// Join it before changing the next request's fixture state.
					if slices.Contains(f.sdk.workerEvents(), "start") {
						t.Fatal("expired retirement started a worker")
					}
				}
			}
			f.ctx = nil
			f.homes.BeforeSave = nil
			f.engine.HomeBefore = nil
			f.engine.HomeFault = ""
			code, out, d := f.command(t, "status", "--homes", "--json")
			if code != 0 || !strings.Contains(out, action+"-pending") || !strings.Contains(out, "--"+action) {
				t.Fatal("fresh status forgot action", code, out, d)
			}
			e = f.retire(t, g.ID, action, 0)
			if e.State != "absent" {
				t.Fatal("retry did not complete", e)
			}
			before := len(f.engine.HomeEvents)
			f.retire(t, g.ID, action, 0)
			f.noHomeMutation(t, before)
			o := homeObservation(g, f.scope().Scope)
			o.Created = "replacement"
			f.engine.Homes[g.Name] = o
			f.retire(t, g.ID, action, 1)
			f.noHomeMutation(t, before)
		}
		if fault == "engine removal consumes remaining budget" {
			homeContractClock(t, run)
		} else {
			run(t)
		}
	}
}

func hasVolume(e *sf.HomeEngine, name string) bool {
	_, ok := e.Homes[name]
	return ok
}
