package domain_test

import (
	"testing"
	"time"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
)

func TestAFileBesideTheCodexLoginIsReportedAndOnlyThen(t *testing.T) {
	for name, row := range map[string]struct {
		kind   string
		change func(*porttest.CredentialFiles)
		want   string
	}{
		"only the login": {"codex-login", func(*porttest.CredentialFiles) {}, ""},
		"another file": {"codex-login", func(f *porttest.CredentialFiles) {
			n := f.Nodes["/vault/auth.json"]
			n.Path, n.Inode = "/vault/notes.txt", 91
			f.Nodes[n.Path] = n
		}, "/vault"},
		"another file after an empty-handed batch": {"codex-login", func(f *porttest.CredentialFiles) {
			f.Batches = map[string][]porttest.CredentialBatch{"/vault": {{Names: []string{"auth.json"}, OK: true}, {Names: []string{"x"}, Done: true, OK: true}}}
		}, "/vault"},
		"a listing that never ends and names nothing": {"codex-login", func(f *porttest.CredentialFiles) {
			f.Batches = map[string][]porttest.CredentialBatch{"/vault": {{OK: true}}}
		}, ""},
		"a listing past the deadline": {"codex-login", func(f *porttest.CredentialFiles) {
			n := f.Nodes["/vault/auth.json"]
			n.Path, n.Inode = "/vault/notes.txt", 91
			f.Nodes[n.Path] = n
			f.Elapsed = time.Minute
		}, ""},
		"a listing that fails": {"codex-login", func(f *porttest.CredentialFiles) { f.ReadErrors["/vault"] = true }, ""},
		"a login that is absent": {"codex-login", func(f *porttest.CredentialFiles) {
			n := f.Nodes["/vault/auth.json"]
			delete(f.Nodes, n.Path)
			n.Path = "/vault/notes.txt"
			f.Nodes[n.Path] = n
		}, ""},
		"another kind's source": {"claude-token", func(f *porttest.CredentialFiles) {
			n := f.Nodes["/vault/auth.json"]
			n.Path, n.Inode = "/vault/notes.txt", 91
			f.Nodes[n.Path] = n
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			f, c, _ := credentialDomainFixture()
			n := f.Nodes["/vault/token"]
			delete(f.Nodes, n.Path)
			n.Path = "/vault/auth.json"
			f.Nodes[n.Path] = n
			row.change(f)
			got := credentialInspect(c, []policy.Credential{{Kind: row.kind, Source: "/vault/auth.json"}})
			if got.ExtraFiles != row.want {
				t.Fatalf("ExtraFiles = %q, want %q (issues %v)", got.ExtraFiles, row.want, got.Issues)
			}
			var none []port.CredentialIssue
			if name != "a login that is absent" && name != "a listing past the deadline" && len(got.Issues) != len(none) {
				t.Fatalf("the warning's row has issues %v", got.Issues)
			}
		})
	}
}
