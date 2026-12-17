package disk

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

func TestPlanReadsTheCheckoutTheManifestAndTheEngine(t *testing.T) {
	raw := `{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"unix:///s"},"host":{"uid":"1001","gid":1002},"manifest":{"image":"img","workspaceFolder":"/workspace/sub","configuration":{"image":"img","mounts":["m"],"remoteUser":"node","n":1.50}},"other":1}`
	sum := sha256.Sum256([]byte(raw))
	key := hex.EncodeToString(sum[:])
	got, err := Files{}.plan(raw)
	want := port.Plan{Root: "/c", Config: "/c/.devcontainer/devcontainer.json", Endpoint: "unix:///s", UID: "1001", GID: "1002", Workspace: "/workspace/sub", Project: map[string]any{"image": "img", "mounts": []any{"m"}, "remoteUser": "node", "n": json.Number("1.50")}, Key: key, ConfigDir: "."}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("plan = %+v, %v", got, err)
	}
}

func TestPlanMarksARunWhoseNetworkModeIsOpen(t *testing.T) {
	for mode, open := range map[string]bool{"open": true, "offline": false, "allowlist": false, "": false} {
		raw := `{"checkout":{"root":"/c"},"policy":{"manifest":"m","network":{"mode":"` + mode + `"}},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub","configuration":{"image":"img"}}}`
		got, err := Files{}.plan(raw)
		if err != nil || got.Open != open {
			t.Errorf("mode %q: Open = %v, %v; want %v", mode, got.Open, err, open)
		}
	}
}

func TestPlanRefusesSettingsThatLackAMember(t *testing.T) {
	for _, settings := range []string{
		`not json`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/other"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/workspaces/x"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/workspacex"}}`,
		`{"checkout":{"root":"relative"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":""},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"-2"},"manifest":{"image":"img","workspaceFolder":"/workspace/sub"}}`,
	} {
		if _, err := (Files{}).plan(settings); err == nil {
			t.Errorf("accepted %q", settings)
		}
	}
}

func TestCreateMakesAPrivateDirectoryAndAnEnvironmentFileAnyoneCanWrite(t *testing.T) {
	root := t.TempDir()
	dir, err := Files{Root: root}.Create("tok")
	if err != nil {
		t.Fatal(err)
	}
	runs := filepath.Join(root, "runs")
	for path, want := range map[string]os.FileMode{runs: 0o700, filepath.Join(runs, "tok"): 0o700, dir.Environment(): 0o666} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v, %v want %v", path, info, err, want)
		}
	}
	if info, _ := os.Stat(dir.Environment()); info.Size() != 0 || dir.Environment() != filepath.Join(runs, "tok", "environment") {
		t.Errorf("environment file %q has %d bytes", dir.Environment(), info.Size())
	}
	if _, err := (Files{Root: root}).Create("tok"); err == nil {
		t.Error("created the same run directory twice")
	}
}

func TestCreateFailsWhereTheRootCannotHoldRuns(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (Files{Root: file}).Create("tok"); err == nil {
		t.Error("created a run under a file")
	}
}

func TestWriteMakesAPrivateConfigurationAndRemoveLeavesNothing(t *testing.T) {
	root := t.TempDir()
	dir, err := Files{Root: root}.Create("tok")
	if err != nil {
		t.Fatal(err)
	}
	path, err := dir.Write(map[string]any{"image": "x"})
	if err != nil || path != filepath.Join(root, "runs", "tok", "override.json") {
		t.Fatalf("path %q, %v", path, err)
	}
	data, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if string(data) != `{"image":"x"}` || info.Mode().Perm() != 0o600 {
		t.Errorf("file %q mode %v", data, info.Mode())
	}
	if _, err := dir.Write(map[string]any{"a": 1}); err == nil {
		t.Error("overwrote the configuration")
	}
	if _, err := dir.Write(map[string]any{"f": make(chan int)}); err == nil {
		t.Error("wrote what cannot be encoded")
	}
	if err := dir.Remove(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "runs")); !os.IsNotExist(err) {
		t.Errorf("the runs directory outlived its last run: %v", err)
	}
}

func TestRemoveKeepsTheRunsDirectoryWhileAnotherRunHoldsOne(t *testing.T) {
	root := t.TempDir()
	first, _ := Files{Root: root}.Create("a")
	if _, err := (Files{Root: root}).Create("b"); err != nil {
		t.Fatal(err)
	}
	if err := first.Remove(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "runs", "b")); err != nil {
		t.Errorf("another run's directory went: %v", err)
	}
}

