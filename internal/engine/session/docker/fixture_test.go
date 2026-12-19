package docker

import (
	"encoding/binary"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/api/types/volume"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// seededAPI serves what an earlier run left in the engine: it observes, signals, waits for and
// removes seeded resources, and refuses every request that would create or start one.
type seededAPI struct {
	mu         sync.Mutex
	containers map[string]*container.InspectResponse
	volumes    map[string]volume.Volume
	networks   map[string]map[string]any
	exit       int
	logs       []byte
	logQueries []string
	signals    []string
}

func seededFixture(t *testing.T) (Engine, sp.Binding, *seededAPI, *st.Readiness) {
	t.Helper()
	a := &seededAPI{containers: map[string]*container.InspectResponse{}, volumes: map[string]volume.Volume{}, networks: map[string]map[string]any{}}
	e, b, pin := sdkHandlerFixture(t, func(w http.ResponseWriter, r *http.Request, b sp.Binding) {
		a.mu.Lock()
		defer a.mu.Unlock()
		path := strings.TrimPrefix(r.URL.Path, "/v1.56")
		w.Header().Set("Content-Type", "application/json")
		kind, rest, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
		name, action, _ := strings.Cut(rest, "/")
		switch {
		case path == "/info":
			_ = json.NewEncoder(w).Encode(map[string]string{"ID": b.EngineID})
		case kind == "volumes" && (r.Method == http.MethodGet || r.Method == http.MethodDelete):
			v, ok := a.volumes[name]
			switch {
			case !ok:
				w.WriteHeader(http.StatusNotFound)
			case r.Method == http.MethodGet:
				_ = json.NewEncoder(w).Encode(v)
			default:
				if force := r.URL.Query().Get("force"); force != "" && force != "0" && force != "false" {
					t.Error("volume removal requested force")
				}
				delete(a.volumes, name)
				w.WriteHeader(http.StatusNoContent)
			}
		case kind == "networks" && (r.Method == http.MethodGet || r.Method == http.MethodDelete):
			id, v := a.network(name)
			switch {
			case v == nil:
				w.WriteHeader(http.StatusNotFound)
			case r.Method == http.MethodGet:
				_ = json.NewEncoder(w).Encode(v)
			default:
				delete(a.networks, id)
				w.WriteHeader(http.StatusNoContent)
			}
		case kind == "containers":
			id, v := a.container(name)
			switch {
			case v == nil:
				w.WriteHeader(http.StatusNotFound)
			case r.Method == http.MethodDelete:
				if r.URL.Query().Get("v") == "1" || (r.URL.Query().Get("force") == "1") != (v.State.Status != "created") {
					t.Error("unsafe removal", r.URL.RawQuery)
				}
				delete(a.containers, id)
				w.WriteHeader(http.StatusNoContent)
			case action == "json":
				_ = json.NewEncoder(w).Encode(v)
			case action == "kill":
				a.signals = append(a.signals, name+" "+r.URL.Query().Get("signal"))
				v.State = &container.State{Status: "exited", StartedAt: v.State.StartedAt}
				w.WriteHeader(http.StatusNoContent)
			case action == "wait":
				_ = json.NewEncoder(w).Encode(map[string]any{"StatusCode": a.exit})
			case action == "logs":
				a.logQueries = append(a.logQueries, r.URL.RawQuery)
				w.Header().Set("Content-Type", "application/vnd.docker.raw-stream")
				_, _ = w.Write(a.logs)
			default:
				t.Error("unexpected container request", r.Method, path)
				w.WriteHeader(http.StatusBadRequest)
			}
		default:
			t.Error("unexpected request", r.Method, path)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	return e, b, a, pin
}

func (a *seededAPI) container(target string) (string, *container.InspectResponse) {
	for id, v := range a.containers {
		if id == target || v.Name == "/"+target {
			return id, v
		}
	}
	return "", nil
}

func (a *seededAPI) network(target string) (string, map[string]any) {
	for id, v := range a.networks {
		if id == target || v["Name"] == target {
			return id, v
		}
	}
	return "", nil
}

func (a *seededAPI) seedContainer(id, name, image, status string, labels map[string]string) *container.InspectResponse {
	state := &container.State{Status: container.ContainerState(status)}
	if status == "running" {
		state.Running, state.Pid, state.StartedAt = true, 123, "2026-11-09T12:00:00Z"
	}
	v := &container.InspectResponse{ID: id, Name: "/" + name, Image: image, Config: &container.Config{Labels: labels}, State: state,
		NetworkSettings: &container.NetworkSettings{Networks: map[string]*network.EndpointSettings{}}}
	a.containers[id] = v
	return v
}

func recordLabels(r sp.Record) map[string]string {
	return map[string]string{"io.itos-container.intent": r.NameToken(), "io.itos-container.project": r.Project, "io.itos-container.fingerprint": r.Fingerprint}
}

func (a *seededAPI) seedAnchor(r sp.Record) {
	labels := recordLabels(r)
	labels["io.itos-container.session"], labels["io.itos-container.device"] = r.Anchor.Session, r.Anchor.Device
	labels["io.itos-container.inode"], labels["io.itos-container.kind"] = r.Anchor.Inode, "checkout-anchor"
	a.volumes[r.Anchor.Name] = volume.Volume{Name: r.Anchor.Name, Driver: "local", Scope: "local", CreatedAt: "2026-11-07T17:00:00Z",
		Options: map[string]string{"type": "none", "o": "bind", "device": r.Anchor.Source}, Labels: labels}
}

func (a *seededAPI) seedEgress(r sp.Record, b sp.Binding) {
	for _, kind := range []sp.NetworkKind{sp.InternalNetwork, sp.EgressNetwork} {
		o := st.EgressNetwork(r, kind)
		labels := recordLabels(r)
		labels["io.itos-container.session"], labels["io.itos-container.kind"] = o.Session, o.Kind
		v := map[string]any{"Id": o.ID, "Name": o.Name, "Driver": "bridge", "Scope": "local", "Internal": o.Internal, "Labels": labels, "Containers": map[string]any{}}
		if o.Isolated {
			v["Options"] = map[string]string{isolatedOption: "isolated"}
		}
		if o.Gateway {
			v["IPAM"] = map[string]any{"Config": []any{map[string]any{"Gateway": "172.20.0.1"}}}
		}
		a.networks[o.ID] = v
	}
	labels := recordLabels(r)
	labels["io.itos-container.session"], labels["io.itos-container.kind"] = r.Anchor.Session, "egress-proxy"
	a.seedContainer(r.Egress.Proxy.ID, r.Egress.Proxy.Name, b.Egress.ImageID, "running", labels)
}

func logFrame(stream byte, data string) []byte {
	h := make([]byte, 8)
	h[0] = stream
	binary.BigEndian.PutUint32(h[4:], uint32(len(data)))
	return append(h, []byte(data)...)
}
