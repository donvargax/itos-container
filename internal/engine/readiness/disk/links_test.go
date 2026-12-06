package disk

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
)

func TestCheckoutIndependenceContract(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("unreadable directories require non-root")
	}
	porttest.CheckoutIndependenceContract(t, func() (port.Checkout, string, func(string)) {
		path := checkoutFixture(t)
		nested := filepath.Join(path, "nested")
		if err := os.Mkdir(nested, 0700); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(nested, "file")
		if err := os.WriteFile(file, []byte("read-only independent file"), 0444); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "alias")
		c := &Checkout{}
		t.Cleanup(c.Close)
		t.Cleanup(func() { _ = os.Chmod(nested, 0700) })
		return c, path, func(change string) {
			switch change {
			case "shared":
				if err := os.Link(file, outside); err != nil {
					t.Fatal(err)
				}
			case "unavailable":
				if err := os.Chmod(nested, 0000); err != nil {
					t.Fatal(err)
				}
			case "independent":
				if err := os.Chmod(nested, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(outside); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			default:
				t.Fatal(change)
			}
		}
	})
}

func TestObjectStoreLinkScope(t *testing.T) {
	for _, tc := range []struct {
		path   string
		exempt bool
	}{
		{".git/objects/file", true},
		{".git/objects/aa/object", true},
		{".git/objects/pack/pack.pack", true},
		{".git/objects/info/packs", true},
		{".git/objects/deep/nested/object", true},
		{".git/HEAD", false},
		{".git/config", false},
		{".git/hooks/pre-commit", false},
		{".git/refs/heads/main", false},
		{".git/modules/x/objects/aa/object", false},
		{"src/.git/objects/aa/object", false},
		{"objects/aa/object", false},
		{"vendor/objects/aa/object", false},
		{".git/objects.old/aa/object", false},
		{".Git/objects/aa/object", false},
		{".git/Objects/aa/object", false},
		{"node_modules/.pnpm/package/file", false},
		{"src/file", false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			path := checkoutFixture(t)
			file := filepath.Join(path, tc.path)
			if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(file); os.IsNotExist(err) {
				if err := os.WriteFile(file, []byte("shared object-store fixture"), 0444); err != nil {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			c := &Checkout{}
			t.Cleanup(c.Close)
			if failure := c.Pin(path); failure != port.None {
				t.Fatal(failure)
			}
			if _, failure := c.Inspect(); failure != port.None || !c.Unchanged() {
				t.Fatal("independent file refused", failure)
			}
			if err := os.Link(file, filepath.Join(t.TempDir(), "alias")); err != nil {
				t.Fatal(err)
			}
			want := port.CheckoutHardlink
			if tc.exempt {
				want = port.None
			}
			if _, failure := c.Inspect(); failure != want {
				t.Fatalf("shared file: got %v, want %v", failure, want)
			}
			if c.Unchanged() != tc.exempt {
				t.Fatal("recheck disagrees with object-store scope")
			}
		})
	}
}

func TestFileIndependenceNeedsNoContentReadOrSymlinkTraversal(t *testing.T) {
	path := checkoutFixture(t)
	unreadable := filepath.Join(path, "content")
	if err := os.WriteFile(unreadable, []byte("do not read"), 0000); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(outside, outside+"-alias"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(path, "symlink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(path, "directory-symlink")); err != nil {
		t.Fatal(err)
	}
	c := &Checkout{}
	if f := c.Pin(path); f != port.None {
		t.Fatal(f)
	}
	defer c.Close()
	if _, f := c.Inspect(); f != port.None || !c.Unchanged() {
		t.Fatal("read file contents or followed symlink", f)
	}
	if err := os.Link(unreadable, filepath.Join(t.TempDir(), "alias")); err != nil {
		t.Fatal(err)
	}
	if _, f := c.Inspect(); f != port.CheckoutHardlink || c.Unchanged() {
		t.Fatal("unreadable shared file admitted", f)
	}
}

func TestIndependenceWalkUsesPinnedTree(t *testing.T) {
	path := checkoutFixture(t)
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(path + ".old") })
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(path+".old", ".git", "HEAD")
	if err := os.Link(original, filepath.Join(t.TempDir(), "alias")); err != nil {
		t.Fatal(err)
	}
	if f := scanFailure(independentFiles(root)); f != port.CheckoutHardlink {
		t.Fatal("inspected replacement instead of pinned checkout", f)
	}
}

