package port

import (
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
)

func TestRecordOwnsTheLoginDirectoryOnlyWithTheBindingsOwn(t *testing.T) {
	const directory = "/home/person/.codex-login"
	b := Binding{CodexLogin: directory, Credentials: [3]approval.CredentialGrant{1: {Kind: "codex-auth", Source: directory + "/auth.json", Target: approval.CodexLoginTarget}}}
	r := b.Intent("a")
	if r.CodexLogin != directory || !r.ValidCredentials(b) {
		t.Fatal("the intent record does not carry the approved login directory")
	}
	other := b
	other.CodexLogin = "/home/person/.codex"
	if r.ValidCredentials(other) {
		t.Error("a record with another login directory was valid for the binding")
	}
	none := b
	none.CodexLogin = ""
	if r.ValidCredentials(none) {
		t.Error("a record naming a login directory was valid for a binding with none")
	}
	if (Binding{}).Intent("a").ValidCredentials(b) {
		t.Error("a record with no login directory was valid for a binding with one")
	}
	if !r.OwnsCredentialMounts(Observation{CodexLogin: directory}) {
		t.Error("the observed login directory was not owned")
	}
	for _, observed := range []string{"", "/home/person/.codex"} {
		if r.OwnsCredentialMounts(Observation{CodexLogin: observed}) {
			t.Errorf("owned a worker whose login directory is %q", observed)
		}
	}
	if (Record{}).OwnsCredentialMounts(Observation{CodexLogin: directory}) {
		t.Error("owned a login mount the record does not name")
	}
}

func TestLoginDirectoryIsFixedAcrossTransitions(t *testing.T) {
	r := Binding{CodexLogin: "/a"}.Intent("a")
	r.Schema, r.Stage = 1, "reserved"
	next := r
	next.Stage = "cancelled"
	if !r.ValidTransition(next) {
		t.Fatal("a plain cancellation was refused")
	}
	next.CodexLogin = "/b"
	if r.ValidTransition(next) {
		t.Error("a transition changed the login directory")
	}
	next.CodexLogin = ""
	if r.ValidTransition(next) {
		t.Error("a transition dropped the login directory")
	}
}
