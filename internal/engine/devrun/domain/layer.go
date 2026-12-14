package domain

import (
	"encoding/csv"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// scratch are the options of the tmpfs a command writes to: Docker's default is noexec, which
// stops go test, go run and anything else that runs a temporary binary, so execution is allowed
// there while set-user-ID files and device nodes stay refused.
const scratch = "rw,exec,nosuid,nodev,mode=1777"

// layer is what the product adds to the project's runArgs: every capability
// dropped, no new privileges, a pids limit, a read-only root, no network, tmpfs
// mounts for the places the CLI and its lifecycle commands write, and the run's empty
// environment file bound at /etc/environment. The file is bound here and not in "mounts"
// because the CLI records a configuration's mounts in the devcontainer.metadata label of
// the features image it builds, whose tag is stable: a per-run path there made every run
// build a new image. runArgs are not recorded. network is "none", or the name of an open run's
// own internal network.
func layer(home, environment, network string) []any {
	return []any{
		"--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=4096", "--read-only", "--network=" + network,
		"--tmpfs=/tmp:" + scratch, "--tmpfs=/var/devcontainer", "--tmpfs=" + home + ":" + scratch,
		"--mount=type=bind,source=" + environment + ",target=/etc/environment",
	}
}

// replaced drops the project's runArgs the layer sets itself, so the layer's setting is the
// one docker gets: docker refuses a second --network when the first is host, and a second
// tmpfs at the same path. A flag whose value is a separate argument is dropped with it.
func replaced(args []any, home string) []any {
	own := map[string]bool{"/tmp": true, "/var/devcontainer": true, home: true}
	out := make([]any, 0, len(args))
	for i := 0; i < len(args); i++ {
		text, ok := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		next, _ := args[min(i+1, len(args)-1)].(string)
		switch {
		case !ok:
			out = append(out, args[i])
		case name == "--read-only":
			// a boolean flag: it never takes the next argument
		case name == "--network" || name == "--net" || name == "--pids-limit":
			if !joined {
				i++
			}
		case name == "--tmpfs":
			if !joined {
				value = next
			}
			if path, _, _ := strings.Cut(value, ":"); !own[path] {
				out = append(out, args[i])
				continue
			}
			if !joined {
				i++
			}
		default:
			out = append(out, args[i])
		}
	}
	return out
}

// Compose is the project's configuration with the product's layer added to runArgs
// and nothing else changed but what the layer replaces: every key the project wrote stays, since
// the approval covered it. environment is the empty file mounted at /etc/environment,
// which the CLI appends the merged containerEnv to and cannot write to a read-only root.
// user is the approved host user and group as "uid:gid", which the container and every
// command run as: a bare numeric user has no passwd entry, so docker would give it group 0.
// checkout is bound at /workspace, and workspace, the approved folder under it, is where the
// command works: the CLI otherwise mounts the checkout at /workspaces/<name> whatever
// workspaceFolder says. HOME is the tmpfs home the run mounts, as a user with no passwd entry
// would have the read-only root. route is nil for an offline run, which has no network; an open
// run's container joins route.Network in place of none, and its remoteEnv names the proxy in both
// spellings, replacing any the project wrote, since the proxy is the run's only way out. A run with a
// token sets remoteEnv's CLAUDE_CODE_OAUTH_TOKEN to the reference ${localEnv:CLAUDE_CODE_OAUTH_TOKEN},
// replacing the project's own value: the value itself is in the environment of the calls that need it.
// turn is the caller's own: each of its mounts is bound read-write at its own path after the layer, a
// checkout that lies in one is bound and worked in at its own path instead of /workspace, and each
// of its variables is a reference to that name in remoteEnv, set before the product's own entries.
func Compose(project map[string]any, environment, user, checkout, workspace string, route *port.Route, token bool, turn port.Turn) map[string]any {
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
	mounts := make([]string, len(turn.Mounts))
	for i, mount := range turn.Mounts {
		// Trailing slashes name the same directory: they must not make a second bind of one target.
		// A path of slashes alone is the root, and an empty path stays empty: the caller's own words.
		if mounts[i] = strings.TrimRight(mount, "/"); mounts[i] == "" && mount != "" {
			mounts[i] = "/"
		}
	}
	target := "/workspace"
	if inside(checkout, mounts) {
		// The caller's own prompts name paths under the mounted directory: the command works there.
		target, workspace = checkout, checkout+strings.TrimPrefix(workspace, "/workspace")
	}
	out["workspaceMount"] = bind(checkout, target)
	out["workspaceFolder"] = workspace
	remoteEnv := map[string]any{}
	if env, ok := project["remoteEnv"].(map[string]any); ok {
		for key, value := range env {
			remoteEnv[key] = value
		}
	}
	for _, variable := range turn.Variables {
		remoteEnv[variable.Name] = "${localEnv:" + variable.Name + "}"
	}
	remoteEnv["HOME"] = home(project)
	network := "none"
	if route != nil {
		network = route.Network
		remoteEnv["HTTPS_PROXY"], remoteEnv["https_proxy"] = route.Proxy, route.Proxy
	}
	if token {
		remoteEnv[port.TokenVariable] = port.Reference
	}
	out["remoteEnv"] = remoteEnv
	args := append(replaced(existing("runArgs"), home(project)), layer(home(project), environment, network)...)
	for _, mount := range mounts {
		// A mount equal to the checkout is bound by workspaceMount: one target is never bound twice.
		if mount != checkout {
			args = append(args, "--mount="+bind(mount, mount))
		}
	}
	out["runArgs"] = args
	return out
}

// bind is a bind mount of the host directory source at target, as the "type=bind,source=...,target=..."
// that Docker's --mount and the CLI's workspaceMount read as CSV: a field that holds a comma or a quote
// is quoted, so the directory reaches Docker exactly as the caller wrote it and never adds a field.
func bind(source, target string) string {
	var out strings.Builder
	writer := csv.NewWriter(&out)
	_ = writer.Write([]string{"type=bind", "source=" + source, "target=" + target}) // a Builder never fails
	writer.Flush()
	return strings.TrimSuffix(out.String(), "\n")
}

// inside is whether the checkout is one of the mounts or lies below one.
func inside(checkout string, mounts []string) bool {
	for _, mount := range mounts {
		if mount == "" {
			continue
		}
		if base := strings.TrimSuffix(mount, "/") + "/"; checkout == mount || strings.HasPrefix(checkout, base) {
			return true
		}
	}
	return false
}

// home is the remote user's home: the user the project names (remoteUser, else containerUser)
// has /home/<name> when the name is a portable user name; no name, root, a number or anything
// else has /root. The name is built into a --tmpfs argument, so it must not hold a '/', ',' or
// ':' or be a dot name.
func home(project map[string]any) string {
	for _, key := range []string{"remoteUser", "containerUser"} {
		if name, ok := project[key].(string); ok && name != "" {
			if name != "root" && portableName(name) {
				return "/home/" + name
			}
			return "/root"
		}
	}
	return "/root"
}

// portableName is [a-z_][a-z0-9_-]{0,31}.
func portableName(name string) bool {
	if len(name) > 32 {
		return false
	}
	for i, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c == '_':
		case i > 0 && (c >= '0' && c <= '9' || c == '-'):
		default:
			return false
		}
	}
	return true
}

// Substitute is the project with ${localWorkspaceFolder} and ${localWorkspaceFolderBasename}, in
// every string it holds, replaced by the checkout's root and its last element.
func Substitute(project map[string]any, root string) map[string]any {
	base := root
	if i := strings.LastIndex(strings.TrimRight(root, "/"), "/"); i >= 0 {
		base = strings.TrimRight(root, "/")[i+1:]
	}
	replacer := strings.NewReplacer("${localWorkspaceFolderBasename}", base, "${localWorkspaceFolder}", root)
	var walk func(any) any
	walk = func(value any) any {
		switch v := value.(type) {
		case string:
			return replacer.Replace(v)
		case []any:
			out := make([]any, len(v))
			for i, item := range v {
				out[i] = walk(item)
			}
			return out
		case map[string]any:
			out := make(map[string]any, len(v))
			for key, item := range v {
				out[key] = walk(item)
			}
			return out
		}
		return value
	}
	return walk(project).(map[string]any)
}
