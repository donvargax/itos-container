package features

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

// slice98Steps are the local rows' steps (run.feature, ID-RUN-21 to 29). The real-CLI rows'
// are in slice98_engine_test.go.
func (w *world) slice98Steps(sc *godog.ScenarioContext) {
	w.slice98Steps2(sc)
	sc.Step(`^a local Engine API fixture that lists and removes containers by label$`, func() error { return w.slice98Fixture(false, false) })
	sc.Step(`^a local Engine API fixture that lists and removes containers by label and holds an unrelated one$`, func() error { return w.slice98Fixture(true, false) })
	sc.Step(`^a local Engine API fixture that lists containers by label and fails to remove them$`, func() error { return w.slice98Fixture(false, true) })
	sc.Step(`^the checkout's devcontainer\.json also sets "(.*)"$`, w.slice98ProjectKeys)

	sc.Step(`^the devcontainer CLI's command exec writes "([^"]*)" to standard output, "([^"]*)" to standard error and exits with (\d+)$`, func(out, err string, code int) error {
		return w.slice98Verb("exec", map[string]any{"stdout": out, "stderr": err, "code": code})
	})
	sc.Step(`^the devcontainer CLI's command exec exits with (\d+)$`, func(code int) error {
		return w.slice98Verb("exec", map[string]any{"code": code})
	})
	sc.Step(`^the devcontainer CLI succeeds$`, func() error { return nil })
	sc.Step(`^the devcontainer CLI fails its "up" with code (\d+) and says "([^"]*)"$`, func(code int, text string) error {
		return w.slice98Verb("up", map[string]any{"code": code, "stderr": text})
	})
	sc.Step(`^the devcontainer CLI fails its check "exec" with code (\d+)$`, func(code int) error {
		return w.slice98Verb("check", map[string]any{"code": code})
	})

	sc.Step(`^itos-container runs with "([^"]*)" (and the command is signalled|and nothing else)$`, func(args, how string) error {
		if how == "and nothing else" {
			w.lastArgs = args
			return w.runWith(w.env(), args)
		}
		w.lastArgs = args
		return w.slice98Signalled(args)
	})
	sc.Step(`^itos-container runs with "([^"]*)" twice in a row$`, func(args string) error {
		for i := 0; i < 2; i++ {
			if err := w.runWith(w.env(), args); err != nil {
				return err
			}
		}
		return nil
	})

	sc.Step(`^the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "([^"]*)" after "--", each with the project's file as --config and the generated file as --override-config$`, w.slice98Calls3)
	sc.Step(`^every call after the read named the same run label "itos-container\.run=<32 lowercase hex digits>"$`, w.slice98SameLabel)
	sc.Step(`^every call after the read had standard input from /dev/null and the environment names "([^"]*)"$`, w.slice98Environment)
	sc.Step(`^the checkout is unchanged$`, w.slice98Unchanged)
	sc.Step(`^its standard output is exactly "([^"]*)"$`, func(text string) error {
		if w.stdout != text {
			return fmt.Errorf("standard output is %q, not %q\n%s", w.stdout, text, w.report())
		}
		return nil
	})

	sc.Step(`^the generated configuration the devcontainer CLI was given held every project key unchanged, and in "runArgs" and "mounts" the project's entries first$`, w.slice98ProjectKept)
	sc.Step(`^every call after the read was given the approved user and group as containerUser and remoteUser$`, w.slice98ApprovedIdentity)
	sc.Step(`^every call after the read was given updateRemoteUserUID false in its generated configuration$`, w.slice98NoUserImage)
	sc.Step(`^every call after the read was given workspaceMount "([^"]*)" and workspaceFolder "([^"]*)"$`, w.slice98WorkspaceLayout)
	sc.Step(`^every call after the read was given remoteEnv HOME equal to the tmpfs home in its runArgs$`, w.slice98HomeEnv)
	sc.Step(`^the devcontainer CLI's command call put "--" right before "([^"]*)"$`, w.slice98Separator)
	sc.Step(`^every call after the read mounted "/tmp" and the home as tmpfs with "([^"]*)"$`, w.slice98TmpfsOptions)
	sc.Step(`^its runArgs ended with exactly "([^"]*)"$`, w.slice98RunArgs)
	sc.Step(`^its mounts ended with a bind of the run's empty environment file at "([^"]*)"$`, w.slice98Mounts)
	sc.Step(`^the generated configuration and that file were outside the checkout, in a private directory of the control state, and are gone after the run$`, w.slice98Placed)
	sc.Step(`^the generated configuration held no key beyond the project's, the approved user keys, "updateRemoteUserUID", the workspace keys, "remoteEnv", "runArgs" and "mounts"$`, w.slice98NoOtherKey)

	sc.Step(`^the engine removed every container labeled with the run's label and no other$`, func() error { return w.slice98Removed(false) })
	sc.Step(`^the engine listed containers by exactly the run's label and force-removed each one it listed$`, func() error { return w.slice98Removed(true) })
	sc.Step(`^the unrelated container was never removed$`, func() error {
		for _, r := range w.doctor.engine.requests() {
			if r.Method == "DELETE" && strings.HasSuffix(r.Path, slice98UnrelatedID) {
				return fmt.Errorf("the run removed the container with another label")
			}
		}
		return nil
	})
	sc.Step(`^the generated configuration and the run's directory are gone$`, func() error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		for _, c := range calls {
			if c.OverridePath == "" {
				continue
			}
			for _, path := range []string{c.OverridePath, filepath.Dir(c.OverridePath)} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					return fmt.Errorf("%s still exists after the run", path)
				}
			}
			return nil
		}
		return fmt.Errorf("the devcontainer CLI was never given a generated configuration")
	})
	sc.Step(`^its error output says "([^"]*)" and "([^"]*)" and the command was never run$`, func(rule, text string) error {
		if err := w.errorSays(rule, text); err != nil {
			return err
		}
		return w.slice98CommandNeverRun(0)
	})
	sc.Step(`^its error output says "([^"]*)" and the command was never run$`, func(rule string) error {
		if err := w.errorSays(rule); err != nil {
			return err
		}
		return w.slice98CommandNeverRun(1)
	})
	sc.Step(`^its error output says "([^"]*)" and the run's label$`, func(rule string) error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called: %v", err)
		}
		return w.errorSays(rule, calls[0].label())
	})
	sc.Step(`^the call list ended with the command's "exec"$`, func() error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 || calls[len(calls)-1].Verb != "exec" || len(calls) != 3 {
			return fmt.Errorf("the calls after the read were %d, the last %q (%v)", len(calls), slice98Last(calls), err)
		}
		return nil
	})
	sc.Step(`^the devcontainer CLI was never called as "up" or "exec"$`, func() error {
		calls, err := w.slice98After()
		if len(calls) != 0 {
			return fmt.Errorf("the devcontainer CLI was called %d times after its read, first as %q (%v)", len(calls), calls[0].Verb, err)
		}
		return err
	})
	sc.Step(`^the engine journal holds no list by label, no container creation and no removal$`, func() error {
		for _, r := range w.doctor.engine.requests() {
			if (r.Method == "GET" && doctorRequestPath(r.Path) == "/containers/json") || (r.Method == "POST" && strings.HasPrefix(doctorRequestPath(r.Path), "/containers/")) || r.Method == "DELETE" {
				return fmt.Errorf("the engine journal holds %s %s?%s", r.Method, r.Path, r.Query)
			}
		}
		return nil
	})
	sc.Step(`^the devcontainer CLI's command exec received exactly the words after the separator, in order, as its command and arguments$`, w.slice98Words)
	sc.Step(`^the two runs' labels are different and each is "itos-container\.run=" and 32 lowercase hex digits$`, func() error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, c := range calls {
			if c.Verb == "up" {
				if !slice98Label.MatchString(c.label()) {
					return fmt.Errorf("label %q is not itos-container.run= and 32 lowercase hex digits", c.label())
				}
				seen[c.label()] = true
			}
		}
		if len(seen) != 2 {
			return fmt.Errorf("the two runs used %d distinct labels: %v", len(seen), seen)
		}
		return nil
	})
}

