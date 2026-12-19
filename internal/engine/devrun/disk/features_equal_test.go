package disk

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// One local feature requested twice with other options, as the CLI keeps both, is two entries of
// the approval with one folder. The folder is copied once and each entry is still checked.
func TestOneFeatureFolderApprovedTwiceIsCopiedOnceAndEachEntryIsChecked(t *testing.T) {
	files, plan := overlapRig(t)
	plan.Locals = []port.Local{plan.Locals[0], plan.Locals[0]}
	got, err := files.Prepare(plan)
	if err != nil {
		t.Fatalf("an equal folder twice: %v", err)
	}
	if _, digest, _ := content(filepath.Join(got.Workspace, ".devcontainer", "foo")); digest != "outer" {
		t.Errorf("the copy holds %q", digest)
	}
	files, plan = overlapRig(t)
	plan.Locals = []port.Local{plan.Locals[0], plan.Locals[0]}
	plan.Locals[1].Digest = "other"
	if _, err := files.Prepare(plan); !errors.Is(err, port.ErrChanged) {
		t.Errorf("the second entry's digest differs: %v", err)
	}
}
