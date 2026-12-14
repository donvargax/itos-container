package domain

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestEachMountIsBoundReadWriteAtItsOwnPathAfterTheProjectsAndTheLayer(t *testing.T) {
	project := map[string]any{"runArgs": []any{"--init"}, "mounts": []any{"type=volume,target=/cache"}}
	got := Compose(project, "/env", "7:8", "/c", "/workspace", nil, false, port.Turn{Mounts: []string{"/turn/home", "/turn/tmp"}})
	args := got["runArgs"].([]any)
	n := len(args)
	if args[0] != "--init" || args[n-3] != "--mount=type=bind,source=/env,target=/etc/environment" ||
		args[n-2] != "--mount=type=bind,source=/turn/home,target=/turn/home" || args[n-1] != "--mount=type=bind,source=/turn/tmp,target=/turn/tmp" {
		t.Errorf("runArgs = %v", args)
	}
	if !reflect.DeepEqual(got["mounts"], []any{"type=volume,target=/cache"}) {
		t.Errorf("mounts = %v, want the project's alone", got["mounts"])
	}
	for _, arg := range args {
		if text := arg.(string); strings.Contains(text, "/turn/") && (strings.Contains(text, "readonly") || strings.Contains(text, ",ro")) {
			t.Errorf("%q is read-only", text)
		}
	}
}

func TestACheckoutInsideAMountIsBoundAndWorkedInAtItsOwnPathAndOtherwiseAtWorkspace(t *testing.T) {
	for name, c := range map[string]struct {
		mounts          []string
		workspace       string
		target, folder  string
		binds           int
		mountedAtItsOwn bool
	}{
		"no mount":                      {nil, "/workspace", "/workspace", "/workspace", 0, false},
		"a parent":                      {[]string{"/turn"}, "/workspace", "/turn/c", "/turn/c", 1, true},
		"a parent with a slash":         {[]string{"/turn/"}, "/workspace", "/turn/c", "/turn/c", 1, true},
		"the root":                      {[]string{"/"}, "/workspace", "/turn/c", "/turn/c", 1, true},
		"the checkout with two slashes": {[]string{"/turn/c//"}, "/workspace", "/turn/c", "/turn/c", 0, true},
		"a parent with two slashes":     {[]string{"/turn//"}, "/workspace", "/turn/c", "/turn/c", 1, true},
		"the root with two slashes":     {[]string{"//"}, "/workspace", "/turn/c", "/turn/c", 1, true},
		"an empty path is not the root": {[]string{""}, "/workspace", "/workspace", "/workspace", 1, false},
		"the checkout itself":           {[]string{"/turn/c"}, "/workspace", "/turn/c", "/turn/c", 0, true},
		"a nested folder":               {[]string{"/turn"}, "/workspace/sub/dir", "/turn/c", "/turn/c/sub/dir", 1, true},
		"a sibling":                     {[]string{"/turn/other"}, "/workspace", "/workspace", "/workspace", 1, false},
		"a directory sharing a prefix":  {[]string{"/turn/c2"}, "/workspace/sub", "/workspace", "/workspace/sub", 1, false},
		"a directory below it":          {[]string{"/turn/c/sub"}, "/workspace", "/workspace", "/workspace", 1, false},
	} {
		got := Compose(map[string]any{}, "/env", "7:8", "/turn/c", c.workspace, nil, false, port.Turn{Mounts: c.mounts})
		if want := "type=bind,source=/turn/c,target=" + c.target; got["workspaceMount"] != want || got["workspaceFolder"] != c.folder {
			t.Errorf("%s: workspaceMount %v and workspaceFolder %v, want %q and %q", name, got["workspaceMount"], got["workspaceFolder"], want, c.folder)
		}
		count := 0
		for _, arg := range got["runArgs"].([]any) {
			if strings.HasSuffix(arg.(string), ",target=/turn/c") {
				count++
			}
		}
		if got["workspaceMount"] == "type=bind,source=/turn/c,target=/turn/c" {
			count++
		}
		if c.mountedAtItsOwn && count != 1 || !c.mountedAtItsOwn && count != 0 {
			t.Errorf("%s: /turn/c was the target of %d binds", name, count)
		}
		binds := 0
		for _, arg := range got["runArgs"].([]any) {
			if text := arg.(string); strings.HasPrefix(text, "--mount=type=bind,") && !strings.Contains(text, "source=/env,") {
				binds++
			}
		}
		if binds != c.binds {
			t.Errorf("%s: %d runArgs binds of the caller's directories, want %d", name, binds, c.binds)
		}
	}
}

