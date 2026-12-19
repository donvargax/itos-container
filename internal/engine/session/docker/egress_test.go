package docker

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptrace"
	"net/url"
	"strings"
	"testing"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func egressFixture(t *testing.T) (Engine, sp.Binding, *seededAPI, sp.Record, *st.Readiness) {
	t.Helper()
	e, b, a, pin := seededFixture(t)
	b = st.EgressBinding(b)
	r := st.EgressRecords(b)[8]
	a.seedEgress(r, b)
	a.exit, a.logs = 137, append(logFrame(2, st.ProxyStderr), logFrame(1, st.ProxyStdout)...)
	return e, b, a, r, pin
}

func TestSDKEgressContract(t *testing.T) {
	st.EgressConnectionContract(t, func() (sp.RunEngine, sp.Binding, sp.Record) {
		e, b, _, r, _ := egressFixture(t)
		return e, b, r
	})
}

func TestInspectNetworkCarriesEndpointAndFlags(t *testing.T) {
	e, b, a, r, pin := egressFixture(t)
	c, f := e.OpenRun(t.Context(), b)
	if f != "" {
		t.Fatal(f)
	}
	defer c.Close()
	id := r.Egress.Internal.ID
	v := a.networks[id]
	v["Containers"] = map[string]any{r.Egress.Proxy.ID: map[string]string{}}
	o, status := c.InspectNetwork(t.Context(), id)
	if status != sp.Observed || o.Endpoints != 1 || o.ContainerID != r.Egress.Proxy.ID || !o.ExactLabels {
		t.Error("endpoint identity lost", o, status)
	}
	v["ConfigOnly"], v["Ingress"], v["Attachable"], v["EnableIPv6"] = true, true, true, true
	v["ConfigFrom"] = map[string]string{"Network": "other"}
	v["Labels"].(map[string]string)["extra"] = "extra"
	o, status = c.InspectNetwork(t.Context(), id)
	if status != sp.Observed || !o.ConfigOnly || !o.Ingress || !o.Attachable || !o.IPv6 || !o.FromConfig || o.ExactLabels {
		t.Error("network flags lost", o, status)
	}
	ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{GotFirstResponseByte: func() { pin.Current = false }})
	if _, status := c.InspectNetwork(ctx, id); status != sp.Changed {
		t.Error("socket change after inspection lost", status)
	}
	pin.Current = true
	name := v["Name"]
	delete(v, "Name")
	if _, status := c.InspectNetwork(t.Context(), id); status != sp.Unavailable {
		t.Error("missing identity accepted", status)
	}
	v["Name"], pin.Current = name, false
	if _, status := c.InspectNetwork(t.Context(), id); status != sp.Changed {
		t.Error("changed socket accepted", status)
	}
	c.RemoveNetwork(t.Context(), id)
	if len(a.networks) != 2 {
		t.Error("changed socket removed a network")
	}
}

type failedLogWriter struct{}

func (failedLogWriter) Write([]byte) (int, error) { return 0, errors.New("failed sink") }

func TestCopyProxyLogCopiesStdoutOnly(t *testing.T) {
	e, b, a, r, pin := egressFixture(t)
	c, f := e.OpenRun(t.Context(), b)
	if f != "" {
		t.Fatal(f)
	}
	defer c.Close()
	id := r.Egress.Proxy.ID
	a.logs = append(append(logFrame(1, "first\n"), logFrame(2, "not JSON\n")...), logFrame(1, "last\n")...)
	var out bytes.Buffer
	if f = c.CopyProxyLog(t.Context(), id, &out); f != "" || out.String() != "first\nlast\n" {
		t.Errorf("stdout copy = %q %s", out.String(), f)
	}
	if len(a.logQueries) != 1 {
		t.Fatal("want one log call", a.logQueries)
	}
	q, _ := url.ParseQuery(a.logQueries[0])
	if q.Get("stdout") != "1" || q.Get("stderr") == "1" || q.Get("follow") == "1" || q.Get("timestamps") == "1" || q.Get("details") == "1" {
		t.Error("unsafe copy query", q)
	}
	if f = c.CopyProxyLog(t.Context(), id, failedLogWriter{}); f != sp.ExecutionFailed {
		t.Error("write failure lost", f)
	}
	a.logs = logFrame(3, "daemon read failure")
	if f = c.CopyProxyLog(t.Context(), id, &out); f != sp.ExecutionFailed {
		t.Error("system error lost", f)
	}
	changed := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{GotFirstResponseByte: func() { pin.Current = false }})
	if f = c.CopyProxyLog(changed, id, &out); f != sp.Refused {
		t.Error("socket replacement hidden", f)
	}
	if f = c.CopyProxyLog(context.WithoutCancel(t.Context()), strings.Repeat("9", 64), &out); f != sp.Refused {
		t.Error("changed socket accepted", f)
	}
}
