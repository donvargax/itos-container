//go:build unix

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestResultFIFOChild is the child of TestAnInterruptEndsARunBlockedOnItsResultPath: the real run
// entry, with the real signal capture, on arguments the parent gives.
func TestResultFIFOChild(t *testing.T) {
	path := os.Getenv("SLICE_107_FIFO")
	if path == "" {
		t.Skip("slice-107 interrupt subprocess only")
	}
	os.Exit(run([]string{"run", "--result", path, "--", "probe"}, os.Stdin, os.Stdout, os.Stderr))
}

// A result path that is a FIFO with no reader blocks its open for good. A host signal must still
// end the run (exit 130), as it ends every other wait, and nothing is written.
func TestAnInterruptEndsARunBlockedOnItsResultPath(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "result.fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestResultFIFOChild$")
	child.Env = append(os.Environ(), "SLICE_107_FIFO="+fifo)
	var stderr bytes.Buffer
	child.Stderr = &stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	time.Sleep(2 * time.Second)
	_ = child.Process.Signal(os.Interrupt)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = child.Process.Kill()
		<-done
		t.Fatalf("the run did not end after SIGINT; stderr %q", stderr.String())
	}
	if code := child.ProcessState.ExitCode(); code != 130 {
		t.Errorf("exit %d, want 130; stderr %q", code, stderr.String())
	}
}
