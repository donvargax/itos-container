package canonical

import (
	"testing"

	manifestport "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

func TestBothLoginsAddBothPinnedInstalls(t *testing.T) {
	grants := []port.CredentialGrant{{Kind: port.AntigravityKind}, {Kind: policyport.CodexLoginKind}}
	got := installs(grants, manifestport.Value{})
	if len(got) != 2 || got[0].Name != "agy" || got[1].Name != "codex" || !validInstalls(got, grants) {
		t.Fatalf("installs %+v", got)
	}
	if validInstalls(got[1:], grants) || validInstalls(append(got, got[0]), grants) || validInstalls(got, grants[:1]) {
		t.Error("a missing, repeated or ungranted install was accepted")
	}
}

func TestThreeLoginsAddThreeInstallsEachWithItsOwnDigest(t *testing.T) {
	grants := []port.CredentialGrant{{Kind: port.AntigravityKind}, {Kind: policyport.CodexLoginKind}, {Kind: "pi-login"}}
	got := installs(grants, manifestport.Value{})
	if len(got) != 3 || got[0].Name != "agy" || got[1].Name != "codex" || got[2].Name != "pi" || !validInstalls(got, grants) {
		t.Fatalf("installs %+v", got)
	}
	for i, in := range got {
		if (in.Name == "pi") != (in.Integrity != "") || (in.Name == "pi") == (in.SHA256 != "") {
			t.Errorf("digest of install %d: %+v", i, in)
		}
	}
}
