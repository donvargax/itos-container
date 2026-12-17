package canonical

import (
	"encoding/json"
	"reflect"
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

// Each literal bracket before a token's name, or before a place that becomes a token, is written twice,
// so the run of a real token is odd and the run before a literal name is even: a literal bracket
// before the checkout path never shares settings with the text of the token.
func TestALiteralTokenIsNotTheLocationItLooksLike(t *testing.T) {
	for in, want := range map[string]string{
		"/r/x":                     "<checkout root>/x",
		"<checkout root>/x":        "<<checkout root>/x",
		"<<checkout root>>":        "<<<<checkout root>>",
		"<workspace folder>":       "<<workspace folder>",
		"a <b and <c":              "a <b and <c",
		"/r/x <checkout root> /w":  "<checkout root>/x <<checkout root> <workspace folder>",
		"<checkout":                "<checkout",
		"<":                        "<",
		"/r<checkout root>":        "<checkout root><<checkout root>",
		"<<<workspace folder>/r/y": "<<<<<<workspace folder><checkout root>/y",
		"</r/x":                    "<<<checkout root>/x",
		"<<</r":                    "<<<<<<<checkout root>",
		"/r<</w":                   "<checkout root><<<<<workspace folder>",
	} {
		if got := replacePaths(in, "/r", "/w"); got != want && in != "/r/x <checkout root> /w" {
			t.Errorf("replacePaths(%q) = %q, want %q", in, got, want)
		}
	}
	if got := replacePaths("/r/x <checkout root> /w", "/r", "/w"); got != "<checkout root>/x <<checkout root> <workspace folder>" {
		t.Errorf("a root, a literal and a workspace folder together: %q", got)
	}
	if got := sourceToken("/r/<checkout root>/y", "/r", "/w"); got != "<checkout root>/<<checkout root>/y" {
		t.Errorf("a literal token below the root: %q", got)
	}
	a := string(location(`{"containerEnv":{"A":"/r"}}`, "/r", "/w"))
	b := string(location(`{"containerEnv":{"A":"<checkout root>"}}`, "/r", "/w"))
	if a == b {
		t.Errorf("the root and the text of its token share settings: %s", a)
	}
}

// A source of a run argument is the whole of its field, the way a mount's is: a space or a
// parenthesis in it never ends it before a parent component, a quoted field keeps its commas, and
// the flag's value may be the next argument.
func TestARunArgumentSourceIsOneWholePathToTheEndOfItsField(t *testing.T) {
	for _, row := range []struct{ in, want string }{
		{`["--mount=type=bind,source=/r/a b/../../x,target=/t"]`, `["--mount=type=bind,source=/r/a b/../../x,target=/t"]`},
		{`["--mount=type=bind,source=/r/a b/c,target=/t"]`, `["--mount=type=bind,source=<checkout root>/a b/c,target=/t"]`},
		{`["--mount","type=bind,\"source=/r/a,b/../../x\",target=/t"]`, `["--mount","type=bind,\"source=/r/a,b/../../x\",target=/t"]`},
		{`["--volume=/r/a (b)/../../x:/t"]`, `["--volume=/r/a (b)/../../x:/t"]`},
		{`["--volume=/r/a (b)/c:/w/d:ro"]`, `["--volume=<checkout root>/a (b)/c:<workspace folder>/d:ro"]`},
		{`["-v","/r/a b/c:/t"]`, `["-v","<checkout root>/a b/c:/t"]`},
		{`["-v=/r:/t"]`, `["-v=<checkout root>:/t"]`},
		{`["--volume=/r/x"]`, `["--volume=<checkout root>/x"]`},
		{`["--volume", 5, "--mount", "--rm", "--env=A=/r/a b/../../x"]`, `["--volume",5,"--mount","--rm","--env=A=<checkout root>/a b/../../x"]`},
		{`["--label=/r","--mount"]`, `["--label=<checkout root>","--mount"]`},
	} {
		var got map[string]any
		if err := json.Unmarshal(location(`{"runArgs":`+row.in+`}`, "/r", "/w"), &got); err != nil {
			t.Fatal(err)
		}
		if g, _ := json.Marshal(got["runArgs"]); string(g) != compact(t, row.want) {
			t.Errorf("%s became %s, want %s", row.in, g, row.want)
		}
	}
}

func compact(t *testing.T, text string) string {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(value)
	return string(out)
}

// An env file that lies where its spelling names has no entry; one that leads elsewhere has one under
// its own spelling, with ".." kept, and clones with the same links share the fingerprint while another
// place, or another spelling of the same name, does not.
func TestAnEnvFileIsBoundByItsOwnSpellingAndWhereItLeads(t *testing.T) {
	codec := JSON{}
	candidate := func(root string, files ...readiness.MountSource) port.Candidate {
		r := ready(root, "5", sharedMount)
		r.Devcontainer.EnvFiles = files
		return codec.Candidate(r, "1000", "2000")
	}
	plain := candidate("/work/a/project")
	if strings.Contains(plain.Canonical, "envFiles") {
		t.Fatalf("an env file where its spelling names it has an entry:\n%s", plain.Canonical)
	}
	one := readiness.MountSource{Source: "shared/../config", Resolved: "/srv/one/config"}
	a, b := candidate("/work/a/project", one), candidate("/work/b/project", one)
	if a.Fingerprint != b.Fingerprint || !strings.Contains(a.Canonical, `"envFiles":[{"resolved":"/srv/one/config","source":"shared/../config"}]`) {
		t.Errorf("clones with one link share no entry:\n%s\n%s", a.Canonical, b.Canonical)
	}
	for name, other := range map[string]port.Candidate{
		"no entry":         plain,
		"another place":    candidate("/work/a/project", readiness.MountSource{Source: "shared/../config", Resolved: "/srv/two/config"}),
		"another spelling": candidate("/work/a/project", readiness.MountSource{Source: "config", Resolved: "/srv/one/config"}),
		"a mount's entry": func() port.Candidate {
			r := ready("/work/a/project", "5", sharedMount)
			r.Devcontainer.MountSources = []readiness.MountSource{one}
			return codec.Candidate(r, "1000", "2000")
		}(),
	} {
		if other.Fingerprint == a.Fingerprint {
			t.Errorf("%s keeps the fingerprint of the entry for shared/../config", name)
		}
	}
	two := candidate("/work/a/project", readiness.MountSource{Source: "z", Resolved: "q"}, readiness.MountSource{Source: "/h/a", Resolved: "/q"})
	if !strings.Contains(two.Canonical, `[{"resolved":"/q","source":"/h/a"},{"resolved":"q","source":"z"}]`) {
		t.Errorf("the entries are not in the order of their source:\n%s", two.Canonical)
	}
}

func TestARecordHoldsEnvFilesOnlyInTheShapeTheProductWritesThem(t *testing.T) {
	codec := JSON{}
	current := codec.Candidate(ready("/work/a/project", "5", sharedMount), "1000", "2000")
	with := func(files []mountSource, schema int) string {
		var s settings
		if err := json.Unmarshal([]byte(current.Canonical), &s); err != nil {
			t.Fatal(err)
		}
		s.Schema = schema
		root := ""
		if schema == 1 {
			s.Checkout = &checkout{"/work/a/project", "5", "51", "5", "52"}
			root = s.Checkout.Root
		}
		s.Devcontainer.EnvFiles = files
		built := candidate(s, current.Project, root)
		_, failure := codec.Decode(built, codec.Encode(port.Record{Candidate: built, Generation: "1"}))
		return string(failure)
	}
	if failure := with([]mountSource{{"/h/link.env", "/srv/real.env"}, {"a/../b", "c"}, {"shared", "/srv/host"}}, 2); failure != "" {
		t.Errorf("entries in the product's shape were refused: %q", failure)
	}
	for name, files := range map[string][]mountSource{
		"the source is its own place": {{"a", "a"}},
		"a source leaving the root":   {{"../a", "b"}},
		"an empty source":             {{"", "c"}},
		"an unclean place":            {{"a", "b/../c"}},
		"a place leaving the root":    {{"a", "../c"}},
		"an empty place":              {{"a", ""}},
		"entries out of order":        {{"b", "x"}, {"a", "y"}},
		"one source twice":            {{"a", "x"}, {"a", "y"}},
	} {
		if failure := with(files, 2); failure != "state.invalid" {
			t.Errorf("%s was accepted: %q", name, failure)
		}
	}
	if failure := with([]mountSource{{"a", "b"}}, 1); failure != "state.invalid" {
		t.Errorf("a schema 1 record holding env files was accepted: %q", failure)
	}
}

// A host place a run argument hands the docker client or the engine is one whole path to the end of
// its field, as an env file's is, so a root inside it is a token only where the whole path stays below
// it: the device before its first colon, a socket address by the path of its URL, the device of a local
// volume, the profile of a seccomp option in both spellings, the label file; what names no place is read
// as any text.
func TestRunArgumentsHoldTheirHostPlacesAsWholePaths(t *testing.T) {
	const root = "/work/a/project"
	for _, test := range []struct{ in, want []any }{
		{[]any{"--label-file=" + root + "/a b/x", "--label-file", root + "/../x y"}, []any{"--label-file=<checkout root>/a b/x", "--label-file", root + "/../x y"}},
		{[]any{"--security-opt=seccomp=" + root + "/p s.json", "--security-opt", "seccomp:" + root + "/p s.json", "--security-opt=seccomp=unconfined", "--security-opt=apparmor=" + root + "/x"},
			[]any{"--security-opt=seccomp=<checkout root>/p s.json", "--security-opt", "seccomp:<checkout root>/p s.json", "--security-opt=seccomp=unconfined", "--security-opt=apparmor=<checkout root>/x"}},
		{[]any{"--device=" + root + "/d x:" + root + "/in:rw", "--device", root + "/d x", "--device=vendor.example/" + root + "=0", "--device=" + root + "/../d:r"},
			[]any{"--device=<checkout root>/d x:<checkout root>/in:rw", "--device", "<checkout root>/d x", "--device=vendor.example/" + root + "=0", "--device=" + root + "/../d:r"}},
		{[]any{"--blkio-weight-device=" + root + "/d e:100", "--device-write-iops", root + "/../d:5", "--device-read-bps=" + root},
			[]any{"--blkio-weight-device=<checkout root>/d e:100", "--device-write-iops", root + "/../d:5", "--device-read-bps=<checkout root>"}},
		{[]any{"--log-opt=splunk-capath=" + root + "/c a", "--log-opt", "syslog-address=UNIX://" + root + "/s%20x?q=1#f", "--log-opt=syslog-address=unix:" + root + "/s", "--log-opt=fluentd-address=unix:" + root + "/s", "--log-opt=tag=" + root + "/s", "--log-opt=syslog-address=tcp://h"},
			[]any{"--log-opt=splunk-capath=<checkout root>/c a", "--log-opt", "syslog-address=UNIX://<checkout root>/s%20x?q=1#f", "--log-opt=syslog-address=unix:<checkout root>/s", "--log-opt=fluentd-address=unix:<checkout root>/s", "--log-opt=tag=<checkout root>/s", "--log-opt=syslog-address=tcp://h"}},
		{[]any{"--mount=type=volume,volume-opt=device=" + root + "/d e,VOLUME-OPT=device=" + root + "/f,volume-opt=device=rel/" + root + ",volume-opt=o=bind", `--mount="type=volume,volume-opt=device=` + root + `/q"`},
			[]any{"--mount=type=volume,volume-opt=device=<checkout root>/d e,VOLUME-OPT=device=<checkout root>/f,volume-opt=device=rel/" + root + ",volume-opt=o=bind", `--mount="type=volume,volume-opt=device=<checkout root>/q"`}},
	} {
		got := runArgsTokens(append([]any{}, test.in...), root, "")
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("%q:\n got %q\nwant %q", test.in, got, test.want)
		}
	}
}

