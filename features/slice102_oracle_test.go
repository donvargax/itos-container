package features

// slice-102's fixture (continued from slice102_steps_test.go): what the fake CLI reports for each clone,
// and the oracle's location-free settings.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// slice102Report is the merged configuration and the feature sets the fake answers a read of root with.
func (w *world) slice102Report(root string) (map[string]any, []devcontainerSet, error) {
	s, dc := w.slice102(), w.dc()
	merged := map[string]any{}
	base, err := slice102Decode(string(approvalJSON(dc.merged)))
	if err != nil {
		return nil, nil, err
	}
	for member, value := range base.(map[string]any) {
		merged[member] = value
	}
	for _, template := range s.templates {
		value, err := slice102Decode(w.slice102Expanded(template.value, root))
		if err != nil {
			return nil, nil, err
		}
		merged[template.member] = value
	}
	for member, value := range s.extra[root] {
		merged[member] = value
	}
	sets := slices.Clone(dc.sets)
	if rel := s.features[root]; rel != "" {
		folder, err := filepath.EvalSymlinks(filepath.Join(root, rel))
		if err != nil {
			return nil, nil, err
		}
		sets = append(sets, devcontainerSet{id: "./" + filepath.Base(rel), kind: "file-path", path: folder})
	}
	return merged, sets, nil
}

// slice102Swap makes root's report the fake's, until the returned function puts the shared one back.
func (w *world) slice102Swap(root string) func() {
	dc := w.dc()
	merged, sets := dc.merged, dc.sets
	if report, own, err := w.slice102Report(root); err == nil {
		dc.merged, dc.sets = report, own
	}
	return func() { dc.merged, dc.sets = merged, sets }
}

// slice102Stdouts is what the fake prints for a read of each clone.
func (w *world) slice102Stdouts() map[string]string {
	s := w.slice102World
	if s == nil {
		return nil
	}
	out := map[string]string{}
	for _, root := range s.roots() {
		restore := w.slice102Swap(root)
		out[root] = w.devcontainerStdout()
		restore()
	}
	return out
}

func slice102PathChar(c byte) bool {
	return c == '.' || c == '_' || c == '-' || c == '/' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// slice102Replace puts token where path stands as a whole path: not after a path character, and not
// followed by one other than "/".
func slice102Replace(text, path, token string) string {
	var out strings.Builder
	for {
		at := strings.Index(text, path)
		if at < 0 {
			out.WriteString(text)
			return out.String()
		}
		end := at + len(path)
		if (at == 0 || !slice102PathChar(text[at-1])) && (end == len(text) || text[end] == '/' || !slice102PathChar(text[end])) {
			out.WriteString(text[:at])
			out.WriteString(token)
			text = text[end:]
			continue
		}
		out.WriteString(text[:at+1])
		text = text[at+1:]
	}
}

func slice102Normalize(value any, root, workspace string) any {
	switch v := value.(type) {
	case string:
		return slice102Replace(slice102Replace(v, root, slice102RootToken), workspace, slice102WorkspaceToken)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = slice102Normalize(item, root, workspace)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, item := range v {
			out[key] = slice102Normalize(item, root, workspace)
		}
		return out
	}
	return value
}

// slice102Settings turns the oracle's schema 1 candidate for the checkout that is run into the
// location-free schema 2: no checkout member, no configFilePath, the checkout root and the container
// workspace folder as tokens, and a local feature by its path relative to the checkout root.
func (w *world) slice102Settings() error {
	a, d := w.approval, w.doctor
	root, err := filepath.EvalSymlinks(d.checkout)
	if err != nil {
		return err
	}
	a.settings["schema"] = 2
	delete(a.settings, "checkout")
	workspace, _ := a.settings["manifest"].(map[string]any)["workspaceFolder"].(string)
	member := a.settings["devcontainer"].(map[string]any)
	configuration := slice102Normalize(member["configuration"], root, workspace)
	if object, ok := configuration.(map[string]any); ok {
		delete(object, "configFilePath")
	}
	member["configuration"] = configuration
	for _, entry := range member["features"].([]map[string]any) {
		if entry["type"] != "file-path" {
			continue
		}
		// the feature is bound by where the configuration names it and by where its links lead: each
		// below the checkout by its path relative to it, a folder outside it by its own path
		for _, key := range []string{"path", "resolved"} {
			located, _ := entry[key].(string)
			rel, err := filepath.Rel(root, located)
			if err == nil && (rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
				rel, err = filepath.Rel(d.checkout, located)
			}
			if err != nil {
				return err
			}
			if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				rel = located
			}
			entry[key] = filepath.ToSlash(rel)
		}
	}
	return nil
}

// slice102Edit is one edit to the clone alone. A local feature is made in both clones first, and the
// main clone's approval is seeded again with it.
func (w *world) slice102Edit(edit string) error {
	s, d := w.slice102(), w.doctor
	set := func(member string, value any) error {
		if s.extra[s.clone] == nil {
			s.extra[s.clone] = map[string]any{}
		}
		s.extra[s.clone][member] = value
		return w.slice102Publish()
	}
	mount := func(text string) error { return set("mounts", []any{w.slice102Expanded(text, s.clone)}) }
	switch {
	case edit == `add "--cap-add=SYS_PTRACE" to runArgs`:
		return set("runArgs", []any{"--cap-add=SYS_PTRACE"})
	case edit == "set privileged to true":
		return set("privileged", true)
	case edit == `change the mount's target to "/opt/other"`:
		return mount(`type=bind,source={root}/src/lib,target=/opt/other`)
	case edit == `add ",readonly" after the mount's target`:
		return mount(slice102Mount + ",readonly")
	case edit == "write the main clone's root as the mount's source":
		return set("mounts", []any{"type=bind,source=" + s.main + "/src/lib,target=/opt/lib"})
	case strings.HasPrefix(edit, `write "`) && strings.HasSuffix(edit, `"`):
		return mount(strings.TrimSuffix(strings.TrimPrefix(edit, `write "`), `"`))
	case edit == "change a byte of the local feature's install.sh", edit == "move the local feature to another folder in the checkout":
		const rel = ".devcontainer/itos-feature"
		d.manifest["features"] = map[string]any{"./itos-feature": map[string]any{}}
		for _, root := range []string{s.main, s.clone} {
			folder := filepath.Join(root, rel)
			if err := writeManifestFixture(filepath.Join(folder, "devcontainer-feature.json"), []byte(`{"id":"itos-feature","version":"1.0.0"}`), 0o600); err != nil {
				return err
			}
			if err := writeManifestFixture(filepath.Join(folder, "install.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
				return err
			}
			if err := writeManifestFixture(filepath.Join(root, ".devcontainer/devcontainer.json"), approvalJSON(d.manifest), 0o600); err != nil {
				return err
			}
			s.features[root] = rel
		}
		if err := w.slice102Publish(); err != nil {
			return err
		}
		if err := w.slice102SeedMain(); err != nil {
			return err
		}
		folder := filepath.Join(s.clone, rel)
		if edit == "move the local feature to another folder in the checkout" {
			// The manifest keeps its name for the feature; the folder it names is a link to the new one.
			moved := filepath.Join(s.clone, ".devcontainer/moved-feature")
			if err := os.Rename(folder, moved); err != nil {
				return err
			}
			if err := os.Symlink("moved-feature", folder); err != nil {
				return err
			}
		} else {
			file, err := os.OpenFile(filepath.Join(folder, "install.sh"), os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, werr := file.WriteString("# edit\n")
			if cerr := file.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				return werr
			}
		}
		return w.slice102Publish()
	}
	return fmt.Errorf("unknown edit %q", edit)
}
