package canonical

import (
	"bytes"
	"encoding/json"
	"github.com/donvargax/itos-container/internal/engine/approval/domain"
	"github.com/donvargax/itos-container/internal/engine/approval/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"strings"
)

// LocalCandidate uses the same canonicalizer, with explicitly unobserved engine
// and cached-image identities. Its bytes are never accepted as a run candidate.
func (j JSON) LocalCandidate(r readiness.Result, uid, gid string) port.Candidate {
	r.Engine = &readiness.EngineIdentity{}
	r.Image = &readiness.ImageIdentity{}
	return j.Candidate(r, uid, gid)
}

// LocalMatches compares validated effective request values, not request spelling.
func (JSON) LocalMatches(c port.Candidate, r port.Record) bool {
	var requested, approved settings
	if json.Unmarshal([]byte(c.Canonical), &requested) != nil || json.Unmarshal([]byte(r.Canonical), &approved) != nil {
		return false
	}
	requested.Engine, approved.Engine = engine{}, engine{}
	requested.Image, approved.Image = image{}, image{}
	// The CLI is read after the engine, so the local comparison cannot judge its member.
	requested.Devcontainer, approved.Devcontainer = nil, nil
	return bytes.Equal(canonical(requested), canonical(approved))
}

// FrozenRecord consumes only selected values and reuses all envelope validation.
func (j JSON) FrozenRecord(f port.Frozen) (port.Record, port.Failure) {
	if len(f.Settings) > 1024*1024 || !bounded([]byte(f.Settings)) {
		return port.Record{}, "state.invalid"
	}
	var s settings
	if json.Unmarshal([]byte(f.Settings), &s) != nil {
		return port.Record{}, "state.invalid"
	}
	if s.Home != nil && s.Home.Harness != nil {
		// Run cannot seed a Codex home yet, so no frozen input may carry one.
		return port.Record{}, "state.invalid"
	}
	key := f.Project
	if j.Selected != "" && s.Checkout == nil && f.Project != j.Selected {
		// Schema 2 holds no checkout to derive the key from: it is the one the caller selected.
		return port.Record{}, "state.invalid"
	}
	if s.Checkout != nil {
		key = project(s.Host.UID, *s.Checkout)
	}
	c := candidate(s, key, f.Checkout.Root)
	if c.Canonical != f.Settings || c.Project != f.Project || c.Fingerprint != f.Fingerprint {
		return port.Record{}, "state.invalid"
	}
	r := port.Record{Candidate: c, Generation: f.Generation}
	return j.Decode(c, j.Encode(r))
}

// ChangedPaths compares decoded settings through the shared difference walk.
// Before engine inspection, only locally observed fields may explain a refusal.
func (JSON) ChangedPaths(c port.Candidate, r port.Record, local bool) []string {
	requested, approved := literal(c.Canonical), literal(r.Canonical)
	if requested == nil || approved == nil {
		return nil
	}
	if local {
		delete(requested, "engine")
		delete(approved, "engine")
		delete(requested, "image")
		delete(approved, "image")
		delete(requested, "devcontainer")
		delete(approved, "devcontainer")
	}
	var paths []string
	for _, change := range domain.Differences(approved, requested) {
		paths = append(paths, change.Path)
	}
	return paths
}

// literal decodes settings with every number kept as its literal text, so a
// respelled number is a difference.
func literal(text string) map[string]any {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var object map[string]any
	if decoder.Decode(&object) != nil {
		return nil
	}
	return object
}
