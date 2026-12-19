package command

import (
	"fmt"
	"slices"
	"strings"

	"github.com/donvargax/itos-container/internal/cli"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

type credentialGrant struct {
	Kind   string `json:"kind"`
	Source string `json:"source"`
	Target string `json:"target"`
}

// requestedCredentials is empty when the effective root was refused before
// its policy could be read: no request is known then.
func requestedCredentials(result policy.Result) []policy.Credential {
	if result.Policy == nil {
		return nil
	}
	return result.Policy.Credentials
}

type credentialWarningReport struct {
	CredentialWarnings        []readiness.CredentialWarning `json:"credential_warnings,omitempty"`
	CredentialWarningsOmitted int                           `json:"credential_warnings_omitted,omitempty"`
}

func warningReport(w readiness.CredentialWarnings) credentialWarningReport {
	return credentialWarningReport{w.Values(), w.Omitted}
}

func printCredentialWarnings(ui *cli.UI, w readiness.CredentialWarnings) {
	for _, line := range readiness.CredentialWarningLines(w.Values(), w.Omitted, "is not checked") {
		ui.Line(line)
	}
}

func presentCredentials(ui *cli.UI, requests []policy.Credential, result readiness.CredentialResult, json bool) int {
	grants := make([]credentialGrant, 0, len(requests))
	for _, r := range requests {
		grants = append(grants, credentialGrant{r.Kind, r.Source, "/run/itos-container/credentials/" + r.Kind})
	}
	slices.SortFunc(grants, func(a, b credentialGrant) int { return strings.Compare(a.Kind, b.Kind) })
	problems := make([]readiness.Problem, 0, len(result.Issues))
	code := 0
	for _, issue := range result.Issues {
		p := credentialProblem(issue)
		problems = append(problems, p)
		code = max(code, p.Exit)
	}
	if json {
		ui.JSON(struct {
			Schema      int                 `json:"schema"`
			Scope       string              `json:"scope"`
			OK          bool                `json:"ok"`
			Problems    []readiness.Problem `json:"problems"`
			Credentials []credentialGrant   `json:"credentials"`
			credentialWarningReport
		}{1, "credentials", code == 0, problems, grants, warningReport(result.Warnings)})
	} else {
		_, _ = fmt.Fprintln(ui.Stdout, "Credentials only")
		for _, g := range grants {
			_, _ = fmt.Fprintf(ui.Stdout, "%s source: %s%s\n", g.Kind, printable(g.Source), delivery(g.Kind))
		}
		_, _ = fmt.Fprintln(ui.Stdout, "Credential contents, manifest, engine and approval were not checked")
	}
	for _, p := range problems {
		location := p.Rule
		if p.Path != nil {
			location = p.File + *p.Path
		}
		ui.Line(fmt.Sprintf("%s: %s; %s", printable(location), p.Message, p.Fix))
	}
	printCredentialWarnings(ui, result.Warnings)
	if line := result.ExtraFilesWarning(); line != "" {
		_, _ = fmt.Fprintln(ui.Stderr, line) // a warning line of its own, with no program name
	}
	return code
}

// delivery is what a run does with a grant of the kind: the claude-token is the environment variable
// of the exec calls on the devcontainer CLI path, which every run takes, an agy-login's or a
// codex-login's directory is mounted, the pi-login is the login file mounted read-write, and any other
// kind is refused.
// The JSON listing keeps the grant's canonical target, which the approval binds.
func delivery(kind string) string {
	switch kind {
	case "claude-token":
		return " env: CLAUDE_CODE_OAUTH_TOKEN"
	case "agy-login":
		return " directory: /run/itos-container/credentials/agy-login"
	}
	if kind == policy.CodexLoginKind {
		return " directory mounted read-write at /run/itos-container/credentials/codex-login"
	}
	if kind == "pi-login" {
		return " target: /run/itos-container/credentials/pi-login read-write"
	}
	return " refused by run, not delivered"
}

func credentialProblem(issue readiness.CredentialIssue) readiness.Problem {
	return readiness.CredentialDiagnostic(issue)
}
