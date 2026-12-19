package porttest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func anchorFixture() (port.Binding, port.Record) {
	b, _, _ := Fixture()
	b.Checkout.Device, b.Checkout.Inode, b.Workspace = "2049", "1701", "/workspace"
	r := b.Intent(strings.Repeat("1", 64))
	r.Schema, r.Stage = 2, "reserved"
	r.Anchor = port.Anchor{Session: strings.Repeat("2", 64), Name: "itos-container-anchor-" + r.NameToken(),
		Source: "/proc/123/fd/9", Device: b.Checkout.Device, Inode: b.Checkout.Inode, Stage: "intent"}
	return b, r
}

func TestAnchorMemoryContracts(t *testing.T) {
	_, r := anchorFixture()
	a := &AnchorResources{Created: "2026-11-07T17:00:00Z"}
	if failure := a.AllocateAnchor(context.Background(), r); failure != "" {
		t.Fatal(failure)
	}
	AnchorConnectionContract(t, a, r)
}

func TestAnchorResourcesRetainUnrelatedAndForeignRecords(t *testing.T) {
	_, r := anchorFixture()
	foreign := port.AnchorObservation{Name: r.Anchor.Name, Token: "foreign", Source: "/foreign"}
	unrelated := port.AnchorObservation{Name: "unrelated", Token: "another session"}
	a := &AnchorResources{Resources: map[string]port.AnchorObservation{foreign.Name: foreign, unrelated.Name: unrelated}}
	if failure := a.AllocateAnchor(context.Background(), r); failure != "" {
		t.Fatal(failure)
	}
	if o, status := a.InspectAnchor(context.Background(), r.Anchor.Name); status != port.Observed || o != foreign {
		t.Fatalf("allocation overwrote foreign evidence: %#v %v", o, status)
	}
	r.Anchor.Name = "independent-owned-anchor"
	if failure := a.AllocateAnchor(context.Background(), r); failure != "" {
		t.Fatal(failure)
	}
	a.RemoveAnchor(context.Background(), r.Anchor.Name)
	if o, status := a.InspectAnchor(context.Background(), foreign.Name); status != port.Observed || o != foreign {
		t.Fatalf("removal touched the foreign volume: %#v %v", o, status)
	}
	if o, status := a.InspectAnchor(context.Background(), unrelated.Name); status != port.Observed || o != unrelated {
		t.Fatalf("removal touched another volume: %#v %v", o, status)
	}
}

func TestAnchorResourcesCancelledOperations(t *testing.T) {
	_, r := anchorFixture()
	a := &AnchorResources{Created: "2026-11-07T17:00:00Z"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if failure := a.AllocateAnchor(ctx, r); failure != port.MountUncertain || len(a.Resources) != 0 {
		t.Fatalf("cancelled allocation changed state: %s %#v", failure, a.Resources)
	}
	if failure := a.AllocateAnchor(context.Background(), r); failure != "" {
		t.Fatal(failure)
	}
	if o, status := a.InspectAnchor(ctx, r.Anchor.Name); status != port.Unavailable || o != (port.AnchorObservation{}) {
		t.Fatalf("cancelled inspection supplied authority: %#v %v", o, status)
	}
	a.RemoveAnchor(ctx, r.Anchor.Name)
	if _, status := a.InspectAnchor(context.Background(), r.Anchor.Name); status != port.Observed {
		t.Fatal("cancelled removal discarded anchor")
	}
}

type anchorReporter struct{ problems []string }

func (*anchorReporter) Helper() {}
func (r *anchorReporter) Errorf(format string, args ...any) {
	r.problems = append(r.problems, fmt.Sprintf(format, args...))
}

func TestAnchorConnectionOracleRejectsMissingConcreteIdentity(t *testing.T) {
	_, r := anchorFixture()
	reporter := &anchorReporter{}
	a := &AnchorResources{}
	if failure := a.AllocateAnchor(context.Background(), r); failure != "" {
		t.Fatal(failure)
	}
	AnchorConnectionContract(reporter, a, r)
	if len(reporter.problems) != 1 || !strings.Contains(reporter.problems[0], "exact observed authority") {
		t.Fatalf("name and labels passed without concrete identity: %v", reporter.problems)
	}
}
