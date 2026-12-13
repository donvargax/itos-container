package features

// slice-102's real-CLI row (ID-APPROVAL-118), which runs in CI's engine tier only, and the assertions
// on what a doctor answer holds.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/cucumber/godog"
)

// slice102Effective is a doctor JSON answer's approval object and its effective settings.
func slice102Effective(stdout string) (map[string]any, map[string]any, error) {
	var object map[string]any
	if err := json.Unmarshal([]byte(stdout), &object); err != nil {
		return nil, nil, fmt.Errorf("not one JSON object: %w\n%s", err, stdout)
	}
	approval, _ := object["approval"].(map[string]any)
	effective, ok := approval["effective"].(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("the object has no approval.effective\n%s", stdout)
	}
	return approval, effective, nil
}

func (w *world) slice102Fingerprint(stdout string) (string, error) {
	approval, _, err := slice102Effective(stdout)
	if err != nil {
		return "", err
	}
	fingerprint, _ := approval["fingerprint"].(string)
	if fingerprint == "" {
		return "", fmt.Errorf("no fingerprint in\n%s", stdout)
	}
	return fingerprint, nil
}

func slice102NoCheckout(stdout string) error {
	_, effective, err := slice102Effective(stdout)
	if err != nil {
		return err
	}
	if _, has := effective["checkout"]; has {
		return fmt.Errorf("the effective settings hold a checkout member\n%s", stdout)
	}
	if effective["schema"] != float64(2) {
		return fmt.Errorf("the effective settings are schema %v, not 2\n%s", effective["schema"], stdout)
	}
	return nil
}

func slice102Strings(value any, out *[]string) {
	switch v := value.(type) {
	case string:
		*out = append(*out, v)
	case []any:
		for _, item := range v {
			slice102Strings(item, out)
		}
	case map[string]any:
		for _, item := range v {
			slice102Strings(item, out)
		}
	}
}

// slice102Holds compares the clone's reported configuration with the oracle's, and checks the tokens
// the row names.
func (w *world) slice102Holds(held string) error {
	_, effective, err := slice102Effective(w.stdout)
	if err != nil {
		return err
	}
	got, _ := devcontainerAt(effective, "/devcontainer/configuration")
	want := w.approval.settings["devcontainer"].(map[string]any)["configuration"]
	if !bytes.Equal(approvalJSON(got), approvalJSON(want)) {
		return fmt.Errorf("the configuration is %s, want %s", approvalJSON(got), approvalJSON(want))
	}
	if strings.HasPrefix(held, "no configFilePath") {
		if object, _ := got.(map[string]any); object != nil {
			if _, has := object["configFilePath"]; has {
				return fmt.Errorf("the configuration still holds configFilePath")
			}
		}
		return nil
	}
	var strs []string
	slice102Strings(got, &strs)
	text := strings.Join(strs, "\n")
	for _, token := range []string{slice102RootToken, slice102WorkspaceToken} {
		if strings.Contains(held, token) && !strings.Contains(text, token) {
			return fmt.Errorf("the configuration holds no %s\n%s", token, text)
		}
	}
	return nil
}

func (w *world) slice102DiffersFromMain(pointer string) error {
	_, effective, err := slice102Effective(w.stdout)
	if err != nil {
		return err
	}
	if w.slice102().mainSettings == nil {
		return fmt.Errorf("no approval was seeded for the main clone")
	}
	var paths []string
	devcontainerDifferences("", w.slice102().mainSettings, effective, &paths)
	sort.Strings(paths)
	if !slices.Equal(paths, []string{pointer}) {
		return fmt.Errorf("the clone differs from the main clone at %v, not only at %s\n%s", paths, pointer, w.stdout)
	}
	return nil
}

