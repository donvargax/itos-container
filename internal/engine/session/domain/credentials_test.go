package domain

import (
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
	"slices"
	"testing"
)

func credentialSession(t *testing.T) (*f.Registry, *f.RunEngine, string, f.CredentialFixture) {
	t.Helper()
	registry, engine, id := seededSession(t)
	fixture := f.MemoryCredentialFixture(map[string][]byte{"claude-token": []byte("synthetic\n")})
	registry.Store.Codec.(*f.Codec).Value.StagingKinds = fixture.Sources.Kinds()
	return registry, engine, id, fixture
}

func TestCredentialLifecycle(t *testing.T) {
	registry, engine, id, fixture := credentialSession(t)
	grant := approval.CredentialGrant{Kind: "claude-token", Source: "/credentials/claude-token", Target: port.CredentialTarget("claude-token")}
	registry.Store.Codec.(*f.Codec).Value.Credentials[0] = grant
	registry.Store.Codec.(*f.Codec).Value.CredentialCLI = true
	// A completed start removed the staged copies and recorded that.
	r := seedStaged(t, registry, engine, id, fixture)
	if failure := fixture.Stager.Remove(t.Context(), r); failure != "" {
		t.Fatal(failure)
	}
	r.Credentials.Stage = "absent"
	registry.Store.Records[registry.Records[id].Intent] = registry.Store.Codec.Encode(r)
	status := (Recovery{Registry: registry, Engine: engine, Credentials: fixture.Stager}).Status(t.Context())
	if len(status.Failures) != 0 || len(status.Entries) != 1 {
		t.Fatal("credential status refused", status)
	}
	if entry := status.Entries[0]; !entry.CredentialCLI {
		t.Fatal("credential status lost that the approval was made on the CLI path", entry)
	}
	if entry := status.Entries[0]; entry.Staging != "absent" || !slices.Equal(entry.Credentials, []approval.CredentialGrant{grant}) {
		t.Fatal("credential status lost staging observation or approved grants", entry)
	}
	result := (Recovery{Registry: registry, Engine: engine, Credentials: fixture.Stager}).Stop(t.Context(), id)
	if len(result.Failures) != 0 || result.Entries[0].Cleanup != "complete" {
		t.Fatal("credential recovery did not complete")
	}
}
