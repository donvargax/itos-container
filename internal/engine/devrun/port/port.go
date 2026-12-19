// Package port is what a run through the devcontainer CLI needs from outside: the
// project's file and the run's private directory, the CLI, and the engine that
// removes what the run labeled. Fakes in porttest keep their state in memory.
package port

import (
	"context"
	"errors"
)

// LabelKey is the ownership label every container a run starts carries, with the
// run's own token as its value. It is the only record of ownership.
const LabelKey = "itos-container.run"

// ProxyLabelKey is the label of an open run's proxy container, with the same token as its value. The
// proxy has its own key because the devcontainer CLI is given LabelKey as its id label and takes any
// container carrying it for the workload.
const ProxyLabelKey = "itos-container.run-proxy"

// ErrUnavailable is a CLI that could not be started at all.
var ErrUnavailable = errors.New("devcontainer CLI unavailable")

// ErrChanged is a local feature folder whose content is not the approved one.
var ErrChanged = errors.New("a local feature folder differs from the approved one")

// ErrToken is a token source that cannot give a token now.
var ErrToken = errors.New("the claude-token source cannot give a token")

// ErrSocket is a Unix socket found in the checkout.
var ErrSocket = errors.New("the checkout holds a Unix socket")

// CodexLoginTarget is where the codex-login grant's directory is mounted.
const CodexLoginTarget = "/run/itos-container/credentials/codex-login" // #nosec G101 -- a path, never a credential value.
// LoginTarget is where the pi-login grant's file is mounted.
const LoginTarget = "/run/itos-container/credentials/pi-login" // #nosec G101 -- a path, never a credential value.

// Install is one of the product's own local features, added to the image at up: it is written to
// the folder Name beside the kept copy's configuration, which --additional-features names as
// "./Name". Files are its files by name, devcontainer-feature.json and install.sh.
type Install struct {
	Name  string
	Files map[string]string
}

// AntigravityTarget is where the agy-login grant's directory is mounted.
const AntigravityTarget = "/run/itos-container/credentials/agy-login" // #nosec G101 -- a path, never a credential value.

// Plan is what a run takes from its approved settings: the checkout root, the
// project's configuration file as an absolute path, the engine endpoint, and the
// approved host user and group IDs the command runs as, and the approved workspace
// folder, where the command works inside the checkout bound at /workspace.
type Plan struct {
	Root, Config, Endpoint, UID, GID, Workspace string
	// Project is the whole approved configuration: the one the approval covers, not the checkout's
	// file as it is now.
	Project map[string]any
	// Key names the approval, so what is kept for it is the same for every run of it.
	Key string
	// Locals are the approved local feature folders, each with the digest the approval holds.
	Locals []Local
	// ConfigDir is the folder of the configuration inside a copy's .devcontainer folder, "." for
	// the folder itself: the file's own layout, so a feature path in it still resolves.
	ConfigDir string
	// Lock is the approved lock file, or the zero value when the approval holds none.
	Lock Lock
	// Open is a run approved with network.mode open: it gets its own internal network and proxy.
	Open bool
	// Pins are the approved OCI features that are named by a tag, with the digest each was approved
	// at. A feature that only another feature names is among them and is in no key of Project.
	Pins []Pin
	// Token is the source of the approved claude-token grant, "" when the approval holds none. Its
	// bytes are read for each run, never kept in the plan.
	Token string
	// Additional is the --additional-features value of a run that adds features: the claude-code
	// feature, named by its approved digest, and each of Installs. "" adds none.
	Additional string
	// Installs are the approved installs of the product's own, such as the pinned Codex or pi.
	Installs []Install
	// AntigravityData is the host directory of the approved agy-login grant, "" without one.
	AntigravityData string
	// CodexLogin is the host directory of the approved codex-login grant, "" without one.
	CodexLogin string
	// PiLogin is the file of the approved pi-login grant, "" without one.
	PiLogin string
	// MountSources are the approved bind sources whose links lead elsewhere than where they are
	// written: each Source below the root is mounted at the approved place, Resolved, which is
	// relative to the root or a whole path.
	MountSources []MountSource
	// EnvFiles are the approved host files of the --env-file flags whose real place is not the one their
	// spelling names: each Source is a spelling below the root, or a whole path, and Resolved is where it
	// is read, relative to the root or a whole path.
	EnvFiles []MountSource
	// Inherited are the mounts of the approved merged configuration, with the root and the workspace
	// folder written out: what the image's metadata and the features contribute beside the file's.
	Inherited []any
}

// MountSource is one bind source below the checkout and where the approval resolved it.
type MountSource struct{ Source, Resolved string }

