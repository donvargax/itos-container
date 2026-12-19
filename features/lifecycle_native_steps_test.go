package features

import (
	"errors"
)

type lifecycleStepRegistrar interface {
	Step(expression, function any)
}

// Native cases stay @wip until coordinator evidence; verified earlier-slice
// regressions are live. No Given invokes a command or supplies a result.
func (w *world) lifecycleNativeSteps(sc lifecycleStepRegistrar) {

}

func (w *world) lifecycleQuietVerified() error {
	l := w.lifecycle
	if l.condition != "quiet workload and stdin" {
		if l.quiet == nil || l.quiet.elapsed < engineQuietInterval {
			return errors.New("same-path quiet control did not run")
		}
		return l.quiet.err
	}
	if l.ready.IsZero() || l.signalled.Sub(l.ready) < engineQuietInterval {
		return errors.New("quiet work did not remain live beyond call and startup durations")
	}
	return l.err
}
