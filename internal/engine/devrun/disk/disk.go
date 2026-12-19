// Package disk reads the approved settings and the project's configuration file,
// and keeps each run's private directory in the product's control state, outside
// the checkout.
package disk

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// Files keeps run directories under Root/runs, each 0700, and the copies of an approval's local
// features under Root/features, one folder for each approval.
type Files struct {
	Root string
	// Digest is the digest the approval holds for a local feature folder: it resolves the
	// folder as the CLI named it, follows every link and digests every entry. The same function
	// the approval used, so a copy that digests equal is the approved folder.
	Digest func(path string) (resolved, digest string, ok bool)
}

var _ port.Files = Files{}

// Plan reads what the approved settings give a run, placed in the checkout the run inspected: the engine, the host user, the
// whole approved configuration and the approved local feature folders.
func (Files) Plan(settings, root string) (port.Plan, error) {
	var s struct {
		Policy struct {
			Manifest string
			Network  struct{ Mode string }
		}
		Credentials []struct{ Kind, Source string }
		Installs    []approvedInstall
		Engine      struct{ Endpoint string }
		Host        struct{ UID, GID json.Number }
		Manifest    struct {
			Image           string
			WorkspaceFolder string
			Configuration   json.RawMessage
		}
		Devcontainer struct {
			Features      []approvedFeature
			Lock          *string
			MountSources  []struct{ Source, Resolved string }
			EnvFiles      []struct{ Source, Resolved string }
			Configuration struct{ Mounts []any }
		}
	}
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		return port.Plan{}, err
	}
	if !filepath.IsAbs(root) || s.Policy.Manifest == "" || s.Engine.Endpoint == "" {
		return port.Plan{}, errors.New("approved settings lack the checkout, the manifest or the engine")
	}
	if !numeric(s.Host.UID.String()) || !numeric(s.Host.GID.String()) {
		return port.Plan{}, errors.New("approved settings lack the host user or group ID")
	}
	if folder := s.Manifest.WorkspaceFolder; folder != "/workspace" && !strings.HasPrefix(folder, "/workspace/") {
		return port.Plan{}, errors.New("approved settings lack a workspace folder at or under /workspace")
	}
	if s.Manifest.Image == "" {
		return port.Plan{}, errors.New("approved settings lack the image")
	}
	// What the approval covers is the whole configuration, so the generated file is built from it
	// and the checkout's file is never read again: a workload on the same checkout can change it.
	decoder := json.NewDecoder(strings.NewReader(string(s.Manifest.Configuration)))
	decoder.UseNumber()
	var project map[string]any
	if err := decoder.Decode(&project); err != nil || len(project) == 0 {
		return port.Plan{}, errors.New("approved settings lack the configuration")
	}
	if err := pinFeatures(project, s.Devcontainer.Features); err != nil {
		return port.Plan{}, err
	}
	config := filepath.Join(root, s.Policy.Manifest)
	// The CLI accepts a local feature only below the .devcontainer folder of its workspace, so a
	// configuration in that folder, at any depth, keeps its place in the copy and a feature may lie
	// anywhere in the folder. A configuration elsewhere is copied to the folder's top.
	bound, configDir := filepath.Dir(config), "."
	devcontainer := filepath.Join(root, ".devcontainer")
	if inside, err := filepath.Rel(devcontainer, config); err == nil && !outside(inside) {
		bound, configDir = devcontainer, filepath.Dir(inside)
	}
	var locals []port.Local
	for _, feature := range s.Devcontainer.Features {
		if feature.Type != "file-path" {
			continue
		}
		if feature.Path == nil || feature.Digest == nil {
			return port.Plan{}, errors.New("approved settings hold a local feature with no folder or digest")
		}
		// The approval holds the folder below the checkout; the run's own checkout is where it lies.
		source := filepath.Join(root, *feature.Path)
		if !filepath.IsLocal(*feature.Path) {
			return port.Plan{}, errors.New("approved settings hold a local feature outside the checkout")
		}
		relative, err := filepath.Rel(bound, source)
		if err != nil || relative == "." || outside(relative) {
			return port.Plan{}, errors.New("approved settings hold a local feature outside the configuration's folder")
		}
		// The copy puts the configuration in its own folder, which would lie inside this feature's
		// folder, so the approved digest of the folder could not hold.
		if relative == configDir || strings.HasPrefix(configDir, relative+string(filepath.Separator)) {
			return port.Plan{}, errors.New("approved settings hold a local feature that is or holds the configuration's folder")
		}
		locals = append(locals, port.Local{Relative: relative, Source: source, Digest: *feature.Digest})
	}
	var mounts []port.MountSource
	for _, m := range s.Devcontainer.MountSources {
		if !filepath.IsLocal(m.Source) || m.Resolved == "" || filepath.Clean(m.Resolved) != m.Resolved || (!filepath.IsAbs(m.Resolved) && !filepath.IsLocal(m.Resolved)) {
			return port.Plan{}, errors.New("approved settings hold a mount source that is not a clean place")
		}
		mounts = append(mounts, port.MountSource{Source: m.Source, Resolved: m.Resolved})
	}
	var envFiles []port.MountSource
	for _, f := range s.Devcontainer.EnvFiles {
		if f.Source == "" || f.Resolved == "" || filepath.Clean(f.Resolved) != f.Resolved || (!filepath.IsAbs(f.Resolved) && !filepath.IsLocal(f.Resolved)) {
			return port.Plan{}, errors.New("approved settings hold an env file that is not a clean place")
		}
		envFiles = append(envFiles, port.MountSource{Source: f.Source, Resolved: f.Resolved})
	}
	// The mounts the merged configuration holds are the file's and what the image and the features
	// add; with the root and the workspace folder written out, they are what a mount of a redirected
	// source that the file does not hold is made from.
	var inherited []any
	for _, mount := range s.Devcontainer.Configuration.Mounts {
		inherited = append(inherited, spelled(mount, root, s.Manifest.WorkspaceFolder))
	}
	var lock port.Lock
	if s.Devcontainer.Lock != nil {
		lock = port.Lock{Source: lockPath(config), Digest: *s.Devcontainer.Lock}
	}
	var token, piLogin, login, antigravity string
	for _, grant := range s.Credentials {
		switch grant.Kind {
		case "claude-token":
			token = grant.Source
		case "codex-login":
			login = filepath.Dir(grant.Source)
		case "pi-login":
			piLogin = grant.Source
		case "agy-login":
			antigravity = filepath.Dir(grant.Source)
		}
	}
	claude, err := harness(project, token != "", s.Devcontainer.Features)
	if err != nil {
		return port.Plan{}, err
	}
	installs, err := installsOf(s.Installs, locals, configDir)
	if err != nil {
		return port.Plan{}, err
	}
	additional, err := additionalFeatures(claude, installs)
	if err != nil {
		return port.Plan{}, err
	}
	sum := sha256.Sum256([]byte(settings))
	return port.Plan{Token: token, CodexLogin: login, PiLogin: piLogin, AntigravityData: antigravity, Installs: installs, Additional: additional, Project: project, Root: root, Config: config, Endpoint: s.Engine.Endpoint, UID: s.Host.UID.String(), GID: s.Host.GID.String(), Workspace: s.Manifest.WorkspaceFolder, Key: hex.EncodeToString(sum[:]), Open: s.Policy.Network.Mode == "open", Locals: locals, ConfigDir: configDir, Lock: lock, MountSources: mounts, EnvFiles: envFiles, Inherited: inherited, Pins: pinsOf(s.Devcontainer.Features, claude != "")}, nil
}

