package port_test

import (
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/policy/port"
)

func TestUnknownDiagnostic(t *testing.T) {
	got := port.Diagnostic(port.Issue{Kind: port.Failure(255), Path: []string{"a/b~c", ""}})
	want := port.Problem{
		Rule: "policy.internal", Exit: 70, File: "itos-container.yaml", Path: "/a~1b~0c/",
		Message: "Unknown policy failure", Fix: "report this as a bug",
	}
	if got != want {
		t.Fatalf("unknown policy diagnostic = %#v; want %#v", got, want)
	}
}

// A fix points at the schema the file was judged against, never at another one.
func TestFixNamesTheVersionRead(t *testing.T) {
	for _, tc := range []struct {
		issue port.Issue
		rule  string
		fix   string
	}{
		{port.Issue{Kind: port.Type, Version: 1}, "policy.type", "use the field type defined by policy version 1"},
		{port.Issue{Kind: port.Type, Version: 2}, "policy.type", "use the field type defined by policy version 2"},
		{port.Issue{Kind: port.Type}, "policy.type", "use the field type defined by policy version 1, 2 or 3"},
		{port.Issue{Kind: port.Version}, "policy.version", "use policy version 1, 2 or 3"},
		{port.Issue{Kind: port.Version, Version: 2}, "policy.version", "use policy version 1, or read what a version 2 file requests with doctor --policy-only"},
		{port.Issue{Kind: port.UnknownKey, Version: 1}, "policy.unknown_key", "remove fields absent from the version 1 schema"},
		{port.Issue{Kind: port.UnknownKey, Version: 2}, "policy.unknown_key", "remove fields absent from the version 2 schema"},
		{port.Issue{Kind: port.NetworkMode, Version: 1}, "policy.network_mode", "use offline mode"},
		{port.Issue{Kind: port.NetworkMode, Version: 2}, "policy.network_mode", "use offline or allowlist mode"},
	} {
		got := port.Diagnostic(tc.issue)
		if got.Rule != tc.rule || got.Fix != tc.fix || got.Exit != 2 || got.Message == "" {
			t.Errorf("Diagnostic(%#v) = %#v; want rule %q, fix %q, exit 2", tc.issue, got, tc.rule, tc.fix)
		}
	}
}

func TestAllowlistDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		kind          port.Failure
		rule, message string
	}{
		{port.HostName, "policy.host_name", "Host name is not a full DNS name"},
		{port.HostDuplicate, "policy.host_duplicate", "Host name repeats an earlier entry"},
		{port.AllowEmpty, "policy.allow_empty", "Allowlist is empty"},
		{port.AllowOffline, "policy.allow_offline", "Allowlist needs allowlist mode"},
	} {
		got := port.Diagnostic(port.Issue{Kind: tc.kind, Path: []string{"network", "allow", "3"}, Version: 2})
		if got.Rule != tc.rule || got.Message != tc.message || got.Exit != 2 || got.Fix == "" || got.File != "itos-container.yaml" || got.Path != "/network/allow/3" {
			t.Errorf("Diagnostic(%v) = %#v", tc.kind, got)
		}
		if tc.kind == port.HostName && !strings.Contains(got.Fix, "one of the presets anthropic, github, go, npm, openai or pypi") {
			t.Errorf("the host name fix names no presets: %q", got.Fix)
		}
		if strings.Contains(got.Fix, "version 1") {
			t.Errorf("a version 2 fix names version 1: %q", got.Fix)
		}
	}
}

// A source refusal's fix names the limit the rule applies: 4095 bytes, the
// longest path Linux names, counted in UTF-8 bytes.
func TestCredentialDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		kind       port.Failure
		rule, path string
		field      []string
	}{
		{port.CredentialsEmpty, "policy.credentials_empty", "/credentials", []string{"credentials"}},
		{port.CredentialKind, "policy.credential_kind", "/credentials/1/kind", []string{"credentials", "1", "kind"}},
		{port.CredentialDuplicate, "policy.credential_duplicate", "/credentials/1/kind", []string{"credentials", "1", "kind"}},
		{port.CredentialSource, "policy.credential_source", "/credentials/1/source", []string{"credentials", "1", "source"}},
	} {
		got := port.Diagnostic(port.Issue{Kind: tc.kind, Path: tc.field, Version: 3})
		if got.Rule != tc.rule || got.Exit != 2 || got.Message == "" || got.Fix == "" || got.File != "itos-container.yaml" || got.Path != tc.path {
			t.Errorf("Diagnostic(%v) = %#v", tc.kind, got)
		}
	}
	got := port.Diagnostic(port.Issue{Kind: port.CredentialSource, Version: 3})
	if !strings.Contains(got.Fix, "at most 4095 UTF-8 bytes") {
		t.Errorf("source fix does not name its byte limit: %q", got.Fix)
	}
}

func TestCredentialKindGatedNamesTheGitHubRefusal(t *testing.T) {
	got := port.Diagnostic(port.Issue{Kind: port.CredentialKindGated, Path: []string{"credentials", "0", "kind"}, Version: 3})
	want := port.Problem{
		Rule: "policy.credential_kind", Exit: 2, File: "itos-container.yaml", Path: "/credentials/0/kind",
		Message: "Credential kind is not accepted by this command yet",
		Fix:     "remove the github-token request to run; GitHub credentials stay on the host",
	}
	if got != want {
		t.Fatalf("gated credential diagnostic = %#v; want %#v", got, want)
	}
}

func TestHomeHarnessFixFollowsTheField(t *testing.T) {
	const harnesses = "use home.harnesses [opencode], or omit harnesses"
	for _, tc := range []struct {
		path []string
		fix  string
	}{
		{[]string{"home", "harness"}, "use home.harness codex, or omit harness"},
		{[]string{"home", "harnesses"}, harnesses},
		{[]string{"home", "harness", "0"}, harnesses},
		{[]string{"home", "harnesses", "0"}, harnesses},
		{[]string{"home"}, harnesses},
	} {
		if got := port.Diagnostic(port.Issue{Kind: port.HomeHarness, Path: tc.path}); got.Fix != tc.fix {
			t.Errorf("fix for %v = %q; want %q", tc.path, got.Fix, tc.fix)
		}
	}
}
