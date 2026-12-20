package docker

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestRunOperationsRefuseReplacedEngineSocket(t *testing.T) {
	e, b, pin := sdkHandlerFixture(t, func(_ http.ResponseWriter, r *http.Request, _ sp.Binding) {
		t.Error("contacted a replaced engine socket", r.Method, r.URL.Path)
	})
	ctx := context.Background()
	c, failure := e.OpenRun(ctx, b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer c.Close()
	pin.Current = false
	id := strings.Repeat("c", 64)
	if failure := c.Signal(ctx, id, "SIGTERM"); failure != sp.Refused {
		t.Fatal(failure)
	}
	if exit, failure := c.Wait(ctx, id); exit != 0 || failure != sp.Refused {
		t.Fatal(exit, failure)
	}
	c.RemoveRun(ctx, id)
}

func TestRunWaitRequiresAValidObservedExit(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		wantExit   int
		want       sp.Outcome
	}{
		{"success", `{"StatusCode":0}`, 200, 0, ""},
		{"nonzero", `{"StatusCode":75}`, 200, 75, ""},
		{"largest exit", `{"StatusCode":255}`, 200, 255, ""},
		{"negative exit", `{"StatusCode":-1}`, 200, 0, sp.ExecutionFailed},
		{"invalid exit", `{"StatusCode":256}`, 200, 0, sp.ExecutionFailed},
		{"daemon error", `{"StatusCode":0,"Error":{"Message":"synthetic daemon failure"}}`, 200, 0, sp.ExecutionFailed},
		{"transport error", `{"message":"synthetic response"}`, 503, 0, sp.EngineLost},
		{"malformed", `{"StatusCode":`, 200, 0, sp.EngineLost},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, b, _ := sdkHandlerFixture(t, func(w http.ResponseWriter, r *http.Request, _ sp.Binding) {
				if !strings.HasSuffix(r.URL.Path, "/wait") || r.Method != http.MethodPost || r.URL.Query().Get("condition") != "not-running" {
					t.Error("unexpected wait request", r.Method, r.URL)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			c, failure := e.OpenRun(ctx, b)
			if failure != "" {
				t.Fatal(failure)
			}
			defer c.Close()
			exit, failure := c.Wait(ctx, strings.Repeat("c", 64))
			if exit != tc.wantExit || failure != tc.want {
				t.Fatal(exit, failure)
			}
		})
	}
}

func TestRunWaitOutlivesStartupContext(t *testing.T) {
	requested := make(chan struct{})
	release := make(chan struct{})
	e, b, _ := sdkHandlerFixture(t, func(w http.ResponseWriter, _ *http.Request, _ sp.Binding) {
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		close(requested)
		<-release
		_, _ = w.Write([]byte(`{"StatusCode":7}`))
	})
	startup, cancelStartup := context.WithCancel(context.Background())
	defer cancelStartup()
	c, failure := e.OpenRun(startup, b)
	if failure != "" {
		t.Fatal(failure)
	}
	defer c.Close()
	cancelStartup()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		select {
		case <-requested:
		case <-ctx.Done():
		}
		close(release)
	}()
	if exit, failure := c.Wait(ctx, strings.Repeat("c", 64)); exit != 7 || failure != "" {
		t.Fatal("workload wait inherited the canceled startup context", exit, failure)
	}
}