// spelled is a mount with the tokens of the approved settings written out in each text it holds.
func spelled(mount any, root, workspace string) any {
	switch v := mount.(type) {
	case string:
		return spelledText(v, root, workspace)
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[key] = spelled(item, root, workspace)
		}
		return out
	}
	return mount
}

// spelledText reads a run of "<" before a token's name the way the approval writes it: each literal
// "<" is twice in it and a real token has one more, so an odd run ends in the place the token stands
// for and an even one is all literal text. The text read is never read again.
func spelledText(text, root, workspace string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '<' {
			out.WriteByte(text[i])
			i++
			continue
		}
		end := i
		for end < len(text) && text[end] == '<' {
			end++
		}
		run := end - i
		name, place := "", ""
		switch rest := text[end:]; {
		case strings.HasPrefix(rest, "checkout root>"):
			name, place = "checkout root>", root
		case strings.HasPrefix(rest, "workspace folder>"):
			name, place = "workspace folder>", workspace
		default:
			out.WriteString(text[i:end])
			i = end
			continue
		}
		out.WriteString(strings.Repeat("<", run/2))
		if run%2 == 1 {
			out.WriteString(place)
		} else {
			out.WriteString(name)
		}
		i = end + len(name)
	}
	return out.String()
}

// outside is a relative path that leaves its base.
func outside(relative string) bool {
	return relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// lockPath is where the CLI names a configuration's lock file: beside it, with a leading dot when
// the configuration's own name starts with one.
func lockPath(config string) string {
	name := "devcontainer-lock.json"
	if strings.HasPrefix(filepath.Base(config), ".") {
		name = ".devcontainer-lock.json"
	}
	return filepath.Join(filepath.Dir(config), name)
}

// numeric is a non-empty run of decimal digits.
func numeric(value string) bool {
	return value != "" && strings.Trim(value, "0123456789") == ""
}

// Sockets walks the whole checkout without following symlinks, .git and ignored
// directories included, and refuses the first Unix socket it meets. os.Root confines
// the walk if an entry changes during it. This is only a startup observation: a socket
// created or swapped in afterward stays reachable through the writable checkout.
func (Files) Sockets(plan port.Plan) error {
	root, err := os.OpenRoot(plan.Root)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	err = fs.WalkDir(root.FS(), ".", func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// A directory opened through an os.Root reads each entry's metadata eagerly, so the
		// type is always known here, and a listing that cannot stat fails in ReadDir above.
		if entry.Type()&fs.ModeSocket != 0 {
			return port.ErrSocket
		}
		return nil
	})
	return err
}

