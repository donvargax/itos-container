package domain

import (
	"context"
	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestCredentialRecoveryPresenceCombinations(t *testing.T) {
	for _, worker := range []bool{false, true} {
		for _, paths := range []string{"present", "absent", "unknown"} {
			t.Run(map[bool]string{false: "worker absent", true: "worker present"}[worker]+"/"+paths, func(t *testing.T) {
				registry, engine, id, fixture := credentialSession(t)
				stager := fixture.Stager.(*f.CredentialStager)
				record := seedStaged(t, registry, engine, id, fixture)
				if !worker {
					delete(engine.Resources, record.ContainerID)
				}
				stager.Fault = ""
				if paths == "absent" {
					delete(stager.Directories, record.Credentials.Directory)
					for _, mount := range record.Credentials.Mounts() {
						delete(stager.Files, mount.Source)
					}
				}
				if paths == "unknown" {
					stager.Fault = "observe"
				}
				recovery := Recovery{Registry: registry, Engine: engine, Credentials: stager}
				writes := registry.Writes
				status := recovery.Status(t.Context())
				if len(status.Entries) != 1 || status.Entries[0].Staging != paths || registry.Writes != writes {
					t.Fatal("status changed records or conflated staging with worker state")
				}
				result := recovery.Stop(t.Context(), id)
				if paths == "unknown" {
					if len(result.Failures) == 0 || result.Entries[0].Cleanup == "complete" || !slices.Equal(result.Entries[0].Retry, []string{"itos", "container", "stop", id}) {
						t.Fatal("unknown staging discarded stop retry")
					}
					stager.Fault = ""
					result = recovery.Stop(t.Context(), id)
				}
				if len(result.Failures) != 0 || result.Entries[0].Cleanup != "complete" || result.Entries[0].Staging != "absent" {
					t.Fatal("confirmed staging and worker removal did not complete")
				}
				if !worker && result.Entries[0].WorkloadExit != nil {
					t.Fatal("missing worker invented a workload result")
				}
				if again := recovery.Stop(t.Context(), id); len(again.Failures) != 0 || again.Entries[0].Cleanup != "complete" {
					t.Fatal("confirmed completion was not idempotent")
				}
			})
		}
	}
}
func TestCredentialLateOperationsRetainAuthority(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		registry, engine, id, fixture := credentialSession(t)
		stager := fixture.Stager.(*f.CredentialStager)
		seedStaged(t, registry, engine, id, fixture)
		bounded := finiteRegistry{registry}
		ctx, end := budget.Start(t.Context(), 120*time.Second, "startup")
		defer end()
		entry, fail := bounded.Open(ctx, id, false)
		if fail != "" {
			t.Fatal(fail)
		}
		blocked := false
		release := make(chan struct{})
		stager.Before = func(event string) {
			if event == "unlink" && !blocked {
				blocked = true
				<-release
			}
		}
		before := time.Now()
		fail = cleanupCredentials(ctx, entry.Intent(), stager)
		if fail == "" || time.Since(before) != 10*time.Second {
			t.Fatal("finite staging operation exceeded its ten-second cap", fail, time.Since(before))
		}
		entry.Close()
		synctest.Wait()
		if !registry.Locks[id] {
			t.Fatal("timed-out staging released serialization while the syscall was pending")
		}
		time.Sleep(time.Second)
		close(release)
		synctest.Wait()
		if registry.Locks[id] || registry.Store.Locked {
			t.Fatal("late reply kept authority")
		}
		stager.Before = nil
		result := (Recovery{Registry: registry, Engine: engine, Credentials: stager}).Stop(context.Background(), id)
		if len(result.Failures) != 0 || result.Entries[0].Cleanup != "complete" {
			t.Fatal("fresh recovery did not reconcile late staging")
		}
	})
}
