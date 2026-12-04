package features

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

// approvalLink is a symbolic link the fixture made and the exact target text it
// was written with.
type approvalLink struct{ path, target string }

func (w *world) approvalLinkSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the host state paths use link layout "([^"]*)"$`, w.approvalLinkLayout)
	sc.Step(`^approval and coordination state exist only beneath the resolved state directories, with no symbolic link inside either itos-container tree$`, w.approvalLinkedState)
	sc.Step(`^the account catalog binds the resolved state paths$`, w.approvalLinkedCatalog)
	sc.Step(`^every symbolic link the fixture made still names its original target$`, w.approvalLinksIntact)
}

// The layout is built targets first and links second. R(H) comes from the
// fixture's own resolution, never from the product.
func (w *world) approvalLinkLayout(layout string) error {
	a, d := w.approval, w.doctor
	resolved, err := filepath.EvalSymlinks(d.host)
	if err != nil {
		return err
	}
	h := d.host
	var links []approvalLink
	dirs := func(paths ...string) error {
		for _, path := range paths {
			if err := os.MkdirAll(path, 0700); err != nil {
				return err
			}
		}
		return nil
	}
	state, anchor := filepath.Join(resolved, "state"), filepath.Join(resolved, "account-home", ".local", "state")
	switch layout {
	case "XDG_STATE_HOME is a link":
		if err := dirs(filepath.Join(h, "state-target")); err != nil {
			return err
		}
		links = append(links, approvalLink{filepath.Join(h, "state-link"), filepath.Join(h, "state-target")})
		d.env["XDG_STATE_HOME"] = links[0].path
		state = filepath.Join(resolved, "state-target")
	case "an ancestor of XDG_STATE_HOME is a link":
		if err := dirs(filepath.Join(h, "real-parent", "state")); err != nil {
			return err
		}
		links = append(links, approvalLink{filepath.Join(h, "linked-parent"), filepath.Join(h, "real-parent")})
		d.env["XDG_STATE_HOME"] = filepath.Join(links[0].path, "state")
		state = filepath.Join(resolved, "real-parent", "state")
	case "XDG_STATE_HOME is a chain of two relative links":
		if err := dirs(filepath.Join(h, "chain-target")); err != nil {
			return err
		}
		links = append(links, approvalLink{filepath.Join(h, "chain-middle"), "chain-target"}, approvalLink{filepath.Join(h, "chain-start"), "chain-middle"})
		d.env["XDG_STATE_HOME"] = links[1].path
		state = filepath.Join(resolved, "chain-target")
	case "HOME/.local is a link and XDG_STATE_HOME is empty":
		if err := dirs(filepath.Join(h, "local-target")); err != nil {
			return err
		}
		links = append(links, approvalLink{filepath.Join(d.env["HOME"], ".local"), filepath.Join(h, "local-target")})
		d.env["XDG_STATE_HOME"] = ""
		state = filepath.Join(resolved, "local-target", "state")
	case "the account home's .local is a link":
		if err := dirs(filepath.Join(h, "account-local")); err != nil {
			return err
		}
		links = append(links, approvalLink{filepath.Join(h, "account-home", ".local"), filepath.Join(h, "account-local")})
		anchor = filepath.Join(resolved, "account-local", "state")
	case "the account home is reached through a linked parent":
		if err := dirs(filepath.Join(h, "var-home")); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(h, "account-home"), filepath.Join(h, "var-home", "account")); err != nil {
			return err
		}
		links = append(links, approvalLink{filepath.Join(h, "home-parent"), filepath.Join(h, "var-home")})
		d.env["SLICE_21_ACCOUNT_HOME"] = filepath.Join(links[0].path, "account")
		anchor = filepath.Join(resolved, "var-home", "account", ".local", "state")
	default:
		return fmt.Errorf("unknown link layout %q", layout)
	}
	for _, link := range links {
		if err := os.Symlink(link.target, link.path); err != nil {
			return err
		}
	}
	a.state, a.anchor, a.links = state, anchor, links
	if w.credentials != nil {
		w.credentials.state = filepath.Join(state, "itos-container")
	}
	if err := w.approvalOracle(); err != nil {
		return err
	}
	return w.approvalCapture()
}

