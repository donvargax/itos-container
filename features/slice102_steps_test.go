package features

// slice-102's steps (approval.feature, ID-APPROVAL-109 to 118): a clone is approved through the
// project its caller names. Two clones of one project sit at other paths, each with its own .git;
// the fake devcontainer CLI answers a configuration read of each with the locations of that clone,
// as the real CLI does; and an independent oracle calculates canonical settings schema 2, which holds
// no location of the checkout that is run, from the fixture's own inputs. Nothing here reads the
// product's code.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

// The fixed tokens the bound configuration holds in place of the checkout root and the container
// workspace folder. The spec fixes them only by name; the test turn picks these spellings and says so.
const (
	slice102RootToken      = "<checkout root>"
	slice102WorkspaceToken = "<workspace folder>"
	slice102Mount          = "type=bind,source={root}/src/lib,target=/opt/lib"
)

// slice102Template is one member of the merged configuration that each clone reports with its own
// locations: {root}, {workspace}, {config} and {basename} stand for that clone's values.
type slice102Template struct{ member, value string }

type slice102World struct {
	main, clone, second string
	templates           []slice102Template
	extra               map[string]map[string]any // a root's own members of the merged configuration
	features            map[string]string         // a root's local feature folder, relative to the root
	mainFingerprint     string
	mainSettings        map[string]any
	runs                map[string]doctorResult // the latest run in each clone (the real-CLI row)
	approvals           map[string]string       // the control state's approvals before the row's runs
	mark                int                     // the calls the fake CLI had received after its reads, when a link was made
}

func (w *world) slice102() *slice102World {
	if w.slice102World == nil {
		w.slice102World = &slice102World{extra: map[string]map[string]any{}, features: map[string]string{}, runs: map[string]doctorResult{}}
	}
	return w.slice102World
}

func (s *slice102World) roots() []string {
	var out []string
	for _, root := range []string{s.main, s.clone, s.second} {
		if root != "" {
			out = append(out, root)
		}
	}
	return out
}