func slice98Last(calls []slice98Call) string {
	if len(calls) == 0 {
		return ""
	}
	return calls[len(calls)-1].Verb
}

// errorSays is its error output holding every text.
func (w *world) errorSays(texts ...string) error {
	for _, text := range texts {
		if !strings.Contains(w.stderr, text) {
			return fmt.Errorf("its error output does not say %q\n%s", text, w.report())
		}
	}
	return nil
}

func (w *world) slice98CommandNeverRun(execs int) error {
	calls, err := w.slice98After()
	if err != nil {
		return err
	}
	n := 0
	for _, c := range calls {
		if c.Verb == "exec" {
			n++
		}
	}
	if n != 0 {
		return fmt.Errorf("the command was run: %d exec calls after the check", n)
	}
	if execs == 0 && slices.ContainsFunc(calls, func(c slice98Call) bool { return c.Verb == "check" }) {
		return fmt.Errorf("the check ran after a failed up")
	}
	return nil
}

// slice98ProjectKeys adds each key of the fragment to the project's devcontainer.json and to what
// the fake CLI merges; a null removes the key. It runs before the approval is seeded, so the
// approval covers them.
func (w *world) slice98ProjectKeys(fragment string) error {
	var keys map[string]any
	// <uid> is the host user's: the approval refuses a user that is not the one running the product.
	fragment = strings.ReplaceAll(fragment, "<uid>", strconv.Itoa(os.Geteuid()))
	if err := json.Unmarshal([]byte("{"+fragment+"}"), &keys); err != nil {
		return fmt.Errorf("the project keys %q: %w", fragment, err)
	}
	d, dc := w.doctor, w.dc()
	for key, value := range keys {
		if value == nil {
			delete(d.manifest, key)
			delete(dc.merged, key)
			continue
		}
		d.manifest[key], dc.merged[key] = value, value
		// The approval validates a nested workspace folder as an existing directory of the checkout.
		if folder, _ := value.(string); key == "workspaceFolder" && strings.HasPrefix(folder, "/workspace/") {
			if err := os.MkdirAll(filepath.Join(d.checkout, strings.TrimPrefix(folder, "/workspace/")), 0o700); err != nil {
				return err
			}
		}
	}
	if err := w.approvalManifest(); err != nil {
		return err
	}
	if err := w.devcontainerWrite(); err != nil {
		return err
	}
	return w.slice98Snapshot()
}

