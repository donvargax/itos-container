package domain

import "time"

// These fixed product limits have no runtime configuration. The native scenario
// harness substitutes this file at build time in its disposable test binary.
const (
	CallDuration    = 10 * time.Second
	StartupDuration = 120 * time.Second
	GraceDuration   = 10 * time.Second
	// UpDuration bounds devcontainer up alone: it builds or pulls, which a cold build
	// measured at 203 to 235 seconds. The owner settled it on 2026-12-08 (docs/charter.md).
	UpDuration = 600 * time.Second
)
