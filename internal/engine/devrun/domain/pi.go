package domain

import "github.com/donvargax/itos-container/internal/engine/devrun/port"

// linkPiLogin makes pi's agent folder in the run's home, where auth.json is a link to the mounted
// login file, so pi writes the host's file in place and everything else it keeps ends with the run.
const linkPiLogin = `mkdir -p "$PI_CODING_AGENT_DIR" && ln -sfn ` + port.LoginTarget + ` "$PI_CODING_AGENT_DIR/auth.json"`

// withPiLogin is a composed configuration with the pi login file bound read-write at its target and
// the run's own agent folder named, replacing the project's and the caller's value: a link is never
// made in a folder either of them chose.
func withPiLogin(config map[string]any, file string) map[string]any {
	args, _ := config["runArgs"].([]any)
	config["runArgs"] = append(args, "--mount="+bind(file, port.LoginTarget))
	env, _ := config["remoteEnv"].(map[string]any)
	home, _ := env["HOME"].(string)
	env["PI_CODING_AGENT_DIR"] = home + "/.pi/agent"
	return config
}
