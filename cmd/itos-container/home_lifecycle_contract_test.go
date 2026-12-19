package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/synctest"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

func (f *homeLocalFixture) scope() sp.HomeScope {
	if f.disk != nil {
		return f.disk.scope(homeFixtureCodec{}.Scope(f.m.b))
	}
	return f.homes.Scopes[homeFixtureCodec{}.Scope(f.m.b)]
}
func (f *homeLocalFixture) putScope(s sp.HomeScope) {
	f.homes.Scopes[s.Scope] = s
	if f.disk != nil {
		f.disk.put(s)
	}
}
func (f *homeLocalFixture) noHomeMutation(t *testing.T, from int) {
	t.Helper()
	for _, event := range f.engine.HomeEvents[from:] {
		if event == "remove" || event == "allocate" || event == "initialize" {
			t.Fatal("unexpected home mutation", event)
		}
	}
}
func (f *homeLocalFixture) omitHome(t *testing.T) {
	t.Helper()
	var v map[string]any
	_ = json.Unmarshal([]byte(f.m.c.Canonical), &v)
	delete(v, "home")
	v["profile"] = "offline-v1"
	f.settings(t, v, false)
}
func (f *homeLocalFixture) seedHomeSession(t *testing.T, state string) (string, string, sp.HomeGeneration) {
	t.Helper()
	g := f.seedHome(t)
	id, worker := f.m.seed("b")
	token := strings.Repeat("b", 63) + "1"
	i := f.m.b.Intent(token)
	i.Home = g.Reference(f.scope().Scope)
	i.Stage, i.ContainerID = "owned", worker
	i.Schema = 2
	i.Anchor = sp.Anchor{Session: id, Name: "itos-container-anchor-" + token, Source: "/proc/42/fd/7", Device: f.m.b.Checkout.Device, Inode: f.m.b.Checkout.Inode, Created: "seed-anchor", Stage: "owned"}
	if f.engine.Anchors == nil {
		f.engine.Anchors = map[string]sp.AnchorObservation{}
	}
	f.engine.Anchors[i.Anchor.Name] = sp.AnchorObservation{Name: i.Anchor.Name, Created: i.Anchor.Created, Driver: "local", Scope: "local", Source: i.Anchor.Source, Type: "none", Options: "bind", Token: token, Project: i.Project, Fingerprint: i.Fingerprint, Session: id, Device: i.Anchor.Device, Inode: i.Anchor.Inode, ExactOptions: true, ExactLabels: true}
	f.m.storage.Directories["intents/"+f.m.c.Project].Files[token+".json"] = f.m.registry.Store.Codec.Encode(i)
	if f.m.files.Admissions == nil {
		f.m.files.Admissions = map[string][]byte{}
	}
	name := publicIndexKey(f.m.index().Project+"/"+id, f.m.b.UID) + ".json"
	f.m.files.Admissions[name] = f.m.registry.Codec.EncodeAdmission(sp.AdmissionRecord{Schema: 1, Root: f.m.b.Checkout.Root, ID: id, Intent: sp.Reference(i.Project, token)})
	s := f.scope()
	s.Generations[0].Claims = []sp.HomeClaim{{Session: id, StateRoot: f.stateRoot(), Intent: sp.Reference(i.Project, token)}}
	f.putScope(s)
	o := f.engine.Resources[worker]
	o.HomeName, o.HomeExact = g.Name, true
	o.AnchorName, o.AnchorExact = i.Anchor.Name, true
	switch state {
	case "exited with observed code 7", "exited worker not yet removed":
		o.Status, o.Started = "exited", true
		r := sp.PublicRecord{Schema: 1, ID: id, Project: i.Project, Intent: sp.Reference(i.Project, token), State: "stopping"}
		value := 7
		r.WorkloadExit = &value
		f.m.files.Sessions[f.m.index().Project+"/"+id].Data = f.m.registry.Codec.EncodePublic(r)
	case "running after controller loss", "running with live controller", "running after controller death", "running with a held session operation lock":
		o.Status, o.Running, o.Started, o.PID = "running", true, true, 123
	}
	// These states have a durable home claim but no observed worker yet.
	// An uncertain create retains its issued name; a paused launch has fenced
	// no-create evidence and can be cancelled by ordinary session recovery.
	if state == "uncertain worker create" || state == "paused launch before worker create" {
		i.ContainerID = ""
		i.Stage = "intent"
		if state == "paused launch before worker create" {
			i.Stage = "reserved"
		}
		f.m.storage.Directories["intents/"+f.m.c.Project].Files[token+".json"] = f.m.registry.Store.Codec.Encode(i)
		delete(f.engine.Resources, worker)
	} else {
		f.engine.Resources[worker] = o
	}
	if state == "running with live controller" {
		files := f.m.files.Sessions[f.m.index().Project+"/"+id]
		files.Controller = true
		if f.disk != nil {
			lease, failure := f.m.registry.Storage.Register(t.Context(), f.m.index(), id, files.Data)
			if failure != "" {
				t.Fatal("seed live controller lease", failure)
			}
			t.Cleanup(lease.Close)
		}
	}
	if f.disk != nil {
		f.disk.seed()
		f.sdk.seed()
	}
	return id, worker, g
}
func homeSessionRecovery(t *testing.T, state string) {
	f := newHomeLocalFixture(t, "1000", "1000")
	id, _, g := f.seedHomeSession(t, state)
	f.omitHome(t)
	code, out, d := f.command(t, "status", "--json")
	if code != 0 || !strings.Contains(out, g.Name) || !strings.Contains(out, "present") {
		t.Fatal("original home status", code, out, d)
	}
	code, out, d = f.command(t, "stop", id, "--json")
	if code != 0 || !strings.Contains(out, "complete") || state == "exited with observed code 7" && !strings.Contains(out, "\"workload_exit\":7") {
		t.Fatal("original session stop", code, out, d)
	}
	if len(f.engine.Resources) != 0 || len(f.scope().Generations[0].Claims) != 0 || !hasVolume(f.engine, g.Name) {
		t.Fatal("cleanup failed or changed home")
	}
	before := len(f.engine.Events)
	code, out, d = f.command(t, "stop", id, "--json")
	if code != 0 {
		t.Fatal(code, out, d)
	}
	for _, event := range f.engine.Events[before:] {
		if event == "remove" || event == "signal" || event == "start" {
			t.Fatal("repeated stop mutated", event)
		}
	}
	f.noHomeMutation(t, 0)
	legacy := publicMemoryFixture(t)
	lid, _ := legacy.seed("d")
	publicMemoryCommand(t, legacy.service(), "stop", lid, 0)
}
func homeLateAllocation(t *testing.T) {
	f := newHomeLocalFixture(t, "1000", "1000")
	id, worker, g := f.seedHomeSession(t, "unstarted")
	delete(f.engine.Resources, worker)
	delete(f.engine.Homes, g.Name)
	token := strings.Repeat("b", 63) + "1"
	i := f.m.b.Intent(token)
	i.Stage = "cancelled"
	i.Home = g.Reference(f.scope().Scope)
	i.Home.Created = ""
	f.m.storage.Directories["intents/"+f.m.c.Project].Files[token+".json"] = f.m.registry.Store.Codec.Encode(i)
	s := f.scope()
	s.Generations[0].Stage = "intent"
	s.Generations[0].Created = ""
	s.Generations[0].Initialized = false
	f.putScope(s)
	code, out, d := f.command(t, "stop", id, "--json")
	if code != 75 || !strings.Contains(out, id) {
		t.Fatal("name-only absence resolved allocation", code, out, d)
	}
	f.engine.Homes[g.Name] = homeObservation(g, f.scope().Scope)
	code, out, d = f.command(t, "stop", id, "--json")
	if code != 0 || f.scope().Generations[0].Created != g.Created || len(f.scope().Generations[0].Claims) != 0 {
		t.Fatal("delayed allocation not retained", code, out, d)
	}
	f.noHomeMutation(t, 0)
	o := homeObservation(g, f.scope().Scope)
	o.Created = "replacement"
	f.engine.Homes[g.Name] = o
	code, _, _ = f.command(t, "stop", id, "--json")
	if code != 1 {
		t.Fatal("replacement accepted", code)
	}
}
func homeObservation(g sp.HomeGeneration, key string) sp.HomeObservation {
	return sp.HomeObservation{Name: g.Name, Created: g.Created, Driver: "local", Scope: "local", Token: g.ID, Key: key, ExactLabels: true, EmptyOptions: true}
}
func homeScopeBytes(f *homeLocalFixture) []byte { return homeFixtureCodec{}.EncodeHome(f.scope()) }
func homeUnchanged(t *testing.T, f *homeLocalFixture, before []byte) {
	t.Helper()
	if !bytes.Equal(before, homeScopeBytes(f)) {
		t.Fatal("protected home record changed")
	}
}

func (f *homeLocalFixture) stateRoot() string {
	if f.disk != nil {
		return f.disk.root
	}
	return "/fixture/state/itos-container"
}

func homeContractClock(t *testing.T, run func(*testing.T)) {
	if os.Getenv("SLICE_34_HOME_BACKEND") == "disk" {
		run(t)
	} else {
		synctest.Test(t, run)
	}
}
