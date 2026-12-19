package canonical

import (
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	manifestport "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func piReady(feature string) readiness.Result {
	r := porttest.Ready()
	r.Policy.Policy.Version = 3
	r.Policy.Policy.Credentials = []policyport.Credential{{Kind: "pi-login", Source: "/vault/auth.json"}}
	if feature != "" {
		r.Manifest.Effective.Configuration = manifestport.Value{Fields: map[string]manifestport.Value{"features": {Fields: map[string]manifestport.Value{feature: {}}}}}
	}
	return r
}

func TestAPiLoginGrantBindsThePinnedInstallUnlessTheProjectListsPi(t *testing.T) {
	codec := JSON{}
	want := `"installs":[{"integrity":"` + readiness.PiIntegrity + `","name":"pi","package":"@earendil-works/pi-coding-agent","version":"1.4.0"}]`
	for feature, installed := range map[string]bool{"": true, "ghcr.io/x/node:1": true, "ghcr.io/x/pi:1": false} {
		got := codec.Candidate(piReady(feature), "1000", "2000")
		if strings.Contains(got.Canonical, want) != installed || strings.Contains(got.Canonical, "installs") != installed {
			t.Errorf("feature %q: %s", feature, got.Canonical)
		}
		record := port.Record{Candidate: got, Generation: "1"}
		if decoded, failure := codec.Decode(got, codec.Encode(record)); failure != "" || decoded.Canonical != got.Canonical {
			t.Errorf("feature %q: the record does not read back: %v", feature, failure)
		}
	}
	r := porttest.Ready()
	if got := codec.Candidate(r, "1000", "2000"); strings.Contains(got.Canonical, "installs") {
		t.Errorf("an install without the grant: %s", got.Canonical)
	}
}

func TestOnlyTheProductsInstallBesideItsGrantIsValid(t *testing.T) {
	good := install{Name: "pi", Package: "p", Version: "1", Integrity: "sha512-x"}
	grants := []port.CredentialGrant{{Kind: "pi-login"}}
	if !validInstalls(nil, nil) || !validInstalls([]install{good}, grants) {
		t.Fatal("the product's own install is refused")
	}
	for name, list := range map[string][]install{
		"two":          {good, good},
		"another name": {{Name: "other", Package: "p", Version: "1", Integrity: "sha512-x"}},
		"no package":   {{Name: "pi", Version: "1", Integrity: "sha512-x"}},
		"no version":   {{Name: "pi", Package: "p", Integrity: "sha512-x"}},
		"no integrity": {{Name: "pi", Package: "p", Version: "1", Integrity: "sha256:x"}},
		"a checksum":   {{Name: "pi", Package: "p", Version: "1", Integrity: "sha512-x", SHA256: "x"}},
	} {
		if validInstalls(list, grants) {
			t.Errorf("%s is accepted", name)
		}
	}
	if validInstalls([]install{good}, []port.CredentialGrant{{Kind: "claude-token"}}) {
		t.Error("an install without its grant is accepted")
	}
}

func TestSettingsWithAnInstallThatHasNoGrantAreNoProfile(t *testing.T) {
	var s settings
	s.Policy.Version = 3
	s.Policy.Network.Mode = "offline"
	s.Profile = "offline-v1"
	if !validProfile(s) {
		t.Fatal("the plain offline profile is refused")
	}
	s.Installs = []install{{Name: "pi", Package: "p", Version: "1", Integrity: "sha512-x"}}
	if validProfile(s) {
		t.Error("an install without its grant is accepted")
	}
}

func TestAGrantsTargetIsOneNameBelowTheCredentialsFolder(t *testing.T) {
	grant := func(target string) []port.CredentialGrant {
		return []port.CredentialGrant{{Kind: "pi-login", Source: "/vault/auth.json", Target: target}}
	}
	if !validGrants(grant("/run/itos-container/credentials/pi-login")) {
		t.Fatal("the product's target is refused")
	}
	other := grant("/run/itos-container/credentials/pi-login")
	other[0].Kind = "other-login"
	if validGrants(other) {
		t.Error("an unknown kind is accepted")
	}
	for _, target := range []string{"/run/itos-container/credentials/nested/pi-login", "/run/itos-container/other/pi-login"} {
		if validGrants(grant(target)) {
			t.Errorf("%s is accepted", target)
		}
	}
}

func TestARunWithBothHarnessGrantsBindsBothInstallsEachWithItsOwnDigest(t *testing.T) {
	grants := []port.CredentialGrant{{Kind: "codex-login"}, {Kind: "pi-login"}}
	got := installs(grants, manifestport.Value{})
	want := []install{
		{Name: "codex", Version: readiness.CodexVersion, SHA256: readiness.CodexSHA256},
		{Name: "pi", Package: readiness.PiPackage, Version: readiness.PiVersion, Integrity: readiness.PiIntegrity},
	}
	if !slices.Equal(got, want) || !validInstalls(got, grants) {
		t.Fatalf("installs %+v", got)
	}
	if validInstalls([]install{want[1], want[0]}, grants) || validInstalls(want, grants[:1]) {
		t.Error("installs out of order or without their grant are accepted")
	}
}
