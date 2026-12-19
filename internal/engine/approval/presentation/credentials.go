package presentation

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

// CredentialLines projects validated frozen grants for approval or status. Only
// display is escaped; canonical bytes and structured JSON retain literal paths. On the devcontainer
// CLI path (cli) the lines say a claude-token is an environment variable the run reads when it
// starts, with the variable's name where the engine path gives a file target, and show a grant the
// run refuses as refused.
func CredentialLines(grants []port.CredentialGrant, network, cli bool) []string {
	if len(grants) == 0 {
		return nil
	}
	lines, exposure := grantLines(grants), []string{port.CredentialExposure, port.CredentialStaging}
	if cli {
		lines, exposure = environmentGrantLines(grants), nil
		if granted(grants, "claude-token") {
			exposure = []string{port.CredentialExposureEnvironment, port.CredentialStagingEnvironment}
		}
		if granted(grants, port.AntigravityKind) {
			exposure = append(exposure, port.AntigravityExposure, port.AntigravityRefresh)
		}
		if granted(grants, "codex-login") {
			exposure = append(exposure, port.CodexLoginShared)
		}
		if granted(grants, "pi-login") {
			exposure = append(exposure, port.CredentialExposurePi)
		}
		if refused := refusedKinds(grants); len(refused) > 0 {
			exposure = []string{"This profile grants credentials that run refuses (" + strings.Join(refused, ", ") + "): a run with this approval does not start, so no credential value reaches a worker."}
		}
	}
	lines = append(append(lines, exposure...), port.CredentialOutput)
	if network {
		lines = append(lines, port.CredentialNetwork, port.CredentialLogs)
	}
	return lines
}

func granted(grants []port.CredentialGrant, kind string) bool {
	return slices.ContainsFunc(grants, func(g port.CredentialGrant) bool { return g.Kind == kind })
}

// delivered is how the profile line says a run on the CLI path delivers the grants.
func delivered(grants []port.CredentialGrant) string {
	var how []string
	agy, codex, pi := granted(grants, port.AntigravityKind), granted(grants, "codex-login"), granted(grants, "pi-login")
	switch {
	case granted(grants, "claude-token") && codex:
		how = append(how, "the claude-token as an environment variable of the devcontainer exec calls")
	case granted(grants, "claude-token"):
		how = append(how, "each approved credential as an environment variable of the devcontainer exec calls")
	}
	if agy {
		how = append(how, "the Antigravity data directory read-write at /run/itos-container/credentials/"+port.AntigravityKind)
	}
	if codex {
		how = append(how, "the Codex login directory read-write at /run/itos-container/credentials/codex-login")
	}
	if pi {
		how = append(how, "the pi login file read-write at "+piTarget(grants))
	}
	return strings.Join(how, " and ")
}

// refusedKinds are the kinds of the grants a run on the CLI path refuses: every kind but the
// claude-token and the three logins, which it delivers.
func refusedKinds(grants []port.CredentialGrant) []string {
	var kinds []string
	for _, g := range grants {
		if g.Kind != "claude-token" && g.Kind != port.AntigravityKind && g.Kind != "codex-login" && g.Kind != "pi-login" && !slices.Contains(kinds, g.Kind) {
			kinds = append(kinds, g.Kind)
		}
	}
	return kinds
}

func grantLines(grants []port.CredentialGrant) []string {
	lines := make([]string, 0, len(grants))
	for _, g := range grants {
		lines = append(lines, fmt.Sprintf("credentials: %s source=%s target=%s", g.Kind, jsonText(g.Source), jsonText(g.Target)))
	}
	return lines
}

// environmentGrantLines are grantLines for the CLI path: env="NAME" in place of target= for a
// claude-token, whose value is the environment variable named TokenVariable; the mounted directory
// beside the source for an agy-login or codex-login; the target of a pi-login, whose file is mounted
// there; and no target for a grant the run refuses.
func environmentGrantLines(grants []port.CredentialGrant) []string {
	lines := grantLines(grants)
	for i, g := range grants {
		switch g.Kind {
		case "claude-token":
			lines[i] = fmt.Sprintf("credentials: %s source=%s env=%s", g.Kind, jsonText(g.Source), jsonText("CLAUDE_CODE_OAUTH_TOKEN"))
		case "pi-login":
		case port.AntigravityKind, "codex-login":
			lines[i] = fmt.Sprintf("credentials: %s source=%s directory=%s target=%s", g.Kind, jsonText(g.Source), jsonText(path.Dir(g.Source)), jsonText(g.Target))
		default:
			lines[i] = fmt.Sprintf("credentials: %s source=%s refused by run, not delivered", g.Kind, jsonText(g.Source))
		}
	}
	return lines
}

func grants(effective any) []port.CredentialGrant {
	s, _ := effective.(map[string]any)
	values, _ := s["credentials"].([]any)
	var result []port.CredentialGrant
	for _, raw := range values {
		g, _ := raw.(map[string]any)
		kind, _ := g["kind"].(string)
		source, _ := g["source"].(string)
		target, _ := g["target"].(string)
		result = append(result, port.CredentialGrant{Kind: kind, Source: source, Target: target})
	}
	return result
}

