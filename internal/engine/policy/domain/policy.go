// Package domain validates the closed policy versions and supplies their defaults.
package domain

import (
	"strconv"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/policy/port"
)

// Inspect checks representation first, then the supported version, then all
// independent fields. A rejected version cannot select another schema. Names
// canonicalises the host names of a version 2 allowlist, and only those.
func Inspect(source port.Source, names port.Names) port.Result {
	root, issues := source.Read()
	if len(issues) != 0 {
		return port.Result{Issues: issues}
	}
	if root.Kind != port.Object {
		return refused(port.Type)
	}
	version, exists := root.Fields["version"]
	if !exists {
		return refused(port.Required, "version")
	}
	if version.Kind != port.Number || strings.HasPrefix(version.Number.Exponent, "-") {
		return refused(port.Type, "version")
	}
	switch version.Number {
	case port.Decimal{Coefficient: "1", Exponent: "0"}:
		return inspectFields(root, 1, names)
	case port.Decimal{Coefficient: "2", Exponent: "0"}:
		return inspectFields(root, 2, names)
	case port.Decimal{Coefficient: "3", Exponent: "0"}:
		return inspectFields(root, 3, names)
	}
	return refused(port.Version, "version")
}

// inspectFields projects a root whose supported version has been read. Every
// issue records that version, so its fix names the schema the file was judged by.
func inspectFields(root port.Value, version int, names port.Names) port.Result {
	policy := port.Policy{Version: version, Network: port.Network{Mode: "offline"}}
	keys := []string{"version", "manifest", "network", "home"}
	if version == 3 {
		keys = append(keys, "credentials")
	}
	issues := unknown(root, nil, version, keys...)
	manifest, exists := root.Fields["manifest"]
	switch {
	case !exists:
		issues = append(issues, port.Issue{Kind: port.Required, Path: []string{"manifest"}, Version: version})
	case manifest.Kind != port.String:
		issues = append(issues, port.Issue{Kind: port.Type, Path: []string{"manifest"}, Version: version})
	case !validPath(manifest.Text):
		issues = append(issues, port.Issue{Kind: port.Path, Path: []string{"manifest"}, Version: version})
	default:
		policy.Manifest = manifest.Text
	}
	if network, exists := root.Fields["network"]; exists {
		var found []port.Issue
		if version == 1 {
			found = inspectOfflineNetwork(network)
		} else {
			policy.Network, found = inspectNetwork(network, names, version)
			for i := range found {
				found[i].Version = version
			}
		}
		issues = append(issues, found...)
	}
	if credentials, exists := root.Fields["credentials"]; version == 3 && exists {
		var found []port.Issue
		policy.Credentials, found = inspectCredentials(credentials)
		issues = append(issues, found...)
	}
	if home, exists := root.Fields["home"]; exists {
		var found []port.Issue
		policy.Home, found = inspectHome(home, version)
		issues = append(issues, found...)
	}
	if len(issues) != 0 {
		return port.Result{Issues: issues}
	}
	return port.Result{Policy: &policy}
}

func inspectHome(value port.Value, version int) (*port.Home, []port.Issue) {
	if value.Kind != port.Object {
		return nil, []port.Issue{{Kind: port.Type, Path: []string{"home"}, Version: version}}
	}
	issues := unknown(value, []string{"home"}, version, "storage", "harness", "harnesses")
	storage, exists := value.Fields["storage"]
	kind := port.None
	switch {
	case !exists:
		kind = port.Required
	case storage.Kind != port.String:
		kind = port.Type
	case storage.Text != "volume":
		kind = port.HomeStorage
	}
	if kind != port.None {
		issues = append(issues, port.Issue{Kind: kind, Path: []string{"home", "storage"}, Version: version})
	}
	harness, found := inspectHarness(value, version)
	issues = append(issues, found...)
	harnesses, found := inspectHarnesses(value, version)
	issues = append(issues, found...)
	if len(issues) != 0 {
		return nil, issues
	}
	return &port.Home{Storage: "volume", Harness: harness, Harnesses: harnesses}, nil
}

// inspectHarness reads the optional home.harness string, whose only accepted
// value is "codex". It is separate from the home.harnesses list.
func inspectHarness(home port.Value, version int) (string, []port.Issue) {
	harness, exists := home.Fields["harness"]
	if !exists {
		return "", nil
	}
	issue := func(kind port.Failure) []port.Issue {
		return []port.Issue{{Kind: kind, Path: []string{"home", "harness"}, Version: version}}
	}
	switch {
	case harness.Kind != port.String:
		return "", issue(port.Type)
	case harness.Text != "codex":
		return "", issue(port.HomeHarness)
	}
	return harness.Text, nil
}

// inspectHarnesses reads the optional home.harnesses list: a non-empty list of
// unique names, of which only "opencode" is accepted. A missing member requests
// none. With one accepted name the list order is already the canonical sorted order.
func inspectHarnesses(home port.Value, version int) ([]string, []port.Issue) {
	list, exists := home.Fields["harnesses"]
	if !exists {
		return nil, nil
	}
	issue := func(kind port.Failure, path ...string) port.Issue {
		return port.Issue{Kind: kind, Path: append([]string{"home", "harnesses"}, path...), Version: version}
	}
	switch {
	case list.Kind != port.Array:
		return nil, []port.Issue{issue(port.Type)}
	case len(list.Items) == 0:
		return nil, []port.Issue{issue(port.HomeHarness)}
	}
	var names []string
	var issues []port.Issue
	seen := map[string]bool{}
	for i, item := range list.Items {
		index := strconv.Itoa(i)
		switch {
		case item.Kind != port.String:
			issues = append(issues, issue(port.Type, index))
		case item.Text != "opencode" || seen[item.Text]:
			issues = append(issues, issue(port.HomeHarness, index))
		default:
			seen[item.Text] = true
			names = append(names, item.Text)
		}
	}
	return names, issues
}

func refused(kind port.Failure, path ...string) port.Result {
	return port.Result{Issues: []port.Issue{{Kind: kind, Path: path}}}
}

func unknown(value port.Value, path []string, version int, allowed ...string) []port.Issue {
	var issues []port.Issue
	for key := range value.Fields {
		found := false
		for _, name := range allowed {
			if key == name {
				found = true
				break
			}
		}
		if !found {
			issues = append(issues, port.Issue{Kind: port.UnknownKey, Path: append(append([]string{}, path...), key), Version: version})
		}
	}
	return issues
}

// inspectOfflineNetwork is version 1's network: a closed object whose only mode is offline.
func inspectOfflineNetwork(value port.Value) []port.Issue {
	if value.Kind != port.Object {
		return []port.Issue{{Kind: port.Type, Path: []string{"network"}, Version: 1}}
	}
	issues := unknown(value, []string{"network"}, 1, "mode")
	if mode, exists := value.Fields["mode"]; exists {
		switch {
		case mode.Kind != port.String:
			issues = append(issues, port.Issue{Kind: port.Type, Path: []string{"network", "mode"}, Version: 1})
		case mode.Text != "offline":
			issues = append(issues, port.Issue{Kind: port.NetworkMode, Path: []string{"network", "mode"}, Version: 1})
		}
	}
	return issues
}

func validPath(path string) bool {
	if strings.Contains(path, "\\") {
		return false
	}
	for _, c := range path {
		if c < 32 || c == 127 {
			return false
		}
	}
	if len(path) >= 2 && path[1] == ':' && ((path[0] >= 'a' && path[0] <= 'z') || (path[0] >= 'A' && path[0] <= 'Z')) {
		return false
	}
	for _, component := range strings.Split(path, "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
	}
	return true
}
