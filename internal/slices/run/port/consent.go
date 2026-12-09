package port

import approval "github.com/donvargax/itos-container/internal/engine/approval/port"

// Consent is how run asks for the approval it found missing or changed. At a
// terminal it shows the review, asks y/N and publishes the exact candidate as
// approve does; with none it only shows the review, so the person can approve at
// a terminal and run again.
type Consent interface {
	// Terminal is whether stdin and stdout are both terminals.
	Terminal() bool
	// Show prints every effective setting, the restrictions and the differences,
	// and asks nothing.
	Show(approval.View)
	// Review shows the same and asks one y/N.
	Review(approval.View) bool
	// Approve re-inspects after consent, compares the generation and publishes.
	Approve(approval.View) approval.View
}
