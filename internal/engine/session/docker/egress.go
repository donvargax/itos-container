package docker

import (
	"context"

	"github.com/containerd/errdefs"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/moby/moby/client"
)

const isolatedOption = "com.docker.network.bridge.gateway_mode_ipv4"

func (c *runConnection) InspectNetwork(ctx context.Context, id string) (port.NetworkObservation, port.Inspection) {
	if !c.pin.Unchanged() {
		return port.NetworkObservation{}, port.Changed
	}
	call, cancel := c.call(ctx)
	defer cancel()
	reply, err := c.api.NetworkInspect(call, id, client.NetworkInspectOptions{})
	if !c.pin.Unchanged() {
		return port.NetworkObservation{}, port.Changed
	}
	if errdefs.IsNotFound(err) {
		return port.NetworkObservation{}, port.NotFound
	}
	r := reply.Network
	if err != nil || r.ID == "" || r.Name == "" {
		return port.NetworkObservation{}, port.Unavailable
	}
	o := port.NetworkObservation{ID: r.ID, Name: r.Name, Driver: r.Driver, Scope: r.Scope, Internal: r.Internal, IPv6: r.EnableIPv6, Isolated: r.Options[isolatedOption] == "isolated", ConfigOnly: r.ConfigOnly, Ingress: r.Ingress, Attachable: r.Attachable, FromConfig: r.ConfigFrom.Network != "", ExactLabels: len(r.Labels) == 5, Endpoints: len(r.Containers), Token: r.Labels["io.itos-container.intent"], Project: r.Labels["io.itos-container.project"], Fingerprint: r.Labels["io.itos-container.fingerprint"], Session: r.Labels["io.itos-container.session"], Kind: r.Labels["io.itos-container.kind"]}
	for _, v := range r.IPAM.Config {
		if v.Gateway.IsValid() {
			o.Gateway = true
		}
	}
	if o.Endpoints == 1 {
		for id := range r.Containers {
			o.ContainerID = id
		}
	}
	return o, port.Observed
}
func (c *runConnection) RemoveNetwork(ctx context.Context, id string) {
	if !c.pin.Unchanged() || !port.HexID(id) {
		return
	}
	call, cancel := c.call(ctx)
	defer cancel()
	_, _ = c.api.NetworkRemove(call, id, client.NetworkRemoveOptions{})
}
