package features

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestHomeNativeRegistrationIgnoresEarlierFailedAttempt(t *testing.T) {
	root := t.TempDir()
	w := &world{approval: &approvalWorld{uid: "1001", project: "project"}, doctor: &doctorWorld{checkout: filepath.Join(root, "checkout"), env: map[string]string{"XDG_STATE_HOME": root}}}
	id, token := strings.Repeat("a", 64), strings.Repeat("c", 64)
	for _, row := range []struct{ id, token, state string }{
		{strings.Repeat("b", 64), strings.Repeat("d", 64), "failed"},
		{id, token, "running"},
	} {
		path := filepath.Join(root, "itos-container", "sessions", w.recoveryIndexKey(), row.id, "record.json")
		data := approvalJSON(map[string]any{"id": row.id, "project": "project", "intent": "intents/project/" + row.token + ".json", "state": row.state})
		if err := writeManifestFixture(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	worker := map[string]any{"Config": map[string]any{"Labels": map[string]any{"io.itos-container.intent": token}}}
	got, record, err := w.homeNativeRegistration(worker)
	if err != nil || got != id || record["state"] != "running" {
		t.Fatalf("registration confused a previous failure with this worker: %s %v", got, err)
	}
	object(object(worker["Config"])["Labels"])["io.itos-container.intent"] = strings.Repeat("f", 64)
	if _, _, err := w.homeNativeRegistration(worker); err == nil {
		t.Fatal("registration adopted a different worker's intent")
	}
}
