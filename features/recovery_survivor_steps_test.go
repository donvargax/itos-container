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
}
