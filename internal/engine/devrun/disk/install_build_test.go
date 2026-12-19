package disk

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// unwritable is an install whose file lies in a folder nothing makes, so it cannot be written.
var unwritable = []port.Install{{Name: "itos-container-x", Files: map[string]string{"missing/install.sh": "a"}}}

func TestAnInstallThatTheCopyCannotTakeFailsTheBuildAndPublishesNothing(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Installs = unwritable
	var failed *fs.PathError
	if err := r.files.build(t.TempDir(), r.plan, []byte(`{}`)); !errors.As(err, &failed) || errors.Is(err, port.ErrChanged) {
		t.Errorf("build: %v", err)
	}
	failed = nil
	folders, err := r.files.Prepare(r.plan)
	if !errors.As(err, &failed) || folders != (port.Folders{}) {
		t.Errorf("Prepare: %+v, %v", folders, err)
	}
	if left, err := filepath.Glob(filepath.Join(r.root, "features", "*")); err != nil || len(left) != 0 {
		t.Errorf("left %v, %v", left, err)
	}
}

// The installs are written last, after the project's local folders are copied and checked.
func TestAChangedLocalFolderIsReportedBeforeAnInstallIsWritten(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Installs = unwritable
	r.plan.Locals[0].Digest = "another"
	if err := r.files.build(t.TempDir(), r.plan, []byte(`{}`)); !errors.Is(err, port.ErrChanged) {
		t.Errorf("build: %v", err)
	}
}
