package features

// A recording forwarder in front of the host's engine: ID-HARDLINK-09 runs the real devcontainer CLI,
// so the old path's recorder (which refuses what the CLI calls) cannot stand in front of the engine.
// Every request the product or the CLI makes passes through here to the real engine, upgrades included,
// and is journaled, so "the refusal reached no engine call" is observed on real traffic.

import (
	"context"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type engineForwarder struct {
	mu       sync.Mutex
	requests []offlineRequest
	server   *http.Server
	path     string
}

func (w *world) startEngineForwarder(engineSocket string) (*engineForwarder, error) {
	dir, err := os.MkdirTemp(w.fixtureSocketRoot(), "slice-98-fwd-")
	if err != nil {
		return nil, err
	}
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(dir) })
	f := &engineForwarder{path: filepath.Join(dir, "engine.sock")}
	listener, err := net.Listen("unix", f.path)
	if err != nil {
		return nil, err
	}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.Out.URL.Scheme, r.Out.URL.Host = "http", "engine"
		},
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", engineSocket)
		}},
		FlushInterval: -1,
	}
	f.server = &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(out http.ResponseWriter, in *http.Request) {
		f.mu.Lock()
		f.requests = append(f.requests, offlineRequest{Method: in.Method, Path: doctorRequestPath(in.URL.Path), Query: in.URL.RawQuery, At: time.Now()})
		f.mu.Unlock()
		proxy.ServeHTTP(out, in)
	})}
	go func() { _ = f.server.Serve(listener) }()
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = f.server.Close() })
	return f, nil
}

func (f *engineForwarder) journal() []offlineRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]offlineRequest(nil), f.requests...)
}

// endpoint is what DOCKER_HOST names.
func (f *engineForwarder) endpoint() string { return (&url.URL{Scheme: "unix", Path: f.path}).String() }
