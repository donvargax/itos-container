package domain

import (
	"strings"
	"testing"

	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// seededSession registers one session whose intent is reserved: nothing was created for it.
func seededSession(t *testing.T) (*f.Registry, *f.RunEngine, string) {
	t.Helper()
	b, store, engine := f.Fixture()
	id, token := strings.Repeat("1", 64), strings.Repeat("2", 64)
	durable := ap.Durable{Frozen: b.Frozen}
	registry := &f.Registry{Store: store, Project: b.Frozen.Project}
	lease, failure := registry.Register(t.Context(), durable, id, token)
	if failure != "" {
		t.Fatal(failure)
	}
	t.Cleanup(lease.Close)
	intent, failure := store.Prepare(t.Context(), durable, token)
	if failure != "" {
		t.Fatal(failure)
	}
	intent.Close()
	return registry, &f.RunEngine{Engine: engine}, id
}

// seedWorker puts a seeded session in the state a completed start left behind: the owned
// anchor, the owned worker record and the running worker itself. It returns the worker's ID.
func seedWorker(t *testing.T, registry *f.Registry, engine *f.RunEngine, id string) string {
	t.Helper()
	r := f.RunIntent(registry.Store.Codec.(*f.Codec).Value)
	worker := strings.Repeat("d", 64)
	original := registry.Records[id]
	original.Intent = port.Reference(r.Project, r.NameToken())
	original.State = "running"
	registry.Records[id] = original
	r.Anchor.Session, r.Stage, r.ContainerID = id, "owned", worker
	registry.Store.Records[original.Intent] = registry.Store.Codec.Encode(r)
	seedResources(engine, r, id)
	return worker
}

// seedResources gives the engine the worker and the anchor volume a record owns.
func seedResources(engine *f.RunEngine, r port.Record, id string) {
	if r.ContainerID != "" && r.Stage != "absent" {
		if engine.Resources == nil {
			engine.Resources = map[string]port.Observation{}
		}
		engine.Resources[r.ContainerID] = port.Observation{ID: r.ContainerID, Name: r.Name, ImageID: r.ImageID, Token: r.NameToken(), Project: r.Project, Fingerprint: r.Fingerprint, StatePresent: true, Status: "running", Running: true, Started: true, PID: 123, AnchorName: r.Anchor.Name, AnchorExact: true}
	}
	engine.Anchors = map[string]port.AnchorObservation{r.Anchor.Name: {Name: r.Anchor.Name, Created: r.Anchor.Created, Driver: "local", Scope: "local", Source: r.Anchor.Source, Type: "none", Options: "bind", Token: r.NameToken(), Project: r.Project, Fingerprint: r.Fingerprint, Session: id, Device: r.Anchor.Device, Inode: r.Anchor.Inode, ExactOptions: true, ExactLabels: true}}
}

// seedStaged puts a seeded session in the state of a start whose credential copies are still
// staged: the owned anchor and worker records, and the copies the stager made for them.
func seedStaged(t *testing.T, registry *f.Registry, engine *f.RunEngine, id string, fixture f.CredentialFixture) port.Record {
	t.Helper()
	worker := seedWorker(t, registry, engine, id)
	ref := registry.Records[id].Intent
	r, failure := registry.Store.Codec.Decode(registry.Store.Records[ref])
	if failure != "" || r.ContainerID != worker {
		t.Fatal("no seeded worker", failure)
	}
	r.Schema = 4
	r.Credentials = port.CredentialStaging{Directory: "/dev/shm/itos-container-" + strings.Repeat("a", 32), Stage: "intent", Kinds: fixture.Sources.Kinds()}
	save := func(staging port.CredentialStaging) port.Outcome {
		r.Credentials = staging
		registry.Store.Records[ref] = registry.Store.Codec.Encode(r)
		return ""
	}
	save(r.Credentials)
	if failure = fixture.Stager.Stage(t.Context(), r, fixture.Sources, save); failure != "" {
		t.Fatal("staging positive control failed", failure)
	}
	o := engine.Resources[worker]
	o.Mounts, o.CredentialExact = true, true
	for _, m := range r.Credentials.Mounts() {
		o.CredentialMounts[port.CredentialIndex(m.Kind)] = m
	}
	engine.Resources[worker] = o
	return r
}
