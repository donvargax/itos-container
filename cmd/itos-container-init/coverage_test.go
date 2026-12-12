package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/donvargax/itos-container/internal/slices/workerinit/port"
)

// execRecorder is a port.Process that records what the init asked it to run.
type execRecorder struct {
	path   string
	argv   []string
	called int
	result error
}

func (*execRecorder) Lookup(name string) (string, error) { return name, nil }

func (r *execRecorder) Exec(path string, argv []string) error {
	r.path, r.argv, r.called = path, slices.Clone(argv), r.called+1
	return r.result
}

// counted hands the workload to the process it wraps, once and unchanged, whether or not
// GOCOVERDIR names a folder, and returns that process's own result. Whether the counters are
// written first needs a coverage build and a kernel that replaces the process; the binary test
// beside this one covers that.
func TestCountedExecDelegatesWhetherOrNotGOCOVERDIRIsSet(t *testing.T) {
	failure := errors.New("exec refused")
	for _, folder := range []string{"", t.TempDir()} {
		t.Setenv("GOCOVERDIR", folder)
		for _, result := range []error{nil, failure, port.ErrNotFound} {
			inner := &execRecorder{result: result}
			got := counted{inner}.Exec("/bin/workload", []string{"workload", "-x", "--", "y"})
			if got != result {
				t.Errorf("GOCOVERDIR=%q: result %v, want the wrapped process's %v", folder, got, result)
			}
			if inner.called != 1 || inner.path != "/bin/workload" || !slices.Equal(inner.argv, []string{"workload", "-x", "--", "y"}) {
				t.Errorf("GOCOVERDIR=%q: wrapped process saw %d calls %q %q", folder, inner.called, inner.path, inner.argv)
			}
		}
	}
}
