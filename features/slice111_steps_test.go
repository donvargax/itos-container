package features

// slice-111's local steps: the approval accepts every devcontainer.json key and the run builds its
// generated configuration from the whole approved one (approval.feature, run.feature). The real-CLI
// rows' steps are in slice111_engine_test.go.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) slice111Steps(sc *godog.ScenarioContext) {
	w.slice111EngineSteps(sc)
	sc.Step(`^the terminal review's effective settings hold "(.*)" under "(\w+)" and "(\w+)"$`, w.slice111Shown)
	sc.Step(`^the approved record's manifest configuration holds every key the file holds$`, w.slice111RecordHoldsFile)
	sc.Step(`^the approved record's manifest containerUser and remoteUser are the effective UID$`, w.slice111RecordUsers)
	sc.Step(`^its JSON output does not report "manifest\.unsupported" or "manifest\.identity"$`, func() error {
		for _, rule := range []string{"manifest.unsupported", "manifest.identity"} {
			if strings.Contains(w.stdout, rule) || strings.Contains(w.stderr, rule) {
				return fmt.Errorf("the product reported %s\n%s", rule, w.report())
			}
		}
		return nil
	})
	sc.Step(`^the checkout's devcontainer\.json is changed to also set "(.*)"$`, w.slice111ChangeFile)
	sc.Step(`^the cached image's devcontainer\.metadata label is (.*)$`, w.slice111Label)
	sc.Step(`^the (checkout's devcontainer\.json|cached image's label) sets "initializeCommand" to (.+)$`, w.slice111HostCommand)
	sc.Step(`^the review printed the whole line "(.*)" before "(.*)"$`, w.slice111ReviewLine)
	sc.Step(`^the review before its question does not say ((?:"[^"]*"(?:, | or )?)+)$`, w.slice111ReviewSilent)

	sc.Step(`^the generated configuration the devcontainer CLI was given held "([^"]*)" exactly as the approved configuration holds it$`, func(keys string) error {
		return w.slice111Held(strings.Fields(keys))
	})
	sc.Step(`^every call after the read was given a generated configuration holding ((?:"[^"]*"(?:, | and )?)+) as approved$`, func(list string) error {
		var keys []string
		for _, m := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(list, -1) {
			keys = append(keys, m[1])
		}
		return w.slice111Held(keys)
	})
	sc.Step(`^in "runArgs" and "mounts" the project's entries came first and the product's layer last$`, w.slice111LayerLast)
	sc.Step(`^its runArgs ended with the product's layer after every project entry$`, w.slice111LayerLast)
	sc.Step(`^the checkout's devcontainer\.json is replaced, once the CLI has read it, by one with the image alone$`, func() error {
		w.dc().rewriteAfterRead = fmt.Sprintf(`{"image": %q}`, w.doctor.manifest["image"])
		return w.devcontainerWrite()
	})
	sc.Step(`^every call after the read was given the approved user and group as containerUser and remoteUser and updateRemoteUserUID false$`, func() error {
		if err := w.slice98ApprovedIdentity(); err != nil {
			return err
		}
		return w.slice98NoUserImage()
	})
	sc.Step(`^every call after the read mounted the home as tmpfs at exactly "([^"]*)" and gave remoteEnv HOME exactly "([^"]*)"$`, w.slice111Home)
	sc.Step(`^the generated runArgs held no tmpfs argument other than "/tmp", "/var/devcontainer" and that home$`, w.slice111OnlyTmpfs)

	sc.Step(`^every call after the read was given the approved copy's directory in the control state as --workspace-folder and a "devcontainer\.json" in a folder named "\.devcontainer" under it as --config$`, w.slice111PrivateCopy)
	sc.Step(`^every call after the read was given the approved copy's directory in the control state as --workspace-folder and the file "([^"]*)" under it as --config$`, w.slice111CopyAt)
	sc.Step(`^the approval keeps each local feature link as a link$`, func() error { w.dc().links = true; return nil })
	sc.Step(`^doctor reports one file-path feature "([^"]*)" whose digest keeps each link as a link$`, w.slice111LinkDigest)
	sc.Step(`^that folder held "([^"]*)" in "([^"]*)" as a link to the file outside the checkout, not as its bytes$`, w.slice111CopyLink)
	sc.Step(`^the approval manifest is moved to "([^"]*)"$`, w.slice111MoveManifest)
	sc.Step(`^that folder held the approved lock file as "([^"]*)", with the content the approval holds$`, w.slice111LockHeld)
	sc.Step(`^the two runs gave the CLI the same --workspace-folder, in the control state under "features" and named by 64 lowercase hex digits$`, w.slice111SameCopy)
	sc.Step(`^that folder still holds the approved "([^"]*)" folder after both runs$`, w.slice111CopyHeld)
	sc.Step(`^that folder held the approved "([^"]*)" folder, with the digest the approval holds$`, w.slice111CopyHeld)
	sc.Step(`^the generated configuration held the approved checkout's root where the mount said "\$\{localWorkspaceFolder\}"$`, w.slice111Substituted)
	sc.Step(`^no call after the read named a path in the checkout as --workspace-folder or --config$`, w.slice111NoCheckoutPath)
	sc.Step(`^the checkout's local feature "([^"]*)" has "([^"]*)" replaced by one that adds a host bind mount and "privileged", once the CLI has read the configuration$`, w.slice111SwapFeature)
	sc.Step(`^the run's private directory is gone$`, func() error {
		runs := filepath.Join(w.slice98StateRoot(), "runs")
		entries, err := os.ReadDir(runs)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if len(entries) != 0 {
			return fmt.Errorf("%s still holds %d entries after the run", runs, len(entries))
		}
		return nil
	})
}

