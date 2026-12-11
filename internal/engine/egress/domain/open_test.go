package domain_test

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/egress/domain"
	"github.com/donvargax/itos-container/internal/engine/egress/port"
)

func TestJudgeOpen(t *testing.T) {
	for _, c := range []struct {
		name   string
		input  string
		pass   bool
		reason port.Reason
		fields [3]string // method, target, port
	}{
		{"a host name", head("CONNECT api.example.com:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "api.example.com", "443"}},
		{"a name no list holds", head("CONNECT unlisted.example:443 HTTP/1.0"), true, "", [3]string{"CONNECT", "unlisted.example", "443"}},
		{"a public IPv4 literal", head("CONNECT 93.184.216.34:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "93.184.216.34", "443"}},
		{"a private IPv4 literal", head("CONNECT 10.0.0.5:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "10.0.0.5", "443"}},
		{"another private IPv4 literal", head("CONNECT 192.168.1.1:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "192.168.1.1", "443"}},
		{"a loopback IPv4 literal", head("CONNECT 127.0.0.1:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "127.0.0.1", "443"}},
		{"a bracketed IPv6 literal", head("CONNECT [::1]:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "[::1]", "443"}},
		{"localhost", head("CONNECT localhost:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "localhost", "443"}},
		{"an upper case name", head("CONNECT API.Example.COM:443 HTTP/1.1"), true, "", [3]string{"CONNECT", "API.Example.COM", "443"}},
		{"headers unread and bytes after the head", "CONNECT a.example:443 HTTP/1.1\r\nHost: b.example:80\r\n\r\n\x16\x03", true, "", [3]string{"CONNECT", "a.example", "443"}},
		{"port 80", head("CONNECT api.example.com:80 HTTP/1.1"), false, port.Port, [3]string{"CONNECT", "api.example.com", "80"}},
		{"port 22", head("CONNECT api.example.com:22 HTTP/1.1"), false, port.Port, [3]string{"CONNECT", "api.example.com", "22"}},
		{"port 8443", head("CONNECT api.example.com:8443 HTTP/1.1"), false, port.Port, [3]string{"CONNECT", "api.example.com", "8443"}},
		{"port 0", head("CONNECT api.example.com:0 HTTP/1.1"), false, port.Port, [3]string{"CONNECT", "api.example.com", "0"}},
		{"port 443x", head("CONNECT api.example.com:443x HTTP/1.1"), false, port.Malformed, [3]string{"CONNECT", "", ""}},
		{"port 00443", head("CONNECT api.example.com:00443 HTTP/1.1"), false, port.Port, [3]string{"CONNECT", "api.example.com", "00443"}},
		{"a private address on port 80", head("CONNECT 10.0.0.5:80 HTTP/1.1"), false, port.Port, [3]string{"CONNECT", "10.0.0.5", "80"}},
		{"no port", head("CONNECT api.example.com HTTP/1.1"), false, port.Malformed, [3]string{"CONNECT", "", ""}},
		{"an empty port", head("CONNECT api.example.com: HTTP/1.1"), false, port.Malformed, [3]string{"CONNECT", "", ""}},
		{"not CONNECT", head("GET http://api.example.com:443/ HTTP/1.1"), false, port.NotConnect, [3]string{"GET", "", ""}},
		{"a lower case method", head("connect api.example.com:443 HTTP/1.1"), false, port.NotConnect, [3]string{"", "", ""}},
		{"a head with no end", "CONNECT api.example.com:443 HTTP/1.1\r\n", false, port.Malformed, [3]string{"", "", ""}},
		{"a request line of two parts", head("CONNECT api.example.com:443"), false, port.Malformed, [3]string{"", "", ""}},
		{"another HTTP version", head("CONNECT api.example.com:443 HTTP/2"), false, port.Malformed, [3]string{"", "", ""}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := domain.JudgeOpen([]byte(c.input))
			if got.Pass != c.pass || got.Reason != c.reason {
				t.Fatalf("JudgeOpen = pass %v reason %q; want pass %v reason %q", got.Pass, got.Reason, c.pass, c.reason)
			}
			if c.pass && (got.Method != c.fields[0] || got.Target != c.fields[1] || got.Port != c.fields[2]) {
				t.Errorf("fields = %q %q %q; want %q", got.Method, got.Target, got.Port, c.fields)
			}
		})
	}
}

func TestJudgeOpenLeavesTheBytesAfterTheHead(t *testing.T) {
	input := "CONNECT a.example:443 HTTP/1.1\r\nHost: a.example:443\r\n\r\n\x16\x03\x01"
	got := domain.JudgeOpen([]byte(input))
	if !got.Pass || input[got.Tunnel:] != "\x16\x03\x01" {
		t.Errorf("Tunnel = %d leaves %q; want the hello bytes", got.Tunnel, input[got.Tunnel:])
	}
}

// The allowlist's own judge is the same as before open was added: a name not on its list, an address
// and a port other than 443 are still refused.
func TestTheAllowlistJudgeIsUnchangedBesideOpen(t *testing.T) {
	allow := list(t, "listed.example")
	for _, c := range []struct {
		input  string
		reason port.Reason
	}{
		{head("CONNECT unlisted.example:443 HTTP/1.1"), port.NotListed},
		{head("CONNECT 10.0.0.5:443 HTTP/1.1"), port.LiteralIP},
		{head("CONNECT [::1]:443 HTTP/1.1"), port.LiteralIP},
		{head("CONNECT listed.example:80 HTTP/1.1"), port.Port},
		{head("CONNECT LISTED.example:443 HTTP/1.1"), port.NotCanonical},
	} {
		if got := allow.Judge([]byte(c.input)); got.Pass || got.Reason != c.reason {
			t.Errorf("Allowlist.Judge(%q) = pass %v reason %q; want refused as %q", c.input, got.Pass, got.Reason, c.reason)
		}
	}
	if got := allow.Judge([]byte(head("CONNECT listed.example:443 HTTP/1.1"))); !got.Pass {
		t.Errorf("a listed name on 443 was refused as %q", got.Reason)
	}
}
