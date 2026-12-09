// Package disk reads the approved settings and the project's configuration file,
// and keeps each run's private directory in the product's control state, outside
// the checkout.
package disk

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tailscale/hujson"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// configBound is the most of the project's file a run reads, as the manifest reader's.
const configBound = 1 << 20

// Files keeps run directories under Root/runs, each 0700.
type Files struct{ Root string }

var _ port.Files = Files{}

// Plan reads the three members of the approved settings a run needs.
func (Files) Plan(settings string) (port.Plan, error) {
	var s struct {
		Checkout struct{ Root string }
		Policy   struct{ Manifest string }
		Engine   struct{ Endpoint string }
		Host     struct{ UID, GID json.Number }
		Manifest struct{ WorkspaceFolder string }
	}
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		return port.Plan{}, err
	}
	if !filepath.IsAbs(s.Checkout.Root) || s.Policy.Manifest == "" || s.Engine.Endpoint == "" {
		return port.Plan{}, errors.New("approved settings lack the checkout, the manifest or the engine")
	}
	if !numeric(s.Host.UID.String()) || !numeric(s.Host.GID.String()) {
		return port.Plan{}, errors.New("approved settings lack the host user or group ID")
	}
	if folder := s.Manifest.WorkspaceFolder; folder != "/workspace" && !strings.HasPrefix(folder, "/workspace/") {
		return port.Plan{}, errors.New("approved settings lack a workspace folder at or under /workspace")
	}
	return port.Plan{Root: s.Checkout.Root, Config: filepath.Join(s.Checkout.Root, s.Policy.Manifest), Endpoint: s.Engine.Endpoint, UID: s.Host.UID.String(), GID: s.Host.GID.String(), Workspace: s.Manifest.WorkspaceFolder}, nil
}

// numeric is a non-empty run of decimal digits.
func numeric(value string) bool {
	return value != "" && strings.Trim(value, "0123456789") == ""
}

// Project reads the file as the CLI does, with comments and trailing commas, and
// keeps every number as written.
func (Files) Project(plan port.Plan) (map[string]any, error) {
	file, err := os.Open(plan.Config)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, configBound+1))
	if err != nil || len(data) > configBound {
		return nil, errors.New("the project's configuration cannot be read in full")
	}
	standard, err := hujson.Standardize(data)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(standard))
	decoder.UseNumber()
	var project map[string]any
	if err := decoder.Decode(&project); err != nil {
		return nil, err
	}
	return project, nil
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
	if err := os.MkdirAll(runs, 0o700); err != nil {
		return nil, err
	}
	dir := &directory{path: filepath.Join(runs, token)}
	if err := os.Mkdir(dir.path, 0o700); err != nil {
		return nil, err
	}
	if err := dir.file("environment", nil, 0o666); err != nil {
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
