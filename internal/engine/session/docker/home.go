package docker

import (
	"context"

	"github.com/containerd/errdefs"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/moby/moby/client"
)

func (c *runConnection) InspectHome(ctx context.Context, name string) (port.HomeObservation, port.Inspection) {
	if !c.pin.Unchanged() {
		return port.HomeObservation{}, port.Changed
	}
	call, cancel := c.call(ctx)
	defer cancel()
	v, err := c.api.VolumeInspect(call, name, client.VolumeInspectOptions{})
	if !c.pin.Unchanged() {
		return port.HomeObservation{}, port.Changed
	}
	if errdefs.IsNotFound(err) {
		return port.HomeObservation{}, port.NotFound
	}
	if err != nil {
		return port.HomeObservation{}, port.Unavailable
	}
	o := v.Volume
	return port.HomeObservation{Name: o.Name, Created: o.CreatedAt, Driver: o.Driver, Scope: o.Scope,
		Token: o.Labels["io.itos-container.token"], Key: o.Labels["io.itos-container.scope"], EmptyOptions: len(o.Options) == 0,
		ExactLabels: len(o.Labels) == 3 && o.Labels["io.itos-container.kind"] == "harness-home"}, port.Observed
}
func (c *runConnection) RemoveHome(ctx context.Context, name string) port.Outcome {
	if !c.pin.Unchanged() {
		return port.Refused
	}
	call, cancel := c.call(ctx)
	defer cancel()
	_, err := c.api.VolumeRemove(call, name, client.VolumeRemoveOptions{Force: false})
	if !c.pin.Unchanged() {
		return port.Refused
	}
	if err != nil {
		return port.Incomplete
	}
	return ""
}
