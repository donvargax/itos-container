package domain

import (
	"reflect"
	"testing"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	policyfake "github.com/donvargax/itos-container/internal/engine/policy/port/porttest"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// expandingObserver expands "~/" like the shared observer and counts observations.
type expandingObserver struct {
	boundaries, inspections int
	issues, laterIssues     []port.CredentialIssue
}

func (o *expandingObserver) Boundary() port.CredentialResult {
	o.boundaries++
	return port.CredentialResult{}
}

func (o *expandingObserver) Inspect(grants []policy.Credential) port.CredentialResult {
	o.inspections++
	expanded, _ := ExpandCredentials("/home/person", grants)
	issues := o.issues
	if o.inspections > 1 {
		issues = o.laterIssues
	}
	return port.CredentialResult{Grants: expanded, Issues: issues}
}

func onceFixture(source string) (Inspector, port.Input, *expandingObserver) {
	i, input, _, _ := fixture()
	i.AllowVersion3 = true
	value := version3Credentials("claude-token")
	value.Fields["credentials"].Items[0].Fields["source"] = policy.Value{Kind: policy.String, Text: source}
	i.Policy = &policyfake.Source{Value: value}
	observer := &expandingObserver{}
	i.Sources = observer
	return i, input, observer
}

func TestInspectorObservesSourcesOnceBeforeTheEngine(t *testing.T) {
	i, input, observer := onceFixture("~/token")
	result := i.Inspect(input)
	if !result.Ready || observer.boundaries != 1 || observer.inspections != 1 {
		t.Fatalf("sources were not observed exactly once: %#v %d %d", result.Issues, observer.boundaries, observer.inspections)
	}
	if got := result.Policy.Policy.Credentials; len(got) != 1 || got[0].Source != "/home/person/token" {
		t.Fatalf("the one observation did not expand the sources: %#v", got)
	}
}

func TestInspectorNeverRereadsASourceAfterTheEngine(t *testing.T) {
	i, input, observer := onceFixture("/synthetic/claude-token")
	observer.laterIssues = []port.CredentialIssue{{Rule: "credential.permissions", Index: 0}}
	result := i.Inspect(input)
	if !result.Ready || observer.inspections != 1 || len(result.Credentials.Issues) != 0 {
		t.Fatalf("a source was read again after the engine: %#v %d %#v", result.Issues, observer.inspections, result.Credentials)
	}
}

func TestInspectCarryingObservesNoSource(t *testing.T) {
	i, input, observer := onceFixture("~/token")
	review := i.Inspect(input)
	carried := *review.Credentials
	carried.Warnings.Used = 1
	observer.boundaries, observer.inspections = 0, 0
	result := i.InspectCarrying(input, &carried)
	if !result.Ready || observer.boundaries != 0 || observer.inspections != 0 {
		t.Fatalf("a carried inspection observed sources: %#v %d %d", result.Issues, observer.boundaries, observer.inspections)
	}
	if !reflect.DeepEqual(*result.Credentials, carried) || result.Credentials == &carried {
		t.Fatalf("the carried observation changed: %#v", result.Credentials)
	}
	if !reflect.DeepEqual(result.Policy.Policy.Credentials, review.Policy.Policy.Credentials) {
		t.Fatalf("the carried inspection did not see the reviewed sources: %#v", result.Policy.Policy.Credentials)
	}
}

func TestInspectCarryingLeavesAChangedGrantAsWritten(t *testing.T) {
	for name, tc := range map[string]struct{ reviewed, current string }{
		"repointed":        {"~/token", "~/other"},
		"repointed path":   {"/synthetic/claude-token", "/synthetic/other"},
		"written to path":  {"~/token", "/home/person/token"},
		"same written":     {"/synthetic/claude-token", "/synthetic/claude-token"},
		"same home source": {"~/token", "~/token"},
	} {
		t.Run(name, func(t *testing.T) {
			i, input, _ := onceFixture(tc.reviewed)
			carried := *i.Inspect(input).Credentials
			i.Policy = onceFixturePolicy(tc.current)
			result := i.InspectCarrying(input, &carried)
			got := result.Policy.Policy.Credentials[0].Source
			expandedReview, _ := ExpandCredentials("/home/person", []policy.Credential{{Kind: "claude-token", Source: tc.reviewed}})
			if same := got == expandedReview[0].Source; same != (name != "repointed" && name != "repointed path") {
				t.Fatalf("carried grants for %s: reviewed %q, current %q, candidate source %q", name, tc.reviewed, tc.current, got)
			}
			if name == "repointed" && got != "~/other" {
				t.Fatalf("a repointed grant was replaced by the reviewed source: %q", got)
			}
		})
	}
}

func onceFixturePolicy(source string) *policyfake.Source {
	value := version3Credentials("claude-token")
	value.Fields["credentials"].Items[0].Fields["source"] = policy.Value{Kind: policy.String, Text: source}
	return &policyfake.Source{Value: value}
}

func TestCarriedForRequiresTheSameKindsAndSources(t *testing.T) {
	grant := func(kind, source string) policy.Credential { return policy.Credential{Kind: kind, Source: source} }
	for name, tc := range map[string]struct {
		written, expanded []policy.Credential
		want              bool
	}{
		"same":            {[]policy.Credential{grant("claude-token", "/a")}, []policy.Credential{grant("claude-token", "/a")}, true},
		"home":            {[]policy.Credential{grant("claude-token", "~/a")}, []policy.Credential{grant("claude-token", "/h/a")}, true},
		"other home path": {[]policy.Credential{grant("claude-token", "~/a")}, []policy.Credential{grant("claude-token", "/h/b")}, false},
		"other source":    {[]policy.Credential{grant("claude-token", "/a")}, []policy.Credential{grant("claude-token", "/b")}, false},
		"other kind":      {[]policy.Credential{grant("github-token", "/a")}, []policy.Credential{grant("claude-token", "/a")}, false},
		"second differs":  {[]policy.Credential{grant("claude-token", "/a"), grant("github-token", "/b")}, []policy.Credential{grant("claude-token", "/a"), grant("github-token", "/c")}, false},
	} {
		if got := carriedFor(tc.written, tc.expanded); got != tc.want {
			t.Fatalf("%s: %v", name, got)
		}
	}
}
