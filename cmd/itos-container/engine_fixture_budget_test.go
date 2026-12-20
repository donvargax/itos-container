package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/donvargax/itos-container/internal/cli"
	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	runcommand "github.com/donvargax/itos-container/internal/slices/run/command"
	runfake "github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

type fixtureStartupApproval struct{ *runfake.Approval }

func (a fixtureStartupApproval) InspectContext(ctx context.Context) ap.View {
	<-ctx.Done()
	return a.Inspect()
}

func (a fixtureStartupApproval) FreezeContext(_ context.Context, v ap.View) (ap.Frozen, ap.Failure) {
	return a.Freeze(v)
}

// Runs both normally and in the harness's engine product copy, where only the
// limits file differs (a build overlay would be ignored under -cover). The
// assertion goes through the real run command and shared-contract fakes, with no
// engine I/O.
func TestEngineFixtureBudgetContract(t *testing.T) {
	t.Logf("compiled budgets: call=%s startup=%s grace=%s", budget.CallDuration, budget.StartupDuration, budget.GraceDuration)
	synctest.Test(t, func(t *testing.T) {
		m := publicMemoryFixture(t)
		approval := &runfake.Approval{View: ap.View{Inspection: af.Ready(), Candidate: m.c, Record: ap.Record{Candidate: m.c, Generation: "1"}, Status: "matching"}}
		next := &runfake.Runner{}
		command := runcommand.CLI{Context: context.Background(), Approval: fixtureStartupApproval{approval}, Snapshots: &af.Snapshots{}, Runner: next, Args: []string{"--", "probe"}}
		var out, diagnostics bytes.Buffer
		start := time.Now()
		code := command.Run(&cli.UI{Stdout: &out, Stderr: &diagnostics, Classify: runcommand.Classify})
		if code != 75 || time.Since(start) != budget.StartupDuration || !strings.Contains(diagnostics.String(), "run.startup-timeout") {
			t.Fatalf("startup budget lost: exit %d, elapsed %s (want %s), diagnostic %s", code, time.Since(start), budget.StartupDuration, diagnostics.String())
		}
		if len(next.Argv) != 0 {
			t.Fatal("startup expiry reached the runner", next.Argv)
		}
	})
}
