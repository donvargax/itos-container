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
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/slices/doctor/inspection"
	command "github.com/donvargax/itos-container/internal/slices/run/command"
	rf "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

// latePin is the product's checkout whose pin returns only once the
// invocation's deadline has passed, before any timer has reported it.
type latePin struct {
	readiness.Checkout
	at     time.Time
	closed chan struct{}
}

func (l latePin) Pin(root string) readiness.Failure {
	defer func() { time.Sleep(time.Until(l.at)) }()
	return l.Checkout.Pin(root)
}

func (l latePin) Close() {
	l.Checkout.Close()
	l.closed <- struct{}{}
}

// unreportedDeadline is a context with one deadline and no timer behind it:
// cancellation arrives only when the test delivers it.
type unreportedDeadline struct {
	context.Context
	at time.Time
}

func (d unreportedDeadline) Deadline() (time.Time, bool) { return d.at, true }

// stalledPin is the product's checkout whose pin does not return until the test
// lets it, as on a filesystem that stops answering.
type stalledPin struct {
	readiness.Checkout
	release, closed chan struct{}
}

func (s stalledPin) Pin(root string) readiness.Failure {
	<-s.release
	return s.Checkout.Pin(root)
}

func (s stalledPin) Close() {
	s.Checkout.Close()
	s.closed <- struct{}{}
}

// Only a go test subprocess can enter this assembly, never a product flag.
func TestStalledCheckoutPinContractProbe(t *testing.T) {
	path := os.Getenv("T121_PIN_OUTPUT")
	if path == "" {
		t.Skip("feature contract subprocess only")
	}
	service, _ := approvalServices("run", strings.NewReader(""), &strings.Builder{}, &strings.Builder{})
	source := service.Readiness.(inspection.Readiness)
	product, closed, release := source.Inspector.Checkout, make(chan struct{}, 1), make(chan struct{})
	source.Inspector.Checkout = stalledPin{product, release, closed}
	var invocation context.Context
	notify := func() {}
	if os.Getenv("T121_PIN_MODE") == "late" {
		// Ahead of every call limit, so no call starts a timer of its own.
		at := time.Now().Add(5 * time.Second)
		source.Inspector.Checkout = latePin{product, at, closed}
		parent, cancel := context.WithCancelCause(context.Background())
		defer cancel(nil)
		invocation = unreportedDeadline{parent, at}
		// The timer's notification follows once the inspection has returned.
		notify = func() { cancel(budget.Failure{Phase: "startup"}) }
	}
	service.Readiness = source
	runner := &rf.Runner{}
	run := command.CLI{
		Context:   invocation,
		Approval:  lateNotification{approval.Preflight{Service: service, Local: service.Readiness.(ap.StagedReadiness), Canonical: canonical.JSON{}}, notify},
		Snapshots: &af.Snapshots{}, Runner: runner, Args: []string{"--", "probe"},
	}
	var stdout, stderr strings.Builder
	code := run.Run(&cli.UI{Stdout: &stdout, Stderr: &stderr, Classify: command.Classify})
	close(release)
	released := false
	select {
	case <-closed:
		released = true
	case <-time.After(5 * time.Second):
	}
	data, err := json.Marshal(map[string]any{"exit": code, "stdout": stdout.String(), "stderr": stderr.String(),
		"released": released, "launched": len(runner.Argv) != 0})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
