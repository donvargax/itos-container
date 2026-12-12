package features

// slice-106's fixture: the engine endpoint of an open run on the CLI path. It holds the networks and
// containers the product creates itself (its own internal network, its outside network and its proxy
// container), answers the calls the product makes to create, connect, start, inspect, list and remove
// them, and records each one with the number of "up" calls the fake devcontainer CLI had received by
// then, so a row can say the proxy existed before the container came up. The workload's own container
// is the fake CLI's, as in slice-98.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
)

const (
	slice106Key = "itos-container.run"
	// slice106ProxyKey is the label of the proxy container: the devcontainer CLI takes any container
	// with the run's own label for the workload, so the proxy carries this one instead.
	slice106ProxyKey = "itos-container.run-proxy"
)

type slice106Net struct {
	ID, Name string
	Internal bool
	Labels   map[string]string
	Subnet   int
}

type slice106Ctr struct {
	ID, Name string
	Labels   map[string]string
	Nets     []string // network IDs, in attachment order
	Started  bool
}

// slice106Event is one create, connect, start or removal, in the order the engine saw it.
type slice106Event struct {
	Kind     string // network-create, container-create, network-connect, container-start, container-remove, network-remove
	ID, Name string
	Internal bool
	Label    string // the run label the created object carried
	Ups      int    // "up" calls the fake CLI had received when the engine saw it
}

type slice106Engine struct {
	w  *world
	mu sync.Mutex
	// refuse names the call the engine refuses: "outside network", "proxy start" or "internal network removal".
	refuse     string
	holdReady  bool // the proxy's logs never carry the ready record
	polled     int  // how many times the run read the proxy's logs
	networks   map[string]*slice106Net
	containers map[string]*slice106Ctr
	events     []slice106Event
	// madeNets and madeCtrs keep every object the run created, removed or not, for the rows that look at
	// what the run made after it has cleaned up.
	madeNets map[string]*slice106Net
	madeCtrs map[string]*slice106Ctr
	// bodies is every request body the engine received (slice-100 looks for a credential in them).
	bodies [][]byte
}

func slice106ID(kind, name string) string {
	sum := sha256.Sum256([]byte(kind + "/" + name))
	return hex.EncodeToString(sum[:])
}

func (e *slice106Engine) ups() int {
	calls, _ := e.w.slice98Calls()
	n := 0
	for _, c := range calls {
		if c.Verb == "up" {
			n++
		}
	}
	return n
}

func (e *slice106Engine) note(kind, id, name string, internal bool) {
	label := ""
	if n := e.networks[id]; n != nil {
		label = n.Labels[slice106Key]
	} else if c := e.containers[id]; c != nil {
		label = c.Labels[slice106Key] + c.Labels[slice106ProxyKey]
	}
	e.events = append(e.events, slice106Event{Kind: kind, ID: id, Name: name, Internal: internal, Label: label, Ups: e.ups()})
}

func (e *slice106Engine) network(ref string) *slice106Net {
	if n := e.networks[ref]; n != nil {
		return n
	}
	for _, n := range e.networks {
		if n.Name == ref {
			return n
		}
	}
	return nil
}

func (e *slice106Engine) container(ref string) *slice106Ctr {
	if c := e.containers[ref]; c != nil {
		return c
	}
	for _, c := range e.containers {
		if c.Name == ref {
			return c
		}
	}
	return nil
}

// labels is what the engine holds for every container of this fixture, by ID.
func (e *slice106Engine) labels() map[string]map[string]string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := map[string]map[string]string{}
	for id, c := range e.containers {
		out[id] = c.Labels
	}
	return out
}

func (e *slice106Engine) removeContainer(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if c := e.containers[id]; c != nil {
		e.note("container-remove", id, c.Name, false)
		delete(e.containers, id)
	}
}

func slice106Reply(out http.ResponseWriter, status int, body any) {
	out.Header().Set("Content-Type", "application/json")
	out.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(out).Encode(body)
	}
}

func slice106Fail(out http.ResponseWriter, status int, message string) {
	slice106Reply(out, status, map[string]string{"message": message})
}

func slice106Matches(labels map[string]string, filters []string) bool {
	for _, want := range filters {
		key, value, hasValue := strings.Cut(want, "=")
		got, ok := labels[key]
		if !ok || (hasValue && got != value) {
			return false
		}
	}
	return true
}

