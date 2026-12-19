package features

// The steps the pi rows (slice-117) word like the Codex (slice-109) and Antigravity (slice-118) rows.
// Each is registered once, and a row that laid out pi's agent folder gets pi's assertion.

import "github.com/cucumber/godog"

func (w *world) harnessSteps(sc *godog.ScenarioContext) {
	w.loginSteps(sc)
	w.slice117Steps(sc)
	pi := func() bool { return w.slice117World != nil }
	either := func(codex, ofPi func() error) func() error {
		return func() error {
			if pi() {
				return ofPi()
			}
			return codex()
		}
	}
	sc.Step(`^its remoteEnv set "([^"]*)" to the run's home followed by "([^"]*)"$`, w.sharedRemoteEnv)
	sc.Step(`^no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login$`, either(w.loginNoBytes, w.slice117NoLoginBytes))
	sc.Step(`^the checkout's devcontainer\.json lists the features "([^"]*)"$`, func(listed string) error {
		if pi() {
			return w.slice117ListsFeatures(listed)
		}
		return w.slice109ListsFeatures(listed)
	})
	sc.Step(`^the checkout holds no file of the install$`, either(w.loginNoInstallFile, w.slice117NoInstallFile))
	sc.Step(`^no image the CLI built, no label and no inspect of the container held a byte of either login$`, either(w.slice109NoLoginInImages, w.slice117NoLoginInImages))
}
