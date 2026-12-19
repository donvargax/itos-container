package features

// slice-118's local steps (credentials-run.feature ID-CREDRUN-43 to 46, harness-home.feature
// ID-HOME-42), against the fake CLI of features/testdata/devcontainer. The account home is the
// row's private one and every login is synthetic. The real-engine rows' steps are in
// slice118_engine_test.go. The approval step, the path and line steps and the file-only doctor
// steps name no harness, so another login slice can use them.

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

const (
	slice118Version     = "1.5.27"
	slice118ArchiveSHA  = "7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2"
	slice118Archive     = "https://github.com/google-antigravity/antigravity-cli/releases/download/" + slice118Version + "/agy_cli_linux_x64.tar.gz"
	slice118InstallLine = "Run adds Antigravity CLI " + slice118Version + " (release archive SHA-256 " + slice118ArchiveSHA + ") as agy."
	slice118Target      = "/run/itos-container/credentials/agy-login"
	slice118LoginFile   = "antigravity-oauth-token"
)

type slice118World struct {
	access, refresh string              // the synthetic login's tokens
	home            map[string]runEntry // the account home's ".gemini" before the product ran
	doctor          []doctorResult      // file-only doctor, without and with a source
	engine          *slice118Engine     // a real-engine row's state
	left            string              // the file left in the run's home
}

func (w *world) slice118() *slice118World {
	if w.slice118World == nil {
		w.slice118World = &slice118World{}
	}
	return w.slice118World
}

func (w *world) slice118Home() string { return w.doctor.env["SLICE_21_ACCOUNT_HOME"] }

func (w *world) slice118Data() string {
	return filepath.Join(w.slice118Home(), ".gemini", "antigravity-cli")
}

// slice118Directory writes a synthetic Antigravity data directory into the account home: a login
// that expires far in the future, an earlier conversation and a settings.json.
func (w *world) slice118Directory() error {
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	s := w.slice118()
	s.access = fmt.Sprintf("itos-synthetic-access-%x", random[:16])
	s.refresh = fmt.Sprintf("itos-synthetic-refresh-%x", random[16:])
	login, err := json.Marshal(map[string]any{"auth_method": "consumer", "token": map[string]any{
		"access_token": s.access, "refresh_token": s.refresh, "token_type": "Bearer", "expiry": "2099-01-01T00:00:00Z"}})
	if err != nil {
		return err
	}
	data := w.slice118Data()
	if err := os.MkdirAll(filepath.Join(data, "conversations"), 0o700); err != nil {
		return err
	}
	for name, content := range map[string]string{
		slice118LoginFile:            string(login),
		"settings.json":              "{}\n",
		"conversations/earlier.note": "a synthetic earlier conversation\n",
	} {
		if err := os.WriteFile(filepath.Join(data, name), []byte(content), 0o600); err != nil {
			return err
		}
	}
	s.home, err = runTree(filepath.Join(w.slice118Home(), ".gemini"))
	return err
}

const slice118Left = "a synthetic file a lifecycle hook left\n"

// slice118RunHome makes the private folder the fake's check runs in, holding a regular file at name.
func (w *world) slice118RunHome(name string) error {
	home := filepath.Join(w.devcontainerDir, "run-home")
	path := filepath.Join(home, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(slice118Left), 0o600); err != nil {
		return err
	}
	w.slice118().left = path
	w.dc().checkHome = home
	return w.devcontainerWrite()
}

func (w *world) slice118Kept() error {
	// A check the fake could not run would leave the file too.
	if strings.Contains(w.stderr, "fake devcontainer:") {
		return fmt.Errorf("the fake did not run the check\n%s", w.report())
	}
	path := w.slice118().left
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is no longer a regular file: %v", path, info.Mode())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if string(data) != slice118Left {
		return fmt.Errorf("%s holds %q", path, data)
	}
	return nil
}

