package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestInitWritesItsCountersBeforeTheWorkloadReplacesIt: built with coverage and given GOCOVERDIR,
// the init leaves its counters there although execve ends it with no exit, and the workload still
// runs; built without coverage it writes nothing. Where Landlock ABI 9 is missing the init
// refuses before it would replace itself, so there is nothing to measure.
func TestInitWritesItsCountersBeforeTheWorkloadReplacesIt(t *testing.T) {
	if runtime.GOOS != "linux" || measureABI() < 9 {
		t.Skip("the init replaces itself only on a kernel with Landlock ABI 9")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	program, err := exec.LookPath("true")
	if err != nil {
		t.Fatal(err)
	}
	for _, covered := range []bool{true, false} {
		binary := filepath.Join(t.TempDir(), "init")
		args := []string{"build", "-trimpath", "-o", binary}
		if covered {
			args = append(args, "-cover", "-covermode=atomic")
		}
		build := exec.Command(goTool, append(args, ".")...)
		build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOCOVERDIR=")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
		folder := t.TempDir()
		code, _, stderr := runInit(t, binary, invocation{args: []string{"--", program}, env: []string{"GOCOVERDIR=" + folder}, dir: folder})
		if code != 0 || stderr != "" {
			t.Fatalf("covered=%v: init = %d, %q; want the workload's exit 0", covered, code, stderr)
		}
		entries, err := os.ReadDir(folder)
		if err != nil {
			t.Fatal(err)
		}
		var counters int
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "covcounters.") {
				counters++
			}
		}
		if covered && counters == 0 {
			t.Error("the covered init wrote no counters before replacing itself")
		}
		if !covered && len(entries) != 0 {
			t.Errorf("the plain init wrote %d files into GOCOVERDIR", len(entries))
		}
	}
}
