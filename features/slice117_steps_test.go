package features

// slice-117's local steps: pi on the host's own login file (credentials-run.feature ID-PI-01, 03 and
// 04, harness-home.feature ID-PI-02), against the fake CLI of features/testdata/devcontainer. The
// real-engine rows' steps are in slice117_engine_test.go. Steps slice-109 and slice-118 may share are
// written for any harness: the features listed, the variable under the run's home and the scan for a
// synthetic login.

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

const (
	slice117Package   = "@earendil-works/pi-coding-agent"
	slice117Integrity = "sha512-Z41LpZ3yYHSC/UUps6Mr39UMFPwH8elhJBG9DY1P7kuzsE5qSK/6eMj2EHzO5evJRQWLbKSqUMw+4nCNtIyiQg=="
	slice117Target    = "/run/itos-container/credentials/pi-login"
)

// slice117World is a pi row's synthetic agent folder on the host and what it held.
type slice117World struct {
	dir, login string
	keys       []string // every synthetic key the login file has held
	before     map[string]slice117File
	engine     slice117Engine
}

type slice117File struct {
	info os.FileInfo
	data string
}

func (w *world) slice117() *slice117World {
	if w.slice117World == nil {
		w.slice117World = &slice117World{}
	}
	return w.slice117World
}

// slice117Refused is a pi row whose product command ended on the unknown kind: the answer of a
// product without the work, which a Then judges and no Given or When stops at.
func (w *world) slice117Refused() bool {
	return w.slice117World != nil && w.exit == 2 && strings.Contains(w.stdout+w.stderr, "policy.credential_kind")
}

// slice117Seed approves a pi row's request through the product, whose record of its own install no
// fixture can predict. A product that refuses the kind gets the record the fixture calculates.
func (w *world) slice117Seed(generation string) (seeded bool, err error) {
	if w.slice117World == nil || generation != "1" {
		return false, nil
	}
	if err := w.approvalTerminal("plain", "y", "", ""); err != nil {
		return false, err
	}
	switch {
	case w.slice117Refused():
		return false, nil
	case w.exit != 0:
		return false, fmt.Errorf("approve at a terminal failed\n%s", w.report())
	}
	return true, w.approvalCapture()
}

// slice117Folder makes pi's own host layout: the folder 0755, its files 0600.
func (w *world) slice117Folder(dir string) error {
	p := w.slice117()
	p.dir, p.login = dir, filepath.Join(dir, "auth.json")
	if err := os.MkdirAll(filepath.Join(dir, "sessions", "synthetic"), 0o755); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return err
	}
	for name, content := range map[string]string{
		"settings.json":                    `{"defaultProvider":"itos-synthetic-pi-settings"}`,
		"sessions/synthetic/session.jsonl": `{"text":"itos-synthetic-pi-session"}` + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			return err
		}
	}
	return w.slice117Login()
}

func slice117Key() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("itos-synthetic-credential-%x", random), nil
}

func slice117Auth(key string) []byte {
	return []byte(`{"fake":{"type":"api_key","key":"` + key + `"}}`)
}

// slice117Login writes a new synthetic login into the same file.
func (w *world) slice117Login() error {
	p := w.slice117()
	key, err := slice117Key()
	if err != nil {
		return err
	}
	p.keys = append(p.keys, key)
	return os.WriteFile(p.login, slice117Auth(key), 0o600)
}

func (p *slice117World) snapshot() (map[string]slice117File, error) {
	out := map[string]slice117File{}
	err := filepath.WalkDir(p.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		file := slice117File{info: info}
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			file.data = string(data)
		}
		out[path] = file
		return nil
	})
	return out, err
}

// slice117Unchanged compares the folder with the snapshot, leaving the named files' bytes aside.
func (p *slice117World) unchanged(rewritten ...string) error {
	got, err := p.snapshot()
	if err != nil {
		return err
	}
	if len(p.before) == 0 || len(got) != len(p.before) {
		return fmt.Errorf("the pi folder holds %d entries, %d before the run", len(got), len(p.before))
	}
	for path, want := range p.before {
		have, ok := got[path]
		if !ok || have.info.Mode() != want.info.Mode() || !os.SameFile(have.info, want.info) || (have.data != want.data && !slices.Contains(rewritten, path)) {
			return fmt.Errorf("the run changed %s", path)
		}
	}
	return nil
}

type slice117Mount struct {
	source, target string
	readOnly       bool
}

