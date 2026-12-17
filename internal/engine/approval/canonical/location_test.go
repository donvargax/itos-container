package canonical

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// ready is a result for a clone at root whose configuration names the clone's own locations.
func ready(root, device, configuration string) readiness.Result {
	r := porttest.Ready()
	r.Checkout = &readiness.CheckoutIdentity{Root: root, Device: device, Inode: device + "1", GitDevice: device, GitInode: device + "2"}
	r.Devcontainer = &readiness.Devcontainer{Configuration: strings.ReplaceAll(configuration, "{root}", root)}
	return r
}

const mounts = `{"configFilePath":"{root}/.devcontainer/devcontainer.json","mounts":["type=bind,source={root}/src/lib,target=/opt/lib"],"workspaceMount":"source={root},target=/workspace,type=bind","workspaceFolder":"/workspace"}`

func TestTwoClonesOfOneProjectShareAFingerprintAndKeepTheNamedProject(t *testing.T) {
	codec := JSON{}
	main := ready("/work/main/project", "5", mounts)
	clone := ready("/work/clone/project", "6", mounts)
	clone.Project = main.Checkout
	a, b := codec.Candidate(main, "1000", "2000"), codec.Candidate(clone, "1000", "2000")
	if a.Fingerprint != b.Fingerprint || a.Canonical != b.Canonical {
		t.Fatalf("clones differ:\n%s\n%s", a.Canonical, b.Canonical)
	}
	if a.Project != b.Project || a.Project != codec.Project(*main.Checkout, "1000") {
		t.Fatalf("the project is not the named main clone's: %s %s", a.Project, b.Project)
	}
	if b.Root != "/work/clone/project" {
		t.Fatalf("the candidate's root is %q, not the checkout that is run", b.Root)
	}
	for _, location := range []string{"/work/main", "/work/clone", "configFilePath", `"checkout"`} {
		if strings.Contains(a.Canonical+b.Canonical, location) {
			t.Errorf("the settings hold %q:\n%s", location, a.Canonical)
		}
	}
	if !strings.Contains(a.Canonical, `"schema":2`) || !strings.Contains(a.Canonical, "source=\\u003ccheckout root\\u003e/src/lib,target=/opt/lib") || !strings.Contains(a.Canonical, "source=\\u003ccheckout root\\u003e,target=\\u003cworkspace folder\\u003e,type=bind") {
		t.Errorf("the roots and workspace folder are not tokens:\n%s", a.Canonical)
	}
	alone := codec.Candidate(clone, "1000", "2000")
	clone.Project = nil
	if own := codec.Candidate(clone, "1000", "2000"); own.Project == alone.Project || own.Fingerprint != alone.Fingerprint {
		t.Error("a clone that names no project keeps its own project key and the same fingerprint")
	}
}

func TestARealChangeBesideALocationStillChangesTheFingerprint(t *testing.T) {
	codec := JSON{}
	base := codec.Candidate(ready("/work/a/project", "5", mounts), "1000", "2000")
	for name, configuration := range map[string]string{
		"target":        strings.Replace(mounts, "target=/opt/lib", "target=/opt/other", 1),
		"option":        strings.Replace(mounts, "target=/opt/lib", "target=/opt/lib,readonly", 1),
		"sibling root":  strings.Replace(mounts, "source={root}/src/lib", "source={root}-other/src/lib", 1),
		"outside":       strings.Replace(mounts, "source={root}/src/lib", "source=/etc", 1),
		"other subpath": strings.Replace(mounts, "{root}/src/lib", "{root}/src/other", 1),
		"privileged":    strings.Replace(mounts, `"workspaceFolder"`, `"privileged":true,"workspaceFolder"`, 1),
		"main's root":   strings.Replace(mounts, "source={root}/src/lib", "source=/work/main/project/src/lib", 1),
	} {
		if got := codec.Candidate(ready("/work/a/project", "5", configuration), "1000", "2000"); got.Fingerprint == base.Fingerprint {
			t.Errorf("%s: the fingerprint did not change", name)
		}
	}
}

