package disk

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// copyDepth is how deep a feature folder may nest, as the approval's own digest bounds it.
const copyDepth = 32

// copySlots is how many places one approval's copy may take: its own name, then a numbered one
// for each earlier place whose copy no longer passes the check.
const copySlots = 8

// lockBound is the most a lock file may hold, as the approval's own read bounds it.
const lockBound = 1 << 20

// Prepare is the folders the CLI is given. With no local feature that is the checkout and its
// file. With some, it is a copy of them kept under Root/features/<approval key>: the CLI accepts a
// local feature only below its workspace folder's .devcontainer folder and reads it from there at
// up, so a copy in the control state, which the workload cannot reach, is what the approval's
// digests describe. Its name is the approval's, so the CLI derives the same image name for every
// run of it. Each run checks the copy first and builds it again when it fails the check. The
// product's own installs are local features too, written into the copy beside its configuration.
//
// A published copy is never deleted or written to: two runs of one approval may be using it. A
// copy that fails its check is left where it lies and the next place is tried, so the runs agree on
// the first place whose copy passes, and the rename that publishes a copy is the only step they race
// on. The cost is a damaged copy kept until someone clears the folder, which needs the control
// state to be changed from outside the product.
func (f Files) Prepare(plan port.Plan) (port.Folders, error) {
	if len(plan.Locals) == 0 && len(plan.Pins) == 0 && len(plan.Installs) == 0 {
		return port.Folders{Workspace: plan.Root, Config: plan.Config}, nil
	}
	if (len(plan.Locals) > 0 && f.Digest == nil) || len(plan.Key) != 64 {
		return port.Folders{}, errors.New("no way to check the local features")
	}
	config, err := json.Marshal(plan.Project)
	if err != nil {
		return port.Folders{}, err
	}
	features := filepath.Join(f.Root, "features")
	var tmp string
	for slot := 0; slot < copySlots; slot++ {
		dir := filepath.Join(features, plan.Key)
		if slot > 0 {
			dir += "." + strconv.Itoa(slot)
		}
		folders := port.Folders{Workspace: dir, Config: filepath.Join(dir, ".devcontainer", plan.ConfigDir, "devcontainer.json")}
		if len(plan.Locals) == 0 && len(plan.Installs) == 0 {
			// No local feature needs the copy as its workspace, so the checkout stays the workspace
			// folder, as every path the CLI takes from it expects, and only the configuration and its
			// lock file come from the copy. The CLI reads the lock beside the configuration it is given.
			folders.Workspace = plan.Root
		}
		if f.intact(dir, plan, config) {
			return folders, nil
		}
		if tmp == "" {
			if err := os.MkdirAll(features, 0o700); err != nil {
				return port.Folders{}, err
			}
			if tmp, err = os.MkdirTemp(features, plan.Key+".tmp-"); err != nil {
				return port.Folders{}, err
			}
			defer func() { _ = os.RemoveAll(tmp) }()
			if err := f.build(tmp, plan, config); err != nil {
				return port.Folders{}, err
			}
		}
		if os.Rename(tmp, dir) == nil || f.intact(dir, plan, config) {
			return folders, nil
		}
	}
	return port.Folders{}, errors.New("no place in the control state takes the copy of the local features")
}

// intact is a copy whose configuration is the approved bytes, whose lock file is the approved one
// and whose every feature folder has the approved digest.
func (f Files) intact(dir string, plan port.Plan, config []byte) bool {
	devcontainer := filepath.Join(dir, ".devcontainer")
	held, err := os.ReadFile(filepath.Join(devcontainer, plan.ConfigDir, "devcontainer.json")) // #nosec G304 -- the kept copy in the control state, read-only.
	if err != nil || !bytes.Equal(held, config) {
		return false
	}
	if plan.Lock.Digest != "" || len(plan.Pins) > 0 {
		lock, err := readBounded(filepath.Join(devcontainer, plan.ConfigDir, "devcontainer-lock.json"))
		if err != nil || !lockHolds(lock, plan) {
			return false
		}
	}
	if !installed(filepath.Join(devcontainer, plan.ConfigDir), plan.Installs) {
		return false
	}
	for _, local := range plan.Locals {
		if _, digest, ok := f.Digest(filepath.Join(devcontainer, local.Relative)); !ok || digest != local.Digest {
			return false
		}
	}
	return installed(filepath.Join(devcontainer, plan.ConfigDir), plan.Installs)
}

