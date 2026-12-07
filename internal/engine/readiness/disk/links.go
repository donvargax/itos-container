package disk

import (
	"io"
	"io/fs"
	"os"
	"reflect"
	"time"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

const (
	checkoutBatchSize = port.MetadataBatchSize
	checkoutEntries   = port.MetadataEntryLimit
	checkoutDepth     = port.MetadataDepthLimit
	checkoutScanTime  = port.MetadataBudget
)

// One budget spans the entire traversal, never one allowance per directory.
// Passing the entry, depth or time cap is recorded in caps and the scan goes on
// to the end, however large, deep or slow the tree is. Time is checked between
// synchronous filesystem calls; kernel calls are not preempted.
type fileScan struct {
	caps      port.ScanCaps
	remaining int
	deadline  time.Time
	now       func() time.Time
	readDir   func(*os.File, int) ([]os.DirEntry, error)
	lstat     func(*os.Root, string) (fs.FileInfo, error)
}

func newFileScan() *fileScan {
	start := time.Now()
	return &fileScan{remaining: checkoutEntries, deadline: start.Add(checkoutScanTime), now: time.Now, readDir: (*os.File).ReadDir, lstat: (*os.Root).Lstat}
}

// checkTime records the time cap when a deadline check finds the deadline
// reached. It never ends the scan: a long scan is an accepted limit, not a
// refusal (docs/decisions/0047-the-hard-link-checkout-scan-has-no-hard-ceiling.md).
// A cancellable budget would be a new guard, left to the person at lock-down.
func (s *fileScan) checkTime() {
	if !s.now().Before(s.deadline) {
		s.caps |= port.ScanTime
	}
}

// Inspect only metadata for files; read permissions and Git's ignore/tracking
// rules say nothing about shared writable inodes. Directory pins prevent a
// replaced intermediate pathname from redirecting traversal. Symlinks are not
// followed; existing root, Git and selected-file symlink rules still apply.
// The scan has no hard limit: it goes on until it ends. The caps it passed are
// returned whatever its outcome.
func independentFiles(root *os.Root) (port.Failure, port.ScanCaps) {
	s := newFileScan()
	failure := s.inspectFiles(root, 0, 0, (*os.Root).Open)
	return failure, s.caps
}

// Keep handle acquisition separate so adapter tests can exercise disappearing
// entries and failed handles deterministically, as the checkout pin tests do.
func (s *fileScan) inspectFiles(root *os.Root, depth int, scope port.LinkScope, open func(*os.Root, string) (*os.File, error)) port.Failure {
	s.checkTime()
	directory, err := open(root, ".")
	if err != nil {
		return port.CheckoutUnavailable
	}
	defer func() { _ = directory.Close() }()
	for {
		s.checkTime()
		entries, err := s.readDir(directory, checkoutBatchSize)
		if err != nil && err != io.EOF {
			return port.CheckoutUnavailable
		}
		for _, entry := range entries {
			s.checkTime()
			if s.remaining == 0 {
				s.caps |= port.ScanEntries
			} else {
				s.remaining--
			}
			info, err := s.lstat(root, entry.Name())
			if err != nil {
				return port.CheckoutUnavailable
			}
			if info.Mode().IsRegular() {
				if !scope.LinkCountExempt() {
					if failure := independentFile(info); failure != port.None {
						return failure
					}
				}
			} else if info.IsDir() {
				if failure := s.inspectDirectory(root, entry.Name(), info, depth+1, scope.Descend(entry.Name()), (*os.Root).OpenRoot); failure != port.None {
					return failure
				}
			}
		}
		s.checkTime()
		if err == io.EOF {
			return port.None
		}
	}
}

func (s *fileScan) inspectDirectory(parent *os.Root, name string, before fs.FileInfo, depth int, scope port.LinkScope, open func(*os.Root, string) (*os.Root, error)) port.Failure {
	if depth > checkoutDepth {
		s.caps |= port.ScanDepth
	}
	s.checkTime()
	child, err := open(parent, name)
	if err != nil {
		return port.CheckoutUnavailable
	}
	defer func() { _ = child.Close() }()
	after, err := child.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		return port.CheckoutChanged
	}
	return s.inspectFiles(child, depth, scope, (*os.Root).Open)
}

// Like checkout identity, native link metadata is observed without OS logic
// branches or build tags. Unsupported/missing observations are never safe.
func independentFile(info fs.FileInfo) port.Failure {
	stat := reflect.Indirect(reflect.ValueOf(info.Sys()))
	if !stat.IsValid() || stat.Kind() != reflect.Struct {
		return port.CheckoutUnavailable
	}
	links := stat.FieldByName("Nlink")
	if !links.IsValid() || !links.CanUint() {
		return port.CheckoutUnavailable
	}
	if links.Uint() != 1 {
		return port.CheckoutHardlink
	}
	return port.None
}
