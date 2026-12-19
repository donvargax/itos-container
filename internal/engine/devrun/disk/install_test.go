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
		if plain(value, "") != want {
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

const piInstallJSON = `{"name":"pi","package":"@earendil-works/pi-coding-agent","version":"1.4.0","integrity":"sha512-ab+/9=="}`

func piSettings(grants, features, installs string) string {
	return strings.TrimSuffix(planSettings(grants, features), "}") + `,"installs":` + installs + `}`
}

func TestAPlanWithAPiLoginNamesItsFileAndTheInstallItAdds(t *testing.T) {
	grants := `[{"kind":"pi-login","source":"/home/p/auth.json","target":"/t"}]`
	plan, err := Files{}.plan(piSettings(grants, `[]`, `[`+piInstallJSON+`]`))
	if err != nil {
		t.Fatal(err)
	}
	if plan.PiLogin != "/home/p/auth.json" || plan.Token != "" || plan.Additional != `{"./itos-container-pi":{}}` || len(plan.Installs) != 1 {
		t.Fatalf("plan %+v", plan)
	}
	got := plan.Installs[0]
	script := got.Files["install.sh"]
	if got.Name != "itos-container-pi" || !strings.HasPrefix(script, "#!/bin/sh\nset -eu\npackage=@earendil-works/pi-coding-agent\nversion=1.4.0\nsum=sha512-ab+/9==\n") {
		t.Errorf("install %q %q", got.Name, script)
	}
	if manifest := got.Files["devcontainer-feature.json"]; !strings.Contains(manifest, `"id":"itos-container-pi"`) || !strings.Contains(manifest, `"version":"1.4.0"`) {
		t.Errorf("manifest %s", manifest)
	}
}

func TestAPlanWithATokenAndAPiLoginAddsBothFeatures(t *testing.T) {
	grants := `[{"kind":"claude-token","source":"/c","target":"/t"},{"kind":"pi-login","source":"/a","target":"/t"}]`
	features := `[{"id":"` + claudeID + `","type":"oci","digest":"` + claudeDigest + `"}]`
	plan, err := Files{}.plan(piSettings(grants, features, `[`+piInstallJSON+`]`))
	want := `{"./itos-container-pi":{},"ghcr.io/anthropics/devcontainer-features/claude-code@` + claudeDigest + `":{}}`
	if err != nil || plan.Additional != want || len(plan.Pins) != 0 {
		t.Errorf("plan %+v, %v", plan, err)
	}
}

func TestAnInstallTheProductCannotMakeIsAnError(t *testing.T) {
	for name, installs := range map[string]string{
		"unknown":               `[{"name":"other","package":"p","version":"1","integrity":"i"}]`,
		"no package":            `[{"name":"pi","version":"1","integrity":"i"}]`,
		"a shell in the name":   `[{"name":"pi","package":"p;x","version":"1","integrity":"i"}]`,
		"a shell in the pin":    `[{"name":"pi","package":"p","version":"1 x","integrity":"i"}]`,
		"a quote in the digest": `[{"name":"pi","package":"p","version":"1","integrity":"i'"}]`,
	} {
		if plan, err := (Files{}).plan(piSettings(`[]`, `[]`, installs)); err == nil {
			t.Errorf("%s: plan %+v", name, plan)
		}
	}
}

func TestAPlainWordIsLettersDigitsDotsDashesAndTheNamedCharacters(t *testing.T) {
	for _, word := range []string{"a", "z", "A", "Z", "0", "9", ".", "-", "@"} {
		if !plain(word, "@") {
			t.Errorf("%q is refused", word)
		}
	}
	for _, word := range []string{"", "`", "{", "[", ":", "/", " ", "$"} {
		if plain(word, "@") {
			t.Errorf("%q is accepted", word)
		}
	}
}

func TestAnInstallIsWrittenBesideTheCopysConfigurationWhichBecomesTheWorkspace(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Locals = nil
	r.files.Digest = nil
	r.plan.Installs = []port.Install{{Name: "itos-container-pi", Files: map[string]string{"install.sh": "script", "devcontainer-feature.json": "{}"}}}
	got, err := r.files.Prepare(r.plan)
	if err != nil || got.Workspace == r.plan.Root {
		t.Fatalf("got %+v, %v", got, err)
	}
	script := filepath.Join(filepath.Dir(got.Config), "itos-container-pi", "install.sh")
	if data, err := os.ReadFile(script); err != nil || string(data) != "script" {
		t.Fatalf("%q, %v", data, err)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again != got {
		t.Errorf("a second run: %+v, %v", again, err)
	}
	// A copy whose install differs is left where it lies and another is made.
	if err := os.WriteFile(script, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if next, err := r.files.Prepare(r.plan); err != nil || next == got {
		t.Errorf("a changed install was used again: %+v, %v", next, err)
	}
	if err := os.Remove(script); err != nil {
		t.Fatal(err)
	}
	if next, err := r.files.Prepare(r.plan); err != nil || next == got {
		t.Errorf("a missing install was used again: %+v, %v", next, err)
	}
}

func TestAHarnessValueThatIsNotJSONFailsBesideThePiInstall(t *testing.T) {
	if got, err := additionalFeatures("not JSON", []port.Install{{Name: "itos-container-pi"}}); err == nil {
		t.Errorf("got %q", got)
	}
}

func TestAPiInstallThatCannotBeWrittenIsAnError(t *testing.T) {
	installs := []port.Install{{Name: "itos-container-pi", Files: map[string]string{"install.sh": "script"}}}
	for name, block := range map[string]func(dir string) error{
		"a file for the folder": func(dir string) error { return os.WriteFile(dir, nil, 0o600) },
		"a folder for the file": func(dir string) error { return os.MkdirAll(filepath.Join(dir, "install.sh"), 0o700) },
	} {
		folder := t.TempDir()
		if err := block(filepath.Join(folder, "itos-container-pi")); err != nil {
			t.Fatal(err)
		}
		if err := install(folder, installs); err == nil {
			t.Errorf("%s: written", name)
		}
	}
}

func TestThePiInstallTakesAFolderApartFromTheProjectsNestedLocalFeatures(t *testing.T) {
	approved := []approvedInstall{{Name: "pi", Package: "p", Version: "1", Integrity: "sha512-x"}}
	locals := []port.Local{{Relative: filepath.Join("itos-container-pi", "inner")}, {Relative: "itos-container-pi-2"}}
	installs, err := installsOf(approved, locals, ".")
	if err != nil || len(installs) != 1 || installs[0].Name != "itos-container-pi-3" {
		t.Fatalf("installs %+v, %v", installs, err)
	}
	if manifest := installs[0].Files["devcontainer-feature.json"]; !strings.Contains(manifest, `"id":"itos-container-pi-3"`) {
		t.Errorf("manifest %s", manifest)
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

func TestAnAgyInstallTheProductCannotMakeIsAnError(t *testing.T) {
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

func TestEachOfTheThreeInstallsKeepsClearOfANestedLocalFeature(t *testing.T) {
	approved := []approvedInstall{{Name: "agy", Version: "1", SHA256: "a"}, {Name: "codex", Version: "1", SHA256: "a"}, {Name: "pi", Package: "p", Version: "1", Integrity: "sha512-x"}}
	var locals []port.Local
	for _, a := range approved {
		locals = append(locals, port.Local{Relative: filepath.Join("itos-container-"+a.Name, "inner")})
	}
	installs, err := installsOf(approved, locals, ".")
	if err != nil || len(installs) != 3 {
		t.Fatalf("installs %+v, %v", installs, err)
	}
	for i, a := range approved {
		if want := "itos-container-" + a.Name + "-2"; installs[i].Name != want {
			t.Errorf("install %q, want %q", installs[i].Name, want)
		}
	}
}
