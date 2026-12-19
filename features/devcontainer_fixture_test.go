package features

// slice-97's fixture: a fake devcontainer CLI first on the product's PATH, the
// checkout inputs it reports on, and an independent oracle for the devcontainer
// member of the approval. Nothing here imports or reads the product's code.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	devcontainerFeatureLib  = "#!/bin/sh\n# fixed bytes of the library a local feature links to\nexit 0\n"
	devcontainerInstallBody = "#!/bin/sh\n. ./lib.sh\nexit 0\n"
	devcontainerLockBody    = `{"features":{"ghcr.io/devcontainers/features/node:1":{"version":"1.0.0","resolved":"ghcr.io/devcontainers/features/node@sha256:1111111111111111111111111111111111111111111111111111111111111111","integrity":"sha256:1111111111111111111111111111111111111111111111111111111111111111"}}}` + "\n"
)

// devcontainerSet is one feature set the fake reports.
type devcontainerSet struct {
	id, kind, digest, path string
}

// devcontainerWorld is what the fake reports and what the fixture put in the
// checkout for it to describe.
type devcontainerWorld struct {
	merged           map[string]any
	omitMerged       bool
	sets             []devcontainerSet
	raw              *string
	code             int
	absent           bool                      // the fake is off the PATH
	folders          []string                  // absolute paths of the local feature folders made
	firstDigests     map[string]string         // folder path to its digest at the first inspection
	engineContainers string                    // the engine's container list before a real-engine row
	verbs            map[string]map[string]any // slice-98: what the fake does for "up", "check" and "exec"
	rewriteAfterRead string                    // slice-98: what the fake writes over --config once its read is answered
	rewriteFiles     map[string]string         // slice-111: files the fake replaces once its read is answered
	checkHome        string                    // slice-118: the HOME the fake's check really runs in
}

func (w *world) dc() *devcontainerWorld {
	if w.devcontainer == nil {
		w.devcontainer = &devcontainerWorld{merged: map[string]any{}}
	}
	return w.devcontainer
}

// setUpDevcontainer makes the scenario's second scratch folder: the fake CLI
// (compiled once for the suite), its report and its journal. It is outside w.dir,
// so no snapshot of the checkout or host state sees any of them.
func (w *world) setUpDevcontainer() error {
	if w.bin == "" || !filepath.IsAbs(w.bin) {
		return nil
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	cached, err := featureBinary(filepath.Join(filepath.Dir(w.bin), "devcontainer-fake"+suffix), func(target string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-buildvcs=false", "-o", target, "./features/testdata/devcontainer")
		cmd.Dir, cmd.Env = w.root, setEnv(sessionChildEnvironment(os.Environ()), "CGO_ENABLED", "0")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("compile the fake devcontainer CLI: %w\n%s", err, out)
		}
		return nil
	})
	if err != nil {
		return err
	}
	data, err := os.ReadFile(cached)
	if err != nil {
		return err
	}
	if w.devcontainerDir, err = os.MkdirTemp("", "itos-container-devcontainer-"); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(w.devcontainerDir, "devcontainer"), data, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(w.devcontainerDir, "journal"), nil, 0o600); err != nil {
		return err
	}
	return w.devcontainerWrite()
}

// ownDevcontainer gives a world a harness made without setUp its fake, so every
// checkout fixture's product finds one.
func (w *world) ownDevcontainer() error {
	if w.devcontainerDir != "" {
		return nil
	}
	if err := w.setUpDevcontainer(); err != nil {
		return err
	}
	w.doctor.cleanup = append(w.doctor.cleanup, w.closeDevcontainer)
	return nil
}

// devcontainerEnv puts the fake's folder first on the PATH, after every overlay
// has set its own, so it is first whatever a fixture put there.
func (w *world) devcontainerEnv(env []string) []string {
	if w.devcontainerDir == "" {
		return env
	}
	path := ""
	for _, kv := range env {
		if name, value, _ := strings.Cut(kv, "="); strings.EqualFold(name, "PATH") {
			path = value
		}
	}
	if path != "" {
		path = string(os.PathListSeparator) + path
	}
	return setEnv(env, "PATH", w.devcontainerDir+path)
}

