package main

import (
	"bytes"
	"context"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

// The black-box scenario subprocess selects individual regression cases. Its
// commands use production domains, codecs and binding adapters over stateful
// port fakes; faults never supply a successful command result or completed record.
func TestPublicRecoveryReviewContract(t *testing.T) {
	switch os.Getenv("SLICE_11_REVIEW_CASE") {
	case "":
		t.Skip("recovery review feature subprocess only")
	case "inspection deadline after lock":
		publicRecoveryInspectionDeadline(t)
	case "SIGTERM deadline after lock":
		publicRecoveryTerminationDeadline(t, false)
	case "SIGKILL deadline after lock":
		publicRecoveryTerminationDeadline(t, true)
	case "controller probe unavailable":
		publicRecoveryUnknownController(t)
	default:
		t.Fatal("unknown recovery review fixture")
	}
}

func TestPublicRecoveryInterruptionRegressions(t *testing.T) {
	t.Run("deadline", publicRecoveryInspectionDeadline)
	t.Run("controller", publicRecoveryUnknownController)
}

func publicRecoveryInspectionDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := publicMemoryFixture(t)
		id, worker := m.seed("a")
		original := m.e.Resources[worker]
		files := m.files.Sessions[m.index().Project+"/"+id]
		before := bytes.Clone(files.Data)
		locked, f := m.files.Open(context.Background(), m.index(), id, false)
		if f != "" || locked == nil {
			t.Fatal(f)
		}
		go func() {
			time.Sleep(25 * time.Second)
			locked.Close()
		}()
		inspected := make(chan struct{})
		m.e.BeforeInspect = func() {
			defer close(inspected)
			time.Sleep(5 * time.Second)
			synctest.Wait()
		}
		start := time.Now()
		r := publicMemoryCommand(t, m.service(), "stop", id, 75)
		if time.Since(start) != 30*time.Second || len(r.Problems) != 1 || r.Problems[0].Rule != "recovery.temporary" || len(r.Sessions) != 1 {
			t.Fatal("stop lost its original deadline or temporary cause", r, time.Since(start))
		}
		e := r.Sessions[0]
		if e.State != "failed" || e.Resource != "unknown" || e.Cleanup != "unknown" || e.WorkloadExit != nil || !slices.Equal(e.Retry, []string{"itos", "container", "stop", id}) {
			t.Fatal("timeout invented completion or lost the retry", e)
		}
		if !bytes.Equal(before, files.Data) || len(m.files.Events) != 0 || !reflect.DeepEqual(m.e.Resources[worker], original) {
			t.Fatal("expired stop changed protected progress or its worker")
		}
		// The bounded controller can return before the expired fake inspection
		// finishes. Settle that callback before reconfiguring the fresh retry.
		<-inspected
		m.e.BeforeInspect = nil
		r = publicMemoryCommand(t, m.service(), "stop", id, 0)
		if len(r.Sessions) != 1 || r.Sessions[0].Cleanup != "complete" || r.Sessions[0].WorkloadExit != nil || len(m.e.Resources) != 0 {
			t.Fatal("safe authority was not available to retry", r)
		}
	})
}

// Decorate only the advisory lease observation. Protected paths, operation
// locks, record comparisons and all storage transactions retain their behavior.
type unavailableControllerStorage struct{ ap.RegistryStorage }
type unavailableControllerDirectory struct{ ap.SessionDirectory }

func (s unavailableControllerStorage) Open(ctx context.Context, c ap.Candidate, id string, readOnly bool) (ap.SessionDirectory, ap.Failure) {
	d, f := s.RegistryStorage.Open(ctx, c, id, readOnly)
	if f != "" || d == nil {
		return d, f
	}
	return unavailableControllerDirectory{d}, ""
}
func (unavailableControllerDirectory) Controller() (string, ap.Failure) {
	return "unknown", "state.unavailable"
}

func publicRecoveryUnknownController(t *testing.T) {
	for _, foreign := range []bool{false, true} {
		t.Run(map[bool]string{false: "owned", true: "foreign"}[foreign], func(t *testing.T) {
			m := publicMemoryFixture(t)
			id, worker := m.seed("a")
			_, other := m.seed("b")
			unrelated := m.e.Resources[other]
			o := m.e.Resources[worker]
			o.Status, o.Running, o.Started, o.PID = "running", true, true, 123
			if foreign {
				o.ImageID = "foreign"
			}
			m.e.Resources[worker] = o
			m.files.Sessions[m.index().Project+"/"+id].Controller = true
			m.registry.Storage = unavailableControllerStorage{m.files}
			status := publicMemoryCommand(t, m.service(), "status", "", 75)
			if len(status.Problems) != 2 || status.Problems[0].Rule != "recovery.temporary" || status.Sessions[0].Controller != "unknown" || len(m.files.Events) != 0 {
				t.Fatal("status hid the failed lease observation", status)
			}
			want := 0
			if foreign {
				want = 1
			}
			r := publicMemoryCommand(t, m.service(), "stop", id, want)
			if foreign {
				if len(r.Problems) != 1 || r.Problems[0].Rule != "recovery.not-owned" || !reflect.DeepEqual(m.e.Resources[worker], o) || len(m.files.Events) != 0 || slices.Contains(m.e.Events, "SIGTERM") {
					t.Fatal("unknown controller bypassed ownership checks", r)
				}
				return
			}
			if len(r.Sessions) != 1 || r.Sessions[0].Controller != "unknown" || r.Sessions[0].Cleanup != "complete" || r.Sessions[0].WorkloadExit != nil || r.Sessions[0].Retry != nil {
				t.Fatal("unknown controller blocked owned completion", r)
			}
			if !reflect.DeepEqual(m.e.Resources, map[string]sp.Observation{other: unrelated}) || !m.files.Sessions[m.index().Project+"/"+id].Controller || !slices.Contains(m.e.Events, "SIGTERM") {
				t.Fatal("stop failed to terminate only its owned worker", m.e.Events)
			}
		})
	}
}
