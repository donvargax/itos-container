package domain

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

// A source the approval holds no entry for is left as written, the path itself being what was
// approved; one it resolved through a link is written as the place it approved. Only the source
// field of a bind mount changes: a target equal to the source's path, an environment value, a
// label or an option that holds the same text stays as it is.
func TestRedirectChangesOnlyTheSourceOfABindMount(t *testing.T) {
	sources := []port.MountSource{{Source: "shared", Resolved: "src/lib"}, {Source: "shared/deep", Resolved: "/srv/host/deep"}, {Source: "out", Resolved: "/srv/o,ut"}, {Source: "colon", Resolved: "/srv/a:b"}}
	project := map[string]any{
		"image":     "${localWorkspaceFolder}/shared",
		"remoteEnv": map[string]any{"X": "/c/shared"},
		"mounts": []any{
			"type=bind,source=${localWorkspaceFolder}/shared,target=/c/shared",
			"type=bind,source=/c/shared,target=/c/shared,readonly",
			"type=bind,src=/c/./x/../shared/,dst=/b",
			map[string]any{"type": "bind", "source": "${localWorkspaceFolder}/shared/deep", "target": "/c/shared/deep", "label": "/c/shared"},
			map[string]any{"type": "bind", "src": "/c/shared", "target": "/c/shared"},
			"type=bind,source=${localWorkspaceFolder}/shared2,target=/d",
			"type=bind,source=/x/c/shared,target=/e",
			"type=bind,source=/c/shared/sub,target=/f",
			"type=bind,source=/c/../shared,target=/g",
			`type=bind,"source=/c/out",target="/c/out,x"`,
			`type=bind,source=/c/colon,target=/h`,
			"type=bind,source=/c/shared,",
			"",
			3,
		},
		"runArgs": []any{
			"--env=ROOT=/c/shared", "--label=a=/c/shared", "--env", "/c/shared",
			"--mount=type=bind,source=/c/shared,target=/c/shared",
			"--mount", "type=bind,source=${localWorkspaceFolder}/out,target=/i",
			"--volume=/c/shared:/c/shared:ro", "-v", "/c/out/x:/j", "-v=/c/shared:/k",
			"--volume=/c/colon:/l", "--volume=/c/shared", "--mount", 5, "--rm", 7,
		},
		"workspaceMount": "type=bind,source=/c/shared,target=/c/shared",
	}
	want := map[string]any{
		"image":     "${localWorkspaceFolder}/shared",
		"remoteEnv": map[string]any{"X": "/c/shared"},
		"mounts": []any{
			"type=bind,source=/c/src/lib,target=/c/shared",
			"type=bind,source=/c/src/lib,target=/c/shared,readonly",
			"type=bind,src=/c/src/lib,dst=/b",
			map[string]any{"type": "bind", "source": "/srv/host/deep", "target": "/c/shared/deep", "label": "/c/shared"},
			map[string]any{"type": "bind", "src": "/c/src/lib", "target": "/c/shared"},
			"type=bind,source=${localWorkspaceFolder}/shared2,target=/d",
			"type=bind,source=/x/c/shared,target=/e",
			"type=bind,source=/c/shared/sub,target=/f",
			"type=bind,source=/c/../shared,target=/g",
			`type=bind,"source=/srv/o,ut",target="/c/out,x"`,
			`type=bind,source=/srv/a:b,target=/h`,
			"type=bind,source=/c/src/lib,",
			"",
			3,
		},
		"runArgs": []any{
			"--env=ROOT=/c/shared", "--label=a=/c/shared", "--env", "/c/shared",
			"--mount=type=bind,source=/c/src/lib,target=/c/shared",
			"--mount", `type=bind,"source=/srv/o,ut",target=/i`,
			"--volume=/c/src/lib:/c/shared:ro", "-v", "/c/out/x:/j", "-v=/c/src/lib:/k",
			"--mount=type=bind,source=/srv/a:b,target=/l", "--volume=/c/shared", "--mount", 5, "--rm", 7,
		},
		"workspaceMount": "type=bind,source=/c/src/lib,target=/c/shared",
	}
	got := redirect(project, "/c", sources, nil)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("redirected:\n got %#v\nwant %#v", got, want)
	}
	if project["mounts"].([]any)[0] != "type=bind,source=${localWorkspaceFolder}/shared,target=/c/shared" || project["runArgs"].([]any)[4] != "--mount=type=bind,source=/c/shared,target=/c/shared" {
		t.Error("the approved project was changed in place")
	}
	if same := redirect(project, "/c", nil, nil); !reflect.DeepEqual(same, project) {
		t.Errorf("no entries changed the project: %v", same)
	}
	if kept := redirect(map[string]any{"image": "x"}, "/c", sources, nil); !reflect.DeepEqual(kept, map[string]any{"image": "x"}) {
		t.Errorf("a project with no mount changed: %v", kept)
	}
}