func TestIndependenceWalkRefusesMissingAndReplacedDirectories(t *testing.T) {
	path := checkoutFixture(t)
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := root.Lstat(".git")
	if err != nil {
		t.Fatal(err)
	}
	if f := newFileScan().inspectDirectory(root, "missing", before, 1, 0, (*os.Root).OpenRoot); f != port.CheckoutUnavailable {
		t.Fatal(f)
	}
	if err := os.Rename(filepath.Join(path, ".git"), filepath.Join(path, ".git-old")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(path, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if f := newFileScan().inspectDirectory(root, ".git", before, 1, 0, (*os.Root).OpenRoot); f != port.CheckoutChanged {
		t.Fatal(f)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	if f := scanFailure(independentFiles(root)); f != port.CheckoutUnavailable {
		t.Fatal(f)
	}
}

type linkInfo struct {
	fs.FileInfo
	stat any
}

func (i linkInfo) Sys() any { return i.stat }

func TestLinkObservationFailsClosed(t *testing.T) {
	for _, tc := range []struct {
		name string
		stat any
		want port.Failure
	}{
		{"missing", nil, port.CheckoutUnavailable},
		{"not a structure", uint64(1), port.CheckoutUnavailable},
		{"no count", &struct{ Dev uint64 }{1}, port.CheckoutUnavailable},
		{"wrong count type", &struct{ Nlink string }{"1"}, port.CheckoutUnavailable},
		{"one", &struct{ Nlink uint64 }{1}, port.None},
		{"two", &struct{ Nlink uint64 }{2}, port.CheckoutHardlink},
		{"zero", &struct{ Nlink uint64 }{0}, port.CheckoutHardlink},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := independentFile(linkInfo{stat: tc.stat}); got != tc.want {
				t.Fatal(got, tc.want)
			}
		})
	}
}

func TestIndependenceUnavailableObservations(t *testing.T) {
	path := checkoutFixture(t)
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if f := newFileScan().inspectFiles(root, 0, 0, func(r *os.Root, name string) (*os.File, error) {
		f, err := r.Open(name)
		if err == nil {
			err = f.Close()
		}
		return f, err
	}); f != port.CheckoutUnavailable {
		t.Fatal("failed directory enumeration admitted", f)
	}
	// Enumerate a name which has disappeared from the pinned tree. The actual
	// Lstat fails; no synthetic metadata substitutes for the filesystem.
	vanished := t.TempDir()
	mustWrite(t, filepath.Join(vanished, "vanished-entry"))
	if f := newFileScan().inspectFiles(root, 0, 0, func(*os.Root, string) (*os.File, error) { return os.Open(vanished) }); f != port.CheckoutUnavailable {
		t.Fatal("missing file admitted", f)
	}
	before, err := root.Lstat(".git")
	if err != nil {
		t.Fatal(err)
	}
	if f := newFileScan().inspectDirectory(root, ".git", before, 1, 0, func(r *os.Root, name string) (*os.Root, error) {
		child, err := r.OpenRoot(name)
		if err == nil {
			err = child.Close()
		}
		return child, err
	}); f != port.CheckoutChanged {
		t.Fatal("unobservable directory identity admitted", f)
	}
}

// scanFailure keeps these tests independent of how many values beyond the
// failure independentFiles returns.
func scanFailure(failure port.Failure, _ ...any) port.Failure { return failure }
