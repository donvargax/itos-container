package features

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func (w *world) credentialRunSteps(sc lifecycleStepRegistrar) {
	w.claudeStandInSteps(sc)
	w.credentialRunRecoverySteps(sc)
	sc.Step(`^a CI Claude checkout with a private synthetic source and matching "([^"]*)" approval$`, w.credentialRunSingle)
	sc.Step(`^the cooperative credential probe and every marker detector have independent positive controls$`, w.credentialRunControls)
	sc.Step(`^the native fixture verification passed and JSON doctor reported every readiness check and (?:the|each) Claude source ready$`, w.credentialRunReady)

}

func (w *world) credentialRunSingle(network string) error {
	f, err := w.openCredentialRun()
	if err != nil {
		return err
	}
	p, err := w.credentialRunProject(network, true)
	if err != nil {
		return err
	}
	var child json.RawMessage
	if network == "allowlist" {
		child, err = f.setupEgress(p)
		if err != nil {
			return err
		}
	}
	p.sibling = filepath.Join(p.sourceDir, "claude-token-sibling")
	p.originalSibling, err = f.writeMarker(p.sibling, 0600)
	if err != nil {
		return err
	}
	p.siblingInfo, err = os.Lstat(p.sibling)
	if err != nil {
		return err
	}
	if err := p.plan([]string{p.source, p.sibling}, child); err != nil {
		return err
	}
	return f.ready()
}

func (w *world) credentialRunControls() error {
	f := w.credentialRun
	if err := f.positiveProbe(f.projects[0]); err != nil {
		return err
	}
	return f.positiveDetectors()
}