// The device of a local volume's option in a quoted field is written back in quotes with its own
// quotes doubled, a field whose quotes do not close it cleanly is replaced as plain text, and a socket
// address with an authority and no path is no place.
func TestRunArgumentsKeepTheQuotingOfAVolumeDeviceField(t *testing.T) {
	const root = "/work/a/project"
	for _, test := range []struct{ in, want string }{
		{`--mount=type=volume,"volume-opt=device=` + root + `/d e",x=1`, `--mount=type=volume,"volume-opt=device=<checkout root>/d e",x=1`},
		{`--mount=type=volume,"volume-opt=device=` + root + `/d""e"`, `--mount=type=volume,"volume-opt=device=<checkout root>/d""e"`},
		{`--mount=type=volume,"volume-opt=device=` + root + `/d"x`, `--mount=type=volume,"volume-opt=device=<checkout root>/d"x`},
		{`--mount=type=volume,volume-opt=device=` + root + `/d`, `--mount=type=volume,volume-opt=device=<checkout root>/d`},
		{`--log-opt=syslog-address=unix://host`, `--log-opt=syslog-address=unix://host`},
		{`--log-opt=syslog-address=unix://host?x=` + root, `--log-opt=syslog-address=unix://host?x=<checkout root>`},
		{`--log-opt=syslog-address=unix:rel`, `--log-opt=syslog-address=unix:rel`},
	} {
		got := runArgsTokens([]any{test.in}, root, "")
		if !reflect.DeepEqual(got, []any{test.want}) {
			t.Errorf("%q:\n got %q\nwant %q", test.in, got[0], test.want)
		}
	}
}
