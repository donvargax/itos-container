package disk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

const agyPin = `[{"name":"agy","version":"1.5.27","sha256":"abc123"}]`

func agyPlanSettings(installs string) string {
	return strings.Replace(planSettings(`[{"kind":"agy-login","source":"/home/p/.gemini/antigravity-cli/antigravity-oauth-token","target":"/t"}]`, `[]`),
		`{"checkout"`, `{"installs":`+installs+`,"checkout"`, 1)
}

func TestAPlanWithAnAgyLoginMountsItsDirectoryAndAddsThePinnedInstall(t *testing.T) {
	plan, err := Files{}.plan(agyPlanSettings(agyPin))
	if err != nil {
		t.Fatal(err)
	}
	if plan.AntigravityData != "/home/p/.gemini/antigravity-cli" || plan.Token != "" {
		t.Errorf("data %q, token %q", plan.AntigravityData, plan.Token)
	}
	if plan.Additional != `{"./itos-container-agy":{}}` || len(plan.Installs) != 1 || plan.Installs[0].Name != "itos-container-agy" {
		t.Fatalf("Additional = %q, installs %+v", plan.Additional, plan.Installs)
	}
	script := plan.Installs[0].Files["install.sh"]
	for _, want := range []string{
		"#!/bin/sh\nset -eu\nversion=1.5.27\nsum=abc123\n",
		"https://github.com/google-antigravity/antigravity-cli/releases/download/1.5.27/agy_cli_linux_x64.tar.gz",
		`echo "$sum  $tarball" | sha256sum -c -`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("install.sh lacks %q:\n%s", want, script)
		}
	}
	if got := plan.Installs[0].Files["devcontainer-feature.json"]; got != `{"id":"itos-container-agy","name":"agy 1.5.27","version":"1.5.27"}` {
		t.Errorf("feature = %s", got)
	}
}

func TestAnInstallTheProductCannotMakeIsAnError(t *testing.T) {
	for _, installs := range []string{
		`[{"name":"other","version":"1","sha256":"a"}]`,
		`[{"name":"agy","version":"1; rm","sha256":"a"}]`,
		`[{"name":"agy","version":"1","sha256":""}]`,
	} {
		if plan, err := (Files{}).plan(agyPlanSettings(installs)); err == nil {
			t.Errorf("%s: plan %+v", installs, plan)
		}
	}
}

func TestAdditionalFeaturesKeepTheHarnessBesideEachInstall(t *testing.T) {
	installs := []port.Install{{Name: "one"}}
	if got, err := additionalFeatures(`{"h":{}}`, installs); err != nil || got != `{"./one":{},"h":{}}` {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := additionalFeatures("not JSON", installs); err == nil {
		t.Errorf("got %q", got)
	}
}

func TestTheCopyHoldsEachInstallAndTheCheckoutIsNotWritten(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Locals = nil
	r.plan.Installs = []port.Install{{Name: "itos-container-x", Files: map[string]string{"install.sh": "approved"}}}
	before := snapshot(t, r.checkout)
	folders, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	if folders.Workspace == r.plan.Root || !strings.HasPrefix(folders.Config, folders.Workspace) {
		t.Fatalf("folders = %+v", folders)
	}
	script := filepath.Join(folders.Workspace, ".devcontainer", "itos-container-x", "install.sh")
	if data, err := os.ReadFile(script); err != nil || string(data) != "approved" {
		t.Fatalf("script %q, %v", data, err)
	}
	if after := snapshot(t, r.checkout); len(after) != len(before) {
		t.Errorf("the checkout changed: %v", after)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again != folders {
		t.Errorf("kept copy not reused: %+v, %v", again, err)
	}
	if err := os.WriteFile(script, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	next, err := r.files.Prepare(r.plan)
	if err != nil || next == folders {
		t.Errorf("a changed install was used again: %+v, %v", next, err)
	}
}

func TestAnInstallThatCannotBeWrittenIsAnError(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Locals = nil
	r.plan.Installs = []port.Install{{Name: "x", Files: map[string]string{"install.sh": "a"}}}
	for name, block := range map[string]func(folder string) error{
		"a file for the folder": func(folder string) error { return os.WriteFile(filepath.Join(folder, "x"), nil, 0o600) },
		"a folder for the file": func(folder string) error { return os.MkdirAll(filepath.Join(folder, "x", "install.sh"), 0o700) },
	} {
		dir := t.TempDir()
		folder := filepath.Join(dir, ".devcontainer")
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := block(folder); err != nil {
			t.Fatal(err)
		}
		if err := r.files.build(dir, r.plan, []byte(`{}`)); err == nil {
			t.Errorf("%s: built", name)
		}
	}
}