func (w *world) closeDevcontainer() {
	if w.featureCopyDir != "" {
		// A row's outcome never leaves the unreadable directory behind.
		_ = os.Chmod(filepath.Join(w.featureCopyDir, "feature", "private"), 0o700)
		_ = os.RemoveAll(w.featureCopyDir)
	}
	if w.devcontainerDir != "" {
		_ = os.RemoveAll(w.devcontainerDir)
	}
}

// devcontainerStdout is what the fake prints: the CLI's object with the members
// the product reads, or the text a fault replaced it with.
func (w *world) devcontainerStdout() string {
	dc := w.dc()
	if dc.raw != nil {
		return *dc.raw
	}
	var sets []any
	for _, set := range dc.sets {
		info := map[string]any{"type": set.kind, "userFeatureId": set.id}
		switch set.kind {
		case "oci":
			if set.digest != "" {
				info["manifestDigest"] = set.digest
			}
		case "file-path":
			info["resolvedFilePath"] = set.path
		}
		sets = append(sets, map[string]any{"features": []any{}, "sourceInformation": info})
	}
	if sets == nil {
		sets = []any{}
	}
	object := map[string]any{"configuration": map[string]any{}, "featuresConfiguration": map[string]any{"featureSets": sets}}
	if !dc.omitMerged {
		object["mergedConfiguration"] = dc.merged
	}
	data, _ := json.Marshal(object)
	return string(data)
}

