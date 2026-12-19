package features

import (
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) credentialApprovalHelpSteps(sc *godog.ScenarioContext) {
	sc.Step(`^approval help states "([^"]*)"$`, func(statement string) error {
		return w.credentialApprovalHelpContains(statement)
	})
	sc.Step(`^approval help does not state "([^"]*)"$`, func(statement string) error {
		if strings.Contains(strings.Join(strings.Fields(w.stdout), " "), statement) {
			return fmt.Errorf("approval help still states %q", statement)
		}
		return nil
	})
	sc.Step(`^approval help gives every specified credential disclosure and the version 3 delivery warning$`, func() error {
		return w.credentialApprovalHelpContains(credentialHelpDisclosure...)
	})
	sc.Step(`^approval help says credential and network grants require terminal review and refuse every fingerprint option$`, func() error {
		return w.credentialApprovalHelpContains(
			"Network or credential grants require the person at a real terminal; --fingerprint refuses.",
			"Bare approve without terminal stdin and stdout, or with JSON, refuses.",
		)
	})
	sc.Step(`^approval help retains the offline no-credential fingerprint route and unchanged-settings no-prompt rule$`, func() error {
		return w.credentialApprovalHelpContains(
			"Optional --fingerprint <value> approves only a matching offline grant without credentials and without a terminal.",
			"Approval is remembered until settings change; an unchanged approval does not ask again.",
		)
	})
	sc.Step(`^approval help says an unsandboxed host agent can fake a terminal and approval records what not who$`, func() error {
		return w.credentialApprovalHelpContains(
			"an agent on the host can approve offline settings through --fingerprint, or any settings through a faked terminal while unsandboxed.",
			"Approval records what was approved, not who.",
		)
	})
}

// credentialDisclosureEnvironment is the delivery line of a review on the devcontainer CLI path.
const credentialDisclosureEnvironment = "Run delivers an approved claude-token as the CLAUDE_CODE_OAUTH_TOKEN environment variable of the devcontainer exec calls, never as a file; it refuses github-token, because GitHub credentials stay on the host."

// The exposure and staging lines of a review on the devcontainer CLI path.
const (
	credentialDisclosureExposureEnvironment = "This profile grants credentials. The token's value will be readable by the workload as the CLAUDE_CODE_OAUTH_TOKEN environment variable; approval does not limit the token's provider permissions."
	credentialDisclosureStagingEnvironment  = "Each run reads the current source bytes when it starts and gives them only to the environment of the devcontainer exec calls, so lifecycle hooks that run during up see no token; the original source is never written."
)

// credentialHelpDisclosure is what approve's help says: every run delivers through the devcontainer
// CLI path, so the exposure, staging and delivery lines are the environment wording.
var credentialHelpDisclosure = []string{
	credentialDisclosureExposureEnvironment,
	credentialDisclosureStagingEnvironment,
	"Workload output and traffic are not redacted.",
	"The worker can send credential bytes to any allowed host.",
	"A refused hostname can contain credential bytes and is kept in proxy and host refusal logs; credential absence from those logs is not established.",
	credentialDisclosureEnvironment,
}

var credentialDisclosure = []string{
	"This profile grants credentials. Each listed file will be readable by the worker; approval does not limit the token's provider permissions.",
	"Each run copies the current source bytes to memory-backed staging, retains the copy for that worker, and drops it at teardown; the original source is never written.",
	"Workload output and traffic are not redacted.",
	"The worker can send credential bytes to any allowed host.",
	"A refused hostname can contain credential bytes and is kept in proxy and host refusal logs; credential absence from those logs is not established.",
	"Run delivers an approved claude-token as a read-only file at /run/itos-container/credentials/claude-token; it refuses github-token, because GitHub credentials stay on the host.",
}

// Help wrapping is presentation, not a different consent rule. Check complete
// statements after joining whitespace so COLUMNS cannot change their meaning.
func (w *world) credentialApprovalHelpContains(statements ...string) error {
	text := strings.Join(strings.Fields(w.stdout), " ")
	for _, statement := range statements {
		if !strings.Contains(text, statement) {
			return fmt.Errorf("approval help lacks consent statement %q", statement)
		}
	}
	return nil
}