// The real-CLI row (ID-APPROVAL-118) runs in CI's engine tier only.
func (w *world) slice102EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the checkout is committed and cloned twice with "git clone --no-local" into other folders$`, func() error {
		s, d := w.slice102(), w.doctor
		// The image is tagged, the manifest names the tag and the row's cleanup is registered before
		// the checkout is committed, so each clone carries the file the person approves.
		if err := w.slice98Tagged(); err != nil {
			return err
		}
		var err error
		if s.main, err = filepath.EvalSymlinks(d.checkout); err != nil {
			return err
		}
		gitProgram, err := slice102Git()
		if err != nil {
			return err
		}
		git := func(dir string, args ...string) error {
			cmd := exec.Command(gitProgram, args...)
			cmd.Dir, cmd.Env = dir, w.env()
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, out)
			}
			return nil
		}
		for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "commit.gpgsign=false", "commit", "-q", "-m", "slice-102 fixture"}} {
			if err := git(s.main, args...); err != nil {
				return err
			}
		}
		for _, name := range []string{"one", "two"} {
			path := filepath.Join(w.dir, name, "project")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return err
			}
			if err := git(w.dir, "clone", "-q", "--no-local", s.main, path); err != nil {
				return err
			}
			real, err := filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
			if name == "one" {
				s.clone = real
			} else {
				s.second = real
			}
		}
		return nil
	})
	sc.Step(`^the main clone is approved at a terminal with "y"$`, func() error {
		s := w.slice102()
		w.doctor.cwd = s.main
		if err := w.slice98Person(); err != nil {
			return err
		}
		if w.exit != 0 {
			return fmt.Errorf("the person's approval failed\n%s", w.report())
		}
		var err error
		s.approvals, err = w.slice102Approvals()
		return err
	})
	sc.Step(`^the harmless command runs in each clone with "([^"]*)"$`, func(args string) error {
		s := w.slice102()
		for _, root := range []string{s.clone, s.second} {
			if err := w.slice102RunIn(root, args); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the harmless command runs in the first clone with "([^"]*)"$`, func(args string) error {
		return w.slice102RunIn(w.slice102().clone, args)
	})
	sc.Step(`^"runArgs" is changed in the second clone only$`, func() error {
		path := filepath.Join(w.slice102().second, ".devcontainer/devcontainer.json")
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var manifest map[string]any
		if err := json.Unmarshal(data, &manifest); err != nil {
			return err
		}
		manifest["runArgs"] = []any{"--label=itos-container.slice-102=changed"}
		return os.WriteFile(path, approvalJSON(manifest), 0o600)
	})
	sc.Step(`^each run exits zero without a prompt$`, func() error {
		for _, root := range []string{w.slice102().clone, w.slice102().second} {
			if err := w.slice102Quiet(root); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the first clone's run exits zero without a prompt$`, func() error { return w.slice102Quiet(w.slice102().clone) })
	sc.Step(`^the second clone's run exits with code 77 and says "([^"]*)"$`, func(rule string) error {
		return w.slice102Ended(w.slice102().second, 77, rule)
	})
	sc.Step(`^it exits with code (\d+) and says "([^"]*)"$`, func(code int, rule string) error {
		return w.slice102Ended(w.slice102().clone, code, rule)
	})
	sc.Step(`^the main clone's approval is unchanged and no container carries any run's label$`, func() error {
		now, err := w.slice102Approvals()
		if err != nil {
			return err
		}
		if !reflectEqualStrings(now, w.slice102().approvals) {
			return fmt.Errorf("the approvals changed")
		}
		ids, err := w.slice98Labeled()
		if err != nil {
			return err
		}
		if len(ids) != 0 {
			return fmt.Errorf("%d containers still carry a run's label", len(ids))
		}
		return nil
	})
}

func reflectEqualStrings(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if b[key] != value {
			return false
		}
	}
	return true
}

// slice102Approvals is every file of the control state's approvals, by path.
func (w *world) slice102Approvals() (map[string]string, error) {
	out := map[string]string{}
	base := filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container", "approvals")
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[path] = string(data)
		return err
	})
	if len(out) == 0 {
		return nil, fmt.Errorf("the person's approval left no record under %s (%v)", base, err)
	}
	return out, err
}

func (w *world) slice102RunIn(root, args string) error {
	w.doctor.cwd = root
	words, err := commandWords(strings.ReplaceAll(w.slice102Expand(args), "<command>", "true"))
	if err != nil {
		return err
	}
	if err := w.slice98Product(words...); err != nil {
		return err
	}
	w.slice102().runs[root] = doctorResult{stdout: w.stdout, stderr: w.stderr, exit: w.exit}
	return nil
}

func (w *world) slice102Quiet(root string) error {
	r := w.slice102().runs[root]
	if r.exit != 0 || strings.Contains(r.stdout+r.stderr, "y/N") {
		return fmt.Errorf("the run in %s ended with %d or prompted\n%s\n%s", root, r.exit, r.stdout, r.stderr)
	}
	return nil
}

func (w *world) slice102Ended(root string, code int, rule string) error {
	r := w.slice102().runs[root]
	if r.exit != code || !strings.Contains(r.stderr, rule) {
		return fmt.Errorf("the run in %s ended with %d, want %d saying %q\n%s\n%s", root, r.exit, code, rule, r.stdout, r.stderr)
	}
	return nil
}

// slice102Git is the real git on the caller's PATH, found where the PATH hides an itos git shim.
func slice102Git() (string, error) {
	for _, folder := range filepath.SplitList(callerPath()) {
		path := filepath.Join(folder, "git")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 && !isItos(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("no git on the caller's PATH that is not an itos shim")
}
