package features

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestIsolationRouteAttempts(t *testing.T) {
	// Compile only the scheduler and its in-memory clients, on every platform.
	// The native probe and its real network clients never execute on the host.
	files := []string{"testdata/slice-14/route_attempts.go", "testdata/slice-14/route_attempts_test.go"}
	// Reads in the child process alone do not invalidate the outer test cache.
	for _, path := range files {
		if _, err := os.ReadFile(path); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append([]string{"test", "-count=1"}, files...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("route attempt scheduling regressions: %v\n%s", err, out)
	}
}