// build makes the copy in a folder of its own: the approved configuration and lock file, and each
// feature folder copied from the checkout with its modes kept. What the checkout holds now that is
// not the approved lock or folder is ErrChanged; a failure to write the copy is not, whatever the
// checkout holds.
func (f Files) build(dir string, plan port.Plan, config []byte) error {
	folder := filepath.Join(dir, ".devcontainer", plan.ConfigDir)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, "devcontainer.json"), config, 0o600); err != nil {
		return err
	}
	if err := install(folder, plan.Installs); err != nil {
		return err
	}
	if plan.Lock.Digest != "" || len(plan.Pins) > 0 {
		// The CLI reads the lock beside the configuration it is given, named by that file's own
		// name, which in the copy is always devcontainer.json.
		var lock []byte
		if plan.Lock.Digest != "" {
			var err error
			if lock, err = readBounded(plan.Lock.Source); err != nil || digestOf(lock) != plan.Lock.Digest {
				return port.ErrChanged
			}
		}
		if len(plan.Pins) > 0 {
			var err error
			if lock, err = withPins(lock, plan.Pins); err != nil {
				return err
			}
		}
		if err := os.WriteFile(filepath.Join(folder, "devcontainer-lock.json"), lock, 0o600); err != nil {
			return err
		}
	}
	// A folder that lies inside another approved one, or is the same one approved again, is copied with it, once, and still checked
	// against its own digest. The folders are taken in path order, so an outer one comes first.
	locals := slices.SortedFunc(slices.Values(plan.Locals), func(a, b port.Local) int { return strings.Compare(a.Relative, b.Relative) })
	var roots []string
	for _, local := range locals {
		target := filepath.Join(dir, ".devcontainer", local.Relative)
		if !slices.ContainsFunc(roots, func(root string) bool {
			return local.Relative == root || strings.HasPrefix(local.Relative, root+string(filepath.Separator))
		}) {
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			if err := copyTree(local.Source, target, 0); err != nil {
				return err
			}
			roots = append(roots, local.Relative)
		}
		if _, digest, ok := f.Digest(target); !ok || digest != local.Digest {
			return port.ErrChanged
		}
	}
	return install(folder, plan.Installs)
}

// withPins is the approved lock file, or an empty one, with an entry for each pin: the feature
// resolved to its approved digest. An entry the approved lock holds for the same name is made to
// say the same, and anything else in it is kept.
func withPins(approved []byte, pins []port.Pin) ([]byte, error) {
	lock := map[string]any{}
	if len(approved) > 0 {
		if err := json.Unmarshal(approved, &lock); err != nil || lock == nil {
			return nil, errors.New("the approved lock file is not a JSON object")
		}
	}
	features, _ := lock["features"].(map[string]any)
	if features == nil {
		features = map[string]any{}
	}
	for _, pin := range pins {
		entry, _ := features[pin.Key].(map[string]any)
		if entry == nil {
			entry = map[string]any{}
		}
		entry["resolved"], entry["integrity"] = pin.Resolved, pin.Digest
		features[pin.Key] = entry
	}
	lock["features"] = features
	return json.MarshalIndent(lock, "", "  ")
}

