package domain

import (
	"context"
	"reflect"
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
			"--volume=/c/colon:/l", "--volume=/c/shared", "--mount", 5, "--rm", 7,
		},
		"workspaceMount": "type=bind,source=/c/src/lib,target=/c/shared",
	}
	got := Redirect(project, "/c", sources)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("redirected:\n got %#v\nwant %#v", got, want)
	}
	if project["mounts"].([]any)[0] != "type=bind,source=${localWorkspaceFolder}/shared,target=/c/shared" || project["runArgs"].([]any)[4] != "--mount=type=bind,source=/c/shared,target=/c/shared" {
		t.Error("the approved project was changed in place")
	}
	if same := Redirect(project, "/c", nil); !reflect.DeepEqual(same, project) {
		t.Errorf("no entries changed the project: %v", same)
	}
	if kept := Redirect(map[string]any{"image": "x"}, "/c", sources); !reflect.DeepEqual(kept, map[string]any{"image": "x"}) {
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
		if got := redirectFields(text, place); got != want {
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
