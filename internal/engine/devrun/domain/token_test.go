package domain

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

func tokenRig() *rig {
	r := newRig()
	r.files.PlanValue.Token = "/private/claude-token"
	r.files.TokenValue = "the-token-value"
	return r
}

func TestARunWithATokenGivesItsValueToEveryExecAndNeverToUp(t *testing.T) {
	r := tokenRig()
	r.run(context.Background(), session.Streams{}, "claude", "-p", "hi")
	if len(r.cli.Calls) != 3 {
		t.Fatalf("%d calls, want up, the check and the command", len(r.cli.Calls))
	}
	for _, call := range r.cli.Calls {
		want := []string{"CLAUDE_CODE_OAUTH_TOKEN=the-token-value"}
		if call.Args[0] == "up" {
			want = nil // up would expand the variable anywhere the configuration names it
		}
		if !reflect.DeepEqual(call.Env, want) {
			t.Errorf("the %s call's Env = %q, want %q", call.Args[0], call.Env, want)
		}
		for _, arg := range call.Args {
			if strings.Contains(arg, "the-token-value") {
				t.Errorf("the %s call names the token in an argument", call.Args[0])
			}
		}
	}
	if env := r.files.Written["remoteEnv"].(map[string]any); env["CLAUDE_CODE_OAUTH_TOKEN"] != "${localEnv:CLAUDE_CODE_OAUTH_TOKEN}" {
		t.Errorf("remoteEnv = %v, want the reference", env)
	}
	if strings.Contains(strings.Join(mapStrings(r.files.Written), "\n"), "the-token-value") {
		t.Errorf("the generated configuration holds the token")
	}
}

func mapStrings(value any) []string {
	var out []string
	switch v := value.(type) {
	case string:
		out = append(out, v)
	case map[string]any:
		for key, item := range v {
			out = append(append(out, key), mapStrings(item)...)
		}
	case []any:
		for _, item := range v {
			out = append(out, mapStrings(item)...)
		}
	}
	return out
}

func TestARunWithoutATokenReadsNoSourceAndSetsNoVariable(t *testing.T) {
	r := newRig()
	r.files.TokenValue = "never-read"
	r.run(context.Background(), session.Streams{}, "git")
	if r.files.Tokens != 0 {
		t.Errorf("the source was read %d times", r.files.Tokens)
	}
	for _, call := range r.cli.Calls {
		if len(call.Env) != 0 {
			t.Errorf("the %s call's Env = %q, want none", call.Args[0], call.Env)
		}
	}
	if env := r.files.Written["remoteEnv"].(map[string]any); env["CLAUDE_CODE_OAUTH_TOKEN"] != nil {
		t.Errorf("remoteEnv = %v, want no token variable", env)
	}
}

func TestASourceThatCannotGiveATokenEndsTheRunBeforeAnythingIsCreated(t *testing.T) {
	r := tokenRig()
	r.files.TokenErr = port.ErrToken
	got := r.run(context.Background(), session.Streams{}, "git")
	if got.Outcome != session.CredentialRefused || len(r.cli.Calls) != 0 || len(r.files.Created) != 0 {
		t.Errorf("outcome %q, %d calls, %d directories; want credential-refused with none", got.Outcome, len(r.cli.Calls), len(r.files.Created))
	}
	if !errors.Is(r.files.TokenErr, port.ErrToken) {
		t.Fatal("setup")
	}
}

func TestOnlyUpIsGivenTheFeatureTheProductAdds(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Additional = `{"ghcr.io/x/claude-code@sha256:1":{}}`
	r.run(context.Background(), session.Streams{}, "git")
	for _, call := range r.cli.Calls {
		index := slices.Index(call.Args, "--additional-features")
		if call.Args[0] == "up" && (index < 0 || call.Args[index+1] != r.files.PlanValue.Additional) {
			t.Errorf("up was given %q, want --additional-features %s", call.Args, r.files.PlanValue.Additional)
		}
		if call.Args[0] == "exec" && index >= 0 {
			t.Errorf("an exec was given --additional-features, which the CLI's exec does not take: %q", call.Args)
		}
	}
}

func TestARunThatAddsNoFeatureGivesNoAdditionalFeatures(t *testing.T) {
	r := newRig()
	r.run(context.Background(), session.Streams{}, "git")
	for _, call := range r.cli.Calls {
		if slices.Contains(call.Args, "--additional-features") {
			t.Errorf("a call was given --additional-features: %q", call.Args)
		}
	}
}
