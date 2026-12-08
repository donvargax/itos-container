package port

import "strings"

// PathChange names what a catalog identity mismatch needs the person to know:
// the directory whose identity differs from the one the catalog recorded, the
// entry to move aside, and, for an enrolled location, the location it records.
// Location is empty when the repair entry is the fixed state tree.
type PathChange struct{ Changed, Repair, Location string }

const pathChangeSeparator = "\x00"

// PathFailure is state.path carrying its PathChange through every layer that
// passes a Failure along. Paths never hold a NUL byte, so the encoding is
// unambiguous. Compare failures through Rule.
func PathFailure(c PathChange) Failure {
	return Failure(strings.Join([]string{"state.path", c.Changed, c.Repair, c.Location}, pathChangeSeparator))
}

// Rule is the failure without any detail it carries.
func (f Failure) Rule() Failure {
	rule, _, _ := strings.Cut(string(f), pathChangeSeparator)
	return Failure(rule)
}

// PathChange returns the detail of a state.path failure from PathFailure.
func (f Failure) PathChange() (PathChange, bool) {
	parts := strings.Split(string(f), pathChangeSeparator)
	if len(parts) != 4 || parts[0] != "state.path" || parts[1] == "" || parts[2] == "" {
		return PathChange{}, false
	}
	return PathChange{Changed: parts[1], Repair: parts[2], Location: parts[3]}, true
}
