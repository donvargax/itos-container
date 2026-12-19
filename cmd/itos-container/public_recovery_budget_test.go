package main

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// These cases run through the scenario subprocess while red. They exercise
// production command, registry and record adapters with a controlled clock.
func TestPublicRecoveryBudgetRegressions(t *testing.T) {
	t.Run("SIGTERM deadline", func(t *testing.T) { publicRecoveryTerminationDeadline(t, false) })
	t.Run("SIGKILL deadline", func(t *testing.T) { publicRecoveryTerminationDeadline(t, true) })
}

func publicRecoveryTerminationDeadline(t *testing.T, kill bool) {
	synctest.Test(t, func(t *testing.T) {
		m := publicMemoryFixture(t)
		id, worker := m.seed("a")
		o := m.e.Resources[worker]
		o.Status, o.Running, o.Started, o.PID = "running", true, true, 123
		m.e.Resources[worker] = o
		m.e.WaitUntilCancel, m.e.IgnoreSignal = true, true
		files := m.files.Sessions[m.index().Project+"/"+id]
		locked, f := m.files.Open(context.Background(), m.index(), id, false)
		if f != "" || locked == nil {
			t.Fatal(f)
		}
		lockTime := 25 * time.Second
		if kill {
			lockTime = 15 * time.Second
		}
		go func() {
			time.Sleep(lockTime)
			locked.Close()
		}()
		waits, writes := 0, 0
		var progress []byte
		observed := make(chan struct{})
		wantWaits := 1
		if kill {
			wantWaits = 2
		}
		m.e.After = func(event string) {
			if event != "wait" {
				return
			}
			waits++
			if waits == wantWaits {
				defer close(observed)
			}
			progress, writes = bytes.Clone(files.Data), len(m.files.Events)
			if kill && waits == 2 {
				// SIGKILL has been requested but its wait response stalls through
				// the last five seconds of the original stop budget.
				time.Sleep(5 * time.Second)
				synctest.Wait()
			}
		}
		start := time.Now()
		r := publicMemoryCommand(t, m.service(), "stop", id, 75)
		elapsed := time.Since(start)
		// The bounded controller can return before the abandoned fake wait.
		// Preserve its return time, then join the callback and settle the adapter
		// before reading its observations or reconfiguring a fresh retry.
		<-observed
		synctest.Wait()
		if elapsed != 30*time.Second || len(r.Problems) != 1 || r.Problems[0].Rule != "recovery.temporary" || len(r.Sessions) != 1 {
			t.Fatal("termination lost its original deadline or temporary cause", r, elapsed)
		}
		e := r.Sessions[0]
		if e.State != "failed" || e.Resource != "unknown" || e.Cleanup != "unknown" || e.WorkloadExit != nil || !slices.Equal(e.Retry, []string{"itos", "container", "stop", id}) {
			t.Fatal("termination timeout invented completion or lost the retry", e)
		}
		if waits != wantWaits || !slices.Contains(m.e.Events, "SIGTERM") || slices.Contains(m.e.Events, "SIGKILL") != kill ||
			!bytes.Equal(progress, files.Data) || writes != len(m.files.Events) || len(m.e.Resources) != 1 {
			t.Fatal("termination exceeded its budget or lost owned progress", m.e.Events, waits, m.files.Events)
		}
		m.e.After, m.e.WaitUntilCancel, m.e.IgnoreSignal = nil, false, false
		r = publicMemoryCommand(t, m.service(), "stop", id, 0)
		if len(r.Sessions) != 1 || r.Sessions[0].Cleanup != "complete" || r.Sessions[0].WorkloadExit != nil || len(m.e.Resources) != 0 {
			t.Fatal("termination timeout lost safe retry authority", r)
		}
	})
}
