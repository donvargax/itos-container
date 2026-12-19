package porttest

import (
	"context"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

// EgressConnectionContract observes, stops and removes the proxy and networks of record r,
// which the fixture seeded as running.
func EgressConnectionContract(t Reporter, open func() (port.RunEngine, port.Binding, port.Record)) {
	t.Helper()
	ctx := context.Background()
	e, b, r := open()
	c, f := e.OpenRun(ctx, b)
	if f != "" {
		t.Errorf("open: %s", f)
		return
	}
	defer c.Close()
	if o, s := c.InspectNetwork(ctx, "itos-container-internal-missing"); s != port.NotFound || o != (port.NetworkObservation{}) {
		t.Errorf("missing network = %#v %v", o, s)
	}
	for _, kind := range []port.NetworkKind{port.InternalNetwork, port.EgressNetwork} {
		resource := r.Egress.Internal
		if kind == port.EgressNetwork {
			resource = r.Egress.Network
		}
		o, s := c.InspectNetwork(ctx, resource.ID)
		if s != port.Observed || !r.OwnsNetwork(o, kind) || !r.ExactNetwork(o, kind) {
			t.Errorf("network inspection: %#v %v", o, s)
		}
		if byName, s := c.InspectNetwork(ctx, resource.Name); s != port.Observed || byName != o {
			t.Errorf("network name differs")
		}
	}
	id := r.Egress.Proxy.ID
	if o, s := c.Inspect(ctx, id); s != port.Observed || !r.OwnsProxy(o, b) || !o.Running {
		t.Errorf("proxy observation: %#v %v", o, s)
	}
	if f = c.Signal(ctx, id, "SIGKILL"); f != "" {
		t.Errorf("proxy signal: %s", f)
	}
	if _, f = c.Wait(ctx, id); f != "" {
		t.Errorf("proxy wait: %s", f)
	}
	if o, s := c.Inspect(ctx, id); s != port.Observed || o.Running || o.Status != "exited" {
		t.Errorf("proxy did not exit: %#v %v", o, s)
	}
	var copied strings.Builder
	if f = c.CopyProxyLog(ctx, id, &copied); f != "" || copied.String() != ProxyStdout {
		t.Errorf("stdout copy: %q %s", copied.String(), f)
	}
	c.RemoveRun(ctx, id)
	if _, s := c.Inspect(ctx, id); s != port.NotFound {
		t.Errorf("proxy remains")
	}
	for _, id := range []string{r.Egress.Network.ID, r.Egress.Internal.ID} {
		c.RemoveNetwork(ctx, id)
		if _, s := c.InspectNetwork(ctx, id); s != port.NotFound {
			t.Errorf("network remains")
		}
	}
}
