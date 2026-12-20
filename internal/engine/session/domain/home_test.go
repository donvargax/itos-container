package domain

import (
	"context"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

type homeFixture struct {
	h        Homes
	registry *f.Registry
	store    *f.Homes
	engine   *f.HomeEngine
	b        port.Binding
	frozen   approval.Durable
}

func domainHomeFixture() homeFixture {
	b, sessions, engine := f.Fixture()
	b.Home = true
	sessions.Codec.(*f.Codec).Value = b
	registry := &f.Registry{Store: sessions, Project: b.Frozen.Project}
	run := &f.RunEngine{Engine: engine, Exit: 17}
	store := &f.Homes{Codec: &f.HomeCodec{}}
	homeEngine := &f.HomeEngine{RunEngine: run, Homes: map[string]port.HomeObservation{}}
	h := Homes{Store: store, Engine: homeEngine, Entropy: f.Entropy{Value: strings.Repeat("e", 64)}}
	return homeFixture{h, registry, store, homeEngine, b, approval.Durable{Frozen: b.Frozen}}
}
func (x homeFixture) seed() port.HomeGeneration {
	id := strings.Repeat("a", 64)
	key := x.store.Scope(x.b)
	g := port.HomeGeneration{ID: id, Name: "itos-container-home-" + id, Created: "original", Stage: "retained", Initialized: true, Claims: []port.HomeClaim{}}
	x.store.Scopes = map[string]port.HomeScope{key: {Schema: 1, Scope: key, Project: x.b.Frozen.Project, UID: x.b.UID, GID: x.b.GID, Engine: port.HomeEngineIdentity{Endpoint: x.b.Endpoint, ID: x.b.EngineID}, Current: id, Generations: []port.HomeGeneration{g}}}
	x.engine.Homes[g.Name] = port.HomeObservation{Name: g.Name, Created: g.Created, Driver: "local", Scope: "local", Token: id, Key: key, ExactLabels: true, EmptyOptions: true}
	return g
}
func homeOutcome(r port.HomeResult) port.Outcome {
	if len(r.Failures) == 0 {
		return ""
	}
	return r.Failures[0].Outcome
}

func TestHomeRetirementAndExactRetry(t *testing.T) {
	for _, action := range []string{"reset", "delete"} {
		for _, fault := range []string{"present", "absent", "refuse consent", "claim", "changed review", "foreign volume", "engine unavailable", "wrong engine", "intent write", "completion write", "remove", "entropy", "pending other action"} {
			t.Run(action+"/"+fault, func(t *testing.T) {
				x := domainHomeFixture()
				g := x.seed()
				key := x.store.Scope(x.b)
				consent := f.HomeConsent{Yes: true}
				want := port.Outcome("")
				switch fault {
				case "absent":
					delete(x.engine.Homes, g.Name)
				case "refuse consent":
					consent.Yes = false
					want = port.ConsentRequired
				case "claim":
					s := x.store.Scopes[key]
					s.Generations[0].Claims = []port.HomeClaim{{Session: strings.Repeat("b", 64), StateRoot: "/original", Intent: "original"}}
					x.store.Scopes[key] = s
					want = port.HomeInUse
				case "changed review":
					consent.Before = func() { s := x.store.Scopes[key]; s.Project = strings.Repeat("b", 64); x.store.Scopes[key] = s }
					want = port.Refused
				case "foreign volume":
					o := x.engine.Homes[g.Name]
					o.Token = "other"
					x.engine.Homes[g.Name] = o
					want = port.Refused
				case "engine unavailable":
					x.engine.Unavailable = true
					want = port.Incomplete
				case "wrong engine":
					x.engine.DaemonID = "other"
					want = port.Environment
				case "intent write":
					x.store.BeforeSave = func(port.HomeScope) port.Outcome { return port.IntentWrite }
					want = port.IntentWrite
				case "completion write":
					x.store.BeforeSave = func(s port.HomeScope) port.Outcome {
						if !strings.HasSuffix(s.Generations[0].Stage, "-pending") {
							return port.IntentWrite
						}
						return ""
					}
					want = port.IntentWrite
				case "remove":
					x.engine.HomeFault = "remove"
					want = port.Incomplete
				case "entropy":
					if action == "reset" {
						x.h.Entropy = f.Entropy{Value: g.ID}
						want = port.Internal
					}
				case "pending other action":
					s := x.store.Scopes[key]
					s.Generations[0].Stage = "reset-pending"
					if action == "reset" {
						s.Generations[0].Stage = "delete-pending"
					}
					x.store.Scopes[key] = s
					want = port.Refused
				}
				result := x.h.Retire(t.Context(), g.ID, action, consent)
				if homeOutcome(result) != want {
					t.Fatalf("%+v, want %s", result, want)
				}
				if want == "" {
					if result.Homes[0].State != "absent" || len(x.engine.Homes) != 0 {
						t.Fatal(result)
					}
					before := len(x.engine.HomeEvents)
					retry := x.h.Retire(t.Context(), g.ID, action, nil)
					if homeOutcome(retry) != "" || !reflect.DeepEqual(retry.Homes, result.Homes) || slices.Contains(x.engine.HomeEvents[before:], "remove") {
						t.Fatal("retry changed retired generation", retry)
					}
				}
			})
		}
	}
}

func TestHomeDiscoveryAndRefusedLookup(t *testing.T) {
	x := domainHomeFixture()
	if r := x.h.ListHomes(t.Context()); homeOutcome(r) != "" || len(r.Homes) != 0 {
		t.Fatal(r)
	}
	for _, input := range []struct {
		id, action string
		want       port.Outcome
	}{{"bad", "reset", port.Usage}, {strings.Repeat("a", 64), "bad", port.Usage}, {strings.Repeat("a", 64), "reset", port.Refused}} {
		if r := x.h.Retire(t.Context(), input.id, input.action, nil); homeOutcome(r) != input.want {
			t.Fatal(r)
		}
	}
	x.store.Failure = port.Unsafe
	if r := x.h.ListHomes(t.Context()); homeOutcome(r) != port.Unsafe || len(r.Homes) != 0 {
		t.Fatal(r)
	}
	if r := x.h.Retire(t.Context(), strings.Repeat("a", 64), "reset", nil); homeOutcome(r) != port.Unsafe {
		t.Fatal(r)
	}
}

func TestHomeRetirementDoesNotOutliveScopeLockBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		x := domainHomeFixture()
		g := x.seed()
		lock, failure := x.store.Open(t.Context(), x.store.Scope(x.b), false)
		if failure != "" {
			t.Fatal(failure)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		result := x.h.Retire(ctx, g.ID, "reset", f.HomeConsent{Yes: true})
		if homeOutcome(result) != port.HomeUnavailable || time.Since(start) != time.Second {
			t.Fatal(result, time.Since(start))
		}
		lock.Close()
		synctest.Wait()
		if len(x.engine.Homes) != 1 || slices.Contains(x.engine.HomeEvents, "remove") {
			t.Fatal("expired retirement mutated storage")
		}
	})
}

