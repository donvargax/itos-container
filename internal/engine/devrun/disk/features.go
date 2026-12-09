package disk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// copyDepth is how deep a feature folder may nest, as the approval's own digest bounds it.
const copyDepth = 32

// Prepare is the folders the CLI is given. With no local feature that is the checkout and its
// file. With some, it is a copy of them kept under Root/features/<approval key>: the CLI accepts a
// local feature only below its workspace folder's .devcontainer folder and reads it from there at
// up, so a copy in the control state, which the workload cannot reach, is what the approval's
// digests describe. Its name is the approval's, so the CLI derives the same image name for every
// run of it. Each run checks the copy first and builds it again when it fails the check.
func (f Files) Prepare(plan port.Plan) (port.Folders, error) {
	if len(plan.Locals) == 0 {
		return port.Folders{Workspace: plan.Root, Config: plan.Config}, nil
	}
	if f.Digest == nil || len(plan.Key) != 64 {
		return port.Folders{}, errors.New("no way to check the local features")
	}
	config, err := json.Marshal(plan.Project)
	if err != nil {
		return port.Folders{}, err
	}
	features := filepath.Join(f.Root, "features")
	dir := filepath.Join(features, plan.Key)
	folders := port.Folders{Workspace: dir, Config: filepath.Join(dir, ".devcontainer", "devcontainer.json")}
	if f.intact(dir, plan, config) {
		return folders, nil
	}
	if err := os.MkdirAll(features, 0o700); err != nil {
		return port.Folders{}, err
	}
	tmp, err := os.MkdirTemp(features, plan.Key+".tmp-")
	if err != nil {
		return port.Folders{}, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := f.build(tmp, plan, config); err != nil {
		return port.Folders{}, err
	}
	if err := os.Rename(tmp, dir); err != nil {
		// Another run made it first, or an old copy that failed its check is in the way.
		if f.intact(dir, plan, config) {
			return folders, nil
		}
		if err := os.RemoveAll(dir); err != nil {
			return port.Folders{}, err
		}
		if err := os.Rename(tmp, dir); err != nil {
			return port.Folders{}, err
		}
	}
	return folders, nil
}

// intact is a copy whose configuration is the approved bytes and whose every feature folder has
// the approved digest.
func (f Files) intact(dir string, plan port.Plan, config []byte) bool {
	held, err := os.ReadFile(filepath.Join(dir, ".devcontainer", "devcontainer.json")) // #nosec G304 -- the kept copy in the control state, read-only.
	if err != nil || !bytes.Equal(held, config) {
		return false
	}
	for _, local := range plan.Locals {
		if _, digest, ok := f.Digest(filepath.Join(dir, ".devcontainer", local.Relative)); !ok || digest != local.Digest {
			return false
		}
	}
	return true
}

// build makes the copy in a folder of its own: the approved configuration, and each feature folder
// copied from the checkout with every link followed and its modes kept. A folder that does not
// digest as approved is ErrChanged, whatever the checkout holds now.
func (f Files) build(dir string, plan port.Plan, config []byte) error {
	devcontainer := filepath.Join(dir, ".devcontainer")
	if err := os.MkdirAll(devcontainer, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(devcontainer, "devcontainer.json"), config, 0o600); err != nil {
		return err
	}
	for _, local := range plan.Locals {
		target := filepath.Join(devcontainer, local.Relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := copyTree(local.Source, target, 0); err != nil {
			return fmt.Errorf("%w: %v", port.ErrChanged, err)
		}
		if _, digest, ok := f.Digest(target); !ok || digest != local.Digest {
			return port.ErrChanged
		}
	}
	return nil
}

// copyTree copies a folder, following every link as the approval's digest does and keeping each
// entry's permission bits, the folders' last so a read-only folder can still be filled.
func copyTree(from, to string, depth int) error {
	if depth > copyDepth {
		return errors.New("a feature folder nests too deep")
	}
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	if err := os.Mkdir(to, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		source, target := filepath.Join(from, entry.Name()), filepath.Join(to, entry.Name())
		followed, err := os.Stat(source)
		if err != nil {
			return err
		}
		switch {
		case followed.IsDir():
			if err := copyTree(source, target, depth+1); err != nil {
				return err
			}
		case followed.Mode().IsRegular():
			data, err := os.ReadFile(source) // #nosec G304 -- an approved feature folder's entry, read-only.
			if err != nil {
				return err
			}
			if err := os.WriteFile(target, data, 0o600); err != nil { // #nosec G703 -- inside the private copy being built.
				return err
			}
			if err := os.Chmod(target, followed.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky)); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s is not a file or folder", source)
		}
	}
	return os.Chmod(to, info.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky))
}
