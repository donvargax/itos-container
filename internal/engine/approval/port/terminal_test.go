package port_test

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestRequiresTerminalForAllowlistCredentialsOrADevcontainerConfiguration(t *testing.T) {
	for name, row := range map[string]struct {
		edit func(*readiness.Result)
		want bool
	}{
		"offline, nothing else": {func(*readiness.Result) {}, false},
		"allowlist":             {func(r *readiness.Result) { r.Policy.Policy.Network.Mode = "allowlist" }, true},
		"open":                  {func(r *readiness.Result) { r.Policy.Policy.Network.Mode = "open" }, true},
		"devcontainer":          {func(r *readiness.Result) { r.Devcontainer = &readiness.Devcontainer{Configuration: "{}"} }, true},
		"no policy result":      {func(r *readiness.Result) { r.Policy = nil }, false},
		"no policy, devcontainer": {func(r *readiness.Result) {
			r.Policy = nil
			r.Devcontainer = &readiness.Devcontainer{Configuration: "{}"}
		}, true},
	} {
		view := port.View{Inspection: porttest.Ready()}
		row.edit(&view.Inspection)
		if got := view.RequiresTerminal(); got != row.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