// A quoted field keeps its commas, a doubled quote is one quote, and a quote that does not end the
// field is itself; every field other than the source keeps the way it was written.
func TestRedirectKeepsEachFieldAsWrittenExceptTheSource(t *testing.T) {
	place := func(source string) string {
		if source == "/c/s" {
			return "/n"
		}
		return ""
	}
	for text, want := range map[string]string{
		`type=bind,source=/c/s,target=/t`:        `type=bind,source=/n,target=/t`,
		`"type=bind",  "source=/c/s" ,target=/t`: `"type=bind",  "source=/c/s" ,target=/t`,
		`"type=bind","source=/c/s",target=/t`:    `"type=bind",source=/n,target=/t`,
		`target="a""b,c",source=/c/s`:            `target="a""b,c",source=/n`,
		`target=a"b,source=/c/s,x`:               `target=a"b,source=/n,x`,
		`"target=a"b",source=/c/s`:               `"target=a"b",source=/n`,
		`"source=/c/s`:                           `source=/n`,
		`source=/c/other,target=/c/s`:            `source=/c/other,target=/c/s`,
		`source,target=/c/s,src=/c/s`:            `source,target=/c/s,src=/n`,
		``:                                       ``,
		`,`:                                      `,`,
	} {
		if got, _ := redirectFields(text, place); got != want {
			t.Errorf("redirectFields(%q) = %q, want %q", text, got, want)
		}
	}
	if got := quoted(`a"b`); got != `"a""b"` {
		t.Errorf("quoted a quote: %q", got)
	}
	if got := quoted("a\nb"); got != "\"a\nb\"" {
		t.Errorf("quoted a line break: %q", got)
	}
	if got := quoted("plain"); got != "plain" {
		t.Errorf("quoted plain text: %q", got)
	}
}