// slice98Base is the options every call after the read carries.
func (w *world) slice98Base(up slice98Call) ([]string, error) {
	root, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return nil, err
	}
	manifest, err := w.devcontainerManifestPath()
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(up.OverridePath) {
		return nil, fmt.Errorf("--override-config is %q, not an absolute path", up.OverridePath)
	}
	return []string{"--workspace-folder", root, "--config", filepath.Join(root, manifest), "--override-config", up.OverridePath, "--id-label", up.label()}, nil
}

func (w *world) slice98Calls3(command string) error {
	calls, err := w.slice98After()
	if err != nil {
		return err
	}
	words, err := commandWords(command)
	if err != nil {
		return err
	}
	if len(calls) != 3 {
		return fmt.Errorf("the devcontainer CLI was called %d times after its read, not up, check, command", len(calls))
	}
	base, err := w.slice98Base(calls[0])
	if err != nil {
		return err
	}
	want := [][]string{append([]string{"up"}, base...), append(append([]string{"exec"}, base...), "true"), append(append(append([]string{"exec"}, base...), "--"), words...)}
	for i, c := range calls {
		if !slices.Equal(c.Argv, want[i]) || c.Dir != "/" {
			return fmt.Errorf("call %d was %q in %q, want %q in /", i+1, c.Argv, c.Dir, want[i])
		}
	}
	return nil
}

func (w *world) slice98SameLabel() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
	}
	for _, c := range calls {
		if !slice98Label.MatchString(c.label()) || c.label() != calls[0].label() {
			return fmt.Errorf("call %q named the label %q, not %q of itos-container.run= and 32 lowercase hex digits", c.Argv, c.label(), calls[0].label())
		}
	}
	return nil
}

func (w *world) slice98Environment(names string) error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
	}
	for _, c := range calls {
		if !c.StdinNull {
			return fmt.Errorf("the %s call's standard input was not /dev/null", c.Verb)
		}
		if got := strings.Join(c.Names, " "); got != names || c.DockerHost != w.doctor.env["DOCKER_HOST"] {
			return fmt.Errorf("the %s call saw the environment names %q and DOCKER_HOST %q, want %q and %q", c.Verb, got, c.DockerHost, names, w.doctor.env["DOCKER_HOST"])
		}
	}
	return nil
}

