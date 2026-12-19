//go:build unix

package devcontainer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestReadRefusesALockItCannotRead(t *testing.T) {
	c, _ := cli(t, print(`{"mergedConfiguration":{}}`))
	req := request(t)
	if err := os.Mkdir(filepath.Join(req.Root, lockName(req.Manifest)), 0o700); err != nil {
		t.Fatal(err)
	}
	got, issue := c.Read(req)
	if issue.Kind != port.DevcontainerLock || issue.Subject != req.Manifest || got.Configuration != "" {
		t.Fatalf("%+v %+v", got, issue)
	}
}

func TestDigestLockRefusesAnotherFileAndAFailedRead(t *testing.T) {
	dir := t.TempDir()
	info := writeFile(t, filepath.Join(dir, "a"), "{}")
	other := filepath.Join(dir, "b")
	writeFile(t, other, "{}")
	if lock, f := digestLock(other, info); lock != nil || f != port.DevcontainerLock {
		t.Fatalf("another file at the same path: %v %v", lock, f)
	}
	// A regular file whose first read fails.
	const unreadable = "/proc/self/mem"
	mem, err := os.Stat(unreadable)
	if err != nil {
		t.Skip("no " + unreadable)
	}
	if lock, f := digestLock(unreadable, mem); lock != nil || f != port.DevcontainerLock {
		t.Fatalf("a failed read: %v %v", lock, f)
	}
}

func TestSortFeaturesPutsAMissingValueFirstFromEitherSide(t *testing.T) {
	value := "v"
	for name, features := range map[string][]port.Feature{
		"digest": {{ID: "a"}, {ID: "a", Digest: &value}},
		"path":   {{ID: "a"}, {ID: "a", Path: &value}},
	} {
		sortFeatures(features)
		if features[0].Digest != nil || features[0].Path != nil {
			t.Fatalf("%s: the missing value came last: %+v", name, features)
		}
	}
}
