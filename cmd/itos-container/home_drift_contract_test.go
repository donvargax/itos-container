package main

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	sf "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// homeDriftFixture seeds a retained home whose top directory the mutation
// changes, with the approved owner unless the mutation says otherwise.
func homeDriftFixture(t *testing.T, mutate func(*sf.HomeRoot)) (*homeLocalFixture, sp.HomeGeneration) {
	t.Helper()
	f := newHomeLocalFixture(t, "1000", "1000")
	g := f.seedHome(t)
	root := f.engine.Roots[g.Name]
	mutate(&root)
	f.engine.Roots[g.Name] = root
	return f, g
}

// watchDrift reports whether a copy reached a worker that had already started.
// A positive redriftAt loosens the root again just before that numbered root
// read, as a change between the two checks would.
func (f *homeLocalFixture) watchDrift(g sp.HomeGeneration, redriftAt int) *bool {
	late, reads := new(bool), 0
	f.engine.HomeBefore = func(event string) {
		switch event {
		case "initialize":
			*late = *late || slices.Contains(f.engine.Events, "start")
		case "root":
			if reads++; reads == redriftAt {
				r := f.engine.Roots[g.Name]
				r.Mode = 0777
				f.engine.Roots[g.Name] = r
			}
		}
	}
	return late
}
func (f *homeLocalFixture) archiveCopies() (count int) {
	for _, event := range f.engine.HomeEvents {
		if event == "initialize" {
			count++
		}
	}
	return count
}
func (f *homeLocalFixture) started() bool { return slices.Contains(f.engine.Events, "start") }

// homeIntact requires the retained home to keep its volume, owner, scope
// record bytes and contents, and no run to allocate, remove or replace it.
func homeIntact(t *testing.T, f *homeLocalFixture, g sp.HomeGeneration, before []byte, volume sp.HomeObservation, owner sf.HomeRoot) {
	t.Helper()
	root := f.engine.Roots[g.Name]
	if len(f.engine.Homes) != 1 || f.engine.Homes[g.Name] != volume || root.UID != owner.UID || root.GID != owner.GID || root.Marker != "original" || !root.Directory {
		t.Fatal("retained home lost its volume, owner or contents", f.engine.Homes, root)
	}
	if !bytes.Equal(before, homeFixtureCodec{}.EncodeHome(f.scope())) {
		t.Fatal("protected scope record changed")
	}
	for _, event := range f.engine.HomeEvents {
		if event == "allocate" || event == "remove" {
			t.Fatal("home was allocated, removed or replaced", event)
		}
	}
}

func homeDriftRepair(t *testing.T, mode string) {
	bits, err := strconv.ParseInt(mode, 8, 32)
	if err != nil {
		t.Fatal("unknown drift mode", mode)
	}
	drifted, g := homeDriftFixture(t, func(r *sf.HomeRoot) { r.Mode = int(bits) })
	control, cg := homeDriftFixture(t, func(*sf.HomeRoot) {})
	owner, volume := drifted.engine.Roots[g.Name], drifted.engine.Homes[g.Name]
	before := homeFixtureCodec{}.EncodeHome(drifted.scope())
	late := drifted.watchDrift(g, 0)
	code, out, diagnostic := drifted.command(t, "run", "--", "probe")
	if code != 0 || drifted.archiveCopies() != 1 || *late || !drifted.started() || drifted.engine.Roots[g.Name].Mode != 0700 {
		t.Fatalf("drifted home %s was not set back before start: exit %d, %d copies, mode %o; %s", mode, code, drifted.archiveCopies(), drifted.engine.Roots[g.Name].Mode, diagnostic)
	}
	controlCode, controlOut, controlDiagnostic := control.command(t, "run", "--", "probe")
	if controlCode != 0 || control.archiveCopies() != 0 || control.engine.Roots[cg.Name].Mode != 0700 {
		t.Fatal("undrifted control sent a copy or failed", controlCode, controlDiagnostic)
	}
	if code != controlCode || out != controlOut || diagnostic != controlDiagnostic {
		t.Fatalf("repair changed the run's output: %d %q %q against %d %q %q", code, out, diagnostic, controlCode, controlOut, controlDiagnostic)
	}
	homeIntact(t, drifted, g, before, volume, owner)
	if s := drifted.scope().Generations[0]; s.Stage != "retained" || !s.Initialized || len(s.Claims) != 0 {
		t.Fatal("repair changed the generation", s)
	}
}

func homeDriftRefusal(t *testing.T, condition string) {
	rule, wantCode, wantCopies, redrift, fault := "run.home-refused", 1, 0, 0, ""
	mutate := func(r *sf.HomeRoot) { r.Mode = 0755 }
	switch condition {
	case "owner differs from the approved UID with mode 0755":
		mutate = func(r *sf.HomeRoot) { r.UID, r.Mode = "42", 0755 }
	case "group differs from the approved GID with mode 0777":
		mutate = func(r *sf.HomeRoot) { r.GID, r.Mode = "42", 0777 }
	case "mode 0755 and the repair copy fails":
		rule, wantCode, wantCopies, fault = "run.home-unavailable", 75, 1, "initialize"
	case "mode 0755 and the repair copy changes nothing":
		wantCopies, fault = 1, "ignore copy"
	case "mode 0755 set back and then 0777 again at the final check":
		wantCopies, redrift = 1, 3
	default:
		t.Fatal("unknown drift condition", condition)
	}
	defective, g := homeDriftFixture(t, mutate)
	control, cg := homeDriftFixture(t, func(r *sf.HomeRoot) { r.Mode = 0755 })
	owner, volume := defective.engine.Roots[g.Name], defective.engine.Homes[g.Name]
	before := homeFixtureCodec{}.EncodeHome(defective.scope())
	defective.engine.HomeFault = fault
	late := defective.watchDrift(g, redrift)
	code, _, diagnostic := defective.command(t, "run", "--", "probe")
	if code != wantCode || !strings.Contains(diagnostic, rule) || defective.archiveCopies() != wantCopies || defective.started() || *late {
		t.Fatalf("%s: exit %d, %d copies, started %v; %s; want %s exit %d after %d copies", condition, code, defective.archiveCopies(), defective.started(), diagnostic, rule, wantCode, wantCopies)
	}
	controlCode, _, controlDiagnostic := control.command(t, "run", "--", "probe")
	if controlCode != 0 || control.archiveCopies() != 1 || control.engine.Roots[cg.Name].Mode != 0700 {
		t.Fatal("drifted control was not set back", controlCode, controlDiagnostic)
	}
	defective.engine.HomeFault = ""
	homeIntact(t, defective, g, before, volume, owner)
	if len(defective.engine.Resources) != 0 && !strings.Contains(diagnostic, "stop") {
		t.Fatal("retained session resources have no stop retry", diagnostic)
	}
	ids, _ := defective.m.registry.List(t.Context())
	for _, id := range ids {
		if code, _, d := defective.command(t, "stop", id, "--json"); code != 0 {
			t.Fatal("stop did not remove the session resources", code, d)
		}
	}
	if len(defective.engine.Resources) != 0 {
		t.Fatal("session resources remain after stop", defective.engine.Resources)
	}
	homeIntact(t, defective, g, before, volume, owner)
}
