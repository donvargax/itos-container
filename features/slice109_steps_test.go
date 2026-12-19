package features

// slice-109's local steps (credentials-run.feature ID-CREDRUN-34 to 38, 40 and 42,
// harness-home.feature ID-HOME-40): the codex-login grant against the fake CLI and the engine
// fixture. Every login here is synthetic, in the account home the fixture isolates. The Givens write
// files only; the approval step keeps what approve did for the Then steps. The real-engine rows'
// steps are in slice109_engine_test.go.

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

const (
	slice109Version = "0.177.3"
	slice109SHA     = "385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850"
	slice109Target  = "/run/itos-container/credentials/codex-login"
	slice109Feature = "ghcr.io/jsburckhardt/devcontainer-features/codex:1"
	slice109Line    = "Run adds Codex " + slice109Version + " (release package SHA-256 " + slice109SHA + "), with its own update check, analytics, plugins and sandbox off; the container is the sandbox."
	// The host's own Codex files hold this, so a row can tell whether they reached the workload.
	slice109HostMarker = "itos-synthetic-host-codex-file"
)

// slice109Login is a synthetic ChatGPT login as Codex stores one.
type slice109Login struct {
	data    []byte
	access  string
	secrets []string // what no argument, output or file of a run may hold
}

type slice109World struct {
	locals  []string // ID-HOME-47: the listed local features, below .devcontainer
	login   slice109Login
	before  map[string]map[string]string // the account home's Codex folders as the Given left them
	policy  []slice109Result             // ID-CREDRUN-42: the two inspections
	doctor  []slice109Result             // ID-CREDRUN-37: the two runs of the command
	warning string
	command string // ID-CREDRUN-37: the command both runs ran
	caller  string // ID-CREDRUN-38: the caller's directory
	callers []byte
	callee  os.FileInfo
	engine  slice109Engine
}

type slice109Result struct {
	stdout, stderr string
	exit           int
}

func (w *world) slice109() *slice109World {
	if w.slice109World == nil {
		w.slice109World = &slice109World{}
	}
	return w.slice109World
}

func slice109Random() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", random), nil
}

// slice109NewLogin is a login that real Codex reports as logged in without a network: an access
// token that expires in the future and a last_refresh of now. Nothing in it is a real token.
func slice109NewLogin() (slice109Login, error) {
	marker, err := slice109Random()
	if err != nil {
		return slice109Login{}, err
	}
	encode := func(v any) string {
		data, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(data)
	}
	account := "synthetic-account-" + marker
	token := func(use string) string {
		return encode(map[string]any{"alg": "none"}) + "." + encode(map[string]any{
			"exp": time.Now().Add(240 * time.Hour).Unix(), "email": "synthetic@example.invalid", "use": use + "-" + marker,
			"https://api.openai.com/auth": map[string]any{"chatgpt_plan_type": "plus", "chatgpt_account_id": account},
		}) + ".c2ln"
	}
	access, id, refresh := token("access"), token("id"), "itos-synthetic-refresh-"+marker
	data, err := json.Marshal(map[string]any{"auth_mode": "chatgpt", "OPENAI_API_KEY": nil,
		"tokens":       map[string]any{"id_token": id, "access_token": access, "refresh_token": refresh, "account_id": account},
		"last_refresh": time.Now().UTC().Format(time.RFC3339)})
	return slice109Login{data: data, access: access, secrets: []string{access, id, refresh, account}}, err
}

func (w *world) slice109AccountHome() string { return w.doctor.env["SLICE_21_ACCOUNT_HOME"] }

// slice109Host writes the prepared host: the login in its private directory, linked from the Codex
// home, which holds a config.toml and an AGENTS.md of its own.
func (w *world) slice109Host(private, codex string) error {
	login, err := slice109NewLogin()
	if err != nil {
		return err
	}
	s := w.slice109()
	s.login = login
	home := w.slice109AccountHome()
	for _, dir := range []string{private, codex} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o700); err != nil {
			return err
		}
	}
	for name, content := range map[string][]byte{
		filepath.Join(private, "auth.json"): login.data,
		filepath.Join(codex, "config.toml"): []byte("# " + slice109HostMarker + "\n"),
		filepath.Join(codex, "AGENTS.md"):   []byte(slice109HostMarker + "\n"),
	} {
		if err := os.WriteFile(filepath.Join(home, name), content, 0o600); err != nil {
			return err
		}
	}
	return os.Symlink(filepath.Join("..", private, "auth.json"), filepath.Join(home, codex, "auth.json"))
}