func TestEachVariableIsAReferenceInRemoteEnvReplacingTheProjectsAndBeforeTheProducts(t *testing.T) {
	project := map[string]any{"remoteEnv": map[string]any{"CLAUDE_CONFIG_DIR": "/project", "KEEP": "1"}}
	turn := port.Turn{Variables: []port.Variable{{Name: "CLAUDE_CONFIG_DIR", Value: "/turn/home"}, {Name: "TURN_A", Value: "secret-a"}}}
	got := Compose(project, "/env", "7:8", "/c", "/workspace", nil, true, turn)
	want := map[string]any{"CLAUDE_CONFIG_DIR": "${localEnv:CLAUDE_CONFIG_DIR}", "TURN_A": "${localEnv:TURN_A}", "KEEP": "1", "HOME": "/root", port.TokenVariable: port.Reference}
	if !reflect.DeepEqual(got["remoteEnv"], want) {
		t.Errorf("remoteEnv = %v, want %v", got["remoteEnv"], want)
	}
	if strings.Contains(strings.Join(mapStrings(got), "\n"), "secret-a") {
		t.Error("the generated configuration holds a value")
	}
	if !reflect.DeepEqual(project["remoteEnv"], map[string]any{"CLAUDE_CONFIG_DIR": "/project", "KEEP": "1"}) {
		t.Error("Compose changed the project's own remoteEnv")
	}
}

func TestARunPassesEachVariablesValueToEveryExecAndNeverToUp(t *testing.T) {
	r := tokenRig()
	r.runner.Turn = port.Turn{Mounts: []string{"/turn"}, Variables: []port.Variable{{Name: "TURN_A", Value: "value-a"}, {Name: "TURN_B", Value: "value-b"}}}
	r.run(context.Background(), session.Streams{}, "claude", "-p", "hi")
	if len(r.cli.Calls) != 3 {
		t.Fatalf("%d calls, want up, the check and the command", len(r.cli.Calls))
	}
	for _, call := range r.cli.Calls {
		want := []string{"TURN_A=value-a", "TURN_B=value-b", "CLAUDE_CODE_OAUTH_TOKEN=the-token-value"}
		if call.Args[0] == "up" {
			want = nil
		}
		if !slices.Equal(call.Env, want) {
			t.Errorf("the %s call's Env = %q, want %q", call.Args[0], call.Env, want)
		}
		for _, arg := range call.Args {
			if strings.Contains(arg, "value-a") || strings.Contains(arg, "value-b") {
				t.Errorf("the %s call names a value in an argument", call.Args[0])
			}
		}
	}
	env := r.files.Written["remoteEnv"].(map[string]any)
	if env["TURN_A"] != "${localEnv:TURN_A}" || env["TURN_B"] != "${localEnv:TURN_B}" || strings.Contains(strings.Join(mapStrings(r.files.Written), "\n"), "value-") {
		t.Errorf("remoteEnv = %v", env)
	}
	if !slices.Contains(mapStrings(r.files.Written["runArgs"]), "--mount=type=bind,source=/turn,target=/turn") {
		t.Errorf("runArgs = %v", r.files.Written["runArgs"])
	}
}

func TestACallersVariableNamedLikeTheTokenNeverReplacesIt(t *testing.T) {
	r := tokenRig()
	r.runner.Turn = port.Turn{Variables: []port.Variable{{Name: "CLAUDE_CODE_OAUTH_TOKEN", Value: "caller-value"}}}
	r.run(context.Background(), session.Streams{}, "git")
	for _, call := range r.cli.Calls[1:] {
		if last := call.Env[len(call.Env)-1]; last != "CLAUDE_CODE_OAUTH_TOKEN=the-token-value" {
			t.Errorf("the %s call's last entry is %q, want the approved token", call.Args[0], last)
		}
	}
	if env := r.files.Written["remoteEnv"].(map[string]any); env["CLAUDE_CODE_OAUTH_TOKEN"] != port.Reference {
		t.Errorf("remoteEnv = %v", env)
	}
}

func TestAMountThatHoldsACommaOrAQuoteIsQuotedAsCSVAndKeepsItsExactDirectory(t *testing.T) {
	got := Compose(map[string]any{}, "/env", "7:8", "/c", "/workspace", nil, false, port.Turn{Mounts: []string{"/tmp/session,one", `/tmp/a"b`, "/plain"}})
	args := got["runArgs"].([]any)
	n := len(args)
	want := []any{
		`--mount=type=bind,"source=/tmp/session,one","target=/tmp/session,one"`,
		`--mount=type=bind,"source=/tmp/a""b","target=/tmp/a""b"`,
		"--mount=type=bind,source=/plain,target=/plain",
	}
	if !reflect.DeepEqual(args[n-3:], want) {
		t.Errorf("the caller's binds = %v, want %v", args[n-3:], want)
	}
}

func TestACheckoutMountedByANameWithACommaIsBoundOnceWithItsExactPath(t *testing.T) {
	got := Compose(map[string]any{}, "/env", "7:8", "/tmp/c,d", "/workspace/sub", nil, false, port.Turn{Mounts: []string{"/tmp/c,d/"}})
	if want := `type=bind,"source=/tmp/c,d","target=/tmp/c,d"`; got["workspaceMount"] != want || got["workspaceFolder"] != "/tmp/c,d/sub" {
		t.Errorf("workspaceMount %v and workspaceFolder %v, want %q and %q", got["workspaceMount"], got["workspaceFolder"], want, "/tmp/c,d/sub")
	}
	for _, arg := range got["runArgs"].([]any) {
		if strings.Contains(arg.(string), "c,d") {
			t.Errorf("runArgs binds the checkout a second time: %v", arg)
		}
	}
}
