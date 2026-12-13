package canonical

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
)

func openCandidate(t *testing.T) (JSON, port.Candidate) {
	t.Helper()
	r := porttest.Ready()
	r.Policy.Policy.Version = 3
	r.Policy.Policy.Network.Mode = "open"
	return JSON{}, JSON{}.Candidate(r, "2000", "3000")
}

func TestAnOpenCandidateBindsTheModeAndTheProxyAndNoList(t *testing.T) {
	_, c := openCandidate(t)
	var s settings
	if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
		t.Fatal(err)
	}
	if s.Profile != "open-v1" || s.Policy.Network.Mode != "open" || s.Policy.Network.Allow != nil || s.Proxy == nil || s.Proxy.Image != ProxyImage {
		t.Errorf("settings = %+v", s)
	}
	if offline := (JSON{}).Candidate(porttest.Ready(), "2000", "3000"); offline.Fingerprint == c.Fingerprint || strings.Contains(offline.Canonical, "open-v1") {
		t.Error("an offline candidate shares the open one's fingerprint")
	}
}

func TestAnOpenRecordIsValidOnlyAtVersion3WithItsProxyAndNoList(t *testing.T) {
	codec, c := openCandidate(t)
	record := port.Record{Candidate: c, Generation: "1"}
	if got, failure := codec.Decode(c, codec.Encode(record)); failure != "" || got != record {
		t.Fatalf("a valid open record: %v", failure)
	}
	for name, change := range map[string]func(*settings){
		"version 2":    func(s *settings) { s.Policy.Version = 2 },
		"version 1":    func(s *settings) { s.Policy.Version = 1 },
		"a list":       func(s *settings) { s.Policy.Network.Allow = []string{"a.example"} },
		"no proxy":     func(s *settings) { s.Proxy = nil },
		"a bad pin":    func(s *settings) { s.Proxy = &proxy{Image: "busybox"} },
		"no mode":      func(s *settings) { s.Policy.Network.Mode = "offline" },
		"an empty pin": func(s *settings) { s.Proxy = &proxy{} },
	} {
		var s settings
		if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		change(&s)
		changed := candidate(s, c.Project, c.Root)
		if _, failure := codec.Decode(changed, codec.Encode(port.Record{Candidate: changed, Generation: "1"})); failure != "state.invalid" {
			t.Errorf("%s: failure = %q", name, failure)
		}
	}
}

// An open policy with credentials, a home or both is stored and matched as the allowlist's is: the
// profile name carries each, and the record that names them is valid.
func TestAnOpenApprovalWithCredentialsOrAHomeIsStoredAndMatched(t *testing.T) {
	for name, want := range map[string]struct {
		credentials, home bool
		profile           string
	}{
		"credentials":          {true, false, "open-credentials-v1"},
		"home":                 {false, true, "open-home-v1"},
		"credentials and home": {true, true, "open-credentials-home-v1"},
	} {
		r := porttest.Ready()
		r.Policy.Policy.Version = 3
		r.Policy.Policy.Network.Mode = "open"
		if want.credentials {
			r.Policy.Policy.Credentials = []policyport.Credential{{Kind: "github-token", Source: "/private/token"}}
		}
		if want.home {
			r.Policy.Policy.Home = &policyport.Home{Storage: "volume"}
		}
		codec := JSON{}
		c := codec.Candidate(r, "2001", "3001")
		var s settings
		if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil || s.Profile != want.profile {
			t.Fatalf("%s: profile %q, %v; want %q", name, s.Profile, err, want.profile)
		}
		record := port.Record{Candidate: c, Generation: "1"}
		if got, failure := codec.Decode(c, codec.Encode(record)); failure != "" || got != record {
			t.Errorf("%s: the record of the profile %s was refused as %q", name, want.profile, failure)
		}
	}
}

func TestAnOpenApprovalWithCredentialsNeedsVersion3AndItsProxy(t *testing.T) {
	r := porttest.Ready()
	r.Policy.Policy.Version = 3
	r.Policy.Policy.Network.Mode = "open"
	r.Policy.Policy.Credentials = []policyport.Credential{{Kind: "github-token", Source: "/private/token"}}
	codec := JSON{}
	c := codec.Candidate(r, "2001", "3001")
	for name, change := range map[string]func(*settings){
		"version 2": func(s *settings) { s.Policy.Version = 2 },
		"no proxy":  func(s *settings) { s.Proxy = nil },
		"a list":    func(s *settings) { s.Policy.Network.Allow = []string{"a.example"} },
	} {
		var s settings
		if err := json.Unmarshal([]byte(c.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		change(&s)
		changed := candidate(s, c.Project, c.Root)
		if _, failure := codec.Decode(changed, codec.Encode(port.Record{Candidate: changed, Generation: "1"})); failure != "state.invalid" {
			t.Errorf("%s: failure = %q", name, failure)
		}
	}
}
