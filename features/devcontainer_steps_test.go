package features

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/creack/pty"
	"github.com/cucumber/godog"
)

// devcontainerSteps are slice-97's: the fake CLI, what it reports, the local
// feature folders and lock file it describes, and the run that asks at a terminal.
func (w *world) devcontainerSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the caller's environment sets "([^"]*)" to "([^"]*)"$`, func(name, value string) {
		w.doctor.env[name] = value
	})
	sc.Step(`^the devcontainer CLI merges "([^"]*)" as (.+)$`, w.devcontainerMerges)
	sc.Step(`^the devcontainer CLI reports the feature sources:$`, w.devcontainerSources)
	sc.Step(`^the checkout holds the local feature folder "([^"]*)"$`, w.devcontainerLocalFolder)
	sc.Step(`^the checkout holds the lock file$`, func() error {
		path, err := w.devcontainerLockPath()
		if err != nil {
			return err
		}
		return writeManifestFixture(path, []byte(devcontainerLockBody), 0o600)
	})
	sc.Step(`^the approval manifest names its image by the tag "([^"]*)"$`, func(tag string) error {
		d := w.doctor
		d.image = tag
		d.manifest["image"] = tag
		d.engine.expectedImage = tag
		d.engine.image["RepoDigests"] = []string{}
		if err := w.approvalManifest(); err != nil {
			return err
		}
		return w.approvalOracle()
	})
	sc.Step(`^the local feature folder (.+)$`, w.devcontainerDefect)
	sc.Step(`^the devcontainer CLI (is not on PATH|exits with code 1|prints text that is not a JSON object|omits mergedConfiguration|reports a feature source of type "git-sparse"|reports a local feature at a relative path|reports an OCI digest with 63 hexadecimal digits)$`, w.devcontainerFault)
	sc.Step(`^the devcontainer inputs have the defect "([^"]*)"$`, w.devcontainerInputDefect)
	sc.Step(`^doctor inspects before and after the devcontainer change "([^"]*)"$`, w.devcontainerTwoInspections)

	sc.Step(`^doctor reports devcontainer member "([^"]*)" as (.+)$`, func(pointer, value string) error {
		return w.devcontainerMemberIs(w.stdout, pointer, value)
	})
	sc.Step(`^the first inspection reports devcontainer member "([^"]*)" as (.+)$`, func(pointer, value string) error {
		if len(w.approval.results) < 1 {
			return fmt.Errorf("no first inspection")
		}
		return w.devcontainerMemberIs(w.approval.results[0].stdout, pointer, value)
	})
	sc.Step(`^the first inspection reports one file-path feature "([^"]*)" with the independently calculated folder digest$`, w.devcontainerOneFeature)
	sc.Step(`^the second inspection's fingerprint differs from the first only at "([^"]*)"$`, w.devcontainerOnlyAt)
	sc.Step(`^the devcontainer CLI was called once with the read-configuration arguments for the checkout$`, w.devcontainerCalledOnce)
	sc.Step(`^the devcontainer CLI saw exactly the environment names "([^"]*)"$`, w.devcontainerSawNames)
	sc.Step(`^the review before its prompt names the requested image tag and the inspected image ID on one Image line$`, func() error {
		return w.devcontainerImageLine(w.approval.beforeReview)
	})
	sc.Step(`^its standard output names the requested image tag and the inspected image ID on one Image line$`, func() error {
		return w.devcontainerImageLine(w.stdout)
	})
	sc.Step(`^its standard output says the feature "([^"]*)" is not pinned$`, func(id string) error {
		for _, line := range strings.Split(w.stdout, "\n") {
			if strings.HasPrefix(line, "Feature: "+id+" (") && strings.Contains(line, "not pinned") {
				return nil
			}
		}
		return fmt.Errorf("standard output has no Feature line saying %q is not pinned\n%s", id, w.report())
	})

	sc.Step(`^an engine approval checkout on the native engine$`, w.devcontainerEngineCheckout)
	sc.Step(`^its local feature folder "([^"]*)" declares "privileged" as true$`, w.devcontainerEngineFolder)
	sc.Step(`^the engine's container list is unchanged$`, w.devcontainerEngineUnchanged)

	sc.Step(`^run runs at a terminal with "([^"]*)" and receives "([^"]*)" after the review$`, w.devcontainerRunTerminal)
	sc.Step(`^run then completes the inspected owned foreground worker with exit zero$`, func() error {
		if w.exit != 0 || w.stderr != "" {
			return fmt.Errorf("foreground result: %s", w.report())
		}
		return w.localOfflineOwned()
	})
	sc.Step(`^its standard output shows the review of the independently calculated candidate without a prompt$`, func() error {
		if strings.Contains(w.stdout, "y/N") {
			return fmt.Errorf("the review prompted\n%s", w.report())
		}
		if err := w.approvalOracle(); err != nil {
			return err
		}
		if err := w.approvalTextSettings(w.stdout); err != nil {
			return err
		}
		for _, v := range []string{"/workspace", "read-only", "no-new-privileges", "4096", "tmpfs", "capabilities", "network", "supplementary"} {
			if !strings.Contains(w.stdout, v) {
				return fmt.Errorf("the review lacks restriction %q\n%s", v, w.report())
			}
		}
		return nil
	})
	sc.Step(`^it never records approval$`, w.approvalRecordUnchanged)
}

