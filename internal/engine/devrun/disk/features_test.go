package disk

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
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

func TestACopyThatFailsItsCheckIsLeftAndTheNextPlaceTakesANewOne(t *testing.T) {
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
		first, err := r.files.Prepare(r.plan)
		if err != nil {
			t.Fatal(err)
		}
		tamper(first.Workspace)
		before := snapshot(t, first.Workspace)
		got, err := r.files.Prepare(r.plan)
		if err != nil || got.Workspace != first.Workspace+".1" {
			t.Fatalf("%s: %+v, %v", name, got, err)
		}
		if data, _ := os.ReadFile(got.Config); string(data) != `{"image":"x"}` {
			t.Errorf("%s: configuration %q", name, data)
		}
		if _, digest, _ := content(filepath.Join(got.Workspace, ".devcontainer", "local")); digest != "one" {
			t.Errorf("%s: feature %q", name, digest)
		}
		// The damaged copy is not deleted or written to: a run may still be reading it.
		if after := snapshot(t, first.Workspace); !reflect.DeepEqual(before, after) {
			t.Errorf("%s: the damaged copy changed: %v, now %v", name, before, after)
		}
		if again, err := r.files.Prepare(r.plan); err != nil || again != got {
			t.Errorf("%s: a later run got %+v, %v, not %+v", name, again, err, got)
		}
	}
}

// snapshot is every file below dir with its content, to see that a folder was left alone.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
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

