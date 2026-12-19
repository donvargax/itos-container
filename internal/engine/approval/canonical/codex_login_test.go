package canonical

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	manifestport "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
)

var codexPin = install{Name: "codex", Version: "0.177.3", SHA256: "385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850"}

func codexCandidate(t *testing.T, kind string, features ...string) (port.Candidate, settings) {
	t.Helper()
	r := porttest.Ready()
	r.Policy.Policy.Version = 3
	r.Policy.Policy.Credentials = []policyport.Credential{{Kind: kind, Source: "/home/p/.codex-login/auth.json"}}
	fields := map[string]manifestport.Value{}
	for _, key := range features {
		fields[key] = manifestport.Value{Kind: manifestport.Object}
	}
	r.Manifest.Effective.Configuration = manifestport.Value{Kind: manifestport.Object, Fields: map[string]manifestport.Value{"features": {Kind: manifestport.Object, Fields: fields}}}
	c := JSON{}.Candidate(r, "2001", "3001")
	var s settings
	if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
		t.Fatal(err)
	}
	return c, s
}

func TestACodexLoginApprovalRecordsThePinnedInstallUnlessTheProjectListsCodex(t *testing.T) {
	for name, row := range map[string]struct {
		kind     string
		features []string
		want     []install
	}{
		"no feature":        {"codex-login", nil, []install{codexPin}},
		"another feature":   {"codex-login", []string{"ghcr.io/x/node:1"}, []install{codexPin}},
		"a codex feature":   {"codex-login", []string{"ghcr.io/x/codex:1"}, nil},
		"another grant":     {"claude-token", nil, nil},
		"both kinds listed": {"codex-login", []string{"ghcr.io/x/node:1", "./codex"}, nil},
	} {
		c, s := codexCandidate(t, row.kind, row.features...)
		if !reflect.DeepEqual(s.Installs, row.want) {
			t.Errorf("%s: installs %v, want %v", name, s.Installs, row.want)
		}
		codec := JSON{}
		record := port.Record{Candidate: c, Generation: "1"}
		if got, failure := codec.Decode(c, codec.Encode(record)); failure != "" || got != record {
			t.Errorf("%s: the record was refused as %q", name, failure)
		}
	}
}

func TestARecordedInstallIsTheOneInstallBesideItsGrant(t *testing.T) {
	c, _ := codexCandidate(t, "codex-login")
	codec := JSON{}
	for name, row := range map[string]struct {
		change func(*settings)
		kept   bool
	}{
		"an older pin": {func(s *settings) { s.Installs[0].Version = "0.1.0" }, true},
		"another name": {func(s *settings) { s.Installs[0].Name = "other" }, false},
		"no version":   {func(s *settings) { s.Installs[0].Version = "" }, false},
		"a bad digest": {func(s *settings) { s.Installs[0].SHA256 = "abc" }, false},
		"twice":        {func(s *settings) { s.Installs = append(s.Installs, s.Installs[0]) }, false},
		"no grant":     {func(s *settings) { s.Credentials[0].Kind = "claude-token" }, false},
	} {
		var s settings
		if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		row.change(&s)
		changed := candidate(s, c.Project, c.Root)
		_, failure := codec.Decode(changed, codec.Encode(port.Record{Candidate: changed, Generation: "1"}))
		if (failure == "") != row.kept {
			t.Errorf("%s: failure = %q", name, failure)
		}
	}
}