func (w *world) devcontainerMerges(member, value string) error {
	if handled, err := w.slice102Merges(member, value); handled {
		return err
	}
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	var parsed any
	if err := decoder.Decode(&parsed); err != nil {
		return fmt.Errorf("the value %q is not JSON: %w", value, err)
	}
	w.dc().merged[member] = parsed
	return w.devcontainerWrite()
}

func (w *world) devcontainerSources(table *godog.Table) error {
	dc := w.dc()
	dc.sets = nil
	for i, row := range table.Rows {
		if i == 0 {
			continue
		}
		cell := func(n int) string { return strings.TrimSpace(row.Cells[n].Value) }
		set := devcontainerSet{id: cell(0), kind: cell(1)}
		switch set.kind {
		case "oci":
			set.digest = cell(2)
		case "file-path":
			set.path = cell(2)
		}
		dc.sets = append(dc.sets, set)
		if set.kind == "oci" || set.kind == "file-path" {
			if err := w.devcontainerAddFeature(set.id); err != nil {
				return err
			}
		}
	}
	return w.devcontainerWrite()
}

// devcontainerTwoInspections is approvalTwoInspections with this slice's edits,
// applied between the two doctor --json runs.
func (w *world) devcontainerTwoInspections(change string) error {
	if err := w.approvalCapture(); err != nil {
		return err
	}
	if err := w.runDoctor(w.env(), "doctor", "--json"); err != nil {
		return err
	}
	w.approval.results = append(w.approval.results, w.doctor.results[len(w.doctor.results)-1])
	if err := w.devcontainerRecordFolders(); err != nil {
		return err
	}
	if err := w.devcontainerChange(change); err != nil {
		return err
	}
	if w.doctor.engine != nil {
		if err := w.approvalOracle(); err != nil {
			return err
		}
	}
	if err := w.runDoctor(w.env(), "doctor", "--json"); err != nil {
		return err
	}
	w.approval.results = append(w.approval.results, w.doctor.results[len(w.doctor.results)-1])
	return nil
}

func devcontainerEffective(stdout string) (map[string]any, error) {
	var object map[string]any
	if err := json.Unmarshal([]byte(stdout), &object); err != nil {
		return nil, fmt.Errorf("not one JSON object: %w\n%s", err, stdout)
	}
	approval, _ := object["approval"].(map[string]any)
	effective, ok := approval["effective"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the object has no approval.effective\n%s", stdout)
	}
	return effective, nil
}

func devcontainerAt(value any, pointer string) (any, bool) {
	for _, key := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		switch v := value.(type) {
		case map[string]any:
			next, ok := v[key]
			if !ok {
				return nil, false
			}
			value = next
		case []any:
			n, err := strconv.Atoi(key)
			if err != nil || n < 0 || n >= len(v) {
				return nil, false
			}
			value = v[n]
		default:
			return nil, false
		}
	}
	return value, true
}

