package features

import (
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

// recoverySurvivorSteps are ID-RECOVERY-38's: a worker that outlives both stop signals.
func (w *world) recoverySurvivorSteps(sc *godog.ScenarioContext) {
	sc.Step(`^a recovery fixture with a running worker that survives SIGTERM and SIGKILL$`, func() error {
		if err := w.recoverySeed("failed", "running ignoring SIGTERM", "unknown"); err != nil {
			return err
		}
		w.recoveryLocal.survivesKill = true
		return nil
	})
	sc.Step(`^stop is attempted, the worker then exits and a fresh process retries stop$`, func() error {
		l := w.recoveryLocal
		if err := w.recoveryTracedInvocation("stop", "--json", l.id); err != nil {
			return err
		}
		w.session.api.mu.Lock()
		l.beforeRequests = len(w.session.api.requests) // the first stop's own engine requests end here
		l.survivesKill = false
		w.session.api.recoveryExit(w.session.api.local[w.session.seedID])
		w.session.api.mu.Unlock()
		return w.recoveryTracedInvocation("stop", "--json", l.id)
	})
	sc.Step(`^the first stop sent SIGTERM then SIGKILL, removed nothing and returned recovery.temporary with exit 75$`, func() error {
		l := w.recoveryLocal
		if err := recoveryHasProblem(l.results[0], "recovery.temporary", 75); err != nil {
			return err
		}
		var signals []string
		for _, q := range w.session.api.requests[:l.beforeRequests] {
			if q.Method == "DELETE" && strings.HasPrefix(q.Path, "/containers/") {
				return fmt.Errorf("the first stop removed a worker that was still running")
			}
			if q.Method == "POST" && strings.HasSuffix(q.Path, "/kill") {
				signals = append(signals, strings.TrimPrefix(q.Query, "signal="))
			}
		}
		if strings.Join(signals, ",") != "SIGTERM,SIGKILL" {
			return fmt.Errorf("signals sent = %v, want SIGTERM then SIGKILL", signals)
		}
		return nil
	})
	sc.Step(`^the session stays discoverable as failed with pending cleanup and the exact stop retry$`, func() error {
		report, err := recoveryLocalReport(w.recoveryLocal.results[0], 75)
		if err != nil {
			return err
		}
		if len(report.Sessions) != 1 || report.Sessions[0].State != "failed" || report.Sessions[0].Cleanup != "unknown" {
			return fmt.Errorf("session after the first stop = %+v", report.Sessions)
		}
		if got := strings.Join(report.Sessions[0].Retry, " "); got != "itos container stop "+w.recoveryLocal.id {
			return fmt.Errorf("retry = %q", got)
		}
		return nil
	})
	sc.Step(`^the retry completes cleanup, removing the exited worker once and keeping its unknown workload exit$`, func() error {
		if _, err := w.recoveryLocalEntry(w.recoveryLocal.results[1], "stopped", "absent", "complete", "unknown"); err != nil {
			return err
		}
		removed := 0
		for _, q := range w.session.api.requests {
			if q.Method == "DELETE" && q.Path == "/containers/"+w.session.seedID {
				removed++
			}
		}
		if removed != 1 {
			return fmt.Errorf("worker removed %d times, want once", removed)
		}
		return w.recoveryLocalDurable()
	})
	w.recoveryStoppingSteps(sc)
	w.recoveryEarlyExitSteps(sc)
}

// recoveryEarlyExitSteps are ID-RECOVERY-40's: a worker seen running that exits on its own before
// stop's fresh observation ahead of its signal.
func (w *world) recoveryEarlyExitSteps(sc *godog.ScenarioContext) {
	sc.Step(`^a recovery fixture with a running worker that exits on its own after stop first observes it running$`, func() error {
		if err := w.recoverySeed("failed", "running", "unknown"); err != nil {
			return err
		}
		w.recoveryLocal.exitAfterInspection = 1
		return nil
	})
	sc.Step(`^stop is attempted once$`, func() error {
		return w.recoveryTracedInvocation("stop", "--json", w.recoveryLocal.id)
	})
	sc.Step(`^the engine saw no signal and exactly one removal of the worker's verified ID$`, func() error {
		removed := 0
		for _, q := range w.session.api.requests {
			if q.Method == "POST" && strings.HasSuffix(q.Path, "/kill") {
				return fmt.Errorf("stop signalled a worker that had already exited: %s", q.Query)
			}
			if q.Method == "DELETE" && q.Path == "/containers/"+w.session.seedID {
				removed++
			}
		}
		if removed != 1 {
			return fmt.Errorf("worker removed %d times, want once", removed)
		}
		return nil
	})
	sc.Step(`^stop completes cleanup durably with the workload exit unknown$`, func() error {
		if _, err := w.recoveryLocalEntry(w.recoveryLocal.results[0], "stopped", "absent", "complete", "unknown"); err != nil {
			return err
		}
		return w.recoveryLocalDurable()
	})
}

// recoveryStoppingSteps are ID-RECOVERY-39's: stop persists "stopping" before it signals or removes.
func (w *world) recoveryStoppingSteps(sc *godog.ScenarioContext) {
	sc.Step(`^a recovery fixture with a validated running worker whose first write of the stopping state fails$`, func() error {
		if err := w.recoverySeed("failed", "running", "unknown"); err != nil {
			return err
		}
		w.recoveryLocal.fault = "stopping file fsync"
		return nil
	})
	sc.Step(`^stop is attempted, the write fault is cleared and a fresh process retries stop$`, func() error {
		l := w.recoveryLocal
		if err := w.recoveryProbeInvoke("stop", l.id); err != nil {
			return err
		}
		w.session.api.mu.Lock()
		l.beforeRequests = len(w.session.api.requests) // the first stop's own engine requests end here
		w.session.api.mu.Unlock()
		l.fault = ""
		return w.recoveryProbeInvoke("stop", l.id)
	})
	sc.Step(`^the first stop returned recovery.temporary with exit 75 and the engine saw no signal and no removal$`, func() error {
		l := w.recoveryLocal
		if err := recoveryHasProblem(l.results[0], "recovery.temporary", 75); err != nil {
			return err
		}
		for _, q := range w.session.api.requests[:l.beforeRequests] {
			if q.Method == "DELETE" || (q.Method == "POST" && strings.HasSuffix(q.Path, "/kill")) {
				return fmt.Errorf("the first stop mutated the engine after failing to persist stopping: %s %s", q.Method, q.Path)
			}
		}
		return nil
	})
	sc.Step(`^the session stays failed with cleanup unknown and the exact stop retry$`, func() error {
		report, err := recoveryLocalReport(w.recoveryLocal.results[0], 75)
		if err != nil {
			return err
		}
		if len(report.Sessions) != 1 || report.Sessions[0].State != "failed" || report.Sessions[0].Cleanup != "unknown" {
			return fmt.Errorf("session after the first stop = %+v", report.Sessions)
		}
		if got := strings.Join(report.Sessions[0].Retry, " "); got != "itos container stop "+w.recoveryLocal.id {
			return fmt.Errorf("retry = %q", got)
		}
		return nil
	})
	sc.Step(`^the fresh stop signals SIGTERM once, removes the worker once and completes cleanup with the exit still unknown$`, func() error {
		if _, err := w.recoveryLocalEntry(w.recoveryLocal.results[1], "stopped", "absent", "complete", "unknown"); err != nil {
			return err
		}
		term, removed := 0, 0
		for _, q := range w.session.api.requests[w.recoveryLocal.beforeRequests:] {
			if q.Method == "POST" && strings.HasSuffix(q.Path, "/kill") && strings.Contains(q.Query, "SIGTERM") {
				term++
			}
			if q.Method == "DELETE" && q.Path == "/containers/"+w.session.seedID {
				removed++
			}
		}
		if term != 1 || removed != 1 {
			return fmt.Errorf("fresh stop sent SIGTERM %d times and removed %d, want once each", term, removed)
		}
		return w.recoveryLocalDurable()
	})
}
