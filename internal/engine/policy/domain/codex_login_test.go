package domain_test

import (
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/policy/port"
)

func TestACodexLoginTakesNoSourceAndNamesTheFixedOne(t *testing.T) {
	login := object(map[string]port.Value{"kind": text("codex-login")})
	got := credentialPolicy(port.Value{Kind: port.Array, Items: []port.Value{login}})
	if want := []port.Credential{{Kind: "codex-login", Source: "~/.codex-login/auth.json"}}; len(got.Issues) != 0 || got.Policy == nil || !reflect.DeepEqual(got.Policy.Credentials, want) {
		t.Fatalf("%#v", got)
	}
	sourced := object(map[string]port.Value{"kind": text("codex-login"), "source": text("/vault/a")})
	got = credentialPolicy(port.Value{Kind: port.Array, Items: []port.Value{sourced}})
	if want := []port.Issue{{Kind: port.UnknownKey, Path: []string{"credentials", "0", "source"}, Version: 3}}; got.Policy != nil || !reflect.DeepEqual(got.Issues, want) {
		t.Fatalf("%#v", got)
	}
	got = credentialPolicy(port.Value{Kind: port.Array, Items: []port.Value{login, login}})
	if want := []port.Issue{{Kind: port.CredentialDuplicate, Path: []string{"credentials", "1", "kind"}, Version: 3}}; !reflect.DeepEqual(got.Issues, want) {
		t.Fatalf("%#v", got)
	}
}
