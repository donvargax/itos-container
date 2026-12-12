//go:build !windows

package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

func TestACoveredProxyEndsOnAStopSignalAndAnotherProxyDoesNotListen(t *testing.T) {
	ctx, stop := proxyContext("/run/cover")
	defer stop()
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("a covered proxy did not end on SIGTERM")
	}
	plain, stopPlain := proxyContext("")
	if plain.Err() != nil {
		t.Fatal("a proxy outside a covered run is already ended")
	}
	stopPlain()
	if plain.Err() == nil {
		t.Error("stopping a proxy's context did not end it")
	}
}
