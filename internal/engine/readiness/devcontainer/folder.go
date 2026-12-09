package devcontainer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The bounds of one local feature folder. Passing one refuses: a partial digest
// would leave a hole in what the approval covers.
const (
	maxEntries = 10000
	maxDepth   = 32
	maxBytes   = 64 << 20
)

// entry is one thing below the folder. Its fields are declared in the order the
// canonical encoding sorts them.
type entry struct {
	Mode   string  `json:"mode"`
	Path   string  `json:"path"`
	SHA256 *string `json:"sha256"`
	Type   string  `json:"type"`
}

type walker struct {
	entries []entry
	bytes   int64
}

// folder resolves the CLI's path, then digests every entry below it, following
// every link as a copy would, so a link to a checkout file the workload can edit
// is covered by that file's content. It reports the folder with its links
// resolved and the digest of the canonical JSON array of entries.
func folder(path string) (resolved, digest string, ok bool) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", false
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", "", false
	}
	w := &walker{}
	if err := w.directory(resolved, "", info, []os.FileInfo{info}); err != nil {
		return "", "", false
	}
	// The walk is depth first; the digest is over the entries in path byte order.
	slices.SortFunc(w.entries, func(a, b entry) int { return strings.Compare(a.Path, b.Path) })
	entries := w.entries
	if entries == nil {
		entries = []entry{}
	}
	data, _ := json.Marshal(entries) // entries hold only strings, which always encode
	sum := sha256.Sum256(data)
	return resolved, "sha256:" + hex.EncodeToString(sum[:]), true
}

func (w *walker) directory(path, prefix string, info os.FileInfo, onPath []os.FileInfo) error {
	dir, err := os.Open(path) // #nosec G304 -- a feature folder the CLI named, read-only.
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	if opened, err := dir.Stat(); err != nil || !os.SameFile(info, opened) {
		return fmt.Errorf("%s changed while it was read", path)
	}
	names, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	slices.SortFunc(names, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	for _, name := range names {
		full, relative := filepath.Join(path, name.Name()), prefix+name.Name()
		if strings.Count(relative, "/")+1 > maxDepth || len(w.entries) >= maxEntries {
			return fmt.Errorf("%s passes a bound", full)
		}
		target, err := os.Stat(full)
		if err != nil {
			return err
		}
		switch {
		case target.IsDir():
			for _, seen := range onPath {
				if os.SameFile(seen, target) {
					return fmt.Errorf("%s loops", full)
				}
			}
			w.entries = append(w.entries, entry{Mode: mode(target), Path: relative, Type: "dir"})
			if err := w.directory(full, relative+"/", target, append(onPath, target)); err != nil {
				return err
			}
		case target.Mode().IsRegular():
			sum, err := w.file(full, target)
			if err != nil {
				return err
			}
			w.entries = append(w.entries, entry{Mode: mode(target), Path: relative, SHA256: &sum, Type: "file"})
		default:
			return fmt.Errorf("%s is not a file or folder", full)
		}
	}
	return nil
}

// file is checked by stat, opened without blocking and checked again by fstat.
func (w *walker) file(path string, info os.FileInfo) (string, error) {
	if info.Size() > maxBytes-w.bytes {
		return "", fmt.Errorf("%s passes a bound", path)
	}
	file, err := os.OpenFile(path, os.O_RDONLY|nonblock, 0) // #nosec G304 -- a feature file the CLI named, read-only.
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() {
		return "", fmt.Errorf("%s changed while it was read", path)
	}
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(file, maxBytes-w.bytes+1))
	if err != nil {
		return "", err
	}
	if w.bytes += n; w.bytes > maxBytes {
		return "", fmt.Errorf("%s passes a bound", path)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// mode is the followed target's permission bits, with setuid, setgid and sticky,
// as four octal digits.
func mode(info os.FileInfo) string {
	bits := uint32(info.Mode().Perm())
	if info.Mode()&fs.ModeSetuid != 0 {
		bits |= 0o4000
	}
	if info.Mode()&fs.ModeSetgid != 0 {
		bits |= 0o2000
	}
	if info.Mode()&fs.ModeSticky != 0 {
		bits |= 0o1000
	}
	return fmt.Sprintf("%04o", bits)
}

// FolderDigest is the digest the approval holds for a local feature folder, for a caller that
// checks a copy of one against it (the run's kept copy): the same walk, the same bounds.
func FolderDigest(path string) (resolved, digest string, ok bool) { return folder(path) }
