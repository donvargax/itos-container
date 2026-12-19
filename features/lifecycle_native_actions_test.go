package features

import (
	"time"
)

// The last repeated signal goes this long after cancellation. A grace timer it
// restarted fires no earlier than this plus the grace, which lifecycleSignals
// refuses a SIGKILL at.
const lifecycleLastRepeat = 4 * engineGraceBudget / 5

func lifecycleRepeatedSignals(p *recoveryProcess, cancelled time.Time, signal func(string), present func() bool) bool {
	// Inspect immediately after cancellation, while repeats keep their own
	// schedule. The independent observer already bounds its request to 5 s.
	// Its reply may arrive after grace: a running observation of this same,
	// never-restarted primary still proves it survived the earlier interval.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for _, item := range []struct {
			after  time.Duration
			signal string
		}{{engineGraceBudget / 5, "SIGINT"}, {lifecycleLastRepeat, "SIGTERM"}} {
			if !lifecycleUntil(p, cancelled.Add(item.after)) {
				break
			}
			signal(item.signal)
		}
	}()
	alive := present()
	<-done
	return alive
}

func lifecycleUntil(p *recoveryProcess, at time.Time) bool {
	timer := time.NewTimer(time.Until(at))
	defer timer.Stop()
	select {
	case <-p.done:
		return false
	case <-timer.C:
		return true
	}
}

type lifecycleQuietEvidence struct {
	elapsed time.Duration
	err     error
}
