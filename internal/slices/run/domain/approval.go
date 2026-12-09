package domain

import (
	"strings"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
)

// ApprovalRefusal preserves a safe reason without transporting request contents.
type ApprovalRefusal struct {
	Reason string
	Paths  []string
	// View is the complete inspection a missing or changed approval was judged
	// against, with its candidate, when the engine and the CLI were read: what a
	// person is shown and asked about. It is nil where only local facts decided.
	View *approval.View
}

func (e ApprovalRefusal) Error() string {
	reason := e.Reason
	if reason == "changed" && len(e.Paths) != 0 {
		reason += " at " + strings.Join(e.Paths, ", ")
	}
	return "run approval " + reason + "; use itos container approve"
}

// NeedsApproval is a missing or changed approval with no terminal to ask at. Its
// review was printed, nothing was recorded, and no worker started.
type NeedsApproval struct{ ApprovalRefusal }

// ApprovalDeclined is a terminal answer other than yes, end of input included.
type ApprovalDeclined struct{}

func (ApprovalDeclined) Error() string {
	return "run approval declined at the review; no worker started"
}