// slice111Settings is the oracle's settings member at the path.
func (w *world) slice111Member(path ...string) any {
	var value any = w.approval.settings
	for _, key := range path {
		m, _ := value.(map[string]any)
		value = m[key]
	}
	return value
}

func (w *world) slice111Shown(shown, first, second string) error {
	if err := w.approvalTextSettings(w.stdout); err != nil {
		return err
	}
	text := string(approvalJSON(w.slice111Member(first, second)))
	if !strings.Contains(text, shown) {
		return fmt.Errorf("the settings' %s %s member holds no %s: %s", first, second, shown, text)
	}
	return nil
}

func (w *world) slice111Record() (map[string]any, error) {
	data, err := os.ReadFile(w.approval.record)
	if err != nil {
		return nil, fmt.Errorf("no approval record: %w", err)
	}
	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	settings, _ := record["settings"].(map[string]any)
	manifest, _ := settings["manifest"].(map[string]any)
	return manifest, nil
}

func (w *world) slice111RecordHoldsFile() error {
	manifest, err := w.slice111Record()
	if err != nil {
		return err
	}
	configuration, _ := manifest["configuration"].(map[string]any)
	want := approvalClone(w.doctor.manifest)
	if configuration == nil || !reflect.DeepEqual(configuration, want) {
		return fmt.Errorf("the record's manifest configuration is %v, the file holds %v", configuration, want)
	}
	return nil
}

func (w *world) slice111RecordUsers() error {
	manifest, err := w.slice111Record()
	if err != nil {
		return err
	}
	if manifest["containerUser"] != w.approval.uid || manifest["remoteUser"] != w.approval.uid {
		return fmt.Errorf("the record's users are %v and %v, want %s", manifest["containerUser"], manifest["remoteUser"], w.approval.uid)
	}
	return nil
}

// slice111ChangeFile changes the project's file alone: the fake's merged configuration stays, so
// the only difference the approval can find is the file's own keys.
func (w *world) slice111ChangeFile(fragment string) error {
	var keys map[string]any
	if err := json.Unmarshal([]byte("{"+fragment+"}"), &keys); err != nil {
		return fmt.Errorf("the changed keys %q: %w", fragment, err)
	}
	for key, value := range keys {
		w.doctor.manifest[key] = value
	}
	return w.approvalManifest()
}

