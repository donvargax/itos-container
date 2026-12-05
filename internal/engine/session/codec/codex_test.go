package codec

import (
	"encoding/json"
	"strings"
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	mp "github.com/donvargax/itos-container/internal/engine/manifest/port"
	mf "github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestRecordsCarryTheCodexLoginDirectoryAsAPath(t *testing.T) {
	parser := &mf.Parser{}
	codec := JSON{Parser: parser}
	r := f.CredentialIntent(port.CredentialKinds{Claude: true})
	for _, directory := range []string{"", "/", "/home/person/.codex-login", "/ñ/login"} {
		r.CodexLogin = directory
		data := codec.Encode(r)
		parser.Value = credentialValue(t, data)
		if _, present := parser.Value.Fields["codex_login"]; present != (directory != "") {
			t.Fatalf("%q: member presence = %t", directory, present)
		}
		if got, fail := codec.Decode(data); fail != "" || got != r {
			t.Fatalf("%q: round trip refused: %q", directory, fail)
		}
	}
	r.CodexLogin = "/home/person/.codex-login"
	data := codec.Encode(r)
	for name, value := range map[string]mp.Value{
		"relative":   {Kind: mp.String, Text: "login"},
		"dot-dot":    {Kind: mp.String, Text: "/a/../b"},
		"trailing":   {Kind: mp.String, Text: "/a/"},
		"empty":      {Kind: mp.String, Text: ""},
		"backslash":  {Kind: mp.String, Text: "/a\\b"},
		"not string": {Kind: mp.Null},
		"number":     {Kind: mp.Number, Text: "1"},
	} {
		parser.Value = credentialValue(t, data)
		parser.Value.Fields["codex_login"] = value
		if _, fail := codec.Decode(data); fail != port.Invalid {
			t.Errorf("%s: accepted", name)
		}
	}
	parser.Value = credentialValue(t, data)
	parser.Value.Fields["extra"] = mp.Value{Kind: mp.String, Text: "x"}
	if _, fail := codec.Decode(data); fail != port.Invalid {
		t.Error("a record with an extra member beside the login directory was accepted")
	}
}

func TestBindingDerivesTheLoginDirectoryFromTheApprovedSource(t *testing.T) {
	for name, tc := range map[string]struct {
		grants []approval.CredentialGrant
		want   string
	}{
		"codex only":       {[]approval.CredentialGrant{{Kind: "codex-auth", Source: "/home/person/.codex-login/auth.json", Target: approval.CodexLoginTarget}}, "/home/person/.codex-login"},
		"root":             {[]approval.CredentialGrant{{Kind: "codex-auth", Source: "/auth.json", Target: approval.CodexLoginTarget}}, "/"},
		"claude and codex": {[]approval.CredentialGrant{{Kind: "claude-token", Source: "/vault/claude"}, {Kind: "codex-auth", Source: "/vault/login/auth.json", Target: approval.CodexLoginTarget}}, "/vault/login"},
		"claude only":      {[]approval.CredentialGrant{{Kind: "claude-token", Source: "/vault/claude"}}, ""},
		"none":             {nil, ""},
	} {
		settings, err := json.Marshal(map[string]any{"credentials": tc.grants})
		if err != nil {
			t.Fatal(err)
		}
		b := binding(approval.Record{Candidate: approval.Candidate{Canonical: string(settings)}}, approval.Frozen{})
		if b.CodexLogin != tc.want {
			t.Errorf("%s: login directory %q, want %q", name, b.CodexLogin, tc.want)
		}
		for i, grant := range tc.grants {
			if b.Credentials[i] != grant {
				t.Errorf("%s: grant %d not kept in order: %v", name, i, b.Credentials)
			}
		}
		if got := b.Intent(strings.Repeat("a", 64)).CodexLogin; got != tc.want {
			t.Errorf("%s: intent record names %q", name, got)
		}
	}
}
