package features

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (a *offlineAPI) anchorsBefore(out http.ResponseWriter, r *http.Request, q offlineRequest, index int) bool {
	a.mu.Lock()
	s := a.w.anchors
	if s == nil || q.Method != "DELETE" || !strings.HasPrefix(q.Path, "/volumes/") {
		a.mu.Unlock()
		return false
	}
	fail, hold := s.failDelete, s.mode == "pair" && !s.held
	if hold {
		s.held = true
		close(s.ready)
	}
	if fail {
		a.requests[index].Status = http.StatusServiceUnavailable
	}
	a.mu.Unlock()
	if fail {
		http.Error(out, "slice-17 volume release fault", http.StatusServiceUnavailable)
		return true
	}
	if hold {
		select {
		case <-s.release:
		case <-r.Context().Done():
			// The product abandoned the call, normally at its call budget: the
			// park outlived what the fixture may hold inside one product call.
			a.mu.Lock()
			s.parkLost = true
			a.mu.Unlock()
			return true
		}
	}
	return false
}

// Hold only an actual successful native reply, after the recorder has saved the
// independently inspected full ID. Recovery gets ordinary forwarded responses.
func (a *offlineAPI) anchorsResponse(r *http.Request, q offlineRequest, status int) {
	a.mu.Lock()
	s := a.w.anchors
	hold := s != nil && !s.held && status >= 200 && status < 300 && anchorRecoveryOperation(q, s.mode)
	if hold {
		s.held = true
		close(s.ready)
	}
	a.mu.Unlock()
	if hold {
		select {
		case <-s.release:
		case <-r.Context().Done():
		}
	}
}

func (w *world) anchorsDeleteFixtureVolume(v *anchorVolume) error {
	if _, err := w.offline.api.anchorInspect(v); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, "DELETE", "http://engine/volumes/"+url.PathEscape(v.name), nil)
	if err != nil {
		return err
	}
	response, err := w.doctor.real.client.Do(request)
	if err != nil {
		return err
	}
	_ = response.Body.Close()
	if response.StatusCode != 204 {
		return fmt.Errorf("fixture volume removal HTTP %d", response.StatusCode)
	}
	return w.doctor.real.read("/volumes/"+url.PathEscape(v.name), nil, 404)
}

func (w *world) closeAnchorsForeign() error {
	if w.anchors == nil || w.anchors.foreign == nil {
		return nil
	}
	return w.anchorsDeleteFixtureVolume(w.anchors.foreign)
}
