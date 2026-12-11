package port

import "testing"

func TestNamesClaudeCodeTakesAnyTagOrDigestAndOnlyThatName(t *testing.T) {
	for key, want := range map[string]bool{
		ClaudeCodeFeature:                  true,
		ClaudeCodeKey:                      true,
		ClaudeCodeFeature + ":latest":      true,
		ClaudeCodeFeature + "@sha256:abcd": true,
		ClaudeCodeFeature + ":1@sha256:ab": true,
		ClaudeCodeFeature + "-extra:1":     false,
		"x/" + ClaudeCodeFeature:           false,
		"localhost:5000/other":             false,
		"":                                 false,
	} {
		if got := NamesClaudeCode(key); got != want {
			t.Errorf("NamesClaudeCode(%q) = %v, want %v", key, got, want)
		}
	}
}
