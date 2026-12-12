package main

import (
	"os"
	"runtime/coverage"

	"github.com/donvargax/itos-container/internal/slices/workerinit/port"
)

// counted writes this program's coverage counters before it replaces itself, since execve ends
// the process with no exit that would write them (T-131). Only a coverage build with GOCOVERDIR
// set has counters to write; any other run writes nothing and the workload starts as before.
type counted struct{ port.Process }

func (c counted) Exec(path string, argv []string) error {
	if folder := os.Getenv("GOCOVERDIR"); folder != "" {
		// A build without coverage, or one in a mode but atomic, answers an error and writes
		// nothing: no counters, no loss. The scenario harness builds its binaries atomic.
		_ = coverage.WriteCountersDir(folder)
	}
	return c.Process.Exec(path, argv)
}
