package port

import (
	"context"
	terminal "github.com/donvargax/itos-container/internal/engine/terminal/port"
	"time"
)

const (
	IsolationUnverified Outcome = "isolation-unverified"
	IsolationInspection Outcome = "isolation-inspection"
	ExecutionFailed     Outcome = "execution-unavailable"
	EnvironmentMissing  Outcome = "engine-environment-missing"
	CallTimeout         Outcome = "call-timeout"
	StartupTimeout      Outcome = "startup-timeout"
	TeardownTimeout     Outcome = "teardown-timeout"
	// UpFailed and CheckFailed end a run through the devcontainer CLI before its command starts.
	UpFailed Outcome = "up-failed"
	// ConfigurationInvalid is an approved configuration that the run cannot give the engine as it is
	// approved, found before anything was started and reported with the way on.
	ConfigurationInvalid Outcome = "invalid"
	CheckFailed          Outcome = "check-failed"
	StreamTimeout        Outcome = "stream-timeout"
	EngineLost           Outcome = "engine-lost"
	TerminalDisconnected Outcome = "terminal-disconnected"
	TerminalUnavailable  Outcome = "terminal-unavailable"
	TerminalResize       Outcome = "terminal-resize"
	TerminalRestore      Outcome = "terminal-restore"
)

// Streams carry deliberate workload bytes, never controller diagnostics.
type Reader interface{ Read([]byte) (int, error) }
type Writer interface{ Write([]byte) (int, error) }
type Streams struct {
	Terminal terminal.Lease
	In       Reader
	Out, Err Writer
}

type RunResult struct {
	HomeID          string
	Restore         Outcome
	MountDiagnostic MountDiagnostic
	Stream          Outcome
	// Teardown retains a cleanup deadline failure separately from the run cause.
	Teardown  Outcome
	Operation string
	Result
	Exit    int
	Exited  bool
	Signal  string
	Started bool
	// Deadline bounds diagnostic delivery as part of the original teardown.
	Deadline time.Time
}

// RunEngine is deliberately separate from slice-9's unstarted-only capability.
type RunEngine interface {
	OpenRun(context.Context, Binding) (RunConnection, Outcome)
}
type RunConnection interface {
	Connection
	AnchorConnection
	EgressConnection
	Wait(context.Context, string) (int, Outcome)
	Signal(context.Context, string, string) Outcome
	RemoveRun(context.Context, string)
}

// Interrupt carries the first host signal without exposing OS types to domains.
type Interrupt struct{ Signal string }

func (Interrupt) Error() string { return "foreground interrupted" }
