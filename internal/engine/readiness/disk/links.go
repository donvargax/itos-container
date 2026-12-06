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

	// The soft caps above only warn. These ceilings are the scan's hard stop, so
	// a hostile or filesystem-sized tree cannot hold the controller for ever; a
	// scan that reaches one is refused as unavailable, never accepted partial.
	checkoutHardEntries = 10 * checkoutEntries
	checkoutHardDepth   = 4 * checkoutDepth
	checkoutHardTime    = 6 * checkoutScanTime
)

// One budget spans the entire traversal, never one allowance per directory.
// Passing the entry, depth or time cap is recorded in caps and the scan goes on
// until a hard ceiling refuses it or it ends. Time is checked between
// synchronous filesystem calls; kernel calls are not preempted.
type fileScan struct {
	caps      port.ScanCaps
	remaining int
	scanned   int
	limited   bool
	deadline  time.Time
	hard      time.Time
	now       func() time.Time
	readDir   func(*os.File, int) ([]os.DirEntry, error)
	lstat     func(*os.Root, string) (fs.FileInfo, error)
}

func newFileScan() *fileScan {
	start := time.Now()
	return &fileScan{remaining: checkoutEntries, deadline: start.Add(checkoutScanTime), hard: start.Add(checkoutHardTime), now: time.Now, readDir: (*os.File).ReadDir, lstat: (*os.Root).Lstat}
}

// late records the time cap when a deadline check finds the deadline reached
// and reports whether the hard time ceiling is reached too.
func (s *fileScan) late() bool {
	now := s.now()
	if !now.Before(s.deadline) {
		s.caps |= port.ScanTime
	}
	if !now.Before(s.hard) {
		s.limited = true
	}
	return s.limited
}

// Inspect only metadata for files; read permissions and Git's ignore/tracking
// rules say nothing about shared writable inodes. Directory pins prevent a
// replaced intermediate pathname from redirecting traversal. Symlinks are not
// followed; existing root, Git and selected-file symlink rules still apply.
// The caps the scan passed are returned whatever its outcome, and whether it
// stopped at a hard ceiling rather than on what the tree holds.
func independentFiles(root *os.Root) (port.Failure, port.ScanCaps, bool) {
	s := newFileScan()
	failure := s.inspectFiles(root, 0, 0, (*os.Root).Open)
	return failure, s.caps, s.limited
}

// Keep handle acquisition separate so adapter tests can exercise disappearing
// entries and failed handles deterministically, as the checkout pin tests do.
func (s *fileScan) inspectFiles(root *os.Root, depth int, scope port.LinkScope, open func(*os.Root, string) (*os.File, error)) port.Failure {
	if s.late() {
		return port.CheckoutUnavailable
	}
	directory, err := open(root, ".")
	if err != nil {
		return port.CheckoutUnavailable
	}
	defer func() { _ = directory.Close() }()
	for {
		if s.late() {
			return port.CheckoutUnavailable
		}
		entries, err := s.readDir(directory, checkoutBatchSize)
		if err != nil && err != io.EOF {
			return port.CheckoutUnavailable
		}
		for _, entry := range entries {
			s.scanned++
			if s.scanned > checkoutHardEntries {
				s.limited = true
			}
			if s.late() {
				return port.CheckoutUnavailable
			}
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
		if s.late() {
			return port.CheckoutUnavailable
		}
		if err == io.EOF {
			return port.None
		}
	}
}

func (s *fileScan) inspectDirectory(parent *os.Root, name string, before fs.FileInfo, depth int, scope port.LinkScope, open func(*os.Root, string) (*os.Root, error)) port.Failure {
	if depth > checkoutDepth {
		s.caps |= port.ScanDepth
	}
	if depth > checkoutHardDepth {
		s.limited = true
	}
	if s.late() {
		return port.CheckoutUnavailable
	}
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
