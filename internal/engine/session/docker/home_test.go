package docker

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

// Hiding the optional catalog capability must fail closed, not pass an empty
// root to the ordinary checkout-aware opener.
type checkoutOnlyReadiness struct{ rp.Engine }

type catalogOnlyReadiness struct {
	*st.Readiness
	t *testing.T
}

func (r catalogOnlyReadiness) Open(string, string, time.Duration) (rp.Session, rp.Failure) {
	r.t.Fatal("catalog attempted checkout-aware open")
	return nil, rp.EngineSelection
}

func TestHomeCatalogRequiresExplicitOpeningCapability(t *testing.T) {
	engine, b, pin := sdkFixture(t)
	b.Checkout = rp.CheckoutIdentity{}
	engine.Readiness = checkoutOnlyReadiness{pin}
	if c, f := engine.OpenRun(t.Context(), b); c != nil || f != sp.Refused {
		t.Fatal("catalog accepted an engine without the capability", c, f)
	}
	engine.Readiness = catalogOnlyReadiness{pin, t}
	c, f := engine.OpenRun(t.Context(), b)
	if f != "" || c == nil {
		t.Fatal("explicit catalog opener failed", f)
	}
	c.Close()
}

func homeAdapterConnection(t *testing.T, handler http.HandlerFunc) (*runConnection, *st.Readiness) {
	t.Helper()
	e, b, pin := sdkHandlerFixture(t, func(w http.ResponseWriter, r *http.Request, _ sp.Binding) { handler(w, r) })
	c, failure := e.OpenRun(t.Context(), b)
	if failure != "" {
		t.Fatal(failure)
	}
	t.Cleanup(c.Close)
	return c.(*runConnection), pin
}

func TestHomeInspectionPreservesEvidenceAndClassifiesErrors(t *testing.T) {
	for _, status := range []int{200, 404, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			c, _ := homeAdapterConnection(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/volumes/retained") {
					t.Error("unexpected inspection", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_ = json.NewEncoder(w).Encode(map[string]any{"Name": "retained", "CreatedAt": "original", "Driver": "local", "Scope": "local", "Labels": map[string]string{"io.itos-container.kind": "harness-home", "io.itos-container.scope": "checkout", "io.itos-container.token": "token"}})
			})
			got, inspection := c.InspectHome(t.Context(), "retained")
			want := sp.HomeObservation{Name: "retained", Created: "original", Driver: "local", Scope: "local", Token: "token", Key: "checkout", EmptyOptions: true, ExactLabels: true}
			if status == 200 {
				if got != want || inspection != sp.Observed {
					t.Fatal(got, inspection)
				}
			} else {
				state := sp.Unavailable
				if status == 404 {
					state = sp.NotFound
				}
				if got != (sp.HomeObservation{}) || inspection != state {
					t.Fatal(got, inspection)
				}
			}
		})
	}
}

func TestHomeLostPinDoesNotReachEngine(t *testing.T) {
	var calls atomic.Int32
	c, pin := homeAdapterConnection(t, func(w http.ResponseWriter, _ *http.Request) { calls.Add(1); w.WriteHeader(500) })
	pin.Current = false
	if _, got := c.InspectHome(t.Context(), "owned"); got != sp.Changed {
		t.Fatal(got)
	}
	if got := c.RemoveHome(t.Context(), "owned"); got != sp.Refused {
		t.Fatal(got)
	}
	if calls.Load() != 0 {
		t.Fatal("refused request reached engine", calls.Load())
	}
}

func TestHomeRemovalRechecksPinAfterReply(t *testing.T) {
	c, pin := homeAdapterConnection(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Query().Get("force") == "1" {
			t.Error("unsafe removal", r.Method, r.URL.String())
		}
		w.WriteHeader(204)
	})
	replaceSocketOnReply(t, c.connection, pin, c.binding.Endpoint, "")
	if got := c.RemoveHome(t.Context(), "owned"); got != sp.Refused {
		t.Fatal("removal accepted changed engine identity", got)
	}
}

func TestHomeRemovalRequiresAcknowledgementAndUnchangedPin(t *testing.T) {
	for _, reply := range []string{"success", "unavailable", "changed engine"} {
		t.Run(reply, func(t *testing.T) {
			c, pin := homeAdapterConnection(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "DELETE" || !strings.HasSuffix(r.URL.Path, "/volumes/owned") || r.URL.Query().Get("force") == "1" {
					t.Error("unsafe home removal", r.Method, r.URL.String())
				}
				if reply == "unavailable" {
					w.WriteHeader(503)
					return
				}
				w.WriteHeader(200)
			})
			want := sp.Outcome("")
			switch reply {
			case "unavailable":
				want = sp.Incomplete
			case "changed engine":
				replaceSocketOnReply(t, c.connection, pin, c.binding.Endpoint, "")
				want = sp.Refused
			}
			if got := c.RemoveHome(t.Context(), "owned"); got != want {
				t.Fatalf("removal acknowledgement = %s, want %s", got, want)
			}
		})
	}
}
