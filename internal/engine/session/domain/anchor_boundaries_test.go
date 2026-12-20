package domain

import (
	"slices"
	"strings"
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

type anchorFixture struct {
	intent     port.Intent
	connection port.RunConnection
	store      *f.Store
	engine     *f.RunEngine
	sessionID  string
}

func newAnchorFixture(t *testing.T) anchorFixture {
	t.Helper()
	b, store, engine := f.Fixture()
	i, failure := store.Prepare(t.Context(), approval.Durable{Frozen: b.Frozen}, strings.Repeat("1", 64))
	if failure != "" {
		t.Fatal(failure)
	}
	t.Cleanup(i.Close)
	e := &f.RunEngine{Engine: engine}
	c, failure := e.OpenRun(t.Context(), b)
	if failure != "" {
		t.Fatal(failure)
	}
	t.Cleanup(c.Close)
	return anchorFixture{i, c, store, e, strings.Repeat("2", 64)}
}

// prepare records and allocates the anchor a start made before it created the worker.
func (a anchorFixture) prepare(t *testing.T) {
	t.Helper()
	r, checkout := a.intent.Record(), a.intent.Binding().Checkout
	r.Schema, r.Anchor = 2, port.Anchor{Session: a.sessionID, Name: "itos-container-anchor-" + r.NameToken(), Source: "/proc/123/fd/9", Device: checkout.Device, Inode: checkout.Inode, Stage: "intent"}
	if failure := a.intent.Save(r); failure != "" {
		t.Fatal(failure)
	}
	anchors := f.AnchorResources{Resources: a.engine.Anchors, Created: "2026-11-07T17:00:00Z"}
	if failure := anchors.AllocateAnchor(t.Context(), r); failure != "" {
		t.Fatal(failure)
	}
	a.engine.Anchors = anchors.Resources
	o, status := a.connection.InspectAnchor(t.Context(), r.Anchor.Name)
	if status != port.Observed {
		t.Fatal(status)
	}
	r.Anchor.Created, r.Anchor.Stage = o.Created, "owned"
	if failure := a.intent.Save(r); failure != "" {
		t.Fatal(failure)
	}
}

func TestReleaseAnchorRetainsEvidenceWhenAuthorityChanges(t *testing.T) {
	for _, name := range []string{"healthy", "worker not absent", "intent adoption healthy", "intent adoption unsafe", "intent adoption write failure", "vanished before removal", "unsafe before removal", "unsafe after removal"} {
		t.Run(name, func(t *testing.T) {
			a := newAnchorFixture(t)
			a.prepare(t)
			r := a.intent.Record()
			if strings.HasPrefix(name, "intent adoption ") {
				// Independently seed recovery at the lost-allocation-reply boundary.
				r.Anchor.Stage, r.Anchor.Created = "intent", ""
				a.intent.Close()
				ref := port.Reference(r.Project, r.NameToken())
				a.store.Records[ref] = a.store.Codec.Encode(r)
				var failure port.Outcome
				a.intent, failure = a.store.Open(t.Context(), ref)
				if failure != "" {
					t.Fatal(failure)
				}
				t.Cleanup(a.intent.Close)
			}
			if name == "intent adoption write failure" {
				a.store.Fault = "reserved-record file fsync"
			}
			if name == "worker not absent" {
				r.Stage = "intent"
				if failure := a.intent.Save(r); failure != "" {
					t.Fatal(failure)
				}
			}
			before := a.intent.Record()
			inspections := 0
			a.engine.After = func(event string) {
				if event == "anchor remove" && name == "intent adoption healthy" {
					adopted := a.intent.Record().Anchor
					if adopted.Stage != "owned" || adopted.Created != a.engine.Anchors[r.Anchor.Name].Created || a.intent.Validate() != "" {
						t.Error("anchor removed without publishing its observed ownership", adopted)
					}
				}
				if event != "anchor inspect" {
					return
				}
				inspections++
				if name == "intent adoption unsafe" && inspections == 1 || name == "unsafe before removal" && inspections == 2 || name == "unsafe after removal" && inspections == 3 {
					a.store.UnsafeRecord = true
				}
				if name == "vanished before removal" && inspections == 2 {
					delete(a.engine.Anchors, r.Anchor.Name)
				}
			}
			want := port.Unsafe
			switch name {
			case "healthy", "intent adoption healthy":
				want = ""
			case "intent adoption write failure":
				want = port.OwnershipWrite
			case "worker not absent":
				want = port.Refused
			case "vanished before removal":
				want = port.Incomplete
			}
			if got := releaseAnchor(t.Context(), a.intent, a.connection); got != want {
				t.Fatalf("release = %s, want %s", got, want)
			}
			if want != "" && a.intent.Record() != before {
				t.Fatal("failed release changed original evidence", a.intent.Record())
			}
			removed := slices.Contains(a.engine.Events, "anchor remove")
			if removed != (want == "" || name == "unsafe after removal") {
				t.Fatal("removal crossed an authority failure", a.engine.Events)
			}
			if want == "" && (len(a.engine.Anchors) != 0 || a.intent.Record().Anchor.Stage != "absent") {
				t.Fatal("successful release lacks independent absence", a.intent.Record())
			}
		})
	}
}
