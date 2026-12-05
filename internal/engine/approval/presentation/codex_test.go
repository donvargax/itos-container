package presentation

import (
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

func TestCredentialLinesShowTheCodexLoginDirectoryAndDisclosure(t *testing.T) {
	codex := port.CredentialGrant{Kind: "codex-auth", Source: "/vault/log\"in/auth.json", Target: "/run/itos-container/codex-login"}
	claude := port.CredentialGrant{Kind: "claude-token", Source: "/vault/claude", Target: "/run/itos-container/credentials/claude-token"}
	for name, tc := range map[string]struct {
		grants  []port.CredentialGrant
		network bool
		want    []string
	}{
		"codex only": {[]port.CredentialGrant{codex}, false, []string{
			`credentials: codex-auth source="/vault/log\"in/auth.json" target="/run/itos-container/codex-login"`,
			`credentials: codex-auth directory="/vault/log\"in" read-write`,
			port.CredentialExposure, port.CredentialCodexLogin, port.CredentialOutput,
		}},
		"claude and codex on the allowlist": {[]port.CredentialGrant{claude, codex}, true, []string{
			`credentials: claude-token source="/vault/claude" target="/run/itos-container/credentials/claude-token"`,
			`credentials: codex-auth source="/vault/log\"in/auth.json" target="/run/itos-container/codex-login"`,
			`credentials: codex-auth directory="/vault/log\"in" read-write`,
			port.CredentialExposure, port.CredentialStaging, port.CredentialCodexLogin, port.CredentialOutput, port.CredentialNetwork, port.CredentialLogs,
		}},
		"claude only": {[]port.CredentialGrant{claude}, false, []string{
			`credentials: claude-token source="/vault/claude" target="/run/itos-container/credentials/claude-token"`,
			port.CredentialExposure, port.CredentialStaging, port.CredentialOutput,
		}},
	} {
		if got := CredentialLines(tc.grants, tc.network); !slices.Equal(got, tc.want) {
			t.Errorf("%s: lines = %q, want %q", name, got, tc.want)
		}
	}
	root := port.CredentialGrant{Kind: "codex-auth", Source: "/auth.json", Target: port.CodexLoginTarget}
	if got := grantLines([]port.CredentialGrant{root}); got[1] != `credentials: codex-auth directory="/" read-write` {
		t.Errorf("root directory line = %q", got[1])
	}
}

func TestRestrictionNamesTheCodexLoginDirectory(t *testing.T) {
	effective := func(kinds ...string) map[string]any {
		var grants []any
		for _, kind := range kinds {
			grants = append(grants, map[string]any{"kind": kind, "source": "/vault/x", "target": port.CredentialTarget(kind)})
		}
		return map[string]any{"profile": "offline-credentials-v1", "credentials": grants}
	}
	for name, tc := range map[string]struct {
		kinds []string
		mount string
	}{
		"codex only":       {[]string{"codex-auth"}, "checkout-only host directory mount at /workspace plus the read-write Codex login directory at /run/itos-container/codex-login"},
		"codex and claude": {[]string{"claude-token", "codex-auth"}, "checkout-only host directory mount at /workspace plus read-only credential files under /run/itos-container/credentials and the read-write Codex login directory at /run/itos-container/codex-login"},
		"claude only":      {[]string{"claude-token"}, "checkout-only host directory mount at /workspace plus read-only credential files under /run/itos-container/credentials"},
		"none":             {nil, "checkout-only host mount at /workspace"},
	} {
		got := restriction(effective(tc.kinds...))
		if !strings.Contains(got, ": "+tc.mount+"; UID:GID override") {
			t.Errorf("%s: %q", name, got)
		}
		if strings.Contains(got, "no ports, grants or hooks") != (len(tc.kinds) == 0) {
			t.Errorf("%s: wrong denial in %q", name, got)
		}
	}
}

func TestCredentialTargetIsFixedPerKind(t *testing.T) {
	if port.CredentialTarget("codex-auth") != "/run/itos-container/codex-login" || port.CredentialTarget("claude-token") != "/run/itos-container/credentials/claude-token" {
		t.Fatal("credential targets changed")
	}
	if !strings.Contains(port.CredentialHelp(), port.CredentialGate+"\n"+port.CredentialCodexLogin+"\n") {
		t.Fatal("approval help does not give the Codex login sentence after the gate")
	}
}
