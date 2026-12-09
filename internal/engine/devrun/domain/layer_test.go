package domain

import (
	"reflect"
	"testing"
)

func TestHomeIsTheUsersAndRootWhenNoNameIsKnown(t *testing.T) {
	for name, c := range map[string]struct {
		project map[string]any
		home    string
	}{
		"remote user":                 {map[string]any{"remoteUser": "vscode"}, "/home/vscode"},
		"remote user wins":            {map[string]any{"remoteUser": "a", "containerUser": "b"}, "/home/a"},
		"container user":              {map[string]any{"containerUser": "dev"}, "/home/dev"},
		"empty remote user":           {map[string]any{"remoteUser": "", "containerUser": "dev"}, "/home/dev"},
		"root":                        {map[string]any{"remoteUser": "root"}, "/root"},
		"a number names no home":      {map[string]any{"remoteUser": "1000"}, "/root"},
		"no user":                     {map[string]any{}, "/root"},
		"a user that is not a string": {map[string]any{"remoteUser": 7}, "/root"},
	} {
		if got := home(c.project); got != c.home {
			t.Errorf("%s: home = %q, want %q", name, got, c.home)
		}
	}
}

func TestComposeKeepsEveryProjectKeyAndAddsTheProjectsEntriesFirst(t *testing.T) {
	project := map[string]any{"privileged": true, "mounts": []any{"a"}, "runArgs": []any{"--x"}}
	got := Compose(project, "/env", "7:8", "/the/checkout", "/workspace/sub")
	if !reflect.DeepEqual(got["privileged"], true) || !reflect.DeepEqual(got["mounts"], []any{"a", "type=bind,source=/env,target=/etc/environment"}) {
		t.Errorf("composed = %v", got)
	}
	runArgs := got["runArgs"].([]any)
	if len(runArgs) != 9 || runArgs[0] != "--x" || runArgs[6] != "--tmpfs=/tmp:rw,exec,nosuid,nodev,mode=1777" || runArgs[7] != "--tmpfs=/var/devcontainer" || runArgs[8] != "--tmpfs=/root:rw,exec,nosuid,nodev,mode=1777" {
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
	if len(got) != 9 {
		t.Errorf("keys = %v", got)
	}
}

func TestComposeNamesTheMountedHomeAndKeepsTheProjectsOtherRemoteEnv(t *testing.T) {
	project := map[string]any{"remoteUser": "dev", "remoteEnv": map[string]any{"A": "b", "HOME": "/elsewhere"}}
	got := Compose(project, "/env", "7:8", "/c", "/workspace")
	if !reflect.DeepEqual(got["remoteEnv"], map[string]any{"A": "b", "HOME": "/home/dev"}) {
		t.Errorf("remoteEnv = %v", got["remoteEnv"])
	}
	if !reflect.DeepEqual(project["remoteEnv"], map[string]any{"A": "b", "HOME": "/elsewhere"}) {
		t.Error("Compose changed the project's own remoteEnv")
	}
}