// TokenVariable is the environment variable Claude Code reads its setup-token from: set to Reference
// in the generated configuration's remoteEnv, and to the token's value in the environment of each
// devcontainer call that needs it.
const (
	TokenVariable = "CLAUDE_CODE_OAUTH_TOKEN" // #nosec G101 -- the name of a variable, never a credential value.
	Reference     = "${localEnv:" + TokenVariable + "}"
)

// Turn is what a caller names on its own command line for one run: absolute host directories bound
// read-write at the same path in the container, and variables passed from the caller's environment
// to the command. The names come from the caller, not the checkout, so none of it is approved or
// fingerprinted. A Variable holds the value only for the exec calls' environment: the generated
// configuration holds a reference to the name.
type Turn struct {
	Mounts    []string
	Variables []Variable
}

// Variable is one variable the caller passes: its name and the value in the caller's environment.
type Variable struct{ Name, Value string }

// Pin is one approved OCI feature: the name the CLI looks it up by in a lock file, the reference
// at its approved digest, and that digest.
type Pin struct{ Key, Resolved, Digest string }

// Lock is the approved lock file of the configuration: where it lies in the checkout, named as the
// CLI names it, and the digest the approval holds ("sha256:" and the content's hex).
type Lock struct{ Source, Digest string }

// Local is one approved local feature folder: where it lies in the checkout, where it lies
// relative to the .devcontainer folder of a copy, and its approved digest.
type Local struct{ Relative, Source, Digest string }

// Folders are what the CLI is given as --workspace-folder and --config: the checkout and its
// file, or, for an approval with local features, the kept copy of them.
type Folders struct{ Workspace, Config string }

// Dir is one run's private directory outside the checkout.
type Dir interface {
	// Environment is the empty, writable file the container mounts at /etc/environment.
	Environment() string
	// Write publishes the generated configuration and returns its path.
	Write(config map[string]any) (string, error)
	// Remove deletes the directory and everything in it.
	Remove() error
}

// Files reads the approved settings and the project's configuration, and makes the
// run's directory.
type Files interface {
	Plan(settings, root string) (Plan, error)
	Create(token string) (Dir, error)
	// Prepare is the folders the CLI is given. A plan with local features gets a copy of
	// them kept for its approval and checked against the approved digests before each use;
	// ErrChanged when the checkout's folder is not the approved one.
	Prepare(Plan) (Folders, error)
	// Sockets scans the whole checkout, .git included and symlinks not followed: ErrSocket
	// for any Unix socket, live or stale, another error when the scan cannot finish.
	Sockets(Plan) error
	// Token is the value of the approved claude-token source, read now through the checks the
	// approval used, without its final newlines. ErrToken when it cannot be read.
	Token(Plan) (string, error)
}

// Writer receives a process's output; nil discards it.
type Writer interface{ Write([]byte) (int, error) }

// Reader is where a call's standard input may come from.
type Reader interface{ Read([]byte) (int, error) }

// Call is one run of the CLI: its arguments after the program name, the engine it
// is pointed at, and where its output goes. Its standard input is empty unless In is
// set, and the CLI adapter takes In only when it is a pipe, a socket or a regular file (slice-105, slice-116).
type Call struct {
	Args     []string
	Endpoint string
	// Env is NAME=value entries added to the CLI's environment: the one place a token's value goes.
	Env      []string
	In       Reader
	Out, Err Writer
}

// Result is how a call ended. Code is the exit code, or -1 when a signal ended
// the process. A call that never started has Err set.
type Result struct {
	Code int
	Err  error
}

// CLI runs the devcontainer CLI; when ctx ends it kills the CLI and what it started.
type CLI interface {
	Run(context.Context, Call) Result
}

// Open is what an open run's network and proxy are made from: the run's label, its token for names,
// the host user and group the proxy runs as, and the ID of the proxy image the approval pinned.
type Open struct{ Label, Token, UID, GID, ProxyImageID string }

// Route is where an open run's container goes: the name of the run's internal network, and the
// proxy's address on it as a proxy URL.
type Route struct{ Network, Proxy string }

// Egress makes and removes an open run's own networks and proxy. Start creates an internal network,
// an outside network and the proxy container on both, all carrying the run's label, and returns once
// the proxy accepts connections. Remove deletes every network carrying the label, after the
// containers on them are gone. Each method is bounded by its caller.
type Egress interface {
	Start(ctx context.Context, endpoint string, open Open) (Route, error)
	Remove(ctx context.Context, endpoint, label string) error
}

// Engine finds and removes, by force, the containers carrying a run's label. Each method is
// one engine call, so the caller bounds each on its own.
type Engine interface {
	// List is the ID of every container, running or not, whose labels hold the exact label.
	List(ctx context.Context, endpoint, label string) ([]string, error)
	// Remove force-removes one container.
	Remove(ctx context.Context, endpoint, id string) error
}