// lockHolds is whether a kept lock file is the approved one. With pins that is what its entries
// say, not its bytes: the CLI keeps the file in step with what it resolved and may write it again,
// but an entry that is not at the approved digest is not the approval. With none it is the bytes.
func lockHolds(lock []byte, plan port.Plan) bool {
	if len(plan.Pins) == 0 {
		return digestOf(lock) == plan.Lock.Digest
	}
	var held struct {
		Features map[string]struct{ Resolved, Integrity string } `json:"features"`
	}
	if json.Unmarshal(lock, &held) != nil {
		return false
	}
	for _, pin := range plan.Pins {
		if entry := held.Features[pin.Key]; entry.Resolved != pin.Resolved || entry.Integrity != pin.Digest {
			return false
		}
	}
	return true
}

// readBounded reads a regular file, links followed as the CLI does, of at most lockBound bytes when
// it is looked at. A file that grows after that has another digest than the approved one.
func readBounded(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > lockBound {
		return nil, errors.New("not a lock file")
	}
	data, err := os.ReadFile(path) // #nosec G304 -- the approved lock file, read-only and bounded above.
	if err != nil {
		return nil, err
	}
	return data, nil
}

// digestOf is a file's digest as the approval records it.
func digestOf(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// changed marks a failure to read the checkout's feature folder, which is a change from the
// approved one, apart from a failure to write the copy.
func changed(err error) error { return fmt.Errorf("%w: %v", port.ErrChanged, err) }

// copyEntries and copyBytes are the approval's own bounds for one local feature folder, in the
// entries it holds and the bytes of its files. Passing one is a change from the approved folder, as
// the approval refused to digest a folder that passed it.
const (
	copyEntries = 10000
	copyBytes   = 64 << 20
)

// budget is what one folder's copy has used of the bounds.
type budget struct {
	entries int
	bytes   int64
}

// copyTree copies a folder, keeping each entry's permission bits, the folders' last so a read-only
// folder can still be filled. Nothing is followed: the folder itself must not be a link, and a link
// below it is made again as a link with the same text, as the approval's digest keeps it, so what a
// link points to is never read. The bounds of the approval's walk apply.
func copyTree(from, to string, depth int) error { return copyWalk(from, to, depth, &budget{}) }

func copyWalk(from, to string, depth int, used *budget) error {
	if depth > copyDepth {
		return changed(errors.New("a feature folder nests too deep"))
	}
	info, err := os.Lstat(from)
	if err != nil {
		return changed(err)
	}
	if !info.IsDir() {
		return changed(fmt.Errorf("%s is not a folder", from))
	}
	if err := os.Mkdir(to, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return changed(err)
	}
	for _, entry := range entries {
		if used.entries++; used.entries > copyEntries {
			return changed(errors.New("a feature folder holds too many entries"))
		}
		source, target := filepath.Join(from, entry.Name()), filepath.Join(to, entry.Name())
		followed, err := os.Lstat(source)
		if err != nil {
			return changed(err)
		}
		switch {
		case followed.Mode()&fs.ModeSymlink != 0:
			text, err := os.Readlink(source)
			if err != nil {
				return changed(err)
			}
			if err := os.Symlink(text, target); err != nil { // #nosec G703 -- inside the private copy being built; the text is not followed.
				return err
			}
		case followed.IsDir():
			if err := copyWalk(source, target, depth+1, used); err != nil {
				return err
			}
		case followed.Mode().IsRegular():
			data, err := readFile(source, copyBytes-used.bytes)
			if err != nil {
				return changed(err)
			}
			used.bytes += int64(len(data))
			if err := os.WriteFile(target, data, 0o600); err != nil { // #nosec G703 -- inside the private copy being built.
				return err
			}
			if err := os.Chmod(target, followed.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky)); err != nil {
				return err
			}
		default:
			return changed(fmt.Errorf("%s is not a file or folder", source))
		}
	}
	return os.Chmod(to, info.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky))
}

// readFile reads a file of at most limit bytes and never more than that into memory.
func readFile(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path) // #nosec G304 -- an approved feature folder's entry, read-only.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("a feature folder holds more bytes than its bound")
	}
	return data, nil
}
