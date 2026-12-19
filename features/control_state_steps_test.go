package features

import (
	"errors"

	"github.com/cucumber/godog"
)

func (w *world) controlStateSteps(sc *godog.ScenarioContext) {
	w.controlRecordedSteps(sc)
	w.controlAccountSteps(sc)
	w.controlLockSteps(sc)
	w.controlBootstrapRaceSteps(sc)
	w.controlBootstrapSteps(sc)
	w.controlTrackingSteps(sc)
	w.controlPathSteps(sc)
	w.controlPublicationSteps(sc)
	w.controlAdmissionSteps(sc)
	w.controlNamespaceSteps(sc)
	w.controlDeviceSteps(sc)
	w.controlRunSteps(sc)
	w.controlEncodingSteps(sc)
	sc.Step(`^a control-state fixture with P approval "([^"]*)" and managed location "([^"]*)" relative to W on "([^"]*)"$`, w.controlSetup)
	sc.Step(`^the doctor invocation leaves all checkout control-state and outside-target entries unchanged$`, func() error { return w.control.unchanged() })
	sc.Step(`^neither doctor invocation mutates an engine or executes checkout code$`, func() error { return w.control.inspectionOnly() })
	sc.Step(`^P creates no managed directory location claim lock file or approval temp file and preserves any prior approval exactly$`, func() error {
		return errors.Join(w.control.unchanged(), w.control.p.approvalRecordUnchanged())
	})
}
