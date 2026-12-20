package features

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The child is already joined, so Go cannot still be writing these files.
// Renaming within the scenario destination preserves measured bytes, including
// concurrent outline counters. Metadata with the same hash is identical.
func (p *recoveryProcess) exportCoverage() error {
	if p.coverageSource == "" {
		return nil
	}
	entries, err := os.ReadDir(p.coverageSource)
	if err != nil {
		return err
	}
	var metadata, counters bool
	for _, entry := range entries {
		meta := strings.HasPrefix(entry.Name(), "covmeta.")
		counter := strings.HasPrefix(entry.Name(), "covcounters.")
		if !entry.Type().IsRegular() || (!meta && !counter) {
			return fmt.Errorf("unexpected recovery coverage entry %q", entry.Name())
		}
		if err := os.Rename(filepath.Join(p.coverageSource, entry.Name()), filepath.Join(p.coverageDestination, entry.Name())); err != nil {
			return err
		}
		metadata = metadata || meta
		counters = counters || counter
	}
	// Some recovery assertions deliberately kill the controller. Preserve any
	// files it emitted, but require complete output only on normal test exit.
	if p.err == nil && p.exit == 0 && (!metadata || !counters) {
		return fmt.Errorf("recovery probe did not export both coverage metadata and counters")
	}
	if err := os.Remove(p.coverageSource); err != nil {
		return err
	}
	p.coverageSource = ""
	return nil
}

func TestRecoveryCoverageCleanup(t *testing.T) {
	for _, mode := range []string{"killed", "missing counters", "missing directory"} {
		t.Run(mode, func(t *testing.T) {
			source, destination := t.TempDir(), t.TempDir()
			p := &recoveryProcess{done: make(chan struct{}), coverageSource: source, coverageDestination: destination}
			p.cancel = func() { close(p.done) }
			if mode == "killed" {
				p.exit = 137
			}
			if mode == "missing directory" {
				if err := os.Remove(source); err != nil {
					t.Fatal(err)
				}
			}
			w := &world{recovery: &recoveryNative{processes: []*recoveryProcess{p}}}
			err := w.closeRecoveryNative()
			if (err == nil) != (mode == "killed") {
				t.Fatalf("%s cleanup error: %v", mode, err)
			}
			assertCoverageEntries(t, destination, nil)
		})
	}
}
