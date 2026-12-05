package domain_test

import (
	"reflect"
	"testing"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
)

func TestCodexLoginDirectoryWarnsWithoutRefusing(t *testing.T) {
	crowded := func(f *porttest.CredentialFiles) {
		n := f.Nodes["/vault/token"]
		n.Path, n.Inode = "/vault/config.toml", n.Inode+100
		f.Nodes[n.Path] = n
	}
	for _, tc := range []struct {
		name   string
		change func(*porttest.CredentialFiles)
		warn   bool
	}{
		{"alone", func(*porttest.CredentialFiles) {}, false},
		{"another file", crowded, true},
		{"unreadable listing", func(f *porttest.CredentialFiles) { f.ReadErrors["/vault"] = true }, true},
		{"empty unfinished batch", func(f *porttest.CredentialFiles) {
			f.Batches = map[string][]porttest.CredentialBatch{"/vault": {{OK: true}}}
		}, true},
		{"another name in a later batch", func(f *porttest.CredentialFiles) {
			f.Batches = map[string][]porttest.CredentialBatch{"/vault": {{Names: []string{"token"}, OK: true}, {Names: []string{"other"}, Done: true, OK: true}}}
		}, true},
		{"own name across batches", func(f *porttest.CredentialFiles) {
			f.Batches = map[string][]porttest.CredentialBatch{"/vault": {{Names: []string{"token"}, OK: true}, {Names: []string{"token"}, Done: true, OK: true}}}
		}, false},
		{"over the entry budget", func(f *porttest.CredentialFiles) {
			names := make([]string, 100001)
			for i := range names {
				names[i] = "token"
			}
			f.Batches = map[string][]porttest.CredentialBatch{"/vault": {{Names: names, Done: true, OK: true}}}
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c, _ := credentialDomainFixture()
			tc.change(f)
			got := credentialInspect(c, []policy.Credential{{Kind: "codex-auth", Source: "/vault/token"}})
			var want []port.CodexLoginWarning
			if tc.warn {
				want = []port.CodexLoginWarning{{Rule: "credential.codex_login", Path: "/vault"}}
			}
			if len(got.Issues) != 0 || !reflect.DeepEqual(got.CodexLogin, want) {
				t.Fatalf("issues %v, warnings %v, want %v", got.Issues, got.CodexLogin, want)
			}
			if f.Calls["source enumeration"] == 0 {
				t.Fatal("the login directory was never listed")
			}
		})
	}
}

func TestOtherKindsNeverListTheirDirectory(t *testing.T) {
	f, c, grants := credentialDomainFixture()
	n := f.Nodes["/vault/token"]
	n.Path, n.Inode = "/vault/other", n.Inode+100
	f.Nodes[n.Path] = n
	got := credentialInspect(c, grants)
	if len(got.Issues) != 0 || got.CodexLogin != nil || f.Calls["source enumeration"] != 0 {
		t.Fatalf("a claude-token source was enumerated or warned: %v %v %v", got.Issues, got.CodexLogin, f.Calls)
	}
	f, c, _ = credentialDomainFixture()
	n = f.Nodes["/vault/token"]
	n.Path, n.Inode = "/vault/other", n.Inode+100
	f.Nodes[n.Path] = n
	codex := credentialInspect(c, []policy.Credential{{Kind: "codex-auth", Source: "/vault/token"}})
	if len(codex.Issues) != 0 || len(codex.CodexLogin) != 1 || f.Calls["source enumeration"] == 0 {
		t.Fatalf("a codex-auth source beside another name was not listed and warned: %v %v %v", codex.Issues, codex.CodexLogin, f.Calls)
	}
}