func TestACopyKeepsALinkAsALinkAndNeverReadsWhatItPointsToAndRefusesWhatIsNotAFileOrFolder(t *testing.T) {
	r := newCopyRig(t)
	source := r.plan.Locals[0].Source
	// A file outside the checkout that its owner cannot read, and a link to nothing and to the folder.
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(secret, 0); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{"secret": secret, "dangling": filepath.Join(r.checkout, "absent"), "loop": ".", "relative": "lib/x"}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(source, name)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	for name, target := range links {
		held, err := os.Readlink(filepath.Join(got.Workspace, ".devcontainer", "local", name))
		if err != nil || held != target {
			t.Errorf("%s: kept %q, %v; want a link to %q", name, held, err, target)
		}
	}
	r = newCopyRig(t)
	if err := syscall.Mkfifo(filepath.Join(r.plan.Locals[0].Source, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Errorf("a fifo: %v", err)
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

func TestACopyWithNoPlaceLeftIsAnErrorAndDeletesNothing(t *testing.T) {
	r := newCopyRig(t)
	features := filepath.Join(r.root, "features")
	var kept []string
	for slot := 0; slot < copySlots; slot++ {
		dir := filepath.Join(features, r.plan.Key)
		if slot > 0 {
			dir += "." + strconv.Itoa(slot)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "damaged"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		kept = append(kept, dir)
	}
	if _, err := r.files.Prepare(r.plan); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
	for _, dir := range kept {
		if _, err := os.Stat(filepath.Join(dir, "damaged")); err != nil {
			t.Errorf("%s: %v", dir, err)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(features, "*.tmp-*")); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

// Two runs of one approval at once: each ends with the same, whole copy, and neither removes what
// the other publishes.
func TestRunsOfOneApprovalAtOnceShareOneCopy(t *testing.T) {
	r := newCopyRig(t)
	const runs = 8
	got := make([]port.Folders, runs)
	errs := make([]error, runs)
	var wg sync.WaitGroup
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = r.files.Prepare(r.plan)
		}()
	}
	wg.Wait()
	for i := range got {
		if errs[i] != nil || got[i] != got[0] {
			t.Fatalf("run %d: %+v, %v; run 0: %+v", i, got[i], errs[i], got[0])
		}
	}
	if !r.files.intact(got[0].Workspace, r.plan, []byte(`{"image":"x"}`)) {
		t.Error("the shared copy is not intact")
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
	if err := copyTree(filepath.Join(dest, "absent"), filepath.Join(dest, "x"), 0); !errors.Is(err, port.ErrChanged) {
		t.Errorf("an absent source: %v", err)
	}
	source := t.TempDir()
	if err := copyTree(source, dest, 0); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("onto a folder that exists, which is a failure to write: %v", err)
	}
	unlistable := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(unlistable, 0o300); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(unlistable, filepath.Join(dest, "y"), 0); !errors.Is(err, port.ErrChanged) {
		t.Errorf("an unlistable folder: %v", err)
	}
	// A folder that can be listed but not searched: its entries are named and cannot be looked at.
	unsearchable := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(unsearchable, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unsearchable, "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unsearchable, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unsearchable, 0o700) })
	if err := copyTree(unsearchable, filepath.Join(dest, "v"), 0); !errors.Is(err, port.ErrChanged) {
		t.Errorf("an unsearchable folder: %v", err)
	}
	unreadable := t.TempDir()
	if err := os.WriteFile(filepath.Join(unreadable, "f"), []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(unreadable, filepath.Join(dest, "z"), 0); !errors.Is(err, port.ErrChanged) {
		t.Errorf("an unreadable file: %v", err)
	}
	hidden := t.TempDir()
	if err := os.Symlink(filepath.Join(hidden, "gone"), filepath.Join(hidden, "l")); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(hidden, filepath.Join(dest, "w"), 0); err != nil {
		t.Errorf("a link to nothing is a link: %v", err)
	}
	if text, err := os.Readlink(filepath.Join(dest, "w", "l")); err != nil || text != filepath.Join(hidden, "gone") {
		t.Errorf("kept %q, %v", text, err)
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
	if err := copyTree(source, to, 0); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("a file written at a path longer than the system allows: %v", err)
	}
}

// withLock gives the rig an approved lock file beside its configuration.
func withLock(t *testing.T, r *copyRig, text string) {
	t.Helper()
	path := filepath.Join(r.checkout, ".devcontainer", "devcontainer-lock.json")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	r.plan.Lock = port.Lock{Source: path, Digest: digestOf([]byte(text))}
}

func TestTheCopyHoldsTheApprovedLockFileBesideItsConfiguration(t *testing.T) {
	r := newCopyRig(t)
	withLock(t, r, `{"features":{}}`)
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(filepath.Dir(got.Config), "devcontainer-lock.json")); string(data) != `{"features":{}}` {
		t.Errorf("lock %q", data)
	}
	if again, err := r.files.Prepare(r.plan); err != nil || again != got {
		t.Errorf("a second run: %+v, %v", again, err)
	}
}

func TestALockFileThatIsNotTheApprovedOneIsAChange(t *testing.T) {
	for name, change := range map[string]func(r *copyRig){
		"other bytes": func(r *copyRig) { _ = os.WriteFile(r.plan.Lock.Source, []byte(`{"features":{"a":{}}}`), 0o600) },
		"absent":      func(r *copyRig) { _ = os.Remove(r.plan.Lock.Source) },
		"a folder": func(r *copyRig) {
			_ = os.Remove(r.plan.Lock.Source)
			_ = os.Mkdir(r.plan.Lock.Source, 0o700)
		},
		"over the bound": func(r *copyRig) {
			_ = os.WriteFile(r.plan.Lock.Source, make([]byte, lockBound+1), 0o600)
		},
	} {
		r := newCopyRig(t)
		withLock(t, r, `{"features":{}}`)
		change(r)
		if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
			t.Errorf("%s: %v", name, err)
		}
		if entries, _ := os.ReadDir(filepath.Join(r.root, "features")); len(entries) != 0 {
			t.Errorf("%s: left %v", name, entries)
		}
	}
}

func TestAnUnreadableLockFileIsAChange(t *testing.T) {
	unprivileged(t)
	r := newCopyRig(t)
	withLock(t, r, `{}`)
	if err := os.Chmod(r.plan.Lock.Source, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.files.Prepare(r.plan); !errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestALockFileThatCannotBeWrittenIsAnErrorNotAChange(t *testing.T) {
	unprivileged(t)
	r := newCopyRig(t)
	withLock(t, r, `{}`)
	dir := t.TempDir()
	folder := filepath.Join(dir, ".devcontainer")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(folder, "devcontainer-lock.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := r.files.build(dir, r.plan, []byte(`{}`)); err == nil || errors.Is(err, port.ErrChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestACopyWhoseLockFileWasChangedFailsItsCheck(t *testing.T) {
	for name, change := range map[string]func(path string){
		"other bytes": func(path string) { _ = os.WriteFile(path, []byte("x"), 0o600) },
		"removed":     func(path string) { _ = os.Remove(path) },
	} {
		r := newCopyRig(t)
		withLock(t, r, `{}`)
		first, err := r.files.Prepare(r.plan)
		if err != nil {
			t.Fatal(err)
		}
		change(filepath.Join(filepath.Dir(first.Config), "devcontainer-lock.json"))
		got, err := r.files.Prepare(r.plan)
		if err != nil || got.Workspace != first.Workspace+".1" {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

func TestAConfigurationInAFolderBelowDevcontainerKeepsItsPlaceInTheCopy(t *testing.T) {
	r := newCopyRig(t)
	r.plan.ConfigDir = "service"
	r.plan.Config = filepath.Join(r.checkout, ".devcontainer", "service", "devcontainer.json")
	withLock(t, r, `{}`)
	got, err := r.files.Prepare(r.plan)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(got.Workspace, ".devcontainer", "service", "devcontainer.json"); got.Config != want {
		t.Errorf("config %s, want %s", got.Config, want)
	}
	for _, name := range []string{"devcontainer.json", "devcontainer-lock.json"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(got.Config), name)); err != nil {
			t.Error(err)
		}
	}
	if _, digest, _ := content(filepath.Join(got.Workspace, ".devcontainer", "local")); digest != "one" {
		t.Errorf("feature %q", digest)
	}
}
