package features

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type recoveryRegistration struct {
	record sessionRecord
	path   string
	intent sessionRecord
	syncs  []recoverySync
	token  string
}

func (w *world) recoveryLocalDiscoverLocked() {
	root := filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container", "sessions", w.recoveryIndexKey())
	dirs, _ := os.ReadDir(root)
	for _, dir := range dirs {
		data, err := os.ReadFile(filepath.Join(root, dir.Name(), "record.json"))
		if err != nil {
			continue
		}
		var r map[string]any
		if json.Unmarshal(data, &r) != nil {
			continue
		}
		ref, _ := r["intent"].(string)
		if strings.HasSuffix(ref, "/"+w.session.token+".json") || w.session.seedID == "" {
			w.recoveryLocal.id = dir.Name()
			w.session.reference = ref
			w.session.token = strings.TrimSuffix(filepath.Base(ref), ".json")
			w.recovery.id = dir.Name()
			w.recovery.worker = w.session.seedID
			return
		}
	}
}
func (w *world) recoveryNoMarkers(text string) error {
	for _, marker := range w.recoveryLocal.markers {
		if strings.Contains(text, marker) {
			return fmt.Errorf("recovery disclosed synthetic workload or engine text")
		}
	}
	return nil
}

func (a *sessionAPI) recoveryCreate(r *http.Request, q sessionRequest, index int) {
	w, l := a.w, a.w.recoveryLocal
	id := approvalHash(map[string]any{"fixture-created": w.session.token})
	w.session.seedID = id
	config := approvalClone(q.Body)
	host := config["HostConfig"]
	delete(config, "HostConfig")
	c := map[string]any{"Id": id, "Name": "/" + r.URL.Query().Get("name"), "Image": config["Image"], "Config": config, "HostConfig": host, "State": map[string]any{"Status": "created", "Running": false, "Pid": 0, "StartedAt": "0001-01-01T00:00:00Z"}, "NetworkSettings": map[string]any{"Networks": map[string]any{"none": map[string]any{}}}, "Mounts": []any{map[string]any{"Type": "bind", "Source": w.doctor.checkout, "Destination": "/workspace", "RW": true, "Propagation": "rprivate"}}}
	c["Mounts"] = localAnchorMount(object(host))
	a.local[id], a.observed[id] = c, approvalClone(c)
	a.created = append(a.created, id)
	w.recoveryLocalDiscoverLocked()
	e := recoveryRegistration{path: w.recoveryRecordPath(), token: w.session.token, intent: q.Record}
	e.record, _ = sessionReadRecord(e.path)
	for _, p := range w.recovery.processes {
		events, _ := recoveryReadSyncs(p.journal)
		e.syncs = append(e.syncs, events...)
	}
	l.registrations = append(l.registrations, e)
	a.requests[index].Record = q.Record
}
func (a *sessionAPI) recoveryExit(c map[string]any) {
	l := a.w.recoveryLocal
	c["State"] = map[string]any{"Status": "exited", "Running": false, "Pid": 0, "StartedAt": "2026-01-01T00:00:00Z"}
	if l.workerExit != nil {
		select {
		case <-l.workerExit:
		default:
			close(l.workerExit)
		}
	}
	if a.attached != nil {
		if len(l.markers) > 0 {
			data := []byte("slice-11-stream-marker\n")
			frame := make([]byte, 8)
			frame[0] = 1
			binary.BigEndian.PutUint32(frame[4:], uint32(len(data)))
			_, _ = a.attached.Write(append(frame, data...))
		}
		_ = a.attached.Close()
		a.attached = nil
	}
}
func recoverySynced(record sessionRecord, path string, events []recoverySync) bool {
	file := false
	for _, event := range events {
		if !event.Directory && event.Inode == record.Inode && event.Data == record.Bytes {
			file = true
		}
		if file && event.Directory && event.Path == filepath.Dir(path) && event.Files[filepath.Base(path)] == record.Inode {
			return true
		}
	}
	return false
}
