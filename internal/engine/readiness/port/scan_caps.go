package port

import (
	"fmt"
	"strings"
)

// ScanCapRule names the warning for a link scan that passed a cap.
const ScanCapRule = "checkout.scan-cap"

// ScanCaps is the set of caps a hard-link scan passed. Passing a cap never
// stops the scan: it goes on to the end and only the caps it passed are kept.
type ScanCaps uint8

const (
	ScanEntries ScanCaps = 1 << iota
	ScanDepth
	ScanTime
)

// ScanCapReporter is implemented by a Checkout that reports the caps passed by
// every full link scan since its last Pin. Pin clears the record to none; Close
// does not. A Checkout without it reports none.
type ScanCapReporter interface{ ScanCaps() ScanCaps }

// ScanLimitReporter is implemented by a Checkout whose scans have hard ceilings.
// ScanLimited reports whether its latest full scan stopped at one. A recheck that
// failed that way found the tree too large to confirm, not a changed checkout.
type ScanLimitReporter interface{ ScanLimited() bool }

// ScanCapWarningLine is the one warning for a non-empty record, or an empty
// string for none. Caps appear in the order entries, depth, time.
func ScanCapWarningLine(root string, caps ScanCaps) string {
	var passed []string
	if caps&ScanEntries != 0 {
		passed = append(passed, fmt.Sprintf("the %d-entry cap", MetadataEntryLimit))
	}
	if caps&ScanDepth != 0 {
		passed = append(passed, fmt.Sprintf("the depth-%d cap", MetadataDepthLimit))
	}
	if caps&ScanTime != 0 {
		passed = append(passed, fmt.Sprintf("the %d-second cap", int(MetadataBudget.Seconds())))
	}
	if len(passed) == 0 {
		return ""
	}
	return fmt.Sprintf("warning %s %q: the hard-link scan passed %s and went on to the end", ScanCapRule, root, strings.Join(passed, ", "))
}

// MergeScanCaps adds the caps another inspection of the same checkout passed.
func (r *Result) MergeScanCaps(other Result) {
	r.ScanCaps |= other.ScanCaps
	if r.ScanRoot == "" {
		r.ScanRoot = other.ScanRoot
	}
}

// ScanCapWarning is the Result's warning line, or an empty string for none.
func (r Result) ScanCapWarning() string { return ScanCapWarningLine(r.ScanRoot, r.ScanCaps) }