// slice109Grant is the codex-login grant as the approval shows it: its source is the fixed one.
func (w *world) slice109Grant() credentialGrant {
	return credentialGrant{Kind: "codex-login", Source: filepath.Join(w.slice109AccountHome(), ".codex-login", "auth.json")}
}

// slice109Entries are the grants as the policy file spells them: codex-login takes no source.
func slice109Entries(grants []credentialGrant) []any {
	entries := []any{}
	for _, grant := range grants {
		if grant.Kind == "codex-login" {
			entries = append(entries, map[string]string{"kind": grant.Kind})
			continue
		}
		entries = append(entries, grant)
	}
	return entries
}

// slice109Ask asks to approve at a terminal and answers yes. It keeps approve's exit and output,
// a refusal included, for the Then steps.
func (w *world) slice109Ask() error {
	if err := w.approvalTerminal("plain", "y", "", ""); err != nil {
		return err
	}
	w.slice100().approved = w.stdout + "\n" + w.stderr
	return nil
}

func slice109HasLine(text, want string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		if line == want {
			return true
		}
	}
	return false
}

// slice109Mount is one bind of the generated configuration.
type slice109Mount struct {
	source, target string
	readOnly       bool
}

// slice109Mounts are all the host paths the generated configuration binds.
func (w *world) slice109Mounts() ([]slice109Mount, slice98Call, error) {
	over, _, call, err := w.slice98Override()
	if err != nil {
		return nil, call, err
	}
	var specs []string
	if workspace, ok := over["workspaceMount"].(string); ok && workspace != "" {
		specs = append(specs, workspace)
	}
	for _, mount := range slice98List(over["mounts"]) {
		if text, ok := mount.(string); ok {
			specs = append(specs, text)
			continue
		}
		object, _ := mount.(map[string]any)
		specs = append(specs, fmt.Sprintf("type=%v,source=%v,target=%v", object["type"], object["source"], object["target"]))
	}
	args := slice98List(over["runArgs"])
	for i, arg := range args {
		text, _ := arg.(string)
		switch {
		case strings.HasPrefix(text, "--mount="):
			specs = append(specs, strings.TrimPrefix(text, "--mount="))
		case text == "--mount" && i+1 < len(args):
			specs = append(specs, fmt.Sprint(args[i+1]))
		case strings.HasPrefix(text, "-v") || strings.HasPrefix(text, "--volume") || strings.HasPrefix(text, "--device"):
			return nil, call, fmt.Errorf("runArgs holds %q, which this check does not read", text)
		}
	}
	var mounts []slice109Mount
	for _, spec := range specs {
		var m slice109Mount
		kind := ""
		for _, field := range strings.Split(spec, ",") {
			key, value, _ := strings.Cut(field, "=")
			switch key {
			case "type":
				kind = value
			case "source", "src":
				m.source = value
			case "target", "dst", "destination":
				m.target = value
			case "readonly", "ro":
				m.readOnly = value != "false"
			}
		}
		if kind == "bind" {
			mounts = append(mounts, m)
		}
	}
	return mounts, call, nil
}

// slice109Kept is whether text holds none of the login's secrets.
func (w *world) slice109Kept(what, text string) error {
	if slice100Holds(text, w.slice109().login.secrets...) != "" {
		return fmt.Errorf("%s holds a byte sequence of the synthetic login", what)
	}
	return nil
}

func (w *world) slice109Steps(sc *godog.ScenarioContext) {
	w.slice109EngineSteps(sc)
	w.slice109RepairEngineSteps(sc)
	w.slice109PolicySteps(sc)
	w.slice109RunSteps(sc)
	w.slice109DoctorSteps(sc)
	w.slice109RepairSteps(sc)
	sc.Step(`^the account home holds a synthetic Codex login in "([^"]*)", linked from "([^"]*)" beside a config\.toml and an AGENTS\.md$`, func(private, codex string) error {
		if err := w.slice109Host(private, codex); err != nil {
			return err
		}
		w.slice109().before = map[string]map[string]string{}
		for _, dir := range []string{private, codex} {
			tree, err := doctorTree(filepath.Join(w.slice109AccountHome(), dir))
			if err != nil {
				return err
			}
			w.slice109().before[dir] = tree
		}
		return nil
	})
	sc.Step(`^itos-container is asked to approve at a terminal and is answered yes$`, w.slice109Ask)
	sc.Step(`^the approve output has the whole line '(.*)'$`, func(want string) error {
		want = strings.ReplaceAll(want, "<account home>", w.slice109AccountHome())
		if !slice109HasLine(w.slice100().approved, want) {
			return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
		}
		return nil
	})
	sc.Step(`^the approve output (has|does not have) the whole line that names the added Codex install$`, func(says string) error {
		if got := slice109HasLine(w.slice100().approved, slice109Line); got != (says == "has") {
			return fmt.Errorf("the approve output holding the Codex install's line is %v, want the output that %s it\n%s", got, says, w.slice100().approved)
		}
		return nil
	})
}

