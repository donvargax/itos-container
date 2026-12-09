// Package reference validates image reference syntax without normalization or I/O.
package reference

import (
	_ "crypto/sha256" // Register the only digest algorithm this profile accepts.

	"github.com/distribution/reference"
	"github.com/donvargax/itos-container/internal/engine/manifest/port"
)

// References implements the manifest-owned image reference contract.
type References struct{}

var _ port.References = References{}

// Valid preserves the caller's literal reference and requires a name with a tag, a
// sha256 digest, or both. A name with neither is refused. A tag can move, so the
// approval binds the image ID the reference resolves to, not the reference.
func (References) Valid(image string) bool {
	ref, err := reference.Parse(image)
	if err != nil {
		return false
	}
	named, ok := ref.(reference.Named)
	if !ok {
		return false
	}
	// A name that is a digest algorithm is an image ID or a digest missing its @,
	// never a repository.
	switch reference.Path(named) {
	case "sha256", "sha384", "sha512":
		return false
	}
	if digested, ok := ref.(reference.Digested); ok {
		// Parse already checks the digest's registered algorithm, encoded length and
		// lowercase hex alphabet.
		return digested.Digest().Algorithm() == "sha256"
	}
	_, tagged := ref.(reference.Tagged)
	return tagged
}
