package features

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cucumber/godog"
)

// bug27Steps are the steps of bug-27's rows (run.feature, ID-RUN-61 and 62).
func (w *world) bug27Steps(sc *godog.ScenarioContext) {
	sc.Step(`^the kept copy's folders in the control state have mode 0700 and its "devcontainer\.json" has mode 0600$`, w.bug27CopyModes)
}

// bug27CopyModes reads, after the run, the copy the CLI was given as its workspace folder: the
// folders the run makes for it and its configuration. A copied feature folder keeps the approved
// modes instead, which the digest step holds.
func (w *world) bug27CopyModes() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	if err := w.slice111Copy(calls[0], ".devcontainer/devcontainer.json"); err != nil {
		return err
	}
	kept := calls[0].WorkspaceFolder
	for path, want := range map[string]os.FileMode{
		filepath.Dir(kept):                   os.ModeDir | 0o700,
		kept:                                 os.ModeDir | 0o700,
		filepath.Join(kept, ".devcontainer"): os.ModeDir | 0o700,
		calls[0].Config:                      0o600,
	} {
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if got := info.Mode() & (os.ModeType | os.ModePerm); got != want {
			return fmt.Errorf("%s has mode %v, want %v", path, got, want)
		}
	}
	return nil
}
