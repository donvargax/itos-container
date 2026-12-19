package domain

import (
	"context"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func (c finiteConnection) InspectAnchor(ctx context.Context, name string) (port.AnchorObservation, port.Inspection) {
	type result struct {
		o      port.AnchorObservation
		status port.Inspection
	}
	r, err := connectionCall(ctx, c.gate, "anchor inspection", func(call context.Context) result {
		o, s := c.RunConnection.InspectAnchor(call, name)
		return result{o, s}
	})
	if err != nil {
		return port.AnchorObservation{}, port.Unavailable
	}
	return r.o, r.status
}
func (c finiteConnection) RemoveAnchor(ctx context.Context, name string) {
	_, _ = connectionCall(ctx, c.gate, "anchor removal", func(call context.Context) bool { c.RunConnection.RemoveAnchor(call, name); return true })
}
