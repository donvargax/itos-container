package domain

import "github.com/donvargax/itos-container/internal/engine/devrun/port"

// antigravityLink leads agy's data directory in the run's home to the mounted one, since no flag or
// variable of agy names it. A link or an empty directory there is replaced. A file, or a directory
// that holds anything, is left as it is and fails the check, so neither is deleted.
const antigravityLink = `dir="$HOME/.gemini"; link="$dir/antigravity-cli"
mkdir -p "$dir" && { [ -L "$link" ] || [ ! -e "$link" ] || rmdir "$link"; } && ln -sfn ` + port.AntigravityTarget + ` "$link"`

// antigravity binds the approved data directory read-write into the generated configuration and
// gives the check that runs before the command: the link to it, or plain "true" without the grant.
func antigravity(plan port.Plan, config map[string]any) []string {
	if plan.AntigravityData == "" {
		return []string{"true"}
	}
	args, _ := config["runArgs"].([]any)
	config["runArgs"] = append(args, "--mount="+bind(plan.AntigravityData, port.AntigravityTarget))
	return []string{"sh", "-c", antigravityLink}
}
