package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// overlapRig is a checkout whose .devcontainer holds the feature folder foo and, inside it, the
// feature folder foo/bar, each approved with the digest content gives it.
func overlapRig(t *testing.T) (Files, port.Plan) {
	t.Helper()
	root, checkout := t.TempDir(), t.TempDir()
	outer := filepath.Join(checkout, ".devcontainer", "foo")
	inner := filepath.Join(outer, "bar")
	for dir, text := range map[string]string{outer: "outer", inner: "inner"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "install.sh"), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return Files{Root: root, Digest: content}, port.Plan{
		Root: checkout, Config: filepath.Join(checkout, ".devcontainer", "devcontainer.json"), ConfigDir: ".", Key: strings.Repeat("cd", 32),
		Project: map[string]any{"image": "x"},
		Locals:  []port.Local{{Relative: "foo", Source: outer, Digest: "outer"}, {Relative: "foo/bar", Source: inner, Digest: "inner"}},
	}
}

// Feature folders that lie one inside another are copied once, whichever is listed first, and each
// is still checked against the digest the approval holds.
func TestFeatureFoldersThatLieOneInsideAnotherAreCopiedOnceAndEachIsChecked(t *testing.T) {
	for name, reverse := range map[string]bool{"outer first": false, "inner first": true} {
		files, plan := overlapRig(t)
		if reverse {
			plan.Locals[0], plan.Locals[1] = plan.Locals[1], plan.Locals[0]
		}
		got, err := files.Prepare(plan)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for rel, want := range map[string]string{"foo": "outer", "foo/bar": "inner"} {
			if _, digest, _ := content(filepath.Join(got.Workspace, ".devcontainer", rel)); digest != want {
				t.Errorf("%s: %s holds %q, want %q", name, rel, digest, want)
			}
		}
	}
}

func TestAFolderInsideAnotherIsStillCheckedWhenTheOuterOneIsApproved(t *testing.T) {
	for name, edit := range map[string]func(plan *port.Plan){
		"the inner digest differs": func(plan *port.Plan) { plan.Locals[1].Digest = "other" },
		"the outer digest differs": func(plan *port.Plan) { plan.Locals[0].Digest = "other" },
	} {
		files, plan := overlapRig(t)
		edit(&plan)
		if _, err := files.Prepare(plan); !errors.Is(err, port.ErrChanged) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A folder whose name only starts like another's is not inside it and is copied on its own.
func TestFolderNamesThatOnlyStartAlikeAreNotNested(t *testing.T) {
	files, plan := overlapRig(t)
	sibling := filepath.Join(plan.Root, ".devcontainer", "foobar")
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sibling, "install.sh"), []byte("sibling"), 0o755); err != nil {
		t.Fatal(err)
	}
	plan.Locals = append(plan.Locals[:1], port.Local{Relative: "foobar", Source: sibling, Digest: "sibling"})
	got, err := files.Prepare(plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, digest, _ := content(filepath.Join(got.Workspace, ".devcontainer", "foobar")); digest != "sibling" {
		t.Errorf("foobar holds %q", digest)
	}
}