// slice98Override is the generated configuration the up call was given, and the project's file.
func (w *world) slice98Override() (map[string]any, map[string]any, slice98Call, error) {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 || calls[0].Verb != "up" {
		return nil, nil, slice98Call{}, fmt.Errorf("the devcontainer CLI was never called as up (%v)", err)
	}
	var over, project map[string]any
	if err := json.Unmarshal([]byte(calls[0].Override), &over); err != nil {
		return nil, nil, calls[0], fmt.Errorf("the generated configuration %q is not a JSON object: %w", calls[0].Override, err)
	}
	data, _ := json.Marshal(w.doctor.manifest)
	_ = json.Unmarshal(data, &project)
	return over, project, calls[0], nil
}

func slice98List(value any) []any {
	list, _ := value.([]any)
	return list
}

func (w *world) slice98ProjectKept() error {
	over, project, _, err := w.slice98Override()
	if err != nil {
		return err
	}
	for key, want := range project {
		if key == "containerUser" || key == "remoteUser" || key == "updateRemoteUserUID" {
			continue // the approved identity replaces them; ID-RUN-21 reads it
		}
		if key == "runArgs" || key == "mounts" {
			head := slice98List(over[key])
			if n := len(slice98List(want)); len(head) < n || !reflect.DeepEqual(head[:n], slice98List(want)) {
				return fmt.Errorf("%s does not begin with the project's %v: %v", key, want, over[key])
			}
			continue
		}
		if !reflect.DeepEqual(over[key], want) {
			return fmt.Errorf("the generated configuration has %s = %v, the project's is %v", key, over[key], want)
		}
	}
	return nil
}

func (w *world) slice98RunArgs(layer string) error {
	over, project, _, err := w.slice98Override()
	if err != nil {
		return err
	}
	want := slice98List(project["runArgs"])
	for _, arg := range strings.Fields(layer) {
		want = append(want, arg)
	}
	if !reflect.DeepEqual(slice98List(over["runArgs"]), want) {
		return fmt.Errorf("runArgs is %v, want %v", over["runArgs"], want)
	}
	return nil
}

func (w *world) slice98Mounts(target string) error {
	over, project, call, err := w.slice98Override()
	if err != nil {
		return err
	}
	mounts := slice98List(over["mounts"])
	if len(mounts) != len(slice98List(project["mounts"]))+1 {
		return fmt.Errorf("mounts is %v, want the project's and one more", over["mounts"])
	}
	source := filepath.Join(filepath.Dir(call.OverridePath), "environment")
	fields := map[string]string{}
	switch last := mounts[len(mounts)-1].(type) {
	case string:
		for _, part := range strings.Split(last, ",") {
			key, value, _ := strings.Cut(part, "=")
			fields[key] = value
		}
	case map[string]any:
		for key, value := range last {
			fields[key], _ = value.(string)
		}
	}
	if fields["type"] != "bind" || fields["source"] != source || fields["target"] != target {
		return fmt.Errorf("the last mount %v is not a bind of %s at %s", mounts[len(mounts)-1], source, target)
	}
	if !call.EnvExists || call.EnvSize != 0 || call.EnvMode != 0o666 {
		return fmt.Errorf("while up ran the environment file existed %v, held %d bytes, with mode %o; want an empty file of mode 666", call.EnvExists, call.EnvSize, call.EnvMode)
	}
	return nil
}

func (w *world) slice98Placed() error {
	_, _, call, err := w.slice98Override()
	if err != nil {
		return err
	}
	checkout, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return err
	}
	path := call.OverridePath
	if slice98Under(path, checkout) || slice98Under(path, w.doctor.checkout) {
		return fmt.Errorf("the generated configuration %s is inside the checkout", path)
	}
	if !slice98Under(path, w.slice98StateRoot()) {
		return fmt.Errorf("the generated configuration %s is not in the control state %s", path, w.slice98StateRoot())
	}
	if call.DirMode != 0o700 || call.OverrideMode != 0o600 {
		return fmt.Errorf("its directory had mode %o and it mode %o, want 700 and 600", call.DirMode, call.OverrideMode)
	}
	for _, gone := range []string{path, filepath.Join(filepath.Dir(path), "environment"), filepath.Dir(path)} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			return fmt.Errorf("%s still exists after the run", gone)
		}
	}
	return nil
}

