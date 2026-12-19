package features

// The steps that the codex-login rows (slice-109) and the agy-login rows (slice-118) share. A
// scenario holds one of the two synthetic logins, the one its Given wrote.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/cucumber/godog"
)

// loginSecrets are the scenario's synthetic login file and what of it must appear nowhere.
func (w *world) loginSecrets() (data []byte, secrets []string, err error) {
	if w.slice118World == nil {
		return w.slice109().login.data, w.slice109().login.secrets, nil
	}
	data, err = os.ReadFile(filepath.Join(w.slice118Data(), slice118LoginFile))
	if os.IsNotExist(err) {
		err = nil // a row removed it after the approval
	}
	return data, w.slice118Needles(), err
}

func (w *world) loginKept(what, text string) error {
	_, secrets, err := w.loginSecrets()
	if err == nil && slice100Holds(text, secrets...) != "" {
		err = fmt.Errorf("%s holds a byte sequence of the synthetic login", what)
	}
	return err
}

// loginPrinted is whether the command printed the whole line.
func (w *world) loginPrinted(line string) error {
	if !slice98Lines(w.stdout)[line] {
		return fmt.Errorf("the command did not print the line %q\n%s\napproval:\n%s", line, w.report(), w.slice100().approved)
	}
	return nil
}

// loginSteps registers the steps of both harness logins.
func (w *world) loginSteps(sc *godog.ScenarioContext) {
	w.slice109Steps(sc)
	w.slice118Steps(sc)
	w.sharedLoginSteps(sc)
}

func (w *world) sharedLoginSteps(sc *godog.ScenarioContext) {
	var bound string // the directory the configuration was seen to bind

	sc.Step(`^itos-container is asked to approve at a terminal and is answered yes$`, w.slice109Ask)
	sc.Step(`^the approve output has the whole line '(.*)'$`, func(want string) error {
		want = strings.ReplaceAll(want, "<account home>", w.doctor.env["SLICE_21_ACCOUNT_HOME"])
		if !slice109HasLine(w.slice100().approved, want) {
			return fmt.Errorf("the approve output has no line equal to %q\n%s", want, w.slice100().approved)
		}
		return nil
	})

	var inspections []slice109Result
	sc.Step(`^file-only doctor inspects that policy, then the same policy with a source on its ([a-z-]+) entry$`, func(kind string) error {
		if w.policy == nil {
			if err := w.isolatePolicy(); err != nil {
				return err
			}
		}
		path := filepath.Join(w.dir, "itos-container.yaml")
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		entry := "kind: " + kind
		sourced := strings.Replace(string(data), entry, entry+", source: /synthetic-sources/login", 1)
		if sourced == string(data) {
			return fmt.Errorf("the policy has no %s entry to give a source", kind)
		}
		for _, policy := range []string{string(data), sourced} {
			if err := os.WriteFile(path, []byte(policy), 0o600); err != nil {
				return err
			}
			if err := w.runWith(w.env(), "doctor --policy-only --json"); err != nil {
				return err
			}
			inspections = append(inspections, slice109Result{w.stdout, w.stderr, w.exit})
		}
		return nil
	})
	inspected := func(i, exit int) (map[string]any, error) {
		if len(inspections) != 2 {
			return nil, fmt.Errorf("the policy was inspected %d times, want 2", len(inspections))
		}
		var report map[string]any
		if err := json.Unmarshal([]byte(inspections[i].stdout), &report); err != nil {
			return nil, fmt.Errorf("standard output is not one JSON object: %v: %q", err, inspections[i].stdout)
		}
		w.stdout, w.stderr, w.exit = inspections[i].stdout, inspections[i].stderr, inspections[i].exit
		return report, w.exitsWith(exit)
	}
	sc.Step(`^the first reports the ([a-z-]+) entry with source "([^"]*)" and exit (\d+)$`, func(kind, source string, exit int) error {
		report, err := inspected(0, exit)
		if err != nil {
			return err
		}
		want := []any{map[string]any{"kind": kind, "source": source}}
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

	sc.Step(`^the generated configuration bound the account home's "([^"]*)" read-write at "([^"]*)"$`, func(dir, target string) error {
		mounts, _, err := w.slice109Mounts()
		if err != nil {
			return fmt.Errorf("%w\n%s", err, w.report())
		}
		source := filepath.Join(w.doctor.env["SLICE_21_ACCOUNT_HOME"], dir)
		for _, m := range mounts {
			if m.source == source && m.target == target && !m.readOnly {
				bound = source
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
			bound: true,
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

	sc.Step(`^no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login$`, func() error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		login, secrets, err := w.loginSecrets()
		if err != nil {
			return err
		}
		values := map[string]bool{slice100SHA(string(login)): true}
		for _, secret := range secrets {
			values[slice100SHA(secret)] = true
		}
		all, err := w.slice98Calls()
		if err != nil {
			return err
		}
		for _, c := range all {
			// The fake records only each variable's hash.
			for name, sum := range c.EnvSHA {
				if values[sum] {
					return fmt.Errorf("the %s call's %s held the login", c.Verb, name)
				}
			}
			texts := []string{strings.Join(c.Argv, "\x00"), c.Dir, c.Override}
			for _, content := range c.RunDir {
				texts = append(texts, content)
			}
			if err := w.loginKept("the "+c.Verb+" call", strings.Join(texts, "\x00")); err != nil {
				return err
			}
		}
		if err := w.loginKept("the run's or the approval's output", w.stdout+"\n"+w.stderr+"\n"+w.slice100().approved); err != nil {
			return err
		}
		for _, root := range []string{w.slice98StateRoot(), w.doctor.checkout} {
			if err := slice100Scan(root, secrets...); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^its error output names "([^"]*)" and no byte of the login$`, func(pointer string) error {
		if !strings.Contains(w.stderr, pointer) {
			return fmt.Errorf("the error output does not name %s\n%s", pointer, w.report())
		}
		return w.loginKept("the run's output", w.stdout+"\n"+w.stderr)
	})

	sc.Step(`^the checkout holds no file of the install$`, func() error {
		return filepath.WalkDir(w.doctor.checkout, func(path string, entry os.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if entry.Name() == "devcontainer-feature.json" || entry.Name() == "install.sh" || strings.Contains(string(data), slice109SHA) || strings.Contains(string(data), slice118ArchiveSHA) {
				return fmt.Errorf("the checkout holds %s", path)
			}
			return nil
		})
	})

	sc.Step(`^the command printed the line "([^"]*)"$`, w.loginPrinted)
	sc.Step(`^the stand-in endpoint received the synthetic login's access token$`, func() error {
		if w.slice118World == nil {
			return w.loginPrinted("standin-auth:" + slice100SHA("Bearer "+w.slice109().login.access))
		}
		return w.loginPrinted("token:" + slice100SHA(w.slice118().access))
	})
}