// slice117Binds is every bind of a host path in a generated configuration.
func slice117Binds(override map[string]any) ([]slice117Mount, error) {
	var out []slice117Mount
	fields := func(text string) error {
		record, err := csv.NewReader(strings.NewReader(text)).Read()
		if err != nil {
			return fmt.Errorf("the mount %q: %w", text, err)
		}
		m, kind := slice117Mount{}, ""
		for _, field := range record {
			name, value, _ := strings.Cut(field, "=")
			switch name {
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
			out = append(out, m)
		}
		return nil
	}
	values := []any{override["workspaceMount"]}
	mounts, _ := override["mounts"].([]any)
	values = append(values, mounts...)
	for _, value := range values {
		switch v := value.(type) {
		case string:
			if err := fields(v); err != nil {
				return nil, err
			}
		case map[string]any:
			if v["type"] == "bind" {
				source, _ := v["source"].(string)
				target, _ := v["target"].(string)
				out = append(out, slice117Mount{source: source, target: target})
			}
		}
	}
	args := slice98List(override["runArgs"])
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		if name != "--mount" && name != "--volume" && name != "-v" {
			continue
		}
		if !joined && i+1 < len(args) {
			i++
			value, _ = args[i].(string)
		}
		if name == "--mount" {
			if err := fields(value); err != nil {
				return nil, err
			}
			continue
		}
		parts := strings.Split(value, ":")
		if len(parts) > 1 {
			out = append(out, slice117Mount{source: parts[0], target: parts[1], readOnly: len(parts) > 2 && slices.Contains(strings.Split(parts[2], ","), "ro")})
		}
	}
	return out, nil
}

// slice117Install is all a call could see that names what is installed: its arguments, its generated
// configuration and the files beside its --config.
func slice117Install(c slice98Call) string {
	text := strings.Join(c.Argv, "\n") + "\n" + c.Override
	for _, content := range c.ConfigText {
		text += "\n" + content
	}
	return text
}

