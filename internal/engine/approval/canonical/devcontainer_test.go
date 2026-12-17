package canonical

import (
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func ptr(v string) *string { return &v }

func pin(c string) string { return "sha256:" + strings.Repeat(c, 64) }

func read() *readiness.Devcontainer {
	return &readiness.Devcontainer{
		Configuration: `{"n":1.50,"privileged":true}`,
		Features: []readiness.Feature{
			{ID: "./f", Type: "file-path", Digest: ptr(pin("1")), Path: ptr("/c/f"), Resolved: ptr("/c/f")},
			{ID: "a/b", Type: "github-repo"},
			{ID: "ghcr.io/x:1", Type: "oci", Digest: ptr(pin("2"))},
		},
		Lock: ptr(pin("3")),
	}
}

func TestDevcontainerMemberIsBoundAndKeepsNumberSpelling(t *testing.T) {
	codec := JSON{}
	r := porttest.Ready()
	without := codec.Candidate(r, "1000", "2000")
	if strings.Contains(without.Canonical, "devcontainer") {
		t.Fatal("a member appeared without a CLI read")
	}
	r.Devcontainer = read()
	with := codec.Candidate(r, "1000", "2000")
	for _, want := range []string{`"devcontainer":{"configuration":{"n":1.50,"privileged":true},"features":[`, `"lock":"` + pin("3") + `"`, `"digest":null`} {
		if !strings.Contains(with.Canonical, want) {
			t.Fatalf("%s missing from %s", want, with.Canonical)
		}
	}
	record := port.Record{Candidate: with, Generation: "1"}
	decoded, failure := codec.Decode(with, codec.Encode(record))
	if failure != "" || decoded.Canonical != with.Canonical {
		t.Fatal(failure, decoded.Canonical)
	}
	// A record written before the member existed still decodes, and differs at it.
	old := port.Record{Candidate: without, Generation: "1"}
	if got, failure := codec.Decode(without, codec.Encode(old)); failure != "" || got.Canonical != without.Canonical {
		t.Fatal(failure)
	}
	paths := codec.ChangedPaths(with, old, false)
	if len(paths) != 1 || paths[0] != "/devcontainer" {
		t.Fatalf("paths %v", paths)
	}
	// A respelled number is a difference; the local comparison leaves the member out.
	r.Devcontainer.Configuration = `{"n":1.5,"privileged":true}`
	respelled := codec.Candidate(r, "1000", "2000")
	if paths := codec.ChangedPaths(respelled, record, false); len(paths) != 1 || paths[0] != "/devcontainer/configuration/n" {
		t.Fatalf("paths %v", paths)
	}
	if paths := codec.ChangedPaths(respelled, record, true); len(paths) != 0 {
		t.Fatalf("local paths %v", paths)
	}
	if !codec.LocalMatches(respelled, record) {
		t.Fatal("the local comparison read the devcontainer member")
	}
	if codec.ChangedPaths(port.Candidate{Canonical: "{"}, record, false) != nil {
		t.Fatal("malformed candidate produced paths")
	}
}

func TestValidDevcontainerAcceptsOnlyWhatTheProductWrites(t *testing.T) {
	good := func() *devcontainer {
		return &devcontainer{Configuration: []byte(`{}`), Features: []feature{
			{ID: "a", Type: "file-path", Digest: ptr(pin("1")), Path: ptr("/a"), Resolved: ptr("/a")},
			{ID: "b", Type: "local-cache"},
			{ID: "c", Type: "oci", Digest: ptr(pin("2"))},
		}, Lock: ptr(pin("3"))}
	}
	if !validDevcontainer(nil, 1) || !validDevcontainer(good(), 1) {
		t.Fatal("good member refused")
	}
	for name, edit := range map[string]func(*devcontainer){
		"no configuration":       func(d *devcontainer) { d.Configuration = nil },
		"array configuration":    func(d *devcontainer) { d.Configuration = []byte(`[]`) },
		"null features":          func(d *devcontainer) { d.Features = nil },
		"bad lock":               func(d *devcontainer) { d.Lock = ptr("sha256:short") },
		"oci without digest":     func(d *devcontainer) { d.Features[2].Digest = nil },
		"oci bad digest":         func(d *devcontainer) { d.Features[2].Digest = ptr("sha256:x") },
		"oci with path":          func(d *devcontainer) { d.Features[2].Path = ptr("/a") },
		"oci with resolved":      func(d *devcontainer) { d.Features[2].Resolved = ptr("/a") },
		"file without digest":    func(d *devcontainer) { d.Features[0].Digest = nil },
		"file relative path":     func(d *devcontainer) { d.Features[0].Path = ptr("a") },
		"file unclean resolved":  func(d *devcontainer) { d.Features[0].Resolved = ptr("/a/../a") },
		"file no path":           func(d *devcontainer) { d.Features[0].Path = nil },
		"unpinned with digest":   func(d *devcontainer) { d.Features[1].Digest = ptr(pin("1")) },
		"unpinned with path":     func(d *devcontainer) { d.Features[1].Path = ptr("/a") },
		"unpinned with resolved": func(d *devcontainer) { d.Features[1].Resolved = ptr("/a") },
		"unknown type":           func(d *devcontainer) { d.Features[1].Type = "git-sparse" },
		"unsorted":               func(d *devcontainer) { d.Features[0], d.Features[2] = d.Features[2], d.Features[0] },
	} {
		d := good()
		edit(d)
		if validDevcontainer(d, 1) {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestCompareFeaturesOrder(t *testing.T) {
	f := func(id, kind string, digest, path *string) feature {
		return feature{ID: id, Type: kind, Digest: digest, Path: path}
	}
	one, two := ptr("sha256:1"), ptr("sha256:2")
	ordered := []feature{
		f("a", "file-path", nil, nil), f("a", "file-path", one, nil), f("a", "file-path", one, ptr("/x")), f("a", "file-path", one, ptr("/y")),
		f("a", "file-path", two, nil), f("a", "oci", nil, nil), f("b", "file-path", nil, nil),
	}
	for i := range ordered {
		for j := range ordered {
			got := compareFeatures(ordered[i], ordered[j])
			if (i < j && got >= 0) || (i > j && got <= 0) || (i == j && got != 0) {
				t.Errorf("compare(%d,%d) = %d", i, j, got)
			}
		}
	}
}

func TestMemberCopiesAFeatureLessRead(t *testing.T) {
	if member(nil, "/c", "/workspace") != nil {
		t.Fatal("member from no read")
	}
	m := member(&readiness.Devcontainer{Configuration: "{}"}, "/c", "/workspace")
	if m == nil || m.Features == nil || len(m.Features) != 0 {
		t.Fatalf("%+v", m)
	}
}
