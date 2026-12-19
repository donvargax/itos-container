package features

import (
	"os"
	"path/filepath"
	"strings"
)

func (f *overlapFixture) seedLegacy() error {
	w := f.worlds[f.firstName]
	r := &overlapRun{w: w, engine: f.engines[f.firstName], id: strings.Repeat("b", 64), token: strings.Repeat("a", 64), worker: strings.Repeat("c", 64)}
	f.first = r
	f.runs = append(f.runs, r)
	w.session.token = r.token
	w.session.reference = "intents/" + w.approval.project + "/" + r.token + ".json"
	r.intent = w.sessionRecordPath()
	r.record = filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container", "sessions", w.recoveryIndexKey(), r.id, "record.json")
	if err := writeManifestFixture(r.intent, approvalJSON(w.sessionExpectedRecord("owned", r.worker)), 0600); err != nil {
		return err
	}
	public := map[string]any{"schema": 1, "id": r.id, "project": w.approval.project, "intent": w.session.reference, "state": "running", "workload_exit": nil, "last_problem": nil}
	if err := writeManifestFixture(r.record, approvalJSON(public), 0600); err != nil {
		return err
	}
	for _, name := range []string{"controller.lock", "operation.lock"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(r.record), name), nil, 0600); err != nil {
			return err
		}
	}
	r.engine.workers[r.worker] = &overlapWorker{root: w.doctor.checkout, token: r.token, exited: make(chan struct{}), value: map[string]any{
		"Id": r.worker, "Name": "/itos-container-" + r.token, "Image": w.doctor.imageID, "Config": map[string]any{"Labels": w.sessionLabels()}, "State": map[string]any{"Status": "running", "Running": true, "Pid": 123, "StartedAt": "2026-01-01T00:00:00Z"},
	}}
	return r.capture()
}
