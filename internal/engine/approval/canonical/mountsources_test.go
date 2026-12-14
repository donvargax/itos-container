package canonical

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

const sharedMount = `{"mounts":["type=bind,source={root}/shared,target=/opt/shared"]}`

// An ordinary source has no entry: the settings' own "<checkout root>/shared" is what binds it. A
// source that leads elsewhere is one entry, the same in every clone that has the same links.
func TestAnOrdinaryBindSourceHasNoEntryAndARedirectedOneIsBoundByWhereItLeads(t *testing.T) {
	codec := JSON{}
	candidate := func(root string, sources ...readiness.MountSource) port.Candidate {
		r := ready(root, "5", sharedMount)
		r.Devcontainer.MountSources = sources
		return codec.Candidate(r, "1000", "2000")
	}
	ordinary := candidate("/work/a/project")
	if strings.Contains(ordinary.Canonical, "mountSources") || !strings.Contains(ordinary.Canonical, "source=\\u003ccheckout root\\u003e/shared,target=/opt/shared") {
		t.Fatalf("an ordinary source is not bound by its path in the configuration alone:\n%s", ordinary.Canonical)
	}
	inTree := readiness.MountSource{Source: "shared", Resolved: "src/lib"}
	a, b := candidate("/work/a/project", inTree), candidate("/work/b/project", inTree)
	if a.Fingerprint != b.Fingerprint || !strings.Contains(a.Canonical, `"mountSources":[{"resolved":"src/lib","source":"shared"}]`) {
		t.Errorf("clones with one link share no entry:\n%s\n%s", a.Canonical, b.Canonical)
	}
	for name, other := range map[string]port.Candidate{
		"the folder itself":   ordinary,
		"another folder":      candidate("/work/a/project", readiness.MountSource{Source: "shared", Resolved: "src/other"}),
		"a host folder":       candidate("/work/a/project", readiness.MountSource{Source: "shared", Resolved: "/srv/host"}),
		"another host folder": candidate("/work/a/project", readiness.MountSource{Source: "shared", Resolved: "/srv/other"}),
	} {
		if other.Fingerprint == a.Fingerprint {
			t.Errorf("a source led to %s keeps the fingerprint of the one led to src/lib", name)
		}
	}
	two := candidate("/work/a/project", readiness.MountSource{Source: "z", Resolved: "q"}, readiness.MountSource{Source: "a", Resolved: "q"})
	if !strings.Contains(two.Canonical, `[{"resolved":"q","source":"a"},{"resolved":"q","source":"z"}]`) {
		t.Errorf("the entries are not in the order of their source:\n%s", two.Canonical)
	}
}

func TestARecordHoldsMountSourcesOnlyInTheShapeTheProductWritesThem(t *testing.T) {
	codec := JSON{}
	current := codec.Candidate(ready("/work/a/project", "5", sharedMount), "1000", "2000")
	with := func(sources []mountSource, schema int) string {
		var s settings
		if err := json.Unmarshal([]byte(current.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		s.Schema = schema
		if schema == 1 {
			s.Checkout = &checkout{"/work/a/project", "5", "51", "5", "52"}
		}
		s.Devcontainer.MountSources = sources
		root := ""
		if schema == 1 {
			root = s.Checkout.Root
		}
		built := candidate(s, current.Project, root)
		_, failure := codec.Decode(built, codec.Encode(port.Record{Candidate: built, Generation: "1"}))
		return string(failure)
	}
	if failure := with([]mountSource{{"a", "b/c"}, {"shared", "/srv/host"}}, 2); failure != "" {
		t.Errorf("entries in the product's shape were refused: %q", failure)
	}
	for name, sources := range map[string][]mountSource{
		"the source is its own place": {{"a", "a"}},
		"an absolute source":          {{"/a", "b"}},
		"a source leaving the root":   {{"../a", "b"}},
		"an unclean source":           {{"a//b", "c"}},
		"an empty source":             {{"", "c"}},
		"an unclean place":            {{"a", "b/../c"}},
		"a place leaving the root":    {{"a", "../c"}},
		"an empty place":              {{"a", ""}},
		"entries out of order":        {{"b", "x"}, {"a", "y"}},
		"one source twice":            {{"a", "x"}, {"a", "y"}},
	} {
		if failure := with(sources, 2); failure != "state.invalid" {
			t.Errorf("%s was accepted: %q", name, failure)
		}
	}
	if failure := with([]mountSource{{"a", "b"}}, 1); failure != "state.invalid" {
		t.Errorf("a schema 1 record holding mount sources was accepted: %q", failure)
	}
}
