// Package domain owns explicit approval consent and no-op decisions.
package domain

import (
	engine "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/slices/approve/port"
)

// Approve accepts interactive consent only after showing the complete review. A --fingerprint on a
// ready inspection is refused as needing a terminal; the flag stays so that refusal is named.
func Approve(service port.Service, ui engine.Reviewer, fingerprint *string, json bool) engine.View {
	view := service.Inspect()
	if !view.Inspection.Ready || view.Failure != "" {
		return view
	}
	// Every approval holds a devcontainer configuration, which only a terminal review approves: a
	// fingerprint, whatever it says, approves nothing, and its spelling and value are never read.
	if fingerprint != nil {
		view.Failure = "approve.terminal-required"
		return view
	}
	if json || !ui.Terminal() {
		view.Failure = "approve.confirmation-required"
		return view
	}
	if view.Status == "matching" {
		return service.Approve(view)
	}
	if !ui.Review(view) {
		view.Failure = "approve.declined"
		return view
	}
	return service.Approve(view)
}