func (w *world) slice109PolicySteps(sc *godog.ScenarioContext) {
	sc.Step(`^file-only doctor inspects that policy, then the same policy with a source on its codex-login entry$`, func() error {
		path := filepath.Join(w.dir, "itos-container.yaml")
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sourced := strings.Replace(string(data), "{kind: codex-login}", "{kind: codex-login, source: /synthetic-sources/codex}", 1)
		if sourced == string(data) {
			return fmt.Errorf("the policy has no codex-login entry to give a source")
		}
		for _, policy := range []string{string(data), sourced} {
			if err := os.WriteFile(path, []byte(policy), 0o600); err != nil {
				return err
			}
			if err := w.runWith(w.env(), "doctor --policy-only --json"); err != nil {
				return err
			}
			w.slice109().policy = append(w.slice109().policy, slice109Result{w.stdout, w.stderr, w.exit})
		}
		return nil
	})
	inspected := func(i, exit int) (map[string]any, error) {
		results := w.slice109().policy
		if len(results) != 2 {
			return nil, fmt.Errorf("the policy was inspected %d times, want 2", len(results))
		}
		w.stdout, w.stderr, w.exit = results[i].stdout, results[i].stderr, results[i].exit
		if err := w.exitsWith(exit); err != nil {
			return nil, err
		}
		return w.json()
	}
	sc.Step(`^the first reports the codex-login entry with source "([^"]*)" and exit (\d+)$`, func(source string, exit int) error {
		report, err := inspected(0, exit)
		if err != nil {
			return err
		}
		want := []any{map[string]any{"kind": "codex-login", "source": source}}
		if got := object(report["policy"])["credentials"]; !reflect.DeepEqual(got, want) {
			return fmt.Errorf("the policy reports the credentials %v, want %v", got, want)
		}
		return nil
	})
	sc.Step(`^the second reports exactly (\S+) at "([^"]*)" with exit (\d+)$`, func(rule, path string, exit int) error {
		report, err := inspected(1, exit)
		if err != nil {
			return err
		}
		problems := slice98List(report["problems"])
		if len(problems) != 1 || object(problems[0])["rule"] != rule || object(problems[0])["path"] != path {
			return fmt.Errorf("the problems are %v, want exactly %s at %s", problems, rule, path)
		}
		return nil
	})
}

