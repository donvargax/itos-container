package disk

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
)

type diskPathsWorld struct {
	t    *testing.T
	root string
}

func (w diskPathsWorld) Root() string { return w.root }
func (w diskPathsWorld) Dir(path string) {
	w.t.Helper()
	if err := os.MkdirAll(path, 0700); err != nil {
		w.t.Fatal(err)
	}
}
func (w diskPathsWorld) File(path string) {
	w.t.Helper()
	if err := os.WriteFile(path, nil, 0600); err != nil {
		w.t.Fatal(err)
	}
}
func (w diskPathsWorld) Link(path, target string) {
	w.t.Helper()
	if err := os.Symlink(target, path); err != nil {
		w.t.Fatal(err)
	}
}
func (w diskPathsWorld) Retarget(path, target string) {
	w.t.Helper()
	if err := os.Remove(path); err != nil {
		w.t.Fatal(err)
	}
	w.Link(path, target)
}
func (diskPathsWorld) Resolves(string, string) {}

// storePaths asks the store for the account home's resolution, the way the
// control and the catalog do.
type storePaths struct{ store Store }

func (s storePaths) Resolve(path string) string {
	home, _ := s.store.account(path)
	return home
}

func TestPathsContract(t *testing.T) {
	porttest.PathsContract(t, func(t *testing.T) (port.Paths, porttest.PathsWorld) {
		root, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return storePaths{Store{Paths: &Paths{}}}, diskPathsWorld{t, root}
	})
}

type fakePathsWorld struct {
	diskPathsWorld
	paths *porttest.Paths
}

func (w fakePathsWorld) Resolves(path, want string) { w.paths.Resolved[path] = want }

func TestPathsFakeContract(t *testing.T) {
	porttest.PathsContract(t, func(t *testing.T) (port.Paths, porttest.PathsWorld) {
		root, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		paths := &porttest.Paths{Resolved: map[string]string{}}
		return storePaths{Store{Paths: paths}}, fakePathsWorld{diskPathsWorld{t, root}, paths}
	})
}

func TestPathsRejectsAnUnsearchableComponent(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(root, "locked")
	if err := os.MkdirAll(filepath.Join(locked, "inner"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0700) })
	if os.Geteuid() == 0 {
		t.Skip("root searches every directory")
	}
	path := filepath.Join(locked, "inner", "state")
	if got := (&Paths{}).Resolve(path); got != path {
		t.Fatalf("Resolve(%q) = %q, want it unchanged", path, got)
	}
}

func TestPathsKeepsAPathWithAParentReference(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"real/inner", "real/state", "state"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "real", "inner"), link); err != nil {
		t.Fatal(err)
	}
	path := link + "/../state"
	if got := (&Paths{}).Resolve(path); got != path {
		t.Fatalf("Resolve(%q) = %q, want it unchanged", path, got)
	}
}
