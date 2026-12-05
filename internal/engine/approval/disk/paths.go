package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/donvargax/itos-container/internal/engine/approval/domain"
)

// Paths resolves symbolic links among the existing components of an absolute
// path, once per input for the life of the value. Use a pointer, one per command.
// A component that does not exist yet is kept as written below the resolved
// prefix. A link that dangles, loops or names a file leaves the path as written.
// So does a path with a link at or below Worker, the checkout the hostile worker
// can write, a relative Worker taken from the working directory: the worker could retarget that link after the command resolved it,
// and a later command would resolve the path to another directory.
type Paths struct {
	Worker string
	mu     sync.Mutex
	seen   map[string]string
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
	if p.workerLinked(path) {
		resolved = path
	}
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

// workerLinked reports whether resolving path crosses a link the worker can
// write. Link locations are canonical, so the worker's own resolved path is the
// one they are compared with.
func (p *Paths) workerLinked(path string) bool {
	if p.Worker == "" {
		return false
	}
	worker, err := filepath.Abs(p.Worker)
	if err != nil {
		return true
	}
	worker = resolve(worker)
	for _, link := range links(path) {
		if domain.Exposed(link, worker) {
			return true
		}
	}
	return false
}

// maxLinkHops bounds a walk through links, as the kernel bounds a lookup.
const maxLinkHops = 255

// links lists the location of each symbolic link met while walking path, in the
// order met. Each location is below a directory already resolved. The walk stops
// at the first component that does not exist.
func links(path string) []string {
	var found []string
	pending := strings.Split(filepath.Clean(path), string(filepath.Separator))
	current := string(filepath.Separator)
	for len(pending) > 0 && len(found) <= maxLinkHops {
		name := pending[0]
		pending = pending[1:]
		switch name {
		case "", ".":
			continue
		case "..":
			current = filepath.Dir(current)
			continue
		}
		next := filepath.Join(current, name)
		info, err := os.Lstat(next)
		if err != nil {
			break
		}
		if info.Mode()&os.ModeSymlink == 0 {
			current = next
			continue
		}
		found = append(found, next)
		target, err := os.Readlink(next)
		if err != nil {
			break
		}
		if filepath.IsAbs(target) {
			current = string(filepath.Separator)
		}
		pending = append(strings.Split(target, string(filepath.Separator)), pending...)
	}
	return found
}
