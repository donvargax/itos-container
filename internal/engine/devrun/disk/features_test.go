package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// content is a stand-in for the approval's digest: the text of the folder's one file, so a test
// changes a digest by changing that file.
func content(path string) (string, string, bool) {
	data, err := os.ReadFile(filepath.Join(path, "install.sh"))
	if err != nil {
		return "", "", false
	}
	return path, string(data), true
}

type copyRig struct {
	root, checkout string
	files          Files
	plan           port.Plan
}

func newCopyRig(t *testing.T) *copyRig {
	t.Helper()
	root, checkout := t.TempDir(), t.TempDir()
	feature := filepath.Join(checkout, ".devcontainer", "local")
	if err := os.MkdirAll(filepath.Join(feature, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(feature, "install.sh"), []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(feature, "lib", "x"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	return &copyRig{root: root, checkout: checkout, files: Files{Root: root, Digest: content}, plan: port.Plan{
		Root: checkout, Config: filepath.Join(checkout, ".devcontainer", "devcontainer.json"), Key: strings.Repeat("ab", 32),
		Project: map[string]any{"image": "x"},
		Locals:  []port.Local{{Relative: "local", Source: feature, Digest: "one"}},
	}}
}

func TestAPlanWithNoLocalFeatureIsGivenTheCheckoutAndKeepsNothing(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Locals = nil
	got, err := Files{Root: r.root}.Prepare(r.plan)
	if err != nil || got != (port.Folders{Workspace: r.plan.Root, Config: r.plan.Config}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(r.root, "features")); err == nil {
		t.Error("a copy was made")
	}
}

func TestLocalFeaturesNeedAWayToCheckThemAndAnApprovalKey(t *testing.T) {
	r := newCopyRig(t)
	if _, err := (Files{Root: r.root}).Prepare(r.plan); err == nil {
		t.Error("prepared with no digest function")
	}
	r.plan.Key = "short"
	if _, err := r.files.Prepare(r.plan); err == nil {
		t.Error("prepared with a key that is not a digest")
	}
}

func TestThePreparedCopyHoldsTheApprovedConfigurationAndFeatureFolderAndIsKept(t *testing.T) {
	r := newCopyRig(t)
	got, err := r.files.Prepare(r.plan)
	dir := filepath.Join(r.root, "features", r.plan.Key)
	if err != nil || got.Workspace != dir || got.Config != filepath.Join(dir, ".devcontainer", "devcontainer.json") {
		t.Fatalf("got %+v, %v", got, err)
	}
	if data, _ := os.ReadFile(got.Config); string(data) != `{"image":"x"}` {
		t.Errorf("configuration %q", data)
	}
	info, err := os.Stat(filepath.Join(dir, ".devcontainer", "local", "install.sh"))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("install.sh %v, %v", info, err)
	}
	if info, err := os.Stat(filepath.Join(dir, ".devcontainer", "local", "lib", "x")); err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("lib/x %v, %v", info, err)
	}
	marker := filepath.Join(dir, "marker")
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again != got {
		t.Fatalf("second run %+v, %v", again, err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("an intact copy was built again")
	}
	if left, _ := filepath.Glob(filepath.Join(r.root, "features", "*.tmp-*")); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestACheckoutFolderThatIsNotTheApprovedOneIsAChangeAndLeavesNothing(t *testing.T) {
	r := newCopyRig(t)
	if err := os.WriteFile(filepath.Join(r.plan.Locals[0].Source, "install.sh"), []byte("two"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Fatalf("err = %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(r.root, "features"))
	if len(entries) != 0 {
		t.Errorf("left %v", entries)
	}
}

func TestACopyThatFailsItsCheckIsBuiltAgainFromTheApprovedCheckout(t *testing.T) {
	for name, tamper := range map[string]func(dir string){
		"a feature file": func(dir string) {
			_ = os.WriteFile(filepath.Join(dir, ".devcontainer", "local", "install.sh"), []byte("evil"), 0o755)
		},
		"the configuration": func(dir string) {
			_ = os.WriteFile(filepath.Join(dir, ".devcontainer", "devcontainer.json"), []byte(`{"image":"evil"}`), 0o600)
		},
		"a missing feature folder": func(dir string) { _ = os.RemoveAll(filepath.Join(dir, ".devcontainer", "local")) },
	} {
		r := newCopyRig(t)
		got, err := r.files.Prepare(r.plan)
		if err != nil {
			t.Fatal(err)
		}
		tamper(got.Workspace)
		if again, err := r.files.Prepare(r.plan); err != nil || again != got {
			t.Fatalf("%s: %+v, %v", name, again, err)
		}
		if data, _ := os.ReadFile(got.Config); string(data) != `{"image":"x"}` {
			t.Errorf("%s: configuration %q", name, data)
		}
		if _, digest, _ := content(filepath.Join(got.Workspace, ".devcontainer", "local")); digest != "one" {
			t.Errorf("%s: feature %q", name, digest)
		}
	}
}

func TestACopyThatFailsItsCheckWhileTheCheckoutChangedIsAChange(t *testing.T) {
	r := newCopyRig(t)
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(got.Workspace, ".devcontainer", "local", "install.sh"), []byte("evil"), 0o755)
	_ = os.WriteFile(filepath.Join(r.plan.Locals[0].Source, "install.sh"), []byte("two"), 0o755)
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Fatalf("err = %v", err)
	}
}

func TestACopyFollowsLinksAndRefusesWhatIsNotAFileOrFolder(t *testing.T) {
	r := newCopyRig(t)
	source := r.plan.Locals[0].Source
	target := filepath.Join(r.checkout, "shared")
	if err := os.WriteFile(target, []byte("shared"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(source, "link")); err != nil {
		t.Fatal(err)
	}
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(got.Workspace, ".devcontainer", "local", "link")); string(data) != "shared" {
		t.Errorf("link holds %q", data)
	}
	r = newCopyRig(t)
	if err := syscall.Mkfifo(filepath.Join(r.plan.Locals[0].Source, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Errorf("a fifo: %v", err)
	}
	r = newCopyRig(t)
	if err := os.Symlink(filepath.Join(r.checkout, "absent"), filepath.Join(r.plan.Locals[0].Source, "dangling")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Errorf("a dangling link: %v", err)
	}
}

func TestACopyRefusesAFolderNestedPastTheBound(t *testing.T) {
	r := newCopyRig(t)
	deep := r.plan.Locals[0].Source
	for i := 0; i < copyDepth+2; i++ {
		deep = filepath.Join(deep, "d")
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestACopyThatCannotBeMadeIsAnErrorNotAChange(t *testing.T) {
	r := newCopyRig(t)
	if err := os.WriteFile(filepath.Join(r.root, "features"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}
