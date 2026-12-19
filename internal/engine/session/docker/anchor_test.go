package docker

import (
	"context"
	"testing"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestSDKAnchorContract(t *testing.T) {
	e, b, a, _ := seededFixture(t)
	c, f := e.OpenRun(context.Background(), b)
	if f != "" {
		t.Fatal(f)
	}
	defer c.Close()
	r := st.RunIntent(b)
	a.seedAnchor(r)
	st.AnchorConnectionContract(t, c, r)
	if len(a.volumes) != 0 {
		t.Fatal("contract retained an anchor")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, status := c.InspectAnchor(ctx, r.Anchor.Name); status != sp.Unavailable {
		t.Fatal(status)
	}
}

func TestSDKAnchorRefusesChangedSocketBeforeAnyRequest(t *testing.T) {
	e, b, a, pin := seededFixture(t)
	c, failure := e.OpenRun(t.Context(), b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer c.Close()
	r := st.RunIntent(b)
	a.seedAnchor(r)
	pin.Current = false
	if o, got := c.InspectAnchor(t.Context(), r.Anchor.Name); got != sp.Changed || o != (sp.AnchorObservation{}) {
		t.Fatal("changed socket supplied anchor authority", o, got)
	}
	c.RemoveAnchor(t.Context(), r.Anchor.Name)
	if len(a.volumes) != 1 {
		t.Fatal("changed socket removed the anchor")
	}
}
