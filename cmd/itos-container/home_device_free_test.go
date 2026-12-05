package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

// Slice-87: the retained home's scope key is built from the device-free project.
// Both expected values are computed here from the fixture's observed checkout and
// the wire shape in harness-home.feature, never through the production codec.
func homeDeviceFreeKey(t *testing.T) {
	t.Helper()
	f := newHomeLocalFixture(t, "1000", "1000")
	checkout := f.m.checkout.Identity
	identity, _ := json.Marshal(map[string]any{"schema": 1, "uid": "1000", "checkout": map[string]string{"root": checkout.Root, "inode": checkout.Inode, "git_inode": checkout.GitInode}})
	project := fmt.Sprintf("%x", sha256.Sum256(identity))
	scopeBytes, _ := json.Marshal(map[string]any{"schema": 1, "project": project, "uid": "1000", "gid": "1000", "engine": map[string]string{"endpoint": f.m.b.Endpoint, "id": f.m.b.EngineID}})
	scope := fmt.Sprintf("%x", sha256.Sum256(scopeBytes))

	if code, _, diagnostic := f.command(t, "run", "--", "probe"); code != 0 {
		t.Fatalf("the device-free approval must reach its runtime boundary: exit %d; %s", code, diagnostic)
	}
	code, out, diagnostic := f.command(t, "status", "--homes", "--json")
	var report struct{ Homes []sp.HomeEntry }
	if json.Unmarshal([]byte(out), &report) != nil || code != 0 || len(report.Homes) != 1 {
		t.Fatalf("status --homes must list exactly one home: exit %d; %s %s", code, out, diagnostic)
	}
	home := report.Homes[0]
	if home.Project != project || home.Scope != scope {
		t.Fatalf("home project %s scope %s, want project %s scope %s", home.Project, home.Scope, project, scope)
	}
	if g := f.scope().Generations; len(g) != 1 || g[0].Stage != "retained" {
		t.Fatal("one retained home generation must survive cleanup", g)
	}
}
