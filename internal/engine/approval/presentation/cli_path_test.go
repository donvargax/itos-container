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