func (w *world) slice117Steps(sc *godog.ScenarioContext) {
	w.slice117EngineSteps(sc)
	sc.Step(`^a synthetic pi agent folder of mode 0755 holding a synthetic login beside settings and a session$`, func() error {
		c := w.credentials
		if err := w.slice117Folder(filepath.Join(w.doctor.host, "pi-home", ".pi", "agent")); err != nil {
			return err
		}
		p := w.slice117()
		c.paths["pi"] = p.login
		c.markers = append(c.markers, p.keys[0])
		var err error
		p.before, err = p.snapshot()
		return err
	})
	sc.Step(`^the synthetic pi login is rewritten in place after the approval$`, func() error {
		p := w.slice117()
		if err := w.slice117Login(); err != nil {
			return err
		}
		w.credentials.markers = append(w.credentials.markers, p.keys[len(p.keys)-1])
		var err error
		p.before, err = p.snapshot()
		return err
	})
	sc.Step(`^after the approval the pi login source is "([^"]*)"$`, func(state string) error {
		p := w.slice117()
		switch state {
		case "removed":
			return os.Remove(p.login)
		case "replaced by a link to another file":
			if err := os.Remove(p.login); err != nil {
				return err
			}
			return os.Symlink(w.credentials.paths["claude-b"], p.login)
		}
		return fmt.Errorf("unknown source state %q", state)
	})
	sc.Step(`^the generated configuration bound the synthetic pi login file read-write at "([^"]*)"$`, func(target string) error {
		over, _, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		binds, err := slice117Binds(over)
		if err != nil {
			return err
		}
		want := slice117Mount{source: w.slice117().login, target: target}
		n := 0
		for _, b := range binds {
			if b == want {
				n++
			}
		}
		if n != 1 {
			return fmt.Errorf("%d read-write binds of %s at %s, want one: %v", n, want.source, target, binds)
		}
		return nil
	})
	sc.Step(`^the only host paths it bound were the checkout, the run's environment file and that file$`, func() error {
		over, _, call, err := w.slice98Override()
		if err != nil {
			return err
		}
		binds, err := slice117Binds(over)
		if err != nil {
			return err
		}
		var got []string
		for _, b := range binds {
			got = append(got, b.source)
		}
		want := []string{w.doctor.checkout, filepath.Join(filepath.Dir(call.OverridePath), "environment"), w.slice117().login}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			return fmt.Errorf("the bound host paths are %q, want %q", got, want)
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
			return fmt.Errorf("remoteEnv %s is %v, want %q", name, env[name], home+suffix)
		}
		return nil
	})
	sc.Step(`^no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login$`, func() error {
		markers := w.credentials.markers
		calls, err := w.slice98Calls()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called (%v)", err)
		}
		hashes := map[string]bool{}
		for _, path := range w.credentials.paths {
			if data, err := os.ReadFile(path); err == nil {
				hashes[fmt.Sprintf("%x", sha256.Sum256(data))] = true
			}
		}
		for _, marker := range markers {
			hashes[fmt.Sprintf("%x", sha256.Sum256([]byte(marker)))] = true
		}
		for _, c := range calls {
			seen := []string{strings.Join(c.Argv, "\x00"), c.Dir, c.Override}
			for _, content := range c.RunDir {
				seen = append(seen, content)
			}
			for _, content := range c.ConfigText {
				seen = append(seen, content)
			}
			if slice100Holds(strings.Join(seen, "\x00"), markers...) != "" {
				return fmt.Errorf("the %s call's arguments or files held a login", c.Verb)
			}
			for name, hash := range c.EnvSHA {
				if hashes[hash] {
					return fmt.Errorf("the %s call's variable %s held a login", c.Verb, name)
				}
			}
		}
		if slice100Holds(w.stdout+"\n"+w.stderr, markers...) != "" {
			return fmt.Errorf("the run's output held a login")
		}
		for _, root := range []string{w.slice98StateRoot(), w.doctor.checkout} {
			if err := slice100Scan(root, markers...); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the synthetic pi agent folder holds the same files with the same bytes, modes and inodes as before the run$`, func() error {
		return w.slice117().unchanged()
	})
	sc.Step(`^the approve output has the credentials line of the "([^"]*)" grant with its source and the target "([^"]*)"$`, func(kind, target string) error {
		for _, g := range w.credentialApproval.grants {
			if g.Kind == kind {
				want := "credentials: " + kind + " source=" + credentialApprovalEscape(string(approvalJSON(g.Source))) + " target=" + string(approvalJSON(target))
				if !slice98Lines(strings.ReplaceAll(w.slice100().approved, "\r", ""))[want] {
					return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
				}
				return nil
			}
		}
		return fmt.Errorf("the request has no %s grant", kind)
	})
	sc.Step(`^the checkout's devcontainer\.json lists the features "([^"]*)"$`, func(listed string) error {
		if listed == "" {
			delete(w.doctor.manifest, "features")
		} else {
			w.doctor.manifest["features"] = map[string]any{listed: map[string]any{}}
			w.dc().merged["features"] = w.doctor.manifest["features"]
			w.dc().sets = []devcontainerSet{{id: listed, kind: "oci", digest: "sha256:" + strings.Repeat("e", 64)}}
		}
		if err := w.devcontainerWrite(); err != nil {
			return err
		}
		return w.approvalManifest()
	})
	sc.Step(`^the read-configuration call and the "up" call were each (given|not given) the product's install of pi "([^"]*)" with that package's integrity$`, func(given, version string) error {
		calls, err := w.slice98Calls()
		if err != nil {
			return err
		}
		reads, ups := 0, 0
		for _, c := range calls {
			switch c.Verb {
			case "read-configuration":
				reads++
			case "up":
				ups++
			default:
				continue
			}
			text := slice117Install(c)
			// Before approval the read may not yet hold a digest, but it names the same install.
			has := strings.Contains(text, slice117Package) && strings.Contains(text, version) && strings.Contains(text, slice117Integrity)
			if given == "given" && !has {
				return fmt.Errorf("the %s call was not given pi %s with its integrity: %q", c.Verb, version, c.Argv)
			}
			if given == "not given" && strings.Contains(text, "pi-coding-agent") {
				return fmt.Errorf("the %s call was given a pi install: %q", c.Verb, c.Argv)
			}
		}
		if reads == 0 || ups == 0 {
			return fmt.Errorf("%d read-configuration and %d up calls, want both", reads, ups)
		}
		return nil
	})
	sc.Step(`^the approve output does not have the whole line "([^"]*)"$`, func(line string) error {
		if w.slice100().approved == "" {
			return fmt.Errorf("the approval's output was not kept")
		}
		if slice98Lines(strings.ReplaceAll(w.slice100().approved, "\r", ""))[line] {
			return fmt.Errorf("the approve output has the line %q", line)
		}
		return nil
	})
	sc.Step(`^the checkout holds no file of the install$`, func() error {
		return filepath.WalkDir(w.doctor.checkout, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() || entry.Name() == "devcontainer.json" {
				return err
			}
			data, err := os.ReadFile(path)
			if err == nil && bytes.Contains(data, []byte("pi-coding-agent")) {
				return fmt.Errorf("%s holds the install", path)
			}
			return err
		})
	})
	sc.Step(`^the command printed exactly "([^"]*)"$`, func(want string) error {
		if err := w.exitsWith(0); err != nil {
			return err
		}
		if got := strings.TrimSpace(strings.ReplaceAll(w.stdout, "\r", "")); got != want {
			return fmt.Errorf("the command printed %q, want %q\n%s", got, want, w.report())
		}
		return nil
	})
}