func (w *world) devcontainerMemberIs(stdout, pointer, want string) error {
	effective, err := devcontainerEffective(stdout)
	if err != nil {
		return err
	}
	var expected any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		return fmt.Errorf("the value %q is not JSON: %w", want, err)
	}
	got, ok := devcontainerAt(effective, pointer)
	if !ok || !bytes.Equal(approvalJSON(got), approvalJSON(expected)) {
		return fmt.Errorf("effective %s is %s (present %v), not %s\n%s", pointer, approvalJSON(got), ok, want, stdout)
	}
	return nil
}

func (w *world) devcontainerOneFeature(id string) error {
	if len(w.approval.results) < 1 {
		return fmt.Errorf("no first inspection")
	}
	effective, err := devcontainerEffective(w.approval.results[0].stdout)
	if err != nil {
		return err
	}
	features, _ := devcontainerAt(effective, "/devcontainer/features")
	list, _ := features.([]any)
	dc := w.dc()
	if len(list) != 1 || len(dc.folders) != 1 {
		return fmt.Errorf("want one file-path feature, got %s", approvalJSON(features))
	}
	entry, _ := list[0].(map[string]any)
	if entry["id"] != id || entry["type"] != "file-path" || entry["digest"] != dc.firstDigests[dc.folders[0]] || entry["digest"] == nil {
		return fmt.Errorf("the feature is %s, want id %s with digest %s", approvalJSON(entry), id, dc.firstDigests[dc.folders[0]])
	}
	return nil
}

// devcontainerDifferences are the pointers at which two decoded objects differ:
// maps recurse and arrays are one value.
func devcontainerDifferences(path string, a, b any, out *[]string) {
	if bytes.Equal(approvalJSON(a), approvalJSON(b)) {
		return
	}
	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)
	if !aok || !bok {
		*out = append(*out, path)
		return
	}
	keys := map[string]bool{}
	for key := range am {
		keys[key] = true
	}
	for key := range bm {
		keys[key] = true
	}
	for key := range keys {
		devcontainerDifferences(path+"/"+strings.NewReplacer("~", "~0", "/", "~1").Replace(key), am[key], bm[key], out)
	}
}

func (w *world) devcontainerOnlyAt(pointer string) error {
	if len(w.approval.results) != 2 {
		return fmt.Errorf("need two captured inspections")
	}
	var fingerprints []string
	var effective []map[string]any
	for _, result := range w.approval.results {
		object, err := devcontainerEffective(result.stdout)
		if err != nil {
			return err
		}
		effective = append(effective, object)
		var whole map[string]any
		_ = json.Unmarshal([]byte(result.stdout), &whole)
		fingerprint, _ := object["fingerprint"].(string)
		if fingerprint == "" {
			fingerprint, _ = whole["approval"].(map[string]any)["fingerprint"].(string)
		}
		fingerprints = append(fingerprints, fingerprint)
	}
	if fingerprints[0] == "" || fingerprints[0] == fingerprints[1] {
		return fmt.Errorf("the fingerprints %v do not differ", fingerprints)
	}
	var paths []string
	devcontainerDifferences("", effective[0], effective[1], &paths)
	sort.Strings(paths)
	if !slices.Equal(paths, []string{pointer}) {
		return fmt.Errorf("the inspections differ at %v, not only at %s", paths, pointer)
	}
	return nil
}

func (w *world) devcontainerCalledOnce() error {
	calls, err := w.devcontainerJournal()
	if err != nil {
		return err
	}
	if len(calls) != 1 {
		return fmt.Errorf("the devcontainer CLI was called %d times, not once", len(calls))
	}
	root, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return err
	}
	manifest, err := w.devcontainerManifestPath()
	if err != nil {
		return err
	}
	want := []string{"read-configuration", "--workspace-folder", root, "--config", filepath.Join(root, manifest),
		"--include-merged-configuration", "--include-features-configuration"}
	if !slices.Equal(calls[0].Argv, want) || calls[0].Dir != "/" {
		return fmt.Errorf("the devcontainer CLI was called with %q in %q, want %q in /", calls[0].Argv, calls[0].Dir, want)
	}
	return nil
}

