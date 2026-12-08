package port

// Paths resolves the symbolic links above a protected state tree. Resolve never
// fails: it returns its input unchanged when that is empty, relative or cannot be
// resolved, so the pinned traversal refuses the written path as it always did.
type Paths interface{ Resolve(path string) string }
