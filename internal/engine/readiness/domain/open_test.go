package domain

import (
	"testing"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	policyfake "github.com/donvargax/itos-container/internal/engine/policy/port/porttest"
)

func openPolicy() policy.Value {
	value := version2(map[string]policy.Value{"mode": {Kind: policy.String, Text: "open"}})
	value.Fields["version"] = policy.Value{Kind: policy.Number, Number: policy.Decimal{Coefficient: "3", Exponent: "0"}}
	return value
}

func TestRoutedModesAreTheAllowlistAndOpen(t *testing.T) {
	for mode, want := range map[string]bool{"allowlist": true, "open": true, "offline": false, "": false} {
		if routed(mode) != want {
			t.Errorf("routed(%q) = %v, want %v", mode, !want, want)
		}
	}
}

func TestAnOpenRunObservesTheProxyImageAsTheAllowlistDoes(t *testing.T) {
	i, input, e, _ := egressFixture()
	i.AllowVersion3, i.Sources = true, admittingObserver{}
	i.Policy = &policyfake.Source{Value: openPolicy()}
	r := i.Inspect(input)
	if !r.Ready || r.ProxyImage == nil || r.ProxyImage.ID != e.Session.Images[proxyReference].ID {
		t.Fatalf("open run observations: %#v", r)
	}
}

func TestAnOpenRunNeedsAnEngineThatKnowsTheEgressAPI(t *testing.T) {
	i, input, e, _ := egressFixture()
	i.AllowVersion3, i.Sources = true, admittingObserver{}
	i.Policy = &policyfake.Source{Value: openPolicy()}
	e.Session.VersionData.Negotiated = "1.47"
	if r := i.Inspect(input); r.Ready {
		t.Fatalf("an old engine passed: %#v", r)
	}
}
