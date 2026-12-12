package domain

import (
	"testing"

	manifestport "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func settingsWith(keys ...string) *manifestport.Settings {
	features := map[string]manifestport.Value{}
	for _, key := range keys {
		features[key] = manifestport.Value{}
	}
	return &manifestport.Settings{Configuration: manifestport.Value{Fields: map[string]manifestport.Value{"features": {Fields: features}}}}
}

func grant(kinds ...string) *policyport.Policy {
	p := &policyport.Policy{}
	for _, kind := range kinds {
		p.Credentials = append(p.Credentials, policyport.Credential{Kind: kind, Source: "/s"})
	}
	return p
}

func TestHarnessFeatureIsAddedForAClaudeGrantWhoseProjectLacksIt(t *testing.T) {
	if got := harnessFeature(grant("claude-token"), settingsWith("ghcr.io/devcontainers/features/node:1")); got != port.ClaudeCodeKey {
		t.Errorf("harnessFeature = %q, want %q", got, port.ClaudeCodeKey)
	}
	if got := harnessFeature(grant("claude-token"), &manifestport.Settings{}); got != port.ClaudeCodeKey {
		t.Errorf("a project with no features: harnessFeature = %q", got)
	}
}

func TestHarnessFeatureAddsNothingWithoutAClaudeGrant(t *testing.T) {
	for name, p := range map[string]*policyport.Policy{"no policy": nil, "no grant": grant(), "a github grant": grant("github-token")} {
		if got := harnessFeature(p, settingsWith()); got != "" {
			t.Errorf("%s: harnessFeature = %q, want none", name, got)
		}
	}
	if got := harnessFeature(grant("claude-token"), nil); got != "" {
		t.Errorf("no settings: harnessFeature = %q, want none", got)
	}
}

func TestHarnessFeatureAddsNothingWhenTheProjectListsItUnderAnyTagOrDigest(t *testing.T) {
	for _, key := range []string{
		port.ClaudeCodeFeature, port.ClaudeCodeKey, port.ClaudeCodeFeature + ":latest",
		port.ClaudeCodeFeature + "@sha256:1111111111111111111111111111111111111111111111111111111111111111",
	} {
		if got := harnessFeature(grant("claude-token"), settingsWith(key)); got != "" {
			t.Errorf("a project listing %q: harnessFeature = %q, want none", key, got)
		}
	}
}

func TestNamesClaudeCodeMatchesTheWholeNameOnly(t *testing.T) {
	if port.NamesClaudeCode(port.ClaudeCodeFeature+"-extra:1") || port.NamesClaudeCode("x/"+port.ClaudeCodeFeature) {
		t.Error("a longer name was taken for the claude-code feature")
	}
}
