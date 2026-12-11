package features

// slice-100's local steps: the approved Claude token and the claude-code feature on the devcontainer
// CLI path (credentials-run.feature ID-CREDRUN-19 to 24, run.feature ID-RUN-56 and 57,
// harness-home.feature ID-HOME-35 to 38), against the fake CLI of features/testdata/devcontainer. The
// fake records the SHA-256 of the token it was given, never the token. The real-engine rows' steps
// are in slice100_engine_test.go.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

const (
	// slice100FeatureID is what the product names the feature before its digest is approved.
	slice100FeatureID = "ghcr.io/anthropics/devcontainer-features/claude-code:1"
	slice100Name      = "ghcr.io/anthropics/devcontainer-features/claude-code"
	slice100Digest    = "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	slice100Other     = "sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
	slice100Variable  = "CLAUDE_CODE_OAUTH_TOKEN"
	slice100Reference = "${localEnv:CLAUDE_CODE_OAUTH_TOKEN}"
)

type slice100World struct {
	old, decoy, approved string          // the token before a rotation, the decoy in the product's environment, the approve output
	otherDigest          bool            // the registry now answers another digest for the feature
	engine               *slice100Engine // a real-engine row's state
}

func (w *world) slice100() *slice100World {
	if w.slice100World == nil {
		w.slice100World = &slice100World{}
	}
	return w.slice100World
}

// slice100Adds is a run the product adds the feature for: a claude-token grant, and a project that
// does not list the feature under any tag or digest.
func (w *world) slice100Adds() bool {
	if w.credentialApproval == nil || w.doctor == nil || !slices.ContainsFunc(w.credentialApproval.grants, func(g credentialGrant) bool { return g.Kind == "claude-token" }) {
		return false
	}
	features, _ := w.doctor.manifest["features"].(map[string]any)
	for key := range features {
		if slice100Lists(key) {
			return false
		}
	}
	return true
}

func slice100Lists(key string) bool {
	name, _, _ := strings.Cut(key, "@")
	if colon := strings.LastIndex(name, ":"); colon > strings.LastIndex(name, "/") {
		name = name[:colon]
	}
	return name == slice100Name
}

// slice100AddedSets is the feature set the fake's read adds when it is given --additional-features.
func (w *world) slice100AddedSets() []any {
	digest := slice100Digest
	if w.slice100World != nil && w.slice100World.otherDigest {
		digest = slice100Other
	}
	return []any{map[string]any{"features": []any{}, "sourceInformation": map[string]any{"type": "oci", "userFeatureId": slice100FeatureID, "manifestDigest": digest}}}
}

// slice100Token is the source's bytes now, without the final newlines.
func (w *world) slice100Token() (string, error) {
	data, err := os.ReadFile(w.credentials.paths["claude-a"])
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\n"), nil
}

func slice100SHA(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

// slice100Needles are the token raw and base64 at the three offsets.
func slice100Needles(token string) []string {
	needles := []string{token}
	for offset := 0; offset < 3; offset++ {
		encoded := base64.StdEncoding.EncodeToString(append([]byte(strings.Repeat("x", offset)), token...))
		needles = append(needles, encoded[4:len(encoded)-4])
	}
	return needles
}

func slice100Holds(text string, tokens ...string) string {
	for _, token := range tokens {
		for _, needle := range slice100Needles(token) {
			if needle != "" && strings.Contains(text, needle) {
				return token
			}
		}
	}
	return ""
}

// slice100Scan looks for the tokens in every file below root.
func slice100Scan(root string, tokens ...string) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err == nil && slice100Holds(string(data), tokens...) != "" {
			return fmt.Errorf("%s holds a byte sequence of a credential", path)
		}
		return nil
	})
}

func (w *world) slice100Three() ([]slice98Call, error) {
	calls, err := w.slice98After()
	if err != nil {
		return nil, err
	}
	if len(calls) != 3 || calls[0].Verb != "up" || calls[1].Verb != "check" || calls[2].Verb != "exec" {
		return nil, fmt.Errorf("the devcontainer CLI was called %d times after its read, want up, the check and the command: %v", len(calls), calls)
	}
	return calls, nil
}

func (w *world) slice100Additional(c slice98Call) (string, bool) {
	for i, a := range c.Argv {
		if a == "--additional-features" && i+1 < len(c.Argv) {
			return c.Argv[i+1], true
		}
	}
	return "", false
}

// slice100Named is whether the call's --additional-features names exactly the one feature as key.
func (w *world) slice100Named(c slice98Call, key string) error {
	value, ok := w.slice100Additional(c)
	if !ok {
		return fmt.Errorf("the %s call was not given --additional-features: %q", c.Verb, c.Argv)
	}
	var features map[string]any
	if err := json.Unmarshal([]byte(value), &features); err != nil || len(features) != 1 {
		return fmt.Errorf("the %s call's --additional-features %q is not one feature", c.Verb, value)
	}
	if _, ok := features[key]; !ok {
		return fmt.Errorf("the %s call's --additional-features %q does not name %q", c.Verb, value, key)
	}
	return nil
}

