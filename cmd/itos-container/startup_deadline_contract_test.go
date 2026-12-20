package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/cli"
	"github.com/donvargax/itos-container/internal/engine/approval/canonical"
	approval "github.com/donvargax/itos-container/internal/engine/approval/domain"
	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
	command "github.com/donvargax/itos-container/internal/slices/run/command"
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

// reachedDeadline is a context whose deadline has passed while its cancellation
// has not arrived yet, which a late timer shows the controller for an instant.
type reachedDeadline struct{ context.Context }

func (reachedDeadline) Deadline() (time.Time, bool) { return time.Unix(0, 0), true }

type countedHost struct {
	*af.Host
	observations *int
}

func (h countedHost) Identity() (string, string) { *h.observations++; return h.Host.Identity() }

// lateNotification delivers the deadline's cancellation once the inspection has
// returned, with the cause the startup timer itself would have given.
type lateNotification struct {
	approval.Preflight
	notify func()
}

func (n lateNotification) InspectContext(ctx context.Context) ap.View {
	view := n.Preflight.InspectContext(ctx)
	n.notify()
	return view
}

// Only a go test subprocess can enter this assembly, never a product flag.
func TestStartupDeadlineContractProbe(t *testing.T) {
	path := os.Getenv("T121_DEADLINE_OUTPUT")
	if path == "" {
		t.Skip("feature contract subprocess only")
	}
	parent, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	if signal := os.Getenv("T121_DEADLINE_SIGNAL"); signal != "" {
		cancel(session.Interrupt{Signal: signal})
	}
	input := &runContractInput{result: af.Ready()}
	store, snapshots, runner := &af.Store{}, &af.Snapshots{}, &rf.Runner{}
	observed := 0
	host := countedHost{&af.Host{UID: "1000", GID: "1000", Stamp: "socket"}, &observed}
	service := approval.Service{Readiness: input, Host: host, Codec: canonical.JSON{}, Store: store}
	preflight := lateNotification{approval.Preflight{Service: service, Local: input, Canonical: canonical.JSON{}},
		func() { cancel(budget.Failure{Phase: "startup"}) }}
	run := command.CLI{Context: reachedDeadline{parent}, Approval: preflight,
		Snapshots: snapshots, Runner: runner, Args: []string{"--", "probe"}}
	var stdout, stderr strings.Builder
	code := run.Run(&cli.UI{Stdout: &stdout, Stderr: &stderr, Classify: command.Classify})
	data, err := json.Marshal(map[string]any{"exit": code, "stdout": stdout.String(), "stderr": stderr.String(),
		"observations": observed + input.reads + input.engines, "snapshots": len(snapshots.Values), "launched": len(runner.Argv) != 0})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
