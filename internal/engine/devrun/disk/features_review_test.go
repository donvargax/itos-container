package disk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// A feature folder swapped for a link after the approval is the checkout not being what was
// approved: the link is not followed, and nothing it points to is copied.
func TestAFeatureFolderSwappedForALinkIsAChangeAndIsNotReadThrough(t *testing.T) {
	r := newCopyRig(t)
	source := r.plan.Locals[0].Source
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.MkdirAll(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	// What the approval holds for the folder, so a copy made through the link would pass the check.
	if err := os.WriteFile(filepath.Join(elsewhere, "install.sh"), []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(source); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, source); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Fatalf("err = %v", err)
	}
}

// The copy keeps the bounds the approval's own walk keeps, and passing one is a change.
func TestACopyKeepsTheBoundsOfTheApprovalsWalk(t *testing.T) {
	const mib = 1 << 20
	for name, make := range map[string]func(folder string) error{
		"a file past 64 MiB": func(folder string) error { return os.Truncate(filepath.Join(folder, "big"), 64*mib+1) },
		"files past 64 MiB together": func(folder string) error {
			for _, name := range []string{"a", "b"} {
				if err := os.WriteFile(filepath.Join(folder, name), nil, 0o644); err != nil {
					return err
				}
				if err := os.Truncate(filepath.Join(folder, name), 40*mib); err != nil {
					return err
				}
			}
			return nil
		},
		"more than 10000 entries": func(folder string) error {
			for i := 0; i < 10000; i++ {
				if err := os.WriteFile(filepath.Join(folder, fmt.Sprintf("e%05d", i)), nil, 0o644); err != nil {
					return err
				}
			}
			return nil
		},
	} {
		r := newCopyRig(t)
		folder := r.plan.Locals[0].Source
		if name == "a file past 64 MiB" {
			if err := os.WriteFile(filepath.Join(folder, "big"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := make(folder); err != nil {
			t.Fatal(err)
		}
		if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// A feature that is the folder holding the configuration, or one above it, would put the
// configuration's own folder inside the feature's, where the approved digest cannot hold.
func TestPlanRefusesAFeatureThatIsTheConfigurationsFolderOrAboveIt(t *testing.T) {
	plan := func(feature string) error {
		_, err := Files{}.Plan(`{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/service/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}},"devcontainer":{"features":[{"type":"file-path","digest":"sha256:2","path":"` + feature + `"}]}}`)
		return err
	}
	for name, feature := range map[string]string{"its own folder": "/c/.devcontainer/service", "the folder above": "/c/.devcontainer"} {
		if plan(feature) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for name, feature := range map[string]string{"a sibling": "/c/.devcontainer/shared", "one below": "/c/.devcontainer/service/own", "a name that starts alike": "/c/.devcontainer/service-2"} {
		if err := plan(feature); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// An OCI feature on a tag is fetched again at up, so the generated configuration names each by the
// digest the approval holds.
func TestPlanPinsEachOCIFeatureToItsApprovedDigest(t *testing.T) {
	const a, b = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	got, err := Files{}.Plan(`{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img","features":{` +
		`"ghcr.io/x/node:1":{"version":"20"},"ghcr.io/x/go":{},"localhost:5000/y/tool:latest":{"a":true},"ghcr.io/x/pinned@` + a + `":{},"./local":{},"https://example.test/f.tgz":{}}}},` +
		`"devcontainer":{"features":[` +
		`{"id":"ghcr.io/x/node:1","type":"oci","digest":"` + a + `"},{"id":"ghcr.io/x/go","type":"oci","digest":"` + b + `"},` +
		`{"id":"localhost:5000/y/tool:latest","type":"oci","digest":"` + b + `"},{"id":"ghcr.io/x/pinned@` + a + `","type":"oci","digest":"` + a + `"},` +
		`{"id":"./local","type":"file-path","digest":"sha256:2","path":"/c/.devcontainer/local","resolved":"/c/.devcontainer/local"},{"id":"https://example.test/f.tgz","type":"direct-tarball"}]}}`)
	if err != nil {
		t.Fatal(err)
	}
	features, _ := got.Project["features"].(map[string]any)
	want := map[string]any{
		"ghcr.io/x/node@" + a: map[string]any{"version": "20"}, "ghcr.io/x/go@" + b: map[string]any{},
		"localhost:5000/y/tool@" + b: map[string]any{"a": true}, "ghcr.io/x/pinned@" + a: map[string]any{},
		"./local": map[string]any{}, "https://example.test/f.tgz": map[string]any{},
	}
	if !reflect.DeepEqual(features, want) {
		t.Errorf("features %v, want %v", features, want)
	}
}

func TestReadFileHoldsABoundAndFailsWhereAFileCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := readFile(file, 3); err != nil || string(data) != "abc" {
		t.Errorf("at the bound: %q, %v", data, err)
	}
	if _, err := readFile(file, 2); err == nil {
		t.Error("a file past the bound was read")
	}
	if _, err := readFile(filepath.Join(dir, "absent"), 3); err == nil {
		t.Error("an absent file was read")
	}
	// A folder swapped in for the file opens and cannot be read.
	if _, err := readFile(dir, 3); err == nil {
		t.Error("a folder was read as a file")
	}
}
