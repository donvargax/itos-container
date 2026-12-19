//go:build unix

package devcontainer

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

const digestA = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// cli installs a fake devcontainer program whose body is the shell text given and
// returns a CLI that finds it on its own PATH.
func cli(t *testing.T, body string) (CLI, string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "devcontainer"), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"PATH": bin + ":/usr/bin:/bin", "HOME": "/home/person"}
	return CLI{Getenv: func(name string) string { return env[name] }}, bin
}

func request(t *testing.T) port.DevcontainerRequest {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".devcontainer"), 0o700); err != nil {
		t.Fatal(err)
	}
	return port.DevcontainerRequest{Root: root, Manifest: ".devcontainer/devcontainer.json", Endpoint: "unix:///engine.sock"}
}

func print(text string) string { return "cat <<'EOF'\n" + text + "\nEOF" }

func TestReadMergesConfigurationFeaturesAndLock(t *testing.T) {
	req := request(t)
	local := filepath.Join(req.Root, "feature")
	if err := os.MkdirAll(filepath.Join(local, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "sub", "install.sh"), []byte("echo hi\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(req.Root, ".devcontainer", "devcontainer-lock.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, _ := cli(t, print(`{"mergedConfiguration":{"privileged":true,"n":1.50},"featuresConfiguration":{"featureSets":[
	 {"sourceInformation":{"type":"oci","userFeatureId":"ghcr.io/x/y:1","manifestDigest":"`+digestA+`"}},
	 {"sourceInformation":{"type":"file-path","userFeatureId":"./feature","resolvedFilePath":"`+local+`"}},
	 {"sourceInformation":{"type":"github-repo","userFeatureId":"a/b"}}]}}`))
	got, issue := c.Read(req)
	if issue.Kind != port.None {
		t.Fatalf("issue %+v", issue)
	}
	if got.Configuration != `{"n":1.50,"privileged":true}` {
		t.Fatalf("configuration %s", got.Configuration)
	}
	if got.Lock == nil || !strings.HasPrefix(*got.Lock, "sha256:") {
		t.Fatalf("lock %v", got.Lock)
	}
	ids := []string{}
	for _, f := range got.Features {
		ids = append(ids, f.ID+"/"+f.Type)
	}
	if strings.Join(ids, " ") != "./feature/file-path a/b/github-repo ghcr.io/x/y:1/oci" {
		t.Fatalf("order %v", ids)
	}
	file := got.Features[0]
	if file.Digest == nil || file.Resolved == nil || *file.Path != local {
		t.Fatalf("file-path entry %+v", file)
	}
	want := sha256.Sum256([]byte(`[{"mode":"0700","path":"` + hex.EncodeToString([]byte("sub")) + `","sha256":null,"type":"dir"},{"mode":"0700","path":"` + hex.EncodeToString([]byte("sub/install.sh")) + `","sha256":"` +
		func() string { s := sha256.Sum256([]byte("echo hi\n")); return hex.EncodeToString(s[:]) }() + `","type":"file"}]`))
	if *file.Digest != "sha256:"+hex.EncodeToString(want[:]) {
		t.Fatalf("folder digest %s", *file.Digest)
	}
	if got.Features[1].Digest != nil || got.Features[2].Digest == nil || *got.Features[2].Digest != digestA {
		t.Fatalf("digests %+v", got.Features)
	}
}

func TestReadWithoutFeaturesConfigurationOrLock(t *testing.T) {
	c, _ := cli(t, print(`{"mergedConfiguration":{}}`))
	got, issue := c.Read(request(t))
	if issue.Kind != port.None || got.Configuration != "{}" || got.Lock != nil || len(got.Features) != 0 {
		t.Fatalf("%+v %+v", got, issue)
	}
}

func TestReadRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want port.Failure
	}{
		"exit code":          {"exit 1", port.DevcontainerUnavailable},
		"not json":           {"echo nope", port.DevcontainerUnavailable},
		"two documents":      {print(`{"mergedConfiguration":{}} {}`), port.DevcontainerUnavailable},
		"not an object":      {print(`[]`), port.DevcontainerUnavailable},
		"no merged":          {print(`{}`), port.DevcontainerUnavailable},
		"features type":      {print(`{"mergedConfiguration":{},"featuresConfiguration":3}`), port.DevcontainerUnavailable},
		"feature sets type":  {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":3}}`), port.DevcontainerUnavailable},
		"unknown source":     {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"git-sparse","userFeatureId":"x"}}]}}`), port.DevcontainerUnavailable},
		"no id":              {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"oci"}}]}}`), port.DevcontainerUnavailable},
		"short digest":       {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"oci","userFeatureId":"x","manifestDigest":"sha256:` + strings.Repeat("a", 63) + `"}}]}}`), port.DevcontainerUnavailable},
		"no digest":          {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"oci","userFeatureId":"x"}}]}}`), port.DevcontainerUnavailable},
		"relative path":      {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"file-path","userFeatureId":"x","resolvedFilePath":"feature"}}]}}`), port.DevcontainerUnavailable},
		"unclean path":       {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"file-path","userFeatureId":"x","resolvedFilePath":"/a/../b"}}]}}`), port.DevcontainerUnavailable},
		"missing folder":     {print(`{"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[{"sourceInformation":{"type":"file-path","userFeatureId":"x","resolvedFilePath":"/nonexistent-slice-97"}}]}}`), port.DevcontainerLocalFeature},
		"too much output":    {"head -c 1100000 /dev/zero | tr '\\0' ' '", port.DevcontainerComplexity},
		"too deep":           {print(`{"mergedConfiguration":` + strings.Repeat(`{"a":`, 29) + `1` + strings.Repeat(`}`, 29) + `}`), port.DevcontainerComplexity},
		"too deep in arrays": {print(`{"mergedConfiguration":{"a":` + strings.Repeat(`[`, 28) + strings.Repeat(`]`, 28) + `}}`), port.DevcontainerComplexity},
		"within the bound":   {print(`{"mergedConfiguration":` + strings.Repeat(`{"a":`, 27) + `1` + strings.Repeat(`}`, 27) + `}`), port.None},
		"standard error too": {"echo noise >&2\n" + print(`{"mergedConfiguration":{}}`), port.None},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := cli(t, tc.body)
			_, issue := c.Read(request(t))
			if issue.Kind != tc.want {
				t.Fatalf("issue %+v, want %v", issue, tc.want)
			}
		})
	}
}

