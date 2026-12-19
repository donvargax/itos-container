package command

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/slices/doctor/port/porttest"
)

func TestCredentialsOnlyShowsTheCodexLoginsMountAndTheExtraFilesWarningAsItsOwnLine(t *testing.T) {
	requests := []policy.Credential{{Kind: "codex-login", Source: "/h/.codex-login/auth.json"}}
	for name, row := range map[string]struct {
		dir  string
		json bool
	}{"plain": {"/h/.codex-login", false}, "JSON": {"/h/.codex-login", true}, "no extra file": {"", false}} {
		var out, errout bytes.Buffer
		result := readiness.CredentialResult{ExtraFiles: row.dir}
		if code := presentCredentials(&cli.UI{Stdout: &out, Stderr: &errout}, requests, result, row.json); code != 0 {
			t.Fatalf("%s: exit %d", name, code)
		}
		want := ""
		if row.dir != "" {
			want = result.ExtraFilesWarning() + "\n"
		}
		if errout.String() != want {
			t.Errorf("%s: standard error %q, want %q", name, errout.String(), want)
		}
		line := "codex-login source: /h/.codex-login/auth.json directory mounted read-write at /run/itos-container/credentials/codex-login\n"
		if !row.json && !strings.Contains(out.String(), line) {
			t.Errorf("%s: standard output %q lacks %q", name, out.String(), line)
		}
	}
}

func TestOrdinaryDoctorPrintsTheExtraFilesWarningAsItsOwnLine(t *testing.T) {
	var out, errout bytes.Buffer
	result := readiness.Result{Ready: true, Credentials: &readiness.CredentialResult{ExtraFiles: "/h/.codex-login"}}
	c := CLI{Readiness: &porttest.Readiness{Result: result}}
	if code := c.Run(&cli.UI{Stdout: &out, Stderr: &errout}); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains("\n"+errout.String(), "\n"+result.Credentials.ExtraFilesWarning()+"\n") {
		t.Errorf("standard error %q", errout.String())
	}
}
