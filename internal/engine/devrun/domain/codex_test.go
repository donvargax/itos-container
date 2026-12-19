package domain

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestARunWithACodexLoginMountsItsDirectoryAndMakesCodexHomeBeforeTheCommand(t *testing.T) {
	r := newRig()
	r.files.PlanValue.CodexLogin = "/home/p/.codex-login"
	r.files.PlanValue.Project = map[string]any{"image": "x", "remoteEnv": map[string]any{"CODEX_HOME": "/project"}}
	r.runner.Turn = port.Turn{Variables: []port.Variable{{Name: "CODEX_HOME", Value: "/caller"}}}
	r.run(context.Background(), session.Streams{}, "codex")
	env := r.files.Written["remoteEnv"].(map[string]any)
	if env["CODEX_HOME"] != env["HOME"].(string)+"/.codex" {
		t.Errorf("CODEX_HOME = %v, want it below the run's home %v", env["CODEX_HOME"], env["HOME"])
	}
	args := r.files.Written["runArgs"].([]any)
	if want := "--mount=type=bind,source=/home/p/.codex-login,target=/run/itos-container/credentials/codex-login"; args[len(args)-1] != want {
		t.Errorf("the last runArgs entry is %v, want %q", args[len(args)-1], want)
	}
	if len(r.cli.Calls) != 3 {
		t.Fatalf("%d calls", len(r.cli.Calls))
	}
	check := r.cli.Calls[1].Args
	script := check[len(check)-1]
	if !slices.Equal(check[len(check)-4:len(check)-1], []string{"--", "sh", "-c"}) {
		t.Fatalf("the check is %q", check)
	}
	for _, part := range []string{
		`ln -s /run/itos-container/credentials/codex-login/auth.json auth.json`,
		`'sandbox_mode = "danger-full-access"'`, `'check_for_update_on_startup = false'`, `'cli_auth_credentials_store = "file"'`,
		`'[analytics]' 'enabled = false'`, `'[features]' 'plugins = false'`,
	} {
		if !strings.Contains(script, part) {
			t.Errorf("the check's script lacks %q: %s", part, script)
		}
	}
	if strings.Contains(script, "approval_policy") {
		t.Errorf("the script sets an approval policy: %s", script)
	}
}

func TestARunWithoutACodexLoginKeepsItsCheckAndSetsNoCodexHome(t *testing.T) {
	r := newRig()
	r.run(context.Background(), session.Streams{}, "git")
	check := r.cli.Calls[1].Args
	if check[len(check)-1] != "true" {
		t.Errorf("the check is %q", check)
	}
	if env := r.files.Written["remoteEnv"].(map[string]any); env["CODEX_HOME"] != nil {
		t.Errorf("remoteEnv = %v", env)
	}
}
