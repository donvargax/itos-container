package domain

import (
	"strconv"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/policy/port"
)

// Antigravity's login is one file in its data directory, so an agy-login entry names no source:
// no policy chooses which directory a run mounts.
const agyLogin, agyLoginSource = "agy-login", "~/.gemini/antigravity-cli/antigravity-oauth-token"

func inspectCredentials(value port.Value) ([]port.Credential, []port.Issue) {
	issue := func(kind port.Failure, path ...string) port.Issue {
		return port.Issue{Kind: kind, Path: append([]string{"credentials"}, path...), Version: 3}
	}
	if value.Kind != port.Array {
		return nil, []port.Issue{issue(port.Type)}
	}
	if len(value.Items) == 0 {
		return nil, []port.Issue{issue(port.CredentialsEmpty)}
	}
	var grants []port.Credential
	var issues []port.Issue
	seen := map[string]bool{}
	for i, entry := range value.Items {
		index := strconv.Itoa(i)
		if entry.Kind != port.Object {
			issues = append(issues, issue(port.Type, index))
			continue
		}
		kind, exists := entry.Fields["kind"]
		fixed := ""
		if exists && kind.Kind == port.String {
			switch kind.Text {
			case agyLogin:
				fixed = agyLoginSource
			case port.CodexLoginKind:
				fixed = port.CodexLoginSource
			}
		}
		keys := []string{"kind", "source"}
		if fixed != "" {
			keys = keys[:1]
		}
		issues = append(issues, unknown(entry, []string{"credentials", index}, 3, keys...)...)
		switch {
		case !exists:
			issues = append(issues, issue(port.Required, index, "kind"))
		case kind.Kind != port.String:
			issues = append(issues, issue(port.Type, index, "kind"))
		case fixed == "" && kind.Text != "claude-token" && kind.Text != "github-token" && kind.Text != "pi-login":
			issues = append(issues, issue(port.CredentialKind, index, "kind"))
		case seen[kind.Text]:
			issues = append(issues, issue(port.CredentialDuplicate, index, "kind"))
		default:
			seen[kind.Text] = true
		}
		if fixed != "" {
			grants = append(grants, port.Credential{Kind: kind.Text, Source: fixed})
			continue
		}
		source, exists := entry.Fields["source"]
		switch {
		case !exists:
			issues = append(issues, issue(port.Required, index, "source"))
		case source.Kind != port.String:
			issues = append(issues, issue(port.Type, index, "source"))
		case !writtenCredentialPath(source.Text):
			issues = append(issues, issue(port.CredentialSource, index, "source"))
		}
		grants = append(grants, port.Credential{Kind: kind.Text, Source: source.Text})
	}
	return grants, issues
}

// A source has at most 4095 bytes, the longest path Linux names: PATH_MAX
// counts the terminator, so no file can be inspected under a longer one.
func credentialPath(path string) bool {
	return strings.HasPrefix(path, "/") && literalCredentialPath(path[1:], len(path))
}

// A written source is that absolute path, or exactly ~/ and a relative path
// whose components obey the same literal rules. The bound counts the ~/.
func writtenCredentialPath(path string) bool {
	if rest, home := strings.CutPrefix(path, "~/"); home {
		return literalCredentialPath(rest, len(path))
	}
	return credentialPath(path)
}

// literalCredentialPath judges the components after the leading / or ~/, of a
// source whose whole text has the given length.
func literalCredentialPath(rest string, length int) bool {
	if length > 4095 || strings.Contains(rest, "\\") {
		return false
	}
	for _, c := range rest {
		if c < 32 || c == 127 {
			return false
		}
	}
	for _, component := range strings.Split(rest, "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
	}
	return true
}

// ValidCredentialPath validates the literal absolute grammar shared by approved
// grants. A source written under ~/ is not one: it is expanded before approval.
func ValidCredentialPath(path string) bool { return credentialPath(path) }
