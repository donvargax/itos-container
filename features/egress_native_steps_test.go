package features

func (w *world) egressNativeSteps(sc lifecycleStepRegistrar) {

	w.egressIsolationSteps(sc)
	w.egressNativeAssertions(sc)
}
