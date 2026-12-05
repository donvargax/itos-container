package domain

import (
	"strings"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
)

// ExpandCredentials replaces the leading ~/ of each written source with the
// account home and one /. Nothing is cleaned or resolved: the text after ~/ is
// kept as written. A source that does not start with ~/ is unchanged. The
// second result marks each expanded source longer than 4095 UTF-8 bytes, the
// longest path Linux names; such a source is still returned expanded.
func ExpandCredentials(home string, grants []policy.Credential) ([]policy.Credential, []bool) {
	expanded := make([]policy.Credential, len(grants))
	tooLong := make([]bool, len(grants))
	for i, grant := range grants {
		expanded[i] = grant
		if rest, written := strings.CutPrefix(grant.Source, "~/"); written {
			expanded[i].Source = home + "/" + rest
			tooLong[i] = len(expanded[i].Source) > 4095
		}
	}
	return expanded, tooLong
}

func writtenUnderHome(grants []policy.Credential) bool {
	for _, grant := range grants {
		if strings.HasPrefix(grant.Source, "~/") {
			return true
		}
	}
	return false
}
