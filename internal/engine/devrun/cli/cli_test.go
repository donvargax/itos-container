//go:build unix

package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

func program(t *testing.T, body string) func(string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "devcontainer"), []byte("#!/bin/sh\n"+body), 0o700); err != nil { // #nosec G306 -- a test program.
		t.Fatal(err)
	}
	env := map[string]string{"PATH": dir + ":/usr/bin:/bin", "HOME": "/home/x", "SECRET": "no"}
	return func(name string) string { return env[name] }
}

func TestRunStartsTheProgramWithABuiltEnvironmentFromRoot(t *testing.T) {
	var out, errs bytes.Buffer
	got := CLI{Getenv: program(t, `echo "$@"; pwd; env | sort >&2; read x; echo "stdin:[$x]"; exit 7`)}.Run(
		context.Background(), port.Call{Args: []string{"up", "--x"}, Endpoint: "unix:///s", Out: &out, Err: &errs})
	if got.Code != 7 || got.Err != nil {
		t.Fatalf("result = %+v", got)
	}
	if !strings.HasPrefix(out.String(), "up --x\n/\n") || !strings.Contains(out.String(), "stdin:[]") {
		t.Errorf("stdout = %q", out.String())
	}
	for _, want := range []string{"DOCKER_HOST=unix:///s", "HOME=/home/x"} {
		if !strings.Contains(errs.String(), want) {
			t.Errorf("environment lacks %s: %q", want, errs.String())
		}
	}
	if strings.Contains(errs.String(), "SECRET") {
		t.Errorf("the product's own variables reached the CLI: %q", errs.String())
	}
}

func TestRunWithoutWritersDiscardsAndWithoutAnEndpointSetsNone(t *testing.T) {
	var errs bytes.Buffer
	got := CLI{Getenv: program(t, `echo hidden; env >&2`)}.Run(context.Background(), port.Call{Err: &errs})
	if got.Code != 0 || strings.Contains(errs.String(), "DOCKER_HOST") {
		t.Errorf("result %+v, environment %q", got, errs.String())
	}
}

func TestRunWithNoProgramIsUnavailable(t *testing.T) {
	empty := t.TempDir()
	got := CLI{Getenv: func(string) string { return empty }}.Run(context.Background(), port.Call{})
	if got.Code != -1 || !errors.Is(got.Err, port.ErrUnavailable) {
		t.Errorf("result = %+v", got)
	}
}

func TestRunWithAProgramThatCannotStartIsUnavailable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "devcontainer"), []byte("not a program"), 0o700); err != nil { // #nosec G306 -- a test program.
		t.Fatal(err)
	}
	got := CLI{Getenv: func(string) string { return dir }}.Run(context.Background(), port.Call{})
	if got.Code != -1 || !errors.Is(got.Err, port.ErrUnavailable) {
		t.Errorf("result = %+v", got)
	}
}

func TestTheEndOfTheCallKillsTheWholeProcessGroup(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "child")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	getenv := program(t, `(sleep 1; touch `+marker+`) & wait`)
	started := time.Now()
	got := CLI{Getenv: getenv}.Run(ctx, port.Call{})
	if got.Code == 0 || time.Since(started) > 5*time.Second {
		t.Errorf("result %+v after %v", got, time.Since(started))
	}
	time.Sleep(1500 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Error("a process the CLI started outlived the call")
	}
}

func TestLookPathSkipsRelativeEmptyAndNonExecutableEntries(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain")
	if err := os.WriteFile(filepath.Join(dir, "devcontainer"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = plain
	if _, err := lookPath("devcontainer", strings.Join([]string{"", "relative", dir}, string(os.PathListSeparator))); err == nil {
		t.Error("found a file that is not executable, or a relative entry")
	}
	if err := os.Chmod(filepath.Join(dir, "devcontainer"), 0o700); err != nil { // #nosec G302 -- a test program.
		t.Fatal(err)
	}
	got, err := lookPath("devcontainer", "relative"+string(os.PathListSeparator)+dir)
	if err != nil || got != filepath.Join(dir, "devcontainer") {
		t.Errorf("found %q, %v", got, err)
	}
}

func TestEnvironmentOmitsEmptyNames(t *testing.T) {
	got := environment(func(n string) string {
		if n == "PATH" {
			return "/bin"
		}
		return ""
	}, "")
	if strings.Join(got, " ") != "BUILDX_NO_DEFAULT_ATTESTATIONS=1 PATH=/bin" {
		t.Errorf("environment = %v", got)
	}
}

func TestEnvironmentHasTheEndpointAndNoOtherVariable(t *testing.T) {
	got := environment(func(n string) string {
		return map[string]string{"PATH": "/bin", "HOME": "/h", "DOCKER_CONTEXT": "x", "BUILDX_BUILDER": "y"}[n]
	}, "unix:///s")
	if strings.Join(got, " ") != "BUILDX_NO_DEFAULT_ATTESTATIONS=1 PATH=/bin HOME=/h DOCKER_HOST=unix:///s" {
		t.Errorf("environment = %v", got)
	}
}

func TestRunGivesTheProgramTheCallsOwnVariables(t *testing.T) {
	var errs bytes.Buffer
	CLI{Getenv: program(t, `echo "[$ONLY_FOR_THIS_CALL]" >&2`)}.Run(context.Background(), port.Call{Env: []string{"ONLY_FOR_THIS_CALL=v"}, Err: &errs})
	if errs.String() != "[v]\n" {
		t.Errorf("stderr = %q, want the call's variable", errs.String())
	}
}

func TestACallersVariableNeverReplacesTheNamesTheProductOwns(t *testing.T) {
	var errs bytes.Buffer
	call := port.Call{Endpoint: "unix:///product.sock", Err: &errs, Env: []string{"HOME=/caller", "PATH=/caller", "DOCKER_HOST=tcp://caller", "BUILDX_NO_DEFAULT_ATTESTATIONS=0", "KEEP=1"}}
	CLI{Getenv: program(t, `env >&2`)}.Run(context.Background(), call)
	lines := strings.Split(errs.String(), "\n")
	for _, want := range []string{"HOME=/home/x", "DOCKER_HOST=unix:///product.sock", "BUILDX_NO_DEFAULT_ATTESTATIONS=1", "KEEP=1"} {
		if !slices.Contains(lines, want) {
			t.Errorf("the program's environment lacks %q:\n%s", want, errs.String())
		}
	}
	if strings.Contains(errs.String(), "caller") || strings.Contains(errs.String(), "BUILDX_NO_DEFAULT_ATTESTATIONS=0") {
		t.Errorf("a caller's value reached the program:\n%s", errs.String())
	}
}
