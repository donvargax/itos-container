package port

import "strings"

// DevcontainerRequest names what the devcontainer CLI is asked about: the checkout
// root it gets as its workspace folder, the policy-selected manifest (relative to
// that root) it gets as its configuration, and the engine endpoint the product
// inspected, which is the only engine the CLI is pointed at. Additional is the one feature the
// product adds with the CLI's --additional-features, "" when it adds none.
type DevcontainerRequest struct {
	Root, Manifest, Endpoint, Additional string
}

// ClaudeCodeFeature is Anthropic's devcontainer feature that installs Claude Code, without a tag or
// digest. The product adds ClaudeCodeKey to a run with a claude-token grant whose project lists no
// feature of this name.
const (
	ClaudeCodeFeature = "ghcr.io/anthropics/devcontainer-features/claude-code"
	ClaudeCodeKey     = ClaudeCodeFeature + ":1"
)

// NamesClaudeCode is whether a feature key names ClaudeCodeFeature, with any tag or digest.
func NamesClaudeCode(key string) bool {
	name, _, _ := strings.Cut(key, "@")
	if colon := strings.LastIndex(name, ":"); colon > strings.LastIndex(name, "/") {
		name = name[:colon]
	}
	return name == ClaudeCodeFeature
}

// The Codex a codex-login run installs: the release, and the SHA-256 of its package for Linux on
// x86_64, checked before anything is installed. The approval records both.
const (
	CodexVersion = "0.177.3"
	CodexSHA256  = "385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850"
)

// NamesCodex is whether a feature key's last path element is "codex", from any publisher and with
// any tag or digest: such a project installs Codex itself.
func NamesCodex(key string) bool {
	name, _, _ := strings.Cut(key, "@")
	name = name[strings.LastIndex(name, "/")+1:]
	name, _, _ = strings.Cut(name, ":")
	return name == "codex"
}

// The pi a pi-login run installs: the npm package, its version and the integrity its tarball is
// checked against before anything is installed. The approval records all three.
const (
	PiPackage   = "@earendil-works/pi-coding-agent"
	PiVersion   = "1.4.0"
	PiIntegrity = "sha512-Z41LpZ3yYHSC/UUps6Mr39UMFPwH8elhJBG9DY1P7kuzsE5qSK/6eMj2EHzO5evJRQWLbKSqUMw+4nCNtIyiQg=="
)

// NamesPi is whether a feature key's last path element is "pi", from any publisher and with any tag
// or digest: such a project installs pi itself.
func NamesPi(key string) bool {
	name, _, _ := strings.Cut(key, "@")
	name = name[strings.LastIndex(name, "/")+1:]
	name, _, _ = strings.Cut(name, ":")
	return name == "pi"
}

// Feature is one feature set the CLI resolved. Digest is the content the entry
// binds, or nil when the CLI reports none; Path and Resolved are a local
// feature folder as the CLI named it and with its links resolved, nil otherwise.
type Feature struct {
	ID, Type               string
	Digest, Path, Resolved *string
}

// MountSource is a bind source of the configuration below the checkout root whose links lead
// somewhere other than where it is written. Source is its path below the root as written;
// Resolved is where it leads with every link followed: relative to the root when that is below
// it, the whole path otherwise. A source that leads where it is written has no entry: the path the
// configuration holds, below the root token, already names it.
type MountSource struct{ Source, Resolved string }

// Devcontainer is what the approval binds beyond the policy and the manifest:
// the merged configuration as canonical JSON text, one entry per feature set in
// canonical order, the lock file's digest, or nil with no lock file, and the redirected bind
// sources in the order of their Source.
type Devcontainer struct {
	Configuration string
	Features      []Feature
	Lock          *string
	MountSources  []MountSource
	// EnvFiles are the host files that an --env-file of runArgs names, each as the configuration spells
	// it and where the engine really reads it, where that is not the place the spelling names.
	EnvFiles []MountSource
}

// Devcontainers reads the merged devcontainer configuration through the pinned
// CLI. A refusal is an Issue whose Kind is not None, with no configuration.
type Devcontainers interface {
	Read(DevcontainerRequest) (Devcontainer, Issue)
}
