package features

// slice-97's edits between the two devcontainer inspections: the report, a
// local feature folder or the lock file.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// devcontainerChange applies one edit between the two inspections, to the report,
// the folder or the lock file.
func (w *world) devcontainerChange(change string) error {
	if err := w.devcontainerApply(change); err != nil {
		return err
	}
	return w.devcontainerWrite()
}

func (w *world) devcontainerApply(change string) error {
	dc := w.dc()
	folder := func() (string, error) { return w.devcontainerFirstFolder() }
	switch change {
	case "merge privileged true":
		dc.merged["privileged"] = true
	case "merge capAdd with SYS_ADMIN":
		dc.merged["capAdd"] = []any{"SYS_ADMIN"}
	case "merge a bind mount of the host home directory":
		dc.merged["mounts"] = []any{map[string]any{"type": "bind", "source": w.doctor.env["HOME"], "target": "/host-home"}}
	case "merge securityOpt seccomp=unconfined":
		dc.merged["securityOpt"] = []any{"seccomp=unconfined"}
	case "reorder the CLI output's keys and add whitespace":
		var object map[string]any
		decoder := json.NewDecoder(strings.NewReader(w.devcontainerStdout()))
		decoder.UseNumber()
		if err := decoder.Decode(&object); err != nil {
			return err
		}
		// Go sorts map keys; this writes them in the opposite order, indented.
		keys := make([]string, 0, len(object))
		for key := range object {
			keys = append(keys, key)
		}
		sort.Sort(sort.Reverse(sort.StringSlice(keys)))
		var text strings.Builder
		text.WriteString("{\n")
		for i, key := range keys {
			value, _ := json.MarshalIndent(object[key], "    ", "    ")
			_, _ = fmt.Fprintf(&text, "  %q:   %s", key, value)
			if i < len(keys)-1 {
				text.WriteString(",")
			}
			text.WriteString("\n")
		}
		text.WriteString("}\n")
		raw := text.String()
		dc.raw = &raw
	case "resolve the OCI feature to another manifest digest":
		for i := range dc.sets {
			if dc.sets[i].kind == "oci" {
				dc.sets[i].digest = "sha256:" + strings.Repeat("4", 64)
			}
		}
	case "change the OCI feature reference to node:2":
		for i := range dc.sets {
			if dc.sets[i].kind == "oci" {
				dc.sets[i].id = strings.TrimSuffix(dc.sets[i].id, ":1") + ":2"
				return w.devcontainerAddFeature(dc.sets[i].id)
			}
		}
	case "change one byte of the lock file":
		path, err := w.devcontainerLockPath()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		data[len(data)/2] ^= 1
		return os.WriteFile(path, data, 0o600)
	case "remove the lock file":
		path, err := w.devcontainerLockPath()
		if err != nil {
			return err
		}
		return os.Remove(path)
	case "append one line to install.sh":
		dir, err := folder()
		if err != nil {
			return err
		}
		file, err := os.OpenFile(filepath.Join(dir, "install.sh"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		_, err = io.WriteString(file, "echo changed\n")
		return err
	case "add an empty file beside install.sh":
		dir, err := folder()
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "empty"), nil, 0o600)
	case "remove execute permission from install.sh":
		dir, err := folder()
		if err != nil {
			return err
		}
		return os.Chmod(filepath.Join(dir, "install.sh"), 0o600)
	case "rename install.sh to setup.sh":
		dir, err := folder()
		if err != nil {
			return err
		}
		return os.Rename(filepath.Join(dir, "install.sh"), filepath.Join(dir, "setup.sh"))
	case "rewrite the bytes of the checkout file the folder's link points to":
		// Same length and mode; the link and the folder are untouched.
		lib := filepath.Join(w.doctor.checkout, "tools", "feature-lib.sh")
		info, err := os.Stat(lib)
		if err != nil {
			return err
		}
		data := []byte(strings.Replace(devcontainerFeatureLib, "fixed", "other", 1))
		if len(data) != int(info.Size()) {
			return fmt.Errorf("the replacement is not the same length")
		}
		return os.WriteFile(lib, data, info.Mode().Perm())
	case "replace the folder with a link to a copy holding an edited install.sh":
		copied, err := w.devcontainerReplaceWithLink()
		if err != nil {
			return err
		}
		file, err := os.OpenFile(filepath.Join(copied, "install.sh"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		_, err = io.WriteString(file, "echo edited\n")
		return err
	default:
		return fmt.Errorf("unknown devcontainer change %q", change)
	}
	return nil
}

// devcontainerRecordFolders notes each local folder's digest as of now, for the
// step that compares the first inspection with the folder's files.
func (w *world) devcontainerRecordFolders() error {
	dc := w.dc()
	dc.firstDigests = map[string]string{}
	for _, folder := range dc.folders {
		resolved, err := filepath.EvalSymlinks(folder)
		if err != nil {
			return err
		}
		digest, err := devcontainerFolderDigest(resolved, dc.links)
		if err != nil {
			return err
		}
		dc.firstDigests[folder] = digest
	}
	return nil
}
