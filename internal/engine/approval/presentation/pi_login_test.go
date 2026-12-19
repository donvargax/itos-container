package presentation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

const (
	piGrant     = `{"kind":"pi-login","source":"/a","target":"/run/itos-container/credentials/pi-login"}`
	claudeGrant = `{"kind":"claude-token","source":"/s","target":"/run/itos-container/credentials/claude-token"}`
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
