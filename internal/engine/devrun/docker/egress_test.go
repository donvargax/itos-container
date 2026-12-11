package docker

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// egressAPI is an engine that holds what Start creates and answers what it asks.
type egressAPI struct {
	mu        sync.Mutex
	calls     []string
	networks  []map[string]any
	container map[string]any
	logs      string // the proxy's standard output
	running   bool
	refuse    string // the path suffix answered with a failure
	removed   []string
	filters   string
}

func (a *egressAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	path := r.URL.Path
	if i := strings.Index(r.URL.Path, "/networks"); i >= 0 {
		path = r.URL.Path[i:]
	} else if i := strings.Index(r.URL.Path, "/containers"); i >= 0 {
		path = r.URL.Path[i:]
	}
	a.calls = append(a.calls, r.Method+" "+path)
	if a.refuse != "" && strings.HasSuffix(path, a.refuse) {
		http.Error(w, `{"message":"refused"}`, http.StatusInternalServerError)
		return
	}
	body, _ := io.ReadAll(r.Body)
	switch {
	case r.Method == http.MethodPost && path == "/networks/create":
		var made map[string]any
		_ = json.Unmarshal(body, &made)
		a.networks = append(a.networks, made)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"Id": "net-" + made["Name"].(string)})
	case r.Method == http.MethodPost && path == "/containers/create":
		_ = json.Unmarshal(body, &a.container)
		a.container["name"] = r.URL.Query().Get("name")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"Id": "proxy-id"})
	case r.Method == http.MethodPost && strings.HasSuffix(path, "/start"):
		a.running = true
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/logs"):
		frame := make([]byte, 8)
		frame[0] = 1
		binary.BigEndian.PutUint32(frame[4:], uint32(len(a.logs)))
		_, _ = w.Write(append(frame, a.logs...))
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/json") && strings.HasPrefix(path, "/containers/"):
		_ = json.NewEncoder(w).Encode(map[string]any{"Id": "proxy-id", "State": map[string]any{"Running": a.running, "Status": "running"},
			"NetworkSettings": map[string]any{"Networks": map[string]any{
				"itos-container-tok-internal": map[string]any{"IPAddress": "172.30.1.2"},
				"itos-container-tok-outside":  map[string]any{"IPAddress": "172.30.2.2"}}}})
	case r.Method == http.MethodGet && path == "/networks":
		a.filters = r.URL.Query().Get("filters")
		_ = json.NewEncoder(w).Encode([]map[string]any{{"Id": "n1"}, {"Id": "n2"}})
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/networks/"):
		a.removed = append(a.removed, strings.TrimPrefix(path, "/networks/"))
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func egressEndpoint(a *egressAPI) (string, func()) {
	server := httptest.NewServer(a)
	return "tcp://" + strings.TrimPrefix(server.URL, "http://"), server.Close
}

var open = port.Open{Label: "itos-container.run=tok", Token: "tok", UID: "1001", GID: "1002", ProxyImageID: "sha256:" + strings.Repeat("b", 64)}

func TestStartMakesTwoLabeledNetworksAndAHardenedProxyAndNamesItsAddress(t *testing.T) {
	a := &egressAPI{logs: `{"schema":1,"seq":1,"event":"ready"}` + "\n"}
	endpoint, closeServer := egressEndpoint(a)
	defer closeServer()
	route, err := (Egress{Executable: "/usr/bin/itos-container"}).Start(context.Background(), endpoint, open)
	if err != nil {
		t.Fatal(err)
	}
	if route != (port.Route{Network: "itos-container-tok-internal", Proxy: "http://172.30.1.2:3128"}) {
		t.Errorf("route = %+v", route)
	}
	if len(a.networks) != 2 || a.networks[0]["Name"] != "itos-container-tok-internal" || a.networks[0]["Internal"] != true || a.networks[1]["Name"] != "itos-container-tok-outside" || a.networks[1]["Internal"] == true {
		t.Fatalf("networks = %v, want the internal one first and an outside one", a.networks)
	}
	for _, n := range a.networks {
		if labels, _ := n["Labels"].(map[string]any); labels[port.LabelKey] != "tok" {
			t.Errorf("network %v lacks the run's label", n["Name"])
		}
	}
	c := a.container
	cfg := c["Image"]
	if cfg != open.ProxyImageID || c["User"] != "1001:1002" || c["name"] != "itos-container-tok-proxy" {
		t.Errorf("container = %v", c)
	}
	if cmd, _ := json.Marshal(c["Cmd"]); string(cmd) != `["/itos-container","__egress-proxy","--","open"]` {
		t.Errorf("command = %s", cmd)
	}
	host := c["HostConfig"].(map[string]any)
	if host["NetworkMode"] != "itos-container-tok-outside" || host["ReadonlyRootfs"] != true {
		t.Errorf("host config = %v", host)
	}
	if drop, _ := json.Marshal(host["CapDrop"]); string(drop) != `["ALL"]` {
		t.Errorf("CapDrop = %s", drop)
	}
	if mounts, _ := json.Marshal(host["Mounts"]); !strings.Contains(string(mounts), `"Source":"/usr/bin/itos-container"`) || !strings.Contains(string(mounts), `"ReadOnly":true`) {
		t.Errorf("mounts = %s", mounts)
	}
	endpoints := c["NetworkingConfig"].(map[string]any)["EndpointsConfig"].(map[string]any)
	if len(endpoints) != 2 || endpoints["itos-container-tok-internal"] == nil || endpoints["itos-container-tok-outside"] == nil {
		t.Errorf("the proxy joins %v, want both networks", endpoints)
	}
	if labels := c["Labels"].(map[string]any); labels[port.ProxyLabelKey] != "tok" || len(labels) != 1 {
		t.Errorf("proxy labels = %v, want only the proxy label, which the devcontainer CLI does not take for the workload", labels)
	}
}