func TestCleanRelativeSpellsAPathAsTheInspectionDid(t *testing.T) {
	for in, want := range map[string]string{
		"shared": "shared", "./shared/": "shared", "a//b": "a/b", "a/../b": "b", "a/./b/..": "a",
		"../x": "../x", "a/../../x": "../x", "..": "..", "": "", "../../x": "../../x",
	} {
		if got := cleanRelative(in); got != want {
			t.Errorf("cleanRelative(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestARunMountsTheApprovedPlaceAndLeavesAnyOtherSourceAlone(t *testing.T) {
	r := newRig()
	r.files.PlanValue.Project = map[string]any{"image": "x", "mounts": []any{"type=bind,source=${localWorkspaceFolder}/shared,target=/a", "type=bind,source=/srv/host,target=/h"}}
	r.files.PlanValue.MountSources = []port.MountSource{{Source: "shared", Resolved: "src/lib"}}
	r.run(context.Background(), session.Streams{}, "git")
	mounts, _ := r.files.Written["mounts"].([]any)
	if !reflect.DeepEqual(mounts, []any{"type=bind,source=/checkout/src/lib,target=/a", "type=bind,source=/srv/host,target=/h"}) {
		t.Errorf("mounts %v", mounts)
	}
}

// A volume names its source before the first colon, so a place that holds one is run as the
// equivalent mount with the target and every option a mount can hold; an option with no spelling
// there keeps the volume as written rather than losing the option.
func TestRedirectRunsAVolumeWhosePlaceHoldsAColonAsAMount(t *testing.T) {
	sources := []port.MountSource{{Source: "shared", Resolved: "/srv/a:b"}, {Source: "plain", Resolved: "/srv/plain"}, {Source: "comma", Resolved: "/srv/a:b,c"}}
	for _, row := range []struct {
		args []any
		want []any
	}{
		{[]any{"--volume=/c/shared:/t"}, []any{"--mount=type=bind,source=/srv/a:b,target=/t"}},
		{[]any{"-v", "/c/shared:/t:ro"}, []any{"--mount", "type=bind,source=/srv/a:b,target=/t,readonly"}},
		{[]any{"-v=/c/shared:/t:rw"}, []any{"--mount=type=bind,source=/srv/a:b,target=/t"}},
		{[]any{"--volume", "/c/shared:/t:ro,rshared"}, []any{"--mount", "type=bind,source=/srv/a:b,target=/t,readonly,bind-propagation=rshared"}},
		{[]any{"--volume=/c/shared:/t:cached"}, []any{"--mount=type=bind,source=/srv/a:b,target=/t,consistency=cached"}},
		{[]any{"--volume=/c/comma:/t:slave"}, []any{`--mount=type=bind,"source=/srv/a:b,c",target=/t,bind-propagation=slave`}},
		{[]any{"--volume=/c/shared:/t:unknown"}, []any{"--volume=/c/shared:/t:unknown"}},
		{[]any{"--volume=/c/plain:/t:ro"}, []any{"--volume=/srv/plain:/t:ro"}},
		{[]any{"--volume=/c/shared"}, []any{"--volume=/c/shared"}},
	} {
		got := redirect(map[string]any{"runArgs": row.args}, "/c", sources, nil)["runArgs"]
		if !reflect.DeepEqual(got, row.want) {
			t.Errorf("%v became %v, want %v", row.args, got, row.want)
		}
	}
}

// An object mount is built by the CLI into a string with no quotes, so a place that needs them is
// written as the string of fields; one that does not stays an object.
func TestRedirectWritesAnObjectMountWhoseSourceNeedsQuotingAsAString(t *testing.T) {
	sources := []port.MountSource{{Source: "comma", Resolved: "/srv/a,b"}, {Source: "plain", Resolved: "/srv/p"}, {Source: "quote", Resolved: `/srv/a"b`}}
	got := redirect(map[string]any{"mounts": []any{
		map[string]any{"type": "bind", "source": "/c/comma", "target": "/t"},
		map[string]any{"type": "bind", "src": "/c/quote", "target": "/u"},
		map[string]any{"type": "bind", "source": "/c/plain", "target": "/v"},
	}}, "/c", sources, nil)
	want := []any{`type=bind,"source=/srv/a,b",target=/t`, `type=bind,"source=/srv/a""b",target=/u`, map[string]any{"type": "bind", "source": "/srv/p", "target": "/v"}}
	if !reflect.DeepEqual(got["mounts"], want) {
		t.Errorf("mounts %#v, want %#v", got["mounts"], want)
	}
}

// The CLI keeps the last mount of a target and the configuration's own is last, so a mount of the
// approved merged configuration that holds a redirected source and whose target the file's mounts
// do not hold is added with only its source changed.
func TestRedirectAddsAnInheritedMountOfARedirectedSourceOnceByTarget(t *testing.T) {
	sources := []port.MountSource{{Source: "shared", Resolved: "src/lib"}, {Source: "meta", Resolved: "/srv/m,x"}}
	inherited := []any{
		"type=bind,source=/c/shared,target=/opt/shared,readonly",
		"type=bind,source=/c/shared,target=/opt/file",
		"type=bind,source=/c/plain,target=/opt/plain",
		map[string]any{"type": "bind", "source": "/c/meta", "target": "/opt/meta"},
		"type=bind,source=/c/shared,target=/opt/shared,consistency=cached",
		"type=volume,target=/v",
	}
	project := map[string]any{"image": "x", "mounts": []any{"type=bind,source=/c/shared,target=/opt/file"}}
	got := redirect(project, "/c", sources, inherited)["mounts"]
	want := []any{"type=bind,source=/c/src/lib,target=/opt/file", "type=bind,source=/c/src/lib,target=/opt/shared,readonly", `type=bind,"source=/srv/m,x",target=/opt/meta`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mounts %#v, want %#v", got, want)
	}
	if only := redirect(map[string]any{"image": "x"}, "/c", sources, inherited)["mounts"]; len(only.([]any)) != 3 {
		t.Errorf("a project with no mounts of its own: %#v", only)
	}
	if same := redirect(project, "/c", sources, []any{"type=bind,source=/c/plain,target=/p", 4}); !reflect.DeepEqual(same["mounts"], []any{"type=bind,source=/c/src/lib,target=/opt/file"}) {
		t.Errorf("a mount with no redirected source was added: %#v", same["mounts"])
	}
}

func TestTargetOfAMountIsTheNameTheCLIKnowsItBy(t *testing.T) {
	for _, row := range []struct {
		in   any
		want string
	}{
		{"type=bind,source=/a,target=/t", "/t"}, {"type=bind,src=/a,dst=/d", "/d"}, {`source=/a,"destination=/x,y"`, "/x,y"},
		{"type=volume", ""}, {map[string]any{"target": "/o"}, "/o"}, {map[string]any{}, ""}, {3, ""},
	} {
		if got := targetOf(row.in); got != row.want {
			t.Errorf("targetOf(%v) = %q, want %q", row.in, got, row.want)
		}
	}
	if got := asText(7); got != 7 {
		t.Errorf("asText changed what is not an object: %v", got)
	}
	if got := asText(map[string]any{"type": "bind", "src": "/a", "target": "/t"}); got != "type=bind,source=/a,target=/t" {
		t.Errorf("an object with src: %v", got)
	}
}

// redirect is Redirect where the project is expected to be redirected, never refused.
func redirect(project map[string]any, root string, sources []port.MountSource, inherited []any) map[string]any {
	got, err := Redirect(project, root, sources, nil, inherited)
	if err != nil {
		panic(err)
	}
	return got
}

// A volume with the SELinux label z or Z whose approved place holds a colon can be written neither as a
// volume nor as a mount, so it is refused with the way on; the label of a place without a colon is
// kept, and so is any volume that no redirect touches.
func TestRedirectRefusesAColonPlaceForAVolumeWithASELinuxLabel(t *testing.T) {
	sources := []port.MountSource{{Source: "shared", Resolved: "/srv/a:b"}, {Source: "plain", Resolved: "/srv/plain"}}
	for _, args := range [][]any{
		{"--volume=/c/shared:/t:z"}, {"-v", "/c/shared:/t:ro,Z"}, {"--volume", "/c/shared:/t:rshared,z"}, {"-v=/c/shared:/t:Z"},
	} {
		got, err := Redirect(map[string]any{"runArgs": args}, "/c", sources, nil, nil)
		if err == nil || got != nil || !strings.Contains(err.Error(), "rename the folder or drop the option") || !strings.Contains(err.Error(), "/srv/a:b") {
			t.Errorf("%v: %v, %v", args, got, err)
		}
	}
	for args, want := range map[string][]any{
		"--volume=/c/plain:/t:z":   {"--volume=/srv/plain:/t:z"},
		"--volume=/c/other:/t:Z":   {"--volume=/c/other:/t:Z"},
		"--volume=/c/shared:/t:ro": {"--mount=type=bind,source=/srv/a:b,target=/t,readonly"},
	} {
		got, err := Redirect(map[string]any{"runArgs": []any{args}}, "/c", sources, nil, nil)
		if err != nil || !reflect.DeepEqual(got["runArgs"], want) {
			t.Errorf("%s: %v, %v; want %v", args, got["runArgs"], err, want)
		}
	}
}

// The value of an --env-file, joined by "=" or as the next argument, is the whole of a host path and
// is replaced by the approved place of its own spelling: "shared/../config" and "config" are two
// files, a whole path outside the root is held by itself, and a relative spelling is the path from "/"
// the devcontainer CLI reads it at. A mount's entries never name a file, and the other arguments stay
// as written.
func TestRedirectGivesAnEnvFileTheApprovedPlaceOfItsSpelling(t *testing.T) {
	mounts := []port.MountSource{{Source: "config", Resolved: "/srv/mount"}}
	files := []port.MountSource{
		{Source: "shared", Resolved: "src/lib"}, {Source: "out", Resolved: "/srv/o p"},
		{Source: "shared/../config", Resolved: "/srv/one/config"}, {Source: "config", Resolved: "/srv/two/config"},
		{Source: "/h/link.env", Resolved: "/srv/real.env"}, {Source: "/rel.env", Resolved: "/srv/rel.env"}, {Source: "..local.env", Resolved: "src/real.env"},
		{Source: "/c/plain/../../esc.env", Resolved: "/srv/esc.env"},
	}
	got, err := Redirect(map[string]any{"runArgs": []any{
		"--env-file=/c/shared", "--env-file=/c//shared", "--env-file=/c/..local.env", "--env-file", "${localWorkspaceFolder}//out", "--env-file=/c/shared/../config", "--env-file", "${localWorkspaceFolder}/config",
		"--env-file=/h/link.env", "--env-file=rel.env", "--env-file=/c/plain/../../esc.env", "--env-file=/c/plain", "--env-file", "--rm", "--env=A=/c/shared", "--env-file", 5,
	}}, "/c", mounts, files, nil)
	want := []any{"--env-file=/c/src/lib", "--env-file=/c/src/lib", "--env-file=/c/src/real.env", "--env-file", "/srv/o p", "--env-file=/srv/one/config", "--env-file", "/srv/two/config",
		"--env-file=/srv/real.env", "--env-file=/srv/rel.env", "--env-file=/srv/esc.env", "--env-file=/c/plain", "--env-file", "--rm", "--env=A=/c/shared", "--env-file", 5}
	if err != nil || !reflect.DeepEqual(got["runArgs"], want) {
		t.Errorf("runArgs %#v, %v; want %#v", got["runArgs"], err, want)
	}
}

// Every host place a run argument hands the docker client or the engine is given as the approval
// resolved it, the rest of the argument as written: a device in the full form with the place in the
// container and the permissions the client would have read, a socket address with the place escaped for
// a URL and the scheme as written, a seccomp profile with an "=" where its place holds one, and
// what names no place or no approved place untouched.
func TestRedirectGivesEveryHostPlaceOfARunArgumentItsApprovedPlace(t *testing.T) {
	files := []port.MountSource{
		{Source: "shared", Resolved: "/srv/p q"}, {Source: "eq", Resolved: "/srv/a=b"}, {Source: "colon", Resolved: "/srv/a:b"},
		{Source: "src/lib/x", Resolved: "/srv/x"}, {Source: "dev", Resolved: "/dev/sdb"}, {Source: "/dev/../h/x", Resolved: "/srv/hx"},
		{Source: "/rel", Resolved: "/srv/rel"}, {Source: "sock", Resolved: "/srv/a?b#c%d"},
	}
	for _, test := range []struct{ in, want []any }{
		{[]any{"--label-file=${localWorkspaceFolder}/shared"}, []any{"--label-file=/srv/p q"}},
		{[]any{"--label-file", "/c/shared", "--env-file=/c/eq"}, []any{"--label-file", "/srv/p q", "--env-file=/srv/a=b"}},
		{[]any{"--security-opt=seccomp=/c/shared", "--security-opt", "seccomp:/c/shared"}, []any{"--security-opt=seccomp=/srv/p q", "--security-opt", "seccomp:/srv/p q"}},
		{[]any{"--security-opt=seccomp:/c/eq", "--security-opt", "seccomp:${localWorkspaceFolder}/eq"}, []any{"--security-opt=seccomp=/srv/a=b", "--security-opt", "seccomp=/srv/a=b"}},
		{[]any{"--security-opt=seccomp=/c/eq"}, []any{"--security-opt=seccomp=/srv/a=b"}},
		{[]any{"--security-opt=seccomp=unconfined", "--security-opt=apparmor=/c/shared"}, []any{"--security-opt=seccomp=unconfined", "--security-opt=apparmor=/c/shared"}},
		{[]any{"--device=${localWorkspaceFolder}/shared"}, []any{"--device=/srv/p q:${localWorkspaceFolder}/shared:rwm"}},
		{[]any{"--device", "/c/src/../shared:rw"}, []any{"--device", "/srv/p q:/c/shared:rw"}},
		{[]any{"--device=/c/shared:/dev/x"}, []any{"--device=/srv/p q:/dev/x:rwm"}},
		{[]any{"--device=/c/shared:/dev/./x", "--device=/c/src/../shared:/dev/x"}, []any{"--device=/srv/p q:/dev/x:rwm", "--device=/c/src/../shared:/dev/x"}},
		{[]any{"--device=/c/shared:/dev/x:rw"}, []any{"--device=/srv/p q:/dev/x:rw"}},
		{[]any{"--device=/c/colon:/dev/x:rw"}, []any{"--device=/srv/a:b:/dev/x:rw"}},
		{[]any{"--device=/c/colon"}, []any{"--device=/srv/a:b:/c/colon:rwm"}},
		{[]any{"--device=/c/dev/..", "--device=${localWorkspaceFolder}", "--device=rel/../rel:/dev/x"}, []any{"--device=/c/dev/..", "--device=${localWorkspaceFolder}", "--device=rel/../rel:/dev/x"}},
		{[]any{"--device=/c/shared:/in:rw:z", "--device=:/in", "--device=vendor/gpu=0", "--device=/c/plain:/dev/x"}, []any{"--device=/c/shared:/in:rw:z", "--device=:/in", "--device=vendor/gpu=0", "--device=/c/plain:/dev/x"}},
		{[]any{"--device=/c/../../h/x:/dev/y"}, []any{"--device=/c/../../h/x:/dev/y"}},
		{[]any{"--device=rel:/dev/r"}, []any{"--device=/srv/rel:/dev/r:rwm"}},
		{[]any{"--blkio-weight-device=/c/dev:100", "--device-read-bps", "/c/dev:1mb", "--device-read-iops=/c/dev", "--device-write-bps=:1", "--device-write-iops=/c/plain:5"},
			[]any{"--blkio-weight-device=/dev/sdb:100", "--device-read-bps", "/dev/sdb:1mb", "--device-read-iops=/dev/sdb", "--device-write-bps=:1", "--device-write-iops=/c/plain:5"}},
		{[]any{"--blkio-weight-device=/dev/../h/x:100"}, []any{"--blkio-weight-device=/srv/hx:100"}},
		{[]any{"--log-opt=syslog-tls-ca-cert=/c/shared", "--log-opt", "splunk-capath=/c/shared", "--log-opt=tag=/c/shared"}, []any{"--log-opt=syslog-tls-ca-cert=/srv/p q", "--log-opt", "splunk-capath=/srv/p q", "--log-opt=tag=/c/shared"}},
		{[]any{"--log-opt=syslog-address=unix://${localWorkspaceFolder}/shared?x#y", "--log-opt", "fluentd-address=UNIX:///c/sock"}, []any{"--log-opt=syslog-address=unix:///srv/p%20q", "--log-opt", "fluentd-address=UNIX:///srv/a%3Fb%23c%25d"}},
		{[]any{"--log-opt=syslog-address=Unixgram:${localWorkspaceFolder}/shared", "--log-opt=syslog-address=unix:/c/sh%61red", "--log-opt=syslog-address=unix://h/c/shared"}, []any{"--log-opt=syslog-address=Unixgram:/srv/p%20q", "--log-opt=syslog-address=unix:/srv/p%20q", "--log-opt=syslog-address=unix://h/srv/p%20q"}},
		{[]any{"--log-opt=fluentd-address=unix:/c/shared", "--log-opt=syslog-address=tcp://h:1", "--log-opt=syslog-address=unix:/c/%zz", "--log-opt=syslog-address=unix://h", "--log-opt=syslog-address=unix:rel", "--log-opt=syslog-address=unix", "--log-opt=other=unix:/c/shared"},
			[]any{"--log-opt=fluentd-address=unix:/c/shared", "--log-opt=syslog-address=tcp://h:1", "--log-opt=syslog-address=unix:/c/%zz", "--log-opt=syslog-address=unix://h", "--log-opt=syslog-address=unix:rel", "--log-opt=syslog-address=unix", "--log-opt=other=unix:/c/shared"}},
		{[]any{"--mount=type=volume,source=v,target=/t,volume-opt=type=none,volume-opt=device=${localWorkspaceFolder}/shared"}, []any{"--mount=type=volume,source=v,target=/t,volume-opt=type=none,volume-opt=device=/srv/p q"}},
		{[]any{"--mount", `TYPE=Volume,Volume-Driver=local,VOLUME-OPT=device=/c/shared,x=1`}, []any{"--mount", `TYPE=Volume,Volume-Driver=local,VOLUME-OPT=device=/srv/p q,x=1`}},
		{[]any{"--mount=type=volume,volume-opt=device=/c/shared,volume-opt=type=nfs", "--mount=type=volume,volume-opt=type=cifs,volume-opt=device=/c/shared", "--mount=type=volume,volume-driver=x,volume-opt=device=/c/shared", "--mount=type=bind,source=/c/plain,volume-opt=device=/c/shared", "--mount=type=volume,volume-opt=device=rel", "--mount=type=volume,volume-opt=type=ext4"},
			[]any{"--mount=type=volume,volume-opt=device=/c/shared,volume-opt=type=nfs", "--mount=type=volume,volume-opt=type=cifs,volume-opt=device=/c/shared", "--mount=type=volume,volume-driver=x,volume-opt=device=/c/shared", "--mount=type=bind,source=/c/plain,volume-opt=device=/c/shared", "--mount=type=volume,volume-opt=device=rel", "--mount=type=volume,volume-opt=type=ext4"}},
		{[]any{"--label-file", 5, "--device", "--log-opt"}, []any{"--label-file", 5, "--device", "--log-opt"}},
	} {
		got, err := Redirect(map[string]any{"runArgs": test.in}, "/c", nil, files, nil)
		if err != nil || !reflect.DeepEqual(got["runArgs"], test.want) {
			t.Errorf("%q:\n got %q, %v\nwant %q", test.in, got["runArgs"], err, test.want)
		}
	}
}

// A mount field in double quotes holds its commas, and "" in it is one quote: the source of such a
// field is found whole and written back unquoted when the approved place needs no quotes.
func TestRedirectReadsAQuotedMountFieldWithADoubledQuoteAndCommas(t *testing.T) {
	text, start := `"a""b,c",d`, 0
	if end, value := field(text, start); end != 8 || value != `a"b,c` {
		t.Errorf("field = %d, %q; want 8, %q", end, value, `a"b,c`)
	}
	if end, value := field(`"a"b",d`, 0); end != 5 || value != `a"b` {
		t.Errorf("a quote that is not doubled and does not end the field: %d, %q", end, value)
	}
	sources := []port.MountSource{{Source: `sh"a,b`, Resolved: "/srv/r"}}
	got := redirect(map[string]any{"mounts": []any{`type=bind,"source=/c/sh""a,b",target=/t`}}, "/c", sources, nil)
	if want := []any{"type=bind,source=/srv/r,target=/t"}; !reflect.DeepEqual(got["mounts"], want) {
		t.Errorf("mounts %q, want %q", got["mounts"], want)
	}
	quotedPlace := []port.MountSource{{Source: `sh"a,b`, Resolved: `/srv/q"r,s`}}
	got = redirect(map[string]any{"mounts": []any{`type=bind,"source=/c/sh""a,b",target=/t`}}, "/c", quotedPlace, nil)
	if want := []any{`type=bind,"source=/srv/q""r,s",target=/t`}; !reflect.DeepEqual(got["mounts"], want) {
		t.Errorf("mounts %q, want %q", got["mounts"], want)
	}
}

// The permissions of a device are r, w and m, each once; a path is cleaned as the docker client
// cleans it, a ".." above the top of an absolute one dropped and nothing left of a relative one a ".".
func TestRedirectReadsDevicePermissionsAndCleansPlacesLikeTheClient(t *testing.T) {
	for text, want := range map[string]bool{"": false, "r": true, "rw": true, "rwm": true, "mwr": true, "rr": false, "x": false, "rx": false, "R": false} {
		if got := deviceMode(text); got != want {
			t.Errorf("deviceMode(%q) = %v, want %v", text, got, want)
		}
	}
	for text, want := range map[string]string{
		"/../x": "/x", "/a/../../x": "/x", "/..": "/", "/": "/", "/a/./b//c": "/a/b/c", "": ".", "a/..": ".", "a/../b": "b", "../b": "../b",
	} {
		if got := lexClean(text); got != want {
			t.Errorf("lexClean(%q) = %q, want %q", text, got, want)
		}
	}
}

// A path in a URL is read from %XX in either case of its digits, and a "%" without two digits after
// it is no path; a place is written back as %XX in capitals for every byte but a letter, a digit and
// -._~/ , the edge of each range included.
func TestRedirectReadsAndWritesThePathOfAURL(t *testing.T) {
	for raw, want := range map[string]string{"/a%2fb": "/a/b", "/a%2Fb": "/a/b", "%41": "A", "%4a%4A": "JJ", "%aF": "\xaf", "%00": "\x00", "/%65nd": "/end", "": ""} {
		if got, ok := unescapePath(raw); !ok || got != want {
			t.Errorf("unescapePath(%q) = %q, %v; want %q", raw, got, ok, want)
		}
	}
	for _, raw := range []string{"%", "%4", "/a%", "/a%4", "%zz", "%4g", "%g4", "%4/", "%@1", "%`1", "%1G", "%1g", "%:1"} {
		if got, ok := unescapePath(raw); ok {
			t.Errorf("unescapePath(%q) = %q, want no path", raw, got)
		}
	}
	for place, want := range map[string]string{
		"azAZ09": "azAZ09", "-._~/": "-._~/", "`{@[:": "%60%7B%40%5B%3A", " ?#%": "%20%3F%23%25", "\xff\x00\n": "%FF%00%0A", "a b/c%d": "a%20b/c%25d", "": "",
		"/": "/", "0/9:": "0/9%3A", "a`b{c": "a%60b%7Bc", "A@Z[": "A%40Z%5B", "-": "-",
	} {
		if got := escapePath(place); got != want {
			t.Errorf("escapePath(%q) = %q, want %q", place, got, want)
		}
	}
}
