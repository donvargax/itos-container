package features

// slice-100's steps for what the review and status say of a credential on the devcontainer CLI path
// (credentials-run.feature ID-CREDRUN-28, 29 and 31; credentials-approval.feature ID-CREDAPPROVAL-41).

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) slice100ReviewSteps(sc *godog.ScenarioContext) {
	sc.Step(`^its standard output has the credentials-only line of the "([^"]*)" grant with the env name "([^"]*)"$`, func(kind, name string) error {
		return w.slice100DoctorGrant(kind, " env: "+name)
	})
	sc.Step(`^its standard output has the credentials-only line of the "([^"]*)" grant shown as refused by run$`, func(kind string) error {
		return w.slice100DoctorGrant(kind, " refused by run, not delivered")
	})
	sc.Step(`^its standard output has no line that names "([^"]*)"$`, func(text string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.stdout, "\r", ""), "\n") {
			if strings.Contains(line, text) {
				return fmt.Errorf("a line of the standard output names %q: %q", text, line)
			}
		}
		return nil
	})
	sc.Step(`^the approve output has the whole line "([^"]*)"$`, func(want string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
			if line == want {
				return nil
			}
		}
		return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
	})
	sc.Step(`^the approve output has the credentials line of the claude-token grant with its source and the env name "([^"]*)" in place of a file target$`, func(name string) error {
		var grants []credentialGrant
		_ = json.Unmarshal(approvalJSON(w.approval.settings["credentials"]), &grants)
		for _, g := range grants {
			if g.Kind != "claude-token" {
				continue
			}
			want := "credentials: claude-token source=" + credentialApprovalEscape(string(approvalJSON(g.Source))) + " env=" + string(approvalJSON(name))
			for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
				if line == want {
					return nil
				}
			}
			return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
		}
		return fmt.Errorf("the request has no claude-token grant")
	})
	sc.Step(`^the approve output has no credentials line that names "([^"]*)"$`, func(text string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
			if strings.HasPrefix(line, "credentials:") && strings.Contains(line, text) {
				return fmt.Errorf("a credentials line names %q: %q", text, line)
			}
		}
		return nil
	})
	sc.Step(`^the approve output has no line that says "([^"]*)" or "([^"]*)"$`, func(first, second string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
			if strings.Contains(line, first) || strings.Contains(line, second) {
				return fmt.Errorf("the approve output says %q: %q", first+" / "+second, line)
			}
		}
		return nil
	})
	sc.Step(`^the approve output has the credentials line of the "([^"]*)" grant shown as refused by run$`, func(kind string) error {
		var grants []credentialGrant
		_ = json.Unmarshal(approvalJSON(w.approval.settings["credentials"]), &grants)
		for _, g := range grants {
			if g.Kind != kind {
				continue
			}
			want := "credentials: " + kind + " source=" + credentialApprovalEscape(string(approvalJSON(g.Source))) + " refused by run, not delivered"
			for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
				if line == want {
					return nil
				}
			}
			return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
		}
		return fmt.Errorf("the request has no %s grant", kind)
	})
	sc.Step(`^an independently seeded stopped credential session on "([^"]*)" with a claude-token frozen on the devcontainer CLI path$`, func(network string) error {
		if err := w.recoverySeed("stopped", "durable absent", "0"); err != nil {
			return err
		}
		if err := w.credentialApprovalSources(); err != nil {
			return err
		}
		if err := w.credentialApprovalRequest("claude", network); err != nil {
			return err
		}
		w.approval.settings["devcontainer"] = map[string]any{"configuration": map[string]any{}, "features": []any{}, "lock": nil}
		w.credentialApproval.frozen = approvalClone(w.approval.settings)
		if err := w.credentialApprovalReplaceSnapshot(w.approval.settings); err != nil {
			return err
		}
		return w.recoveryCapture()
	})
	sc.Step(`^plain credential status has the credentials line of the claude-token with its source and the env name "([^"]*)"$`, func(name string) error {
		var grants []credentialGrant
		_ = json.Unmarshal(approvalJSON(w.approval.settings["credentials"]), &grants)
		want := "credentials: claude-token source=" + credentialApprovalEscape(string(approvalJSON(grants[0].Source))) + " env=" + string(approvalJSON(name))
		return w.slice100StatusHas(want)
	})
	sc.Step(`^plain credential status has the whole line "([^"]*)"$`, func(want string) error { return w.slice100StatusHas(want) })
	sc.Step(`^plain credential status has no line that names "([^"]*)" or "([^"]*)"$`, func(first, second string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.approval.results[0].stdout, "\r", ""), "\n") {
			if strings.Contains(line, first) || strings.Contains(line, second) {
				return fmt.Errorf("plain status has a line naming %q or %q: %q", first, second, line)
			}
		}
		return nil
	})
}

// slice100StatusHas is whether the plain status result has the whole line.
func (w *world) slice100StatusHas(want string) error {
	if len(w.approval.results) == 0 {
		return fmt.Errorf("status was not run")
	}
	for _, line := range strings.Split(strings.ReplaceAll(w.approval.results[0].stdout, "\r", ""), "\n") {
		if line == want {
			return nil
		}
	}
	return fmt.Errorf("plain status has no line equal to %q\n%s", want, w.approval.results[0].stdout)
}

// slice100DoctorGrant is whether the credentials-only listing has, as a whole line, the grant of the
// kind with its source and the rest.
func (w *world) slice100DoctorGrant(kind, rest string) error {
	var grants []credentialGrant
	_ = json.Unmarshal(approvalJSON(w.approval.settings["credentials"]), &grants)
	for _, g := range grants {
		if g.Kind != kind {
			continue
		}
		want := kind + " source: " + g.Source + rest
		for _, line := range strings.Split(strings.ReplaceAll(w.stdout, "\r", ""), "\n") {
			if line == want {
				return nil
			}
		}
		return fmt.Errorf("the standard output has no line equal to %q\n%s", want, w.stdout)
	}
	return fmt.Errorf("the request has no %s grant", kind)
}