func TestStartWaitsForTheProxysReadyRecord(t *testing.T) {
	a := &egressAPI{logs: "listening\n"}
	endpoint, closeServer := egressEndpoint(a)
	defer closeServer()
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	if _, err := (Egress{}).Start(ctx, endpoint, open); err == nil || !strings.Contains(err.Error(), "ready") {
		t.Errorf("a proxy with no ready record: err = %v", err)
	}
}

func TestStartReportsEachFailureAndStopsThere(t *testing.T) {
	for _, c := range []struct{ refuse, text, last string }{
		{"/networks/create", "internal network", "POST /networks/create"},
		{"/containers/create", "proxy container", "POST /containers/create"},
		{"/start", "starting", "POST /containers/proxy-id/start"},
	} {
		a := &egressAPI{refuse: c.refuse, logs: `{"event":"ready"}`}
		endpoint, closeServer := egressEndpoint(a)
		_, err := (Egress{}).Start(context.Background(), endpoint, open)
		closeServer()
		if err == nil || !strings.Contains(err.Error(), c.text) || a.calls[len(a.calls)-1] != c.last {
			t.Errorf("refusing %s: err = %v, last call %q", c.refuse, err, a.calls[len(a.calls)-1])
		}
	}
}

func TestAProxyThatIsNotRunningIsAFailure(t *testing.T) {
	a := &egressAPI{logs: `{"event":"ready"}`}
	endpoint, closeServer := egressEndpoint(a)
	defer closeServer()
	a.refuse = ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/start") {
			a.mu.Lock()
			a.calls = append(a.calls, "start")
			a.mu.Unlock()
			w.WriteHeader(http.StatusNoContent) // started, but never running
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer server.Close()
	_ = endpoint
	if _, err := (Egress{}).Start(context.Background(), "tcp://"+strings.TrimPrefix(server.URL, "http://"), open); err == nil || !strings.Contains(err.Error(), "not running") {
		t.Errorf("err = %v, want the proxy reported as not running", err)
	}
}

func TestRemoveDeletesEveryNetworkOfTheLabelAndReportsAFailure(t *testing.T) {
	a := &egressAPI{}
	endpoint, closeServer := egressEndpoint(a)
	defer closeServer()
	if err := (Egress{}).Remove(context.Background(), endpoint, open.Label); err != nil {
		t.Fatal(err)
	}
	if strings.Join(a.removed, ",") != "n1,n2" || !strings.Contains(a.filters, "itos-container.run=tok") {
		t.Errorf("removed %v by the filter %q", a.removed, a.filters)
	}
	a.refuse = "/n2"
	if err := (Egress{}).Remove(context.Background(), endpoint, open.Label); err == nil {
		t.Error("a network that could not be removed was not reported")
	}
}

func TestAnEngineThatCannotBeReachedFailsStartAndRemove(t *testing.T) {
	if _, err := (Egress{}).Start(context.Background(), "tcp://127.0.0.1:1", open); err == nil {
		t.Error("start: an unreachable engine was not reported")
	}
	if err := (Egress{}).Remove(context.Background(), "tcp://127.0.0.1:1", open.Label); err == nil {
		t.Error("remove: an unreachable engine was not reported")
	}
	for _, endpoint := range []string{"::bad::"} {
		if _, err := (Egress{}).Start(context.Background(), endpoint, open); err == nil {
			t.Errorf("start: %s was not reported", endpoint)
		}
		if err := (Egress{}).Remove(context.Background(), endpoint, open.Label); err == nil {
			t.Errorf("remove: %s was not reported", endpoint)
		}
	}
}
