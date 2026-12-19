package features

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

// The stop steps release the seeded allowlist session. Nothing launched it, so
// the fixture first learns the roles and IDs of the resources it was seeded with.
func (w *world) egressStopSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the absent controller had recorded every egress resource as its own$`, w.egressStopArrange)
	sc.Step(`^the controller died with the (egress network|proxy) created but only intended, before any worker$`, w.egressStopInterrupted)
	sc.Step(`^the engine refuses to remove the proxy once$`, func() error { return w.egressStopFault("proxy removal fails once") })
	sc.Step(`^the proxy was replaced by another owner's container$`, func() error { return w.egressStopFault("foreign proxy") })
	sc.Step(`^stop is invoked twice for the egress session and status follows$`, func() error {
		id := w.egress.status.egress.id
		return w.egressInvoke([]string{"stop", id, "--json"}, []string{"stop", id, "--json"}, []string{"status", "--json"})
	})
	sc.Step(`^both stops succeed and the second changes no engine resource$`, w.egressStopSucceeded)
	sc.Step(`^the first stop fails, the second completes the release and status says so$`, w.egressStopRetried)
	sc.Step(`^the proxy was killed, its stopped log read and only then removed before both networks and the anchor$`, w.egressStopOrder)
	sc.Step(`^the never-started resources are adopted and removed: "([^"]*)"$`, w.egressStopAdopted)
	sc.Step(`^status reports the egress session stopped with cleanup complete and the offline session untouched$`, w.egressStopStatus)
	sc.Step(`^both stops fail, status leaves the cleanup unknown and no egress resource is removed$`, w.egressStopRefused)
}

const egressStopProxy = "9999999999999999999999999999999999999999999999999999999999999999"

func (w *world) egressStopArrange() error {
	s, a := w.egress.status, w.doctor.engine.egress
	internal, network := strings.Repeat("7", 64), strings.Repeat("8", 64)
	labels := map[string]any{"io.itos-container.intent": s.egress.token}
	a.mu.Lock()
	for role, id := range map[string]string{"worker": s.egress.worker, "proxy": egressStopProxy, "internal": internal, "egress": network} {
		a.roles[id], a.ids[role], a.bodies[role] = role, id, map[string]any{"Labels": labels}
	}
	a.starts["worker"], a.starts["proxy"] = 1, 1
	a.exited[egressStopProxy] = make(chan struct{})
	a.mu.Unlock()
	return nil
}

// egressStopInterrupted turns the seeded session into one whose controller died
// between creating a resource and recording its ID: nothing was started, and no
// later resource or worker exists.
func (w *world) egressStopInterrupted(last string) error {
	if err := w.egressStopArrange(); err != nil {
		return err
	}
	s, a := w.egress.status, w.doctor.engine.egress
	record, err := a.intent(s.egress.token)
	if err != nil {
		return err
	}
	record["stage"] = "reserved"
	record["container_id"] = ""
	role := map[string]string{"egress network": "network", "proxy": "proxy"}[last]
	resource := object(object(record["egress"])[role])
	resource["stage"], resource["id"] = "intent", ""

	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.containers, s.egress.worker)
	delete(a.ids, "worker")
	a.starts = map[string]int{}
	for _, network := range a.networks {
		clear(object(network["Containers"]))
	}
	if last == "proxy" {
		a.containers[egressStopProxy]["State"] = map[string]any{"Status": "created", "Running": false, "Pid": 0, "StartedAt": "0001-01-01T00:00:00Z"}
	} else {
		proxy := object(object(record["egress"])["proxy"])
		proxy["stage"], proxy["id"] = "", ""
		delete(a.containers, egressStopProxy)
		delete(a.ids, "proxy")
	}
	return writeManifestFixture(w.egressStatePath("intents", w.approval.project, s.egress.token+".json"), approvalJSON(record), 0600)
}

func (w *world) egressStopAdopted(removed string) error {
	a := w.doctor.engine.egress
	a.mu.Lock()
	defer a.mu.Unlock()
	if got := strings.Join(a.removed, ", "); got != removed {
		return fmt.Errorf("removed %q, want %q", got, removed)
	}
	for _, e := range a.events {
		if e.Kind == "start" || e.Kind == "kill" {
			return fmt.Errorf("stop sent %s to the %s", e.Kind, e.Role)
		}
	}
	return nil
}

func (w *world) egressStopFault(fault string) error {
	a := w.doctor.engine.egress
	a.mu.Lock()
	defer a.mu.Unlock()
	if fault == "foreign proxy" {
		object(object(a.containers[egressStopProxy]["Config"])["Labels"])["io.itos-container.intent"] = strings.Repeat("f", 64)
		return nil
	}
	a.refuseRemoval = egressStopProxy
	return nil
}

