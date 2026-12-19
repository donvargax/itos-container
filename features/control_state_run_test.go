package features

import (
	"errors"

	"github.com/cucumber/godog"
)

// Run shares doctor's exposure classification but has no JSON mode, so its
// refusal is read from the plain diagnostic the person sees.
func (w *world) controlRunSteps(sc *godog.ScenarioContext) {
	sc.Step(`^P run created no engine resource and changed no control-state entry$`, func() error {
		f := w.control
		return errors.Join(f.unchanged(), f.inspectionOnly())
	})
}
