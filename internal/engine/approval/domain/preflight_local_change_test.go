package domain

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// keepsReading is a readiness that answers every check with a ready, complete result, even after the
// check said stop, as a source that read the engine anyway would.
type keepsReading struct{ *porttest.Readiness }

func (r keepsReading) InspectBeforeEngine(check func(readiness.Result) bool) readiness.Result {
	local := r.Result
	local.Engine, local.Image = nil, nil
	check(local)
	r.EngineReads++
	return r.Result
}

// A difference local facts show ends the inspection on its own: whatever the source answered next,
// there is no candidate, no socket, and the local paths stay the ones reported.
func TestPreflightStopsAtALocalChangeWhenTheInspectionIsReadyAndHasNoFailure(t *testing.T) {
	service, ready, _, store := serviceFixture()
	codec := service.Codec.(*porttest.Codec)
	c := codec.Values["2000:3000"]
	old := c
	old.Canonical = "old"
	store.Records = map[string]port.Record{c.Project: {Candidate: old, Generation: "7"}}
	codec.LocalPaths = []string{"/manifest"}
	v := (Preflight{Service: service, Local: keepsReading{ready}, Canonical: codec}).Inspect()
	if v.Status != "changed" || v.Failure != "" || !v.Inspection.Ready {
		t.Fatalf("view %#v", v)
	}
	if v.Candidate != (port.Candidate{}) || v.Socket != "" {
		t.Fatalf("went on to resolve a candidate or a socket: %#v", v)
	}
	if len(v.ChangedPaths) != 1 || v.ChangedPaths[0] != "/manifest" {
		t.Fatalf("lost the local paths: %#v", v)
	}
}
