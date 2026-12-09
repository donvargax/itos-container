//go:build unix

package disk

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func notRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory modes")
	}
}

func TestCreateRemovesWhatItMadeWhenTheEnvironmentFileCannotBeMade(t *testing.T) {
	notRoot(t)
	state := t.TempDir()
	if err := os.Mkdir(filepath.Join(state, "runs"), 0o700); err != nil {
		t.Fatal(err)
	}
	// A umask that takes the owner's write bit makes the new directory unwritable.
	old := syscall.Umask(0o200)
	defer syscall.Umask(old)
	if _, err := (Files{Root: state}).Create("token"); err == nil {
		t.Fatal("Create made a directory it could not fill")
	}
	_ = os.Chmod(filepath.Join(state, "runs", "token"), 0o700)
	if _, err := os.Stat(filepath.Join(state, "runs", "token")); err == nil {
		t.Error("Create left its directory behind")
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
