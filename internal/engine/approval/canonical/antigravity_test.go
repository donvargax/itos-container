package canonical

import (
	"encoding/json"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
)

func TestAnAgyLoginCandidateBindsThePinnedInstallAndAnotherGrantNone(t *testing.T) {
	codec := JSON{}
	for kind, pinned := range map[string]bool{"agy-login": true, "claude-token": false} {
		r := porttest.Ready()
		r.Policy.Policy.Version = 3
		r.Policy.Policy.Credentials = []policyport.Credential{{Kind: kind, Source: "/private/login"}}
		c := codec.Candidate(r, "2001", "3001")
		var s settings
		if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		want := install{Name: "agy", Version: "1.5.27", SHA256: "7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2"}
		if pinned && (len(s.Installs) != 1 || s.Installs[0] != want) || !pinned && s.Installs != nil {
			t.Errorf("%s: installs %+v", kind, s.Installs)
		}
		record := port.Record{Candidate: c, Generation: "1"}
		if got, failure := codec.Decode(c, codec.Encode(record)); failure != "" || got != record {
			t.Errorf("%s: refused as %q", kind, failure)
		}
		changes := map[string]func(*settings){
			"a pin with no grant": func(s *settings) { s.Installs = []install{want}; s.Credentials[0].Kind = "claude-token" },
		}
		if pinned {
			changes = map[string]func(*settings){
				"no pin":      func(s *settings) { s.Installs = nil },
				"no version":  func(s *settings) { s.Installs[0].Version = "" },
				"a short sum": func(s *settings) { s.Installs[0].SHA256 = "abc" },
			}
		}
		for name, change := range changes {
			var changed settings
			if err := json.Unmarshal([]byte(c.Canonical), &changed); err != nil {
				t.Fatal(err)
			}
			change(&changed)
			bad := candidate(changed, c.Project, c.Root)
			if _, failure := codec.Decode(bad, codec.Encode(port.Record{Candidate: bad, Generation: "1"})); failure != "state.invalid" {
				t.Errorf("%s: %s: failure = %q", kind, name, failure)
			}
		}
	}
}