func TestReplacePathReplacesOnlyWholePaths(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"/r", "T"},
		{"/r/x", "T/x"},
		{"a=/r,b=/r/y", "a=T,b=T/y"},
		{"/r-other", "/r-other"},
		{"/rx", "/rx"},
		{"/x/r", "/x/r"},
		{"/r.d", "/r.d"},
		{`"/r"`, `"T"`},
		{"/r /r", "T T"},
		{"", ""},
	} {
		if got := strings.ReplaceAll(replacePaths(tc.in, "/r", ""), rootToken, "T"); got != tc.want {
			t.Errorf("replacePaths(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if replacePaths("/r", "", "") != "/r" {
		t.Error("an empty path matched")
	}
}

func TestALocalFeatureIsBoundByItsPathBelowTheRoot(t *testing.T) {
	codec := JSON{}
	digest := "sha256:" + strings.Repeat("1", 64)
	feature := func(root string) readiness.Result {
		r := ready(root, "5", "{}")
		folder := root + "/.devcontainer/tool"
		r.Devcontainer.Features = []readiness.Feature{{ID: "./tool", Type: "file-path", Digest: &digest, Path: &folder, Resolved: &folder}}
		return r
	}
	a, b := codec.Candidate(feature("/work/a/project"), "1000", "2000"), codec.Candidate(feature("/work/b/project"), "1000", "2000")
	if a.Fingerprint != b.Fingerprint || !strings.Contains(a.Canonical, `"path":".devcontainer/tool"`) || !strings.Contains(a.Canonical, `"resolved":".devcontainer/tool"`) {
		t.Fatalf("the feature is bound by its location:\n%s", a.Canonical)
	}
	record := port.Record{Candidate: a, Generation: "1"}
	if got, failure := codec.Decode(a, codec.Encode(record)); failure != "" || got != record {
		t.Fatal("the record with a local feature was refused", failure)
	}
	moved := feature("/work/a/project")
	elsewhere := "/work/a/project/.devcontainer/moved"
	moved.Devcontainer.Features[0].Path, moved.Devcontainer.Features[0].Resolved = &elsewhere, &elsewhere
	if codec.Candidate(moved, "1000", "2000").Fingerprint == a.Fingerprint {
		t.Error("a feature moved to another folder keeps its fingerprint")
	}
	for _, path := range []string{"/abs/../x", "../x", "a/../b", ""} {
		bad := path
		if cleanBelow(&bad) {
			t.Errorf("%q accepted as a feature path", path)
		}
	}
	if !cleanBelow(&[]string{"/outside/tool"}[0]) || !cleanBelow(&[]string{".devcontainer/tool"}[0]) {
		t.Error("a clean path was refused")
	}
}

func TestARecordWrittenWithItsCheckoutIsReadAndComparesAsChanged(t *testing.T) {
	codec := JSON{}
	r := ready("/work/a/project", "5", "{}")
	current := codec.Candidate(r, "1000", "2000")
	var s settings
	if err := json.Unmarshal([]byte(current.Canonical), &s); err != nil {
		t.Fatal(err)
	}
	s.Schema, s.Checkout = 1, &checkout{"/work/a/project", "5", "51", "5", "52"}
	old := candidate(s, current.Project, "/work/a/project")
	got, failure := codec.Decode(current, codec.Encode(port.Record{Candidate: old, Generation: "3"}))
	if failure != "" || got.Fingerprint == current.Fingerprint || got.Generation != "3" {
		t.Fatalf("the schema 1 record was refused or matches: %s %#v", failure, got)
	}
	if paths := codec.ChangedPaths(current, got, false); len(paths) == 0 || paths[0] != "/checkout" && paths[0] != "/schema" {
		t.Errorf("the differences do not name the schema or the checkout: %v", paths)
	}
	s.Checkout.Inode = "other"
	if _, failure := codec.Decode(current, codec.Encode(port.Record{Candidate: candidate(s, project("1000", *s.Checkout), "/work/a/project"), Generation: "1"})); failure != "state.invalid" {
		t.Error("a schema 1 record of another checkout was accepted for this project")
	}
}

func TestSchema2RecordsHoldNoCheckoutAndSchema1RecordsMust(t *testing.T) {
	codec := JSON{}
	current := codec.Candidate(ready("/work/a/project", "5", "{}"), "1000", "2000")
	var s settings
	if err := json.Unmarshal([]byte(current.Canonical), &s); err != nil {
		t.Fatal(err)
	}
	s.Checkout = &checkout{"/work/a/project", "5", "51", "5", "52"}
	withCheckout := candidate(s, current.Project, "")
	if _, failure := codec.Decode(current, codec.Encode(port.Record{Candidate: withCheckout, Generation: "1"})); failure != "state.invalid" {
		t.Error("a schema 2 record naming a checkout was accepted")
	}
	s.Checkout, s.Schema = nil, 1
	if _, failure := codec.Decode(current, codec.Encode(port.Record{Candidate: candidate(s, current.Project, ""), Generation: "1"})); failure != "state.invalid" {
		t.Error("a schema 1 record with no checkout was accepted")
	}
}

// A feature the configuration names through a link is bound by both places: where the configuration
// says it lies, which is where the run copies it, and where the link leads, whose content the digest
// binds. Neither takes the other's place, and neither names a clone.
func TestALinkedLocalFeatureKeepsItsLexicalPathAndItsResolvedFolder(t *testing.T) {
	codec := JSON{}
	digest := "sha256:" + strings.Repeat("1", 64)
	linked := func(root, target string) readiness.Result {
		r := ready(root, "5", "{}")
		lexical, resolved := root+"/.devcontainer/alias/tool", root+target
		r.Devcontainer.Features = []readiness.Feature{{ID: "./alias/tool", Type: "file-path", Digest: &digest, Path: &lexical, Resolved: &resolved}}
		return r
	}
	a := codec.Candidate(linked("/work/a/project", "/.devcontainer/real/tool"), "1000", "2000")
	b := codec.Candidate(linked("/work/b/project", "/.devcontainer/real/tool"), "1000", "2000")
	if a.Fingerprint != b.Fingerprint || !strings.Contains(a.Canonical, `"path":".devcontainer/alias/tool"`) || !strings.Contains(a.Canonical, `"resolved":".devcontainer/real/tool"`) {
		t.Fatalf("the linked feature lost its lexical path or its resolved folder:\n%s", a.Canonical)
	}
	retargeted := codec.Candidate(linked("/work/a/project", "/.devcontainer/other/tool"), "1000", "2000")
	if retargeted.Fingerprint == a.Fingerprint {
		t.Error("a link that leads to another folder keeps its fingerprint")
	}
	record := port.Record{Candidate: a, Generation: "1"}
	if got, failure := codec.Decode(a, codec.Encode(record)); failure != "" || got != record {
		t.Fatal("the record with a linked local feature was refused", failure)
	}
}

// A folder whose name only starts with two dots is below the root; a parent component is not.
func TestAFeatureFolderNamedWithLeadingDotsRoundTripsButAParentComponentIsRefused(t *testing.T) {
	codec := JSON{}
	content := "sha256:" + strings.Repeat("1", 64)
	candidate := func(resolved string) port.Candidate {
		r := ready("/work/a/project", "5", "{}")
		lexical := "/work/a/project/.devcontainer/alias/tool"
		r.Devcontainer.Features = []readiness.Feature{{ID: "./alias/tool", Type: "file-path", Digest: &content, Path: &lexical, Resolved: &resolved}}
		return codec.Candidate(r, "1000", "2000")
	}
	a := candidate("/work/a/project/..cache/tool")
	if !strings.Contains(a.Canonical, `"resolved":"..cache/tool"`) {
		t.Fatalf("the resolved folder is not spelled below the root:\n%s", a.Canonical)
	}
	record := port.Record{Candidate: a, Generation: "1"}
	if got, failure := codec.Decode(a, codec.Encode(record)); failure != "" || got != record {
		t.Fatal("the record with a folder named from two dots was refused", failure)
	}
	for _, parent := range []string{`"resolved":"../tool"`, `"resolved":".."`} {
		bad := a
		bad.Canonical = strings.Replace(a.Canonical, `"resolved":"..cache/tool"`, parent, 1)
		bad.Fingerprint = "sha256:" + digest([]byte(bad.Canonical)) // so only the parent component can refuse it
		if got, failure := codec.Decode(bad, codec.Encode(port.Record{Candidate: bad, Generation: "1"})); failure == "" {
			t.Errorf("%s was accepted: %v", parent, got)
		}
	}
}

// A path that only starts with the clone's root, or leaves it through a parent component, denotes
// another host path in each clone, so it stays literal and a different clone changes the approval.
// Spellings that stay inside the clone, the workspace folder and comma separated fields still share
// one fingerprint across clones (ID-APPROVAL-115).
func TestPathsOutsideTheRootStayLiteralAcrossClones(t *testing.T) {
	codec := JSON{}
	mount := func(source string) string {
		return `{"mounts":["type=bind,source=` + source + `,target=/opt/lib"],"workspaceFolder":"/workspace"}`
	}
	fingerprint := func(root, source string) string {
		return codec.Candidate(ready(root, "5", mount(source)), "1000", "2000").Fingerprint
	}
	for name, source := range map[string]string{
		"name continued by a plus":    "{root}+secrets",
		"name continued by a tilde":   "{root}~old",
		"parent then sibling":         "{root}/../sibling",
		"parent at the end":           "{root}/..",
		"deeper parents leave":        "{root}/src/../../sibling",
		"parent beside a dot segment": "{root}/./../sibling",
	} {
		if fingerprint("/work/a/project", source) == fingerprint("/work/b/project", source) {
			t.Errorf("%s: two clones share a fingerprint for a path outside the root", name)
		}
	}
	for name, source := range map[string]string{
		"the root":             "{root}",
		"a subpath":            "{root}/src/lib",
		"a subpath with a dot": "{root}/src/./lib",
		"parent inside":        "{root}/src/../lib",
		"a trailing slash":     "{root}/",
		"a hidden name":        "{root}/..cache/tool",
	} {
		if a, b := fingerprint("/work/a/project", source), fingerprint("/work/b/project", source); a != b {
			t.Errorf("%s: two clones differ for a path inside the root", name)
		}
	}
}

// The source of a mount is one whole path to the end of its field: a string mount's comma separated
// source or src field, quoted as the mount's CSV may quote it, or an object mount's source or src.
// Commas, spaces and parentheses inside it do not end the path before a parent component, and a
// name that merely continues the root stays literal (ID-APPROVAL-115).
func TestAMountSourceIsOneWholePathToTheEndOfItsField(t *testing.T) {
	codec := JSON{}
	text := func(mount string) string { // a string mount, as the merged configuration spells it
		quoted, _ := json.Marshal(mount)
		return `{"mounts":[` + string(quoted) + `],"workspaceFolder":"/workspace"}`
	}
	object := func(mount string) string { return `{"mounts":[` + mount + `],"workspaceFolder":"/workspace"}` }
	fingerprint := func(root, configuration string) string {
		return codec.Candidate(ready(root, "5", configuration), "1000", "2000").Fingerprint
	}
	for name, configuration := range map[string]string{
		"a space before a parent":         text("type=bind,source={root}/a b/../../x,target=/t"),
		"parentheses before a parent":     text("type=bind,source={root}/a (b)/../../x,target=/t"),
		"a quoted comma continuing":       text(`type=bind,"source={root},x",target=/t`),
		"a quoted comma before a parent":  text(`type=bind,"source={root}/a,b/../../x",target=/t`),
		"src with a space before parent":  text("type=bind,src={root}/a b/../../x,target=/t"),
		"an object sibling by a comma":    object(`{"type":"bind","source":"{root},sibling","target":"/t"}`),
		"an object comma before a parent": object(`{"type":"bind","source":"{root}/a,b/../../x","target":"/t"}`),
		"an object src with a space":      object(`{"src":"{root}/a b/../../x","target":"/t"}`),
	} {
		if fingerprint("/work/a/project", configuration) == fingerprint("/work/b/project", configuration) {
			t.Errorf("%s: two clones share a fingerprint for a source outside the root", name)
		}
	}
	for name, configuration := range map[string]string{
		"a space below":             text("type=bind,source={root}/a b/c,target=/t"),
		"parentheses below":         text("type=bind,source={root}/a (b)/c,target=/t"),
		"a quoted comma below":      text(`type=bind,"source={root}/a,b/c",target=/t`),
		"an object comma below":     object(`{"type":"bind","source":"{root}/a,b/c","target":"/t"}`),
		"an object root":            object(`{"type":"bind","source":"{root}","target":"/workspace"}`),
		"a parent that stays below": text("type=bind,source={root}/a b/../c,target=/t"),
	} {
		if a, b := fingerprint("/work/a/project", configuration), fingerprint("/work/b/project", configuration); a != b {
			t.Errorf("%s: two clones differ for a source inside the root", name)
		}
	}
	a := codec.Candidate(ready("/work/a/project", "5", text(`type=bind,"source={root}/a,b/c",target=/t`)), "1000", "2000")
	if !strings.Contains(a.Canonical, `\"source=\u003ccheckout root\u003e/a,b/c\"`) {
		t.Errorf("the quoted field lost its spelling:\n%s", a.Canonical)
	}
}

// Each field of a mount string keeps its spelling, quotes included, and a mount the CSV reader cannot
// split by field, or that is not a string or an object, is replaced as plain text.
func TestMountTextKeepsItsFieldSpellingAndFallsBackToPlainText(t *testing.T) {
	codec := JSON{}
	root := "/work/a/project"
	for name, tc := range map[string]struct{ mount, want string }{
		"unquoted":                   {`"type=bind,source={root}/src/lib,target=/opt/lib"`, `"type=bind,source=<root>/src/lib,target=/opt/lib"`},
		"optional quotes kept":       {`"type=bind,\"source={root}/src/lib\",target=/opt/lib"`, `"type=bind,\"source=<root>/src/lib\",target=/opt/lib"`},
		"quoted other fields":        {`"\"type=bind\",src={root},\"target=/workspace\""`, `"\"type=bind\",src=<root>,\"target=<workspace>\""`},
		"quoted outside is kept":     {`"type=bind,\"source={root},x\",target=/t"`, `"type=bind,\"source=` + root + `,x\",target=/t"`},
		"outside unquoted is kept":   {`"type=bind,source=/etc/x,target=/t"`, `"type=bind,source=/etc/x,target=/t"`},
		"a line break":               {`"type=bind\nsource={root}"`, `"type=bind\nsource=<root>"`},
		"an empty mount":             {`""`, `""`},
		"a quote closing early":      {`"\"source={root}/a\"x"`, `"\"source=<root>/a\"x"`},
		"an open quote":              {`"type=bind,\"source={root}/a,target={root}/b"`, `"type=bind,\"source=<root>/a,target=<root>/b"`},
		"the root twice in a source": {`"type=bind,\"source={root}/a,{root}/b\",target=/t"`, `"type=bind,\"source=<root>/a,` + root + `/b\",target=/t"`},
		"a number":                   {`5`, `5`},
		"a nested list":              {`["source={root}/a",{"src":"{root}/b"}]`, `["source=<root>/a",{"src":"<root>/b"}]`},
	} {
		configuration := `{"mounts":[` + tc.mount + `],"workspaceFolder":"/workspace"}`
		var got struct {
			Devcontainer struct {
				Configuration struct{ Mounts json.RawMessage }
			}
		}
		c := codec.Candidate(ready(root, "5", configuration), "1000", "2000")
		if err := json.Unmarshal([]byte(c.Canonical), &got); err != nil {
			t.Fatal(err)
		}
		want := strings.NewReplacer("<root>", "<checkout root>", "<workspace>", "<workspace folder>").Replace(tc.want)
		text := strings.NewReplacer(`\u003c`, "<", `\u003e`, ">").Replace(string(got.Devcontainer.Configuration.Mounts))
		if text != "["+want+"]" {
			t.Errorf("%s: mounts %s, want [%s]", name, text, want)
		}
	}
}

// The root and the workspace folder are found in the text as it was written, never in the text the
// root's token already replaced: with the workspace folder /app, a path {root}/app keeps its subpath.
func TestAWorkspaceFolderNamedLikeASubpathOfTheRootKeepsTheSubpath(t *testing.T) {
	codec := JSON{}
	root := "/work/a/project"
	configuration := `{"workspaceFolder":"/app","mounts":["type=bind,source={root}/app,target=/app",` +
		`{"type":"bind","source":"{root}/app","target":"/app/data"}],` +
		`"containerEnv":{"HERE":"{root}/app/x","THERE":"/app/y","BOTH":"{root}/app /app","PLAIN":"{root}/app"}}`
	result := ready(root, "5", configuration)
	result.Manifest.Effective.WorkspaceFolder = "/app"
	c := codec.Candidate(result, "1000", "2000")
	var got struct {
		Devcontainer struct {
			Configuration struct {
				WorkspaceFolder string
				Mounts          []any
				ContainerEnv    map[string]string
			}
		}
	}
	if err := json.Unmarshal([]byte(c.Canonical), &got); err != nil {
		t.Fatal(err)
	}
	configured := got.Devcontainer.Configuration
	mount, _ := configured.Mounts[1].(map[string]any)
	for name, pair := range map[string][2]string{
		"workspace folder":  {configured.WorkspaceFolder, "<workspace folder>"},
		"string mount":      {fmt.Sprint(configured.Mounts[0]), "type=bind,source=<checkout root>/app,target=<workspace folder>"},
		"object source":     {fmt.Sprint(mount["source"]), "<checkout root>/app"},
		"object target":     {fmt.Sprint(mount["target"]), "<workspace folder>/data"},
		"subpath of root":   {configured.ContainerEnv["HERE"], "<checkout root>/app/x"},
		"workspace subpath": {configured.ContainerEnv["THERE"], "<workspace folder>/y"},
		"both in one text":  {configured.ContainerEnv["BOTH"], "<checkout root>/app <workspace folder>"},
		"root subpath only": {configured.ContainerEnv["PLAIN"], "<checkout root>/app"},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s: %q, want %q", name, pair[0], pair[1])
		}
	}
}