// slice118Approve asks for approval at a terminal and answers yes, and keeps the exit and the
// output, a refusal included, for Then.
func (w *world) slice118Approve() error {
	p, err := w.startApproval("plain", "", "y")
	if err != nil {
		return err
	}
	p.answer("y")
	w.finishApproval(p)
	w.slice100().approved = w.stdout + "\n" + w.stderr
	return nil
}

type slice118Bind struct {
	source, target string
	readOnly       bool
}

// slice118Mount reads one mount written as the engine's comma-separated fields.
func slice118Mount(text string) (slice118Bind, bool) {
	bind, isBind := slice118Bind{}, false
	for _, field := range strings.Split(text, ",") {
		key, value, _ := strings.Cut(field, "=")
		switch key {
		case "type":
			isBind = value == "bind"
		case "source", "src":
			bind.source = value
		case "target", "dst", "destination":
			bind.target = value
		case "readonly", "ro":
			bind.readOnly = value != "false"
		}
	}
	return bind, isBind
}

// slice118Binds is every host path the generated configuration binds, the workspace's included.
func slice118Binds(over map[string]any) []slice118Bind {
	var out []slice118Bind
	add := func(text string) {
		if bind, ok := slice118Mount(text); ok {
			out = append(out, bind)
		}
	}
	volume := func(text string) {
		parts := strings.Split(text, ":")
		if len(parts) > 1 {
			out = append(out, slice118Bind{source: parts[0], target: parts[1], readOnly: len(parts) > 2 && slices.Contains(strings.Split(parts[2], ","), "ro")})
		}
	}
	args := slice98List(over["runArgs"])
	for i, a := range args {
		arg, _ := a.(string)
		next := ""
		if i+1 < len(args) {
			next, _ = args[i+1].(string)
		}
		flag, value, joined := strings.Cut(arg, "=")
		if !joined {
			value = next
		}
		switch flag {
		case "--mount":
			add(value)
		case "-v", "--volume":
			volume(value)
		}
	}
	for _, m := range slice98List(over["mounts"]) {
		switch mount := m.(type) {
		case string:
			add(mount)
		case map[string]any:
			if mount["type"] == "bind" {
				source, _ := mount["source"].(string)
				target, _ := mount["target"].(string)
				out = append(out, slice118Bind{source: source, target: target})
			}
		}
	}
	if workspace, _ := over["workspaceMount"].(string); workspace != "" {
		add(workspace)
	}
	return out
}

// slice118Needles are what of the synthetic login must appear nowhere.
func (w *world) slice118Needles() []string {
	return []string{w.slice118().access, w.slice118().refresh}
}

// slice118Doctor is one file-only doctor result's credentials entry of the kind.
func slice118Doctor(result doctorResult, kind string) (map[string]any, error) {
	var out map[string]any
	if err := json.Unmarshal([]byte(result.stdout), &out); err != nil {
		return nil, fmt.Errorf("standard output is not one JSON object: %v: %q", err, result.stdout)
	}
	entries, _ := object(out["policy"])["credentials"].([]any)
	for _, entry := range entries {
		if m, _ := entry.(map[string]any); m["kind"] == kind {
			return m, nil
		}
	}
	return nil, fmt.Errorf("the effective policy holds no %s entry: exit %d, %s", kind, result.exit, result.stdout)
}

// slice118HasLine is whether the approve output has the whole line.
func (w *world) slice118HasLine(want string) error {
	for _, line := range strings.Split(strings.ReplaceAll(w.slice100().approved, "\r", ""), "\n") {
		if line == want {
			return nil
		}
	}
	return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
}