// slice111Merge adds an image label's entries to what the fake CLI merges.
func (w *world) slice111Merge(entries []any) error {
	dc := w.dc()
	for _, raw := range entries {
		entry, _ := raw.(map[string]any)
		for key, value := range entry {
			if existing, ok := dc.merged[key].([]any); ok {
				if more, ok := value.([]any); ok {
					dc.merged[key] = append(existing, more...)
					continue
				}
			}
			if _, ok := dc.merged[key]; !ok {
				dc.merged[key] = value
			}
		}
	}
	return w.devcontainerWrite()
}

func (w *world) slice111Label(label string) error {
	w.doctor.engine.config()["Labels"] = map[string]string{"devcontainer.metadata": label}
	w.slice111State().label = label
	var entries []any
	if err := json.Unmarshal([]byte(label), &entries); err != nil {
		return fmt.Errorf("the label %q: %w", label, err)
	}
	return w.slice111Merge(entries)
}

func (w *world) slice111HostCommand(source, command string) error {
	var value any
	if err := json.Unmarshal([]byte(command), &value); err != nil {
		return fmt.Errorf("the command %q: %w", command, err)
	}
	if source == "cached image's label" {
		return w.slice111Label(string(approvalJSON([]any{map[string]any{"initializeCommand": value}})))
	}
	w.doctor.manifest["initializeCommand"], w.dc().merged["initializeCommand"] = value, value
	if err := w.approvalManifest(); err != nil {
		return err
	}
	return w.devcontainerWrite()
}

// slice111ReviewLine is a whole line of the review, and it comes before the question.
func (w *world) slice111ReviewLine(line, question string) error {
	at := strings.Index(w.stdout, question)
	if at < 0 {
		return fmt.Errorf("the review never asked %q\n%s", question, w.report())
	}
	for _, have := range strings.Split(w.stdout[:at], "\n") {
		if strings.TrimRight(have, "\r") == line {
			return nil
		}
	}
	return fmt.Errorf("the review did not print the whole line %q before its question\n%s", line, w.report())
}

// slice111ReviewSilent is the review, up to its question, saying none of the listed words.
func (w *world) slice111ReviewSilent(list string) error {
	at := strings.Index(w.stdout, "Approve these settings? y/N: ")
	if at < 0 {
		return fmt.Errorf("the review never asked its question\n%s", w.report())
	}
	for _, m := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(list, -1) {
		if strings.Contains(w.stdout[:at], m[1]) {
			return fmt.Errorf("the review says %q before its question\n%s", m[1], w.report())
		}
	}
	return nil
}

// slice111State is a scenario's slice-111 state.
type slice111World struct {
	label  string       // the image label a real-engine row commits into its image
	probe  string       // the lines a real-engine row adds to the probe's script
	host   slice111Host // the engine's inspection of the run's container
	images [2]string    // the engine's image list after each of two runs
}

func (w *world) slice111State() *slice111World {
	if w.slice111World == nil {
		w.slice111World = &slice111World{}
	}
	return w.slice111World
}

// slice111Held reads each key of the generated configuration of every call after the read against
// what the approved configuration, the file as the fixture wrote it, holds.
func (w *world) slice111Held(keys []string) error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	project := approvalClone(w.doctor.manifest)
	for i, over := range overrides {
		for _, key := range keys {
			want, ok := project[key]
			if !ok {
				return fmt.Errorf("the approved configuration holds no %s", key)
			}
			if key == "remoteEnv" {
				// The product adds HOME to the project's own entries.
				got, _ := over[key].(map[string]any)
				for name, value := range want.(map[string]any) {
					if !reflect.DeepEqual(got[name], value) {
						return fmt.Errorf("call %d: remoteEnv %s is %v, the approved is %v", i+1, name, got[name], value)
					}
				}
				continue
			}
			if key == "runArgs" || key == "mounts" {
				head := slice98List(over[key])
				if n := len(slice98List(want)); len(head) < n || !reflect.DeepEqual(head[:n], slice98List(want)) {
					return fmt.Errorf("call %d: %s does not begin with the approved %v: %v", i+1, key, want, over[key])
				}
				continue
			}
			if !reflect.DeepEqual(over[key], want) {
				return fmt.Errorf("call %d: the generated configuration has %s = %v, the approved is %v", i+1, key, over[key], want)
			}
		}
	}
	return nil
}

