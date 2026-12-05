package disk

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

// linkedAnchor moves the account's .local behind a link and returns the control
// with a Paths adapter, the resolved anchor and the link's written target.
func linkedAnchor(t *testing.T) (Control, port.Candidate, string, string) {
	t.Helper()
	control, c, _, home, _ := controlFixture(t)
	base, err := filepath.EvalSymlinks(filepath.Dir(home))
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(base, "account-local")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(home, ".local")); err != nil {
		t.Fatal(err)
	}
	control.Store.Paths = &Paths{}
	return control, c, filepath.Join(target, "state", "itos-container"), filepath.Join(home, ".local")
}

func TestControlResolvesALinkInTheAccountHomesStatePath(t *testing.T) {
	control, c, anchor, link := linkedAnchor(t)
	resolving := control.Store.Paths
	control.Store.Paths = nil
	if _, failure := control.Begin(context.Background(), c, true); failure != "state.path" {
		t.Fatalf("failure %q without Paths, want state.path", failure)
	}
	control.Store.Paths = resolving
	reader, failure := control.Begin(context.Background(), c, false)
	if failure != "" {
		t.Fatalf("read transaction on a linked anchor: %s", failure)
	}
	reader.Close()
	writer, failure := control.Begin(context.Background(), c, true)
	if failure != "" {
		t.Fatalf("write transaction on a linked anchor: %s", failure)
	}
	writer.Close()
	data, err := os.ReadFile(filepath.Join(anchor, "coordination", "self.json"))
	if err != nil {
		t.Fatal(err)
	}
	var binding struct {
		Path     string
		Complete bool
	}
	if err := json.Unmarshal(data, &binding); err != nil {
		t.Fatal(err)
	}
	if binding.Path != anchor || !binding.Complete {
		t.Fatalf("self binding %+v, want the resolved %s", binding, anchor)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was changed: %v %v", info, err)
	}
}

func TestControlRefusesAnAnchorMovedBehindALink(t *testing.T) {
	control, c, anchor, link := linkedAnchor(t)
	tx, failure := control.Begin(context.Background(), c, true)
	if failure != "" {
		t.Fatalf("write transaction on a linked anchor: %s", failure)
	}
	tx.Close()
	state := filepath.Dir(anchor)
	moved := filepath.Join(filepath.Dir(state), "moved-state")
	if err := os.Rename(state, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, state); err != nil {
		t.Fatal(err)
	}
	control.Store.Paths = &Paths{}
	if _, failure := control.Begin(context.Background(), c, false); failure != "state.path" {
		t.Fatalf("failure %q, want state.path", failure)
	}
	if _, err := os.Stat(filepath.Join(moved, "itos-container", "coordination", "self.json")); err != nil {
		t.Fatalf("the moved binding was changed: %v", err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was changed: %v %v", info, err)
	}
}

func TestCatalogResolvesALinkInTheAccountHomesStatePath(t *testing.T) {
	control, c, anchor, _ := linkedAnchor(t)
	catalog := Catalog{Account: control.Account, Store: control.Store}
	key := "b" + c.Project[1:]
	directory, failure := catalog.Open(context.Background(), c.UID, key, true)
	if failure != "" {
		t.Fatalf("open under a linked anchor: %s", failure)
	}
	directory.Close()
	if _, err := os.Stat(filepath.Join(anchor, "homes", key)); err != nil {
		t.Fatalf("the home catalog entry is not at the resolved anchor: %v", err)
	}
	names, failure := catalog.List(context.Background(), c.UID)
	if failure != "" || len(names) != 1 || names[0] != key {
		t.Fatalf("list %v %q", names, failure)
	}
}

func TestCatalogRefusesALinkedStatePathIntoTheCheckout(t *testing.T) {
	control, _, _, home, _ := controlFixture(t)
	checkout := t.TempDir()
	checkout, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(checkout, "local"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(checkout, "local"), filepath.Join(home, ".local")); err != nil {
		t.Fatal(err)
	}
	control.Store.Paths = &Paths{}
	catalog := Catalog{Account: control.Account, Store: control.Store, Checkout: checkout}
	if _, failure := catalog.List(t.Context(), "1000"); failure != "state.path" {
		t.Fatalf("list %q, want state.path", failure)
	}
	if d, failure := catalog.Open(t.Context(), "1000", strings.Repeat("a", 64), true); failure != "state.path" || d != nil {
		t.Fatalf("open %v %q, want state.path", d, failure)
	}
	if _, err := os.Lstat(filepath.Join(checkout, "local", "state")); err == nil {
		t.Fatal("state was created inside the checkout")
	}
	elsewhere := Catalog{Account: control.Account, Store: control.Store, Checkout: t.TempDir()}
	key := strings.Repeat("a", 64)
	directory, failure := elsewhere.Open(t.Context(), "1000", key, true)
	if failure != "" {
		t.Fatalf("open through a link outside the checkout: %q", failure)
	}
	directory.Close()
	if _, err := os.Stat(filepath.Join(checkout, "local", "state", "itos-container", "homes", key)); err != nil {
		t.Fatalf("the entry is not at the resolved target: %v", err)
	}
}
