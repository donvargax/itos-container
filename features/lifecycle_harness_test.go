package features

import (
	"path/filepath"
	"testing"
)

func TestLifecycleProbeCompiles(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	// Compilation only. The trusted probe must never execute on the host.
	if err := recoveryBuildHelper(root, filepath.Join(t.TempDir(), "slice-12-probe"), lifecycleProbeSource); err != nil {
		t.Fatal(err)
	}
}
