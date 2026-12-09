package disk

import (
	"strings"
	"testing"
)

// Two features that resolve to one digest would be one key in the generated configuration, and the
// options of one would be dropped without a word. The plan stops and names both keys.
func TestPlanStopsWhenTwoOCIFeaturesPinToOneKey(t *testing.T) {
	const digest = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	plan := func(features, approved string) error {
		_, err := Files{}.Plan(`{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img","features":` + features + `}},"devcontainer":{"features":[` + approved + `]}}`)
		return err
	}
	oci := func(id string) string { return `{"id":"` + id + `","type":"oci","digest":"` + digest + `"}` }
	for name, c := range map[string]struct{ features, approved string }{
		"two tags":           {`{"ghcr.io/x/f:1":{"a":1},"ghcr.io/x/f:latest":{"a":2}}`, oci("ghcr.io/x/f:1") + "," + oci("ghcr.io/x/f:latest")},
		"a tag and a digest": {`{"ghcr.io/x/f:1":{"a":1},"ghcr.io/x/f@` + digest + `":{"a":2}}`, oci("ghcr.io/x/f:1") + "," + oci("ghcr.io/x/f@"+digest)},
		"a tag and none":     {`{"ghcr.io/x/f:1":{"a":1},"ghcr.io/x/f":{"a":2}}`, oci("ghcr.io/x/f:1") + "," + oci("ghcr.io/x/f")},
	} {
		err := plan(c.features, c.approved)
		if err == nil || !strings.Contains(err.Error(), "ghcr.io/x/f") {
			t.Errorf("%s: err = %v", name, err)
			continue
		}
		if strings.Count(err.Error(), "ghcr.io/x/f") < 2 {
			t.Errorf("%s: the message names one key: %v", name, err)
		}
	}
	// Features from different repositories, or at different digests, are two keys and are kept.
	if err := plan(`{"ghcr.io/x/f:1":{},"ghcr.io/x/g:1":{}}`, oci("ghcr.io/x/f:1")+","+oci("ghcr.io/x/g:1")); err != nil {
		t.Errorf("two repositories: %v", err)
	}
}
