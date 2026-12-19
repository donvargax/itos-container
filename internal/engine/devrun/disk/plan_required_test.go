package disk

import (
	"strings"
	"testing"
)

// Each case has one thing missing from otherwise complete settings, and is refused by the check for
// it rather than by a later one.
func TestPlanNeedsTheCheckoutTheManifestAndTheEngineEachOnItsOwn(t *testing.T) {
	const complete = `{"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}}}`
	if _, err := (Files{}).Plan(complete, "/c"); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ settings, root string }{
		"a relative checkout": {complete, "c"},
		"no manifest":         {strings.Replace(complete, `"manifest":".devcontainer/devcontainer.json"`, ``, 1), "/c"},
		"no endpoint":         {strings.Replace(complete, `"endpoint":"e"`, ``, 1), "/c"},
	} {
		const want = "approved settings lack the checkout, the manifest or the engine"
		if _, err := (Files{}).Plan(c.settings, c.root); err == nil || err.Error() != want {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
	}
}
