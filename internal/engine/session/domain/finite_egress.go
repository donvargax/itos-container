package domain

import (
	"context"
	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func (c finiteConnection) InspectNetwork(ctx context.Context, id string) (port.NetworkObservation, port.Inspection) {
	type result struct {
		o port.NetworkObservation
		s port.Inspection
	}
	v, err := connectionCall(ctx, c.gate, "network inspection", func(call context.Context) result {
		o, s := c.RunConnection.InspectNetwork(call, id)
		return result{o, s}
	})
	if err != nil {
		return port.NetworkObservation{}, port.Unavailable
	}
	return v.o, v.s
}
func (c finiteConnection) RemoveNetwork(ctx context.Context, id string) {
	_, _ = connectionCall(ctx, c.gate, "network removal", func(call context.Context) bool { c.RunConnection.RemoveNetwork(call, id); return true })
}
func (c finiteConnection) CopyProxyLog(ctx context.Context, id string, w port.Writer) port.Outcome {
	f, err := connectionCall(ctx, c.gate, "proxy log copy", func(call context.Context) port.Outcome { return c.RunConnection.CopyProxyLog(call, id, w) })
	if err != nil {
		return port.Incomplete
	}
	return f
}