func (w *world) devcontainerSawNames(names string) error {
	calls, err := w.devcontainerJournal()
	if err != nil {
		return err
	}
	if len(calls) != 1 {
		return fmt.Errorf("the devcontainer CLI was called %d times, not once", len(calls))
	}
	if got := strings.Join(calls[0].Names, " "); got != names {
		return fmt.Errorf("the devcontainer CLI saw the environment names %q, not %q", got, names)
	}
	if calls[0].DockerHost != w.doctor.env["DOCKER_HOST"] {
		return fmt.Errorf("the devcontainer CLI saw DOCKER_HOST %q, not %q", calls[0].DockerHost, w.doctor.env["DOCKER_HOST"])
	}
	return nil
}

func (w *world) devcontainerImageLine(text string) error {
	d := w.doctor
	d.engine.mu.Lock()
	id, _ := d.engine.image["Id"].(string)
	d.engine.mu.Unlock()
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Image: ") && strings.Contains(line, d.image) && strings.Contains(line, id) {
			return nil
		}
	}
	return fmt.Errorf("no Image line names %q and %q\n%s", d.image, id, text)
}

// devcontainerEngineCheckout is the approval checkout on the CI engine tier, with
// the real CLI, which the engine job installs, first on the PATH instead of the fake.
// The product hands the CLI only its own PATH, so node, which the CLI is a script
// of, and docker, which it runs by name, are on it too.
func (w *world) devcontainerEngineCheckout() error {
	if err := w.doctorRealCheckout(false); err != nil {
		return err
	}
	d := w.doctor
	w.approval = &approvalWorld{uid: strconv.Itoa(os.Geteuid()), gid: strconv.Itoa(os.Getegid())}
	// slice-98's real-engine rows read the argument fixture and the product's output here.
	w.offline = &offlineRuntime{exit: -1}
	if err := w.devcontainerRealCLI(); err != nil {
		return err
	}
	containers, err := d.real.snapshotResources()
	if err != nil {
		return err
	}
	w.dc().engineContainers = containers["/containers/json?all=1"]
	return nil
}

// devcontainerRealCLI points the row at the host's engine and puts the engine job's pinned CLI, node
// and docker where the product finds them, in place of the fake.
func (w *world) devcontainerRealCLI() error {
	d := w.doctor
	d.env["DOCKER_HOST"] = "unix:///var/run/docker.sock"
	if w.devcontainerDir == "" {
		return fmt.Errorf("no folder for the CLI")
	}
	programs := map[string]string{}
	for _, name := range []string{"devcontainer", "node", "docker"} {
		resolved, err := devcontainerProgram(w.root, name)
		if err != nil {
			return fmt.Errorf("the engine job's %s cannot be resolved: %w", name, err)
		}
		programs[name] = resolved
	}
	target := filepath.Join(w.devcontainerDir, "devcontainer")
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink(programs["devcontainer"], target); err != nil {
		return err
	}
	path := filepath.SplitList(d.env["PATH"])
	for _, name := range []string{"node", "docker"} {
		if dir := filepath.Dir(programs[name]); !slices.Contains(path, dir) {
			path = append(path, dir)
		}
	}
	d.env["PATH"] = strings.Join(path, string(os.PathListSeparator))
	return nil
}

// devcontainerProgram is the file the harness's PATH names, links resolved. A mise
// shim is never used: the product runs the CLI from "/" with a scratch HOME, where a
// shim finds no mise.toml, so mise is asked for the program it stands for.
func devcontainerProgram(root, name string) (string, error) {
	found, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(found)
	if err != nil || filepath.Base(resolved) != "mise" {
		return resolved, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, resolved, "which", name)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("mise which %s: %w", name, err)
	}
	return filepath.EvalSymlinks(strings.TrimSpace(string(out)))
}

