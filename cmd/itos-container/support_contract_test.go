package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	rundomain "github.com/donvargax/itos-container/internal/slices/run/domain"
	runport "github.com/donvargax/itos-container/internal/slices/run/port"
)

// writeSessionContract hands a probe's observations to the harness.
func writeSessionContract(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	// The parent precreates the files, so even umask 0777 leaves observations
	// readable. Product files do not use this observation channel.
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

// selectApproval is run's preflight with no inspection observer.
func selectApproval(a runport.Approval, snapshots ap.Snapshots) (ap.Durable, error) {
	return rundomain.PreflightObserved(context.Background(), a, snapshots, nil)
}
