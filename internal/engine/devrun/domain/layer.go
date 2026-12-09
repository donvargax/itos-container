package domain

import "strings"

// scratch are the options of the tmpfs a command writes to: Docker's default is noexec, which
// stops go test, go run and anything else that runs a temporary binary, so execution is allowed
// there while set-user-ID files and device nodes stay refused.
const scratch = "rw,exec,nosuid,nodev,mode=1777"

// layer is what the product adds to the project's runArgs: every capability
// dropped, no new privileges, a pids limit, a read-only root, no network, and
// tmpfs mounts for the places the CLI and its lifecycle commands write.
func layer(home string) []any {
	return []any{
		"--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=4096", "--read-only", "--network=none",
		"--tmpfs=/tmp:" + scratch, "--tmpfs=/var/devcontainer", "--tmpfs=" + home + ":" + scratch,
	}
}

// Compose is the project's configuration with the product's layer added to runArgs
// and mounts and nothing else changed: every key the project wrote stays, since the
// approval covered it. environment is the empty file mounted at /etc/environment,
// which the CLI appends the merged containerEnv to and cannot write to a read-only root.
// user is the approved host user and group as "uid:gid", which the container and every
// command run as: a bare numeric user has no passwd entry, so docker would give it group 0.
// checkout is bound at /workspace, and workspace, the approved folder under it, is where the
// command works: the CLI otherwise mounts the checkout at /workspaces/<name> whatever
// workspaceFolder says. HOME is the tmpfs home the run mounts, as a user with no passwd entry
// would have the read-only root.
func Compose(project map[string]any, environment, user, checkout, workspace string) map[string]any {
	out := make(map[string]any, len(project)+8)
	for key, value := range project {
		out[key] = value
	}
	existing := func(key string) []any {
		list, _ := project[key].([]any)
		return append([]any{}, list...)
	}
	out["containerUser"], out["remoteUser"] = user, user
	// The CLI's own user image is built on every up and not reproducibly; the user is already given.
	out["updateRemoteUserUID"] = false
	out["workspaceMount"] = "type=bind,source=" + checkout + ",target=/workspace"
	out["workspaceFolder"] = workspace
	remoteEnv := map[string]any{}
	if env, ok := project["remoteEnv"].(map[string]any); ok {
		for key, value := range env {
			remoteEnv[key] = value
		}
	}
	remoteEnv["HOME"] = home(project)
	out["remoteEnv"] = remoteEnv
	out["runArgs"] = append(existing("runArgs"), layer(home(project))...)
	out["mounts"] = append(existing("mounts"), "type=bind,source="+environment+",target=/etc/environment")
	return out
}

// home is the remote user's home: the user the project names (remoteUser, else
// containerUser) has /home/<name>; no name, root, or a number, which names no home, has /root.
func home(project map[string]any) string {
	for _, key := range []string{"remoteUser", "containerUser"} {
		if name, ok := project[key].(string); ok && name != "" {
			if name == "root" || strings.Trim(name, "0123456789") == "" {
				return "/root"
			}
			return "/home/" + name
		}
	}
	return "/root"
}
