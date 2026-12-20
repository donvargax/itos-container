package porttest

import (
	"context"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func (c *runConnection) InspectAnchor(ctx context.Context, name string) (port.AnchorObservation, port.Inspection) {
	c.run.event("anchor inspect")
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	return (&AnchorResources{Resources: c.run.Anchors}).InspectAnchor(ctx, name)
}
func (c *runConnection) RemoveAnchor(ctx context.Context, name string) {
	c.run.event("anchor remove")
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	(&AnchorResources{Resources: c.run.Anchors}).RemoveAnchor(ctx, name)
}

// AnchorResources models engine volume records, not native mounts. Ownership
// decisions and worker-before-volume teardown belong to the session domain.
// Tests change Resources only between calls, as with the worker engine fake.
type AnchorResources struct {
	Resources map[string]port.AnchorObservation
	Created   string
}

// AllocateAnchor seeds the volume record a start left behind.
func (a *AnchorResources) AllocateAnchor(ctx context.Context, r port.Record) port.Outcome {
	if ctx.Err() != nil {
		return port.MountUncertain
	}
	if a.Resources == nil {
		a.Resources = map[string]port.AnchorObservation{}
	}
	// Like a named local volume, an existing entry is not replaced by create.
	// Callers must inspect it rather than infer ownership from this response.
	if _, exists := a.Resources[r.Anchor.Name]; !exists {
		a.Resources[r.Anchor.Name] = port.AnchorObservation{
			Name: r.Anchor.Name, Created: a.Created, Driver: "local", Scope: "local",
			Source: r.Anchor.Source, Type: "none", Options: "bind",
			Token: r.NameToken(), Project: r.Project, Fingerprint: r.Fingerprint,
			Session: r.Anchor.Session, Device: r.Anchor.Device, Inode: r.Anchor.Inode,
			ExactOptions: true, ExactLabels: true,
		}
	}
	return ""
}

func (a *AnchorResources) InspectAnchor(ctx context.Context, name string) (port.AnchorObservation, port.Inspection) {
	if ctx.Err() != nil {
		return port.AnchorObservation{}, port.Unavailable
	}
	o, exists := a.Resources[name]
	if !exists {
		return port.AnchorObservation{}, port.NotFound
	}
	return o, port.Observed
}

func (a *AnchorResources) RemoveAnchor(ctx context.Context, name string) {
	if ctx.Err() == nil {
		delete(a.Resources, name)
	}
}

// AnchorConnectionContract inspects and removes an anchor the fixture seeded for r, against the
// memory implementation and the SDK's local HTTP fixture.
func AnchorConnectionContract(t Reporter, c port.AnchorConnection, r port.Record) {
	t.Helper()
	ctx := context.Background()
	if o, status := c.InspectAnchor(ctx, "itos-container-anchor-missing"); status != port.NotFound || o != (port.AnchorObservation{}) {
		t.Errorf("missing anchor observation: %#v %v", o, status)
	}
	o, status := c.InspectAnchor(ctx, r.Anchor.Name)
	want := port.AnchorObservation{
		Name: r.Anchor.Name, Created: o.Created, Driver: "local", Scope: "local",
		Source: r.Anchor.Source, Type: "none", Options: "bind",
		Token: r.NameToken(), Project: r.Project, Fingerprint: r.Fingerprint,
		Session: r.Anchor.Session, Device: r.Anchor.Device, Inode: r.Anchor.Inode,
		ExactOptions: true, ExactLabels: true,
	}
	if status != port.Observed || o.Created == "" || o != want {
		t.Errorf("seeded anchor lacks exact observed authority: %#v %v", o, status)
	}
	c.RemoveAnchor(ctx, r.Anchor.Name)
	if o, status := c.InspectAnchor(ctx, r.Anchor.Name); status != port.NotFound || o != (port.AnchorObservation{}) {
		t.Errorf("removed anchor lacks confirmed absence: %#v %v", o, status)
	}
}

// RunIntent supplies an independently seeded owned anchor for worker contracts.
func RunIntent(b port.Binding) port.Record {
	r := b.Intent(strings.Repeat("1", 64))
	r.Schema = 2
	r.Anchor = port.Anchor{Session: strings.Repeat("2", 64), Name: "itos-container-anchor-" + r.NameToken(), Source: "/proc/123/fd/9", Device: b.Checkout.Device, Inode: b.Checkout.Inode, Created: "2026-11-07T17:00:00Z", Stage: "owned"}
	return r
}