func TestHomeRecoveryCannotClaimCompletionWithoutHomeService(t *testing.T) {
	x := domainHomeFixture()
	g := x.seed()
	entry := x.session(t, &g, "absent")
	id := entry.Record().ID
	entry.Close()
	recovery := Recovery{Registry: x.registry, Engine: x.engine}
	for _, got := range []port.RecoveryResult{recovery.Status(t.Context()), recovery.Stop(t.Context(), id)} {
		if len(got.Failures) != 1 || got.Failures[0].Outcome != port.Incomplete {
			t.Fatal(got)
		}
	}
}
func TestHomeUnallocatedSuccessorCannotBeRetired(t *testing.T) {
	x := domainHomeFixture()
	g := x.seed()
	s := x.store.Scopes[x.store.Scope(x.b)]
	s.Generations[0].Stage = "awaiting-allocation"
	s.Generations[0].Created = ""
	s.Generations[0].Initialized = false
	x.store.Scopes[s.Scope] = s
	delete(x.engine.Homes, g.Name)
	result := x.h.Retire(t.Context(), g.ID, "delete", f.HomeConsent{Yes: true})
	if homeOutcome(result) != port.Incomplete {
		t.Fatal(result)
	}
}

// Another checkout's interrupted first run leaves a created scope directory
// with no published record. It must not invalidate this UID's catalog or stop
// retirement of the homes the catalog does hold.
func TestHomeCatalogIgnoresUnallocatedScopeDirectories(t *testing.T) {
	x := domainHomeFixture()
	g := x.seed()
	seeded := x.store.Scope(x.b)
	// Pick another identity whose scope key sorts before the seeded one, so
	// the catalog scan must continue past the empty directory.
	other := x.b
	other.GID = ""
	var empty string
	for i := 0; i < 64; i++ {
		other.GID = strconv.Itoa(1000 + i)
		if empty = x.store.Scope(other); empty != seeded && empty < seeded {
			break
		}
	}
	if empty == "" || empty > seeded {
		t.Fatal("no earlier scope key found")
	}
	created, failure := x.store.Open(t.Context(), empty, true)
	if failure != "" || created == nil {
		t.Fatal(failure)
	}
	created.Close()
	if r := x.h.ListHomes(t.Context()); homeOutcome(r) != "" || len(r.Homes) != 1 || r.Homes[0].ID != g.ID {
		t.Fatal(r)
	}
	if r := x.h.Retire(t.Context(), g.ID, "delete", f.HomeConsent{Yes: true}); homeOutcome(r) != "" || len(x.engine.Homes) != 0 {
		t.Fatal(r)
	}
	// A home inside the empty scope is simply unknown, not an invalid catalog.
	if r := x.h.Retire(t.Context(), strings.Repeat("f", 64), "reset", nil); homeOutcome(r) != port.Refused {
		t.Fatal(r)
	}
}

// A phase that already expired or was interrupted dispatches no home request
// at all. Every home call then reports the operation as never issued, which
// is what lets its caller cancel the reservation instead of reconciling.
func TestHomeCallsSkippedByExpiredPhasesNeverReachTheEngine(t *testing.T) {
	x := domainHomeFixture()
	g := x.seed()
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(port.Interrupt{Signal: "SIGINT"})
	c, failure := (finiteEngine{x.engine}).OpenRun(t.Context(), x.b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer c.Close()
	hc, ok := c.(port.HomeConnection)
	if !ok {
		t.Fatal("home capability unavailable")
	}
	before := len(x.engine.HomeEvents)
	if got := hc.RemoveHome(ctx, g.Name); got != port.HomeNotIssued {
		t.Fatal("an expired phase was not reported as never issued", got)
	}
	if got := len(x.engine.HomeEvents); got != before {
		t.Fatal("an expired phase dispatched a home request", x.engine.HomeEvents)
	}
}
