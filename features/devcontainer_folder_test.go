package features

// slice-97's local feature folders: the independent folder digest and the
// edits that copy, link or replace a folder.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// devcontainerFolderDigest is the folder digest the approval binds, calculated
// here again from the files: every entry below the folder, each link an entry of
// its own with its target's text, as the canonical JSON array of
// {path,type,mode,sha256} and, for a link, target, with each path and target as hex of its bytes.
func devcontainerFolderDigest(root string) (string, error) {
	var entries []map[string]any
	var walk func(dir, prefix string, path []os.FileInfo) error
	walk = func(dir, prefix string, path []os.FileInfo) error {
		names, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, name := range names {
			full := filepath.Join(dir, name.Name())
			rel := prefix + name.Name()
			if linked, err := os.Lstat(full); err == nil && linked.Mode()&fs.ModeSymlink != 0 {
				// Slice-111, after review: a link is an entry of its own with its target's text, and
				// what it points to is never read.
				target, err := os.Readlink(full)
				if err != nil {
					return err
				}
				entries = append(entries, map[string]any{"path": rel, "type": "link", "mode": "0777", "sha256": nil, "target": target})
				continue
			}
			info, err := os.Stat(full)
			if err != nil {
				return err
			}
			mode := fmt.Sprintf("%04o", devcontainerMode(info.Mode()))
			switch {
			case info.IsDir():
				for _, seen := range path {
					if os.SameFile(seen, info) {
						return fmt.Errorf("loop at %s", full)
					}
				}
				entries = append(entries, map[string]any{"path": rel, "type": "dir", "mode": mode, "sha256": nil})
				if err := walk(full, rel+"/", append(path, info)); err != nil {
					return err
				}
			case info.Mode().IsRegular():
				data, err := os.ReadFile(full)
				if err != nil {
					return err
				}
				sum := sha256.Sum256(data)
				entries = append(entries, map[string]any{"path": rel, "type": "file", "mode": mode, "sha256": hex.EncodeToString(sum[:])})
			default:
				return fmt.Errorf("unsupported entry %s", full)
			}
		}
		return nil
	}
	top, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if err := walk(root, "", []os.FileInfo{top}); err != nil {
		return "", err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i]["path"].(string) < entries[j]["path"].(string) })
	if entries == nil {
		entries = []map[string]any{}
	}
	// A path and a link's target are bytes, held as hex of those bytes so none is lost to JSON.
	for _, entry := range entries {
		entry["path"] = hex.EncodeToString([]byte(entry["path"].(string)))
		if target, ok := entry["target"].(string); ok {
			entry["target"] = hex.EncodeToString([]byte(target))
		}
	}
	sum := sha256.Sum256(approvalJSON(entries))
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// devcontainerMode is a file's permission bits with the setuid, setgid and sticky
// bits, as the four octal digits the digest records.
func devcontainerMode(mode fs.FileMode) uint32 {
	bits := uint32(mode.Perm())
	if mode&fs.ModeSetuid != 0 {
		bits |= 0o4000
	}
	if mode&fs.ModeSetgid != 0 {
		bits |= 0o2000
	}
	if mode&fs.ModeSticky != 0 {
		bits |= 0o1000
	}
	return bits
}

// devcontainerLocalFolder makes the local feature folder rel in the checkout:
// exactly devcontainer-feature.json, an executable install.sh and a symbolic link
// lib.sh whose target is the absolute path of tools/feature-lib.sh.
func (w *world) devcontainerLocalFolder(rel string) error {
	d := w.doctor
	root, err := filepath.EvalSymlinks(d.checkout)
	if err != nil {
		return err
	}
	folder := filepath.Join(root, rel)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	lib := filepath.Join(root, "tools", "feature-lib.sh")
	if err := writeManifestFixture(lib, []byte(devcontainerFeatureLib), 0o600); err != nil {
		return err
	}
	for name, spec := range map[string]struct {
		data string
		mode os.FileMode
	}{
		"devcontainer-feature.json": {`{"id":"` + filepath.Base(rel) + `","version":"1.0.0"}`, 0o600},
		"install.sh":                {devcontainerInstallBody, 0o700},
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(spec.data), spec.mode); err != nil {
			return err
		}
		if err := os.Chmod(filepath.Join(folder, name), spec.mode); err != nil {
			return err
		}
	}
	if err := os.Symlink(lib, filepath.Join(folder, "lib.sh")); err != nil {
		return err
	}
	manifestPath, err := w.devcontainerManifestPath()
	if err != nil {
		return err
	}
	id, err := filepath.Rel(filepath.Join(root, filepath.Dir(manifestPath)), folder)
	if err != nil {
		return err
	}
	id = "./" + filepath.ToSlash(id)
	dc := w.dc()
	dc.folders = append(dc.folders, folder)
	dc.sets = append(dc.sets, devcontainerSet{id: id, kind: "file-path", path: folder})
	if err := w.devcontainerAddFeature(id); err != nil {
		return err
	}
	if err := w.devcontainerWrite(); err != nil {
		return err
	}
	// A row that already recorded the checkout records it again, with the folder the Given adds,
	// so "the checkout is unchanged" judges the run alone.
	if w.slice98World != nil && w.slice98World.before != nil {
		return w.slice98Snapshot()
	}
	return nil
}

// devcontainerFirstFolder is the folder the fixture's edits and defects act on.
func (w *world) devcontainerFirstFolder() (string, error) {
	dc := w.dc()
	if len(dc.folders) == 0 {
		return "", fmt.Errorf("no local feature folder was made")
	}
	return dc.folders[0], nil
}

// copyDir copies a folder's entries, links kept as links.
func devcontainerCopy(from, to string) error {
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		source, target := filepath.Join(from, entry.Name()), filepath.Join(to, entry.Name())
		info, err := os.Lstat(source)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(source)
			if err != nil {
				return err
			}
			if err := os.Symlink(link, target); err != nil {
				return err
			}
		case info.IsDir():
			if err := devcontainerCopy(source, target); err != nil {
				return err
			}
		default:
			data, err := os.ReadFile(source)
			if err != nil {
				return err
			}
			if err := os.WriteFile(target, data, info.Mode().Perm()); err != nil {
				return err
			}
		}
	}
	return nil
}

// devcontainerCopyDir is the scenario's third scratch folder, made when first needed.
func (w *world) devcontainerCopyDir() (string, error) {
	if w.featureCopyDir == "" {
		dir, err := os.MkdirTemp("", "itos-container-feature-copy-")
		if err != nil {
			return "", err
		}
		w.featureCopyDir = dir
	}
	return w.featureCopyDir, nil
}

// devcontainerReplaceWithLink replaces the folder with a symbolic link to a copy
// of it outside the checkout and returns the copy.
func (w *world) devcontainerReplaceWithLink() (string, error) {
	folder, err := w.devcontainerFirstFolder()
	if err != nil {
		return "", err
	}
	parent, err := w.devcontainerCopyDir()
	if err != nil {
		return "", err
	}
	copied := filepath.Join(parent, "feature")
	if err := devcontainerCopy(folder, copied); err != nil {
		return "", err
	}
	if err := os.RemoveAll(folder); err != nil {
		return "", err
	}
	return copied, os.Symlink(copied, folder)
}