// slice111Compatible is the project's runArgs less the ones the layer sets itself, as an oracle
// of what the generated configuration may carry: --network, --net, --pids-limit, --read-only and a
// --tmpfs at one of the layer's paths, each with its separate value argument.
func slice111Compatible(args []any, over map[string]any) []any {
	home := "/root"
	for _, arg := range slice98List(over["runArgs"]) {
		if text, _ := arg.(string); strings.HasPrefix(text, "--tmpfs=/home/") {
			home, _, _ = strings.Cut(strings.TrimPrefix(text, "--tmpfs="), ":")
		}
	}
	out := []any{}
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		switch name {
		case "--read-only":
			continue
		case "--network", "--net", "--pids-limit":
			if !joined {
				i++
			}
			continue
		case "--tmpfs":
			if !joined && i+1 < len(args) {
				value, _ = args[i+1].(string)
			}
			if path, _, _ := strings.Cut(value, ":"); path == "/tmp" || path == "/var/devcontainer" || path == home {
				if !joined {
					i++
				}
				continue
			}
		}
		out = append(out, args[i])
	}
	return out
}

// slice111LayerLast reads the up call's runArgs and mounts: the project's entries the layer does
// not replace, then the layer, and the project's mounts alone.
func (w *world) slice111LayerLast() error {
	over, project, call, err := w.slice98Override()
	if err != nil {
		return err
	}
	runArgs := slice98List(over["runArgs"])
	own := slice111Compatible(slice98List(project["runArgs"]), over)
	if len(runArgs) != len(own)+9 || !slices.Equal(runArgs[:len(own)], own) {
		return fmt.Errorf("runArgs is %v, want the project's %v and the nine layer arguments", runArgs, own)
	}
	layer := runArgs[len(own):]
	for i, want := range []string{"--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=4096", "--read-only", "--network=none"} {
		if layer[i] != want {
			return fmt.Errorf("layer argument %d is %v, want %s (runArgs %v)", i, layer[i], want, runArgs)
		}
	}
	for _, arg := range layer[5:8] {
		if text, _ := arg.(string); !strings.HasPrefix(text, "--tmpfs=") {
			return fmt.Errorf("layer argument %v is not a tmpfs", arg)
		}
	}
	if last, _ := layer[8].(string); !strings.HasPrefix(last, "--mount=type=bind,") || !strings.HasSuffix(last, ",target=/etc/environment") || !strings.Contains(last, filepath.Dir(call.OverridePath)) {
		return fmt.Errorf("the last runArgs entry %v is not the run's environment file", layer[8])
	}
	if !reflect.DeepEqual(slice98List(over["mounts"]), slice98List(project["mounts"])) {
		return fmt.Errorf("mounts is %v, want the project's alone", over["mounts"])
	}
	return nil
}

func (w *world) slice111Tmpfs(over map[string]any) map[string]string {
	got := map[string]string{}
	for _, arg := range slice98List(over["runArgs"]) {
		text, _ := arg.(string)
		if mount, ok := strings.CutPrefix(text, "--tmpfs="); ok {
			path, options, _ := strings.Cut(mount, ":")
			got[path] = options
		}
	}
	return got
}

func (w *world) slice111Home(home, env string) error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		remote, _ := over["remoteEnv"].(map[string]any)
		if _, ok := w.slice111Tmpfs(over)[home]; !ok || remote["HOME"] != env || home != env {
			return fmt.Errorf("call %d mounted %v and set remoteEnv %v, want the home %q for both", i+1, w.slice111Tmpfs(over), over["remoteEnv"], home)
		}
	}
	return nil
}

