package command

import (
	"context"

	sockets "github.com/donvargax/itos-container/internal/engine/checkoutsockets/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// socketsReport is the backend doctor names, exactly one member.
type socketsReport struct {
	Backend string `json:"backend"`
}

// socketsOutcome is one detection's result: the backend with its plain line.
// A detection that did not finish is the unknown backend, never a problem.
type socketsOutcome struct {
	report *socketsReport
	line   string
}

var unknownBackend = &socketsOutcome{report: &socketsReport{"unknown"}, line: "checkout socket backend: unknown"}

// detectSockets names the checkout socket backend once the checkout and engine
// inspections have succeeded, whatever the image outcome. A refusal earlier
// leaves no kernel query and no outcome. Naming a backend is not enforcement.
func (c CLI) detectSockets(result port.Result) *socketsOutcome {
	if c.Sockets == nil || !detectable(result) {
		return nil
	}
	ctx, cancel := context.WithDeadline(context.Background(), result.EngineDeadline)
	defer cancel()
	selection := c.Sockets.Detect(ctx, result.Checkout.Root, *result.Engine)
	if ctx.Err() == nil && selection.Confirmed() {
		return confirmed(selection.Backend)
	}
	return unknownBackend
}

func confirmed(backend sockets.Backend) *socketsOutcome {
	switch backend {
	case sockets.Landlock:
		return &socketsOutcome{report: &socketsReport{"landlock"}, line: "checkout socket backend: landlock"}
	case sockets.GVisor:
		return &socketsOutcome{report: &socketsReport{"gvisor"}, line: "checkout socket backend: gvisor"}
	}
	return &socketsOutcome{report: &socketsReport{"neither"}, line: "checkout socket backend: neither; late host sockets reachable"}
}

// detectable requires a validated checkout and engine and no later checkout,
// host or engine refusal: only image outcomes may remain.
func detectable(result port.Result) bool {
	if result.Checkout == nil || result.Engine == nil {
		return false
	}
	for _, issue := range result.Issues {
		switch issue.Kind {
		case port.ImageMissing, port.ImageInspect, port.ImageDigest, port.ImagePlatform, port.ImageUser, port.EgressImage, port.EgressImageMissing:
		default:
			return false
		}
	}
	return true
}
