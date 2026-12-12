package docker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

type api struct {
	mu      sync.Mutex
	filters []string
	deleted []string
	forced  []string
	failOn  string

	labels   map[string]map[string]string // container labels the engine reports on inspect
	calls    []string                     // inspect, stop and delete, in the order asked
	stopped  []string
	stopFor  string // the stop timeout in seconds each stop asked for
	failStop bool
}

func (a *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/containers/json"):
		a.filters = append(a.filters, r.URL.Query().Get("filters")+" all="+r.URL.Query().Get("all"))
		_ = json.NewEncoder(w).Encode([]map[string]any{{"Id": "aaa"}, {"Id": "bbb"}})
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/json") && strings.Contains(r.URL.Path, "/containers/"):
		parts := strings.Split(r.URL.Path, "/")
		id := parts[len(parts)-2]
		a.calls = append(a.calls, "inspect "+id)
		_ = json.NewEncoder(w).Encode(map[string]any{"Id": id, "Config": map[string]any{"Labels": a.labels[id]}})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/stop"):
		parts := strings.Split(r.URL.Path, "/")
		id := parts[len(parts)-2]
		a.calls = append(a.calls, "stop "+id)
		a.stopped = append(a.stopped, id)
		a.stopFor = r.URL.Query().Get("t")
		if a.failStop {
			http.Error(w, `{"message":"no"}`, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/"):
		id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		a.calls = append(a.calls, "delete "+id)
		if id == a.failOn {
			http.Error(w, `{"message":"no"}`, http.StatusInternalServerError)
			return
		}
		a.deleted = append(a.deleted, id)
		a.forced = append(a.forced, r.URL.Query().Get("force"))
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func TestListFindsByTheExactLabelAndRemoveForcesOne(t *testing.T) {
	a := &api{}
	server := httptest.NewServer(a)
	defer server.Close()
	endpoint := "tcp://" + strings.TrimPrefix(server.URL, "http://")
	ids, err := (Engine{}).List(context.Background(), endpoint, "itos-container.run=abc")
	if err != nil || strings.Join(ids, ",") != "aaa,bbb" {
		t.Fatalf("ids = %v, %v", ids, err)
	}
	if len(a.filters) != 1 || !strings.Contains(a.filters[0], "itos-container.run=abc") || !strings.Contains(a.filters[0], "all=1") && !strings.Contains(a.filters[0], "all=true") {
		t.Errorf("list = %v", a.filters)
	}
	if err := (Engine{}).Remove(context.Background(), endpoint, "aaa"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(a.deleted, ",") != "aaa" || strings.Join(a.forced, ",") != "1" && strings.Join(a.forced, ",") != "true" {
		t.Errorf("removed %v forced %v", a.deleted, a.forced)
	}
}

func TestARemovalThatFailsIsReported(t *testing.T) {
	a := &api{failOn: "aaa"}
	server := httptest.NewServer(a)
	defer server.Close()
	if err := (Engine{}).Remove(context.Background(), "tcp://"+strings.TrimPrefix(server.URL, "http://"), "aaa"); err == nil {
		t.Error("a failed removal was not reported")
	}
	if len(a.deleted) != 0 {
		t.Errorf("removed %v after the failure", a.deleted)
	}
}

func TestAnEngineThatCannotBeReachedIsReported(t *testing.T) {
	for _, endpoint := range []string{"tcp://127.0.0.1:1", "::bad::"} {
		if _, err := (Engine{}).List(context.Background(), endpoint, "l=1"); err == nil {
			t.Errorf("list: %s was not reported", endpoint)
		}
		if err := (Engine{}).Remove(context.Background(), endpoint, "aaa"); err == nil {
			t.Errorf("remove: %s was not reported", endpoint)
		}
	}
}

func TestACoveredRunStopsItsProxyBeforeRemovingItAndNothingElse(t *testing.T) {
	a := &api{labels: map[string]map[string]string{"proxy": {port.ProxyLabelKey: "tok"}, "work": {port.LabelKey: "tok"}}}
	server := httptest.NewServer(a)
	defer server.Close()
	endpoint := "tcp://" + strings.TrimPrefix(server.URL, "http://")
	engine := Engine{Coverage: true}
	for _, id := range []string{"proxy", "work"} {
		if err := engine.Remove(context.Background(), endpoint, id); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(a.calls, ","); got != "inspect proxy,stop proxy,delete proxy,inspect work,delete work" {
		t.Errorf("calls = %s, want the proxy stopped before its removal and the workload removed without a stop", got)
	}
	if a.stopFor != "5" {
		t.Errorf("stop timeout = %q, want 5 seconds", a.stopFor)
	}
}

func TestARunWithoutCoverageRemovesTheProxyAtOnce(t *testing.T) {
	a := &api{labels: map[string]map[string]string{"proxy": {port.ProxyLabelKey: "tok"}}}
	server := httptest.NewServer(a)
	defer server.Close()
	if err := (Engine{}).Remove(context.Background(), "tcp://"+strings.TrimPrefix(server.URL, "http://"), "proxy"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(a.calls, ","); got != "delete proxy" {
		t.Errorf("calls = %s, want only the removal", got)
	}
}

func TestAProxyThatCannotBeStoppedIsStillRemoved(t *testing.T) {
	a := &api{labels: map[string]map[string]string{"proxy": {port.ProxyLabelKey: "tok"}}, failStop: true}
	server := httptest.NewServer(a)
	defer server.Close()
	if err := (Engine{Coverage: true}).Remove(context.Background(), "tcp://"+strings.TrimPrefix(server.URL, "http://"), "proxy"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if strings.Join(a.deleted, ",") != "proxy" {
		t.Errorf("removed %v", a.deleted)
	}
}