func (w *world) slice111OnlyTmpfs() error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		remote, _ := over["remoteEnv"].(map[string]any)
		home, _ := remote["HOME"].(string)
		var got []string
		for path := range w.slice111Tmpfs(over) {
			got = append(got, path)
		}
		slices.Sort(got)
		want := []string{"/tmp", "/var/devcontainer", home}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			return fmt.Errorf("call %d mounted tmpfs at %v, want exactly %v", i+1, got, want)
		}
	}
	return nil
}

var slice111CopyName = regexp.MustCompile(`^[0-9a-f]{64}$`)

// slice111Copy is the folder the CLI was given as its workspace folder: kept in the control state
// under "features", named by the approval, and never the run's own directory or the checkout.
func (w *world) slice111Copy(c slice98Call, config string) error {
	features := filepath.Join(w.slice98StateRoot(), "features")
	if filepath.Dir(c.WorkspaceFolder) != features || !slice111CopyName.MatchString(filepath.Base(c.WorkspaceFolder)) {
		return fmt.Errorf("the %s call had --workspace-folder %q, want a 64 hex digit folder in %s", c.Verb, c.WorkspaceFolder, features)
	}
	if c.Config != filepath.Join(c.WorkspaceFolder, config) {
		return fmt.Errorf("the %s call had --config %q, want the copy's %s", c.Verb, c.Config, config)
	}
	if _, ok := c.ConfigFiles[strings.TrimPrefix(config, ".devcontainer/")]; !ok {
		return fmt.Errorf("the %s call's copied folder held no %s: %v", c.Verb, config, c.ConfigFiles)
	}
	return nil
}

// slice111PrivateCopy reads the CLI's options of every call after the read.
func (w *world) slice111PrivateCopy() error {
	return w.slice111CopyAt(".devcontainer/devcontainer.json")
}

// slice111CopyAt checks every call after the read against the copy with its configuration at config.
func (w *world) slice111CopyAt(config string) error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		if err := w.slice111Copy(c, config); err != nil {
			return err
		}
	}
	return nil
}

func (w *world) slice111SameCopy() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) < 6 {
		return fmt.Errorf("the devcontainer CLI made %d calls after the read, want two runs of three (%v)", len(calls), err)
	}
	for _, c := range calls {
		if err := w.slice111Copy(c, ".devcontainer/devcontainer.json"); err != nil {
			return err
		}
		if c.WorkspaceFolder != calls[0].WorkspaceFolder {
			return fmt.Errorf("the %s call had --workspace-folder %q, the first had %q", c.Verb, c.WorkspaceFolder, calls[0].WorkspaceFolder)
		}
	}
	return nil
}

// slice111FolderFiles is the folder's regular files, links followed, as the fake records them.
func slice111FolderFiles(folder string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(folder, path)
		out[filepath.ToSlash(rel)] = fmt.Sprintf("%o:%x", info.Mode().Perm(), sha256.Sum256(data))
		return nil
	})
	return out, err
}

func (w *world) slice111CopyHeld(name string) error {
	folder, err := w.devcontainerFirstFolder()
	if err != nil {
		return err
	}
	// The approved folder, read now: the run has changed nothing in the checkout.
	want, err := slice111FolderFiles(folder)
	if err != nil {
		return err
	}
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		got := map[string]string{}
		for path, value := range c.ConfigFiles {
			if rest, ok := strings.CutPrefix(path, name+"/"); ok {
				got[rest] = value
			}
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("the %s call's copy of %s held %v, the approved folder holds %v", c.Verb, name, got, want)
		}
	}
	return nil
}

func (w *world) slice111Substituted() error {
	over, _, _, err := w.slice98Override()
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return err
	}
	mounts := slice98List(over["mounts"])
	if len(mounts) == 0 {
		return fmt.Errorf("the generated configuration holds no mounts")
	}
	first, _ := mounts[0].(string)
	if want := "source=" + root + "/data,target=/data,type=bind"; first != want {
		return fmt.Errorf("the first mount is %q, want %q", first, want)
	}
	return nil
}

