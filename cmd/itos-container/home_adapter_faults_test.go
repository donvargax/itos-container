package main

import (
	"strings"
	"testing"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestHomeSDKRejectsLatePinChanges(t *testing.T) {
	t.Setenv("SLICE_34_HOME_BACKEND", "disk")
	f := newHomeLocalFixture(t, "1000", "1000")
	_, _, g := f.seedHomeSession(t, "unstarted")
	c, failure := f.runEngine().OpenRun(t.Context(), f.m.b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer c.Close()
	h := c.(sp.HomeConnection)
	f.engine.Replaced = true
	if _, got := h.InspectHome(t.Context(), g.Name); got != sp.Changed {
		t.Fatal(got)
	}
	if got := h.RemoveHome(t.Context(), g.Name); got != sp.Refused {
		t.Fatal(got)
	}
	f.engine.Replaced = false
	for _, event := range []string{"inspect", "remove"} {
		f.engine.HomeBefore = func(seen string) {
			if seen == event {
				f.engine.Replaced = true
			}
		}
		if event == "inspect" {
			if _, got := h.InspectHome(t.Context(), g.Name); got != sp.Changed {
				t.Fatal(got)
			}
		} else {
			if got := h.RemoveHome(t.Context(), g.Name); got != sp.Refused {
				t.Fatal(got)
			}
		}
		f.engine.Replaced = false
	}
}

func TestHomeStatusArgumentsRefuseBeforeDiscovery(t *testing.T) {
	f := newHomeLocalFixture(t, "1000", "1000")
	code, out, d := f.command(t, "status", "--homes", "unexpected", "--json")
	if code != 2 || !strings.Contains(d, "recovery.usage") || len(f.engine.Events) != 0 || len(f.homes.Scopes) != 0 {
		t.Fatal(code, out, d)
	}
}