func (w *world) slice118Steps(sc *godog.ScenarioContext) {
	w.slice118EngineSteps(sc)

	sc.Step(`^file-only doctor inspects that policy, then the same policy with a source on its ([a-z-]+) entry$`, func(kind string) error {
		if w.policy == nil {
			if err := w.isolatePolicy(); err != nil {
				return err
			}
		}
		path := filepath.Join(w.dir, "itos-container.yaml")
		policy, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		entry := "kind: " + kind
		if !strings.Contains(string(policy), entry) {
			return fmt.Errorf("the policy has no %q", entry)
		}
		for _, data := range []string{string(policy), strings.Replace(string(policy), entry, entry+", source: /outside", 1)} {
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				return err
			}
			if err := w.runWith(w.env(), "doctor --policy-only --json"); err != nil {
				return err
			}
			w.slice118().doctor = append(w.slice118().doctor, doctorResult{stdout: w.stdout, stderr: w.stderr, exit: w.exit})
		}
		return nil
	})
	sc.Step(`^the first reports the ([a-z-]+) entry with source "([^"]*)" and exit (\d+)$`, func(kind, source string, code int) error {
		result := w.slice118().doctor[0]
		entry, err := slice118Doctor(result, kind)
		if err != nil {
			return err
		}
		if entry["source"] != source || result.exit != code {
			return fmt.Errorf("the entry is %v with exit %d, want source %q and exit %d", entry, result.exit, source, code)
		}
		return nil
	})
	sc.Step(`^the second reports exactly ([a-z_.]+) at "([^"]*)" with exit (\d+)$`, func(rule, path string, code int) error {
		result := w.slice118().doctor[1]
		var out map[string]any
		if err := json.Unmarshal([]byte(result.stdout), &out); err != nil {
			return err
		}
		problems, _ := out["problems"].([]any)
		if len(problems) != 1 || result.exit != code || object(problems[0])["rule"] != rule || object(problems[0])["path"] != path {
			return fmt.Errorf("want exactly %s at %s with exit %d, got exit %d: %s", rule, path, code, result.exit, result.stdout)
		}
		return nil
	})

	sc.Step(`^the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings\.json$`, w.slice118Directory)
	sc.Step(`^itos-container is asked to approve at a terminal and is answered yes$`, w.slice118Approve)

	sc.Step(`^the generated configuration bound the account home's "([^"]*)" read-write at "([^"]*)"$`, func(folder, target string) error {
		over, _, _, err := w.slice98Override()
		if err != nil {
			return fmt.Errorf("%w\n%s", err, w.report())
		}
		want := slice118Bind{source: filepath.Join(w.slice118Home(), folder), target: target}
		if !slices.Contains(slice118Binds(over), want) {
			return fmt.Errorf("the generated configuration binds %+v, not %s read-write at %s", slice118Binds(over), want.source, target)
		}
		return nil
	})
	sc.Step(`^the only host paths it bound were the checkout, the run's environment file and that directory$`, func() error {
		over, _, call, err := w.slice98Override()
		if err != nil {
			return err
		}
		checkout, err := filepath.EvalSymlinks(w.doctor.checkout)
		if err != nil {
			return err
		}
		want := []string{checkout, filepath.Join(filepath.Dir(call.OverridePath), "environment"), w.slice118Data()}
		var got []string
		for _, bind := range slice118Binds(over) {
			got = append(got, strings.ReplaceAll(bind.source, "${localWorkspaceFolder}", checkout))
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			return fmt.Errorf("the bound host paths are %v, want %v", got, want)
		}
		return nil
	})
	sc.Step(`^no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login$`, func() error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		needles := w.slice118Needles()
		login, err := os.ReadFile(filepath.Join(w.slice118Data(), slice118LoginFile))
		if err != nil {
			return err
		}
		for _, c := range calls {
			texts := []string{strings.Join(c.Argv, "\x00"), c.Dir, c.Override}
			for _, content := range c.RunDir {
				texts = append(texts, content)
			}
			if slice100Holds(strings.Join(texts, "\x00"), needles...) != "" {
				return fmt.Errorf("the %s call's arguments or files held the login", c.Verb)
			}
			// The fake records only each variable's hash: the login, or a token of it, as a whole value.
			for name, sum := range c.EnvSHA {
				for _, value := range append([]string{string(login)}, needles...) {
					if sum == slice100SHA(value) {
						return fmt.Errorf("the %s call's %s held the login", c.Verb, name)
					}
				}
			}
		}
		if slice100Holds(w.stdout+"\n"+w.stderr+w.slice100().approved, needles...) != "" {
			return fmt.Errorf("the run's or the approval's output held the login")
		}
		for _, root := range []string{w.slice98StateRoot(), w.doctor.checkout} {
			if err := slice100Scan(root, needles...); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the account home's "([^"]*)" is unchanged$`, func(folder string) error {
		got, err := runTree(filepath.Join(w.slice118Home(), folder))
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(got, w.slice118().home) {
			return fmt.Errorf("the account home's %s changed: %v, was %v", folder, got, w.slice118().home)
		}
		return nil
	})

	sc.Step(`^the approve output has the whole line '([^']*)'$`, func(want string) error {
		return w.slice118HasLine(strings.ReplaceAll(want, "<account home>", w.slice118Home()))
	})

	sc.Step(`^after the approval the Antigravity login is "([^"]*)"$`, func(state string) error {
		data := w.slice118Data()
		switch state {
		case "removed":
			return os.Remove(filepath.Join(data, slice118LoginFile))
		case "in a directory replaced by a link":
			if err := os.Rename(data, data+".moved"); err != nil {
				return err
			}
			return os.Symlink(data+".moved", data)
		}
		return fmt.Errorf("unknown login state %q", state)
	})
	sc.Step(`^its error output names "([^"]*)" and no byte of the login$`, func(pointer string) error {
		if !strings.Contains(w.stderr, pointer) {
			return fmt.Errorf("the error output does not name %s\n%s", pointer, w.report())
		}
		if slice100Holds(w.stderr+w.stdout, w.slice118Needles()...) != "" {
			return fmt.Errorf("the output held the login")
		}
		return nil
	})

	sc.Step(`^the "up" call was given the product's install of Antigravity CLI "([^"]*)" with that release archive's SHA-256, below its workspace folder's "([^"]*)"$`, func(version, folder string) error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 || calls[0].Verb != "up" {
			return fmt.Errorf("the devcontainer CLI was never called as up (%v)\n%s", err, w.report())
		}
		up := calls[0]
		if len(up.Added) != 1 {
			return fmt.Errorf("the up call was given %d local features, want the product's install alone: %q", len(up.Added), up.Argv)
		}
		below := filepath.ToSlash(filepath.Join(up.WorkspaceFolder, folder)) + "/"
		for path, files := range up.Added {
			var all strings.Builder
			for _, content := range files {
				all.WriteString(content)
			}
			if !strings.HasPrefix(path, below) || files["devcontainer-feature.json"] == "" || files["install.sh"] == "" {
				return fmt.Errorf("the feature %s is not a local feature below %s: %v", path, below, files)
			}
			url := strings.ReplaceAll(slice118Archive, slice118Version, version)
			for _, want := range []string{url, slice118ArchiveSHA} {
				if !strings.Contains(all.String(), want) {
					return fmt.Errorf("the install does not name %s: %v", want, files)
				}
			}
		}
		return nil
	})
	sc.Step(`^the approve output has the whole line that names the added Antigravity install$`, func() error {
		return w.slice118HasLine(slice118InstallLine)
	})
	sc.Step(`^the run's home holds a regular file at "([^"]*)" when the run checks it$`, w.slice118RunHome)
	sc.Step(`^the run's home still holds that regular file with the same bytes$`, w.slice118Kept)
	sc.Step(`^the devcontainer CLI was never given the command$`, func() error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		var verbs []string
		for _, c := range calls {
			verbs = append(verbs, c.Verb)
		}
		if !slices.Equal(verbs, []string{"up", "check"}) {
			return fmt.Errorf("the devcontainer CLI's calls were %q, want up and the check alone\n%s", verbs, w.report())
		}
		return nil
	})
	sc.Step(`^the checkout holds no file of the install$`, func() error {
		return filepath.WalkDir(w.doctor.checkout, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if entry.Name() == "devcontainer-feature.json" || entry.Name() == "install.sh" || strings.Contains(string(data), slice118ArchiveSHA) {
				return fmt.Errorf("the checkout holds %s", path)
			}
			return nil
		})
	})
}