// A delimiter that opens the remainder ends the path at once: a parent component after it is no part of it.
func TestStaysBelowStopsAtADelimiterThatOpensTheRemainder(t *testing.T) {
	for rest, want := range map[string]bool{
		" /../../x":   true,
		",/../x":      true,
		"/a/../../x":  false,
		"/a b/../..":  true,
		"/a/b/../..":  true,
		"/a/b/../../": true,
		"/..":         false,
	} {
		if got := staysBelow(rest); got != want {
			t.Errorf("staysBelow(%q) = %v, want %v", rest, got, want)
		}
	}
}

// A configuration text that is not JSON is bound as written, and schema, record and frozen input are
// refused or accepted by their own schema's rule about the checkout.
func TestAConfigurationThatIsNotJSONIsKeptAsWrittenAndSchemasHaveTheirOwnCheckoutRule(t *testing.T) {
	if got := string(location(`{"a":`, "/r", "/w")); got != `{"a":` {
		t.Errorf("location changed a text that is not JSON: %q", got)
	}
	codec := JSON{}
	current := codec.Candidate(ready("/work/a/project", "5", "{}"), "1000", "2000")
	var s settings
	if err := json.Unmarshal([]byte(current.Canonical), &s); err != nil {
		t.Fatal(err)
	}
	s.Schema = 3
	if _, failure := codec.Decode(current, codec.Encode(port.Record{Candidate: candidate(s, current.Project, ""), Generation: "1"})); failure != "state.invalid" {
		t.Error("a record of an unknown schema was accepted")
	}
	s.Schema, s.Checkout = 1, &checkout{"/work/a/project", "5", "51", "5", "52"}
	key := project("1000", *s.Checkout)
	old := candidate(s, key, "/work/a/project")
	frozen := port.Frozen{Project: key, Generation: "2", Fingerprint: old.Fingerprint, Settings: old.Canonical}
	frozen.Checkout.Root = "/work/a/project"
	got, failure := codec.FrozenRecord(frozen)
	if failure != "" || got.Candidate != old || got.Generation != "2" {
		t.Errorf("frozen input of a schema 1 record named by its own checkout was refused or changed: %s %#v", failure, got)
	}
}