// devcontainerEngineFolder takes rel from the checkout root and names the folder in
// the manifest relative to the manifest's own directory, as the CLI reports it.
func (w *world) devcontainerEngineFolder(rel string) error {
	root, err := filepath.EvalSymlinks(w.doctor.checkout)
	if err != nil {
		return err
	}
	folder := filepath.Join(root, rel)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, "devcontainer-feature.json"), []byte(`{"id":"itos-feature","version":"1.0.0","privileged":true}`), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, "install.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		return err
	}
	manifest, err := w.devcontainerManifestPath()
	if err != nil {
		return err
	}
	id, err := filepath.Rel(filepath.Join(root, filepath.Dir(manifest)), folder)
	if err != nil {
		return err
	}
	w.dc().folders = append(w.dc().folders, folder)
	return w.devcontainerAddFeature("./" + filepath.ToSlash(id))
}

func (w *world) devcontainerEngineUnchanged() error {
	current, err := w.doctor.real.snapshotResources()
	if err != nil {
		return err
	}
	if current["/containers/json?all=1"] != w.dc().engineContainers {
		return fmt.Errorf("the engine's container list changed")
	}
	return nil
}

// devcontainerRunTerminal is approvalTerminal for run: stdin and stdout share one
// PTY, standard error is a separate pipe, and it waits for the prompt or an early
// exit under one bounded deadline. After a "y" it writes the terminal's EOF
// character so the workload's forwarded stdin ends as an empty stdin would.
func (w *world) devcontainerRunTerminal(arguments, answer string) error {
	if w.approval.before == nil {
		// Nothing was captured by an earlier step: the tree to compare is the one run starts from.
		if err := w.approvalOracle(); err != nil {
			return err
		}
		if err := w.approvalCapture(); err != nil {
			return err
		}
	}
	fields, err := commandWords(arguments)
	if err != nil {
		return err
	}
	d := w.doctor
	env, bin, args := w.env(), w.bin, fields
	local := d.engine.offline != nil
	if local {
		if bin, err = w.sessionProbeBinary(); err != nil {
			return err
		}
		args = append([]string{"-test.run=^TestLocalRunCommand$", "-test.count=1", "--"}, fields...)
		env = append(env, "SLICE_17_LOCAL_RUN=1", "SLICE_17_LOCAL_MOUNT_ROOT="+d.checkout)
	}
	bin = w.egressController(bin)
	// What this scenario just wrote must not be what the product's first fsync waits on,
	// inside a call budget of ten seconds.
	flushDisks()
	master, slave, err := pty.Open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir, cmd.Env = d.cwd, env
	process := &approvalProcess{master: master, cmd: cmd, cancel: cancel, done: make(chan struct{})}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, &process.stderr
	cmd.WaitDelay = time.Second
	if err := w.startLocalCommand(cmd); err != nil {
		_ = master.Close()
		_ = slave.Close()
		return err
	}
	_ = slave.Close()
	if local {
		for i, arg := range fields {
			if arg == "--" {
				a := d.engine.offline
				a.mu.Lock()
				a.expected[cmd.Process.Pid] = append([]string{}, fields[i+1:]...)
				a.mu.Unlock()
				break
			}
		}
	}
	drained := make(chan struct{})
	go func() { _, _ = io.Copy(process, master); close(drained) }()
	go func() {
		_ = cmd.Wait()
		<-drained
		unlock := w.lockLocalAPI()
		defer unlock()
		close(process.done)
	}()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
wait:
	for {
		select {
		case <-process.done:
			break wait
		case <-ticker.C:
			if strings.Contains(process.text(), "y/N") {
				break wait
			}
		case <-ctx.Done():
			break wait
		}
	}
	process.review = process.text()
	if strings.Contains(process.review, "y/N") {
		process.answer(answer)
		if answer == "y" || answer == "yes" {
			// The terminal's EOF ends the forwarded stdin of the workload.
			_, _ = master.Write([]byte{4})
		}
	}
	<-process.done
	w.stdout, w.stderr, w.exit = process.text(), process.stderr.String(), cmd.ProcessState.ExitCode()
	w.approval.beforeReview = process.review
	_ = master.Close()
	return nil
}
