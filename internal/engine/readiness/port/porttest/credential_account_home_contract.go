package porttest

import (
	"reflect"
	"strings"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// credentialAccountHomeContract judges ~/ expansion: the account home replaces
// the mark before any path is judged, the expanded grants come back whatever
// else is refused, and a lookup that failed refuses before expansion.
func credentialAccountHomeContract(t Reporter, observe func(*CredentialFiles, []policy.Credential, port.CredentialInput) port.CredentialResult, input port.CredentialInput) {
	t.Helper()
	written := []policy.Credential{{Kind: "claude-token", Source: "~/token"}}
	expanded := []policy.Credential{{Kind: "claude-token", Source: "/vault/token"}}
	withHome := input
	withHome.AccountHome = "/vault"
	got := observe(CredentialFixture(), written, withHome)
	if len(got.Issues) != 0 || !reflect.DeepEqual(got.Grants, expanded) {
		t.Errorf("expansion: %#v, want %#v", got, expanded)
	}
	got = observe(CredentialFixture(), expanded, withHome)
	if len(got.Issues) != 0 || !reflect.DeepEqual(got.Grants, expanded) {
		t.Errorf("absolute source: %#v, want %#v", got, expanded)
	}
	got = observe(CredentialFixture(), written, input)
	if !reflect.DeepEqual(got.Issues, []port.CredentialIssue{{Rule: "state.unavailable", Index: -1}}) || len(got.Grants) != 0 {
		t.Errorf("no account home: %#v", got)
	}
	for size, rule := range map[int]string{4095: "credential.missing", 4096: "credential.path"} {
		long := []policy.Credential{{Kind: "claude-token", Source: "~/" + strings.Repeat("t", size-len("/vault/"))}}
		got = observe(CredentialFixture(), long, withHome)
		if !reflect.DeepEqual(got.Issues, []port.CredentialIssue{{Rule: rule, Index: 0}}) || len(got.Grants) != 1 || len(got.Grants[0].Source) != size {
			t.Errorf("%d bytes expanded: %#v", size, got)
		}
	}
}
