package domain

import "github.com/donvargax/itos-container/internal/engine/devrun/port"

// codexHome makes CODEX_HOME in the run's tmpfs home: auth.json is a link to the mounted login, so
// Codex saves a refreshed login beside the target, and config.toml turns off Codex's own sandbox
// (the container is the sandbox), update check, analytics and plugins and stores the login in the
// file. It sets no approval policy. Both names are removed first, so nothing a lifecycle hook left
// there is written through.
const codexHome = `mkdir -p "$CODEX_HOME" && cd "$CODEX_HOME" && rm -f auth.json config.toml && ln -s ` +
	port.CodexLoginTarget + `/auth.json auth.json && printf '%s\n' ` +
	`'sandbox_mode = "danger-full-access"' 'check_for_update_on_startup = false' 'cli_auth_credentials_store = "file"' ` +
	`'[analytics]' 'enabled = false' '[features]' 'plugins = false' >config.toml`

// WithCodexLogin adds to a composed configuration the host directory of the login, bound read-write,
// and CODEX_HOME in the run's home, over any value the project wrote or the caller passed, so
// nothing is written into a directory a caller mounted.
func WithCodexLogin(config map[string]any, login string) map[string]any {
	remoteEnv, _ := config["remoteEnv"].(map[string]any)
	userHome, _ := remoteEnv["HOME"].(string)
	remoteEnv["CODEX_HOME"] = userHome + "/.codex"
	args, _ := config["runArgs"].([]any)
	config["runArgs"] = append(args, "--mount="+bind(login, port.CodexLoginTarget))
	return config
}
