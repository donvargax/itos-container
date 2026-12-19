package domain

import (
	"context"
	"slices"
	"testing"

	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestARunWithAPiLoginMountsTheFileAndLinksItInTheRunsOwnFolder(t *testing.T) {
	r := newRig()
	r.files.PlanValue.PiLogin = "/private/auth.json"
	r.files.PlanValue.Project = map[string]any{"image": "x", "remoteUser": "dev", "remoteEnv": map[string]any{"PI_CODING_AGENT_DIR": "/the/project"}}
	r.run(context.Background(), session.Streams{}, "pi")
	args, _ := r.files.Written["runArgs"].([]any)
	if !slices.Contains(args, any("--mount=type=bind,source=/private/auth.json,target=/run/itos-container/credentials/pi-login")) {
		t.Errorf("runArgs = %v", args)
	}
	if env := r.files.Written["remoteEnv"].(map[string]any); env["PI_CODING_AGENT_DIR"] != "/home/dev/.pi/agent" {
		t.Errorf("remoteEnv = %v", env)
	}
	if len(r.cli.Calls) != 3 {
		t.Fatalf("%d calls", len(r.cli.Calls))
	}
	check := r.cli.Calls[1].Args
	want := []string{"--", "sh", "-c", `mkdir -p "$PI_CODING_AGENT_DIR" && ln -sfn /run/itos-container/credentials/pi-login "$PI_CODING_AGENT_DIR/auth.json"`}
	if got := check[len(check)-4:]; !slices.Equal(got, want) {
		t.Errorf("the check ran %q", got)
	}
}

func TestARunWithoutAPiLoginMountsAndNamesNothingOfPi(t *testing.T) {
	r := newRig()
	r.run(context.Background(), session.Streams{}, "git")
	if env := r.files.Written["remoteEnv"].(map[string]any); env["PI_CODING_AGENT_DIR"] != nil {
		t.Errorf("remoteEnv = %v", env)
	}
	for _, arg := range r.files.Written["runArgs"].([]any) {
		if text, _ := arg.(string); text == "--mount=type=bind,source=,target=/run/itos-container/credentials/pi-login" {
			t.Errorf("an empty login mount")
		}
	}
	if check := r.cli.Calls[1].Args; check[len(check)-1] != "true" {
		t.Errorf("the check ran %q", check)
	}
}