func (w *world) egressStopResults() ([]egressResult, error) {
	results := w.egressFixture().results
	if len(results) != 3 {
		return nil, fmt.Errorf("want two stops and one status, got %d results", len(results))
	}
	a := w.doctor.engine.egress
	a.mu.Lock()
	defer a.mu.Unlock()
	return results, a.problem
}

func egressStopText(r egressResult) string {
	return fmt.Sprintf("%s: exit %d\n%s%s", r.command, r.result.exit, r.result.stdout, r.result.stderr)
}

func (w *world) egressStopSucceeded() error {
	results, err := w.egressStopResults()
	if err != nil {
		return err
	}
	for i, r := range results[:2] {
		if r.result.exit != 0 {
			return fmt.Errorf("stop %d %s", i+1, egressStopText(r))
		}
	}
	for _, request := range results[1].journal {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			return fmt.Errorf("the second stop changed an engine resource: %+v", request)
		}
	}
	return nil
}

func (w *world) egressStopRetried() error {
	results, err := w.egressStopResults()
	if err != nil {
		return err
	}
	if results[0].result.exit == 0 || results[1].result.exit != 0 {
		return fmt.Errorf("want a failed stop then a successful one\n%s\n%s", egressStopText(results[0]), egressStopText(results[1]))
	}
	return w.egressStopStatus()
}

func (w *world) egressStopOrder() error {
	a := w.doctor.engine.egress
	a.mu.Lock()
	defer a.mu.Unlock()
	want := []string{"worker", "proxy", "egress", "internal", "anchor"}
	if !reflect.DeepEqual(a.removed, want) {
		return fmt.Errorf("removed %v, want %v", a.removed, want)
	}
	at := func(kind, role string) int {
		return slices.IndexFunc(a.events, func(e egressEvent) bool { return e.Kind == kind && e.Role == role })
	}
	killed, removed := at("kill", "proxy"), at("remove", "proxy")
	if killed < 0 || removed < killed || !slices.ContainsFunc(a.events[killed:removed], func(e egressEvent) bool { return e.Kind == "logs" && e.Role == "proxy" }) {
		return fmt.Errorf("the proxy was not killed and its log read before removal: %+v", a.events)
	}
	// Only the offline session's worker and anchor are left.
	if len(a.containers) != 1 || a.containers[w.egress.status.offline.worker] == nil || len(a.networks) != 0 || len(a.volumes) != 1 {
		return fmt.Errorf("resources remain: %d containers, %d networks, %d volumes", len(a.containers), len(a.networks), len(a.volumes))
	}
	return nil
}

func (w *world) egressStopEntries() (map[string][2]string, error) {
	results, err := w.egressStopResults()
	if err != nil {
		return nil, err
	}
	var report struct{ Sessions []map[string]any }
	if err := json.Unmarshal([]byte(results[2].result.stdout), &report); err != nil {
		return nil, fmt.Errorf("status is not JSON: %w\n%s", err, egressStopText(results[2]))
	}
	entries := map[string][2]string{}
	for _, entry := range report.Sessions {
		entries[fmt.Sprint(entry["id"])] = [2]string{fmt.Sprint(entry["state"]), fmt.Sprint(entry["cleanup"])}
	}
	return entries, nil
}

func (w *world) egressStopStatus() error {
	entries, err := w.egressStopEntries()
	if err != nil {
		return err
	}
	s := w.egress.status
	if entries[s.egress.id] != [2]string{"stopped", "complete"} || entries[s.offline.id] != [2]string{"running", "pending"} {
		return fmt.Errorf("status reports %v", entries)
	}
	return nil
}

func (w *world) egressStopRefused() error {
	results, err := w.egressStopResults()
	if err != nil {
		return err
	}
	for _, r := range results[:2] {
		if r.result.exit == 0 {
			return fmt.Errorf("stop accepted a foreign proxy\n%s", egressStopText(r))
		}
	}
	entries, err := w.egressStopEntries()
	if err != nil {
		return err
	}
	if got := entries[w.egress.status.egress.id]; got[1] != "unknown" {
		return fmt.Errorf("status reports %v", entries)
	}
	a := w.doctor.engine.egress
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, role := range a.removed {
		if role != "worker" {
			return fmt.Errorf("removed %v despite the foreign proxy", a.removed)
		}
	}
	if a.containers[egressStopProxy] == nil || len(a.networks) != 2 {
		return fmt.Errorf("the refused resources were not retained")
	}
	return nil
}
