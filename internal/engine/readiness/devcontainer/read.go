// Package devcontainer reads the merged devcontainer configuration through the
// pinned CLI, the feature sources it resolved, the lock file and each local
// feature folder, so the approval can bind what the checkout asks a container to
// become. It never starts a container and never lets the CLI see a credential.
// Scenarios answer for the CLI with features/testdata/devcontainer, which takes
// any arguments: try a changed call against the real CLI.
package devcontainer

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

const (
	// outputBound is the most the CLI may print; more is a complexity refusal.
	outputBound = 1 << 20
	// depthBound is the deepest the merged configuration may nest, so the stored
	// record stays inside its 32-level read bound.
	depthBound = 28
	// deadline bounds one CLI call; at it the process group is killed.
	deadline = 10 * time.Second
)

// CLI runs the devcontainer CLI found on the process's own PATH, once per Read.
type CLI struct {
	// Getenv reads the product's own environment; nil is os.Getenv.
	Getenv func(string) string
	// Timeout overrides the call's deadline for tests; zero is ten seconds.
	Timeout time.Duration
}

var _ port.Devcontainers = CLI{}

// Read refuses without a member rather than approving a configuration it could
// not read completely.
func (c CLI) Read(request port.DevcontainerRequest) (port.Devcontainer, port.Issue) {
	getenv := c.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	refuse := func(kind port.Failure, subject string) (port.Devcontainer, port.Issue) {
		return port.Devcontainer{}, port.Issue{Kind: kind, Subject: subject}
	}
	program, err := lookPath("devcontainer", getenv("PATH"))
	if err != nil {
		return refuse(port.DevcontainerUnavailable, request.Manifest)
	}
	output, failure := c.run(program, request, getenv)
	if failure != port.None {
		return refuse(failure, request.Manifest)
	}
	object, failure := decode(output)
	if failure != port.None {
		return refuse(failure, request.Manifest)
	}
	merged, sets, ok := shape(object)
	if !ok {
		return refuse(port.DevcontainerUnavailable, request.Manifest)
	}
	if depth(merged) > depthBound {
		return refuse(port.DevcontainerComplexity, request.Manifest)
	}
	features, ok := entries(sets)
	if !ok {
		return refuse(port.DevcontainerUnavailable, request.Manifest)
	}
	for index, feature := range features {
		if feature.Path == nil {
			continue
		}
		resolved, digest, ok := folder(*feature.Path)
		if !ok {
			return refuse(port.DevcontainerLocalFeature, *feature.Path)
		}
		features[index].Resolved, features[index].Digest = &resolved, &digest
	}
	sortFeatures(features)
	lock, failure := readLock(filepath.Join(request.Root, lockName(request.Manifest)))
	if failure != port.None {
		return refuse(failure, request.Manifest)
	}
	configuration, _ := json.Marshal(merged) // decoded from JSON, so it always encodes
	return port.Devcontainer{Configuration: string(configuration), Features: features, Lock: lock, MountSources: mountSources(request.Root, merged), EnvFiles: envFiles(request.Root, merged)}, port.Issue{}
}

