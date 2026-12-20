package features

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

func (w *world) offlineCompletedRegistryPaths() (map[string]bool, error) {
	root := filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container", "sessions", w.recoveryIndexKey())
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	if len(entries) != 1 || !entries[0].IsDir() || !offlineHex(entries[0].Name()) || entries[0].Name() == w.session.token {
		return nil, fmt.Errorf("native run did not retain exactly one independent public registration")
	}
	id := entries[0].Name()
	allowed, err := w.offlineRegistryObjects(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(root, id, "record.json"))
	if err != nil {
		return nil, err
	}
	want := map[string]any{"schema": 1, "id": id, "project": w.approval.project, "intent": w.session.reference,
		"state": "stopped", "workload_exit": 0, "last_problem": nil}
	if !completedDetector(string(data), want) {
		return nil, fmt.Errorf("native run lost its exact completed registration or original binding")
	}
	return allowed, nil
}

func (w *world) offlineRegistryObjects(id string) (map[string]bool, error) {
	allowed := map[string]bool{}
	root := filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container", "sessions")
	project := filepath.Join(root, w.recoveryIndexKey())
	dir := filepath.Join(project, id)
	tree, err := runTree(filepath.Dir(root))
	if err != nil {
		return nil, err
	}
	for _, path := range []string{root, project, dir, filepath.Join(dir, "record.json"), filepath.Join(dir, "controller.lock"), filepath.Join(dir, "operation.lock")} {
		e, ok := tree[path]
		if !ok || fmt.Sprint(e.Owner) != w.approval.uid {
			return nil, fmt.Errorf("registration lacks its owned protected object")
		}
		if path == root || path == project || path == dir {
			if !e.Mode.IsDir() || e.Mode.Perm() != 0700 {
				return nil, fmt.Errorf("unsafe registration directory")
			}
		} else if !e.Mode.IsRegular() || e.Mode.Perm() != 0600 || fmt.Sprint(e.Links) != "1" {
			return nil, fmt.Errorf("unsafe registration record or lock")
		}
		if strings.HasSuffix(path, ".lock") && e.Data != "" {
			return nil, fmt.Errorf("registration lock contains workload data")
		}
		allowed[path] = true
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(tree[filepath.Join(dir, "record.json")].Data), &record); err != nil {
		return nil, err
	}
	intent, ok := record["intent"].(string)
	if !ok {
		return nil, fmt.Errorf("registration has no original intent")
	}
	complete := record["state"] == "stopped" && record["last_problem"] == nil
	admission, err := w.admissionPaths(tree, id, intent, &complete)
	if err != nil {
		return nil, err
	}
	maps.Copy(allowed, admission)
	return allowed, nil
}
