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

	// what the engine answers wrongly, each off unless set
	inspectsAllowed int  // inspects answered before the rest fail; 0 with failInspects unset means no limit
	failInspects    bool // fail every inspect after inspectsAllowed
	inspects        int
	noAddress       bool // the proxy has no address on the internal network
	noSettings      bool // the engine answers an inspect with no network settings at all
	logsFail        bool // the logs call fails
	badFrame        bool // the logs stream is not a framed stream
	networkCreates  int
	failNetworkAt   int // the nth network create fails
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
		a.networkCreates++
		if a.networkCreates == a.failNetworkAt {
			http.Error(w, `{"message":"refused"}`, http.StatusInternalServerError)
			return
		}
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
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/logs") && a.logsFail:
		http.Error(w, `{"message":"no logs"}`, http.StatusInternalServerError)
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/logs") && a.badFrame:
		_, _ = w.Write([]byte{9, 0, 0, 0, 0, 0, 0, 5, 'a', 'b', 'c', 'd', 'e'})
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/logs"):
		frame := make([]byte, 8)
		frame[0] = 1
		binary.BigEndian.PutUint32(frame[4:], uint32(len(a.logs)))
		_, _ = w.Write(append(frame, a.logs...))
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/json") && strings.HasPrefix(path, "/containers/"):
		a.inspects++
		if a.failInspects && a.inspects > a.inspectsAllowed {
			http.Error(w, `{"message":"cannot inspect"}`, http.StatusInternalServerError)
			return
		}
		networks := map[string]any{
			"itos-container-tok-internal": map[string]any{"IPAddress": "172.30.1.2"},
			"itos-container-tok-outside":  map[string]any{"IPAddress": "172.30.2.2"}}
		if a.noAddress {
			networks = map[string]any{"itos-container-tok-outside": map[string]any{"IPAddress": "172.30.2.2"}}
		}
		reply := map[string]any{"Id": "proxy-id", "State": map[string]any{"Running": a.running, "Status": "running"},
			"NetworkSettings": map[string]any{"Networks": networks}}
		if a.noSettings {
			delete(reply, "NetworkSettings")
		}
		_ = json.NewEncoder(w).Encode(reply)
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
	if options, _ := a.networks[0]["Options"].(map[string]any); options["com.docker.network.bridge.gateway_mode_ipv4"] != "isolated" || len(options) != 1 {
		t.Errorf("the internal network's options = %v, want its host address withheld", a.networks[0]["Options"])
	}
	if options, _ := a.networks[1]["Options"].(map[string]any); len(options) != 0 {
		t.Errorf("the outside network's options = %v, want none", options)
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

// startWith runs Start against an engine set up by edit and returns its error.
func startWith(t *testing.T, edit func(*egressAPI)) error {
	t.Helper()
	a := &egressAPI{logs: `{"event":"ready"}` + "\n"}
	edit(a)
	endpoint, closeServer := egressEndpoint(a)
	defer closeServer()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := (Egress{}).Start(ctx, endpoint, open)
	return err
}

func TestStartNamesEachWayTheEngineFailsAfterTheProxyStarted(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*egressAPI)
		want string
	}{
		{"the outside network cannot be created", func(a *egressAPI) { a.failNetworkAt = 2 }, "outside network"},
		{"the first inspect fails", func(a *egressAPI) { a.failInspects = true }, "inspecting the run's proxy container"},
		{"the inspect after ready fails", func(a *egressAPI) { a.failInspects, a.inspectsAllowed = true, 1 }, "no address for the run's proxy"},
		{"the engine reports no network settings for the proxy", func(a *egressAPI) { a.noSettings = true }, "no address for the run's proxy"},
		{"the proxy has no address on the internal network", func(a *egressAPI) { a.noAddress = true }, "no address for the run's proxy"},
		{"the log cannot be read", func(a *egressAPI) { a.logsFail = true }, "reading the run's proxy log"},
	} {
		if err := startWith(t, c.edit); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to say %q", c.name, err, c.want)
		}
	}
}

func TestAProxyLogThatIsNotAFramedStreamIsNotReadyYet(t *testing.T) {
	err := startWith(t, func(a *egressAPI) { a.badFrame = true })
	if err == nil || !strings.Contains(err.Error(), "not ready in time") {
		t.Errorf("err = %v, want the run to wait and then report the proxy not ready", err)
	}
}

func TestACoveredProxyGetsTheCounterFolderWritableAndNamedInItsEnvironment(t *testing.T) {
	for _, folder := range []string{"", "/run/cover/ID-EGRESS-01"} {
		a := &egressAPI{logs: `{"schema":1,"seq":1,"event":"ready"}` + "\n"}
		endpoint, closeServer := egressEndpoint(a)
		if _, err := (Egress{Executable: "/usr/bin/itos-container", Coverage: folder}).Start(context.Background(), endpoint, open); err != nil {
			t.Fatal(err)
		}
		closeServer()
		env, _ := json.Marshal(a.container["Env"])
		mounts, _ := json.Marshal(a.container["HostConfig"].(map[string]any)["Mounts"])
		binds := strings.Count(string(mounts), `"Type":"bind"`)
		if folder == "" {
			if string(env) != "null" || binds != 1 {
				t.Errorf("without coverage: env %s, %d mounts %s; want none and the executable alone", env, binds, mounts)
			}
			continue
		}
		if string(env) != `["GOCOVERDIR=/run/cover/ID-EGRESS-01"]` {
			t.Errorf("env = %s", env)
		}
		want := `{"Source":"/run/cover/ID-EGRESS-01","Target":"/run/cover/ID-EGRESS-01","Type":"bind"}`
		if binds != 2 || !strings.Contains(string(mounts), want) || strings.Count(string(mounts), `"ReadOnly":true`) != 1 {
			t.Errorf("mounts = %s, want the executable read-only and the counter folder writable", mounts)
		}
	}
}
