//go:build unix

package devcontainer

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyABindSourceWhoseLinksLeadElsewhereHasAnEntry(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	host, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"plain", "src/lib", "src/other", "deep/real"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link(t, "src/lib", filepath.Join(root, "inTree"))
	link(t, host, filepath.Join(root, "outside"))
	link(t, "deep", filepath.Join(root, "parent"))
	link(t, host, filepath.Join(root, "gone"))
	link(t, filepath.Join(root, "src"), filepath.Join(root, "absolute"))
	merged := map[string]any{
		"mounts": []any{
			"type=bind,source=" + root + "/plain,target=/a",
			"type=bind,source=" + root + "/inTree,target=/b",
			map[string]any{"type": "bind", "src": root + "/outside", "target": "/c"},
			"type=bind,source=" + host + ",target=/explicit",
			"type=bind,\"source=" + root + "/parent/real\",target=/d",
			"type=volume,source=named,target=/v",
			"type=bind,source=" + root + "/../up,target=/e",
			"type=bind,source=" + root + "/gone/missing/child,target=/f",
			"type=bind,source=" + root + "/inTree,target=/again",
			"type=bind,source=" + root + "//outside/./sub/../sub/,target=/spelled",
			"type=bind,source=" + root + "/,target=/root",
			"not a mount",
			"type=bind,\"source=",
			5,
		},
		"workspaceMount": "type=bind,src=" + root + "/absolute,target=/w",
		"runArgs": []any{
			"--mount=type=bind,source=" + root + "/outside/sub,target=/g",
			"--mount", "type=bind,source=" + root + "/src/other,target=/h",
			"--volume=" + root + "/parent:/i",
			"-v", root + "/plain:/j",
			"--mount",
			"--rm", 7,
		},
	}
	want := []port.MountSource{
		{Source: "absolute", Resolved: "src"},
		{Source: "gone/missing/child", Resolved: host + "/missing/child"},
		{Source: "inTree", Resolved: "src/lib"},
		{Source: "outside", Resolved: host},
		{Source: "outside/sub", Resolved: host + "/sub"},
		{Source: "parent", Resolved: "deep"},
		{Source: "parent/real", Resolved: "deep/real"},
	}
	if got := mountSources(root, merged); !reflect.DeepEqual(got, want) {
		t.Errorf("mount sources:\n got %v\nwant %v", got, want)
	}
	if got := mountSources(filepath.Join(root, "absent"), merged); got != nil {
		t.Errorf("a root that does not exist has mount sources %v", got)
	}
	if got := mountSources(root, map[string]any{}); got != nil {
		t.Errorf("a configuration with no mount has mount sources %v", got)
	}
}

func TestAPathNoParentExistsForIsKeptAsWritten(t *testing.T) {
	if got := resolve("/absent-slice-102/x/y"); got != "/absent-slice-102/x/y" {
		t.Errorf("a path with no existing parent resolves to %q", got)
	}
}

func TestReadReportsTheBindSourcesTheMergedConfigurationRedirects(t *testing.T) {
	req := request(t)
	if err := os.MkdirAll(filepath.Join(req.Root, "src"), 0o700); err != nil {
		t.Fatal(err)
	}
	link(t, "src", filepath.Join(req.Root, "shared"))
	c, _ := cli(t, print(`{"mergedConfiguration":{"mounts":["type=bind,source=`+req.Root+`/shared,target=/opt/shared"]}}`))
	got, issue := c.Read(req)
	if issue.Kind != port.None {
		t.Fatalf("issue %+v", issue)
	}
	if want := []port.MountSource{{Source: "shared", Resolved: "src"}}; !reflect.DeepEqual(got.MountSources, want) {
		t.Errorf("mount sources %v, want %v", got.MountSources, want)
	}
}

// A link whose destination does not exist leads to that destination, as the engine will once it
// does: the missing part below the last place that exists is kept, a relative destination is read
// from the folder of the link, and links and ".." along the way are followed.
func TestALinkToAPlaceThatDoesNotExistLeadsToThatPlace(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"real/inner", "other"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link(t, root+"/absent/dir", filepath.Join(root, "absolute"))
	link(t, "gone/dir", filepath.Join(root, "relative"))
	link(t, "../other/./gone", filepath.Join(root, "real/inner/up"))
	link(t, "real", filepath.Join(root, "via"))
	link(t, "loop", filepath.Join(root, "loop"))
	link(t, "absolute", filepath.Join(root, "chain"))
	for in, want := range map[string]string{
		"absolute":              root + "/absent/dir",
		"absolute/child/deeper": root + "/absent/dir/child/deeper",
		"relative":              root + "/gone/dir",
		"via/inner/up":          root + "/real/other/gone",
		"chain":                 root + "/absent/dir",
		"missing/../x":          root + "/x",
		"real/./inner/..":       root + "/real",
		"real//inner":           root + "/real/inner",
		"loop/x":                root + "/loop/x",
	} {
		if got := resolve(filepath.Join(root, in)); got != want {
			t.Errorf("resolve(%s) = %s, want %s", in, got, want)
		}
	}
	if got := resolve(root + "/real/inner/./.."); got != root+"/real" {
		t.Errorf("dot components of an existing path: %s", got)
	}
	merged := map[string]any{"mounts": []any{"type=bind,source=" + root + "/absolute/child,target=/a", "type=bind,source=" + root + "/relative,target=/b"}}
	want := []port.MountSource{{Source: "absolute/child", Resolved: "absent/dir/child"}, {Source: "relative", Resolved: "gone/dir"}}
	if got := mountSources(root, merged); !reflect.DeepEqual(got, want) {
		t.Errorf("mount sources:\n got %v\nwant %v", got, want)
	}
}