func (w *world) slice100Steps(sc *godog.ScenarioContext) {
	w.slice100EngineSteps(sc)
	sc.Step(`^the approved source's token ends with two newlines$`, func() error {
		path := w.credentials.paths["claude-a"]
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(token+"\n\n"), 0o600)
	})
	sc.Step(`^the approved source's bytes are replaced by a new synthetic token after the approval$`, func() error {
		old, err := w.slice100Token()
		if err != nil {
			return err
		}
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return err
		}
		w.slice100().old = old
		return os.WriteFile(w.credentials.paths["claude-a"], []byte(fmt.Sprintf("itos-synthetic-credential-%x", random)), 0o600)
	})
	sc.Step(`^the product's own environment holds a decoy "([^"]*)"$`, func(name string) error {
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return err
		}
		w.slice100().decoy = fmt.Sprintf("itos-synthetic-decoy-%x", random)
		w.doctor.env[name] = w.slice100().decoy
		return nil
	})
	sc.Step(`^itos-container approves at a terminal and answers yes$`, func() error {
		if err := w.approvalTerminal("plain", "y", "", ""); err != nil {
			return err
		}
		if w.exit != 0 {
			return fmt.Errorf("approve at a terminal failed\n%s", w.report())
		}
		w.slice100().approved = w.stdout + "\n" + w.stderr
		return nil
	})
	sc.Step(`^after the approval the approved source is "([^"]*)"$`, func(state string) error {
		path := w.credentials.paths["claude-a"]
		switch state {
		case "removed":
			return os.Remove(path)
		case "empty":
			return os.Truncate(path, 0)
		case "replaced by a link to another file":
			if err := os.Remove(path); err != nil {
				return err
			}
			return os.Symlink(w.credentials.paths["claude-b"], path)
		}
		return fmt.Errorf("unknown source state %q", state)
	})

	sc.Step(`^the generated configuration the devcontainer CLI was given set remoteEnv "([^"]*)" to exactly "([^"]*)"$`, func(name, value string) error {
		over, _, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		env, _ := over["remoteEnv"].(map[string]any)
		if env[name] != value {
			return fmt.Errorf("remoteEnv %s is %v, want %q", name, env[name], value)
		}
		return nil
	})
	sc.Step(`^both "exec" calls had in their environment "([^"]*)" holding the source's bytes without the final newlines, and the "up" call none$`, func(string) error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		return w.slice100Delivered(token, "")
	})
	sc.Step(`^both "exec" calls had "([^"]*)" holding the new token and none held the old one$`, func(string) error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		return w.slice100Delivered(token, w.slice100().old)
	})
	sc.Step(`^the "up" call had no "([^"]*)" in its environment$`, func(name string) error {
		calls, err := w.slice100Three()
		if err != nil {
			return err
		}
		if calls[0].TokenSHA != "" || slices.Contains(calls[0].Names, name) {
			return fmt.Errorf("the up call had %s in its environment", name)
		}
		return nil
	})
	sc.Step(`^the "up" call had exactly the environment names "([^"]*)"$`, func(names string) error {
		calls, err := w.slice100Three()
		if err != nil {
			return err
		}
		if got := strings.Join(calls[0].Names, " "); got != names {
			return fmt.Errorf("the up call saw the environment names %q, want %q", got, names)
		}
		return nil
	})
	sc.Step(`^both "exec" calls had "([^"]*)" holding the source's bytes without the final newlines$`, func(string) error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		calls, err := w.slice100Three()
		if err != nil {
			return err
		}
		for _, c := range calls[1:] {
			if c.TokenSHA != slice100SHA(token) {
				return fmt.Errorf("the %s call's %s hashes to %q, want the source's token's hash", c.Verb, slice100Variable, c.TokenSHA)
			}
		}
		return nil
	})
	sc.Step(`^each "exec" call had exactly the environment names "([^"]*)"$`, func(names string) error {
		calls, err := w.slice100Three()
		if err != nil {
			return err
		}
		for _, c := range calls[1:] {
			if got := strings.Join(c.Names, " "); got != names || !c.StdinNull || c.DockerHost != w.doctor.env["DOCKER_HOST"] {
				return fmt.Errorf("the %s call saw the environment names %q (standard input null %v) and DOCKER_HOST %q, want %q", c.Verb, got, c.StdinNull, c.DockerHost, names)
			}
		}
		return nil
	})
	sc.Step(`^no devcontainer call had the token in an argument or in its working directory$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		for _, c := range calls {
			if slice100Holds(strings.Join(c.Argv, "\x00")+"\x00"+c.Dir, token) != "" {
				return fmt.Errorf("the %s call named the token in its arguments or working directory", c.Verb)
			}
		}
		return nil
	})
	sc.Step(`^the generated configuration and every other file in the run's directory held no byte of the token while the calls ran$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		for _, c := range calls {
			if len(c.RunDir) < 2 {
				return fmt.Errorf("the %s call's run directory held %d files: the observation saw nothing to scan", c.Verb, len(c.RunDir))
			}
			if slice100Holds(c.Override, token) != "" {
				return fmt.Errorf("the generated configuration held the token")
			}
			for name, content := range c.RunDir {
				if slice100Holds(content, token) != "" {
					return fmt.Errorf("the run directory's %q held the token", name)
				}
			}
		}
		return nil
	})
	sc.Step(`^the run's standard output and error, the control state and the checkout held no byte of the token, in raw form or base64$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		if slice100Holds(w.stdout+"\n"+w.stderr, token) != "" {
			return fmt.Errorf("the run's output held the token")
		}
		for _, root := range []string{w.slice98StateRoot(), w.doctor.checkout} {
			if err := slice100Scan(root, token); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the read-configuration call's environment held no "([^"]*)"$`, func(name string) error {
		calls, err := w.slice98Calls()
		if err != nil {
			return err
		}
		n := 0
		for _, c := range calls {
			if c.Verb != "read-configuration" {
				continue
			}
			n++
			if slices.Contains(c.Names, name) || c.TokenSHA != "" {
				return fmt.Errorf("a read-configuration call had %s in its environment", name)
			}
		}
		if n == 0 {
			return fmt.Errorf("the devcontainer CLI never read the configuration")
		}
		return nil
	})
	sc.Step(`^the approval record held no byte of the token or the decoy$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		return slice100Scan(w.slice98StateRoot(), token, w.slice100().decoy)
	})
	sc.Step(`^the approve output has the whole line "([^"]*)"$`, func(want string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
			if line == want {
				return nil
			}
		}
		return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
	})
	sc.Step(`^the approve output has the credentials line of the claude-token grant with its source and the env name "([^"]*)" in place of a file target$`, func(name string) error {
		var grants []credentialGrant
		_ = json.Unmarshal(approvalJSON(w.approval.settings["credentials"]), &grants)
		for _, g := range grants {
			if g.Kind != "claude-token" {
				continue
			}
			want := "credentials: claude-token source=" + credentialApprovalEscape(string(approvalJSON(g.Source))) + " env=" + string(approvalJSON(name))
			for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
				if line == want {
					return nil
				}
			}
			return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
		}
		return fmt.Errorf("the request has no claude-token grant")
	})
	sc.Step(`^the approve output has no credentials line that names "([^"]*)"$`, func(text string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
			if strings.HasPrefix(line, "credentials:") && strings.Contains(line, text) {
				return fmt.Errorf("a credentials line names %q: %q", text, line)
			}
		}
		return nil
	})
	sc.Step(`^the approve output has no line that says "([^"]*)" or "([^"]*)"$`, func(first, second string) error {
		for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
			if strings.Contains(line, first) || strings.Contains(line, second) {
				return fmt.Errorf("the approve output says %q: %q", first+" / "+second, line)
			}
		}
		return nil
	})
	sc.Step(`^the approve output held no byte of the token or the decoy$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		if w.slice100().approved == "" {
			return fmt.Errorf("the approval's output was not kept")
		}
		if slice100Holds(w.slice100().approved, token, w.slice100().decoy) != "" {
			return fmt.Errorf("the approval's output held a credential")
		}
		return nil
	})
	sc.Step(`^the run's calls held the source's token and not the decoy$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		return w.slice100Delivered(token, w.slice100().decoy)
	})
	sc.Step(`^its error output names "([^"]*)" and no byte of its contents$`, func(pointer string) error {
		if !strings.Contains(w.stderr, pointer) {
			return fmt.Errorf("the error output does not name %s\n%s", pointer, w.report())
		}
		if slice100Holds(w.stderr+w.stdout, w.credentials.markers...) != "" {
			return fmt.Errorf("the output held a source's contents")
		}
		return nil
	})

	sc.Step(`^its remoteEnv held every other name the project wrote, and "HOME", and no other name$`, func() error {
		over, project, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		env, _ := over["remoteEnv"].(map[string]any)
		written, _ := project["remoteEnv"].(map[string]any)
		want := map[string]any{"HOME": env["HOME"], slice100Variable: slice100Reference}
		for key, value := range written {
			if key != slice100Variable {
				want[key] = value
			}
		}
		if fmt.Sprint(env) != fmt.Sprint(want) || env["HOME"] == nil {
			return fmt.Errorf("remoteEnv is %v, want %v", env, want)
		}
		return nil
	})
	sc.Step(`^its runArgs were the layer's, unchanged by the grant$`, func() error { return w.slice98RunArgs(fmt.Sprintf(slice106Layer, "none")) })
	sc.Step(`^the generated configuration the devcontainer CLI was given had the run's network, its proxy address and the token reference in remoteEnv$`, func() error {
		name, err := w.slice106Internal()
		if err != nil {
			return err
		}
		if err := w.slice98RunArgs(fmt.Sprintf(slice106Layer, name)); err != nil {
			return err
		}
		if _, err := w.slice106ProxyAddress(); err != nil {
			return err
		}
		over, _, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		if env, _ := over["remoteEnv"].(map[string]any); env[slice100Variable] != slice100Reference {
			return fmt.Errorf("remoteEnv %s is %v, want %q", slice100Variable, env[slice100Variable], slice100Reference)
		}
		return nil
	})
	sc.Step(`^no request the engine fixture received held a byte of the token$`, func() error {
		token, err := w.slice100Token()
		if err != nil {
			return err
		}
		e := w.slice106().engine
		e.mu.Lock()
		defer e.mu.Unlock()
		if len(e.bodies) == 0 {
			return fmt.Errorf("the engine fixture received no request body: the observation saw nothing to scan")
		}
		for _, body := range e.bodies {
			if slice100Holds(string(body), token) != "" {
				return fmt.Errorf("a request to the engine held the token")
			}
		}
		return nil
	})

	sc.Step(`^the checkout's devcontainer\.json does not list the claude-code feature$`, func() error {
		features, _ := w.doctor.manifest["features"].(map[string]any)
		for key := range features {
			if slice100Lists(key) {
				return fmt.Errorf("the project lists %s", key)
			}
		}
		return nil
	})
	sc.Step(`^the read-configuration call and the "up" call were each given --additional-features naming "([^"]*)" before approval and the approved digest after it$`, func(id string) error {
		calls, err := w.slice98Calls()
		if err != nil {
			return err
		}
		reads := 0
		for _, c := range calls {
			if c.Verb == "read-configuration" {
				reads++
				if err := w.slice100Named(c, id); err != nil {
					return err
				}
			}
		}
		if reads == 0 {
			return fmt.Errorf("the devcontainer CLI never read the configuration")
		}
		after, err := w.slice100Three()
		if err != nil {
			return err
		}
		if err := w.slice100Named(after[0], slice100Name+"@"+slice100Digest); err != nil {
			return err
		}
		// The CLI's exec takes no --additional-features: it works in the container up built.
		for _, c := range after[1:] {
			if value, ok := w.slice100Additional(c); ok {
				return fmt.Errorf("the %s call was given --additional-features %s", c.Verb, value)
			}
		}
		return nil
	})
	sc.Step(`^the read-configuration call was given --additional-features$`, func() error {
		calls, err := w.slice98Calls()
		if err != nil {
			return err
		}
		for _, c := range calls {
			if _, ok := w.slice100Additional(c); ok && c.Verb == "read-configuration" {
				return nil
			}
		}
		return fmt.Errorf("no read-configuration call was given --additional-features")
	})
	sc.Step(`^the approval record lists that feature with its digest$`, func() error {
		return w.slice100Record(func(entries []any) error {
			n := 0
			for _, e := range entries {
				if m, _ := e.(map[string]any); m["id"] == slice100FeatureID && m["digest"] == slice100Digest {
					n++
				}
			}
			if n != 1 {
				return fmt.Errorf("the approval record lists the feature %d times with its digest: %v", n, entries)
			}
			return nil
		})
	})
	sc.Step(`^the registry answers another digest for the claude-code feature once the approval was made$`, func() error {
		w.slice100().otherDigest = true
		return w.devcontainerWrite()
	})
}

// slice100Delivered is every call after the read holding the token's SHA-256 and not the other's.
func (w *world) slice100Delivered(token, other string) error {
	calls, err := w.slice100Three()
	if err != nil {
		return err
	}
	for _, c := range calls[1:] {
		if c.TokenSHA != slice100SHA(token) {
			return fmt.Errorf("the %s call's %s hashes to %q, want the source's token's hash", c.Verb, slice100Variable, c.TokenSHA)
		}
		if other != "" && c.TokenSHA == slice100SHA(other) {
			return fmt.Errorf("the %s call held the other token", c.Verb)
		}
	}
	return nil
}

// slice100Record is the features the stored approval lists.
func (w *world) slice100Record(check func([]any) error) error {
	var record struct {
		Settings struct {
			Devcontainer struct{ Features []any }
		}
	}
	data, err := os.ReadFile(w.approval.record)
	if err != nil {
		return fmt.Errorf("%w\n%s", err, w.report())
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	return check(record.Settings.Devcontainer.Features)
}