// shortDir is a directory whose paths fit a Unix socket's name.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "sk")
	if err != nil {
		dir = t.TempDir()
	} else {
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
	}
	return dir
}

func listen(t *testing.T, path string) {
	t.Helper()
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Skip("no Unix socket here:", err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	t.Cleanup(func() { _ = l.Close() })
}

func TestSocketsRefusesAnyUnixSocketAtAnyDepthIncludingGit(t *testing.T) {
	for _, where := range []string{"s", "a/b/s", ".git/s"} {
		root := shortDir(t)
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, where)), 0o700); err != nil {
			t.Fatal(err)
		}
		listen(t, filepath.Join(root, where))
		if err := (Files{}).Sockets(port.Plan{Root: root}); !errors.Is(err, port.ErrSocket) {
			t.Errorf("%s: err = %v", where, err)
		}
	}
}

func TestSocketsAcceptsAnOrdinaryCheckoutAndDoesNotFollowSymlinks(t *testing.T) {
	root, outside := shortDir(t), shortDir(t)
	listen(t, filepath.Join(outside, "s"))
	for path, data := range map[string]string{"a": "x", ".git/config": "y"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(outside, "s"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "dir")); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).Sockets(port.Plan{Root: root}); err != nil {
		t.Errorf("err = %v", err)
	}
}

func TestSocketsReportsACheckoutItCannotScan(t *testing.T) {
	err := (Files{}).Sockets(port.Plan{Root: filepath.Join(t.TempDir(), "missing")})
	if err == nil || errors.Is(err, port.ErrSocket) {
		t.Errorf("err = %v", err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "locked"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "locked"), 0o700) })
	if os.Geteuid() != 0 {
		if err := (Files{}).Sockets(port.Plan{Root: root}); err == nil || errors.Is(err, port.ErrSocket) {
			t.Errorf("unreadable directory: err = %v", err)
		}
	}
}

