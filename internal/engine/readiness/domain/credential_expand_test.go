package domain_test

import (
	"reflect"
	"strings"
	"testing"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/domain"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestExpandCredentialsReplacesOnlyTheLeadingHomeMark(t *testing.T) {
	grants := []policy.Credential{
		{Kind: "claude-token", Source: "~/a/~/$HOME"},
		{Kind: "github-token", Source: "/vault/~/token"},
	}
	got, tooLong := domain.ExpandCredentials("/home/u", grants)
	want := []policy.Credential{
		{Kind: "claude-token", Source: "/home/u/a/~/$HOME"},
		{Kind: "github-token", Source: "/vault/~/token"},
	}
	if !reflect.DeepEqual(got, want) || tooLong[0] || tooLong[1] {
		t.Fatalf("expanded %#v %v, want %#v", got, tooLong, want)
	}
	if grants[0].Source != "~/a/~/$HOME" {
		t.Fatal("the written grants were changed")
	}
}

func TestExpandedCredentialLengthIsInclusiveAt4095(t *testing.T) {
	home := "/home/u"
	for _, tc := range []struct {
		size    int
		tooLong bool
	}{{4095, false}, {4096, true}} {
		name := strings.Repeat("t", tc.size-len(home)-1)
		got, tooLong := domain.ExpandCredentials(home, []policy.Credential{{Kind: "claude-token", Source: "~/" + name}})
		if len(got[0].Source) != tc.size || tooLong[0] != tc.tooLong {
			t.Fatalf("expanded %d bytes, too long %v, want %d, %v", len(got[0].Source), tooLong[0], tc.size, tc.tooLong)
		}
	}
}

func TestCredentialObservationExpandsTheAccountHome(t *testing.T) {
	_, c, _ := credentialDomainFixture()
	c.Input.AccountHome = "/vault"
	got := credentialInspect(c, []policy.Credential{{Kind: "claude-token", Source: "~/token"}})
	if len(got.Issues) != 0 || !reflect.DeepEqual(got.Grants, []policy.Credential{{Kind: "claude-token", Source: "/vault/token"}}) {
		t.Fatalf("expansion: %#v", got)
	}
}

func TestCredentialObservationRefusesAnUnavailableAccountHomeBeforeExpansion(t *testing.T) {
	fs, c, _ := credentialDomainFixture()
	got := credentialInspect(c, []policy.Credential{{Kind: "claude-token", Source: "~/token"}})
	want := []port.CredentialIssue{{Rule: "state.unavailable", Index: -1}}
	if !reflect.DeepEqual(got.Issues, want) || len(got.Grants) != 0 || fs.Calls["source metadata"] != 0 {
		t.Fatalf("no account home: %#v %v", got, fs.Calls)
	}
}

func TestCredentialObservationRefusesAnOverlongExpansionWithoutWalkingIt(t *testing.T) {
	_, c, _ := credentialDomainFixture()
	c.Input.AccountHome = "/vault"
	long := "~/" + strings.Repeat("t", 4096-len("/vault/"))
	got := credentialInspect(c, []policy.Credential{{Kind: "claude-token", Source: long}, {Kind: "github-token", Source: "/vault/other"}})
	want := []port.CredentialIssue{{Rule: "credential.path", Index: 0}, {Rule: "credential.missing", Index: 1}}
	if !reflect.DeepEqual(got.Issues, want) {
		t.Fatalf("issues %#v, want %#v", got.Issues, want)
	}
	if len(got.Grants) != 2 || len(got.Grants[0].Source) != 4096 || got.Grants[1].Source != "/vault/other" {
		t.Fatalf("grants %#v", got.Grants)
	}
}
