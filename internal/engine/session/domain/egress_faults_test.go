package domain

import (
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
	"testing"
)

func TestEgressRecoveryChecksNetworkOwnershipAndPresence(t *testing.T) {
	for _, fault := range []string{"foreign", "unavailable", "changed", "endpoints", "absent present", "intent foreign"} {
		t.Run(fault, func(t *testing.T) {
			runner, registry, engine, id, r := seedEgressSession(t, 9)
			if fault == "absent present" {
				r.Egress.Proxy.Stage = "absent"
				registry.Store.Records[registry.Records[id].Intent] = registry.Store.Codec.Encode(r)
			}
			if fault == "intent foreign" {
				r.Egress.Proxy.Stage = "intent"
				r.Egress.Proxy.ID = ""
				registry.Store.Records[registry.Records[id].Intent] = registry.Store.Codec.Encode(r)
				o := engine.Resources[engine.ProxyID]
				o.Kind = "foreign"
				engine.Resources[engine.ProxyID] = o
			}
			engine.After = func(event string) {
				if event != "proxy remove" {
					return
				}
				switch fault {
				case "foreign":
					engine.EgressFault = "network foreign"
				case "unavailable":
					engine.EgressFault = "network unavailable"
				case "changed":
					engine.EgressFault = "network changed"
				case "endpoints":
					for key, o := range engine.Networks {
						o.Endpoints = 2
						o.ContainerID = ""
						engine.Networks[key] = o
					}
				}
			}
			result := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Stop(t.Context(), id)
			want := port.Refused
			if fault == "unavailable" || fault == "endpoints" {
				want = port.Incomplete
			}
			if len(result.Failures) != 1 || result.Failures[0].Outcome != want || len(engine.Networks) != 2 || len(engine.Anchors) != 1 {
				t.Errorf("recovery %s = %#v", fault, result)
			}
			before := registry.Writes
			status := (Recovery{Registry: registry, Engine: engine, Refusals: runner.Refusals}).Status(t.Context())
			if fault != "endpoints" && (len(status.Failures) != 1 || status.Failures[0].Outcome != want) {
				t.Errorf("status lost ownership failure: %#v", status)
			}
			if registry.Writes != before {
				t.Error("status rewrote ownership")
			}
		})
	}
}
func TestEgressRecoveryRequiresAbsentWorker(t *testing.T) {
	_, registry, engine, id, _ := seedEgressSession(t, 8)
	s, failure := registry.Open(t.Context(), id, false)
	if failure != "" {
		t.Fatal(failure)
	}
	defer s.Close()
	b := registry.Store.Codec.(*f.Codec).Value
	c, failure := engine.OpenRun(t.Context(), b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer c.Close()
	if failure := releaseEgress(t.Context(), s.Intent(), c); failure != port.Refused {
		t.Error("released live worker's network", failure)
	}
	if failure := releaseAnchor(t.Context(), s.Intent(), c); failure != port.Refused {
		t.Error("released live egress anchor", failure)
	}
}