func (w *world) slice98NoOtherKey() error {
	over, project, _, err := w.slice98Override()
	if err != nil {
		return err
	}
	for key := range over {
		if _, ok := project[key]; !ok && key != "runArgs" && key != "mounts" && key != "containerUser" && key != "remoteUser" && key != "updateRemoteUserUID" && key != "workspaceMount" && key != "workspaceFolder" && key != "remoteEnv" {
			return fmt.Errorf("the generated configuration added the key %s", key)
		}
	}
	return nil
}

// slice98Removed reads the engine's journal: the removals are exactly the containers the fake's
// ups labeled, each forced; with listed, also that each list named exactly the run's label.
func (w *world) slice98Removed(listed bool) error {
	calls, err := w.slice98After()
	if err != nil {
		return err
	}
	want := map[string]bool{}
	var label string
	for _, c := range calls {
		if c.Verb == "up" {
			want[slice98ID(c.label())] = true
			label = c.label()
		}
	}
	if len(want) == 0 {
		return fmt.Errorf("the devcontainer CLI was never called as up")
	}
	got, lists := map[string]bool{}, 0
	for _, r := range w.doctor.engine.requests() {
		path := doctorRequestPath(r.Path)
		if r.Method == "GET" && path == "/containers/json" {
			lists++
			values, _ := url.ParseQuery(r.Query)
			filters := slice98Filters(values.Get("filters"))
			if listed && !slices.Equal(filters, []string{label}) {
				return fmt.Errorf("a list used the filters %v, not exactly the label %q", filters, label)
			}
		}
		if r.Method == "DELETE" && strings.HasPrefix(path, "/containers/") {
			values, _ := url.ParseQuery(r.Query)
			if force := values.Get("force"); listed && force != "1" && force != "true" {
				return fmt.Errorf("a removal was not forced: %s?%s", r.Path, r.Query)
			}
			got[strings.TrimPrefix(path, "/containers/")] = true
		}
	}
	if lists == 0 {
		return fmt.Errorf("the engine was never asked to list containers by label")
	}
	if !reflect.DeepEqual(got, want) {
		return fmt.Errorf("the engine removed %v, want exactly %v", got, want)
	}
	return nil
}

func (w *world) slice98Words() error {
	calls, err := w.slice98After()
	if err != nil {
		return err
	}
	fields, err := commandWords(w.lastArgs)
	if err != nil {
		return err
	}
	i := slices.Index(fields, "--")
	if i < 0 || len(calls) != 3 {
		return fmt.Errorf("the run %q made %d calls after its read", w.lastArgs, len(calls))
	}
	argv := calls[2].Argv
	at := slices.Index(argv, "--id-label")
	if at < 0 || at+2 > len(argv) {
		return fmt.Errorf("the command call %q has no --id-label", argv)
	}
	// "--" ends the CLI's own options; the words after it are the command's, exactly as given.
	if got, want := argv[at+2:], append([]string{"--"}, fields[i+1:]...); !slices.Equal(got, want) {
		return fmt.Errorf("the command exec received %q, want %q", got, want)
	}
	return nil
}

// slice98ApprovedIdentity reads the generated configuration each call after the read was given: the
// container and the command run as the approved UID and GID, not as a bare number docker would
// give group 0.
func (w *world) slice98ApprovedIdentity() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	want := w.approval.uid + ":" + w.approval.gid
	for _, c := range calls {
		var over map[string]any
		if err := json.Unmarshal([]byte(c.Override), &over); err != nil {
			return fmt.Errorf("the %s call's generated configuration %q is not a JSON object: %w", c.Verb, c.Override, err)
		}
		if over["containerUser"] != want || over["remoteUser"] != want {
			return fmt.Errorf("the %s call ran with containerUser %v and remoteUser %v, want %q", c.Verb, over["containerUser"], over["remoteUser"], want)
		}
	}
	return nil
}