// An empty mount text and a text the reader cannot read hold no source and are skipped.
func TestAMountTextWithNoFieldsHoldsNoBindSource(t *testing.T) {
	merged := map[string]any{"mounts": []any{"", "type=bind,source=/a,target=/t"}}
	if got := bindSources(merged); !reflect.DeepEqual(got, []string{"/a"}) {
		t.Errorf("sources %v, want [/a]", got)
	}
	if got := bindSources(map[string]any{"mounts": []any{""}}); len(got) != 0 {
		t.Errorf("sources %v, want none", got)
	}
}

// The file of an --env-file, joined by "=" or as the next argument, is bound where the engine reads it,
// by its own spelling: ".." after a link leaves the folder the link leads to (where a mount's source
// is cleaned first), so "shared/../config" and "config" are two files with two entries, a mount never
// takes the place of a file, a link out of the checkout and an absolute file that is a link lead to
// their real place, and a relative spelling is read from "/". A file that lies where its spelling
// names has no entry.
func TestAnEnvFileIsBoundWhereTheEngineReadsItByItsOwnSpelling(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	host, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root + "/plain", root + "/src/lib", host + "/deep", host + "/other"} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link(t, host+"/secret.env", root+"/out.env")
	link(t, host+"/deep", root+"/shared")
	link(t, "src/lib", root+"/in")
	link(t, host+"/other/real.env", host+"/ext.env")
	link(t, "src/real.env", root+"/..local.env")
	merged := map[string]any{
		"mounts": []any{"type=bind,source=" + root + "/config,target=/c"},
		"runArgs": []any{
			"--env-file=" + root + "/out.env",
			"--env-file=" + root + "//out.env",
			"--env-file=" + root + "/..local.env",
			"--env-file", root + "/plain/a.env",
			"--env-file=" + root + "/shared/../config",
			"--env-file", root + "/config",
			"--env-file=" + root + "/in/../c.env",
			"--env-file", host + "/ext.env",
			"--env-file=" + host + "/deep/plain.env",
			"--env-file=" + root + "/plain/../../escape.env",
			"--env-file=relative.env",
			"--env-file", "--rm",
			"--env-file",
		},
	}
	want := []port.MountSource{
		{Source: "..local.env", Resolved: "src/real.env"},
		{Source: host + "/ext.env", Resolved: host + "/other/real.env"},
		{Source: "in/../c.env", Resolved: "src/c.env"},
		{Source: "out.env", Resolved: host + "/secret.env"},
		{Source: "shared/../config", Resolved: host + "/config"},
	}
	if got := envFiles(root, merged); !reflect.DeepEqual(got, want) {
		t.Errorf("env files:\n got %v\nwant %v", got, want)
	}
	if got := mountSources(root, merged); got != nil {
		t.Errorf("a mount that lies where it is written, beside the env files, has mount sources %v", got)
	}
	if got := envFiles(filepath.Join(root, "absent"), merged); got != nil {
		t.Errorf("a root that does not exist has env files %v", got)
	}
}

// A device, a socket address and the device of a local volume are held as the places the engine reads
// them at: a device alone or with its permissions as the docker client cleans it, beside a place in the
// container as written, a socket path decoded, and each by where its links lead.
func TestAHostPlaceOfARunArgumentIsBoundWhereItLeads(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	host, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root + "/src", host + "/a", host + "/b"} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link(t, host+"/a", root+"/shared")
	link(t, host+"/b", root+"/other")
	merged := map[string]any{"runArgs": []any{
		"--device=" + root + "/src/../shared", // cleaned: the folder src/.. is the root, so shared is the link
		"--device", root + "/shared/../x:r",   // cleaned the same way before the engine reads it
		"--device=" + root + "/shared/../y:/dev/y",
		"--device-read-bps=" + root + "/other:1mb",
		"--log-opt=syslog-address=unix://" + root + "/sh%61red?x#y",
		"--log-opt", "fluentd-address=UNIX://" + root + "/other",
		"--mount=type=volume,source=v,volume-opt=device=" + root + "/other",
		"--security-opt", "seccomp:" + root + "/other",
		"--device=vendor.example/class=0",
	}}
	want := []port.MountSource{
		{Source: "other", Resolved: host + "/b"},
		{Source: "shared", Resolved: host + "/a"},
		{Source: "shared/../y", Resolved: host + "/y"},
	}
	if got := envFiles(root, merged); !reflect.DeepEqual(got, want) {
		t.Errorf("host places:\n got %v\nwant %v", got, want)
	}
}
