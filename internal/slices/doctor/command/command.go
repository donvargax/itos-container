// Package command carries doctor's command-line request to its domain.
package command

import (
	"fmt"
	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/slices/doctor/domain"
	"github.com/donvargax/itos-container/internal/slices/doctor/port"
)

// CLI is the doctor command, with its inspection capability injected by main.
type CLI struct {
	Approval        port.Approval         `kong:"-"`
	Presentation    approval.Presentation `kong:"-"`
	Policies        port.Policies         `kong:"-"`
	RootPolicies    port.Policies         `kong:"-"` // reads through the root Credentials pins
	Manifests       port.Manifests        `kong:"-"`
	Readiness       port.Readiness        `kong:"-"`
	Credentials     port.Credentials      `kong:"-"`
	Sockets         port.Sockets          `kong:"-"`
	Project         string                `help:"The absolute path of the main clone whose approval this checkout uses; a caller that runs each command in a fresh clone names it."`
	PolicyOnly      bool                  `name:"policy-only" negatable:"" help:"Validate only itos-container.yaml, without manifest, host or approval checks."`
	ManifestOnly    bool                  `name:"manifest-only" negatable:"" help:"Validate policy and manifest only; image metadata, host readiness and approval are not checked."`
	CredentialsOnly bool                  `name:"credentials-only" negatable:"" help:"Inspect source metadata without reading credential contents; does not approve."`
	JSON            bool                  `name:"json" negatable:"" env:"ITOS_JSON" help:"Print one JSON object."`
}

// Help documents the implemented inspection scope and machine contract.
func (CLI) Help() string {
	return "\nUse --policy-only to validate itos-container.yaml in the effective working directory.\n" +
		"Use --manifest-only to validate the selected manifest and checkout workspace.\n" +
		"Image metadata, host readiness and approval were not checked by these modes.\n\n" +
		"    --credentials-only inspects metadata without reading credential contents.\n" +
		"    This does not approve; manifest, engine and approval are not checked.\n" +
		"    Filesystems other than ext4, btrfs and xfs give credential.filesystem warnings, not refusals.\n\n" +
		"    Ordinary doctor inspects the checkout, local engine and exact cached image.\n" +
		"    --json prints schema 1, ok, problems, effective data and inspection facts.\n" +
		"    File-only modes identify their scope as policy or manifest.\n" +
		"    Ordinary inspection reports the fingerprint and current approval status; runtime isolation remains unproven.\n" +
		"    It also names the checkout socket backend the host offers (landlock, gvisor or neither),\n" +
		"    or unknown when detection could not finish; naming a backend is not enforcement.\n" +
		"    Exit codes:\n" +
		"      0  policy validation succeeded; other requested inspections also succeeded\n" +
		"      1  unsupported or changed checkout, host, engine or image, or control state that is\n" +
		"         unsafe, invalid or exposed to a worker checkout; unsafe credential source metadata or location\n" +
		"      2  invalid policy or command line, or invalid selected manifest, or a state location that\n" +
		"         is relative or not valid UTF-8 (approval.state.location), or a credential source\n" +
		"         over 4095 UTF-8 bytes once ~/ is replaced by the account home (credential.path)\n" +
		"      3  policy cannot be read, or another required local resource is unavailable,\n" +
		"         including the account home or retained control state;\n" +
		"         missing credential source or unavailable credential evidence\n" +
		"      75 engine inspection failed or exceeded five seconds, or the control-state lock\n" +
		"         was still held after ten seconds (approval.state.busy; retry the same command)\n"
}

// Run reports the domain's inspection result through the UI.
func (c CLI) Run(ui *cli.UI) int {
	if c.PolicyOnly && c.ManifestOnly || c.CredentialsOnly && (c.PolicyOnly || c.ManifestOnly) {
		return ui.Usage("doctor", fmt.Errorf("--manifest-only, --policy-only and --credentials-only cannot be combined"), c.JSON)
	}
	if c.PolicyOnly {
		return presentPolicy(ui, domain.Inspect(c.Policies), c.JSON)
	}
	if c.CredentialsOnly {
		policy, result := domain.InspectCredentials(c.RootPolicies, c.Credentials)
		if result == nil {
			return presentPolicy(ui, policy, c.JSON)
		}
		return presentCredentials(ui, requestedCredentials(policy), *result, c.JSON)
	}
	if !c.ManifestOnly {
		result := domain.InspectReadiness(c.Readiness)
		sockets := c.detectSockets(result)
		if c.Approval != nil {
			view := c.Approval.InspectReadiness(result)
			return presentApprovalReadiness(ui, view, c.Presentation, c.JSON, sockets)
		}
		return presentReadiness(ui, result, c.JSON, sockets)
	}
	policy, manifest := domain.InspectManifest(c.Policies, c.Manifests)
	if manifest == nil {
		return presentPolicy(ui, policy, c.JSON)
	}
	return PresentManifest(ui, *manifest, c.JSON)
}
