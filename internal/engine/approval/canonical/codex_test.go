package canonical

import (
	"encoding/json"
	"testing"

	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
)

func codexReady() (JSON, port.Candidate) {
	ready := porttest.Ready()
	ready.Policy.Policy.Version = 3
	ready.Policy.Policy.Credentials = []policyport.Credential{{Kind: "codex-auth", Source: "/vault/login/auth.json"}, {Kind: "claude-token", Source: "/vault/claude"}}
	return JSON{}, JSON{}.Candidate(ready, "2000", "3000")
}

func TestCodexGrantTargetIsTheFixedLoginDirectory(t *testing.T) {
	codec, c := codexReady()
	var s settings
	if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Credentials) != 2 || s.Credentials[0].Kind != "claude-token" || s.Credentials[0].Target != "/run/itos-container/credentials/claude-token" ||
		s.Credentials[1] != (port.CredentialGrant{Kind: "codex-auth", Source: "/vault/login/auth.json", Target: "/run/itos-container/codex-login"}) {
		t.Fatalf("grants = %#v", s.Credentials)
	}
	record := port.Record{Candidate: c, Generation: "1"}
	if got, failure := codec.Decode(c, codec.Encode(record)); failure != "" || got != record {
		t.Fatalf("approved Codex grant refused: %q", failure)
	}
}

func TestCodexGrantRefusesAnyOtherTarget(t *testing.T) {
	codec, c := codexReady()
	if _, failure := codec.Decode(c, codec.Encode(port.Record{Candidate: c, Generation: "1"})); failure != "" {
		t.Fatalf("the fixed Codex target was refused: %q", failure)
	}
	for name, target := range map[string]string{
		"credentials directory": "/run/itos-container/credentials/codex-auth",
		"login subdirectory":    "/run/itos-container/codex-login/auth.json",
		"elsewhere":             "/run/other",
	} {
		var s settings
		if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		s.Credentials[1].Target = target
		changed := candidate(s)
		record := port.Record{Candidate: changed, Generation: "1"}
		if _, failure := codec.Decode(changed, codec.Encode(record)); failure != "state.invalid" {
			t.Errorf("%s: accepted a Codex target %q", name, target)
		}
	}
	var s settings
	_ = json.Unmarshal([]byte(c.Canonical), &s)
	s.Credentials[0].Target = "/run/itos-container/codex-login"
	changed := candidate(s)
	if _, failure := codec.Decode(changed, codec.Encode(port.Record{Candidate: changed, Generation: "1"})); failure != "state.invalid" {
		t.Error("accepted the Codex target for another kind")
	}
}
