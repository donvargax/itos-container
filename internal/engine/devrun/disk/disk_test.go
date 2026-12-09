package disk

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

func TestPlanReadsTheCheckoutTheManifestAndTheEngine(t *testing.T) {
	got, err := Files{}.Plan(`{"checkout":{"root":"/c"},"policy":{"manifest":".devcontainer/devcontainer.json"},"engine":{"endpoint":"unix:///s"},"host":{"uid":"1001","gid":1002},"manifest":{"workspaceFolder":"/workspace/sub"},"other":1}`)
	want := port.Plan{Root: "/c", Config: "/c/.devcontainer/devcontainer.json", Endpoint: "unix:///s", UID: "1001", GID: "1002", Workspace: "/workspace/sub"}
	if err != nil || got != want {
		t.Errorf("plan = %+v, %v", got, err)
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
		`{"checkout":{"root":"relative"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{},"host":{"uid":"1","gid":"2"},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1"},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":""},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
		`{"checkout":{"root":"/c"},"policy":{"manifest":"m"},"engine":{"endpoint":"e"},"host":{"uid":"1","gid":"-2"},"manifest":{"workspaceFolder":"/workspace/sub"}}`,
	} {
		if _, err := (Files{}).Plan(settings); err == nil {
			t.Errorf("accepted %q", settings)
		}
	}
}

func TestProjectReadsCommentsTrailingCommasAndKeepsNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devcontainer.json")
	if err := os.WriteFile(path, []byte("// c\n{\"image\": \"x\", \"n\": 1.50, /* c */ \"big\": 12345678901234567890,}"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Files{}.Project(port.Plan{Config: path})
	if err != nil || got["image"] != "x" || got["n"].(interface{ String() string }).String() != "1.50" || got["big"].(interface{ String() string }).String() != "12345678901234567890" {
		t.Errorf("project = %v, %v", got, err)
	}
}

func TestProjectRefusesWhatItCannotReadInFull(t *testing.T) {
	dir := t.TempDir()
	if _, err := (Files{}).Project(port.Plan{Config: filepath.Join(dir, "missing")}); err == nil {
		t.Error("read a missing file")
	}
	for name, data := range map[string]string{
		"big":    "{\"a\": \"" + strings.Repeat("x", configBound) + "\"}",
		"bad":    "{",
		"notmap": "[1]",
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := (Files{}).Project(port.Plan{Config: path}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "edge"), []byte("{}"+strings.Repeat(" ", configBound-2)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (Files{}).Project(port.Plan{Config: filepath.Join(dir, "edge")}); err != nil {
		t.Errorf("a file of exactly the bound was refused: %v", err)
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
