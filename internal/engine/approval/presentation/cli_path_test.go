package presentation

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

const cliSettings = `{"profile":"offline-credentials-v1","policy":{"version":3},"credentials":[{"kind":"claude-token","source":"/s","target":"/run/itos-container/credentials/claude-token"}],"devcontainer":{"configuration":{}}}`

func TestTheCLIPathsProfileLineSaysTheCredentialIsAnEnvironmentVariable(t *testing.T) {
	got := restriction(object(cliSettings))
	want := "offline-credentials-v1: checkout directory mounted at /workspace plus each approved credential as an environment variable of the devcontainer exec calls; "
	if !strings.HasPrefix(got, want) || strings.Contains(got, "read-only credential files") {
		t.Errorf("profile line = %q", got)
	}
}

func TestTheEnginePathsProfileLineKeepsTheFileWording(t *testing.T) {
	got := restriction(object(strings.Replace(cliSettings, `,"devcontainer":{"configuration":{}}`, "", 1)))
	if !strings.Contains(got, "plus read-only credential files under /run/itos-container/credentials; ") {
		t.Errorf("profile line = %q", got)
	}
}

func TestTheDeliveryLineNamesTheEnvironmentOnTheCLIPathAndTheFileOtherwise(t *testing.T) {
	for settings, want := range map[string]string{
		cliSettings: port.CredentialGateEnvironment,
		strings.Replace(cliSettings, `,"devcontainer":{"configuration":{}}`, "", 1): port.CredentialGate,
	} {
		var out bytes.Buffer
		UI{Out: &out}.credentialDisclosure(object(settings))
		lines := strings.Split(out.String(), "\n")
		other := port.CredentialGate
		if want == port.CredentialGate {
			other = port.CredentialGateEnvironment
		}
		if !contains(lines, want) || contains(lines, other) {
			t.Errorf("settings %.40s: delivery line is not %q alone:\n%s", settings, want, out.String())
		}
	}
}

func contains(lines []string, want string) bool {
	for _, line := range lines {
		if line == want {
			return true
		}
	}
	return false
}

func TestTheCLIPathsCredentialLinesDescribeTheEnvironmentDelivery(t *testing.T) {
	var out bytes.Buffer
	UI{Out: &out}.credentialDisclosure(object(cliSettings))
	lines := strings.Split(out.String(), "\n")
	for _, want := range []string{
		`credentials: claude-token source="/s" env="CLAUDE_CODE_OAUTH_TOKEN"`,
		port.CredentialExposureEnvironment, port.CredentialStagingEnvironment, port.CredentialOutput,
	} {
		if !contains(lines, want) {
			t.Errorf("no line %q in\n%s", want, out.String())
		}
	}
	for _, line := range lines {
		if strings.Contains(line, "/run/itos-container/credentials/") || line == port.CredentialExposure || line == port.CredentialStaging {
			t.Errorf("the file wording survives on the CLI path: %q", line)
		}
	}
}

func TestTheEnginePathsCredentialLinesKeepTheFileWording(t *testing.T) {
	var out bytes.Buffer
	UI{Out: &out}.credentialDisclosure(object(strings.Replace(cliSettings, `,"devcontainer":{"configuration":{}}`, "", 1)))
	lines := strings.Split(out.String(), "\n")
	for _, want := range []string{
		`credentials: claude-token source="/s" target="/run/itos-container/credentials/claude-token"`,
		port.CredentialExposure, port.CredentialStaging,
	} {
		if !contains(lines, want) {
			t.Errorf("no line %q in\n%s", want, out.String())
		}
	}
}

func TestAGrantTheRunRefusesIsShownAsRefusedWithNoFileTarget(t *testing.T) {
	got := environmentGrantLines([]port.CredentialGrant{
		{Kind: "github-token", Source: "/g", Target: "/run/itos-container/credentials/github-token"},
		{Kind: "claude-token", Source: "/c", Target: "/run/itos-container/credentials/claude-token"},
	})
	want := []string{
		`credentials: github-token source="/g" refused by run, not delivered`,
		`credentials: claude-token source="/c" env="CLAUDE_CODE_OAUTH_TOKEN"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
}

func TestOnTheCLIPathARefusedGrantReplacesTheExposureAndStagingLines(t *testing.T) {
	grants := []port.CredentialGrant{{Kind: "github-token", Source: "/g", Target: "/t"}, {Kind: "claude-token", Source: "/c", Target: "/t"}}
	lines := CredentialLines(grants, false, true)
	want := "This profile grants credentials that run refuses (github-token): a run with this approval does not start, so no credential value reaches a worker."
	if !contains(lines, want) || contains(lines, port.CredentialExposureEnvironment) || contains(lines, port.CredentialStagingEnvironment) {
		t.Errorf("lines = %q", lines)
	}
	if !contains(lines, port.CredentialOutput) {
		t.Errorf("the output line is missing: %q", lines)
	}
	if got := CredentialLines(grants[1:], false, true); !contains(got, port.CredentialExposureEnvironment) || contains(got, want) {
		t.Errorf("a claude-token alone: %q", got)
	}
	if got := CredentialLines(grants, false, false); !contains(got, port.CredentialExposure) || contains(got, want) {
		t.Errorf("the engine path: %q", got)
	}
	if got := CredentialLines(nil, true, true); got != nil {
		t.Errorf("no grants: %q", got)
	}
	if got := CredentialLines(grants[1:], true, true); !contains(got, port.CredentialNetwork) || !contains(got, port.CredentialLogs) {
		t.Errorf("an allowlist run lacks its network lines: %q", got)
	}
}

func TestRefusedKindsNamesEachOnceAndNeverTheClaudeToken(t *testing.T) {
	got := refusedKinds([]port.CredentialGrant{{Kind: "github-token"}, {Kind: "claude-token"}, {Kind: "github-token"}})
	if !slices.Equal(got, []string{"github-token"}) {
		t.Errorf("refusedKinds = %q", got)
	}
}

func TestTheCLIPathsProfileLineSaysNoCredentialIsDeliveredWhenTheRunRefusesAGrant(t *testing.T) {
	both := strings.Replace(cliSettings, `"credentials":[`, `"credentials":[{"kind":"github-token","source":"/g","target":"/t"},`, 1)
	got := restriction(object(both))
	want := "offline-credentials-v1: checkout directory mounted at /workspace, with no credential delivered because run refuses github-token; "
	if !strings.HasPrefix(got, want) {
		t.Errorf("profile line = %q", got)
	}
}
