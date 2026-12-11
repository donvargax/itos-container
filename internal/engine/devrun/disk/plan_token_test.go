package disk

import (
	"strings"
	"testing"
)

func planSettings(credentials, features string) string {
	return `{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"credentials":` + credentials +
		`,"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}},"devcontainer":{"features":` + features + `}}`
}

func TestAPlanWithAClaudeGrantNamesItsSourceAndTheFeatureItAdds(t *testing.T) {
	grants := `[{"kind":"github-token","source":"/g","target":"/t"},{"kind":"claude-token","source":"/home/p/claude-token","target":"/t"}]`
	features := `[{"id":"` + claudeID + `","type":"oci","digest":"` + claudeDigest + `"}]`
	plan, err := Files{}.Plan(planSettings(grants, features))
	if err != nil {
		t.Fatal(err)
	}
	if plan.Token != "/home/p/claude-token" {
		t.Errorf("Token = %q, want the claude-token grant's source and not the other grant's", plan.Token)
	}
	if want := `{"ghcr.io/anthropics/devcontainer-features/claude-code@` + claudeDigest + `":{}}`; plan.Additional != want {
		t.Errorf("Additional = %q, want %q", plan.Additional, want)
	}
	if len(plan.Pins) != 0 {
		t.Errorf("Pins = %+v, want none for the added feature", plan.Pins)
	}
}

func TestAPlanWithAGrantWhoseApprovalHoldsNoFeatureIsAnError(t *testing.T) {
	grants := `[{"kind":"claude-token","source":"/home/p/claude-token","target":"/t"}]`
	if plan, err := (Files{}).Plan(planSettings(grants, `[]`)); err == nil || !strings.Contains(err.Error(), "claude") {
		t.Errorf("plan %+v, error %v; want an error naming the missing feature", plan, err)
	}
}

func TestAPlanWithNoClaudeGrantHasNoTokenAndAddsNothing(t *testing.T) {
	plan, err := Files{}.Plan(planSettings(`[{"kind":"github-token","source":"/g","target":"/t"}]`, `[]`))
	if err != nil || plan.Token != "" || plan.Additional != "" {
		t.Errorf("plan %+v, error %v; want no token and no added feature", plan, err)
	}
}
