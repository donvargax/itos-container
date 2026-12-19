package port

const CredentialExposure = "This profile grants credentials. Each listed file will be readable by the worker; approval does not limit the token's provider permissions."
const CredentialStaging = "Each run copies the current source bytes to memory-backed staging, retains the copy for that worker, and drops it at teardown; the original source is never written." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential
const CredentialOutput = "Workload output and traffic are not redacted."
const CredentialNetwork = "The worker can send credential bytes to any allowed host."
const CredentialLogs = "A refused hostname can contain credential bytes and is kept in proxy and host refusal logs; credential absence from those logs is not established."
const CredentialGate = "Run delivers an approved claude-token as a read-only file at /run/itos-container/credentials/claude-token; it refuses github-token, because GitHub credentials stay on the host." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential

// CredentialGateEnvironment is CredentialGate for a run on the devcontainer CLI path, where the
// token is an environment variable of the CLI's calls and never a file.
const CredentialGateEnvironment = "Run delivers an approved claude-token as the CLAUDE_CODE_OAUTH_TOKEN environment variable of the devcontainer exec calls, never as a file; it refuses github-token, because GitHub credentials stay on the host." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential

// CredentialExposureEnvironment and CredentialStagingEnvironment are CredentialExposure and
// CredentialStaging for a run on the devcontainer CLI path, which makes no file: the run reads the
// source when it starts and gives the value only to the environment of the CLI's exec calls.
const CredentialExposureEnvironment = "This profile grants credentials. The token's value will be readable by the workload as the CLAUDE_CODE_OAUTH_TOKEN environment variable; approval does not limit the token's provider permissions."
const CredentialStagingEnvironment = "Each run reads the current source bytes when it starts and gives them only to the environment of the devcontainer exec calls, so lifecycle hooks that run during up see no token; the original source is never written." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential

// CodexLoginShared is what the review says of a codex-login grant.
const CodexLoginShared = "The Codex login is shared, not copied: its directory is mounted read-write, so the workload can read, use, replace or delete the login and any other file there; approval does not limit the login's provider permissions." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential

// CredentialExposurePi says what a pi-login grant exposes: the login file itself is the worker's.
const CredentialExposurePi = "The pi login file is shared, not copied: it is mounted read-write and holds the login of every provider pi is signed in to, so the workload can read, use, replace or empty all of them; approval does not limit their permissions." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential

// CredentialGatePi is CredentialGateEnvironment for a run whose only delivered grant is pi-login.
const CredentialGatePi = "Run delivers an approved pi-login as the shared pi login file; it refuses github-token, because GitHub credentials stay on the host." //nolint:gosec // G101: a disclosure sentence shown to the person, not a credential

// CredentialHelp previews the prospective delivery and exposure limits of a run, which always
// delivers a token through the devcontainer CLI path.
func CredentialHelp() string {
	return "\nProspective credential delivery limits:\n" + CredentialExposureEnvironment + "\n" + CredentialStagingEnvironment + "\n" + CredentialOutput + "\n\nAllowlist credential profiles additionally have these limits:\n" + CredentialNetwork + "\n" + CredentialLogs + "\n\n" + CredentialGateEnvironment + "\n"
}
