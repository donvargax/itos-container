package porttest

import (
	"context"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
)

// Consent records what run showed and asked, and answers as told. It does no I/O.
type Consent struct {
	IsTerminal bool
	Yes        bool
	// Completed is the view Complete returns, and Completions counts the calls.
	// OnComplete runs inside one.
	Completed   approval.View
	Completions int
	OnComplete  func()
	// Published is the view Approve returns; its Failure refuses the publication.
	Published approval.View
	// OnApprove runs when a publication is asked for, so a test can make the
	// approval's next inspection match.
	OnApprove              func()
	Shown, Reviewed, Asked []approval.View
}

func (c *Consent) Terminal() bool { return c.IsTerminal }
func (c *Consent) Complete(context.Context) approval.View {
	c.Completions++
	if c.OnComplete != nil {
		c.OnComplete()
	}
	return c.Completed
}
func (c *Consent) Show(v approval.View) { c.Shown = append(c.Shown, v) }
func (c *Consent) Review(v approval.View) bool {
	c.Reviewed = append(c.Reviewed, v)
	return c.Yes
}
func (c *Consent) Approve(_ context.Context, v approval.View) approval.View {
	c.Asked = append(c.Asked, v)
	if c.OnApprove != nil {
		c.OnApprove()
	}
	return c.Published
}
