package domain

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestExpiredApprovalCallsNeverEnterPorts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, f := (boundedStore{ctx: ctx}).Read(port.Candidate{}); f != "state.unavailable" {
		t.Fatal(f)
	}
	if _, f := (boundedStore{ctx: ctx}).Select(port.Candidate{}, "1"); f != "state.unavailable" {
		t.Fatal(f)
	}
	if r := (boundedReadiness{ctx: ctx}).InspectBeforeEngine(func(rp.Result) bool { t.Fatal("entered after cancellation"); return true }); r.Ready {
		t.Fatal(r)
	}
	if v := (Preflight{}).InspectContext(ctx); v.Failure == "" {
		t.Fatal(v)
	}
	if _, f := (Preflight{}).FreezeContext(ctx, port.View{}); f == "" {
		t.Fatal("cancelled freeze")
	}
}
func TestContextApprovalRetainsMatchingSelection(t *testing.T) {
	s, ready, _, store := serviceFixture()
	codec := s.Codec.(*porttest.Codec)
	c := codec.Values["2000:3000"]
	store.Records = map[string]port.Record{c.Project: {Candidate: c, Generation: "7"}}
	p := Preflight{Service: s, Local: ready, Canonical: codec}
	v := p.InspectContext(context.Background())
	if v.Status != "matching" {
		t.Fatal(v)
	}
	if frozen, f := p.FreezeContext(context.Background(), v); f != "" || frozen.Generation != "7" {
		t.Fatal(frozen, f)
	}
}

// contextual is a readiness that takes run's scope, as the assembled one does.
type contextual struct {
	*porttest.Readiness
	scoped context.Context
	staged bool
}

func (c *contextual) InspectBeforeEngineContext(ctx context.Context, check func(rp.Result) bool) rp.Result {
	c.scoped, c.staged = ctx, check != nil
	return c.Result
}

func TestBoundedServicePublishesTheReviewedCandidate(t *testing.T) {
	for _, scoped := range []bool{false, true} {
		s, ready, _, store := serviceFixture()
		source := &contextual{Readiness: ready}
		if scoped {
			s.Readiness = source
		}
		ctx := context.Background()
		published := s.Bounded(ctx).Approve(s.Bounded(ctx).Inspect())
		if published.Failure != "" || published.Status != "matching" || store.Writes != 1 {
			t.Fatalf("scoped %v: %#v writes %d", scoped, published, store.Writes)
		}
		// A readiness that takes the scope is given it and asked for everything.
		if scoped && (source.scoped != ctx || source.staged || ready.Reads != 0) {
			t.Fatalf("scope %v staged %v reads %d", source.scoped, source.staged, ready.Reads)
		}
	}
}

func TestBoundedServiceStartsNothingAfterItsContextEnds(t *testing.T) {
	s, ready, _, store := serviceFixture()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	bounded := s.Bounded(ctx)
	if v := bounded.Inspect(); v.Inspection.Ready || ready.Reads != 0 {
		t.Fatal(v, ready.Reads)
	}
	if _, f := bounded.Store.Commit(port.Candidate{}, ""); f != "state.unavailable" || store.Writes != 0 {
		t.Fatal(f, store.Writes)
	}
}

type stuck struct{ release chan struct{} }

func (s stuck) Inspect() rp.Result {
	<-s.release
	return porttest.Ready()
}

func TestBoundedServiceCapsABlockedInspectionAtTenSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, _, _, store := serviceFixture()
		release := make(chan struct{})
		defer close(release)
		s.Readiness = stuck{release}
		ctx, end := budget.Start(context.Background(), budget.StartupDuration, "startup")
		defer end()
		began := time.Now()
		published := s.Bounded(ctx).Approve(port.View{})
		var failure budget.Failure
		if published.Failure == "" || time.Since(began) != budget.CallDuration || !errors.As(budget.Cause(ctx), &failure) || failure.Operation != "preflight engine inspection" || store.Writes != 0 {
			t.Fatal(published.Failure, time.Since(began), budget.Cause(ctx), store.Writes)
		}
	})
}