// lookPath finds name on path, as the person's own shell would, without the
// current directory.
func lookPath(name, path string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

// environment is built from nothing: PATH and HOME as the product has them, the engine
// endpoint the product inspected, and BUILDX_NO_DEFAULT_ATTESTATIONS=1. The run's calls hold
// the same four, so a ${localEnv:NAME} reference resolves in the read the approval
// fingerprints to the value it resolves to when the run starts. No credential reaches the
// CLI.
func environment(getenv func(string) string, endpoint string) []string {
	env := []string{"BUILDX_NO_DEFAULT_ATTESTATIONS=1"}
	for _, name := range []string{"PATH", "HOME"} {
		if value := getenv(name); value != "" {
			env = append(env, name+"="+value)
		}
	}
	if endpoint != "" {
		env = append(env, "DOCKER_HOST="+endpoint)
	}
	return env
}

func (c CLI) run(program string, request port.DevcontainerRequest, getenv func(string) string) ([]byte, port.Failure) {
	limit := deadline
	if c.Timeout > 0 {
		limit = c.Timeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	config := filepath.Join(request.Root, request.Manifest)
	args := []string{"read-configuration", "--workspace-folder", request.Root, "--config", config, "--include-merged-configuration", "--include-features-configuration"}
	if request.Additional != "" {
		added, _ := json.Marshal(map[string]any{request.Additional: map[string]any{}}) // a map of one string key always encodes
		args = append(args, "--additional-features", string(added))
	}
	cmd := exec.CommandContext(ctx, program, args...) // #nosec G204 -- the person's pinned CLI with arguments the product built.
	cmd.Dir, cmd.Env = "/", environment(getenv, request.Endpoint)
	stdout := &bounded{limit: outputBound + 1, over: cancel}
	cmd.Stdout, cmd.Stderr = stdout, io.Discard
	confine(cmd)
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return nil, port.DevcontainerUnavailable
	}
	err := cmd.Wait()
	if stdout.exceeded() {
		return nil, port.DevcontainerComplexity
	}
	if err != nil || ctx.Err() != nil {
		return nil, port.DevcontainerUnavailable
	}
	return stdout.buffer.Bytes(), port.None
}

// bounded keeps standard output up to its limit and cancels the call past it.
type bounded struct {
	buffer bytes.Buffer
	limit  int
	over   context.CancelFunc
}

func (b *bounded) Write(p []byte) (int, error) {
	if room := b.limit - b.buffer.Len(); room > 0 {
		b.buffer.Write(p[:min(room, len(p))])
	}
	if b.exceeded() {
		b.over()
	}
	return len(p), nil
}

func (b *bounded) exceeded() bool { return b.buffer.Len() >= b.limit }

// decode reads exactly one JSON object, numbers kept as their literal text. Its
// depth is judged on the merged configuration alone, by the caller.
func decode(output []byte) (map[string]any, port.Failure) {
	decoder := json.NewDecoder(bytes.NewReader(output))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return nil, port.DevcontainerUnavailable
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, port.DevcontainerUnavailable
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, port.DevcontainerUnavailable
	}
	return object, port.None
}

func depth(value any) int {
	deepest := 0
	switch v := value.(type) {
	case map[string]any:
		for _, member := range v {
			deepest = max(deepest, depth(member))
		}
	case []any:
		for _, member := range v {
			deepest = max(deepest, depth(member))
		}
	default:
		return 0
	}
	return deepest + 1
}

// shape reads the two members this product uses and ignores every other.
func shape(object map[string]any) (merged map[string]any, sets []any, ok bool) {
	merged, ok = object["mergedConfiguration"].(map[string]any)
	if !ok {
		return nil, nil, false
	}
	switch features := object["featuresConfiguration"].(type) {
	case nil:
		return merged, nil, true
	case map[string]any:
		list, isList := features["featureSets"].([]any)
		return merged, list, isList
	}
	return nil, nil, false
}

// entries turns each feature set into one entry, validating what each source type
// binds. An unknown type, a missing member or a malformed digest or path is a
// refusal, never a source passed unbound.
func entries(sets []any) ([]port.Feature, bool) {
	features := make([]port.Feature, 0, len(sets))
	for _, raw := range sets {
		set, _ := raw.(map[string]any)
		info, _ := set["sourceInformation"].(map[string]any)
		kind, kindOK := info["type"].(string)
		id, idOK := info["userFeatureId"].(string)
		if !kindOK || !idOK {
			return nil, false
		}
		feature := port.Feature{ID: id, Type: kind}
		switch kind {
		case "oci":
			digest, ok := info["manifestDigest"].(string)
			if !ok || !sha256Digest(digest) {
				return nil, false
			}
			feature.Digest = &digest
		case "file-path":
			path, ok := info["resolvedFilePath"].(string)
			if !ok || !filepath.IsAbs(path) || filepath.Clean(path) != path {
				return nil, false
			}
			feature.Path = &path
		case "direct-tarball", "github-repo", "local-cache":
		default:
			return nil, false
		}
		features = append(features, feature)
	}
	return features, true
}

func sha256Digest(text string) bool {
	hex, ok := strings.CutPrefix(text, "sha256:")
	return ok && len(hex) == 64 && strings.Trim(hex, "0123456789abcdef") == ""
}

// sortFeatures orders entries by id, then type, then digest (none first), then
// path (none first), all by bytes.
func sortFeatures(features []port.Feature) {
	text := func(value *string) (string, bool) {
		if value == nil {
			return "", false
		}
		return *value, true
	}
	compare := func(a, b *string) int {
		x, xok := text(a)
		y, yok := text(b)
		switch {
		case xok != yok && !xok:
			return -1
		case xok != yok:
			return 1
		}
		return strings.Compare(x, y)
	}
	slices.SortStableFunc(features, func(a, b port.Feature) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		if c := strings.Compare(a.Type, b.Type); c != 0 {
			return c
		}
		if c := compare(a.Digest, b.Digest); c != 0 {
			return c
		}
		return compare(a.Path, b.Path)
	})
}
