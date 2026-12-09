package docker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type api struct {
	mu      sync.Mutex
	filters []string
	deleted []string
	forced  []string
	failOn  string
}

func (a *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/containers/json"):
		a.filters = append(a.filters, r.URL.Query().Get("filters")+" all="+r.URL.Query().Get("all"))
		_ = json.NewEncoder(w).Encode([]map[string]any{{"Id": "aaa"}, {"Id": "bbb"}})
	case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/"):
		id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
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

func TestRemoveListsByTheExactLabelAndForceRemovesEach(t *testing.T) {
	a := &api{}
	server := httptest.NewServer(a)
	defer server.Close()
	endpoint := "tcp://" + strings.TrimPrefix(server.URL, "http://")
	if err := (Engine{}).Remove(context.Background(), endpoint, "itos-container.run=abc"); err != nil {
		t.Fatal(err)
	}
	if len(a.filters) != 1 || !strings.Contains(a.filters[0], "itos-container.run=abc") || !strings.Contains(a.filters[0], "all=1") && !strings.Contains(a.filters[0], "all=true") {
		t.Errorf("list = %v", a.filters)
	}
	if strings.Join(a.deleted, ",") != "aaa,bbb" || strings.Join(a.forced, ",") != "1,1" && strings.Join(a.forced, ",") != "true,true" {
		t.Errorf("removed %v forced %v", a.deleted, a.forced)
	}
}

func TestRemoveStopsAtTheFirstFailure(t *testing.T) {
	a := &api{failOn: "aaa"}
	server := httptest.NewServer(a)
	defer server.Close()
	if err := (Engine{}).Remove(context.Background(), "tcp://"+strings.TrimPrefix(server.URL, "http://"), "l=1"); err == nil {
		t.Error("a failed removal was not reported")
	}
	if len(a.deleted) != 0 {
		t.Errorf("removed %v after the failure", a.deleted)
	}
}

func TestRemoveReportsAnEngineThatCannotBeReached(t *testing.T) {
	if err := (Engine{}).Remove(context.Background(), "tcp://127.0.0.1:1", "l=1"); err == nil {
		t.Error("an unreachable engine was not reported")
	}
	if err := (Engine{}).Remove(context.Background(), "::bad::", "l=1"); err == nil {
		t.Error("a bad endpoint was not reported")
	}
}
