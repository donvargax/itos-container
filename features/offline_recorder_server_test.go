package features

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (w *world) startOfflineAPI() error {
	dir, err := os.MkdirTemp(w.fixtureSocketRoot(), "slice-10-api-")
	if err != nil {
		return err
	}
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "engine.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	a := &offlineAPI{w: w, absent: map[string]bool{}, connections: map[net.Conn]bool{}, identities: map[string]map[string]any{}}
	a.serveDone = make(chan error, 1)
	a.stopped = make(chan struct{})
	a.server = &http.Server{ConnContext: func(ctx context.Context, c net.Conn) context.Context {
		return context.WithValue(ctx, runPeerKey{}, runPeerPID(c))
	}, Handler: http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
		a.mu.Lock()
		if a.stopping {
			a.mu.Unlock()
			return
		}
		a.handlers.Add(1)
		a.mu.Unlock()
		defer a.handlers.Done()
		a.serve(out, request)
	}), ReadHeaderTimeout: time.Second, ConnState: func(c net.Conn, state http.ConnState) {
		a.mu.Lock()
		defer a.mu.Unlock()
		switch state {
		case http.StateHijacked:
			a.connections[c] = true
		case http.StateClosed:
			delete(a.connections, c)
		}
	}}
	w.offline.api = a
	w.doctor.env["DOCKER_HOST"] = "unix://" + path
	go func() { a.serveDone <- a.server.Serve(listener) }()
	return nil
}
