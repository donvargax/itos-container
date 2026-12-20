package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	ad "github.com/donvargax/itos-container/internal/engine/approval/disk"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

func homeManagementControl(t *testing.T, action string) {
	t.Helper()
	f := newHomeLocalFixture(t, "1000", "1000")
	g := f.seedHome(t)
	f.consent = homeLocalConsent{yes: true}
	e := f.retire(t, g.ID, action, 0)
	if e.State != "absent" || len(f.engine.Homes) != 0 {
		t.Fatal("consenting home control did not retire storage", e)
	}
}
func homeCatalogDiscovery(t *testing.T) {
	f := newHomeLocalFixture(t, "1000", "1000")
	g := f.seedHome(t)
	s := f.scope()
	// Independent obsolete GID and original daemon scope, with a deleted
	// generation. The fixture never asks the product to create setup state.
	old := s
	old.GID = "3001"
	old.Engine.ID = "original-daemon"
	b := old.Binding()
	b.Frozen.Project = old.Project
	old.Scope = homeFixtureCodec{}.Scope(b)
	old.Current = strings.Repeat("e", 64)
	og := sp.HomeGeneration{ID: old.Current, Name: "itos-container-home-" + old.Current, Created: "old-created", Stage: "deleted", Initialized: true, Claims: []sp.HomeClaim{}}
	old.Generations = []sp.HomeGeneration{og}
	f.putScope(old)
	before := homeFixtureCodec{}.EncodeHome(old)
	code, out, d := f.command(t, "status", "--homes", "--json")
	var report struct {
		Schema int
		OK     bool
		Homes  []sp.HomeEntry
	}
	if json.Unmarshal([]byte(out), &report) != nil || code != 3 || len(report.Homes) != 2 || report.Homes[0].ID != g.ID || report.Homes[1].ID != og.ID || report.Homes[1].State != "unknown" || !strings.Contains(d, "recovery.environment") {
		t.Fatal("home catalog discovery", code, out, d)
	}
	if !bytes.Equal(before, homeFixtureCodec{}.EncodeHome(f.homes.Scopes[old.Scope])) {
		t.Fatal("discovery changed obsolete state")
	}
	f.noHomeMutation(t, 0)
	empty := newHomeLocalFixture(t, "1000", "1000")
	code, out, d = empty.command(t, "status", "--homes", "--json")
	if code != 0 || !strings.Contains(out, "\"homes\":[]") || len(empty.homes.Scopes) != 0 || len(empty.engine.Events) != 0 {
		t.Fatal("empty catalog created state", code, out, d)
	}
	code, out, d = f.command(t, "status", "--homes")
	if code != 3 || !strings.Contains(out, g.ID) || strings.Contains(out, "original marker") {
		t.Fatal("plain home catalog", code, out, d)
	}
}
func homeConsentContract(t *testing.T, response string) {
	for _, action := range []string{"reset", "delete"} {
		for _, jsonMode := range []bool{false, true} {
			for _, answer := range []string{response, "terminal yes"} {
				f := newHomeLocalFixture(t, "1000", "1000")
				g := f.seedHome(t)
				before := homeScopeBytes(f)
				f.consent = homeConsentFor(t, f, g, answer)
				args := []string{"stop", "--home", g.ID, "--" + action}
				if jsonMode {
					args = append(args, "--json")
				}
				code, out, d := f.command(t, args...)
				if answer == "terminal yes" {
					if code != 0 || len(f.engine.Homes) != 0 {
						t.Fatal("terminal consent did not retire", code, out, d)
					}
				} else {
					if code != 1 || !strings.Contains(d, "recovery.consent-required") {
						t.Fatal(response, code, out, d)
					}
					homeUnchanged(t, f, before)
					f.noHomeMutation(t, 0)
				}
				if jsonMode {
					var value map[string]any
					if json.Unmarshal([]byte(out), &value) != nil || value["schema"] != float64(1) {
						t.Fatal("prompt contaminated stdout", out)
					}
				}
			}
		}
	}
}
func homeRetirementSubstitution(t *testing.T, defect string) {
	for _, action := range []string{"reset", "delete"} {
		homeManagementControl(t, action)
		for _, boundary := range []string{"review", "remove"} {
			f := newHomeLocalFixture(t, "1000", "1000")
			g := f.seedHome(t)
			expected := 1
			mutate := func() {
				s := f.scope()
				o := f.engine.Homes[g.Name]
				switch defect {
				case "another host UID in the record":
					s.UID = "2001"
				case "replaced protected generation":
					s.Generations[0].Created = "replaced"
				case "symlinked home record":
					f.homes.Failure = sp.Unsafe
				case "missing original ownership tuple":
					f.homes.Failure = sp.Invalid
				case "same name different creation time":
					o.Created = "replaced"
				case "wrong scope or token labels":
					o.Token = strings.Repeat("f", 64)
				case "changed driver or options":
					o.Driver = "nfs"
				case "replaced selected socket or daemon":
					f.engine.Replaced = true
				case "unavailable original daemon":
					f.engine.HomeFault = "inspect"
				default:
					t.Fatal(defect)
				}
				f.putScope(s)
				f.engine.Homes[g.Name] = o
			}
			if defect == "missing original ownership tuple" {
				expected = 2
			}
			if defect == "unavailable original daemon" {
				expected = 75
			}
			if boundary == "review" {
				f.consent = homeLocalConsent{yes: true, before: func(sp.HomeEntry, string) { mutate() }}
			} else {
				f.consent = homeLocalConsent{yes: true}
				fired := false
				f.engine.HomeBefore = func(event string) {
					if event == "inspect" && !fired && strings.HasSuffix(f.scope().Generations[0].Stage, "-pending") {
						fired = true
						mutate()
					}
				}
			}
			f.retire(t, g.ID, action, expected)
			wantRule := "recovery.not-owned"
			switch defect {
			case "symlinked home record":
				wantRule = "recovery.unsafe-state"
			case "missing original ownership tuple":
				wantRule = "recovery.invalid-state"
			case "unavailable original daemon":
				wantRule = "recovery.temporary"
			}
			if f.lastRule != wantRule {
				t.Fatal("wrong ownership diagnosis", defect, boundary, f.lastRule, wantRule)
			}
			for _, event := range f.engine.HomeEvents {
				if event == "remove" {
					t.Fatal("substitution was removed", defect, boundary)
				}
			}
		}
	}
}
func homeInvalidAction(t *testing.T, condition string) {
	homeManagementControl(t, "reset")
	run := func(t *testing.T) {
		f := newHomeLocalFixture(t, "1000", "1000")
		g := f.seedHome(t)
		before := homeScopeBytes(f)
		f.consent = homeLocalConsent{yes: true}
		args := []string{"stop", "--home", g.ID, "--reset", "--json"}
		want := 2
		var lock sp.HomeTransaction
		switch condition {
		case "truncated home ID":
			args[2] = g.ID[:12]
		case "both reset and delete":
			args = append(args, "--delete")
		case "home ID and session ID":
			args = append(args, strings.Repeat("b", 64))
		case "home ID without action":
			args = []string{"stop", "--home", g.ID, "--json"}
		case "unattended yes override":
			args = append(args, "--yes")
		case "action intent fsync fails":
			want = 75
			f.homes.BeforeSave = func(sp.HomeScope) sp.Outcome { return sp.IntentWrite }
		case "scope lock exhausts the budget":
			want = 75
			var cancel context.CancelFunc
			f.ctx, cancel = context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			lock, _ = f.service().Store.Open(context.Background(), f.scope().Scope, false)
			defer lock.Close()
		case "pending allocation with name-only 404":
			want = 75
			s := f.scope()
			s.Generations[0].Created = ""
			s.Generations[0].Stage = "intent"
			s.Generations[0].Initialized = false
			f.putScope(s)
			delete(f.engine.Homes, g.Name)
			before = homeScopeBytes(f)
		case "delayed create landed at intent":
			// The create reached the engine with the exact token and scope
			// labels and its reply was lost, so no Created is recorded. The
			// owned observation must not read as a foreign volume: management
			// reports the pending allocation as temporary, exactly as the
			// claiming session's stop resolves it.
			want = 75
			s := f.scope()
			s.Generations[0].Created = ""
			s.Generations[0].Stage = "intent"
			s.Generations[0].Initialized = false
			f.putScope(s)
			before = homeScopeBytes(f)
		case "claim state root unavailable":
			want = 75
			f.homes.ClaimsFailure = sp.Incomplete
		case "unsafe session claim":
			want = 1
			f.homes.ClaimsFailure = sp.Unsafe
		default:
			t.Fatal(condition)
		}
		code, out, d := f.command(t, args...)
		if code != want {
			t.Fatal("invalid home action", condition, code, out, d, want)
		}
		homeUnchanged(t, f, before)
		f.noHomeMutation(t, 0)
		if want == 2 && condition != "missing original ownership tuple" && len(f.engine.Events) != 0 {
			t.Fatal("usage read engine", f.engine.Events)
		}
	}
	if condition == "scope lock exhausts the budget" {
		homeContractClock(t, run)
	} else {
		run(t)
	}
}

// Same account and daemon, separate selected session stores. The catalog is
// shared because it is scoped to the account, independently of XDG_STATE_HOME.
func homeOtherState(t *testing.T, first *homeLocalFixture) *homeLocalFixture {
	t.Helper()
	second := newHomeLocalFixture(t, "1000", "1000")
	second.next = 1 << 32
	second.engine = first.engine
	second.m.b = first.m.b
	second.homes = first.homes
	second.sdk = first.sdk
	var settings map[string]any
	if err := json.Unmarshal([]byte(first.m.c.Canonical), &settings); err != nil {
		t.Fatal(err)
	}
	second.settings(t, settings, true)
	if second.disk != nil {
		second.disk.account, second.disk.catalog = first.disk.account, first.disk.catalog
		second.disk.store.Storage = homeFixtureCatalog{ad.Catalog{Account: homeFixtureAccount(first.disk.account)}}
	}
	return second
}
