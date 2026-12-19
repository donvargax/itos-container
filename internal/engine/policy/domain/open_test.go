package domain_test

import (
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/policy/domain"
	"github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/policy/port/porttest"
)

// versioned is a minimal file of the given version with the given network.
func versioned(version string, network port.Value) port.Value {
	root := version2(network)
	root.Fields["version"] = number(version, "0")
	return root
}

func openNetwork(extra map[string]port.Value) port.Value {
	fields := map[string]port.Value{"mode": text("open")}
	for k, v := range extra {
		fields[k] = v
	}
	return object(fields)
}

func TestOpenIsAModeOfVersion3(t *testing.T) {
	got := domain.Inspect(&porttest.Source{Value: versioned("3", openNetwork(nil))}, nil)
	want := &port.Policy{Version: 3, Manifest: "a.json", Network: port.Network{Mode: "open"}}
	if !reflect.DeepEqual(got.Policy, want) || len(got.Issues) != 0 {
		t.Fatalf("got %#v", got)
	}
}

func TestOpenIsRefusedBeforeVersion3WithTheFixOfItsVersion(t *testing.T) {
	for _, version := range []string{"1", "2"} {
		root := versioned(version, openNetwork(nil))
		if version == "1" {
			root = minimal()
			root.Fields["network"] = openNetwork(nil)
		}
		got := domain.Inspect(&porttest.Source{Value: root}, nil)
		want := []port.Issue{{Kind: port.NetworkMode, Path: []string{"network", "mode"}, Version: int(version[0] - '0')}}
		if got.Policy != nil || !reflect.DeepEqual(got.Issues, want) {
			t.Errorf("version %s: got %#v", version, got)
		}
	}
}

func TestAListBesideOpenIsRefusedEvenWhenEmpty(t *testing.T) {
	for name, list := range map[string]port.Value{"a name": array(text("a.example")), "none": array()} {
		root := versioned("3", openNetwork(map[string]port.Value{"allow": list}))
		got := domain.Inspect(&porttest.Source{Value: root}, identity("a.example"))
		want := []port.Issue{{Kind: port.AllowOffline, Path: []string{"network", "allow"}, Version: 3}}
		if got.Policy == nil && len(got.Issues) == 0 || !reflect.DeepEqual(got.Issues, want) {
			t.Errorf("%s: got %#v", name, got)
		}
	}
}

func TestVersion3KeepsTheAllowlistAndRefusesOtherModes(t *testing.T) {
	got := domain.Inspect(&porttest.Source{Value: versioned("3", allowlist("a.example"))}, identity("a.example"))
	if got.Policy == nil || got.Policy.Network.Mode != "allowlist" || len(got.Issues) != 0 {
		t.Errorf("allowlist at version 3: %#v", got)
	}
	got = domain.Inspect(&porttest.Source{Value: versioned("3", object(map[string]port.Value{"mode": text("closed")}))}, nil)
	want := []port.Issue{{Kind: port.NetworkMode, Path: []string{"network", "mode"}, Version: 3}}
	if got.Policy != nil || !reflect.DeepEqual(got.Issues, want) {
		t.Errorf("another mode: %#v", got)
	}
}
