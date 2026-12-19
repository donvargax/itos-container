package main

import (
	"strings"
	"testing"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	sf "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestHomeAdapterContracts(t *testing.T) {
	for _, backend := range []string{"memory", "disk"} {
		t.Run(backend, func(t *testing.T) {
			t.Setenv("SLICE_34_HOME_BACKEND", backend)
			t.Run("store", func(t *testing.T) {
				f := newHomeLocalFixture(t, "1000", "1000")
				sf.HomeStoreContract(t, f.service().Store, f.m.b)
			})
			t.Run("engine", func(t *testing.T) {
				f := newHomeLocalFixture(t, "1000", "1000")
				id := strings.Repeat("a", 64)
				reference := sp.HomeReference{Scope: homeFixtureCodec{}.Scope(f.m.b), ID: id, Name: "itos-container-home-" + id, Created: "2026-11-16T00:00:00Z"}
				f.engine.Seed(reference, reference.Created)
				sf.HomeEngineContract(t, f.runEngine(), f.m.b, reference)
			})
		})
	}
}