// approvalLinkedState walks the fixture root without following links.
func (w *world) approvalLinkedState() error {
	a := w.approval
	root, err := filepath.EvalSymlinks(w.dir)
	if err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(w.doctor.host)
	if err != nil {
		return err
	}
	trees := map[string]bool{filepath.Join(a.state, "itos-container"): false, filepath.Join(a.anchor, "itos-container"): false}
	for _, dir := range []string{a.state, a.anchor} {
		for path := dir; path != resolved && path != filepath.Dir(path); path = filepath.Dir(path) {
			info, err := os.Lstat(path)
			if err != nil {
				return err
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("%s is a symbolic link", path)
			}
		}
	}
	var records []string
	err = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		for tree := range trees {
			if path != tree && strings.HasPrefix(path, tree+string(filepath.Separator)) && e.Type()&fs.ModeSymlink != 0 {
				return fmt.Errorf("%s is a symbolic link inside %s", path, tree)
			}
		}
		if e.Name() == "itos-container" {
			if _, ok := trees[path]; !ok {
				return fmt.Errorf("unexpected itos-container at %s", path)
			}
			if !e.IsDir() {
				return fmt.Errorf("%s is not a directory", path)
			}
			trees[path] = true
		}
		if e.Name() == "current.json" {
			records = append(records, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for tree, found := range trees {
		if !found {
			return fmt.Errorf("no state tree at %s", tree)
		}
	}
	if len(records) != 1 || records[0] != a.record {
		return fmt.Errorf("current.json files %v, want only %s", records, a.record)
	}
	return nil
}

func (w *world) approvalLinkedCatalog() error {
	a := w.approval
	coordination := filepath.Join(a.anchor, "itos-container", "coordination")
	data, err := os.ReadFile(filepath.Join(coordination, "self.json"))
	if err != nil {
		return err
	}
	var binding struct {
		Path      string `json:"path"`
		Complete  bool   `json:"complete"`
		Ancestors []struct{ Path, Device, Inode string }
	}
	if err := json.Unmarshal(data, &binding); err != nil {
		return err
	}
	if binding.Path != filepath.Dir(coordination) || !binding.Complete {
		return fmt.Errorf("self binding names %q (complete %v), want %q complete", binding.Path, binding.Complete, filepath.Dir(coordination))
	}
	parts := strings.Split(strings.TrimPrefix(coordination, "/"), "/")
	if len(binding.Ancestors) != len(parts) {
		return fmt.Errorf("self binding has %d ancestors, want %d", len(binding.Ancestors), len(parts))
	}
	path := "/"
	for i, part := range parts {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		inode := fmt.Sprint(reflect.Indirect(reflect.ValueOf(info.Sys())).FieldByName("Ino"))
		got := binding.Ancestors[i]
		if got.Path != path || got.Inode != inode {
			return fmt.Errorf("ancestor %d is %s inode %s, want %s inode %s", i, got.Path, got.Inode, path, inode)
		}
		if _, err := strconv.ParseUint(got.Device, 10, 64); err != nil {
			return fmt.Errorf("ancestor %s device %q is not a number", path, got.Device)
		}
	}
	managed := filepath.Join(a.state, "itos-container")
	encoded, _ := json.Marshal(managed)
	sum := sha256.Sum256(encoded)
	location := hex.EncodeToString(sum[:]) + ".json"
	data, err = os.ReadFile(filepath.Join(coordination, location))
	if err != nil {
		return fmt.Errorf("no location binding for %s: %w", managed, err)
	}
	var selected struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(data, &selected); err != nil {
		return err
	}
	if selected.Path != managed {
		return fmt.Errorf("location binding names %q, want %q", selected.Path, managed)
	}
	entries, err := os.ReadDir(coordination)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		temporary := strings.HasPrefix(name, ".location-") && strings.HasSuffix(name, ".tmp") && len(name) == 46 && strings.Trim(name[10:42], "0123456789abcdef") == ""
		if name != "control.lock" && name != "self.json" && name != location && !temporary {
			return fmt.Errorf("unexpected coordination entry %s", name)
		}
	}
	return nil
}

func (w *world) approvalLinksIntact() error {
	for _, link := range w.approval.links {
		info, err := os.Lstat(link.path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("%s is no longer a symbolic link", link.path)
		}
		target, err := os.Readlink(link.path)
		if err != nil {
			return err
		}
		if target != link.target {
			return fmt.Errorf("%s now names %q, was %q", link.path, target, link.target)
		}
	}
	return nil
}
