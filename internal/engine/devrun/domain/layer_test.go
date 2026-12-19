package domain

import (
	"encoding/json"
	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestHomeIsTheUsersAndRootWhenNoNameIsKnown(t *testing.T) {
	for name, c := range map[string]struct {
		project map[string]any
		home    string
	}{
		"remote user":             {map[string]any{"remoteUser": "vscode"}, "/home/vscode"},
		"remote user wins":        {map[string]any{"remoteUser": "a", "containerUser": "b"}, "/home/a"},
		"container user":          {map[string]any{"containerUser": "dev"}, "/home/dev"},
		"empty remote user":       {map[string]any{"remoteUser": "", "containerUser": "dev"}, "/home/dev"},
		"root":                    {map[string]any{"remoteUser": "root"}, "/root"},
		"a name with a slash":     {map[string]any{"remoteUser": "a/b"}, "/root"},
		"a name with a comma":     {map[string]any{"remoteUser": "a,b"}, "/root"},
		"a name with a colon":     {map[string]any{"remoteUser": "a:b"}, "/root"},
		"a dot name":              {map[string]any{"remoteUser": ".."}, "/root"},
		"an upper case name":      {map[string]any{"remoteUser": "Node"}, "/root"},
		"an underscore start":     {map[string]any{"remoteUser": "_svc-1"}, "/home/_svc-1"},
		"a digit start":           {map[string]any{"remoteUser": "1abc"}, "/root"},
		"a dash start":            {map[string]any{"remoteUser": "-a"}, "/root"},
		"thirty-two characters":   {map[string]any{"remoteUser": strings.Repeat("a", 32)}, "/home/" + strings.Repeat("a", 32)},
		"thirty-three characters": {map[string]any{"remoteUser": strings.Repeat("a", 33)}, "/root"},
		"a name that is not portable keeps the next out": {map[string]any{"remoteUser": "A", "containerUser": "dev"}, "/root"},
		"a number names no home":                         {map[string]any{"remoteUser": "1000"}, "/root"},
		"no user":                                        {map[string]any{}, "/root"},
		"a user that is not a string":                    {map[string]any{"remoteUser": 7}, "/root"},
	} {
		if got := home(c.project); got != c.home {
			t.Errorf("%s: home = %q, want %q", name, got, c.home)
		}
	}
}

func TestComposeKeepsEveryProjectKeyAndAddsTheLayerAfterTheProjectsRunArgs(t *testing.T) {
	project := map[string]any{"privileged": true, "mounts": []any{"a"}, "runArgs": []any{"--x"}}
	got := Compose(project, "/env", "7:8", "/the/checkout", "/workspace/sub", nil, false, port.Turn{})
	if !reflect.DeepEqual(got["privileged"], true) || !reflect.DeepEqual(got["mounts"], []any{"a"}) {
		t.Errorf("composed = %v", got)
	}
	runArgs := got["runArgs"].([]any)
	if len(runArgs) != 10 || runArgs[0] != "--x" || runArgs[9] != "--mount=type=bind,source=/env,target=/etc/environment" || runArgs[6] != "--tmpfs=/tmp:rw,exec,nosuid,nodev,mode=1777" || runArgs[7] != "--tmpfs=/var/devcontainer" || runArgs[8] != "--tmpfs=/root:rw,exec,nosuid,nodev,mode=1777" {
		t.Errorf("runArgs = %v", runArgs)
	}
	if len(project["mounts"].([]any)) != 1 || len(project["runArgs"].([]any)) != 1 {
		t.Error("Compose changed the project's own lists")
	}
	if got["containerUser"] != "7:8" || got["remoteUser"] != "7:8" {
		t.Errorf("users = %v, %v", got["containerUser"], got["remoteUser"])
	}
	if got["updateRemoteUserUID"] != false {
		t.Errorf("updateRemoteUserUID = %v", got["updateRemoteUserUID"])
	}
	if got["workspaceMount"] != "type=bind,source=/the/checkout,target=/workspace" || got["workspaceFolder"] != "/workspace/sub" {
		t.Errorf("workspace = %v, %v", got["workspaceMount"], got["workspaceFolder"])
	}
	if !reflect.DeepEqual(got["remoteEnv"], map[string]any{"HOME": "/root"}) {
		t.Errorf("remoteEnv = %v", got["remoteEnv"])
	}
	if len(got) != 9 { // the project's two keys, the six the layer sets and runArgs
		t.Errorf("keys = %v", got)
	}
}

func TestComposeNamesTheMountedHomeAndKeepsTheProjectsOtherRemoteEnv(t *testing.T) {
	project := map[string]any{"remoteUser": "dev", "remoteEnv": map[string]any{"A": "b", "HOME": "/elsewhere"}}
	got := Compose(project, "/env", "7:8", "/c", "/workspace", nil, false, port.Turn{})
	if !reflect.DeepEqual(got["remoteEnv"], map[string]any{"A": "b", "HOME": "/home/dev"}) {
		t.Errorf("remoteEnv = %v", got["remoteEnv"])
	}
	if !reflect.DeepEqual(project["remoteEnv"], map[string]any{"A": "b", "HOME": "/elsewhere"}) {
		t.Error("Compose changed the project's own remoteEnv")
	}
}

func TestSubstituteReplacesTheCheckoutVariablesInEveryString(t *testing.T) {
	project := map[string]any{
		"mounts":  []any{"source=${localWorkspaceFolder}/a,target=/${localWorkspaceFolderBasename}", 7, true, nil},
		"nested":  map[string]any{"k": "${localWorkspaceFolderBasename}-${localWorkspaceFolder}"},
		"untouch": "${localEnv:HOME}${containerWorkspaceFolder}",
		"number":  json.Number("3"),
	}
	got := Substitute(project, "/home/me/src/app")
	want := map[string]any{
		"mounts":  []any{"source=/home/me/src/app/a,target=/app", 7, true, nil},
		"nested":  map[string]any{"k": "app-/home/me/src/app"},
		"untouch": "${localEnv:HOME}${containerWorkspaceFolder}",
		"number":  json.Number("3"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if project["nested"].(map[string]any)["k"] != "${localWorkspaceFolderBasename}-${localWorkspaceFolder}" {
		t.Error("the approved project was changed")
	}
}

func TestSubstituteNamesTheLastElementOfARootWithATrailingSlashOrNone(t *testing.T) {
	for root, base := range map[string]string{"/a/b/": "b", "/a/b": "b", "b": "b", "/": ""} {
		got := Substitute(map[string]any{"x": "${localWorkspaceFolderBasename}"}, root)["x"]
		if got != base && (root != "/" || got != "/") {
			t.Errorf("root %q: basename %q, want %q", root, got, base)
		}
	}
}

func TestComposeLeavesTheProjectsMountsAloneAndBindsTheEnvironmentFileInRunArgs(t *testing.T) {
	// The CLI records a configuration's mounts in its features image's label, so the per-run
	// environment file is bound through runArgs and no mounts key is made for it.
	got := Compose(map[string]any{"image": "x"}, "/env", "7:8", "/c", "/workspace", nil, false, port.Turn{})
	if _, ok := got["mounts"]; ok {
		t.Errorf("mounts = %v", got["mounts"])
	}
	runArgs := got["runArgs"].([]any)
	if runArgs[len(runArgs)-1] != "--mount=type=bind,source=/env,target=/etc/environment" {
		t.Errorf("runArgs = %v", runArgs)
	}
}

func TestTheLayerReplacesTheProjectsRunArgsItSetsAndKeepsTheRest(t *testing.T) {
	for name, c := range map[string]struct{ args, want []any }{
		"network joined":       {[]any{"--network=host", "--init"}, []any{"--init"}},
		"net joined":           {[]any{"--net=host"}, []any{}},
		"network separate":     {[]any{"--network", "host", "--init"}, []any{"--init"}},
		"net separate":         {[]any{"--net", "bridge"}, []any{}},
		"pids joined":          {[]any{"--pids-limit=9999"}, []any{}},
		"pids separate":        {[]any{"--pids-limit", "9999", "--init"}, []any{"--init"}},
		"read-only false":      {[]any{"--read-only=false", "--init"}, []any{"--init"}},
		"bare read-only":       {[]any{"--read-only", "--init"}, []any{"--init"}},
		"tmpfs at the layer":   {[]any{"--tmpfs=/tmp:size=1m", "--tmpfs=/var/devcontainer", "--tmpfs=/root", "--init"}, []any{"--init"}},
		"tmpfs separate":       {[]any{"--tmpfs", "/tmp", "--init"}, []any{"--init"}},
		"tmpfs elsewhere":      {[]any{"--tmpfs=/scratch", "--tmpfs", "/other:rw", "--tmpfs"}, []any{"--tmpfs=/scratch", "--tmpfs", "/other:rw", "--tmpfs"}},
		"others kept in order": {[]any{"--cap-add=ALL", "--label=a=b", 7, "--privileged"}, []any{"--cap-add=ALL", "--label=a=b", 7, "--privileged"}},
	} {
		if got := replaced(c.args, "/root"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestComposeJoinsAnOpenRunToItsNetworkAndNamesItsProxy(t *testing.T) {
	route := &port.Route{Network: "run-net", Proxy: "http://172.30.1.2:3128"}
	project := map[string]any{"runArgs": []any{"--network=host", "--net", "bridge", "--x"}, "remoteEnv": map[string]any{"HTTPS_PROXY": "http://other:1", "KEEP": "1"}}
	got := Compose(project, "/env", "7:8", "/c", "/workspace", route, false, port.Turn{})
	runArgs := got["runArgs"].([]any)
	var networks []any
	for _, arg := range runArgs {
		if text, _ := arg.(string); strings.HasPrefix(text, "--network") || text == "--net" || text == "bridge" {
			networks = append(networks, arg)
		}
	}
	if !reflect.DeepEqual(networks, []any{"--network=run-net"}) || runArgs[0] != "--x" {
		t.Errorf("networks in runArgs = %v, runArgs = %v", networks, runArgs)
	}
	env := got["remoteEnv"].(map[string]any)
	if env["HTTPS_PROXY"] != route.Proxy || env["https_proxy"] != route.Proxy || env["KEEP"] != "1" {
		t.Errorf("remoteEnv = %v", env)
	}
	if offline := Compose(project, "/env", "7:8", "/c", "/workspace", nil, false, port.Turn{})["remoteEnv"].(map[string]any); offline["https_proxy"] != nil || offline["HTTPS_PROXY"] != "http://other:1" {
		t.Errorf("an offline run's remoteEnv = %v, want the project's own and no https_proxy", offline)
	}
	if bare := Compose(map[string]any{}, "/env", "7:8", "/c", "/workspace", nil, false, port.Turn{})["runArgs"].([]any); !slices.Contains(bare, any("--network=none")) {
		t.Errorf("an offline run's runArgs = %v, want --network=none", bare)
	}
}
