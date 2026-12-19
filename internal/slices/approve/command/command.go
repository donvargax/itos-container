// Package command carries approve's options into its domain.
package command

import (
	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/slices/approve/domain"
	"github.com/donvargax/itos-container/internal/slices/approve/port"
)

// CLI offers terminal review or exact optional fingerprint consent.
type CLI struct {
	JSON         bool                  `name:"json" negatable:"" env:"ITOS_JSON" help:"Print one JSON object; never prompt."`
	Project      string                `help:"The absolute path of the main clone whose approval this checkout uses; a caller that runs each command in a fresh clone names it."`
	Fingerprint  *string               `help:"Approve these exact current settings without a terminal, only for offline grants without credentials."`
	Service      port.Service          `kong:"-"`
	Presentation approval.Presentation `kong:"-"`
}

// Run delegates consent and presentation through their ports.
func (c CLI) Run(ui *cli.UI) int {
	view := domain.Approve(c.Service, c.Presentation, c.Fingerprint, c.JSON)
	code := c.Presentation.Print(view, c.JSON)
	warnings := view.Inspection.Credentials.FilesystemWarnings()
	for _, line := range readiness.CredentialWarningLines(warnings.Values(), warnings.Omitted, "is not checked") {
		ui.Line(line)
	}
	if line := view.Inspection.ScanCapWarning(); line != "" {
		ui.Line(line)
	}
	return code
}

// Help states both the human flow and its deliberate host-agent limitation.
func (CLI) Help() string {
	return "\nBare approve at a terminal shows effective settings and changes since the last approval, then asks y/N.\nApproval is remembered until settings change; an unchanged approval does not ask again.\nUse doctor to inspect the fingerprint. Optional --fingerprint <value> approves only a matching offline grant without credentials and without a terminal.\nNetwork or credential grants require the person at a real terminal; --fingerprint refuses. So does an approval that holds a devcontainer configuration. Bare approve without terminal stdin and stdout, or with JSON, refuses.\n\nan agent on the host can approve offline settings through --fingerprint, or any settings through a faked terminal while unsandboxed.\n\nApproval records what was approved, not who.\n\nA credential source written as ~/ is shown and approved as the path the account home expands it to.\n" + approval.CredentialHelp()
}
