package features

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestAnchorRecoveryProbeCompilesWithoutExecution(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := recoveryBuildHelper(root, filepath.Join(t.TempDir(), "slice-17-recovery-probe"), anchorRecoveryProbeSource); err != nil {
		t.Fatal(err)
	}
	if err := recoveryBuildHelper(root, filepath.Join(t.TempDir(), "slice-17-recovery-trace"), recoveryTraceSource); err != nil {
		t.Fatal(err)
	}
}

func TestAnchorRecoveryResponseBarrier(t *testing.T) {
	for _, operation := range []string{"create", "start"} {
		t.Run(operation, func(t *testing.T) {
			s := &anchorRecoveryWorld{mode: operation, ready: make(chan struct{}), release: make(chan struct{})}
			a := &offlineAPI{w: &world{anchors: s}}
			path := "/containers/create"
			if operation == "start" {
				path = "/containers/owned/start"
			}
			q := offlineRequest{Method: "POST", Path: path}
			r := httptest.NewRequest("POST", path, nil)
			a.anchorsResponse(r, q, 500)
			select {
			case <-s.ready:
				t.Fatal("failed response became a successful barrier")
			default:
			}
			done := make(chan struct{})
			go func() { a.anchorsResponse(r, q, 201); close(done) }()
			select {
			case <-s.ready:
			case <-time.After(time.Second):
				t.Fatal("successful response did not reach barrier")
			}
			select {
			case <-done:
				t.Fatal("response escaped before controller kill")
			default:
			}
			close(s.release)
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("barrier did not release")
			}
			a.anchorsResponse(r, q, 201) // fresh recovery is not held again
		})
	}
}

func TestAnchorRecoveryReleaseFaultAndCancelledBarrier(t *testing.T) {
	s := &anchorRecoveryWorld{failDelete: true}
	a := &offlineAPI{w: &world{anchors: s}, requests: make([]offlineRequest, 1)}
	q := offlineRequest{Method: "DELETE", Path: "/volumes/owned"}
	r := httptest.NewRequest("DELETE", q.Path, nil)
	out := httptest.NewRecorder()
	if !a.anchorsBefore(out, r, q, 0) || out.Code != 503 || a.requests[0].Status != 503 {
		t.Fatal("volume-only fault was not recorded")
	}
	if a.anchorsBefore(out, r, offlineRequest{Method: "GET", Path: q.Path}, 0) {
		t.Fatal("volume inspection was faulted")
	}
	if a.anchorsBefore(out, r, offlineRequest{Method: "DELETE", Path: "/containers/owned"}, 0) {
		t.Fatal("worker removal was faulted")
	}
	s.failDelete = false
	s.mode = "pair"
	s.ready = make(chan struct{})
	s.release = make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !a.anchorsBefore(out, r.WithContext(ctx), q, 0) {
		t.Fatal("cancelled barrier forwarded deletion")
	}
	if !s.parkLost {
		t.Fatal("a park the product abandoned was not recorded")
	}
}

func TestAnchorRecoveryReleasedBarrierIsNotLost(t *testing.T) {
	s := &anchorRecoveryWorld{mode: "pair", ready: make(chan struct{}), release: make(chan struct{})}
	a := &offlineAPI{w: &world{anchors: s}, requests: make([]offlineRequest, 1)}
	q := offlineRequest{Method: "DELETE", Path: "/volumes/owned"}
	r := httptest.NewRequest("DELETE", q.Path, nil)
	close(s.release)
	if a.anchorsBefore(httptest.NewRecorder(), r, q, 0) || s.parkLost {
		t.Fatal("a released park was dropped or recorded as lost")
	}
}