func requested(v port.View) []port.CredentialGrant {
	if v.Inspection.Ready || v.Inspection.Policy == nil || v.Inspection.Policy.Policy == nil {
		return nil
	}
	var result []port.CredentialGrant
	for _, g := range v.Inspection.Policy.Policy.Credentials {
		result = append(result, port.CredentialGrant{Kind: g.Kind, Source: g.Source, Target: "/run/itos-container/credentials/" + g.Kind})
	}
	slices.SortFunc(result, func(a, b port.CredentialGrant) int { return strings.Compare(a.Kind, b.Kind) })
	return result
}

func restriction(effective any) string {
	s, _ := effective.(map[string]any)
	profile, _ := s["profile"].(string)
	// Only what the layer holds whatever the file says: an accepted file may bind other host
	// paths, publish ports or name hooks, so no claim is made of those; the configuration printed
	// above this line carries the specifics.
	mount := "checkout mounted at /workspace"
	denied := "no credential grants; "
	if len(grants(effective)) > 0 {
		mount = "checkout directory mounted at /workspace plus read-only credential files under /run/itos-container/credentials"
		if cliPath(effective) {
			mount = "checkout directory mounted at /workspace plus " + delivered(grants(effective))
			if refused := refusedKinds(grants(effective)); len(refused) > 0 {
				mount = "checkout directory mounted at /workspace, with no credential delivered because run refuses " + strings.Join(refused, ", ")
			}
		}
		denied = ""
	}
	capabilities := "dropped capabilities"
	if added := addedCapabilities(effective); len(added) > 0 {
		capabilities = "capabilities added by the file (" + strings.Join(added, ", ") + ")"
	}
	network := "network none"
	if allowlist(effective) != nil {
		network = "internal network with no route out"
	}
	if open(effective) {
		network = "internal network whose only route out is an owned proxy to any host on port 443"
	}
	return profile + ": " + mount + "; UID:GID override; no supplementary groups; read-only root; " + capabilities + "; no-new-privileges; " + network + "; " + denied + "ephemeral tmpfs; pids limit 4096"
}

// piTarget is where the pi-login grant's file is mounted.
func piTarget(grants []port.CredentialGrant) string {
	for _, g := range grants {
		if g.Kind == "pi-login" {
			return terminalText(g.Target)
		}
	}
	return ""
}

// cliPath is whether the settings are for a run on the devcontainer CLI path, which they say by
// holding what the CLI read; settings without it are for the engine path's file delivery.
func cliPath(effective any) bool {
	s, _ := effective.(map[string]any)
	_, ok := s["devcontainer"].(map[string]any)
	return ok
}

func (u UI) credentialDisclosure(effective any) {
	for _, line := range CredentialLines(grants(effective), allowlist(effective) != nil, cliPath(effective)) {
		_, _ = fmt.Fprintln(u.Out, line)
	}
	s, _ := effective.(map[string]any)
	p, _ := s["policy"].(map[string]any)
	if p["version"] == json.Number("3") {
		gate := port.CredentialGate
		if cliPath(effective) {
			gate = port.CredentialGateEnvironment
			if granted(grants(effective), "pi-login") && !granted(grants(effective), "claude-token") && !granted(grants(effective), "codex-login") && !granted(grants(effective), port.AntigravityKind) {
				gate = port.CredentialGatePi
			}
		}
		_, _ = fmt.Fprintln(u.Out, gate)
	}
	installed, _ := s["installs"].([]any)
	for _, raw := range installed {
		add, _ := raw.(map[string]any)
		version, _ := add["version"].(string)
		sum, _ := add["sha256"].(string)
		switch add["name"] {
		case "pi":
			integrity, _ := add["integrity"].(string)
			_, _ = fmt.Fprintf(u.Out, "Run adds pi %s (npm package integrity %s); its dependencies are not pinned.\n", terminalText(version), terminalText(integrity))
		case "agy":
			_, _ = fmt.Fprintf(u.Out, "Run adds Antigravity CLI %s (release archive SHA-256 %s) as agy.\n", terminalText(version), terminalText(sum))
		case "codex":
			_, _ = fmt.Fprintf(u.Out, "Run adds Codex %s (release package SHA-256 %s), with its own update check, analytics, plugins and sandbox off; the container is the sandbox.\n", terminalText(version), terminalText(sum))
		}
	}
}

// addedCapabilities names what in the approved configuration gives the container capabilities the
// layer's drop-all does not remove: privileged true, a capAdd entry, or --privileged or --cap-add in
// runArgs. The layer's arguments come after the project's, but the container still carries them.
// It reads the file's own settings and the merged configuration, where an image label or a feature
// adds the same keys.
func addedCapabilities(effective any) []string {
	s, _ := effective.(map[string]any)
	m, _ := s["manifest"].(map[string]any)
	d, _ := s["devcontainer"].(map[string]any)
	var privileged, capAdd, runArgs bool
	for _, source := range []any{m["configuration"], d["configuration"]} {
		configuration, _ := source.(map[string]any)
		privileged = privileged || configuration["privileged"] == true
		list, _ := configuration["capAdd"].([]any)
		capAdd = capAdd || len(list) > 0
		args, _ := configuration["runArgs"].([]any)
		for _, arg := range args {
			text, _ := arg.(string)
			if text == "--privileged" || strings.HasPrefix(text, "--privileged=") || text == "--cap-add" || strings.HasPrefix(text, "--cap-add=") {
				runArgs = true
			}
		}
	}
	var added []string
	for i, name := range []string{"privileged", "capAdd", "runArgs"} {
		if []bool{privileged, capAdd, runArgs}[i] {
			added = append(added, name)
		}
	}
	return added
}
