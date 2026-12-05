package command

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestCredentialsScopeReportsTheCodexLoginWarning(t *testing.T) {
	requests := []policy.Credential{{Kind: "codex-auth", Source: "/vault/login/auth.json"}, {Kind: "claude-token", Source: "/vault/claude"}}
	warning := readiness.CodexLoginWarning{Rule: readiness.CodexLoginWarningRule, Path: "/vault/lo\"gin"}
	var out, errout bytes.Buffer
	ui := &cli.UI{Stdout: &out, Stderr: &errout}
	if code := presentCredentials(ui, requests, readiness.CredentialResult{CodexLogin: []readiness.CodexLoginWarning{warning}}, true); code != 0 {
		t.Fatal(code)
	}
	var got struct {
		Credentials        []credentialGrant
		CodexLoginWarnings []readiness.CodexLoginWarning `json:"codex_login_warnings"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Credentials) != 2 || got.Credentials[1] != (credentialGrant{"codex-auth", "/vault/login/auth.json", "/run/itos-container/codex-login"}) ||
		len(got.CodexLoginWarnings) != 1 || got.CodexLoginWarnings[0] != warning {
		t.Fatalf("%s", out.String())
	}
	out.Reset()
	if code := presentCredentials(ui, requests, readiness.CredentialResult{}, true); code != 0 || strings.Contains(out.String(), "codex_login_warnings") {
		t.Fatalf("a login directory holding only its file was reported: %s", out.String())
	}
	errout.Reset()
	if code := presentCredentials(ui, requests, readiness.CredentialResult{CodexLogin: []readiness.CodexLoginWarning{warning}}, false); code != 0 {
		t.Fatal(code)
	}
	want := "itos-container: warning credential.codex_login \"/vault/lo\\\"gin\": the Codex login directory holds more than its login file, and run binds all of it read-write\n"
	if errout.String() != want {
		t.Fatalf("%q, want %q", errout.String(), want)
	}
}

func TestCodexLoginWarningFollowsTheFilesystemWarnings(t *testing.T) {
	var w readiness.CredentialWarnings
	w.Entries[0] = readiness.CredentialWarning{Rule: readiness.FilesystemWarningRule, Path: "/mnt", Filesystem: "nfs"}
	w.Used = 1
	var errout bytes.Buffer
	ui := &cli.UI{Stdout: &bytes.Buffer{}, Stderr: &errout}
	printCredentialWarnings(ui, w, []readiness.CodexLoginWarning{{Rule: readiness.CodexLoginWarningRule, Path: "/vault"}})
	lines := strings.Split(strings.TrimSpace(errout.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "credential.filesystem") || !strings.Contains(lines[1], "credential.codex_login") {
		t.Fatalf("%q", lines)
	}
	if got := warningReport(w, nil); len(got.CodexLoginWarnings) != 0 || len(got.CredentialWarnings) != 1 {
		t.Fatalf("%#v", got)
	}
}
