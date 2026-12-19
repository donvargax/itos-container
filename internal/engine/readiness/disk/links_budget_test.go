package disk

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func scanRoot(t *testing.T, path string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}

func TestCheckoutScanCountsAllEntriesAcrossDirectoriesAndBatches(t *testing.T) {
	path := t.TempDir()
	// 3 directory entries, 3 dangling symlinks and 390 regular files. Each
	// directory needs multiple reads, and none may reset the total allowance.
	for i := 0; i < 3; i++ {
		dir := filepath.Join(path, strconv.Itoa(i))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 130; j++ {
			mustWrite(t, filepath.Join(dir, strconv.Itoa(j)))
		}
		if err := os.Symlink("missing", filepath.Join(dir, "link")); err != nil {
			t.Fatal(err)
		}
	}
	root := scanRoot(t, path)
	for _, tc := range []struct {
		entries   int
		want      port.ScanCaps
		remaining int
	}{{395, port.ScanEntries, 0}, {396, 0, 0}, {397, 0, 1}} {
		s := newFileScan()
		// Entry accounting is independent of the host's Nlink representation.
		// Preserve real enumeration and directory identity while supplying the
		// regular-file metadata this traversal fixture promises on every host.
		s.lstat = func(root *os.Root, name string) (fs.FileInfo, error) {
			info, err := root.Lstat(name)
			if err == nil && info.Mode().IsRegular() {
				return countedFile{info}, nil
			}
			return info, err
		}
		s.remaining = tc.entries
		reads := 0
		s.readDir = func(f *os.File, n int) ([]os.DirEntry, error) {
			reads++
			if n <= 0 || n > 128 {
				t.Fatalf("unbounded directory read: %d", n)
			}
			return f.ReadDir(n)
		}
		if got := s.inspectFiles(root, 0, 0, (*os.Root).Open); got != port.None {
			t.Fatalf("%d entries: got %v, want a complete scan", tc.entries, got)
		}
		if s.caps != tc.want || reads < 4 || s.remaining != tc.remaining {
			t.Fatalf("%d entries: caps=%v reads=%d remaining=%d", tc.entries, s.caps, reads, s.remaining)
		}
	}
}

type countedFile struct{ fs.FileInfo }

func (countedFile) Sys() any { return struct{ Nlink uint64 }{1} }

