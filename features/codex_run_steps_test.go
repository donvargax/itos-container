package features

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	codexLoginTarget     = "/run/itos-container/codex-login"
	codexLoginDisclosure = "Run binds the directory of an approved codex-auth file read-write at /run/itos-container/codex-login instead of copying it; the worker can read, change and replace every file in that directory, and its changes reach the host."
	codexWarningRule     = "credential.codex_login"
)

func (w *world) codexRunSteps(sc lifecycleStepRegistrar) {
	w.codexRunLocalSteps(sc)
	w.codexRunNativeSteps(sc)
}

func (w *world) codexRunLocalSteps(sc lifecycleStepRegistrar) {
	sc.Step(`^the codex-a login directory also holds "([^"]*)"$`, w.codexLoginHolds)
	sc.Step(`^its JSON Codex login warnings are "([^"]*)"$`, w.codexJSONWarnings)
	sc.Step(`^its error output has the Codex login warning line for "([^"]*)"$`, w.codexPlainWarning)
	sc.Step(`^the credential review shows each grant, the Codex login directory and the Codex disclosure before one y/N prompt$`, w.codexReview)
}

func (w *world) codexExpectedWarnings(warning string) ([]string, error) {
	switch warning {
	case "none":
		return nil, nil
	case "the codex-a login directory":
		return []string{filepath.Dir(w.credentials.paths["codex-a"])}, nil
	}
	return nil, fmt.Errorf("unknown Codex login warning %q", warning)
}

func (w *world) codexJSONWarnings(warning string) error {
	want, err := w.codexExpectedWarnings(warning)
	if err != nil {
		return err
	}
	object, err := w.json()
	if err != nil {
		return err
	}
	raw, present := object["codex_login_warnings"]
	if len(want) == 0 {
		if present {
			return fmt.Errorf("doctor reported Codex login warnings for a directory holding only the login\n%s", w.report())
		}
		return nil
	}
	list, _ := raw.([]any)
	if !present || len(list) != len(want) {
		return fmt.Errorf("doctor did not report exactly the Codex login warning\n%s", w.report())
	}
	for i, entry := range list {
		item := object2(entry)
		if len(item) != 2 || item["rule"] != codexWarningRule || item["path"] != want[i] {
			return fmt.Errorf("Codex login warning differs: %v", entry)
		}
	}
	return nil
}

func object2(value any) map[string]any {
	result, _ := value.(map[string]any)
	return result
}

func (w *world) codexPlainWarning(warning string) error {
	want, err := w.codexExpectedWarnings(warning)
	if err != nil {
		return err
	}
	var lines []string
	for _, line := range strings.Split(w.stderr, "\n") {
		if strings.Contains(line, codexWarningRule) {
			lines = append(lines, line)
		}
	}
	var expected []string
	for _, path := range want {
		expected = append(expected, "itos-container: warning "+codexWarningRule+" "+strconv.Quote(path)+": the Codex login directory holds more than its login file, and run binds all of it read-write")
	}
	if !slices.Equal(lines, expected) {
		return fmt.Errorf("plain doctor Codex login warning lines differ: %q, want %q", lines, expected)
	}
	return nil
}

// codexRestriction is the profile's restriction text for the request.
func (w *world) codexRestriction() string {
	mount := "checkout-only host directory mount at /workspace plus the read-write Codex login directory at " + codexLoginTarget
	if len(w.credentialApproval.grants) > 1 {
		mount = "checkout-only host directory mount at /workspace plus read-only credential files under /run/itos-container/credentials and the read-write Codex login directory at " + codexLoginTarget
	}
	return w.approval.settings["profile"].(string) + ": " + mount + "; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; no ports or hooks; ephemeral tmpfs; pids limit 4096"
}

func (w *world) codexReview() error {
	text, err := w.approvalBeforePrompt()
	if err != nil {
		return err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var want []string
	want = append(want, w.codexRestriction())
	grants := slices.Clone(w.credentialApproval.grants)
	slices.SortFunc(grants, func(a, b credentialGrant) int { return strings.Compare(a.Kind, b.Kind) })
	staged := false
	for _, g := range grants {
		target := "/run/itos-container/credentials/" + g.Kind
		staged = staged || g.Kind != "codex-auth"
		if g.Kind == "codex-auth" {
			target = codexLoginTarget
		}
		want = append(want, "credentials: "+g.Kind+" source="+credentialApprovalEscape(string(approvalJSON(g.Source)))+" target="+string(approvalJSON(target)))
		if g.Kind == "codex-auth" {
			want = append(want, "credentials: codex-auth directory="+credentialApprovalEscape(string(approvalJSON(filepath.Dir(g.Source))))+" read-write")
		}
	}
	want = append(want, credentialDisclosure[0])
	if staged {
		want = append(want, credentialDisclosure[1])
	} else if strings.Contains(text, credentialDisclosure[1]) {
		return fmt.Errorf("a Codex-only review claims staging")
	}
	want = append(want, codexLoginDisclosure, credentialDisclosure[2], credentialDisclosure[5])
	rest := text
	for _, line := range want {
		_, after, ok := strings.Cut(rest, line+"\n")
		if !ok {
			return fmt.Errorf("review lacks ordered line %q\n%s", line, w.report())
		}
		rest = after
	}
	return nil
}
