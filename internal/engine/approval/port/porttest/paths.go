package porttest

// Paths maps written paths to resolved ones and returns any other input
// unchanged. It does no I/O and, like the adapter, answers a path the same way
// each time it is asked.
type Paths struct{ Resolved map[string]string }

func (p *Paths) Resolve(path string) string {
	if resolved, ok := p.Resolved[path]; ok {
		return resolved
	}
	return path
}
