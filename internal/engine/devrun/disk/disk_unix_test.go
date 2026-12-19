//go:build unix

package disk

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

func notRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory modes")
	}
}

func TestRemoveReportsADirectoryItCannotDelete(t *testing.T) {
	notRoot(t)
	state := t.TempDir()
	dir, err := (Files{Root: state}).Create("token")
	if err != nil {
		t.Fatal(err)
	}
	runs := filepath.Join(state, "runs")
	if err := os.Chmod(runs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(runs, 0o700) })
	if err := dir.Remove(); err == nil {
		t.Error("Remove reported success for a directory it could not delete")
	}
}

func modes(t *testing.T, want map[string]os.FileMode) {
	t.Helper()
	for path, mode := range want {
		info, err := os.Lstat(path)
		if err != nil {
			t.Error(err)
		} else if got := info.Mode().Perm(); got != mode {
			t.Errorf("%s has mode %o, want %o", path, got, mode)
		}
	}
}

// underMask sets the process's umask for the rest of the test. No test of this package runs in
// parallel with another.
func underMask(t *testing.T, mask int) {
	t.Helper()
	old := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(old) })
}

func TestARunDirectoryHasItsModesUnderAnyUmask(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "absent", "state")
	underMask(t, 0o777)
	dir, err := (Files{Root: state}).Create("token")
	if err != nil {
		t.Fatal(err)
	}
	override, err := dir.Write(map[string]any{"image": "x"})
	if err != nil {
		t.Fatal(err)
	}
	modes(t, map[string]os.FileMode{
		filepath.Join(root, "absent"): 0o700, state: 0o700, filepath.Join(state, "runs"): 0o700,
		filepath.Join(state, "runs", "token"): 0o700, dir.Environment(): 0o666, override: 0o600,
	})
	if got := syscall.Umask(0o777); got != 0o777 {
		t.Errorf("the umask was left at %o", got)
	}
}

func TestAFolderThatExistsKeepsItsMode(t *testing.T) {
	state := t.TempDir()
	runs := filepath.Join(state, "runs")
	if err := os.Mkdir(runs, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(runs, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(state, 0o755); err != nil {
		t.Fatal(err)
	}
	underMask(t, 0o777)
	if _, err := (Files{Root: state}).Create("token"); err != nil {
		t.Fatal(err)
	}
	modes(t, map[string]os.FileMode{state: 0o755, runs: 0o750})
}

func TestAFileWhereAPrivateFolderBelongsIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{path, filepath.Join(path, "below")} {
		if err := mkdirPrivate(folder); err == nil {
			t.Errorf("made a folder at %s", folder)
		}
	}
}

func TestAKeptCopyHasItsModesAndTheApprovedOnesUnderAnyUmask(t *testing.T) {
	r := newCopyRig(t)
	withLock(t, r, `{"features":{}}`)
	r.plan.Installs = []port.Install{{Name: "itos-container-x", Files: map[string]string{"install.sh": "approved"}}}
	// The approved folder's modes are whatever the checkout's are, set before the mask.
	feature := r.plan.Locals[0].Source
	for path, mode := range map[string]os.FileMode{feature: 0o750, filepath.Join(feature, "lib"): 0o500, filepath.Join(feature, "install.sh"): 0o755, filepath.Join(feature, "lib", "x"): 0o640} {
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	underMask(t, 0o777)
	folders, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	devcontainer := filepath.Join(folders.Workspace, ".devcontainer")
	install, copied := filepath.Join(devcontainer, "itos-container-x"), filepath.Join(devcontainer, "local")
	t.Cleanup(func() {
		_ = os.Chmod(filepath.Join(copied, "lib"), 0o700)
		_ = os.Chmod(filepath.Join(feature, "lib"), 0o700)
	})
	modes(t, map[string]os.FileMode{
		filepath.Dir(folders.Workspace): 0o700, folders.Workspace: 0o700, devcontainer: 0o700,
		folders.Config: 0o600, filepath.Join(devcontainer, "devcontainer-lock.json"): 0o600,
		install: 0o700, filepath.Join(install, "install.sh"): 0o600,
		copied: 0o750, filepath.Join(copied, "lib"): 0o500,
		filepath.Join(copied, "install.sh"): 0o755, filepath.Join(copied, "lib", "x"): 0o640,
	})
}

// atOnce runs both calls the adapter shares folders between, many times over, each from several
// goroutines released together, and reports the first failure.
func atOnce(t *testing.T, call func(i int) error) {
	t.Helper()
	start, failed := make(chan struct{}), make(chan error, 16)
	for i := range cap(failed) {
		go func() {
			<-start
			failed <- call(i)
		}()
	}
	close(start)
	var first error
	for range cap(failed) {
		if err := <-failed; err != nil && first == nil {
			first = err
		}
	}
	if first != nil {
		t.Fatal(first)
	}
}

// Two runs that start together on a fresh state root make its folders at the same time: neither
// may find one the other has not yet given its mode.
func TestRunsAtOnceUseAFreshStateRootUnderAnyUmask(t *testing.T) {
	base := t.TempDir()
	underMask(t, 0o777)
	for round := range 200 {
		files := Files{Root: filepath.Join(base, strconv.Itoa(round), "state")}
		atOnce(t, func(i int) error {
			_, err := files.Create("token" + strconv.Itoa(i))
			return err
		})
	}
}

func TestRunsAtOnceKeepACopyInAFreshStateRootUnderAnyUmask(t *testing.T) {
	r := newCopyRig(t)
	base := t.TempDir()
	underMask(t, 0o777)
	for round := range 50 {
		files := Files{Root: filepath.Join(base, strconv.Itoa(round), "state"), Digest: content}
		atOnce(t, func(int) error {
			_, err := files.Prepare(r.plan)
			return err
		})
	}
}

// A folder that appears between the look and the rename, as another run's does, is not replaced.
func TestANewFolderNeverTakesTheNameOfAnExistingOne(t *testing.T) {
	root := t.TempDir()
	from, to := filepath.Join(root, "from"), filepath.Join(root, "to")
	for _, path := range []string{from, to} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	before, err := os.Lstat(to)
	if err != nil {
		t.Fatal(err)
	}
	if err := renameNew(from, to); !errors.Is(err, fs.ErrExist) {
		t.Errorf("err = %v, want that the name is taken", err)
	}
	if after, err := os.Lstat(to); err != nil || !os.SameFile(before, after) {
		t.Errorf("the folder was replaced: %v", err)
	}
}