func (w *world) slice109RunSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the generated configuration bound the account home's "([^"]*)" read-write at "([^"]*)"$`, func(dir, target string) error {
		mounts, _, err := w.slice109Mounts()
		if err != nil {
			return err
		}
		source := filepath.Join(w.slice109AccountHome(), dir)
		for _, m := range mounts {
			if m.source == source && m.target == target && !m.readOnly {
				return nil
			}
		}
		return fmt.Errorf("no read-write bind of %s at %s: %v", source, target, mounts)
	})
	sc.Step(`^the only host paths it bound were the checkout, the run's environment file and that directory$`, func() error {
		mounts, call, err := w.slice109Mounts()
		if err != nil {
			return err
		}
		want := map[string]bool{
			w.slice108Root(): true,
			filepath.Join(filepath.Dir(call.OverridePath), "environment"): true,
			filepath.Join(w.slice109AccountHome(), ".codex-login"):        true,
		}
		got := map[string]bool{}
		for _, m := range mounts {
			got[m.source] = true
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("the configuration binds %v, want exactly %v", got, want)
		}
		return nil
	})
	sc.Step(`^its remoteEnv set "([^"]*)" to the run's home followed by "([^"]*)"$`, func(name, suffix string) error {
		over, _, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		env, _ := over["remoteEnv"].(map[string]any)
		home, _ := env["HOME"].(string)
		if home == "" || env[name] != home+suffix {
			return fmt.Errorf("remoteEnv %s is %v, want the run's home %q followed by %q", name, env[name], home, suffix)
		}
		return nil
	})
	sc.Step(`^no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login$`, func() error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		login := w.slice109().login
		values := map[string]bool{slice100SHA(string(login.data)): true}
		for _, secret := range login.secrets {
			values[slice100SHA(secret)] = true
		}
		all, err := w.slice98Calls()
		if err != nil {
			return err
		}
		for _, c := range all {
			for name, sum := range c.EnvSHA {
				if values[sum] {
					return fmt.Errorf("the %s call's %s held the login", c.Verb, name)
				}
			}
			texts := []string{strings.Join(c.Argv, "\x00"), c.Dir, c.Override}
			for _, content := range c.RunDir {
				texts = append(texts, content)
			}
			if err := w.slice109Kept("the "+c.Verb+" call", strings.Join(texts, "\x00")); err != nil {
				return err
			}
		}
		if err := w.slice109Kept("the run's or the approval's output", w.stdout+"\n"+w.stderr+"\n"+w.slice100().approved); err != nil {
			return err
		}
		for _, root := range []string{w.slice98StateRoot(), w.doctor.checkout} {
			if err := slice100Scan(root, login.secrets...); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the account home's "([^"]*)" and "([^"]*)" are unchanged$`, func(first, second string) error {
		for _, dir := range []string{first, second} {
			tree, err := doctorTree(filepath.Join(w.slice109AccountHome(), dir))
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(tree, w.slice109().before[dir]) {
				return fmt.Errorf("the account home's %s changed", dir)
			}
		}
		return nil
	})
	sc.Step(`^after the approval the Codex login is "(.*)"$`, func(state string) error {
		home := w.slice109AccountHome()
		private, codex := filepath.Join(home, ".codex-login"), filepath.Join(home, ".codex")
		login := filepath.Join(private, "auth.json")
		switch state {
		case "removed":
			return os.Remove(login)
		case "replaced by a link to another file":
			if err := os.Remove(login); err != nil {
				return err
			}
			return os.Symlink(w.credentials.paths["claude-b"], login)
		case `in a directory replaced by a link to the ".codex"`:
			if err := os.Rename(login, filepath.Join(codex, "auth.json")); err != nil {
				return err
			}
			if err := os.Remove(private); err != nil {
				return err
			}
			return os.Symlink(codex, private)
		}
		return fmt.Errorf("unknown login state %q", state)
	})
	sc.Step(`^its error output names "([^"]*)" and no byte of the login$`, func(pointer string) error {
		if !strings.Contains(w.stderr, pointer) {
			return fmt.Errorf("the error output does not name %s\n%s", pointer, w.report())
		}
		return w.slice109Kept("the run's output", w.stdout+"\n"+w.stderr)
	})
	sc.Step(`^run's own environment holds "([^"]*)" as the path of a caller directory holding its own synthetic "([^"]*)"$`, func(name, file string) error {
		s := w.slice109()
		s.caller = filepath.Join(filepath.Dir(w.doctor.checkout), "caller-codex")
		if err := os.Mkdir(s.caller, 0o700); err != nil {
			return err
		}
		login, err := slice109NewLogin()
		if err != nil {
			return err
		}
		path := filepath.Join(s.caller, file)
		if err := os.WriteFile(path, login.data, 0o600); err != nil {
			return err
		}
		s.callers, w.doctor.env[name] = login.data, s.caller
		s.callee, err = os.Lstat(path)
		return err
	})
	sc.Step(`^itos-container runs with "--mount" of that directory and "--env CODEX_HOME" before "-- git status"$`, func() error {
		return w.runWith(w.env(), `run --mount "`+w.slice109().caller+`" --env CODEX_HOME -- git status`)
	})
	sc.Step(`^the caller directory's "([^"]*)" is the same regular file with the same bytes$`, func(file string) error {
		s := w.slice109()
		path := filepath.Join(s.caller, file)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, s.callee) {
			return fmt.Errorf("the caller's %s is not the file it was (%v)", file, err)
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != string(s.callers) {
			return fmt.Errorf("the caller's %s holds other bytes (%v)", file, err)
		}
		return nil
	})
}