// slice98NoUserImage reads the generated configuration each call after the read was given: the CLI
// is told not to build a user image of its own.
func (w *world) slice98NoUserImage() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		var over map[string]any
		if err := json.Unmarshal([]byte(c.Override), &over); err != nil {
			return fmt.Errorf("the %s call's generated configuration %q is not a JSON object: %w", c.Verb, c.Override, err)
		}
		if update, ok := over["updateRemoteUserUID"].(bool); !ok || update {
			return fmt.Errorf("the %s call's generated configuration has updateRemoteUserUID %v, want false", c.Verb, over["updateRemoteUserUID"])
		}
	}
	return nil
}

// slice98Overrides is the generated configuration of every call after the read.
func (w *world) slice98Overrides() ([]map[string]any, error) {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return nil, fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	var out []map[string]any
	for _, c := range calls {
		var over map[string]any
		if err := json.Unmarshal([]byte(c.Override), &over); err != nil {
			return nil, fmt.Errorf("the %s call's generated configuration %q is not a JSON object: %w", c.Verb, c.Override, err)
		}
		out = append(out, over)
	}
	return out, nil
}

// slice98WorkspaceLayout reads the layout the approval validated: the checkout bound at /workspace and
// the working directory the approval records.
func (w *world) slice98WorkspaceLayout(mount, folder string) error {
	checkout, _ := object(w.approval.settings["checkout"])["root"].(string)
	mount = strings.ReplaceAll(mount, "<the approved checkout>", checkout)
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		if over["workspaceMount"] != mount || over["workspaceFolder"] != folder {
			return fmt.Errorf("call %d had workspaceMount %v and workspaceFolder %v, want %q and %q", i+1, over["workspaceMount"], over["workspaceFolder"], mount, folder)
		}
	}
	return nil
}

// slice98HomeEnv reads the home the run mounts as a tmpfs (the one that is neither /tmp nor
// /var/devcontainer) and that the command's HOME names it.
func (w *world) slice98HomeEnv() error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		home := ""
		for _, arg := range slice98List(over["runArgs"]) {
			text, _ := arg.(string)
			if mount, ok := strings.CutPrefix(text, "--tmpfs="); ok && !strings.HasPrefix(mount, "/tmp") && !strings.HasPrefix(mount, "/var/devcontainer") {
				home, _, _ = strings.Cut(mount, ":")
			}
		}
		env, _ := over["remoteEnv"].(map[string]any)
		if home == "" || env["HOME"] != home {
			return fmt.Errorf("call %d had remoteEnv %v with the tmpfs home %q", i+1, over["remoteEnv"], home)
		}
	}
	return nil
}

// slice98Separator reads the command call: "--" ends the CLI's options, so it comes right before the
// command's words, which follow exactly as given.
func (w *world) slice98Separator(command string) error {
	calls, err := w.slice98After()
	if err != nil || len(calls) != 3 {
		return fmt.Errorf("the devcontainer CLI made %d calls after the read (%v), want up, check and the command", len(calls), err)
	}
	words, err := commandWords(command)
	if err != nil {
		return err
	}
	argv := calls[2].Argv
	n := len(words)
	if calls[2].Verb != "exec" || len(argv) < n+1 || argv[len(argv)-n-1] != "--" || !slices.Equal(argv[len(argv)-n:], words) {
		return fmt.Errorf("the command call was %q, want %q after a %q", argv, words, "--")
	}
	return nil
}

// slice98TmpfsOptions reads the tmpfs mounts of /tmp and of the home in each call's generated runArgs.
func (w *world) slice98TmpfsOptions(options string) error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		got := map[string]string{}
		for _, arg := range slice98List(over["runArgs"]) {
			text, _ := arg.(string)
			if mount, ok := strings.CutPrefix(text, "--tmpfs="); ok {
				path, opts, _ := strings.Cut(mount, ":")
				got[path] = opts
			}
		}
		home := ""
		for path := range got {
			if path != "/tmp" && path != "/var/devcontainer" {
				home = path
			}
		}
		if home == "" || got["/tmp"] != options || got[home] != options {
			return fmt.Errorf("call %d mounted /tmp with %q and the home %q with %q, want %q", i+1, got["/tmp"], home, got[home], options)
		}
	}
	return nil
}