func TestPlanBuildsTheProjectFromTheApprovedConfigurationOnly(t *testing.T) {
	settings := `{"checkout":{"root":"/c"},"policy":{"manifest":"m.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img","runArgs":["--x"],"remoteUser":"1"}}}`
	got, err := Files{}.plan(settings)
	want := map[string]any{"image": "img", "runArgs": []any{"--x"}, "remoteUser": "1"}
	if err != nil || !reflect.DeepEqual(got.Project, want) {
		t.Errorf("project = %v, %v", got.Project, err)
	}
	for _, bad := range []string{`"manifest":{"image":"img","workspaceFolder":"/workspace"}`, `"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{}}`, `"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":[1]}`} {
		settings = `{"checkout":{"root":"/c"},"policy":{"manifest":"m.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},` + bad + `}`
		if _, err := (Files{}).plan(settings); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestPlanRefusesAManifestWithoutAnImage(t *testing.T) {
	settings := `{"checkout":{"root":"/c"},"policy":{"manifest":"m.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/workspace"}}`
	if _, err := (Files{}).plan(settings); err == nil {
		t.Error("accepted settings with no image")
	}
}

func TestPlanTakesTheApprovedLocalFeaturesAndSkipsTheOthers(t *testing.T) {
	const base = `{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}}`
	got, err := Files{}.plan(base + `,"devcontainer":{"features":[` +
		`{"type":"oci","digest":"sha256:1","path":null},` +
		`{"type":"file-path","digest":"sha256:2","path":".devcontainer/lf"},` +
		`{"type":"file-path","digest":"sha256:3","path":".devcontainer/sub/lg"}]}}`)
	want := []port.Local{{Relative: "lf", Source: "/c/.devcontainer/lf", Digest: "sha256:2"}, {Relative: "sub/lg", Source: "/c/.devcontainer/sub/lg", Digest: "sha256:3"}}
	if err != nil || !reflect.DeepEqual(got.Locals, want) || len(got.Key) != 64 {
		t.Errorf("locals = %+v, key %q, %v", got.Locals, got.Key, err)
	}
	for name, feature := range map[string]string{
		"no folder":         `{"type":"file-path","digest":"sha256:2"}`,
		"no digest":         `{"type":"file-path","path":".devcontainer/lf"}`,
		"outside":           `{"type":"file-path","digest":"sha256:2","path":"other/lf"}`,
		"the folder itself": `{"type":"file-path","digest":"sha256:2","path":".devcontainer"}`,
		"above it":          `{"type":"file-path","digest":"sha256:2","path":"."}`,
		"a sibling":         `{"type":"file-path","digest":"sha256:2","path":".devcontainer/../x"}`,
	} {
		if _, err := (Files{}).plan(base + `,"devcontainer":{"features":[` + feature + `]}}`); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPlanKeepsAConfigurationBelowDevcontainerInItsPlaceAndBoundsFeaturesByTheFolder(t *testing.T) {
	plan := func(manifest, feature string) (port.Plan, error) {
		return Files{}.plan(`{"checkout":{"root":"/c"},"policy":{"manifest":"` + manifest + `"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}},"devcontainer":{"features":[{"type":"file-path","digest":"sha256:2","path":"` + feature + `"}]}}`)
	}
	got, err := plan(".devcontainer/service/devcontainer.json", ".devcontainer/shared-feature")
	if err != nil || got.ConfigDir != "service" || got.Locals[0].Relative != "shared-feature" {
		t.Errorf("nested: %+v, %v", got, err)
	}
	if got, err = plan(".devcontainer/service/devcontainer.json", ".devcontainer/service/own"); err != nil || got.Locals[0].Relative != "service/own" {
		t.Errorf("below the configuration: %+v, %v", got, err)
	}
	for name, feature := range map[string]string{"above the folder": "shared", "the folder itself": ".devcontainer"} {
		if _, err := plan(".devcontainer/service/devcontainer.json", feature); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// A configuration outside the folder is copied to its top, and its features lie below its own.
	if got, err = plan("conf/dc.json", "conf/lf"); err != nil || got.ConfigDir != "." || got.Locals[0].Relative != "lf" {
		t.Errorf("outside: %+v, %v", got, err)
	}
	if _, err = plan("conf/dc.json", ".devcontainer/lf"); err == nil {
		t.Error("a feature outside the configuration's folder was accepted")
	}
}

func TestPlanCarriesTheApprovedLockUnderTheCLIsNamingRule(t *testing.T) {
	plan := func(manifest, lock string) port.Plan {
		got, err := Files{}.plan(`{"checkout":{"root":"/c"},"policy":{"manifest":"` + manifest + `"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}},"devcontainer":{"features":[],"lock":` + lock + `}}`)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for name, c := range map[string]struct {
		manifest, lock string
		want           port.Lock
	}{
		"none":       {".devcontainer/devcontainer.json", `null`, port.Lock{}},
		"beside":     {".devcontainer/devcontainer.json", `"sha256:ab"`, port.Lock{Source: "/c/.devcontainer/devcontainer-lock.json", Digest: "sha256:ab"}},
		"a dot name": {".devcontainer.json", `"sha256:ab"`, port.Lock{Source: "/c/.devcontainer-lock.json", Digest: "sha256:ab"}},
		"nested":     {".devcontainer/service/devcontainer.json", `"sha256:ab"`, port.Lock{Source: "/c/.devcontainer/service/devcontainer-lock.json", Digest: "sha256:ab"}},
	} {
		if got := plan(c.manifest, c.lock).Lock; got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

// plan reads the settings as a run in the checkout /c does.
func (f Files) plan(settings string) (port.Plan, error) { return f.Plan(settings, "/c") }

// The checkout a run is placed in is the one it inspected, given apart from the settings: it must be
// an absolute path even where the approved settings are complete, and a feature folder that is not a
// path below it is refused for that reason.
func TestPlanRefusesARelativeCheckoutAndAFeatureFolderThatIsNotBelowIt(t *testing.T) {
	const complete = `{"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}}`
	for _, root := range []string{"relative", "", "./c"} {
		if _, err := (Files{}).Plan(complete+`}`, root); err == nil {
			t.Errorf("root %q accepted", root)
		}
	}
	for _, folder := range []string{"../x", "/etc/lf", ".devcontainer/../../x"} {
		feature := `{"type":"file-path","digest":"sha256:2","path":"` + folder + `"}`
		_, err := Files{}.Plan(complete+`,"devcontainer":{"features":[`+feature+`]}}`, "/c")
		if err == nil || !strings.Contains(err.Error(), "outside the checkout") {
			t.Errorf("folder %q: %v", folder, err)
		}
	}
}

// The approval's redirected bind sources reach the plan as they are held, each a clean place: below
// the checkout, or a whole path outside it.
func TestPlanCarriesTheApprovedMountSourcesAndRefusesAnyThatIsNotACleanPlace(t *testing.T) {
	const complete = `{"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}}`
	plan, err := Files{}.Plan(complete+`,"devcontainer":{"mountSources":[{"source":"shared","resolved":"src/lib"},{"source":"out","resolved":"/srv/host"}]}}`, "/c")
	want := []port.MountSource{{Source: "shared", Resolved: "src/lib"}, {Source: "out", Resolved: "/srv/host"}}
	if err != nil || !reflect.DeepEqual(plan.MountSources, want) {
		t.Fatalf("mount sources %v, %v; want %v", plan.MountSources, err, want)
	}
	for name, entry := range map[string]string{
		"a source leaving the checkout": `{"source":"../x","resolved":"y"}`,
		"an absolute source":            `{"source":"/x","resolved":"y"}`,
		"no source":                     `{"source":"","resolved":"y"}`,
		"no place":                      `{"source":"x","resolved":""}`,
		"an unclean place":              `{"source":"x","resolved":"a/../b"}`,
		"a place leaving the checkout":  `{"source":"x","resolved":"../b"}`,
	} {
		if _, err := (Files{}).Plan(complete+`,"devcontainer":{"mountSources":[`+entry+`]}}`, "/c"); err == nil || !strings.Contains(err.Error(), "not a clean place") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The mounts of the approved merged configuration reach the plan with the root and the workspace
// folder written out in every text of a mount, string or object.
func TestPlanWritesTheTokensOfTheApprovedMergedMountsOut(t *testing.T) {
	const complete = `{"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace/p","configuration":{"image":"img"}}`
	plan, err := Files{}.Plan(complete+`,"devcontainer":{"configuration":{"mounts":["type=bind,source=<checkout root>/shared,target=<workspace folder>/s",{"type":"bind","source":"<checkout root>/o","target":"/t","n":1},7]}}}`, "/c")
	want := []any{"type=bind,source=/c/shared,target=/workspace/p/s", map[string]any{"type": "bind", "source": "/c/o", "target": "/t", "n": float64(1)}, float64(7)}
	if err != nil || !reflect.DeepEqual(plan.Inherited, want) {
		t.Fatalf("inherited %#v, %v; want %#v", plan.Inherited, err, want)
	}
}

// The approval writes each literal "<" before a token's name twice, and a real token has one more, so
// the plan reads an odd run as literal brackets and the place, an even run as literal text, and a
// run that names no token as it is. What it reads is never read again.
func TestPlanKeepsALiteralTokenOfAnApprovedMergedMountAsWritten(t *testing.T) {
	const complete = `{"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace/p","configuration":{"image":"img"}}`
	plan, err := Files{}.Plan(complete+`,"devcontainer":{"configuration":{"mounts":["type=bind,source=<checkout root>/s,target=/a/<<checkout root>",{"source":"<<workspace folder>/x","target":"/b/<<<workspace folder>>"},"target=/c/<<x><workspace folder>/<","t=<<<<checkout root>|<<<checkout root>|<<<<<checkout root>"]}}}`, "/c")
	want := []any{"type=bind,source=/c/s,target=/a/<checkout root>", map[string]any{"source": "<workspace folder>/x", "target": "/b/</workspace/p>"}, "target=/c/<<x>/workspace/p/<", "t=<<checkout root>|</c|<</c"}
	if err != nil || !reflect.DeepEqual(plan.Inherited, want) {
		t.Fatalf("inherited %#v, %v; want %#v", plan.Inherited, err, want)
	}
}

// The approved env files reach the plan as they are held, each a clean place and its spelling kept as
// written, and one that is not a clean place refuses the run.
func TestPlanCarriesTheApprovedEnvFilesAndRefusesAnyThatIsNotACleanPlace(t *testing.T) {
	const complete = `{"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"image":"img","workspaceFolder":"/workspace","configuration":{"image":"img"}}`
	plan, err := Files{}.Plan(complete+`,"devcontainer":{"envFiles":[{"source":"shared/../config","resolved":"/srv/one"},{"source":"/h/link.env","resolved":"src/real.env"}]}}`, "/c")
	want := []port.MountSource{{Source: "shared/../config", Resolved: "/srv/one"}, {Source: "/h/link.env", Resolved: "src/real.env"}}
	if err != nil || !reflect.DeepEqual(plan.EnvFiles, want) {
		t.Fatalf("env files %v, %v; want %v", plan.EnvFiles, err, want)
	}
	for name, entry := range map[string]string{
		"no source":                    `{"source":"","resolved":"y"}`,
		"no place":                     `{"source":"x","resolved":""}`,
		"an unclean place":             `{"source":"x","resolved":"a/../b"}`,
		"a place leaving the checkout": `{"source":"x","resolved":"../b"}`,
	} {
		if _, err := (Files{}).Plan(complete+`,"devcontainer":{"envFiles":[`+entry+`]}}`, "/c"); err == nil || !strings.Contains(err.Error(), "not a clean place") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
