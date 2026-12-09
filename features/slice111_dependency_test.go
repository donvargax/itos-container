package features

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

// slice111DependencySteps are the steps of a feature that only another feature names: the CLI
// reports its set, and the configuration does not list it.
func (w *world) slice111DependencySteps(sc *godog.ScenarioContext) {
	sc.Step(`^the devcontainer CLI also reports the dependency "([^"]*)" at "(sha256:[0-9a-f]{64})"$`, w.slice111Dependency)
	sc.Step(`^every call after the read was given the checkout as --workspace-folder and the approved copy's "devcontainer\.json" in the control state as --config$`, w.slice111CheckoutWorkspace)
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

// slice111CheckoutWorkspace checks a run with no local feature: the checkout stays the workspace
// folder, so every path the CLI takes from it points where it did, and only the configuration,
// with the lock file beside it, comes from the approved copy in the control state.
func (w *world) slice111CheckoutWorkspace() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	root, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return err
	}
	features := filepath.Join(w.slice98StateRoot(), "features")
	for _, c := range calls {
		if c.WorkspaceFolder != root {
			return fmt.Errorf("the %s call had --workspace-folder %q, want the checkout %s", c.Verb, c.WorkspaceFolder, root)
		}
		if rest, ok := strings.CutPrefix(c.Config, features+string(filepath.Separator)); !ok || !slice111CopyName.MatchString(strings.SplitN(rest, string(filepath.Separator), 2)[0]) || filepath.Base(c.Config) != "devcontainer.json" {
			return fmt.Errorf("the %s call had --config %q, want a devcontainer.json in a copy under %s", c.Verb, c.Config, features)
		}
	}
	return nil
}