func (w *world) slice109DoctorSteps(sc *godog.ScenarioContext) {
	sc.Step(`^itos-container runs "([^"]*)", then again after a file "([^"]*)" is added to the account home's "([^"]*)"$`, func(command, file, dir string) error {
		s := w.slice109()
		private := filepath.Join(w.slice109AccountHome(), dir)
		s.warning = fmt.Sprintf("warning credential.extra-files %q: the Codex login directory holds files besides the login file, which a run's workload can read and change; move them out", private)
		s.command = command
		for i := range 2 {
			if i == 1 {
				if err := os.WriteFile(filepath.Join(private, file), []byte("synthetic note\n"), 0o600); err != nil {
					return err
				}
			}
			if err := w.runWith(w.env(), command); err != nil {
				return err
			}
			s.doctor = append(s.doctor, slice109Result{w.stdout, w.stderr, w.exit})
		}
		return nil
	})
	sc.Step(`^only the second output has the whole extra-files warning line naming that directory$`, func() error {
		s := w.slice109()
		if len(s.doctor) != 2 {
			return fmt.Errorf("the command ran %d times, want 2", len(s.doctor))
		}
		first, second := s.doctor[0].stdout+"\n"+s.doctor[0].stderr, s.doctor[1].stdout+"\n"+s.doctor[1].stderr
		if strings.Contains(first, "credential.extra-files") {
			return fmt.Errorf("the first output warns of extra files:\n%s", first)
		}
		if !slice109HasLine(second, s.warning) || strings.Count(second, "credential.extra-files") != 1 {
			return fmt.Errorf("the second output does not have exactly the line %q:\n%s", s.warning, second)
		}
		return nil
	})
	sc.Step(`^both runs of the command exit with the same code and report no other difference$`, func() error {
		s := w.slice109()
		without := func(text string) string { return strings.Replace(text, s.warning+"\n", "", 1) }
		a, b := s.doctor[0], s.doctor[1]
		if a.exit != b.exit || a.stdout != without(b.stdout) || a.stderr != without(b.stderr) {
			return fmt.Errorf("the runs differ beyond the warning: exit %d and %d\n%s%s\n---\n%s%s", a.exit, b.exit, a.stdout, a.stderr, b.stdout, b.stderr)
		}
		return nil
	})
	sc.Step(`^with that directory no longer listable, the command reports what it did before the file was added$`, func() error {
		s := w.slice109()
		private := filepath.Join(w.slice109AccountHome(), ".codex-login")
		// Write and search stay, so the login still opens by name.
		if err := os.Chmod(private, 0o300); err != nil {
			return err
		}
		w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.Chmod(private, 0o700) })
		if err := w.runWith(w.env(), s.command); err != nil {
			return err
		}
		if a := s.doctor[0]; a.exit != w.exit || a.stdout != w.stdout || a.stderr != w.stderr {
			return fmt.Errorf("the unlistable directory changed the report: exit %d and %d\n%s%s\n---\n%s%s", a.exit, w.exit, a.stdout, a.stderr, w.stdout, w.stderr)
		}
		return nil
	})
	sc.Step(`^neither output holds a byte of the synthetic login$`, func() error {
		for _, r := range w.slice109().doctor {
			if err := w.slice109Kept("the output", r.stdout+"\n"+r.stderr); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the checkout's devcontainer\.json lists the features "([^"]*)"$`, func(listed string) error {
		if listed != "" {
			w.doctor.manifest["features"] = map[string]any{listed: map[string]any{}}
			w.dc().sets = append(w.dc().sets, devcontainerSet{kind: "oci", id: listed, digest: slice100Digest})
		}
		if err := w.approvalManifest(); err != nil {
			return err
		}
		return w.devcontainerWrite()
	})
	sc.Step(`^the "up" call was (given|not given) the product's install of Codex "([^"]*)" with that release package's SHA-256, below its workspace folder's "([^"]*)"$`, func(given, version, folder string) error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 || calls[0].Verb != "up" {
			return fmt.Errorf("the devcontainer CLI was never called as up (%v)\n%s", err, w.report())
		}
		up := calls[0]
		if given == "not given" {
			for _, feature := range up.LocalFeatures {
				return fmt.Errorf("the up call was given the local feature %q", feature.Key)
			}
			return nil
		}
		if len(up.LocalFeatures) != 1 {
			return fmt.Errorf("the up call was given %d local features, want the Codex install: %q", len(up.LocalFeatures), up.Argv)
		}
		feature := up.LocalFeatures[0]
		boundary := filepath.Join(up.WorkspaceFolder, folder)
		if rel, err := filepath.Rel(boundary, feature.Dir); err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			return fmt.Errorf("the feature %q lies at %q, not below %q", feature.Key, feature.Dir, boundary)
		}
		text := ""
		for _, content := range feature.Files {
			text += content + "\x00"
		}
		if _, ok := feature.Files["devcontainer-feature.json"]; !ok || !strings.Contains(text, version) || !strings.Contains(text, slice109SHA) {
			return fmt.Errorf("the feature %q is not an install of Codex %s checked against its SHA-256", feature.Key, version)
		}
		return nil
	})
	sc.Step(`^the checkout holds no file of the install$`, func() error {
		return filepath.WalkDir(w.doctor.checkout, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if entry.Name() == "devcontainer-feature.json" || strings.Contains(string(data), slice109SHA) {
				return fmt.Errorf("the checkout holds %s", path)
			}
			return nil
		})
	})
}