func (w *world) slice111NoCheckoutPath() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	root, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return err
	}
	for _, c := range calls {
		for _, path := range []string{c.WorkspaceFolder, c.Config} {
			if path == "" || path == root || strings.HasPrefix(path, root+string(os.PathSeparator)) {
				return fmt.Errorf("the %s call named %q, in the checkout %s", c.Verb, path, root)
			}
		}
	}
	return nil
}

// slice111SwapFeature makes the fake replace the feature's file once its read is answered, with
// one that adds a host bind mount and privileged.
func (w *world) slice111SwapFeature(name, file string) error {
	folder, err := w.devcontainerFirstFolder()
	if err != nil {
		return err
	}
	if filepath.Base(folder) != name {
		return fmt.Errorf("the local feature folder is %s, not %s", folder, name)
	}
	dc := w.dc()
	dc.rewriteFiles = map[string]string{filepath.Join(folder, file): `{"id":"` + name + `","version":"1.0.0","privileged":true,"mounts":[{"type":"bind","source":"/etc","target":"/hostbind"}]}`}
	return w.devcontainerWrite()
}

// slice111MoveManifest moves the approval fixture's manifest, and the policy file's pointer to it.
func (w *world) slice111MoveManifest(to string) error {
	from, err := w.devcontainerManifestPath()
	if err != nil {
		return err
	}
	root := w.doctor.checkout
	yaml := filepath.Join(root, "itos-container.yaml")
	data, err := os.ReadFile(yaml)
	if err != nil {
		return err
	}
	text := strings.ReplaceAll(string(data), "manifest: "+from, "manifest: "+to)
	if err := os.WriteFile(yaml, []byte(text), 0o600); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(root, from)); err != nil {
		return err
	}
	return w.approvalManifest()
}

// slice111LockHeld checks that the copy beside the configuration holds the lock file the approval
// digest names, under the CLI's naming rule.
func (w *world) slice111LockHeld(name string) error {
	path, err := w.devcontainerLockPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	want := fmt.Sprintf("%x", sha256.Sum256(data))
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		got, ok := c.ConfigFiles[name]
		if !ok || !strings.HasSuffix(got, ":"+want) {
			return fmt.Errorf("the %s call's copy held %q for %s, want the lock file's content %s: %v", c.Verb, got, name, want, c.ConfigFiles)
		}
	}
	return nil
}

// slice111LinkDigest checks the last doctor report's one local feature against the digest this
// harness calculates with every link kept as a link.
func (w *world) slice111LinkDigest(id string) error {
	effective, err := devcontainerEffective(w.stdout)
	if err != nil {
		return err
	}
	features, _ := devcontainerAt(effective, "/devcontainer/features")
	list, _ := features.([]any)
	folder, err := w.devcontainerFirstFolder()
	if err != nil {
		return err
	}
	want, err := devcontainerFolderDigest(folder, true)
	if err != nil {
		return err
	}
	if len(list) != 1 {
		return fmt.Errorf("want one file-path feature, got %s", approvalJSON(features))
	}
	entry, _ := list[0].(map[string]any)
	if entry["id"] != id || entry["type"] != "file-path" || entry["digest"] != want {
		return fmt.Errorf("the feature is %s, want id %s with digest %s", approvalJSON(entry), id, want)
	}
	return nil
}

// slice111CopyLink checks that the copy kept the link the folder holds, as a link to the same
// target, so what it points to was never read.
func (w *world) slice111CopyLink(name, folder string) error {
	source, err := w.devcontainerFirstFolder()
	if err != nil {
		return err
	}
	target, err := os.Readlink(filepath.Join(source, name))
	if err != nil {
		return err
	}
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		if got := c.ConfigLinks[folder+"/"+name]; got != target {
			return fmt.Errorf("the %s call's copy held %q for %s/%s, want a link to %q: %v", c.Verb, got, folder, name, target, c.ConfigLinks)
		}
	}
	return nil
}
