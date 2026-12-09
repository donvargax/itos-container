package features

import (
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
)

// slice111DependencySteps are the steps of a feature that only another feature names: the CLI
// reports its set, and the configuration does not list it.
func (w *world) slice111DependencySteps(sc *godog.ScenarioContext) {
	sc.Step(`^the devcontainer CLI also reports the dependency "([^"]*)" at "(sha256:[0-9a-f]{64})"$`, w.slice111Dependency)
	sc.Step(`^every call after the read found beside its configuration a lock file that names "([^"]*)" at "(sha256:[0-9a-f]{64})"$`, w.slice111LockNames)
}

// slice111Dependency adds an OCI set to what the fake reports without naming it in the manifest's
// features, as the CLI reports a dependsOn of another feature.
func (w *world) slice111Dependency(id, digest string) error {
	dc := w.dc()
	dc.sets = append(dc.sets, devcontainerSet{id: id, kind: "oci", digest: digest})
	return w.devcontainerWrite()
}

// slice111LockNames checks the lock file each call after the read found beside its configuration:
// the entry for the feature resolves to the approved digest, whatever else the CLI keeps in it.
func (w *world) slice111LockNames(id, digest string) error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		var lock struct {
			Features map[string]struct{ Resolved, Integrity string } `json:"features"`
		}
		if c.Lock == "" || json.Unmarshal([]byte(c.Lock), &lock) != nil {
			return fmt.Errorf("the %s call found no lock file beside %s: %q", c.Verb, c.Config, c.Lock)
		}
		entry, ok := lock.Features[id]
		name := id
		for i := len(name) - 1; i >= 0; i-- {
			if name[i] == ':' {
				name = name[:i]
				break
			}
			if name[i] == '/' {
				break
			}
		}
		if !ok || entry.Resolved != name+"@"+digest || entry.Integrity != digest {
			return fmt.Errorf("the %s call's lock file holds %+v for %s, want %s@%s: %s", c.Verb, entry, id, name, digest, c.Lock)
		}
	}
	return nil
}
