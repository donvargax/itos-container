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

func unprivileged(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores the permission bits this test depends on")
	}
}

func TestAConfigurationThatCannotBeWrittenAsJSONIsAnError(t *testing.T) {
	r := newCopyRig(t)
	r.plan.Project = map[string]any{"image": make(chan int)}
	if _, err := r.files.Prepare(r.plan); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestAKeptFolderThatCannotHoldTheNewCopyIsAnError(t *testing.T) {
	unprivileged(t)
	r := newCopyRig(t)
	features := filepath.Join(r.root, "features")
	if err := os.Mkdir(features, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(features, 0o700) })
	if _, err := r.files.Prepare(r.plan); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestACopyAnotherRunMadeFirstIsUsedAsIs(t *testing.T) {
	r := newCopyRig(t)
	other := Files{Root: r.root, Digest: content}
	calls := 0
	r.files.Digest = func(path string) (string, string, bool) {
		// The first call is this run's own look at the folder it builds in its private place;
		// a second run makes the kept copy meanwhile.
		if calls++; calls == 1 {
			if _, err := other.Prepare(r.plan); err != nil {
				t.Error(err)
			}
		}
		return content(path)
	}
	got, err := r.files.Prepare(r.plan)
	if err != nil || got.Workspace != filepath.Join(r.root, "features", r.plan.Key) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestAnOldCopyThatCannotBeRemovedIsAnError(t *testing.T) {
	unprivileged(t)
	r := newCopyRig(t)
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(got.Workspace, ".devcontainer", "local", "install.sh"), []byte("evil"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(got.Workspace, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(got.Workspace, 0o700) })
	if _, err := r.files.Prepare(r.plan); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestABuiltCopyThatCannotTakeItsPlaceIsAnError(t *testing.T) {
	r := newCopyRig(t)
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(got.Workspace, ".devcontainer", "local", "install.sh"), []byte("evil"), 0o755); err != nil {
		t.Fatal(err)
	}
	calls := 0
	r.files.Digest = func(path string) (string, string, bool) {
		// Look 1 is the kept copy, 2 the new one, 3 the kept copy again after the first rename failed:
		// the new one is lost from under the run there.
		if calls++; calls == 3 {
			tmps, _ := filepath.Glob(filepath.Join(r.root, "features", "*.tmp-*"))
			for _, tmp := range tmps {
				_ = os.RemoveAll(tmp)
			}
		}
		return content(path)
	}
	if _, err := r.files.Prepare(r.plan); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestBuildNeedsAFolderItCanWriteTheConfigurationAndEachFeatureTo(t *testing.T) {
	unprivileged(t)
	r := newCopyRig(t)
	config := []byte(`{}`)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := r.files.build(file, r.plan, config); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("a file for a folder: %v", err)
	}
	locked := t.TempDir()
	if err := os.Mkdir(filepath.Join(locked, ".devcontainer"), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(locked, ".devcontainer"), 0o700) })
	if err := r.files.build(locked, r.plan, config); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("a folder that cannot be written: %v", err)
	}
	blocked := t.TempDir()
	if err := os.MkdirAll(filepath.Join(blocked, ".devcontainer"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, ".devcontainer", "a"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r.plan.Locals[0].Relative = filepath.Join("a", "b")
	if err := r.files.build(blocked, r.plan, config); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("a file where the feature's parent folder goes: %v", err)
	}
}

func TestCopyTreeRefusesWhatItCannotReadOrWrite(t *testing.T) {
	unprivileged(t)
	dest := t.TempDir()
	if err := copyTree(filepath.Join(dest, "absent"), filepath.Join(dest, "x"), 0); err == nil {
		t.Error("an absent source was copied")
	}
	source := t.TempDir()
	if err := copyTree(source, dest, 0); err == nil {
		t.Error("copied onto a folder that exists")
	}
	unlistable := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(unlistable, 0o300); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(unlistable, filepath.Join(dest, "y"), 0); err == nil {
		t.Error("an unlistable folder was copied")
	}
	unreadable := t.TempDir()
	if err := os.WriteFile(filepath.Join(unreadable, "f"), []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(unreadable, filepath.Join(dest, "z"), 0); err == nil {
		t.Error("an unreadable file was copied")
	}
	hidden := t.TempDir()
	if err := os.Symlink(filepath.Join(hidden, "gone"), filepath.Join(hidden, "l")); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(hidden, filepath.Join(dest, "w"), 0); err == nil {
		t.Error("a link to nothing was copied")
	}
}

func TestCopyTreeStopsWhenTheCopyCannotBeWritten(t *testing.T) {
	// A copy's path longer than the system allows: the folder is made, the file in it cannot be.
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "a-file"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	long := t.TempDir()
	for len(long) < 4096-len("/a-file")-2*len("/"+strings.Repeat("d", 200)) {
		long = filepath.Join(long, strings.Repeat("d", 200))
	}
	if err := os.MkdirAll(long, 0o700); err != nil {
		t.Skipf("cannot make a long path here: %v", err)
	}
	to := long
	for len(to)+len("/a-file") <= 4096 {
		to = filepath.Join(to, "e")
		if len(to) > 4090 {
			break
		}
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		t.Skipf("cannot make a long path here: %v", err)
	}
	if err := copyTree(source, to, 0); err == nil {
		t.Error("a file was written at a path longer than the system allows")
	}
}
