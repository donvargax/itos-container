package disk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

const codexSHA = "385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850"

func codexPlanSettings(credentials, features, installs string) string {
	return strings.Replace(planSettings(credentials, features), `{"checkout"`, `{"installs":`+installs+`,"checkout"`, 1)
}

func TestAPlanWithACodexLoginNamesItsDirectoryAndTheApprovedInstall(t *testing.T) {
	grants := `[{"kind":"codex-login","source":"/home/p/.codex-login/auth.json","target":"/t"}]`
	installs := `[{"name":"codex","version":"0.177.3","sha256":"` + codexSHA + `"}]`
	plan, err := Files{}.plan(codexPlanSettings(grants, `[]`, installs))
	if err != nil {
		t.Fatal(err)
	}
	if plan.CodexLogin != "/home/p/.codex-login" || plan.Token != "" || plan.Additional != `{"./itos-container-codex":{}}` || len(plan.Installs) != 1 {
		t.Fatalf("plan %+v", plan)
	}
	got := plan.Installs[0]
	if got.Name != "itos-container-codex" || got.Files["devcontainer-feature.json"] != `{"id":"itos-container-codex","name":"codex 0.177.3","version":"0.177.3"}` {
		t.Errorf("install %+v", got)
	}
	script := got.Files["install.sh"]
	for _, part := range []string{"\nversion=0.177.3\n", "\nsum=" + codexSHA + "\n", "releases/download/rust-v$version/codex-package-x86_64-unknown-linux-musl.tar.gz", `echo "$sum  $tarball" | sha256sum -c -`} {
		if !strings.Contains(script, part) {
			t.Errorf("install.sh lacks %q", part)
		}
	}
	if check := strings.Index(script, "sha256sum -c"); check > strings.Index(script, "tar -xzf") {
		t.Error("the package is opened before its digest is checked")
	}
}

func TestAPlanWithBothHarnessesAddsBothFeatures(t *testing.T) {
	grants := `[{"kind":"claude-token","source":"/s","target":"/t"},{"kind":"codex-login","source":"/h/.codex-login/auth.json","target":"/t"}]`
	features := `[{"id":"` + claudeID + `","type":"oci","digest":"` + claudeDigest + `"}]`
	plan, err := Files{}.plan(codexPlanSettings(grants, features, `[{"name":"codex","version":"1","sha256":"a"}]`))
	want := `{"./itos-container-codex":{},"ghcr.io/anthropics/devcontainer-features/claude-code@` + claudeDigest + `":{}}`
	if err != nil || plan.Additional != want || len(plan.Pins) != 0 {
		t.Fatalf("plan %+v, %v", plan, err)
	}
}

func TestAPlanRefusesAnInstallTheProductCannotMake(t *testing.T) {
	for name, installs := range map[string]string{
		"unknown":        `[{"name":"other","version":"1","sha256":"a"}]`,
		"no version":     `[{"name":"codex","version":"","sha256":"a"}]`,
		"shell text":     `[{"name":"codex","version":"1;x","sha256":"a"}]`,
		"a shell digest": `[{"name":"codex","version":"1","sha256":"$(x)"}]`,
	} {
		if plan, err := (Files{}).plan(codexPlanSettings(`[]`, `[]`, installs)); err == nil {
			t.Errorf("%s: plan %+v", name, plan)
		}
	}
}

func TestAWordOfTheScriptIsLettersDigitsDotsAndDashes(t *testing.T) {
	for value, want := range map[string]bool{"0.177.3-beta": true, "09azAZ": true, "": false, "a b": false, "a/b": false, "a:b": false, "a`b": false, "a{b": false, "a@b": false, "a[b": false} {
		if plain(value) != want {
			t.Errorf("plain(%q) = %v", value, !want)
		}
	}
}

func TestAnInstallIsKeptInACopyThatIsTheWorkspaceAndMadeAgainWhenItDiffers(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Locals = nil
	r.files.Digest = nil
	r.plan.ConfigDir = "."
	r.plan.Installs = []port.Install{{Name: "itos-container-codex", Files: map[string]string{"install.sh": "one", "devcontainer-feature.json": "{}"}}}
	got, err := r.files.Prepare(r.plan)
	kept := filepath.Join(r.root, "features", r.plan.Key)
	if err != nil || got.Workspace != kept || got.Config != filepath.Join(kept, ".devcontainer", "devcontainer.json") {
		t.Fatalf("got %+v, %v", got, err)
	}
	script := filepath.Join(filepath.Dir(got.Config), "itos-container-codex", "install.sh")
	if data, err := os.ReadFile(script); err != nil || string(data) != "one" {
		t.Fatalf("install.sh %q, %v", data, err)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again != got {
		t.Fatalf("a second run: %+v, %v", again, err)
	}
	if err := os.WriteFile(script, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again.Workspace != kept+".1" {
		t.Fatalf("after a change: %+v, %v", again, err)
	}
}

func TestAdditionalFeaturesThatAreNotAnObjectAreAnError(t *testing.T) {
	if got, err := additionalFeatures("not JSON", []port.Install{{Name: "x"}}); err == nil {
		t.Errorf("got %q", got)
	}
}

func TestAnInstallThatCannotBeWrittenIsAnError(t *testing.T) {
	installs := []port.Install{{Name: "x", Files: map[string]string{"install.sh": "a"}}}
	for name, block := range map[string]func(folder string) error{
		"a file for the folder": func(folder string) error { return os.WriteFile(filepath.Join(folder, "x"), nil, 0o600) },
		"a folder for the file": func(folder string) error { return os.MkdirAll(filepath.Join(folder, "x", "install.sh"), 0o700) },
	} {
		folder := t.TempDir()
		if err := block(folder); err != nil {
			t.Fatal(err)
		}
		if err := install(folder, installs); err == nil {
			t.Errorf("%s: installed", name)
		}
	}
}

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
