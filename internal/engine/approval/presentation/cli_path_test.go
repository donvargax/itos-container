package presentation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

const cliSettings = `{"profile":"offline-credentials-v1","policy":{"version":3},"credentials":[{"kind":"claude-token","source":"/s","target":"/run/itos-container/credentials/claude-token"}],"devcontainer":{"configuration":{}}}`

func TestTheCLIPathsProfileLineSaysTheCredentialIsAnEnvironmentVariable(t *testing.T) {
	got := restriction(object(cliSettings))
	want := "offline-credentials-v1: checkout directory mounted at /workspace plus each approved credential as an environment variable of the devcontainer up and exec calls; "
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

func TestAGithubGrantKeepsItsFileTargetOnTheCLIPath(t *testing.T) {
	got := environmentGrantLines([]port.CredentialGrant{{Kind: "github-token", Source: "/g", Target: "/run/itos-container/credentials/github-token"}})
	if len(got) != 1 || !strings.Contains(got[0], `target="/run/itos-container/credentials/github-token"`) {
		t.Errorf("lines = %q", got)
	}
}