func TestCheckoutScanDepthBoundaryAndFreshRechecks(t *testing.T) {
	path := checkoutFixture(t)
	dir := path
	for i := 0; i < 64; i++ {
		dir = filepath.Join(dir, "d")
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	c := &Checkout{}
	t.Cleanup(c.Close)
	if got := c.Pin(path); got != port.None {
		t.Fatal(got)
	}
	if _, got := c.Inspect(); got != port.None || !c.Unchanged() || !c.Unchanged() || c.ScanCaps() != 0 {
		t.Fatal("depth 64 refused, passed a cap or recheck reused exhausted budget", got, c.ScanCaps())
	}
	if err := os.Mkdir(filepath.Join(dir, "over"), 0700); err != nil {
		t.Fatal(err)
	}
	if !c.Unchanged() || c.ScanCaps() != port.ScanDepth {
		t.Fatal("depth 65 refused by the recheck or not reported", c.ScanCaps())
	}
	if c.Pin(path); c.ScanCaps() != 0 {
		t.Fatal("a second pin kept the record", c.ScanCaps())
	}
	if _, got := c.Inspect(); got != port.None || c.ScanCaps() != port.ScanDepth {
		t.Fatal("depth 65 refused or not reported by inspection", got, c.ScanCaps())
	}
	c.Close()
	if c.ScanCaps() != port.ScanDepth {
		t.Fatal("close cleared the record")
	}
	if got := c.Pin(filepath.Join(path, "missing")); got == port.None || c.ScanCaps() != 0 {
		t.Fatal("a failed pin kept the record", got, c.ScanCaps())
	}
}

func TestCheckoutScanDeadline(t *testing.T) {
	root := scanRoot(t, t.TempDir())
	for _, offset := range []time.Duration{-time.Nanosecond, 0, time.Nanosecond} {
		s := newFileScan()
		s.now = func() time.Time { return s.deadline.Add(offset) }
		want := port.ScanTime
		if offset < 0 {
			want = 0
		}
		if got := s.inspectFiles(root, 0, 0, (*os.Root).Open); got != port.None || s.caps != want {
			t.Fatalf("deadline offset %s: got %v caps %v, want caps %v", offset, got, s.caps, want)
		}
	}
}

func TestCheckoutScanTimeSpentInFilesystemCalls(t *testing.T) {
	for _, stage := range []string{"open", "read empty", "read entry", "child open"} {
		t.Run(stage, func(t *testing.T) {
			path := t.TempDir()
			if stage == "read entry" {
				mustWrite(t, filepath.Join(path, "file"))
			}
			root := scanRoot(t, path)
			s := newFileScan()
			now := s.deadline.Add(-time.Nanosecond)
			s.now = func() time.Time { return now }
			open := (*os.Root).Open
			if stage == "open" {
				open = func(r *os.Root, name string) (*os.File, error) {
					file, err := r.Open(name)
					now = s.deadline
					return file, err
				}
			}
			s.readDir = func(f *os.File, n int) ([]os.DirEntry, error) {
				entries, err := f.ReadDir(n)
				now = s.deadline
				return entries, err
			}
			var got port.Failure
			if stage == "child open" {
				before, err := root.Stat(".")
				if err != nil {
					t.Fatal(err)
				}
				got = s.inspectDirectory(root, ".", before, 1, 0, func(r *os.Root, name string) (*os.Root, error) {
					child, err := r.OpenRoot(name)
					now = s.deadline
					return child, err
				})
			} else {
				got = s.inspectFiles(root, 0, 0, open)
			}
			if got != port.None || s.caps != port.ScanTime {
				t.Fatal("slow scan refused or not reported", got, s.caps)
			}
		})
	}
}

func TestCheckoutScanSharesDeadlineWithChildren(t *testing.T) {
	path := t.TempDir()
	if err := os.Mkdir(filepath.Join(path, "child"), 0700); err != nil {
		t.Fatal(err)
	}
	root := scanRoot(t, path)
	s := newFileScan()
	now := s.deadline.Add(-time.Nanosecond)
	s.now = func() time.Time { return now }
	s.readDir = func(f *os.File, n int) ([]os.DirEntry, error) {
		entries, err := f.ReadDir(n)
		// The child's empty directory read exhausts the parent's deadline too.
		if err == io.EOF {
			now = s.deadline
		}
		return entries, err
	}
	if got := s.inspectFiles(root, 0, 0, (*os.Root).Open); got != port.None || s.caps != port.ScanTime {
		t.Fatal("child reset the deadline", got, s.caps)
	}
}

// deepChain makes n nested directories below path and returns the deepest.
func deepChain(t *testing.T, path string, n int) string {
	t.Helper()
	for i := 0; i < n; i++ {
		path = filepath.Join(path, "d")
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestCheckoutScanGoesOnPastEachCap(t *testing.T) {
	passed := map[string]func(*fileScan){
		"entries": func(s *fileScan) { s.remaining = 0 },
		"time":    func(s *fileScan) { s.now = func() time.Time { return s.deadline } },
		"depth":   func(*fileScan) {},
	}
	want := map[string]port.ScanCaps{"entries": port.ScanEntries, "time": port.ScanTime, "depth": port.ScanDepth}
	for name, setup := range passed {
		t.Run(name+" hard link", func(t *testing.T) {
			path := t.TempDir()
			dir := path
			if name == "depth" {
				dir = deepChain(t, path, 65)
			}
			file := filepath.Join(dir, "file")
			mustWrite(t, file)
			if err := os.Link(file, filepath.Join(t.TempDir(), "alias")); err != nil {
				t.Fatal(err)
			}
			s := newFileScan()
			setup(s)
			if got := s.inspectFiles(scanRoot(t, path), 0, 0, (*os.Root).Open); got != port.CheckoutHardlink || s.caps != want[name] {
				t.Fatal("scan stopped at the cap", got, s.caps)
			}
		})
		t.Run(name+" unreadable directory", func(t *testing.T) {
			if os.Geteuid() == 0 {
				t.Skip("root reads every directory")
			}
			path := t.TempDir()
			dir := path
			if name == "depth" {
				dir = deepChain(t, path, 65)
			}
			closed := filepath.Join(dir, "closed")
			if err := os.Mkdir(closed, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(closed, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(closed, 0700) })
			s := newFileScan()
			setup(s)
			if got := s.inspectFiles(scanRoot(t, path), 0, 0, (*os.Root).Open); got != port.CheckoutUnavailable || s.caps != want[name] {
				t.Fatal("scan stopped at the cap", got, s.caps)
			}
		})
	}
}

func TestCheckoutScanHardCeilingsRefuse(t *testing.T) {
	t.Run("time", func(t *testing.T) {
		s := newFileScan()
		s.now = func() time.Time { return s.hard }
		if got := s.inspectFiles(scanRoot(t, t.TempDir()), 0, 0, (*os.Root).Open); got != port.CheckoutUnavailable {
			t.Fatal("scan past the hard time ceiling was not refused", got)
		}
		s = newFileScan()
		s.now = func() time.Time { return s.hard.Add(-time.Nanosecond) }
		if got := s.inspectFiles(scanRoot(t, t.TempDir()), 0, 0, (*os.Root).Open); got != port.None || s.caps != port.ScanTime {
			t.Fatal("scan just inside the hard time ceiling was refused", got, s.caps)
		}
	})
	t.Run("entries", func(t *testing.T) {
		path := t.TempDir()
		mustWrite(t, filepath.Join(path, "a"))
		mustWrite(t, filepath.Join(path, "b"))
		for _, tc := range []struct {
			scanned int
			want    port.Failure
		}{{checkoutHardEntries - 2, port.None}, {checkoutHardEntries - 1, port.CheckoutUnavailable}} {
			s := newFileScan()
			s.scanned = tc.scanned
			s.lstat = func(root *os.Root, name string) (fs.FileInfo, error) {
				info, err := root.Lstat(name)
				return countedFile{info}, err
			}
			if got := s.inspectFiles(scanRoot(t, path), 0, 0, (*os.Root).Open); got != tc.want {
				t.Fatalf("scanned %d: got %v, want %v", tc.scanned, got, tc.want)
			}
		}
	})
	t.Run("depth", func(t *testing.T) {
		for _, tc := range []struct {
			depth int
			want  port.Failure
		}{{checkoutHardDepth, port.None}, {checkoutHardDepth + 1, port.CheckoutUnavailable}} {
			path := t.TempDir()
			if err := os.Mkdir(filepath.Join(path, "d"), 0700); err != nil {
				t.Fatal(err)
			}
			root := scanRoot(t, path)
			before, err := root.Lstat("d")
			if err != nil {
				t.Fatal(err)
			}
			if got := newFileScan().inspectDirectory(root, "d", before, tc.depth, 0, (*os.Root).OpenRoot); got != tc.want {
				t.Fatalf("depth %d: got %v, want %v", tc.depth, got, tc.want)
			}
		}
	})
}

func TestCheckoutScanReportsWhetherAHardCeilingStoppedIt(t *testing.T) {
	path := t.TempDir()
	mustWrite(t, filepath.Join(path, "file"))
	root := scanRoot(t, path)
	for _, tc := range []struct {
		name  string
		setup func(*fileScan)
		want  bool
	}{
		{"none", func(*fileScan) {}, false},
		{"soft time cap", func(s *fileScan) { s.now = func() time.Time { return s.deadline } }, false},
		{"hard time", func(s *fileScan) { s.now = func() time.Time { return s.hard } }, true},
		{"hard entries", func(s *fileScan) { s.scanned = checkoutHardEntries }, true},
	} {
		s := newFileScan()
		s.lstat = func(root *os.Root, name string) (fs.FileInfo, error) {
			info, err := root.Lstat(name)
			return countedFile{info}, err
		}
		tc.setup(s)
		got := s.inspectFiles(root, 0, 0, (*os.Root).Open)
		if s.limited != tc.want || (got == port.CheckoutUnavailable) != tc.want {
			t.Errorf("%s: failure %v limited %t, want limited %t", tc.name, got, s.limited, tc.want)
		}
	}
	s := newFileScan()
	before, err := root.Stat(".")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.inspectDirectory(root, ".", before, checkoutHardDepth+1, 0, (*os.Root).OpenRoot); got != port.CheckoutUnavailable || !s.limited {
		t.Errorf("hard depth: failure %v limited %t", got, s.limited)
	}
}
