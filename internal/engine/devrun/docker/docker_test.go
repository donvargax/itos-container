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
