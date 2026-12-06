package port

// LinkScope follows directory entries from the pinned checkout root. Its zero
// value is the root; only exact descent through .git then objects exempts files.
// It changes no traversal, layout, symlink or budget checks.
type LinkScope uint8

const (
	linkRoot LinkScope = iota
	linkGit
	linkObjects
	linkOther
)

// Descend returns the scope inside one directory, without inspecting a path or
// following a symlink. Once outside the root's object store, descent stays there.
func (s LinkScope) Descend(name string) LinkScope {
	if s == linkRoot && name == ".git" {
		return linkGit
	}
	if s == linkGit && name == "objects" || s == linkObjects {
		return linkObjects
	}
	return linkOther
}

// LinkCountExempt applies only to regular files in this directory scope.
func (s LinkScope) LinkCountExempt() bool { return s == linkObjects }