// Create makes the run's directory and, in it, the empty /etc/environment file. The
// file is writable by anyone: a root with every capability dropped cannot write a
// file only its owner can.
func (f Files) Create(token string) (port.Dir, error) {
	runs := filepath.Join(f.Root, "runs")
	if err := mkdirPrivate(runs); err != nil {
		return nil, err
	}
	dir := &directory{path: filepath.Join(runs, token)}
	if err := os.Mkdir(dir.path, 0o700); err != nil {
		return nil, err
	}
	err := os.Chmod(dir.path, 0o700) // #nosec G302 -- a folder, for its owner alone.
	if err == nil {
		err = dir.file("environment", nil, 0o666)
	}
	if err != nil {
		_ = os.RemoveAll(dir.path)
		return nil, err
	}
	return dir, nil
}

type directory struct{ path string }

func (d *directory) Environment() string { return filepath.Join(d.path, "environment") }

func (d *directory) Write(config map[string]any) (string, error) {
	data, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	return filepath.Join(d.path, "override.json"), d.file("override.json", data, 0o600)
}

// Remove deletes the run's directory, then the runs directory when no other run is using it.
func (d *directory) Remove() error {
	if err := os.RemoveAll(d.path); err != nil {
		return err
	}
	_ = os.Remove(filepath.Dir(d.path)) // fails, and stays, while another run holds a directory
	return nil
}

// file creates name exclusively with exactly mode, whatever the umask.
func (d *directory) file(name string, data []byte, mode os.FileMode) error {
	path := filepath.Join(d.path, name)
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Chmod(mode)
	}
	if closed := file.Close(); err == nil {
		err = closed
	}
	return err
}

// The caller's umask takes bits from the mode a new file or folder is asked for, so what a run
// makes has its mode set once it exists. The umask itself is left alone.

// mkdirPrivate is os.MkdirAll for the product's own folders: each one it makes has mode 0700, and
// one that exists keeps its mode. Runs that start together share some of these folders.
func mkdirPrivate(path string) error {
	err := publishDir(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err = mkdirPrivate(filepath.Dir(path)); err == nil {
			err = publishDir(path)
		}
	}
	if err != nil {
		// Made before, or by another run just now.
		if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
			return nil
		}
	}
	return err
}

// publishDir makes a folder that must not exist. It takes its name only once it has mode 0700,
// so another run never finds it with what the umask left of that. It replaces nothing.
func publishDir(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fs.ErrExist
	}
	made, err := os.MkdirTemp(filepath.Dir(path), ".new-")
	if err != nil {
		return err
	}
	err = os.Chmod(made, 0o700) // #nosec G302 -- a folder, for its owner alone.
	if err == nil {
		err = renameNew(made, path)
	}
	if err != nil {
		_ = os.Remove(made)
	}
	return err
}

