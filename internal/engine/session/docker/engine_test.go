package docker

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moby/moby/client"

	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
	rf "github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// sdkFixture serves the unstarted container an earlier run recorded for the binding's intent.
func sdkFixture(t *testing.T) (Engine, sp.Binding, *st.Readiness) {
	t.Helper()
	removed := false
	return sdkHandlerFixture(t, func(w http.ResponseWriter, r *http.Request, b sp.Binding) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/info"):
			_ = json.NewEncoder(w).Encode(map[string]string{"ID": b.EngineID})
		case r.Method == http.MethodDelete:
			if r.URL.Query().Get("force") == "1" || r.URL.Query().Get("v") == "1" {
				t.Error("unsafe removal")
			}
			removed = true
			w.WriteHeader(204)
		case removed:
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"message":"absent"}`))
		default:
			record := b.Intent(strings.Repeat("1", 64))
			_ = json.NewEncoder(w).Encode(map[string]any{"Id": strings.Repeat("c", 64), "Name": "/" + record.Name, "Image": b.ImageID,
				"Config": map[string]any{"Labels": recordLabels(record)}, "State": map[string]any{"Status": "created", "Running": false, "Pid": 0, "StartedAt": ""}})
		}
	})
}

func sdkHandlerFixture(t *testing.T, handler func(http.ResponseWriter, *http.Request, sp.Binding)) (Engine, sp.Binding, *st.Readiness) {
	t.Helper()
	dir, err := os.MkdirTemp("", "slice-9-sdk-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "socket")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Skip("Unix socket fixture unavailable")
	}
	b, _, _ := st.Fixture()
	b.Endpoint = "unix://" + path
	pin := &st.Readiness{EndpointValue: b.Endpoint, Current: true, VersionValue: rp.Version{Product: "Docker Engine - Community", OS: "linux", Architecture: "amd64", Minimum: "1.44", Maximum: "1.56", Negotiated: "1.56", SDKMinimum: "1.44", SDKMaximum: "1.56"}, InfoValue: rp.Info{ID: b.EngineID, OS: "linux", Architecture: "amd64", OperatingSystem: "Linux"}}
	server := &http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r, b)
	})}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	return Engine{Readiness: pin, Selection: b.Endpoint}, b, pin
}
func TestEngineContracts(t *testing.T) {
	id := strings.Repeat("c", 64)
	t.Run("SDK", func(t *testing.T) {
		st.EngineContract(t, func() (sp.Engine, sp.Binding, string) { engine, b, _ := sdkFixture(t); return engine, b, id })
	})
	t.Run("memory", func(t *testing.T) {
		st.EngineContract(t, func() (sp.Engine, sp.Binding, string) {
			b, _, engine := st.Fixture()
			r := b.Intent(strings.Repeat("1", 64))
			engine.Resources[id] = sp.Observation{ID: id, Name: r.Name, ImageID: r.ImageID, Token: r.NameToken(), Project: r.Project, Fingerprint: r.Fingerprint, StatePresent: true, Status: "created"}
			return engine, b, id
		})
	})
}

func TestOpenRetainsPinUntilConnectionClose(t *testing.T) {
	engine, b, pin := sdkFixture(t)
	conn, failure := engine.Open(context.Background(), b)
	if failure != "" || conn == nil {
		t.Fatalf("open = %v, %s", conn, failure)
	}
	t.Cleanup(conn.Close)
	if pin.Closed {
		t.Fatal("successful open released the pinned engine identity")
	}
	if failure = conn.Check(context.Background()); failure != "" {
		t.Fatal("returned connection cannot verify its engine", failure)
	}
	conn.Close()
	if !pin.Closed {
		t.Fatal("connection close retained the engine pin")
	}
}

func TestOpenReleasesPinWhenEngineSetupFails(t *testing.T) {
	for _, tc := range []struct {
		fault     string
		want      sp.Outcome
		infoReads int
	}{
		{"healthy", "", 1},
		{"version unavailable", sp.Incomplete, 0},
		{"info unavailable", sp.Incomplete, 1},
		{"invalid client endpoint", sp.Incomplete, 1},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			b, _, _ := st.Fixture()
			pin := rf.HealthySession()
			pin.Address = b.Endpoint
			pin.InfoData.ID = b.EngineID
			switch tc.fault {
			case "version unavailable":
				pin.VersionFailure = rp.EngineInspect
			case "info unavailable":
				pin.InfoFailure = rp.EngineInspect
			case "invalid client endpoint":
				// Keep the binding and pin equal so this reaches SDK client
				// construction, which must reject a Unix endpoint with no path.
				b.Endpoint, pin.Address = "unix://", "unix://"
			}
			ready := &rf.Engine{Session: pin}
			engine := Engine{Readiness: ready, Selection: b.Endpoint}
			conn, failure := engine.Open(context.Background(), b)
			if conn != nil {
				t.Cleanup(conn.Close)
			}
			if failure != tc.want || (conn == nil) != (tc.want != "") {
				t.Fatalf("open = %v, %s; want %s", conn, failure, tc.want)
			}
			if ready.Opens != 1 || ready.Selection != b.Endpoint || ready.Root != b.Checkout.Root || ready.Budget <= 0 || ready.Budget > 10*time.Second {
				t.Fatal("engine setup lost its selected endpoint or bounded acquisition")
			}
			if pin.InfoReads != tc.infoReads {
				t.Fatalf("engine info reads = %d, want %d", pin.InfoReads, tc.infoReads)
			}
			if pin.Closed != (tc.want != "") {
				t.Fatal("engine setup released a successful pin or retained a failed pin")
			}
			if conn != nil {
				conn.Close()
				if !pin.Closed {
					t.Fatal("connection close retained the pin")
				}
			}
		})
	}
}

func TestDialRefusesReplacedSocket(t *testing.T) {
	engine, b, pin := sdkFixture(t)
	conn, failure := engine.Open(context.Background(), b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer conn.Close()
	if failure = conn.Check(context.Background()); failure != "" {
		t.Fatal("healthy socket control failed", failure)
	}
	// A socket can change after a method's first check but before transport dial.
	// Exercise that last guard directly, without substituting the SDK transport.
	pin.Current = false
	c := conn.(*connection)
	socket, err := c.transport.DialContext(context.Background(), "tcp", "ignored")
	if socket != nil {
		_ = socket.Close()
		t.Fatal("transport dialed a replaced socket")
	}
	if err == nil || err.Error() != "engine socket changed" {
		t.Fatalf("dial did not refuse the changed identity: %v", err)
	}
}

func TestCheckRequiresCurrentDaemonEvidence(t *testing.T) {
	for _, tc := range []struct {
		condition string
		want      sp.Outcome
	}{
		{"healthy", ""},
		{"socket replaced after reply", sp.Refused},
		{"unavailable", sp.Incomplete},
		{"malformed response", sp.Incomplete},
		{"different daemon", sp.Refused},
		{"missing daemon ID", sp.Refused},
		{"redirect", sp.Incomplete},
	} {
		t.Run(tc.condition, func(t *testing.T) {
			var requests atomic.Int32
			engine, b, pin := sdkHandlerFixture(t, func(w http.ResponseWriter, r *http.Request, b sp.Binding) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/v1.56/info" {
					t.Errorf("unexpected engine request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				id := b.EngineID
				switch tc.condition {
				case "unavailable":
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				case "malformed response":
					_, _ = w.Write([]byte(`{"ID":`))
					return
				case "different daemon":
					id = "foreign"
				case "missing daemon ID":
					id = ""
				case "redirect":
					http.Redirect(w, r, "/redirect-target", http.StatusFound)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"ID": id})
			})
			conn, failure := engine.Open(context.Background(), b)
			if failure != "" {
				t.Fatal("engine setup failed before revalidation", failure)
			}
			defer conn.Close()
			if tc.condition == "socket replaced after reply" {
				replaceSocketOnReply(t, conn, pin, b.Endpoint, "")
			}
			if got := conn.Check(context.Background()); got != tc.want {
				t.Fatalf("check = %s, want %s", got, tc.want)
			}
			if got := requests.Load(); got != 1 {
				t.Fatalf("check sent %d requests; want one info request without redirect or retry", got)
			}
		})
	}
}

func TestInspectRequiresCompleteContainerIdentity(t *testing.T) {
	for _, missing := range []string{"none", "Config", "Id", "Name", "Image", "unavailable", "malformed response", "socket replaced after reply"} {
		t.Run(missing, func(t *testing.T) {
			id, token := strings.Repeat("c", 64), strings.Repeat("1", 64)
			var requests atomic.Int32
			engine, b, pin := sdkHandlerFixture(t, func(w http.ResponseWriter, r *http.Request, b sp.Binding) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/v1.56/containers/"+id+"/json" {
					t.Errorf("unexpected engine request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if missing == "unavailable" {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				if missing == "malformed response" {
					_, _ = w.Write([]byte(`{"Id":`))
					return
				}
				record := b.Intent(token)
				body := map[string]any{
					"Id": id, "Name": "/" + record.Name, "Image": b.ImageID,
					"Config": map[string]any{"Labels": map[string]string{
						"io.itos-container.intent": token, "io.itos-container.project": record.Project,
						"io.itos-container.fingerprint": record.Fingerprint,
					}},
					"State": map[string]any{"Status": "created", "Running": false, "Pid": 0, "StartedAt": ""},
				}
				delete(body, missing)
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(body)
			})
			conn, failure := engine.Open(context.Background(), b)
			if failure != "" {
				t.Fatal(failure)
			}
			defer conn.Close()
			if missing == "socket replaced after reply" {
				replaceSocketOnReply(t, conn, pin, b.Endpoint, "")
			}
			observed, status := conn.Inspect(context.Background(), id)
			if missing == "none" {
				want := sp.Observation{ID: id, Name: b.Intent(token).Name, ImageID: b.ImageID, Token: token,
					Project: b.Frozen.Project, Fingerprint: b.Frozen.Fingerprint, StatePresent: true, Status: "created"}
				if status != sp.Observed || observed != want {
					t.Fatalf("complete inspection = %+v, %v; want %+v", observed, status, want)
				}
			} else {
				want := sp.Unavailable
				if missing == "socket replaced after reply" {
					want = sp.Changed
				}
				if status != want || observed != (sp.Observation{}) {
					t.Fatalf("%s returned usable identity: %+v, %v", missing, observed, status)
				}
			}
			if got := requests.Load(); got != 1 {
				t.Fatalf("inspection sent %d requests, want one lookup by full ID", got)
			}
		})
	}
}

func TestCallsRetainOriginalDeadlineAndEarlierCallerDeadline(t *testing.T) {
	engine, b, _ := sdkFixture(t)
	deadline := time.Now().Add(5 * time.Second)
	original, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	conn, failure := engine.Open(original, b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer conn.Close()
	c := conn.(*connection)
	for _, earlier := range []bool{false, true} {
		caller, cancelCaller := context.WithCancel(context.Background())
		want := deadline
		if earlier {
			cancelCaller()
			want = deadline.Add(-time.Second)
			caller, cancelCaller = context.WithDeadline(context.Background(), want)
		}
		call, end := c.call(caller)
		if got, ok := call.Deadline(); !ok || !got.Equal(want) {
			t.Fatalf("call deadline = %v, want %v", got, want)
		}
		end()
		if call.Err() != context.Canceled || caller.Err() != nil || original.Err() != nil {
			t.Fatal("ending a call failed to release it or canceled its parent")
		}
		cancelCaller()
	}
	// A fresh caller still cannot extend the original operation's budget.
	if failure = conn.Check(context.Background()); failure != "" {
		t.Fatal("bounded connection no longer usable", failure)
	}
}

// The fixture changes its pinned identity once the reply is received,
// on the caller's goroutine, before any subsequent request can be dispatched.
type replacedSocketTransport struct {
	base http.RoundTripper
	pin  *st.Readiness
	path string
}

func (r replacedSocketTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := r.base.RoundTrip(request)
	if r.path == "" || request.URL.Path == r.path {
		r.pin.Current = false
	}
	return response, err
}

func replaceSocketOnReply(t *testing.T, conn sp.Connection, pin *st.Readiness, endpoint, path string) {
	t.Helper()
	c := conn.(*connection)
	_ = c.api.Close()
	api, err := client.New(client.WithHost(endpoint), client.WithAPIVersion("1.56"),
		client.WithHTTPClient(&http.Client{Transport: replacedSocketTransport{base: c.transport, pin: pin, path: path}}))
	if err != nil {
		t.Fatal(err)
	}
	c.api = api
}

func TestSocketAndDeadlineRefusals(t *testing.T) {
	engine, b, pin := sdkFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, f := engine.Open(ctx, b); f != sp.Incomplete {
		t.Fatal(f)
	}
	pin.Failure = rp.EngineRemote
	if _, f := engine.Open(context.Background(), b); f != sp.Refused {
		t.Fatal(f)
	}
	pin.Failure = rp.EngineUnavailable
	if _, f := engine.Open(context.Background(), b); f != sp.Incomplete {
		t.Fatal(f)
	}
	pin.Failure = rp.None
	wrong := b
	wrong.Endpoint = "unix:///wrong"
	if _, f := engine.Open(context.Background(), wrong); f != sp.Refused {
		t.Fatal(f)
	}
	pin.InfoValue.ID = "foreign"
	if _, f := engine.Open(context.Background(), b); f != sp.Refused {
		t.Fatal(f)
	}
	pin.InfoValue.ID = b.EngineID
	pin.VersionValue.Product = "Podman"
	productConnection, f := engine.Open(context.Background(), b)
	if f != "" {
		t.Fatal(f)
	}
	productConnection.Close()
	pin.VersionValue.Product = "Docker Engine - Community"
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c, f := engine.Open(ctx, b)
	if f != "" {
		t.Fatal(f)
	}
	defer c.Close()
	if pin.Budget <= 0 || pin.Budget > time.Second {
		t.Fatal("caller budget reset", pin.Budget)
	}
	pin.Current = false
	if c.Check(ctx) != sp.Refused {
		t.Fatal("socket substitution accepted")
	}
	if _, status := c.Inspect(ctx, strings.Repeat("c", 64)); status != sp.Changed {
		t.Fatal(status)
	}
	c.Remove(ctx, strings.Repeat("c", 64))
}

func TestForegroundDistinguishesMissingEnvironmentFromTransportAndOwnership(t *testing.T) {
	for _, tc := range []struct {
		failure rp.Failure
		want    sp.Outcome
	}{
		{rp.EngineUnavailable, sp.EnvironmentMissing},
		{rp.EngineInspect, sp.Incomplete},
		{rp.EngineTimeout, sp.Incomplete},
		{rp.EngineChanged, sp.Refused},
		{rp.EngineRemote, sp.Refused},
		{rp.EngineSelection, sp.Refused},
		{rp.EngineUntrusted, sp.Refused},
	} {
		t.Run(string(tc.failure), func(t *testing.T) {
			readiness := &rf.Engine{Failure: tc.failure}
			engine := Engine{Readiness: readiness, Selection: "unix:///fixture-engine.sock"}
			binding := sp.Binding{Endpoint: engine.Selection}
			connection, failure := engine.OpenRun(context.Background(), binding)
			if connection != nil || failure != tc.want || readiness.Opens != 1 || readiness.Selection != engine.Selection {
				t.Fatalf("foreground opened a fallback or lost the cause: %v, %s, %+v", connection, failure, readiness)
			}
			// The distinct unstarted-only contract must not change with foreground reporting.
			want := tc.want
			if tc.failure == rp.EngineUnavailable {
				want = sp.Incomplete
			}
			if c, f := engine.Open(context.Background(), binding); c != nil || f != want {
				t.Fatalf("unstarted-only failure contract changed: %v, %s", c, f)
			}
		})
	}
}
