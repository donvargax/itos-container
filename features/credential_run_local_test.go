package features

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestCredentialRunRefusalsWithoutEngine(t *testing.T) {
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		t.Skip("requires a non-root Linux host identity")
	}
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := build(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	const (
		claude          = "  - kind: claude-token\n    source: /synthetic/absent-claude\n"
		github          = "  - kind: github-token\n    source: /synthetic/absent-github\n"
		codex           = "home: {storage: volume, harness: codex}\n"
		codexDiagnostic = "policy.home_harness \"itos-container.yaml/home/harness\": Home harness is not accepted by this command yet; omit home.harness to run, or review what it requests with doctor and approve"
	)
	githubDiagnostic := func(index int) string {
		return fmt.Sprintf("policy.credential_kind \"itos-container.yaml/credentials/%d/kind\": Credential kind is not accepted by this command yet; remove the github-token request to run; GitHub credentials stay on the host", index)
	}
	for _, row := range []struct {
		name, policy, diagnostic string
		version                  int
	}{
		{name: "GitHub only", policy: "credentials:\n" + github, diagnostic: githubDiagnostic(0), version: 3},
		{name: "GitHub second", policy: "credentials:\n" + claude + github, diagnostic: githubDiagnostic(1), version: 3},
		{name: "Codex version 1", policy: codex, diagnostic: codexDiagnostic, version: 1},
		{name: "Codex version 3", policy: codex, diagnostic: codexDiagnostic, version: 3},
	} {
		t.Run(row.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "itos-container.yaml")
			policy := fmt.Sprintf("version: %d\nmanifest: absent.json\n%s", row.version, row.policy)
			if err := os.WriteFile(path, []byte(policy), 0600); err != nil {
				t.Fatal(err)
			}
			fixture := &credentialApprovalWorld{}
			w := world{dir: dir}
			before, err := w.credentialApprovalTree()
			if err != nil {
				t.Fatal(err)
			}
			fixture.runBefore = before
			// The manifest, source files, protected state and engine are absent.
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary, "run", "--", "fixture-workload")
			cmd.Dir = dir
			cmd.Env = []string{
				"ITOS_ROOT=" + dir, "HOME=" + filepath.Join(dir, "home"),
				"DOCKER_HOST=unix://" + filepath.Join(dir, "absent.sock"),
			}
			// A coverage-built product warns on stderr without a directory.
			isolateProductCoverage(t)
			cmd.Env = w.coverageEnv(cmd.Env)
			var out, diagnostics bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &diagnostics
			var exitError *exec.ExitError
			if err := cmd.Run(); err != nil && !errors.As(err, &exitError) {
				t.Fatal(err)
			}
			fixture.runResult = doctorResult{stdout: out.String(), stderr: diagnostics.String(), exit: cmd.ProcessState.ExitCode()}
			want := "itos-container: " + row.diagnostic + "\n"
			if fixture.runResult.exit != 2 || fixture.runResult.stdout != "" || fixture.runResult.stderr != want {
				t.Fatalf("run exit %d and diagnostic %q, want exit 2 and %q", fixture.runResult.exit, fixture.runResult.stderr, want)
			}
			after, err := w.credentialApprovalTree()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(after, fixture.runBefore) {
				t.Fatal("refused run changed the fixture")
			}
		})
	}
}