func (w *world) slice102Steps(sc *godog.ScenarioContext) {
	sc.Step(`^two clones "([^"]*)" and "([^"]*)" of the approval checkout in isolated host state$`, w.slice102Clones)
	sc.Step(`^a seeded matching approval for the main clone$`, w.slice102SeedMain)
	sc.Step(`^the main clone's approval remains unchanged$`, w.approvalRecordUnchanged)
	sc.Step(`^the devcontainer CLI reports "([^"]*)" holding the clone's own location$`, func(member string) error {
		s := w.slice102()
		s.templates = append(s.templates, slice102Template{member, `"{config}"`})
		return w.slice102Publish()
	})
	sc.Step(`^the devcontainer CLI substitutes "\$\{localWorkspaceFolderBasename\}" with each clone's base name in "([^"]*)"$`, func(member string) error {
		s := w.slice102()
		s.templates = append(s.templates, slice102Template{member, `{"BASE": "{basename}"}`})
		return w.slice102Publish()
	})
	sc.Step(`^doctor inspects the clone with "([^"]*)"$`, func(args string) error {
		w.approval.results = nil
		return w.slice102Inspect(args, w.slice102().clone)
	})
	sc.Step(`^doctor inspects the main clone and the clone with "([^"]*)"$`, func(args string) error {
		w.approval.results = nil
		s := w.slice102()
		return w.slice102Inspect(args, s.main, s.clone)
	})
	sc.Step(`^doctor inspects the main clone and the clone with "([^"]*)" after the edit "(.*)" to the clone alone$`, func(args, edit string) error {
		w.approval.results = nil
		if err := w.slice102Edit(edit); err != nil {
			return err
		}
		s := w.slice102()
		return w.slice102Inspect(args, s.main, s.clone)
	})
	sc.Step(`^its fingerprint equals the main clone's fingerprint$`, func() error {
		got, err := w.slice102Fingerprint(w.stdout)
		if err != nil {
			return err
		}
		if got != w.slice102().mainFingerprint {
			return fmt.Errorf("the clone's fingerprint is %s, not the main clone's %s", got, w.slice102().mainFingerprint)
		}
		return nil
	})
	sc.Step(`^both inspections report the same fingerprint$`, func() error {
		first, err := w.slice102Fingerprint(w.approval.results[0].stdout)
		if err != nil {
			return err
		}
		second, err := w.slice102Fingerprint(w.approval.results[1].stdout)
		if err != nil {
			return err
		}
		if first != second {
			return fmt.Errorf("the fingerprints differ: %s and %s", first, second)
		}
		return nil
	})
	sc.Step(`^neither inspection's effective settings hold a checkout member$`, func() error {
		for _, result := range w.approval.results {
			if err := slice102NoCheckout(result.stdout); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^its effective settings are schema 2 and hold no checkout member$`, func() error { return slice102NoCheckout(w.stdout) })
	sc.Step(`^its approval status is "([^"]*)" and names "([^"]*)"$`, w.approvalStatusGuidance)
	sc.Step(`^the clone's effective settings hold (.+)$`, w.slice102Holds)
	sc.Step(`^the two fingerprints differ only at "([^"]*)"$`, w.devcontainerOnlyAt)
	sc.Step(`^the clone's approval status named by "--project \{main\}" is "([^"]*)"$`, w.approvalStatus)
	sc.Step(`^the clone's fingerprint differs from the main clone's only at "([^"]*)"$`, w.slice102DiffersFromMain)
	sc.Step(`^a seeded approval written in canonical settings schema 1 with the checkout member$`, func() error {
		// The record a version-1 product wrote: the oracle's own default form, then the oracle moves on to schema 2.
		w.approval.legacy = true
		if err := w.approvalSeed("1", false); err != nil {
			return err
		}
		w.approval.legacy = false
		return w.approvalOracle()
	})

	sc.Step(`^approve runs at a terminal in the clone with "([^"]*)" and receives "([^"]*)" after the review$`, func(args, answer string) error {
		words, err := commandWords(w.slice102Expand(args))
		if err != nil || len(words) == 0 || words[0] != "approve" {
			return fmt.Errorf("want an approve command, got %q (%v)", args, err)
		}
		if err := w.slice102Use(w.slice102().clone); err != nil {
			return err
		}
		w.approval.extra = words[1:]
		return w.approvalTerminal("plain", answer, "", "")
	})
	sc.Step(`^the sole active approval is the exact candidate at generation "([^"]*)" in the main clone's protected host state$`, w.approvalStored)
	sc.Step(`^the clone's own checkout has no approval record$`, func() error {
		found := ""
		_ = filepath.WalkDir(w.slice102().clone, func(path string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && entry.Name() == "current.json" {
				found = path
			}
			return nil
		})
		if found != "" {
			return fmt.Errorf("the clone holds an approval record at %s", found)
		}
		return nil
	})
	sc.Step(`^doctor in the main clone without --project reports approval "([^"]*)"$`, func(status string) error {
		if err := w.slice102Use(w.slice102().main); err != nil {
			return err
		}
		if err := w.runDoctor(w.env(), "doctor", "--json"); err != nil {
			return err
		}
		return w.approvalStatus(status)
	})
	sc.Step(`^doctor in a second clone of the same commit with "([^"]*)" reports approval "([^"]*)"$`, func(args, status string) error {
		s := w.slice102()
		if s.second == "" {
			root, err := w.slice102MakeClone("second/project")
			if err != nil {
				return err
			}
			s.second = root
			if err := w.slice102Publish(); err != nil {
				return err
			}
		}
		if err := w.slice102Use(s.second); err != nil {
			return err
		}
		words, err := commandWords(w.slice102Expand(args))
		if err != nil {
			return err
		}
		if err := w.runDoctor(w.env(), words...); err != nil {
			return err
		}
		return w.approvalStatus(status)
	})

	sc.Step(`^itos-container runs in (the clone alone|the clone|the main clone) with "([^"]*)"$`, func(where, args string) error {
		s := w.slice102()
		root := s.clone
		if where == "the main clone" {
			root = s.main
		}
		if err := w.slice102Use(root); err != nil {
			return err
		}
		args = w.slice102Expand(args)
		w.lastArgs = args
		return w.runWith(w.env(), args)
	})
	sc.Step(`^the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "([^"]*)" after "--", each with the clone's own project file as --config and the generated file as --override-config$`, w.slice98Calls3)
	sc.Step(`^every call after the read was run in the clone's own checkout and named the same run label "itos-container\.run=<32 lowercase hex digits>"$`, func() error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		for _, c := range calls {
			at := slices.Index(c.Argv, "--workspace-folder")
			if at < 0 || at+1 >= len(c.Argv) || c.Argv[at+1] != w.slice102().clone {
				return fmt.Errorf("the %s call was %q, not run in the clone %s", c.Verb, c.Argv, w.slice102().clone)
			}
		}
		return w.slice98SameLabel()
	})
	sc.Step(`^the devcontainer CLI made no call after its read$`, func() error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		if len(calls) != 0 {
			return fmt.Errorf("the devcontainer CLI was called %d times after its read", len(calls))
		}
		return nil
	})

	w.slice102LinkSteps(sc)
	w.slice102EngineSteps(sc)
}

// slice102MakeClone writes one more clone of the approval checkout at name, below the scratch folder.
func (w *world) slice102MakeClone(name string) (string, error) {
	root := filepath.Join(w.dir, name)
	if err := w.writeDoctorCheckout(root); err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(root)
}

func (w *world) slice102Clones(first, second string) error {
	if err := w.approvalCheckout(); err != nil {
		return err
	}
	s := w.slice102()
	var err error
	if s.main, err = w.slice102MakeClone(first); err != nil {
		return err
	}
	if s.clone, err = w.slice102MakeClone(second); err != nil {
		return err
	}
	w.doctor.checkout, w.doctor.cwd = s.main, s.main
	w.approval.projectRoot = s.main
	return w.slice102Publish()
}

// slice102Publish writes each clone's report beside the fake and calculates the candidate again.
func (w *world) slice102Publish() error {
	if err := w.devcontainerWrite(); err != nil {
		return err
	}
	return w.approvalOracle()
}

// slice102Use makes root the checkout the next command is run in, and calculates its candidate.
func (w *world) slice102Use(root string) error {
	w.doctor.checkout, w.doctor.cwd = root, root
	return w.approvalOracle()
}

// slice102Expand puts the named main clone and the two invalid project paths into a command line.
func (w *world) slice102Expand(args string) string {
	if s := w.slice102World; s != nil {
		args = strings.ReplaceAll(args, "{main}", s.main)
	}
	args = strings.ReplaceAll(args, "{a folder with no .git}", filepath.Join(w.dir, "slice-102-no-git"))
	args = strings.ReplaceAll(args, "{a path that does not exist}", filepath.Join(w.dir, "slice-102-absent"))
	if strings.Contains(args, "slice-102-no-git") {
		_ = os.MkdirAll(filepath.Join(w.dir, "slice-102-no-git"), 0o700)
	}
	return args
}

func (w *world) slice102SeedMain() error {
	s := w.slice102()
	if err := w.slice102Use(s.main); err != nil {
		return err
	}
	if err := w.approvalSeed("1", false); err != nil {
		return err
	}
	s.mainFingerprint, s.mainSettings = w.approval.fingerprint, w.approval.prior
	return nil
}

func (w *world) slice102Inspect(args string, roots ...string) error {
	words, err := commandWords(w.slice102Expand(args))
	if err != nil {
		return err
	}
	for _, root := range roots {
		if err := w.slice102Use(root); err != nil {
			return err
		}
		if err := w.runDoctor(w.env(), words...); err != nil {
			return err
		}
		w.approval.results = append(w.approval.results, w.doctor.results[len(w.doctor.results)-1])
	}
	return nil
}

// slice102Expanded is a template with one clone's values.
func (w *world) slice102Expanded(text, root string) string {
	workspace, ok := w.doctor.manifest["workspaceFolder"].(string)
	if !ok {
		workspace = "/workspace"
	}
	manifest, _ := w.devcontainerManifestPath()
	return strings.NewReplacer("{root}", root, "{workspace}", workspace, "{config}", filepath.Join(root, manifest), "{basename}", filepath.Base(root)).Replace(text)
}

func slice102Decode(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("%q is not JSON: %w", text, err)
	}
	return value, nil
}

// slice102Merges takes the forms of "the devcontainer CLI merges" that name clones, and reports
// whether it did.
func (w *world) slice102Merges(member, value string) (bool, error) {
	s := w.slice102World
	if s == nil {
		return false, nil
	}
	if template, _, ok := strings.Cut(value, " of each clone, where "); ok {
		s.templates = append(s.templates, slice102Template{member, template})
		return true, w.slice102Publish()
	}
	for suffix, root := range map[string]string{" in the clone alone": s.clone, " in the main clone alone": s.main, " in the main clone": s.main} {
		if text, ok := strings.CutSuffix(value, suffix); ok {
			parsed, err := slice102Decode(text)
			if err != nil {
				return true, err
			}
			if s.extra[root] == nil {
				s.extra[root] = map[string]any{}
			}
			s.extra[root][member] = parsed
			return true, w.slice102Publish()
		}
	}
	return false, nil
}
