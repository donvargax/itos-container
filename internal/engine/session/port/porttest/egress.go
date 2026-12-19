package porttest

import (
	"context"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func (c *runConnection) InspectNetwork(ctx context.Context, target string) (port.NetworkObservation, port.Inspection) {
	c.run.event("network inspect")
	if c.run.EgressFault == "network unavailable" {
		return port.NetworkObservation{}, port.Unavailable
	}
	if c.run.EgressFault == "network changed" {
		return port.NetworkObservation{}, port.Changed
	}
	if c.engine.Replaced {
		return port.NetworkObservation{}, port.Changed
	}
	if ctx.Err() != nil {
		return port.NetworkObservation{}, port.Unavailable
	}
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	for id, o := range c.run.Networks {
		if target == id || target == o.Name {
			if c.run.EgressFault == "network foreign" {
				o.Kind = "foreign"
			}
			if c.run.EgressFault == "foreign endpoint" && o.Endpoints > 0 {
				o.Endpoints = 2
				o.ContainerID = ""
			}
			if c.run.EgressFault == o.Kind+" foreign single endpoint" && o.Endpoints > 0 {
				o.Endpoints, o.ContainerID = 1, strings.Repeat("f", 64)
			}
			return o, port.Observed
		}
	}
	return port.NetworkObservation{}, port.NotFound
}
func (c *runConnection) RemoveNetwork(ctx context.Context, id string) {
	c.engine.resourcesMu.Lock()
	o := c.run.Networks[id]
	c.engine.resourcesMu.Unlock()
	c.run.event(o.Kind + " remove")
	if ctx.Err() != nil || c.engine.Replaced || c.run.EgressFault == o.Kind+" remove" {
		return
	}
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	if o.Endpoints == 0 {
		delete(c.run.Networks, id)
	}
}
func (c *runConnection) CopyProxyLog(ctx context.Context, _ string, w port.Writer) port.Outcome {
	c.run.event("proxy copy")
	if c.engine.Replaced {
		return port.Refused
	}
	if c.run.EgressFault == "proxy copy timeout" {
		<-ctx.Done()
		return port.ExecutionFailed
	}
	if ctx.Err() != nil || c.run.EgressFault == "proxy copy" {
		return port.ExecutionFailed
	}
	data := c.run.ProxyOutput
	if data == "" {
		data = ProxyStdout
	}
	if n, err := w.Write([]byte(data)); err != nil || n != len(data) {
		return port.ExecutionFailed
	}
	return ""
}
func (c *runConnection) isProxy(id string) bool {
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	return id == c.run.ProxyID || c.engine.Resources[id].Kind == "egress-proxy"
}
func (c *runConnection) waitProxy(ctx context.Context, id string) (int, port.Outcome) {
	c.run.event("proxy wait")
	if c.run.EgressFault == "proxy wait" {
		return 0, port.ExecutionFailed
	}
	c.engine.resourcesMu.Lock()
	running := c.engine.Resources[id].Running
	c.engine.resourcesMu.Unlock()
	if running {
		select {
		case <-c.run.ProxyExit:
		case <-ctx.Done():
			return 0, port.ExecutionFailed
		}
	}
	c.engine.resourcesMu.Lock()
	o := c.engine.Resources[id]
	o.Running, o.Status, o.PID = false, "exited", 0
	c.engine.Resources[id] = o
	c.engine.resourcesMu.Unlock()
	if c.run.AfterProxyWait != nil {
		c.run.AfterProxyWait()
	}
	return 137, ""
}
func (c *runConnection) signalProxy(ctx context.Context, id, signal string) port.Outcome {
	c.run.event("proxy " + signal)
	if c.run.EgressFault == "proxy signal" {
		return port.ExecutionFailed
	}
	if c.run.EgressFault == "proxy ignores kill" {
		return ""
	}
	if ctx.Err() != nil {
		return port.ExecutionFailed
	}
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	o := c.engine.Resources[id]
	o.Running, o.Status, o.PID = false, "exited", 0
	c.engine.Resources[id] = o
	return ""
}
func (c *runConnection) removeProxy(ctx context.Context, id string) {
	c.run.event("proxy remove")
	if ctx.Err() != nil || c.engine.Replaced {
		return
	}
	c.engine.resourcesMu.Lock()
	defer c.engine.resourcesMu.Unlock()
	delete(c.engine.Resources, id)
	for k, n := range c.run.Networks {
		if n.ContainerID == id {
			n.Endpoints, n.ContainerID = 0, ""
			c.run.Networks[k] = n
		}
	}
}

// SeedEgress gives the engine the networks and the running proxy an earlier run left for r.
func (e *RunEngine) SeedEgress(r port.Record, b port.Binding) {
	e.Networks = map[string]port.NetworkObservation{}
	for _, kind := range []port.NetworkKind{port.InternalNetwork, port.EgressNetwork} {
		o := EgressNetwork(r, kind)
		e.Networks[o.ID] = o
	}
	proxy := EgressProxy(r, b)
	proxy.Status, proxy.Running, proxy.Started, proxy.PID = "running", true, true, 124
	if e.Resources == nil {
		e.Resources = map[string]port.Observation{}
	}
	e.Resources[proxy.ID], e.ProxyID = proxy, proxy.ID
}
