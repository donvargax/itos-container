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
