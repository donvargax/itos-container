package main

import (
	"encoding/json"
	"strings"
	"testing"

	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readinessdisk "github.com/donvargax/itos-container/internal/engine/readiness/disk"
	sessioncodec "github.com/donvargax/itos-container/internal/engine/session/codec"
	sessiondisk "github.com/donvargax/itos-container/internal/engine/session/disk"
	session "github.com/donvargax/itos-container/internal/engine/session/domain"
	sessionport "github.com/donvargax/itos-container/internal/engine/session/port"
	sf "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// An unregistered run with staging kinds refuses before the engine and closes the
// sources the wrapper attached, so reaching that refusal through the wrapper shows
// the grants were decoded and the checked sources were built, with no real file read.
func TestCredentialRunnerGivesTheObservationTheFrozenGrants(t *testing.T) {
	for name, grants := range map[string][]ap.CredentialGrant{
		"claude grant": {{Kind: "claude-token", Source: "/synthetic/claude", Target: "/run/itos-container/credentials/claude-token"}},
		"no grants":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			b, store, engine := sf.Fixture()
			settings, err := json.Marshal(map[string]any{
				"credentials": grants,
				"checkout":    map[string]string{"root": "/checkout", "device": "2049", "inode": "12345"},
			})
			if err != nil {
				t.Fatal(err)
			}
			b.Frozen.Settings = string(settings)
			record := ap.Record{Candidate: ap.Candidate{Project: b.Frozen.Project, Fingerprint: b.Frozen.Fingerprint, Canonical: string(settings), UID: b.UID, GID: b.GID}, Generation: b.Frozen.Generation}
			codec := sessioncodec.JSON{Approval: af.FrozenRecords{Values: map[ap.Frozen]ap.Record{b.Frozen: record}}}
			if len(grants) != 0 {
				b.StagingKinds = sessionport.CredentialKinds{Claude: true}
			}
			store.Codec.(*sf.Codec).Value = b
			run := &sf.RunEngine{Engine: engine}
			observed := &sessiondisk.CheckedSources{FS: &readinessdisk.CredentialFiles{}}
			runner := credentialRunner{
				Runner:   session.Runner{Store: store, Engine: run, Entropy: sf.Entropy{Value: strings.Repeat("1", 64)}, Workspace: sf.MountWorkspace(b)},
				observed: observed, codec: codec,
			}
			result := runner.Run(t.Context(), ap.Durable{Frozen: b.Frozen}, []string{"probe"}, sessionport.Streams{})
			if len(grants) != len(observed.Grants) || len(grants) != 0 && observed.Grants[0].Source != grants[0].Source {
				t.Fatalf("the shared observation did not take the frozen grants: %+v", observed.Grants)
			}
			if len(grants) != 0 && (result.Outcome != sessionport.Refused || len(run.Events) != 0) {
				t.Fatalf("credentialed unregistered run was not refused before the engine: %+v", result.Outcome)
			}
		})
	}
}
