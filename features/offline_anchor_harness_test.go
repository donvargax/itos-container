package features

import (
	"io"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAnchorStartBarrierForwardsTheOriginalRequest(t *testing.T) {
	s := &anchorWorld{ready: make(chan struct{}), release: make(chan struct{})}
	a := &offlineAPI{w: &world{anchor: s}}
	r := httptest.NewRequest("POST", "/containers/owned/start", strings.NewReader("original body"))
	entry := offlineRequest{Method: "POST", Path: r.URL.Path, Observation: map[string]any{"Id": "owned"}}
	done := make(chan bool, 1)
	go func() { done <- a.anchorStart(r, entry) }()
	select {
	case <-s.ready:
	case <-time.After(time.Second):
		t.Fatal("start barrier was not reached")
	}
	select {
	case <-done:
		t.Fatal("start forwarded before fixture substitution could run")
	default:
	}
	close(s.release)
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("unchanged start was not forwarded")
		}
	case <-time.After(time.Second):
		t.Fatal("start barrier did not release")
	}
	body, err := io.ReadAll(r.Body)
	if err != nil || string(body) != "original body" || r.URL.Path != entry.Path || !reflect.DeepEqual(s.before, entry.Observation) {
		t.Fatal("barrier changed the original request or observation")
	}
}
