package port

// AntigravityKind is the grant of the Antigravity CLI's login, which shares its data directory.
const AntigravityKind = "agy-login"

// What the review says of the grant: what the mounted directory exposes, and what a refresh made in
// the container does not reach.
const (
	AntigravityExposure = "The whole Antigravity data directory is shared read-write: the workload can read or change your past conversations, logs, login and the settings your host's agy reads later. Use this only for your own repositories, never for untrusted code."
	AntigravityRefresh  = "A login refreshed in the container is saved to the login file only; a host agy that uses the system keyring keeps reading the keyring's copy."
)
