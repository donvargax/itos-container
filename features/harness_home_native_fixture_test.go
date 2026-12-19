package features

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"time"
)

type homeNativeRun struct {
	exit        int
	out, errout []byte
	err         error
}

type homeNative struct {
	workers, volumes, anchors map[string]map[string]any
	second                    *world
	processes                 []*homeNativeProcess
}

func homeNativeSameVolume(a, b map[string]any) bool {
	if a == nil || b == nil {
		return false
	}
	for _, field := range []string{"Name", "Driver", "Scope", "CreatedAt", "Options", "Labels"} {
		if !reflect.DeepEqual(a[field], b[field]) {
			return false
		}
	}
	return true
}

func (w *world) closeHomeNative() error {
	if w.home == nil || w.home.native == nil || w.doctor == nil || w.doctor.real == nil {
		return nil
	}
	if err := doctorRealGuard(); err != nil {
		return err
	}
	// Only independently observed full IDs/tuples are eligible for harness
	// teardown. Assertions run first; this contributes no product cleanup proof.
	var result error
	for _, process := range w.home.native.processes {
		process.cancel()
		process.finish()
	}
	if child := w.home.native.second; child != nil {
		result = errors.Join(result, child.closeHomeNative(), child.closeSession())
		child.closeDoctor()
	}
	for id, prior := range w.home.native.workers {
		var current map[string]any
		if err := w.doctor.real.read("/containers/"+id+"/json", &current, 200); err != nil {
			if absent := w.doctor.real.read("/containers/"+id+"/json", nil, 404); absent != nil {
				result = errors.Join(result, err)
			}
			continue
		}
		if current["Id"] != id || !reflect.DeepEqual(object(current["Config"])["Labels"], object(prior["Config"])["Labels"]) {
			result = errors.Join(result, errors.New("harness refuses substituted home worker"))
			continue
		}
		result = errors.Join(result, w.homeNativeRemove("/containers/"+id+"?force=true"))
	}
	for name, prior := range w.home.native.volumes {
		var current map[string]any
		if err := w.doctor.real.read("/volumes/"+name, &current, 200); err != nil {
			if absent := w.doctor.real.read("/volumes/"+name, nil, 404); absent != nil {
				result = errors.Join(result, err)
			}
			continue
		}
		if !homeNativeSameVolume(prior, current) {
			result = errors.Join(result, errors.New("harness refuses substituted home volume"))
			continue
		}
		result = errors.Join(result, w.homeNativeRemove("/volumes/"+name))
	}
	for name, prior := range w.home.native.anchors {
		var current map[string]any
		if err := w.doctor.real.read("/volumes/"+name, &current, 200); err != nil {
			if absent := w.doctor.real.read("/volumes/"+name, nil, 404); absent != nil {
				result = errors.Join(result, err)
			}
			continue
		}
		if !homeNativeSameVolume(prior, current) {
			result = errors.Join(result, errors.New("harness refuses substituted home checkout anchor"))
			continue
		}
		result = errors.Join(result, w.homeNativeRemove("/volumes/"+name))
	}
	return result
}

func (w *world) homeNativeRemove(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodDelete, "http://engine"+path, nil)
	if err != nil {
		return err
	}
	response, err := w.doctor.real.client.Do(r)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 65536))
	if response.StatusCode != 204 {
		return fmt.Errorf("home harness teardown returned HTTP %d", response.StatusCode)
	}
	return nil
}
