package disk

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

const (
	pinDigest = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	pinKey    = "ghcr.io/x/dep:2"
)

var pinned = port.Pin{Key: pinKey, Resolved: "ghcr.io/x/dep@" + pinDigest, Digest: pinDigest}

func keptLock(t *testing.T, got port.Folders) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(filepath.Dir(got.Config), "devcontainer-lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestAPlanWithOnlyAPinKeepsTheCheckoutAsWorkspaceAndTakesAConfigurationAndLockFromACopy(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Locals = nil
	r.plan.Pins = []port.Pin{pinned}
	r.files.Digest = nil // no local feature to check
	got, err := r.files.Prepare(r.plan)
	// The checkout stays the workspace folder; the configuration and its lock file are the copy's.
	if err != nil || got.Workspace != r.plan.Root || !strings.HasPrefix(got.Config, filepath.Join(r.root, "features", r.plan.Key)+string(filepath.Separator)) {
		t.Fatalf("got %+v, %v", got, err)
	}
	var lock struct {
		Features map[string]struct{ Resolved, Integrity string }
	}
	if err := json.Unmarshal([]byte(keptLock(t, got)), &lock); err != nil || lock.Features[pinKey].Resolved != pinned.Resolved || lock.Features[pinKey].Integrity != pinDigest {
		t.Errorf("lock %v, %v", lock, err)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again != got {
		t.Errorf("a second run: %+v, %v", again, err)
	}
}

func TestAPinOverridesAndKeepsWhatTheApprovedLockFileHolds(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Pins = []port.Pin{pinned}
	withLock(t, r, `{"features":{"`+pinKey+`":{"version":"2.4.0","resolved":"ghcr.io/x/dep@sha256:`+strings.Repeat("1", 64)+`"},"other":{"resolved":"o"}}}`)
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	var lock struct {
		Features map[string]map[string]string
	}
	if err := json.Unmarshal([]byte(keptLock(t, got)), &lock); err != nil {
		t.Fatal(err)
	}
	if e := lock.Features[pinKey]; e["resolved"] != pinned.Resolved || e["integrity"] != pinDigest || e["version"] != "2.4.0" || lock.Features["other"]["resolved"] != "o" {
		t.Errorf("lock %v", lock.Features)
	}
}

func TestALockFileTheCLIWroteAgainKeepsItsCopyAndOneThatIsNotAtThePinDoesNot(t *testing.T) {
	for name, row := range map[string]struct {
		lock string
		kept bool
	}{
		"written again with more entries": {`{"features":{"a":{},"` + pinKey + `":{"version":"2","resolved":"` + pinned.Resolved + `","integrity":"` + pinDigest + `"}}}`, true},
		"another digest":                  {`{"features":{"` + pinKey + `":{"resolved":"ghcr.io/x/dep@sha256:` + strings.Repeat("1", 64) + `","integrity":"` + pinDigest + `"}}}`, false},
		"another integrity":               {`{"features":{"` + pinKey + `":{"resolved":"` + pinned.Resolved + `","integrity":"sha256:` + strings.Repeat("1", 64) + `"}}}`, false},
		"no entry":                        {`{"features":{}}`, false},
		"not JSON":                        {`x`, false},
	} {
		r := newCopyRig(t)
		r.plan.Pins = []port.Pin{pinned}
		first, err := r.files.Prepare(r.plan)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(filepath.Dir(first.Config), "devcontainer-lock.json"), []byte(row.lock), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := r.files.Prepare(r.plan)
		if err != nil || (got == first) != row.kept {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

func TestAnApprovedLockFileThatIsNotAnObjectCannotTakeAPin(t *testing.T) {
	for _, text := range []string{`[]`, `null`, `x`} {
		r := newCopyRig(t)
		r.plan.Pins = []port.Pin{pinned}
		withLock(t, r, text)
		if _, err := r.files.Prepare(r.plan); err == nil {
			t.Errorf("%s: prepared", text)
		}
	}
}

func TestPlanListsTheApprovedOCIFeaturesNamedByATag(t *testing.T) {
	digest := pinDigest
	other := "sha256:" + strings.Repeat("3", 64)
	got := pinsOf([]approvedFeature{
		{ID: pinKey, Type: "oci", Digest: &digest},
		{ID: "ghcr.io/x/n", Type: "oci", Digest: &other},
		{ID: "ghcr.io/x/p@" + other, Type: "oci", Digest: &other},
		{ID: "./local", Type: "file-path"},
		{ID: "ghcr.io/x/q:1", Type: "oci"},
	}, false)
	want := []port.Pin{pinned, {Key: "ghcr.io/x/n", Resolved: "ghcr.io/x/n@" + other, Digest: other}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("pins %+v, want %+v", got, want)
	}
}

func TestPlanCarriesThePinsOfAFeatureTheConfigurationDoesNotList(t *testing.T) {
	plan, err := Files{}.Plan(`{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}},"devcontainer":{"features":[{"id":"` + pinKey + `","type":"oci","digest":"` + pinDigest + `"}]}}`)
	if err != nil || len(plan.Pins) != 1 || plan.Pins[0] != pinned {
		t.Errorf("pins %+v, %v", plan.Pins, err)
	}
}