// renameNew renames a folder to a name nothing has. A file system without the call that
// guarantees that gets os.Rename, which looks for a folder at the name first.
func renameNew(from, to string) error {
	err := renameExclusive(from, to)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		err = os.Rename(from, to)
	}
	return err
}

// mkdirNew makes a folder that must not exist, with mode 0700.
func mkdirNew(path string) error {
	err := os.Mkdir(path, 0o700)
	if err == nil {
		err = os.Chmod(path, 0o700) // #nosec G302 -- a folder, for its owner alone.
	}
	return err
}

// writePrivate is os.WriteFile with mode 0600.
func writePrivate(path string, data []byte) error {
	err := os.WriteFile(path, data, 0o600)
	if err == nil {
		err = os.Chmod(path, 0o600)
	}
	return err
}

// approvedFeature is a feature of the approved settings, as the run reads it.
type approvedFeature struct {
	ID     string
	Type   string
	Digest *string
	Path   *string
}

// ociName is an OCI feature's reference without its tag.
func ociName(id string) string {
	if colon := strings.LastIndex(id, ":"); colon > strings.LastIndex(id, "/") {
		return id[:colon]
	}
	return id
}

// claudeCode is Anthropic's feature that installs Claude Code, as readiness names it.
const (
	claudeCode = "ghcr.io/anthropics/devcontainer-features/claude-code"
	claudeKey  = claudeCode + ":1"
)

func namesClaudeCode(key string) bool { return ociName(strings.SplitN(key, "@", 2)[0]) == claudeCode }

// harness is the --additional-features value of a run with a claude-token grant whose project lists
// no claude-code feature: the one the approval added, named by its approved digest. "" adds none.
func harness(project map[string]any, granted bool, approved []approvedFeature) (string, error) {
	features, _ := project["features"].(map[string]any)
	for key := range features {
		if namesClaudeCode(key) {
			return "", nil
		}
	}
	if !granted {
		return "", nil
	}
	for _, feature := range approved {
		if feature.ID == claudeKey && feature.Type == "oci" && feature.Digest != nil {
			data, err := json.Marshal(map[string]any{claudeCode + "@" + *feature.Digest: map[string]any{}})
			return string(data), err
		}
	}
	return "", errors.New("approved settings hold a claude-token grant and no claude-code feature")
}

// pinsOf lists the approved OCI features named by a tag. The CLI looks each up by that name in the
// lock file beside its configuration, for a dependency of another feature as for a listed one.
func pinsOf(approved []approvedFeature, added bool) []port.Pin {
	var pins []port.Pin
	for _, feature := range approved {
		// The added claude-code feature is named by its digest on the call and has no lock entry.
		if feature.Type == "oci" && feature.Digest != nil && !strings.Contains(feature.ID, "@") && (!added || feature.ID != claudeKey) {
			pins = append(pins, port.Pin{Key: feature.ID, Resolved: ociName(feature.ID) + "@" + *feature.Digest, Digest: *feature.Digest})
		}
	}
	return pins
}

// pinFeatures names each OCI feature of the configuration by the digest the approval holds, as
// name@digest. A feature named by a tag is fetched again at up, and a registry could serve another
// one then; named by its digest, up fetches exactly what was approved or fails. A feature that is not
// OCI, or is named by a digest already, is left as it is.
func pinFeatures(project map[string]any, approved []approvedFeature) error {
	features, _ := project["features"].(map[string]any)
	// owner is the key of the configuration each pinned key came from.
	owner := map[string]string{}
	for _, feature := range approved {
		options, listed := features[feature.ID]
		if feature.Type != "oci" || feature.Digest == nil || !listed || strings.Contains(feature.ID, "@") {
			continue
		}
		pinned := ociName(feature.ID) + "@" + *feature.Digest
		// Two keys that resolve to one digest would be one key here, and the options of one would be
		// dropped without a word, so the run stops and says which two.
		if _, taken := features[pinned]; taken {
			first, ok := owner[pinned]
			if !ok {
				first = pinned
			}
			return fmt.Errorf("approved settings hold two OCI features that resolve to one digest: %q and %q", first, feature.ID)
		}
		delete(features, feature.ID)
		features[pinned] = options
		owner[pinned] = feature.ID
	}
	return nil
}
