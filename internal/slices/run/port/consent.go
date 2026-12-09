package port

import (
	"context"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
)

// Consent is how run asks for the approval it found missing or changed. At a
// terminal it shows the review, asks y/N and publishes the exact candidate as
// approve does; with none it only shows the review, so the person can approve at
// a terminal and run again.
type Consent interface {
	// Terminal is whether stdin and stdout are both terminals.
	Terminal() bool
	// Complete inspects as far as the engine and the devcontainer CLI, for a refusal
	// that preflight decided on local facts alone and so has no candidate to review.
	Complete(context.Context) approval.View
	// Show prints every effective setting, the restrictions and the differences,
	// and asks nothing.
	Show(approval.View)
	// Review shows the same and asks one y/N.
	Review(approval.View) bool
	// Approve re-inspects after consent, compares the generation and publishes.
	// It and Complete keep each of their calls under the context they are given.
	Approve(context.Context, approval.View) approval.View
}
