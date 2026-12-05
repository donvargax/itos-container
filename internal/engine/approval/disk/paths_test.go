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

func TestPathsLeavesAWorkerWritableLinkUnresolved(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	checkout, outside, other := filepath.Join(root, "checkout"), filepath.Join(root, "outside"), filepath.Join(root, "other")
	for _, dir := range []string{filepath.Join(checkout, "inner"), filepath.Join(outside, "state"), filepath.Join(other, "state")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := func(name, target string) string {
		path := filepath.Join(root, name)
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	inside := filepath.Join(checkout, "state-link")
	if err := os.Symlink(outside, inside); err != nil {
		t.Fatal(err)
	}
	hop := filepath.Join(checkout, "hop")
	if err := os.Symlink(filepath.Join(outside, "state"), hop); err != nil {
		t.Fatal(err)
	}
	relative := filepath.Join(checkout, "inner", "relative")
	if err := os.Symlink("../../other", relative); err != nil {
		t.Fatal(err)
	}
	outer := filepath.Join(root, "outer-link")
	if err := os.Symlink(checkout, outer); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	viaHop := link("via-hop", hop)
	elsewhere := link("elsewhere", other)
	for _, tc := range []struct{ name, worker, input, want string }{
		{"a link inside the checkout", checkout, inside, inside},
		{"a path below a link inside the checkout", checkout, filepath.Join(inside, "state"), filepath.Join(inside, "state")},
		{"a link outside that leads to one inside", checkout, viaHop, viaHop},
		{"a relative link inside the checkout", checkout, filepath.Join(relative, "state"), filepath.Join(relative, "state")},
		{"a checkout reached through a link", outer, inside, inside},
		{"a link outside the checkout", checkout, elsewhere, other},
		{"a link when no worker is named", "", inside, outside},
		{"a worker named relatively", "checkout", inside, inside},
		{"a worker named relatively with dots", "./checkout/inner/..", inside, inside},
		{"the checkout itself", checkout, outer, checkout},
		{"a checkout that does not exist", filepath.Join(root, "absent"), elsewhere, elsewhere},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := (&Paths{Worker: tc.worker}).Resolve(tc.input); got != tc.want {
				t.Fatalf("Resolve(%q) with worker %q = %q, want %q", tc.input, tc.worker, got, tc.want)
			}
		})
	}
	t.Run("the refusal is kept for the life of the value", func(t *testing.T) {
		paths := &Paths{Worker: checkout}
		if got := paths.Resolve(inside); got != inside {
			t.Fatalf("Resolve(%q) = %q", inside, got)
		}
		if err := os.Remove(inside); err != nil {
			t.Fatal(err)
		}
		if got := paths.Resolve(inside); got != inside {
			t.Fatalf("Resolve(%q) after removal = %q", inside, got)
		}
	})
}

func TestLinksBoundsALoop(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	if err := os.Symlink(b, a); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a, b); err != nil {
		t.Fatal(err)
	}
	if got := links(a); len(got) != maxLinkHops+1 {
		t.Fatalf("a loop met %d links, want the bound %d", len(got), maxLinkHops+1)
	}
}