// serve answers the calls that create, hold and remove the run's own networks and proxy. Listing and
// removing containers is slice-98's, which asks labels() for the containers made here.
func (e *slice106Engine) serve(out http.ResponseWriter, r *http.Request, path string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if r.Body != nil {
		data, _ := io.ReadAll(r.Body)
		e.bodies = append(e.bodies, data)
		r.Body = io.NopCloser(bytes.NewReader(data))
	}
	switch {
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/images/") && strings.HasSuffix(path, "/json"):
		// The pinned proxy image, present, as the old path's egress fixture holds it.
		slice106Reply(out, http.StatusOK, map[string]any{"Id": "sha256:" + strings.Repeat("b", 64), "RepoDigests": []string{busyboxFixturePin}, "Os": "linux", "Architecture": "amd64", "Config": map[string]any{}})
		return true
	case r.Method == http.MethodPost && path == "/networks/create":
		var body struct {
			Name     string
			Internal bool
			Labels   map[string]string
		}
		data, _ := io.ReadAll(r.Body)
		if json.Unmarshal(data, &body) != nil || body.Name == "" {
			slice106Fail(out, http.StatusBadRequest, "bad network create")
			return true
		}
		if !body.Internal && e.refuse == "outside network" {
			slice106Fail(out, http.StatusInternalServerError, "fixture refuses the outside network")
			return true
		}
		n := &slice106Net{ID: slice106ID("network", body.Name), Name: body.Name, Internal: body.Internal, Labels: body.Labels, Subnet: len(e.networks) + 1}
		e.networks[n.ID] = n
		e.madeNets[n.ID] = n
		e.note("network-create", n.ID, n.Name, n.Internal)
		slice106Reply(out, http.StatusCreated, map[string]string{"Id": n.ID, "Warning": ""})
		return true
	case r.Method == http.MethodPost && path == "/containers/create":
		var body struct {
			Labels           map[string]string
			HostConfig       struct{ NetworkMode string }
			NetworkingConfig struct{ EndpointsConfig map[string]json.RawMessage }
		}
		data, _ := io.ReadAll(r.Body)
		if json.Unmarshal(data, &body) != nil {
			slice106Fail(out, http.StatusBadRequest, "bad container create")
			return true
		}
		name := r.URL.Query().Get("name")
		if name == "" {
			name = fmt.Sprintf("container-%d", len(e.containers)+1)
		}
		c := &slice106Ctr{ID: slice106ID("container", name), Name: name, Labels: body.Labels}
		attach := func(ref string) {
			if n := e.network(ref); n != nil && !slices.Contains(c.Nets, n.ID) {
				c.Nets = append(c.Nets, n.ID)
			}
		}
		attach(body.HostConfig.NetworkMode)
		for ref := range body.NetworkingConfig.EndpointsConfig {
			attach(ref)
		}
		e.containers[c.ID] = c
		e.madeCtrs[c.ID] = c
		e.note("container-create", c.ID, c.Name, false)
		slice106Reply(out, http.StatusCreated, map[string]any{"Id": c.ID, "Warnings": []string{}})
		return true
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/networks/") && strings.HasSuffix(path, "/connect"):
		n := e.network(strings.TrimSuffix(strings.TrimPrefix(path, "/networks/"), "/connect"))
		var body struct{ Container string }
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &body)
		c := e.container(body.Container)
		if n == nil || c == nil {
			slice106Fail(out, http.StatusNotFound, "no such network or container")
			return true
		}
		c.Nets = append(c.Nets, n.ID)
		e.note("network-connect", n.ID, c.Name, n.Internal)
		out.WriteHeader(http.StatusOK)
		return true
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/containers/") && strings.HasSuffix(path, "/start"):
		c := e.container(strings.TrimSuffix(strings.TrimPrefix(path, "/containers/"), "/start"))
		if c == nil {
			slice106Fail(out, http.StatusNotFound, "no such container")
			return true
		}
		if e.refuse == "proxy start" {
			slice106Fail(out, http.StatusInternalServerError, "fixture refuses to start the proxy")
			return true
		}
		c.Started = true
		e.note("container-start", c.ID, c.Name, false)
		out.WriteHeader(http.StatusNoContent)
		return true
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/containers/") && (strings.HasSuffix(path, "/stop") || strings.HasSuffix(path, "/kill")):
		out.WriteHeader(http.StatusNoContent)
		return true
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/containers/") && strings.HasSuffix(path, "/json"):
		c := e.container(strings.TrimSuffix(strings.TrimPrefix(path, "/containers/"), "/json"))
		if c == nil {
			return false // the workload's container is slice-98's
		}
		attached := map[string]any{}
		for _, id := range c.Nets {
			n := e.networks[id]
			if n == nil {
				continue
			}
			attached[n.Name] = map[string]any{"NetworkID": n.ID, "IPAddress": fmt.Sprintf("172.30.%d.2", n.Subnet), "Gateway": fmt.Sprintf("172.30.%d.1", n.Subnet)}
		}
		slice106Reply(out, http.StatusOK, map[string]any{"Id": c.ID, "Name": "/" + c.Name, "Config": map[string]any{"Labels": c.Labels}, "State": map[string]any{"Status": "running", "Running": c.Started}, "NetworkSettings": map[string]any{"Networks": attached}})
		return true
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/containers/") && strings.HasSuffix(path, "/logs"):
		if e.container(strings.TrimSuffix(strings.TrimPrefix(path, "/containers/"), "/logs")) == nil {
			return false
		}
		e.polled++
		if e.holdReady {
			return true
		}
		// the proxy's standard output, in the engine's stream framing: its ready record
		line := `{"schema":1,"seq":1,"time":"2026-01-01T00:00:00Z","event":"ready"}` + "\n"
		frame := []byte{1, 0, 0, 0, byte(len(line) >> 24), byte(len(line) >> 16), byte(len(line) >> 8), byte(len(line))}
		_, _ = out.Write(append(frame, line...))
		return true
	case r.Method == http.MethodGet && path == "/networks":
		filters := slice98Filters(r.URL.Query().Get("filters"))
		list := []map[string]any{}
		for _, n := range e.networks {
			if slice106Matches(n.Labels, filters) {
				list = append(list, map[string]any{"Id": n.ID, "Name": n.Name, "Driver": "bridge", "Internal": n.Internal, "Labels": n.Labels})
			}
		}
		slice106Reply(out, http.StatusOK, list)
		return true
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/networks/"):
		n := e.network(strings.TrimPrefix(path, "/networks/"))
		if n == nil {
			slice106Fail(out, http.StatusNotFound, "no such network")
			return true
		}
		members := map[string]any{}
		for _, c := range e.containers {
			for _, id := range c.Nets {
				if id == n.ID {
					members[c.ID] = map[string]any{"Name": c.Name}
				}
			}
		}
		slice106Reply(out, http.StatusOK, map[string]any{"Id": n.ID, "Name": n.Name, "Driver": "bridge", "Scope": "local", "Internal": n.Internal, "Labels": n.Labels, "Containers": members,
			"IPAM": map[string]any{"Config": []map[string]string{{"Subnet": fmt.Sprintf("172.30.%d.0/24", n.Subnet), "Gateway": fmt.Sprintf("172.30.%d.1", n.Subnet)}}}})
		return true
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/networks/"):
		n := e.network(strings.TrimPrefix(path, "/networks/"))
		if n == nil {
			slice106Fail(out, http.StatusNotFound, "no such network")
			return true
		}
		if n.Internal && e.refuse == "internal network removal" {
			slice106Fail(out, http.StatusInternalServerError, "fixture refuses to remove the internal network")
			return true
		}
		e.note("network-remove", n.ID, n.Name, n.Internal)
		delete(e.networks, n.ID)
		out.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// slice106 is the scenario's slice-106 state.
type slice106World struct {
	engine *slice106Engine
	signal string // SIGINT or SIGTERM, when the run is ended by a signal while its command runs
	// proxyHeld means the signal comes while the run waits for the proxy, which never reports ready.
	proxyHeld bool
	real      *slice106Real
}

func (w *world) slice106() *slice106World {
	if w.slice106World == nil {
		w.slice106World = &slice106World{}
	}
	return w.slice106World
}

// slice106Fixture is the Given of every local row: slice-98's fixture, which answers the CLI path's
// list and removal of the workload's container, with the run's own networks and proxy beside it.
func (w *world) slice106Fixture() error {
	if err := w.slice98Fixture(false, false); err != nil {
		return err
	}
	e := &slice106Engine{w: w, networks: map[string]*slice106Net{}, containers: map[string]*slice106Ctr{}, madeNets: map[string]*slice106Net{}, madeCtrs: map[string]*slice106Ctr{}}
	w.slice98().api.open = e
	w.slice106().engine = e
	return nil
}
