package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	ac "github.com/donvargax/itos-container/internal/engine/approval/canonical"
	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/manifest/jsonc"
	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
	sc "github.com/donvargax/itos-container/internal/engine/session/codec"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func credentialWarningIntent(t *testing.T, selected ap.Durable, frozen ap.Frozen, host ap.Host, input rp.Input, out map[string]any) {
	t.Helper()
	const name = "credential_warnings"
	token := strings.Repeat("1", 64)
	record, frozenFailure := (ac.JSON{}).FrozenRecord(frozen)
	if frozenFailure != "" {
		t.Fatalf("preflight did not publish a usable frozen snapshot: %s", frozenFailure)
	}
	snapshot := ac.JSON{}.Encode(record)
	codec := sc.JSON{Approval: ac.JSON{}, Parser: jsonc.Parser{}}
	uid, gid := host.Identity()
	store := &st.Store{Codec: codec, Snapshots: map[string][]byte{selected.Reference: snapshot}, UID: uid, GID: gid, Root: input.Root}
	intent, failure := store.New(t.Context(), selected, token)
	out["sourceData"] = 0 // The metadata fixture has no source data capability.
	out["publication"] = failure
	if failure != "" {
		return
	}
	defer intent.Close()
	ref := sp.Reference(frozen.Project, token)
	out["intent"] = string(store.Records[ref])
	// These lookups let the regression test compile on the red tree.
	list := reflect.ValueOf(selected).FieldByName("CredentialWarnings")
	if !list.IsValid() {
		return
	}
	entries := list.FieldByName("Entries")
	used := int(list.FieldByName("Used").Int())
	selection := map[string]any{}
	if used > 0 {
		copy := reflect.New(entries.Type()).Elem()
		copy.Set(entries)
		selection[name] = copy.Slice(0, used).Interface()
	}
	if n := list.FieldByName("Omitted").Int(); n != 0 {
		selection["credential_warnings_omitted"] = n
	}
	out["selection"] = selection
	next := intent.Record()
	next.Stage = "owned"
	next.ContainerID = strings.Repeat("2", 64)
	out["save"] = intent.Save(next) == ""
	saved := string(store.Records[ref])
	out["savedIntent"] = saved
	defects := []string{"change", "drop"}
	if used == 0 {
		defects = []string{"add"}
	}
	unchanged := true
	for _, kind := range defects {
		altered := next
		altered.Stage = "absent"
		warnings := reflect.ValueOf(&altered).Elem().FieldByName("CredentialWarnings")
		switch kind {
		case "add":
			warnings.FieldByName("Used").SetInt(1)
			entry := warnings.FieldByName("Entries").Index(0)
			entry.FieldByName("Rule").SetString("credential.filesystem")
			entry.FieldByName("Path").SetString("/zz")
			entry.FieldByName("Filesystem").SetString("overlay")
		case "change":
			warnings.FieldByName("Entries").Index(0).FieldByName("Filesystem").SetString("x")
		case "drop":
			warnings.SetZero()
		}
		unchanged = intent.Save(altered) == sp.Invalid && unchanged
	}
	var initial, final map[string]json.RawMessage
	_ = json.Unmarshal([]byte(out["intent"].(string)), &initial)
	_ = json.Unmarshal([]byte(saved), &final)
	out["immutable"] = unchanged && string(store.Records[ref]) == saved && string(initial[name]) == string(final[name])
}
