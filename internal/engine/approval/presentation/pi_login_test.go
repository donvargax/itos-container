package presentation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

const (
	piGrant     = `{"kind":"pi-login","source":"/a","target":"/run/itos-container/credentials/pi-login"}`
	githubGrant = `{"kind":"github-token","source":"/g","target":"/run/itos-container/credentials/github-token"}`
)

func piSettings(grants, installs string) any {
	return object(`{"profile":"offline-credentials-v1","policy":{"version":3},"credentials":[` + grants + `],"devcontainer":{"configuration":{}}` + installs + `}`)
}

func disclosed(settings any) []string {
	var out bytes.Buffer
	UI{Out: &out}.credentialDisclosure(settings)
	return strings.Split(out.String(), "\n")
}

func TestAPiLoginAloneIsShownAsTheSharedFile(t *testing.T) {
	settings := piSettings(piGrant, `,"installs":[{"name":"pi","version":"1.4.0","integrity":"sha512-x"}]`)
	lines := disclosed(settings)
	for _, want := range []string{
		`credentials: pi-login source="/a" target="/run/itos-container/credentials/pi-login"`,
		port.CredentialExposurePi, port.CredentialGatePi,
		"Run adds pi 1.4.0 (npm package integrity sha512-x); its dependencies are not pinned.",
	} {
		if !contains(lines, want) {
			t.Errorf("no line %q in %q", want, lines)
		}
	}
	for _, not := range []string{port.CredentialExposureEnvironment, port.CredentialStagingEnvironment, port.CredentialGateEnvironment} {
		if contains(lines, not) {
			t.Errorf("a token's line for a pi login: %q", not)
		}
	}
	want := "offline-credentials-v1: checkout directory mounted at /workspace plus the pi login file read-write at /run/itos-container/credentials/pi-login; UID:GID override"
	if got := restriction(settings); !strings.HasPrefix(got, want) {
		t.Errorf("profile line = %q", got)
	}
}

func TestAPiLoginBesideATokenShowsBoth(t *testing.T) {
	settings := piSettings(claudeGrant+","+piGrant, "")
	lines := disclosed(settings)
	for _, want := range []string{port.CredentialExposureEnvironment, port.CredentialStagingEnvironment, port.CredentialExposurePi, port.CredentialGateEnvironment} {
		if !contains(lines, want) {
			t.Errorf("no line %q in %q", want, lines)
		}
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "Run adds") || line == port.CredentialGatePi {
			t.Errorf("unexpected line %q", line)
		}
	}
	want := "as an environment variable of the devcontainer exec calls and the pi login file read-write at /run/itos-container/credentials/pi-login; "
	if got := restriction(settings); !strings.Contains(got, want) {
		t.Errorf("profile line = %q", got)
	}
}

func TestARefusedGrantBesideAPiLoginDeliversNothing(t *testing.T) {
	settings := piSettings(githubGrant+","+piGrant, "")
	if lines := disclosed(settings); contains(lines, port.CredentialExposurePi) {
		t.Errorf("a run that does not start shares nothing: %q", lines)
	}
	if got := restriction(settings); !strings.Contains(got, "run refuses github-token;") || strings.Contains(got, "pi login") {
		t.Errorf("profile line = %q", got)
	}
}

func TestNoPiTargetIsNamedWithoutAPiLoginGrant(t *testing.T) {
	if got := piTarget([]port.CredentialGrant{{Kind: "claude-token", Target: "/t"}}); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestARunWithBothHarnessLoginsNamesBothAndBothInstalls(t *testing.T) {
	codex := `{"kind":"codex-login","source":"/c/auth.json","target":"/run/itos-container/credentials/codex-login"}`
	lines := disclosed(piSettings(codex+","+piGrant, `,"installs":[{"name":"codex","version":"1","sha256":"abc"},{"name":"pi","version":"1.4.0","integrity":"sha512-x"}]`))
	for _, want := range []string{
		port.CodexLoginShared, port.CredentialExposurePi, port.CredentialGateEnvironment,
		"Run adds Codex 1 (release package SHA-256 abc), with its own update check, analytics, plugins and sandbox off; the container is the sandbox.",
		"Run adds pi 1.4.0 (npm package integrity sha512-x); its dependencies are not pinned.",
	} {
		if !contains(lines, want) {
			t.Errorf("no line %q in %q", want, lines)
		}
	}
	profile := restriction(piSettings(codex+","+piGrant, ""))
	if want := "the Codex login directory read-write at /run/itos-container/credentials/codex-login and the pi login file read-write at /run/itos-container/credentials/pi-login"; !strings.Contains(profile, want) {
		t.Errorf("profile %q", profile)
	}
}