func TestReadWithoutTheProgram(t *testing.T) {
	c := CLI{Getenv: func(name string) string {
		return map[string]string{"PATH": "relative:" + t.TempDir() + ":"}[name]
	}}
	if _, issue := c.Read(request(t)); issue.Kind != port.DevcontainerUnavailable {
		t.Fatalf("%+v", issue)
	}
	// A file that is not executable is not a program.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "devcontainer"), []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c = CLI{Getenv: func(name string) string { return map[string]string{"PATH": bin}[name] }}
	if _, issue := c.Read(request(t)); issue.Kind != port.DevcontainerUnavailable {
		t.Fatalf("%+v", issue)
	}
}

func TestReadDefaultsToTheProcessEnvironmentAndFailsToStart(t *testing.T) {
	bin := t.TempDir()
	// An executable that cannot start: not a program the kernel can run.
	if err := os.WriteFile(filepath.Join(bin, "devcontainer"), []byte("\x00\x01"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if _, issue := (CLI{}).Read(request(t)); issue.Kind != port.DevcontainerUnavailable {
		t.Fatalf("%+v", issue)
	}
}

func TestReadGivesTheCLIOnlyItsThreeVariablesAndTheFixedArguments(t *testing.T) {
	req := request(t)
	out := filepath.Join(t.TempDir(), "seen")
	c, _ := cli(t, `{ env | sort; echo "args: $*"; pwd; } > `+out+"\n"+print(`{"mergedConfiguration":{}}`))
	t.Setenv("SECRET_TOKEN", "do-not-leak")
	if _, issue := c.Read(req); issue.Kind != port.None {
		t.Fatalf("%+v", issue)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "SECRET_TOKEN") || !strings.Contains(text, "DOCKER_HOST=unix:///engine.sock") || !strings.Contains(text, "HOME=/home/person") {
		t.Fatalf("environment: %s", text)
	}
	if !strings.Contains(text, "args: read-configuration --workspace-folder "+req.Root+" --config "+filepath.Join(req.Root, ".devcontainer/devcontainer.json")+" --include-merged-configuration --include-features-configuration\n") || !strings.HasSuffix(strings.TrimSpace(text), "/") {
		t.Fatalf("call: %s", text)
	}
}

func TestReadStopsACLIThatRunsPastItsDeadline(t *testing.T) {
	c, _ := cli(t, "sleep 30")
	c.Timeout = 100 * time.Millisecond
	start := time.Now()
	if _, issue := c.Read(request(t)); issue.Kind != port.DevcontainerUnavailable {
		t.Fatalf("%+v", issue)
	}
	if time.Since(start) > 10*time.Second {
		t.Fatal("the deadline did not end the call")
	}
}

func TestLockName(t *testing.T) {
	for manifest, want := range map[string]string{
		".devcontainer/devcontainer.json": ".devcontainer/devcontainer-lock.json",
		".devcontainer.json":              ".devcontainer-lock.json",
		"devcontainer.json":               "devcontainer-lock.json",
		"nested/.devcontainer/.dev.json":  "nested/.devcontainer/.devcontainer-lock.json",
		"nested/.devcontainer/other.json": "nested/.devcontainer/devcontainer-lock.json",
	} {
		if got := lockName(manifest); got != want {
			t.Errorf("%s: %s, want %s", manifest, got, want)
		}
	}
}

func TestLockRefusals(t *testing.T) {
	dir := t.TempDir()
	if lock, f := readLock(filepath.Join(dir, "absent")); lock != nil || f != port.None {
		t.Fatalf("absent: %v %v", lock, f)
	}
	if err := os.Symlink(filepath.Join(dir, "nowhere"), filepath.Join(dir, "dangling")); err != nil {
		t.Fatal(err)
	}
	if lock, f := readLock(filepath.Join(dir, "dangling")); lock != nil || f != port.None {
		t.Fatalf("dangling: %v %v", lock, f)
	}
	if _, f := readLock(dir); f != port.DevcontainerLock {
		t.Fatalf("directory: %v", f)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, f := readLock(fifo); f != port.DevcontainerLock {
		t.Fatalf("pipe: %v", f)
	}
	big := filepath.Join(dir, "big")
	if err := os.WriteFile(big, make([]byte, lockBound+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, f := readLock(big); f != port.DevcontainerLock {
		t.Fatalf("big: %v", f)
	}
	edge := filepath.Join(dir, "edge")
	if err := os.WriteFile(edge, make([]byte, lockBound), 0o600); err != nil {
		t.Fatal(err)
	}
	if lock, f := readLock(edge); lock == nil || f != port.None {
		t.Fatalf("edge: %v %v", lock, f)
	}
	unreadable := filepath.Join(dir, "unreadable")
	if err := os.WriteFile(unreadable, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		if _, f := readLock(unreadable); f != port.DevcontainerLock {
			t.Fatalf("unreadable: %v", f)
		}
	}
	link := filepath.Join(dir, "link")
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	a, _ := readLock(link)
	b, _ := readLock(target)
	if a == nil || b == nil || *a != *b {
		t.Fatal("a link to the lock file is read as the file")
	}
}

func TestFolderKeepsEachLinkAsALinkAndRefusesWhatItCannotCover(t *testing.T) {
	root := t.TempDir()
	feature := filepath.Join(root, "feature")
	outside := filepath.Join(root, "outside.txt")
	for _, dir := range []string{feature, filepath.Join(feature, "d")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(outside, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(feature, "d", "link")); err != nil {
		t.Fatal(err)
	}
	resolved, first, ok := folder(feature)
	if !ok || resolved != feature || first == "" {
		t.Fatalf("%q %q %v", resolved, first, ok)
	}
	// What a link points to is never read: its bytes, mode or absence change nothing.
	if err := os.WriteFile(outside, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(outside, os.ModeSetuid|0o755); err != nil {
		t.Fatal(err)
	}
	if got := mode(mustStat(t, outside)); got != "4755" {
		t.Fatalf("mode %s", got)
	}
	if _, second, _ := folder(feature); second != first {
		t.Fatal("a change to what a link points to changed the digest")
	}
	if err := os.Remove(outside); err != nil {
		t.Fatal(err)
	}
	if _, second, ok := folder(feature); !ok || second != first {
		t.Fatal("a link to nothing was refused or changed the digest")
	}
	// The link's own text is covered, as an entry of its own.
	if err := os.Remove(filepath.Join(feature, "d", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", filepath.Join(feature, "d", "link")); err != nil {
		t.Fatal(err)
	}
	if _, second, _ := folder(feature); second == first {
		t.Fatal("a link with another target left the digest unchanged")
	}
	// A link to the folder itself is an entry, not a loop.
	if err := os.Symlink(feature, filepath.Join(feature, "d", "loop")); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := folder(feature); !ok {
		t.Fatal("a link to the folder was refused")
	}
	_ = os.Remove(filepath.Join(feature, "d", "loop"))
	// The digest is of exactly these entries, so a folder with no link has no target.
	if err := os.Remove(filepath.Join(feature, "d", "link")); err != nil {
		t.Fatal(err)
	}
	// Paths and link targets are held as hex of their bytes, so none is lost to the JSON encoding.
	want := `[{"mode":"0755","path":"64","sha256":null,"type":"dir"}]`
	sum := sha256.Sum256([]byte(want))
	if _, digest, _ := folder(feature); digest != "sha256:"+hex.EncodeToString(sum[:]) {
		t.Fatalf("a folder without a link digests as %s, not as %s", digest, want)
	}
	if err := os.Symlink("t", filepath.Join(feature, "l")); err != nil {
		t.Fatal(err)
	}
	want = `[{"mode":"0755","path":"64","sha256":null,"type":"dir"},{"mode":"0777","path":"6c","sha256":null,"target":"74","type":"link"}]`
	sum = sha256.Sum256([]byte(want))
	if _, digest, _ := folder(feature); digest != "sha256:"+hex.EncodeToString(sum[:]) {
		t.Fatalf("a folder with a link digests as %s, not as %s", digest, want)
	}
	_ = os.Remove(filepath.Join(feature, "l"))
	// An empty folder has the digest of an empty array, not of null.
	empty := filepath.Join(root, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	sum = sha256.Sum256([]byte("[]"))
	if _, digest, ok := folder(empty); !ok || digest != "sha256:"+hex.EncodeToString(sum[:]) {
		t.Fatalf("empty: %q %v", digest, ok)
	}
	// A file is not a folder; a missing path is not a folder.
	if err := os.WriteFile(outside, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := folder(outside); ok {
		t.Fatal("a file was a folder")
	}
	if _, _, ok := folder(filepath.Join(root, "missing")); ok {
		t.Fatal("a missing path was a folder")
	}
	// A pipe refuses.
	if err := syscall.Mkfifo(filepath.Join(feature, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := folder(feature); ok {
		t.Fatal("a pipe was covered")
	}
}

func TestFolderBounds(t *testing.T) {
	// Inside every bound a folder is covered, resolved and digested.
	small := t.TempDir()
	if err := os.WriteFile(filepath.Join(small, "install.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if resolved, digest, ok := folder(small); !ok || resolved == "" || len(digest) != len("sha256:")+64 || !strings.HasPrefix(digest, "sha256:") {
		t.Fatalf("a folder inside the bounds was not covered: %q %q %v", resolved, digest, ok)
	}
	root := t.TempDir()
	deep := root
	for i := 0; i < maxDepth+1; i++ {
		deep = filepath.Join(deep, "d")
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	// One level more than the bound allows.
	if _, _, ok := folder(root); ok {
		t.Fatal("a folder passing the depth bound was covered")
	}
	wide := t.TempDir()
	for i := 0; i < maxEntries+1; i++ {
		if err := os.WriteFile(filepath.Join(wide, "f"+strings.Repeat("0", 5-len(itoa(i)))+itoa(i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, ok := folder(wide); ok {
		t.Fatal("a folder passing the entry bound was covered")
	}
	heavy := t.TempDir()
	chunk := make([]byte, 16<<20)
	for i := 0; i < 5; i++ {
		if err := os.WriteFile(filepath.Join(heavy, "f"+itoa(i)), chunk, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, ok := folder(heavy); ok {
		t.Fatal("a folder passing the byte bound was covered")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for ; n > 0; n /= 10 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
	}
	return string(digits)
}

func mustStat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestSortFeaturesOrdersByIDTypeDigestThenPath(t *testing.T) {
	s := func(v string) *string { return &v }
	features := []port.Feature{
		{ID: "b", Type: "oci", Digest: s("sha256:2")},
		{ID: "a", Type: "oci", Digest: s("sha256:2")},
		{ID: "a", Type: "oci", Digest: s("sha256:1")},
		{ID: "a", Type: "oci"},
		{ID: "a", Type: "file-path", Digest: s("sha256:1"), Path: s("/z")},
		{ID: "a", Type: "file-path", Digest: s("sha256:1"), Path: s("/y")},
		{ID: "a", Type: "file-path", Digest: s("sha256:1")},
	}
	sortFeatures(features)
	var got []string
	for _, f := range features {
		d, p := "-", "-"
		if f.Digest != nil {
			d = *f.Digest
		}
		if f.Path != nil {
			p = *f.Path
		}
		got = append(got, f.ID+" "+f.Type+" "+d+" "+p)
	}
	want := []string{"a file-path sha256:1 -", "a file-path sha256:1 /y", "a file-path sha256:1 /z", "a oci - -", "a oci sha256:1 -", "a oci sha256:2 -", "b oci sha256:2 -"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%q", got)
	}
}

func TestEnvironmentOmitsEmptyVariables(t *testing.T) {
	got := environment(func(string) string { return "" }, "unix:///e")
	if len(got) != 2 || got[0] != "BUILDX_NO_DEFAULT_ATTESTATIONS=1" || got[1] != "DOCKER_HOST=unix:///e" {
		t.Fatalf("%v", got)
	}
}

// The run's calls resolve a ${localEnv:NAME} from an environment that holds
// BUILDX_NO_DEFAULT_ATTESTATIONS=1, so the read the approval fingerprints holds it
// too: a name the read resolved to nothing must not resolve to a value at run time.
func TestEnvironmentHoldsWhatTheRunCallsHold(t *testing.T) {
	got := environment(func(n string) string {
		return map[string]string{"PATH": "/bin", "HOME": "/h"}[n]
	}, "unix:///s")
	if strings.Join(got, " ") != "BUILDX_NO_DEFAULT_ATTESTATIONS=1 PATH=/bin HOME=/h DOCKER_HOST=unix:///s" {
		t.Fatalf("%v", got)
	}
}

func TestReadAddsTheOneFeatureItIsAskedToAdd(t *testing.T) {
	req := request(t)
	req.Additional = "ghcr.io/x/f:1"
	out := filepath.Join(t.TempDir(), "seen")
	c, _ := cli(t, `echo "$*" > `+out+"\n"+print(`{"mergedConfiguration":{}}`))
	if _, issue := c.Read(req); issue.Kind != port.None {
		t.Fatalf("%+v", issue)
	}
	data, _ := os.ReadFile(out)
	if !strings.HasSuffix(strings.TrimSpace(string(data)), `--additional-features {"ghcr.io/x/f:1":{}}`) {
		t.Errorf("call: %s", data)
	}
}
