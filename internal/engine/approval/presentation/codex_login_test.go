package presentation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

const codexGrant = `{"kind":"codex-login","source":"/h/.codex-login/auth.json","target":"/run/itos-container/credentials/codex-login"}`

func codexSettings(grants string) string {
	return `{"profile":"offline-credentials-v1","policy":{"version":3},"credentials":[` + grants + `],"devcontainer":{"configuration":{}},"installs":[{"name":"codex","version":"1.2.3","sha256":"abc"}]}`
}

const claudeGrant = `{"kind":"claude-token","source":"/s","target":"/run/itos-container/credentials/claude-token"}`

func TestTheProfileLineNamesTheSharedCodexLoginDirectory(t *testing.T) {
	login := "the Codex login directory read-write at /run/itos-container/credentials/codex-login"
	for grants, want := range map[string]string{
		codexGrant:                     "offline-credentials-v1: checkout directory mounted at /workspace plus " + login + "; ",
		claudeGrant + "," + codexGrant: "offline-credentials-v1: checkout directory mounted at /workspace plus the claude-token as an environment variable of the devcontainer exec calls and " + login + "; ",
	} {
		if got := restriction(object(codexSettings(grants))); !strings.HasPrefix(got, want) {
			t.Errorf("profile line = %q, want it to start %q", got, want)
		}
	}
}

func TestTheReviewDescribesTheCodexLoginAndTheInstallItAdds(t *testing.T) {
	review := func(grants string) []string {
		var out bytes.Buffer
		UI{Out: &out}.credentialDisclosure(object(codexSettings(grants)))
		return strings.Split(out.String(), "\n")
	}
	lines := review(codexGrant)
	for _, want := range []string{
		`credentials: codex-login source="/h/.codex-login/auth.json" directory="/h/.codex-login" target="/run/itos-container/credentials/codex-login"`,
		port.CodexLoginShared, port.CredentialOutput,
		"Run adds Codex 1.2.3 (release package SHA-256 abc), with its own update check, analytics, plugins and sandbox off; the container is the sandbox.",
	} {
		if !contains(lines, want) {
			t.Errorf("no line %q in %q", want, lines)
		}
	}
	if contains(lines, port.CredentialExposureEnvironment) || contains(lines, port.CredentialStagingEnvironment) {
		t.Errorf("a login alone is described as a token: %q", lines)
	}
	both := review(claudeGrant + "," + codexGrant)
	for _, want := range []string{port.CredentialExposureEnvironment, port.CredentialStagingEnvironment, port.CodexLoginShared} {
		if !contains(both, want) {
			t.Errorf("no line %q in %q", want, both)
		}
	}
	if contains(review(claudeGrant), port.CodexLoginShared) {
		t.Error("a token alone is described as a shared login")
	}
}
