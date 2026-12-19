package docker

import (
	"slices"
	"strings"
	"testing"

	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestRunEngineContracts(t *testing.T) {
	id := strings.Repeat("c", 64)
	t.Run("SDK", func(t *testing.T) {
		var api *seededAPI
		st.RunEngineContract(t, func() (sp.RunEngine, sp.Binding, string) {
			e, b, a, _ := seededFixture(t)
			r := st.RunIntent(b)
			a.exit, api = 7, a
			a.seedContainer(id, r.Name, b.ImageID, "running", recordLabels(r))
			return e, b, id
		})
		if !slices.Equal(api.signals, []string{id + " SIGKILL"}) {
			t.Error("signal did not name the full ID", api.signals)
		}
	})
	t.Run("memory", func(t *testing.T) {
		st.RunEngineContract(t, func() (sp.RunEngine, sp.Binding, string) {
			b, _, e := st.Fixture()
			e.Resources[id] = sp.Observation{ID: id, Status: "running", Running: true, Started: true, StatePresent: true}
			return &st.RunEngine{Engine: e, Exit: 7}, b, id
		})
	})
}

func TestOpenRunRefusesUnavailableOrChangedEngine(t *testing.T) {
	for _, tc := range []struct {
		failure rp.Failure
		want    sp.Outcome
	}{{rp.EngineUnavailable, sp.EnvironmentMissing}, {rp.EngineRemote, sp.Refused}} {
		e, b, pin := sdkFixture(t)
		pin.Failure = tc.failure
		if c, f := e.OpenRun(t.Context(), b); c != nil || f != tc.want {
			t.Fatal(tc.failure, c, f)
		}
	}
}
