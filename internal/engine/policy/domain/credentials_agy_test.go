package domain_test

import (
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/policy/port"
)

func TestTheAgyLoginEntryNamesNoSourceAndAlwaysGivesTheLoginFile(t *testing.T) {
	agy := object(map[string]port.Value{"kind": text("agy-login")})
	got := credentialPolicy(port.Value{Kind: port.Array, Items: []port.Value{agy, sourced(text("claude-token"), text("/vault/a"))}})
	want := []port.Credential{{Kind: "agy-login", Source: "~/.gemini/antigravity-cli/antigravity-oauth-token"}, {Kind: "claude-token", Source: "/vault/a"}}
	if got.Policy == nil || !reflect.DeepEqual(got.Policy.Credentials, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestTheAgyLoginEntryRefusesASourceKeyAndASecondEntry(t *testing.T) {
	withSource := credentialPolicy(port.Value{Kind: port.Array, Items: []port.Value{sourced(text("agy-login"), text("/vault/a"))}})
	if withSource.Policy != nil || len(withSource.Issues) != 1 || withSource.Issues[0].Kind != port.UnknownKey || !reflect.DeepEqual(withSource.Issues[0].Path, []string{"credentials", "0", "source"}) {
		t.Fatalf("got %+v", withSource)
	}
	agy := object(map[string]port.Value{"kind": text("agy-login")})
	twice := credentialPolicy(port.Value{Kind: port.Array, Items: []port.Value{agy, agy}})
	if twice.Policy != nil || len(twice.Issues) != 1 || twice.Issues[0].Kind != port.CredentialDuplicate {
		t.Fatalf("got %+v", twice)
	}
}

func sourced(kind, source port.Value) port.Value {
	return object(map[string]port.Value{"kind": kind, "source": source})
}
