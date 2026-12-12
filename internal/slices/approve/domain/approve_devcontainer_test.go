package domain

import (
	"strings"
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	enginefake "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/slices/approve/port/porttest"
)

// A fingerprint approves nothing: every approval is approved at a terminal, whether or not its
// inspection holds a devcontainer configuration, and the fingerprint is never read.
func TestADevcontainerConfigurationRequiresTerminalForTheFingerprintRoute(t *testing.T) {
	good := "sha256:" + strings.Repeat("a", 64)
	other, short := "sha256:"+strings.Repeat("b", 64), "x"
	for name, row := range map[string]struct {
		devcontainer bool
		fingerprint  *string
		want         approval.Failure
	}{
		"exact":               {true, &good, "approve.terminal-required"},
		"another":             {true, &other, "approve.terminal-required"},
		"malformed":           {true, &short, "approve.terminal-required"},
		"none, at a terminal": {true, nil, ""},
		"no configuration":    {false, &good, "approve.terminal-required"},
	} {
		service := &porttest.Service{View: approval.View{Inspection: enginefake.Ready(), Status: "missing", Candidate: approval.Candidate{Fingerprint: good}}}
		if row.devcontainer {
			service.View.Inspection.Devcontainer = &readiness.Devcontainer{Configuration: "{}"}
		}
		result := Approve(service, &porttest.UI{IsTerminal: true, Yes: true}, row.fingerprint, false)
		published := service.Publications == 1
		if result.Failure != row.want || published != (row.want == "") {
			t.Errorf("%s: failure %q, published %v", name, result.Failure, published)
		}
	}
}
