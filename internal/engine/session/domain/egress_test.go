package domain

import (
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// egressHost holds what a controller keeps beside the registry and the engine.
type egressHost struct{ Refusals port.RefusalLog }

func egressSessionFixture(t *testing.T) (egressHost, *f.Registry, *f.RunEngine, string) {
	t.Helper()
	registry, engine, id := seededSession(t)
	codec := registry.Store.Codec.(*f.Codec)
	codec.Value = f.EgressBinding(codec.Value)
	engine.ProxyOutput = f.ProxyStdout
	return egressHost{&f.RefusalLog{}}, registry, engine, id
}
func seedEgressSession(t *testing.T, stage int) (egressHost, *f.Registry, *f.RunEngine, string, port.Record) {
	t.Helper()
	runner, registry, engine, id := egressSessionFixture(t)
	b := registry.Store.Codec.(*f.Codec).Value
	r := f.EgressRecords(b)[stage]
	original := registry.Records[id]
	original.Intent = port.Reference(b.Frozen.Project, r.NameToken())
	original.State = "running"
	registry.Records[id] = original
	r.Anchor.Session = id
	registry.Store.Records[original.Intent] = registry.Store.Codec.Encode(r)
	engine.Networks = map[string]port.NetworkObservation{}
	for _, kind := range []port.NetworkKind{port.InternalNetwork, port.EgressNetwork} {
		o := f.EgressNetwork(r, kind)
		if o.ID != "" {
			engine.Networks[o.ID] = o
		}
	}
	if r.Egress.Proxy.ID != "" && r.Egress.Proxy.Stage != "absent" {
		o := f.EgressProxy(r, b)
		o.Running, o.Started, o.Status, o.PID = true, true, "running", 123
		engine.Resources[o.ID] = o
		engine.ProxyID = o.ID
		for k, n := range engine.Networks {
			n.Endpoints, n.ContainerID = 1, o.ID
			engine.Networks[k] = n
		}
	}
	seedResources(engine, r, id)
	return runner, registry, engine, id, r
}
func TestEgressTeardownOrder(t *testing.T) {
	runner, registry, engine, id, r := seedEgressSession(t, 8)
	result := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Stop(t.Context(), id)
	if len(result.Failures) != 0 || len(result.Entries) != 1 || result.Entries[0].Cleanup != "complete" {
		t.Fatalf("teardown = %#v", result)
	}
	saved, _ := registry.Store.Codec.Decode(registry.Store.Records[registry.Records[id].Intent])
	if !saved.Completed() || len(engine.Resources) != 0 || len(engine.Networks) != 0 || len(engine.Anchors) != 0 || string(runner.Refusals.(*f.RefusalLog).Copies[id]) != f.ProxyStdout {
		t.Error("incomplete teardown", saved, engine.Events)
	}
	want := []string{"proxy SIGKILL", "proxy wait", "proxy copy", "proxy remove", "egress-network remove", "internal-network remove", "anchor remove"}
	var got []string
	for _, event := range engine.Events {
		if slices.Contains(want, event) {
			got = append(got, event)
		}
	}
	if !slices.Equal(got, want) {
		t.Error("teardown order", got, want, r.Egress.Proxy.ID)
	}
}
func TestEgressRecoveryAfterControllerLoss(t *testing.T) {
	runner, registry, engine, id, _ := seedEgressSession(t, 8)
	registry.Leases[id] = false
	result := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Stop(t.Context(), id)
	if len(result.Failures) != 0 || len(result.Entries) != 1 || result.Entries[0].Controller != "absent" || result.Entries[0].Cleanup != "complete" || !slices.Contains(engine.Events, "SIGTERM") {
		t.Errorf("lost controller recovery = %#v; %v", result, engine.Events)
	}
}
func TestEgressCopyFailureRetainsProxy(t *testing.T) {
	for _, fault := range []string{"begin", "write", "commit", "nil"} {
		t.Run(fault, func(t *testing.T) {
			runner, registry, engine, id, r := seedEgressSession(t, 9)
			log := runner.Refusals.(*f.RefusalLog)
			log.Fault = fault
			recovery := Recovery{Registry: registry, Engine: engine, Refusals: log}
			want := port.Incomplete
			if fault == "nil" {
				recovery.Refusals = nil
				want = port.Internal
			}
			result := recovery.Stop(t.Context(), id)
			if len(result.Failures) != 1 || result.Failures[0].Outcome != want || len(engine.Networks) != 2 || len(engine.Anchors) != 1 || engine.Resources[r.Egress.Proxy.ID].Running || len(result.Entries[0].Retry) == 0 {
				t.Errorf("copy failure did not retain stopped proxy: %#v", result)
			}
			log.Fault = ""
			recovery.Refusals = log
			result = recovery.Stop(t.Context(), id)
			if len(result.Failures) != 0 || result.Entries[0].Cleanup != "complete" || string(log.Copies[id]) != f.ProxyStdout {
				t.Errorf("copy retry failed: %#v", result)
			}
		})
	}
}
func TestEgressCopyGapReleasesResources(t *testing.T) {
	runner, registry, engine, id, r := seedEgressSession(t, 9)
	log := runner.Refusals.(*f.RefusalLog)
	log.Report = port.RefusalReport{Outcome: port.RefusalLogGap, Gaps: []port.RefusalGap{{First: 2, Last: 2}}}
	engine.ProxyOutput = strings.Replace(f.ProxyStdout, `"seq":2`, `"seq":3`, 1)
	result := (Recovery{Registry: registry, Engine: engine, Refusals: log}).Stop(t.Context(), id)
	if len(result.Failures) != 1 || result.Failures[0].Outcome != port.RefusalLogGap || !reflect.DeepEqual(result.Failures[0].Gaps, log.Report.Gaps) || len(result.Entries) != 1 || result.Entries[0].Cleanup != "complete" || len(result.Entries[0].Retry) != 0 || len(engine.Networks) != 0 || len(engine.Resources) != 0 || len(log.Copies[id]) == 0 {
		t.Errorf("committed gap lost or retained resources: %#v %v", result, r.Egress)
	}
}
func TestEgressRecoveryRefusesForeignResources(t *testing.T) {
	for _, fault := range []string{"name", "label", "id", "socket"} {
		t.Run(fault, func(t *testing.T) {
			runner, registry, engine, id, r := seedEgressSession(t, 9)
			o := engine.Resources[r.Egress.Proxy.ID]
			switch fault {
			case "name":
				o.Name = "foreign"
			case "label":
				o.Kind = "foreign"
			case "id":
				o.ID = strings.Repeat("f", 64)
			case "socket":
				engine.Replaced = true
			}
			engine.Resources[r.Egress.Proxy.ID] = o
			result := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Stop(t.Context(), id)
			if len(result.Failures) != 1 || result.Failures[0].Outcome != port.Refused || len(engine.Resources) != 1 || len(engine.Networks) != 2 || slices.Contains(engine.Events, "proxy remove") {
				t.Errorf("foreign resource changed: %#v %v", result, engine.Events)
			}
		})
	}
}
func TestEgressUncertainCreates(t *testing.T) {
	for _, found := range []bool{false, true} {
		runner, registry, engine, id, r := seedEgressSession(t, 1)
		if found {
			o := f.EgressNetwork(r, port.InternalNetwork)
			o.ID = strings.Repeat("a", 64)
			engine.Networks[o.ID] = o
		}
		result := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Stop(t.Context(), id)
		if found {
			if len(result.Failures) != 0 || result.Entries[0].Cleanup != "complete" {
				t.Error("owned uncertain create not adopted", result)
			}
		} else {
			if len(result.Failures) != 1 || result.Failures[0].Outcome != port.Incomplete || len(engine.Anchors) != 1 {
				t.Error("missing intent incorrectly fenced", result)
			}
		}
	}
}
func TestEgressStatus(t *testing.T) {
	for _, stage := range []int{6, 8, 9, 13} {
		runner, registry, engine, id, _ := seedEgressSession(t, stage)
		before := registry.Writes
		if stage == 13 {
			r := registry.Records[id]
			r.State = "stopped"
			registry.Records[id] = r
			engine.Networks = nil
			engine.Anchors = nil
		}
		result := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Status(t.Context())
		want := "pending"
		if stage == 13 {
			want = "complete"
		}
		if len(result.Failures) != 0 || len(result.Entries) != 1 || result.Entries[0].Cleanup != want || registry.Writes != before {
			t.Error("egress status", stage, result)
		}
	}
}
