package disk

import (
	"context"
	"reflect"
	"strings"
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestCredentialFilesystemWarningStore(t *testing.T) {
	for name, create := range map[string]func(port.Binding, port.Record) port.Store{
		"memory": func(b port.Binding, r port.Record) port.Store {
			_, store, _ := f.Fixture()
			store.Codec.(*f.Codec).Value = b
			store.Records = map[string][]byte{port.Reference(r.Project, r.NameToken()): store.Codec.Encode(r)}
			return store
		},
		"disk": func(b port.Binding, r port.Record) port.Store {
			store, _ := egressStore(b, r)
			return store
		},
	} {
		t.Run(name, func(t *testing.T) {
			credentialWarningStoreContract(t, create)
		})
	}
}

// credentialWarningStoreContract checks publication and recovery with and without a frozen grant.
func credentialWarningStoreContract(t *testing.T, create func(port.Binding, port.Record) port.Store) {
	t.Helper()
	ctx := context.Background()
	b, _, _ := f.Fixture()
	plain := approval.Durable{Frozen: b.Frozen}
	warned := plain
	token := strings.Repeat("3", 64)
	r := b.Intent(token)
	r.Stage = "reserved"
	ref := port.Reference(r.Project, token)
	control := create(b, r)
	i, outcome := control.OpenCleanup(ctx, ref)
	if outcome != "" {
		t.Errorf("warning-free recovery with no grant returned %q", outcome)
		return
	}
	i.Close()

	// Keep the regression runnable against types from before warnings existed.
	for _, target := range []any{&warned, &r} {
		list := reflect.ValueOf(target).Elem().FieldByName("CredentialWarnings")
		if !list.IsValid() {
			continue
		}
		list.FieldByName("Used").SetInt(1)
		entry := list.FieldByName("Entries").Index(0)
		entry.FieldByName("Rule").SetString("credential.filesystem")
		entry.FieldByName("Path").SetString("/vault")
		entry.FieldByName("Filesystem").SetString("fuse.sshfs")
	}
	store := create(b, r)
	i, outcome = store.OpenCleanup(ctx, ref)
	if outcome == "" {
		i.Close()
	}
	if outcome != port.Invalid {
		t.Errorf("recovery with warnings and no grant returned %q, want %q", outcome, port.Invalid)
	}
	granted := b
	granted.Credentials[0] = approval.CredentialGrant{
		Kind: "claude-token", Source: "/vault/claude-a", Target: port.CredentialTarget("claude-token"),
	}
	grantedStore := create(granted, r)
	expected := reflect.ValueOf(r).FieldByName("CredentialWarnings")
	for _, test := range []struct {
		name, controlToken, warnedToken string
		publish                         func(context.Context, approval.Durable, string) (port.Intent, port.Outcome)
		publishGranted                  func(context.Context, approval.Durable, string) (port.Intent, port.Outcome)
	}{
		{"New", strings.Repeat("4", 64), strings.Repeat("5", 64), store.New, grantedStore.New},
		{"Prepare", strings.Repeat("6", 64), strings.Repeat("7", 64), store.Prepare, grantedStore.Prepare},
	} {
		i, outcome := test.publish(ctx, plain, test.controlToken)
		if outcome != "" {
			t.Errorf("%s with no warnings and no grant returned %q", test.name, outcome)
			continue
		}
		i.Close()
		i, outcome = test.publish(ctx, warned, test.warnedToken)
		if outcome == "" {
			i.Close()
		}
		if outcome != port.Invalid {
			t.Errorf("%s with warnings and no grant returned %q, want %q", test.name, outcome, port.Invalid)
		}
		i, outcome = store.OpenCleanup(ctx, port.Reference(r.Project, test.warnedToken))
		if outcome == "" {
			i.Close()
		}
		if outcome != port.Refused {
			t.Errorf("refused publication left an intent, outcome %q", outcome)
		}
		i, outcome = test.publishGranted(ctx, warned, test.warnedToken)
		if outcome != "" {
			t.Errorf("%s with warnings and a frozen grant returned %q", test.name, outcome)
			continue
		}
		i.Close()
		i, outcome = grantedStore.OpenCleanup(ctx, port.Reference(r.Project, test.warnedToken))
		if outcome != "" {
			t.Errorf("%s warning publication could not be reopened: %q", test.name, outcome)
			continue
		}
		actual := reflect.ValueOf(i.Record()).FieldByName("CredentialWarnings")
		i.Close()
		if !actual.IsValid() || !reflect.DeepEqual(actual.Interface(), expected.Interface()) {
			t.Errorf("%s did not persist the supplied warning with a frozen grant", test.name)
		}
	}
}
