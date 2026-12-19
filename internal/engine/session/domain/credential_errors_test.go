package domain

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestCredentialStopFinalObservationFailure(t *testing.T) {
	registry, engine, id, fixture := credentialSession(t)
	seedStaged(t, registry, engine, id, fixture)
	stager := fixture.Stager.(*f.CredentialStager)
	observation := credentialObserved{stager, func() { stager.Fault = "observe" }}
	result := (Recovery{Registry: registry, Engine: engine, Credentials: observation}).Stop(t.Context(), id)
	if len(result.Failures) != 1 || result.Failures[0].Outcome != port.CredentialUnavailable || result.Entries[0].Cleanup != "unknown" || result.Entries[0].Staging != "unknown" {
		t.Fatal("final staging observation failure was hidden")
	}
	if !slices.Equal(result.Entries[0].Retry, []string{"itos", "container", "stop", id}) {
		t.Fatal("failed final observation lost the original stop retry")
	}
}

func credentialStagedEntry(t *testing.T) (*f.Registry, port.Session, f.CredentialFixture) {
	t.Helper()
	registry, engine, id, fixture := credentialSession(t)
	seedStaged(t, registry, engine, id, fixture)
	entry, failure := registry.Open(t.Context(), id, false)
	if failure != "" {
		t.Fatal(failure)
	}
	t.Cleanup(entry.Close)
	return registry, entry, fixture
}

type credentialObserved struct {
	port.CredentialStager
	after func()
}

func (s credentialObserved) Observe(ctx context.Context, r port.Record) (string, port.Outcome) {
	presence, failure := s.CredentialStager.Observe(ctx, r)
	s.after()
	return presence, failure
}

func TestCredentialPresenceFailuresRemainUnknown(t *testing.T) {
	for _, fault := range []string{"missing stager", "invalid record", "cancelled"} {
		t.Run(fault, func(t *testing.T) {
			registry, entry, fixture := credentialStagedEntry(t)
			recovery := Recovery{Credentials: fixture.Stager}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			want := port.Internal
			switch fault {
			case "missing stager":
				recovery.Credentials = nil
			case "invalid record":
				registry.Store.UnsafeRecord = true
				want = port.Unsafe
			case "cancelled":
				cancel()
				want = port.Incomplete
			}
			var observation port.RecoveryEntry
			if failure := recovery.credentialPresence(ctx, entry, &observation); failure != want || observation.Staging != "unknown" {
				t.Fatal("failed observation invented staging absence", failure, observation.Staging)
			}
		})
	}
}

func TestCredentialQueuedCallCancellation(t *testing.T) {
	for _, handoff := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			gate := make(chan struct{}, 1)
			i := &finiteIntent{gate: gate}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				_, _ = credentialHeld(ctx, i, "queued credential call", func(context.Context, port.Intent) bool { return true })
			}()
			synctest.Wait()
			if handoff {
				gate <- struct{}{}
			}
			cancel()
			<-done
			synctest.Wait()
			if handoff && len(gate) != 1 {
				t.Fatal("cancelled queued operation lost serialization authority")
			}
		})
	}
}
