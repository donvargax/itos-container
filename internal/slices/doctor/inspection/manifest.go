package inspection

import (
	"github.com/donvargax/itos-container/internal/engine/manifest/domain"
	"github.com/donvargax/itos-container/internal/engine/manifest/port"
)

// Manifests connects doctor's request to the reusable file validator.
type Manifests struct {
	Files      port.Files
	Parser     port.Parser
	References port.References
	// Features admits a features object: the devcontainer CLI is the parser of what a
	// feature contributes, and the approval binds the result. Doctor sets it.
	Features bool
}

// Inspect reads only the policy-selected file and any requested workspace directory.
func (m Manifests) Inspect(path string, reserved ...string) port.Result {
	return domain.InspectOptions(path, m.Files, m.Parser, m.References, domain.Options{Features: m.Features}, reserved...)
}
