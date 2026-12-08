package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Paths resolves symbolic links among the existing components of an absolute
// path, once per input for the life of the value. Use a pointer, one per command.
// A component that does not exist yet is kept as written below the resolved
// prefix. A link that dangles, loops or names a file leaves the path as written.
type Paths struct {
	mu   sync.Mutex
	seen map[string]string
}

func (p *Paths) Resolve(path string) string {
	if path == "" || !filepath.IsAbs(path) || hasParentReference(path) {
		return path
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if resolved, ok := p.seen[path]; ok {
		return resolved
	}
	if p.seen == nil {
		p.seen = map[string]string{}
	}
	resolved := resolve(path)
	p.seen[path] = resolved
	return resolved
}

// hasParentReference reports a ".." element, which a lexical clean would apply
// before a link above it is followed and so name another directory.
func hasParentReference(path string) bool {
	for _, element := range strings.Split(path, string(filepath.Separator)) {
		if element == ".." {
			return true
		}
	}
	return false
}

func resolve(path string) string {
	prefix, tail := filepath.Clean(path), ""
	for {
		_, err := os.Lstat(prefix)
		if err == nil {
			break
		}
		parent := filepath.Dir(prefix)
		if !errors.Is(err, os.ErrNotExist) || parent == prefix {
			return path
		}
		tail = filepath.Join(filepath.Base(prefix), tail)
		prefix = parent
	}
	target, err := filepath.EvalSymlinks(prefix)
	if err != nil {
		return path
	}
	if info, err := os.Stat(target); err != nil || !info.IsDir() {
		return path
	}
	return filepath.Join(target, tail)
}