// devcontainerWrite publishes the report beside the fake, unless the fake is off
// the PATH.
func (w *world) devcontainerWrite() error {
	if w.devcontainerDir == "" {
		return nil
	}
	dc := w.dc()
	if dc.absent {
		err := os.Remove(filepath.Join(w.devcontainerDir, "devcontainer"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, _ := json.Marshal(map[string]any{"stdout": w.devcontainerStdout(), "code": dc.code, "verbs": dc.verbs, "rewrite_after_read": dc.rewriteAfterRead, "rewrite_files": dc.rewriteFiles, "added_sets": w.slice100AddedSets(), "stdouts": w.slice102Stdouts(), "check_home": dc.checkHome})
	if err := os.WriteFile(filepath.Join(w.devcontainerDir, "report.json"), data, 0o600); err != nil {
		return err
	}
	if w.approval != nil && w.approval.settings != nil {
		// The oracle already holds a candidate: it follows the report. A report no
		// candidate can be calculated from (a refused CLI answer) leaves it stale; the
		// step that checks the candidate calculates it again.
		_ = w.approvalOracle()
	}
	return nil
}

// devcontainerJournal is the fake's records, one per call it received.
func (w *world) devcontainerJournal() ([]struct {
	Argv       []string `json:"argv"`
	Dir        string   `json:"dir"`
	Names      []string `json:"names"`
	DockerHost string   `json:"docker_host"`
}, error) {
	var out []struct {
		Argv       []string `json:"argv"`
		Dir        string   `json:"dir"`
		Names      []string `json:"names"`
		DockerHost string   `json:"docker_host"`
	}
	data, err := os.ReadFile(filepath.Join(w.devcontainerDir, "journal"))
	if err != nil {
		return nil, err
	}
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var record struct {
			Argv       []string `json:"argv"`
			Dir        string   `json:"dir"`
			Names      []string `json:"names"`
			DockerHost string   `json:"docker_host"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, nil
}

// devcontainerManifestPath is the policy-selected manifest, as the oracle reads
// it from the fixture's policy file.
func (w *world) devcontainerManifestPath() (string, error) {
	path := ".devcontainer/devcontainer.json"
	data, err := os.ReadFile(filepath.Join(w.doctor.checkout, "itos-container.yaml"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "manifest:") {
			path = strings.TrimSpace(strings.TrimPrefix(line, "manifest:"))
		}
	}
	return path, nil
}

// devcontainerLockPath is where the CLI names the lock file: beside the manifest,
// with a leading dot when the manifest's own name starts with one.
func (w *world) devcontainerLockPath() (string, error) {
	path, err := w.devcontainerManifestPath()
	if err != nil {
		return "", err
	}
	name := "devcontainer-lock.json"
	if strings.HasPrefix(filepath.Base(path), ".") {
		name = ".devcontainer-lock.json"
	}
	return filepath.Join(w.doctor.checkout, filepath.Dir(path), name), nil
}

// devcontainerAddFeature names a feature in the manifest's features object, which
// doctor and approve now accept.
func (w *world) devcontainerAddFeature(id string) error {
	features, _ := w.doctor.manifest["features"].(map[string]any)
	if features == nil {
		features = map[string]any{}
		w.doctor.manifest["features"] = features
	}
	features[id] = map[string]any{}
	return w.approvalManifest()
}

func devcontainerSorted(entries []map[string]any) {
	text := func(value any) (string, bool) { s, ok := value.(string); return s, ok }
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		for _, key := range []string{"id", "type", "digest", "path"} {
			x, xok := text(a[key])
			y, yok := text(b[key])
			if xok != yok {
				return !xok
			}
			if x != y {
				return x < y
			}
		}
		return false
	})
}

// devcontainerMember is the oracle's devcontainer member of the approval settings.
func (w *world) devcontainerMember() (map[string]any, error) {
	dc := w.dc()
	if w.slice102World != nil {
		// slice-102: the checkout's own report, as the fake answers its read.
		defer w.slice102Swap(w.doctor.checkout)()
	}
	entries := []map[string]any{}
	for _, set := range dc.sets {
		entry := map[string]any{"id": set.id, "type": set.kind, "digest": nil, "path": nil, "resolved": nil}
		switch set.kind {
		case "oci":
			entry["digest"] = set.digest
		case "file-path":
			resolved, err := filepath.EvalSymlinks(set.path)
			if err != nil {
				return nil, err
			}
			digest, err := devcontainerFolderDigest(resolved)
			if err != nil {
				return nil, err
			}
			entry["digest"], entry["path"], entry["resolved"] = digest, set.path, resolved
		}
		entries = append(entries, entry)
	}
	if w.slice100Adds() {
		entries = append(entries, map[string]any{"id": slice100FeatureID, "type": "oci", "digest": slice100Digest, "path": nil, "resolved": nil})
	}
	devcontainerSorted(entries)
	var lock any
	path, err := w.devcontainerLockPath()
	if err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(path); err == nil {
		sum := sha256.Sum256(data)
		lock = "sha256:" + hex.EncodeToString(sum[:])
	}
	configuration := dc.merged
	if configuration == nil {
		configuration = map[string]any{}
	}
	// A copy: a later step may change the merged map, and the oracle must not follow it.
	var copied any
	decoder := json.NewDecoder(bytes.NewReader(approvalJSON(configuration)))
	decoder.UseNumber()
	if err := decoder.Decode(&copied); err != nil {
		return nil, err
	}
	return map[string]any{"configuration": copied, "features": entries, "lock": lock}, nil
}

// devcontainerDefect makes one defect inside the fixture's local feature folder.
func (w *world) devcontainerDefect(defect string) error {
	folder, err := w.devcontainerFirstFolder()
	if err != nil {
		return err
	}
	switch defect {
	case "holds a named pipe":
		return approvalFIFO(filepath.Join(folder, "pipe"))
	case "is a link to a copy outside the checkout holding a directory its owner cannot read":
		copied, err := w.devcontainerReplaceWithLink()
		if err != nil {
			return err
		}
		private := filepath.Join(copied, "private")
		if err := os.Mkdir(private, 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(private, "empty"), nil, 0o600); err != nil {
			return err
		}
		return os.Chmod(private, 0o000)
	case "holds a link to a file outside the checkout that its owner cannot read":
		outside, err := w.devcontainerCopyDir()
		if err != nil {
			return err
		}
		secret := filepath.Join(outside, "secret")
		if err := os.WriteFile(secret, []byte("outside the checkout\n"), 0o600); err != nil {
			return err
		}
		if err := os.Chmod(secret, 0o000); err != nil {
			return err
		}
		return os.Symlink(secret, filepath.Join(folder, "secret"))
	case "holds a dangling link":
		return os.Symlink(filepath.Join(folder, "missing-target"), filepath.Join(folder, "dangling"))
	case "holds a link to its own parent directory":
		return os.Symlink(".", filepath.Join(folder, "loop"))
	case "is replaced by a regular file":
		if err := os.RemoveAll(folder); err != nil {
			return err
		}
		return os.WriteFile(folder, []byte("not a folder\n"), 0o600)
	case "holds 10001 entries":
		// The folder's three entries and these make one past the 10000 bound.
		for i := 0; i < 9998; i++ {
			if err := os.WriteFile(filepath.Join(folder, fmt.Sprintf("extra-%05d", i)), nil, 0o600); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unknown local feature folder defect %q", defect)
}

// devcontainerFault sets the report, or removes the fake from the PATH.
func (w *world) devcontainerFault(fault string) error {
	dc := w.dc()
	oneSet := func(set devcontainerSet) { dc.sets = []devcontainerSet{set} }
	switch fault {
	case "is not on PATH":
		dc.absent = true
	case "exits with code 1":
		dc.code = 1
	case "prints text that is not a JSON object":
		text := "devcontainer 0.86.0 is starting\n"
		dc.raw = &text
	case "omits mergedConfiguration":
		dc.omitMerged = true
	case "reports a feature source of type \"git-sparse\"":
		oneSet(devcontainerSet{id: "ghcr.io/example/tool:1", kind: "git-sparse"})
	case "reports a local feature at a relative path":
		oneSet(devcontainerSet{id: "./local-tool", kind: "file-path", path: ".devcontainer/local-tool"})
	case "reports an OCI digest with 63 hexadecimal digits":
		oneSet(devcontainerSet{id: "ghcr.io/devcontainers/features/node:1", kind: "oci", digest: "sha256:" + strings.Repeat("1", 63)})
	default:
		return fmt.Errorf("unknown devcontainer CLI fault %q", fault)
	}
	return w.devcontainerWrite()
}

// devcontainerInputDefect is a fault of the CLI's output or of the lock file.
func (w *world) devcontainerInputDefect(defect string) error {
	dc := w.dc()
	switch defect {
	case "the CLI prints 1048577 bytes of valid JSON":
		object := w.devcontainerStdout()
		padded := object + strings.Repeat(" ", 1048577-len(object))
		dc.raw = &padded
		return w.devcontainerWrite()
	case "the CLI merges a valid configuration whose approval settings pass the record bound":
		// the CLI's output stays under its own 1 MiB read bound; the canonical settings built from it do not
		dc.merged["padding"] = strings.Repeat("a", 1047700)
		return w.devcontainerWrite()
	case "the CLI merges a configuration nested 29 levels deep":
		var nested any = map[string]any{}
		for i := 1; i < 29; i++ {
			nested = map[string]any{"a": nested}
		}
		dc.merged = nested.(map[string]any)
		return w.devcontainerWrite()
	}
	path, err := w.devcontainerLockPath()
	if err != nil {
		return err
	}
	switch defect {
	case "the lock file is a directory":
		return os.Mkdir(path, 0o700)
	case "the lock file is a named pipe":
		return approvalFIFO(path)
	case "the lock file holds 1048577 bytes":
		return os.WriteFile(path, bytes.Repeat([]byte("x"), 1048577), 0o600)
	}
	return fmt.Errorf("unknown devcontainer input defect %q", defect)
}
