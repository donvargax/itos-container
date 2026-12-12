package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
)

// coverageFolder is where a coverage-built product's counters go: GOCOVERDIR when this program
// was built with -cover and the folder is an absolute path, else "". The scenario harness sets it
// (T-131), so the egress proxy container, which runs this program, can write its counters to the
// same folder. No other build or run ever gets a folder, so a release never mounts a host path.
func coverageFolder(covered bool, folder string) string {
	if !covered || !filepath.IsAbs(folder) {
		return ""
	}
	return folder
}

// buildCoverage is the coverageFolder of a program whose build information is info.
func buildCoverage(info *debug.BuildInfo, known bool, folder string) string {
	covered := false
	if known {
		for _, setting := range info.Settings {
			covered = covered || setting.Key == "-cover" && setting.Value == "true"
		}
	}
	return coverageFolder(covered, folder)
}

// ownCoverage is the coverageFolder of this process.
func ownCoverage() string {
	info, known := debug.ReadBuildInfo()
	return buildCoverage(info, known, os.Getenv("GOCOVERDIR"))
}

// proxyContext is the context the egress proxy serves under. In a covered run a stop signal ends
// it, so the proxy exits normally and writes its counters, which a killed process does not; in
// every other run the proxy ignores the signal, as it always has.
func proxyContext(folder string) (context.Context, context.CancelFunc) {
	if folder == "" {
		return context.WithCancel(context.Background())
	}
	return signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
}
