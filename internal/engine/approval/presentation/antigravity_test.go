package presentation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

const agyGrant = `{"kind":"agy-login","source":"/h/.gemini/antigravity-cli/antigravity-oauth-token","target":"/run/itos-container/credentials/agy-login"}`

const agySettings = `{"profile":"offline-credentials-v1","policy":{"version":3},"credentials":[` + agyGrant + `],"installs":[{"name":"other","version":"2","sha256":"b"},{"name":"agy","version":"1","sha256":"a"}],"devcontainer":{"configuration":{}}}`

func TestAnAgyLoginReviewNamesTheDirectoryWhatItExposesAndTheInstall(t *testing.T) {
	var out bytes.Buffer
	UI{Out: &out}.credentialDisclosure(object(agySettings))
	lines := strings.Split(out.String(), "\n")
	for _, want := range []string{
		`credentials: agy-login source="/h/.gemini/antigravity-cli/antigravity-oauth-token" directory="/h/.gemini/antigravity-cli" target="/run/itos-container/credentials/agy-login"`,
		port.AntigravityExposure, port.AntigravityRefresh, "Run adds Antigravity CLI 1 (release archive SHA-256 a) as agy.",
	} {
		if !contains(lines, want) {
			t.Errorf("no line %q in\n%s", want, out.String())
		}
	}
	if contains(lines, port.CredentialExposureEnvironment) || strings.Count(out.String(), "Run adds") != 1 {
		t.Errorf("output:\n%s", out.String())
	}
	want := "offline-credentials-v1: checkout directory mounted at /workspace plus the Antigravity data directory read-write at /run/itos-container/credentials/agy-login; "
	if got := restriction(object(agySettings)); !strings.HasPrefix(got, want) {
		t.Errorf("profile line = %q", got)
	}
}

func TestAnAgyLoginBesideAClaudeTokenSaysBothDeliveries(t *testing.T) {
	grants := []port.CredentialGrant{{Kind: "agy-login", Source: "/h/a/login", Target: "/t"}, {Kind: "claude-token", Source: "/c", Target: "/t"}}
	lines := CredentialLines(grants, false, true)
	for _, want := range []string{port.CredentialExposureEnvironment, port.CredentialStagingEnvironment, port.AntigravityExposure, port.AntigravityRefresh} {
		if !contains(lines, want) {
			t.Errorf("no line %q in %q", want, lines)
		}
	}
	want := "each approved credential as an environment variable of the devcontainer exec calls and the Antigravity data directory read-write at /run/itos-container/credentials/agy-login"
	if got := delivered(grants); got != want {
		t.Errorf("delivered = %q", got)
	}
}
