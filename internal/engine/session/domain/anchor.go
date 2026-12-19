package domain

import (
	"context"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

// releaseAnchor is reachable only after exact worker absence or a reserved
// intent which proves no worker create was issued. It never resolves Source.
func releaseAnchor(ctx context.Context, i port.Intent, c port.RunConnection) port.Outcome {
	r := i.Record()
	if (r.Schema != 2 && r.Schema != 3 && r.Schema != 4) || !r.EgressGone() || (r.Stage != "reserved" && r.Stage != "absent" && r.Stage != "cancelled") {
		return port.Refused
	}
	o, failure := inspectRecoveryAnchor(ctx, i, c)
	if failure != "" {
		return failure
	}
	if o.Name == "" {
		if r.Anchor.Created == "" {
			return port.Incomplete
		}
	} else {
		if r.Anchor.Stage == "intent" {
			r.Anchor.Stage, r.Anchor.Created = "owned", o.Created
			if failure = anchorAuthority(ctx, i, c); failure != "" {
				return failure
			}
			if failure = i.Save(r); failure != "" {
				return port.OwnershipWrite
			}
		}
		// Revalidate every protected record and the daemon, then independently
		// inspect the complete volume tuple immediately before its deletion.
		if failure = anchorAuthority(ctx, i, c); failure != "" {
			return failure
		}
		o, failure = inspectRecoveryAnchor(ctx, i, c)
		if failure != "" {
			return failure
		}
		if o.Name == "" {
			return port.Incomplete
		}
		if failure = anchorAuthority(ctx, i, c); failure != "" {
			return failure
		}
		c.RemoveAnchor(ctx, r.Anchor.Name)
		o, failure = inspectRecoveryAnchor(ctx, i, c)
		if failure != "" {
			return failure
		}
		if o.Name != "" {
			return port.Incomplete
		}
	}
	if failure = anchorAuthority(ctx, i, c); failure != "" {
		return failure
	}
	r.Anchor.Stage = "absent"
	if i.Save(r) != "" {
		return port.CompletionWrite
	}
	return ""
}
