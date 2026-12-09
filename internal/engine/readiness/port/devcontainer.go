package port

// DevcontainerRequest names what the devcontainer CLI is asked about: the checkout
// root it gets as its workspace folder, the policy-selected manifest (relative to
// that root) it gets as its configuration, and the engine endpoint the product
// inspected, which is the only engine the CLI is pointed at.
type DevcontainerRequest struct {
	Root, Manifest, Endpoint string
}

// Feature is one feature set the CLI resolved. Digest is the content the entry
// binds, or nil when the CLI reports none; Path and Resolved are a local
// feature folder as the CLI named it and with its links resolved, nil otherwise.
type Feature struct {
	ID, Type               string
	Digest, Path, Resolved *string
}

// Devcontainer is what the approval binds beyond the policy and the manifest:
// the merged configuration as canonical JSON text, one entry per feature set in
// canonical order, and the lock file's digest, or nil with no lock file.
type Devcontainer struct {
	Configuration string
	Features      []Feature
	Lock          *string
}

// Devcontainers reads the merged devcontainer configuration through the pinned
// CLI. A refusal is an Issue whose Kind is not None, with no configuration.
type Devcontainers interface {
	Read(DevcontainerRequest) (Devcontainer, Issue)
}
