package domain

import (
	"slices"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func (x homeFixture) copies() (count int) {
	for _, event := range x.engine.HomeEvents {
		if event == "initialize" {
			count++
		}
	}
	return count
}

func driftedHomeFixture(mode int) (homeFixture, port.HomeGeneration) {
	x := domainHomeFixture()
	g := x.seed()
	r := x.engine.Roots[g.Name]
	r.Mode = mode
	x.engine.Roots[g.Name] = r
	return x, g
}

// setBackOnce runs a retained home whose top directory drifted and requires
// the one repair copy that sets it back before the worker starts, so a test
// that goes on to refuse a later change proves the repair came first.
func setBackOnce(t *testing.T, x homeFixture, name string) {
	t.Helper()
	result := x.run(t)
	if result.Outcome != "" || !result.Started || x.copies() != 1 {
		t.Fatalf("drifted home was not set back once before start: %+v, %d copies", result, x.copies())
	}
	if got := x.engine.Roots[name]; got.Mode != 0700 || got.Marker != "retained" || got.UID != x.b.UID || got.GID != x.b.GID {
		t.Fatal("repair changed more than the mode", got)
	}
	if slices.Contains(x.engine.HomeEvents, "remove") || slices.Contains(x.engine.HomeEvents, "allocate") {
		t.Fatal("repair removed or allocated a home", x.engine.HomeEvents)
	}
}

func TestHomeDriftedRootIsSetBackWithOneCopy(t *testing.T) {
	for _, mode := range []int{0777, 0755, 0750, 0500, 0000, 01700, 02700} {
		x, g := driftedHomeFixture(mode)
		setBackOnce(t, x, g.Name)
	}
	control := domainHomeFixture()
	control.seed()
	if result := control.run(t); result.Outcome != "" || !result.Started || control.copies() != 0 {
		t.Fatalf("undrifted home was copied to: %+v, %d copies", result, control.copies())
	}
}

func TestHomeDriftRepairFailures(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fault string
		owner string
		want  port.Outcome
		sent  int
	}{
		{"copy fails", "initialize", "", port.HomeUnavailable, 1},
		{"copy changes nothing", "ignore copy", "", port.HomeRefused, 1},
		{"owner differs", "", "42", port.HomeRefused, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := domainHomeFixture()
			g := x.seed()
			r := x.engine.Roots[g.Name]
			r.Mode = 0755
			if tc.owner != "" {
				r.UID = tc.owner
			}
			x.engine.Roots[g.Name] = r
			x.engine.HomeFault = tc.fault
			result := x.run(t)
			if result.Outcome != tc.want || result.Started || x.copies() != tc.sent || slices.Contains(x.engine.Events, "start") {
				t.Fatalf("result %+v after %d copies, want %s after %d", result, x.copies(), tc.want, tc.sent)
			}
			if slices.Contains(x.engine.HomeEvents, "remove") || slices.Contains(x.engine.HomeEvents, "allocate") || x.engine.Roots[g.Name].Marker != "retained" {
				t.Fatal("refused repair touched the home", x.engine.HomeEvents)
			}
		})
	}
}

// A home this run has just initialized is never repaired a second time: a
// change before the worker starts is not the workload's.
func TestHomeFreshRootChangedAfterInitializationRefuses(t *testing.T) {
	drifted, g := driftedHomeFixture(0777)
	setBackOnce(t, drifted, g.Name)
	x := domainHomeFixture()
	x.engine.HomeBefore = func(event string) {
		if event == "root" {
			for name, r := range x.engine.Roots {
				r.Mode = 0777
				x.engine.Roots[name] = r
			}
		}
	}
	result := x.run(t)
	if result.Outcome != port.HomeRefused || result.Started || x.copies() != 1 {
		t.Fatalf("fresh home drift was repaired or started: %+v, %d copies", result, x.copies())
	}
}

// Only the first check repairs: a drift found by the final check just before
// start is refused with no further copy. The first check reads the root twice
// when it repairs, so the drift is introduced on the third read, the final
// check's own.
func TestHomeDriftAtFinalCheckIsNotRepaired(t *testing.T) {
	x, g := driftedHomeFixture(0777)
	roots := 0
	x.engine.HomeBefore = func(event string) {
		if event == "root" {
			if roots++; roots == 3 {
				r := x.engine.Roots[g.Name]
				r.Mode = 0755
				x.engine.Roots[g.Name] = r
			}
		}
	}
	result := x.run(t)
	if result.Outcome != port.HomeRefused || result.Started || x.copies() != 1 {
		t.Fatalf("final check repaired or started: %+v, %d copies", result, x.copies())
	}
	if roots != 3 {
		t.Fatalf("final check did not read the root once after the repair: %d reads", roots)
	}
}

// Verification never creates a home scope: a scope that is gone is refused
// and stays gone, for the check before start and the final check alike.
func TestHomeVerificationDoesNotCreateMissingScope(t *testing.T) {
	for _, initialize := range []bool{true, false} {
		x := domainHomeFixture()
		g := x.seed()
		entry := x.session(t, &g, "owned")
		c, _ := x.engine.OpenRun(t.Context(), x.b)
		defer c.Close()
		delete(x.store.Scopes, x.store.Scope(x.b))
		if got := x.h.verify(t.Context(), entry, c, initialize); got != port.HomeRefused {
			t.Fatalf("verify with initialize %v got %q", initialize, got)
		}
		if len(x.store.Scopes) != 0 {
			t.Fatal("verification created a scope", x.store.Scopes)
		}
	}
}
