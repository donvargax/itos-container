package features

// slice-109's two repairs to the product's harness install (harness-home.feature ID-HOME-47 to 49):
// a project's local feature keeps its folder beside the install, and the install fetches on an image
// whose Node has no fetch. ID-HOME-47 runs against the fake CLI; ID-HOME-48 and 49 are real-engine
// rows, CI-only.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

// slice109OldNodeImage is Node 16 on bookworm-slim, pinned by digest: it has no global fetch, no
// curl and no wget, and it has apt. Both harness installs are proven on it.
const slice109OldNodeImage = "node:16-bookworm-slim@sha256:89061680359f5d9103d24f0066e2c96a8018c24d5c4fe8eb8d59d16dd4ab64ba"

// slice109LocalFeature makes a local feature at rel below the checkout's .devcontainer folder, with
// its own feature ID, and lists it in the configuration.
func (w *world) slice109LocalFeature(rel, id, install string) error {
	folder := filepath.Join(w.doctor.checkout, ".devcontainer", rel)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	for name, data := range map[string]string{
		"devcontainer-feature.json": `{"id":"` + id + `","version":"1.0.0","name":"` + id + `"}`,
		"install.sh":                install,
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(data), 0o755); err != nil {
			return err
		}
	}
	features, _ := w.doctor.manifest["features"].(map[string]any)
	if features == nil {
		features = map[string]any{}
		w.doctor.manifest["features"] = features
	}
	features["./"+filepath.ToSlash(rel)] = map[string]any{}
	return nil
}

func (w *world) slice109RepairSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the checkout's devcontainer\.json lists the local features "([^"]*)", each in its own folder$`, func(listed string) error {
		s := w.slice109()
		for i, key := range strings.Split(listed, ", ") {
			rel := filepath.Clean(key)
			id := fmt.Sprintf("local-%d", i+1)
			if err := w.slice109LocalFeature(rel, id, "#!/bin/sh\necho "+id+"\n"); err != nil {
				return err
			}
			path, err := filepath.EvalSymlinks(filepath.Join(w.doctor.checkout, ".devcontainer", rel))
			if err != nil {
				return err
			}
			s.locals = append(s.locals, rel)
			w.dc().sets = append(w.dc().sets, devcontainerSet{kind: "file-path", id: key, path: path})
		}
		if err := w.approvalManifest(); err != nil {
			return err
		}
		return w.devcontainerWrite()
	})
	sc.Step(`^the "up" call's workspace folder held each listed local feature with the checkout's bytes$`, func() error {
		up, err := w.slice109Up()
		if err != nil {
			return err
		}
		for _, rel := range w.slice109().locals {
			for _, name := range []string{"devcontainer-feature.json", "install.sh"} {
				want, err := os.ReadFile(filepath.Join(w.doctor.checkout, ".devcontainer", rel, name))
				if err != nil {
					return err
				}
				held, err := os.ReadFile(filepath.Join(up.WorkspaceFolder, ".devcontainer", rel, name))
				if err != nil || !bytes.Equal(held, want) {
					return fmt.Errorf("the workspace folder's %s/%s is not the checkout's (%v):\n%s", rel, name, err, held)
				}
			}
		}
		return nil
	})
	sc.Step(`^the "up" call was given the product's install of Codex "([^"]*)" in a folder that no listed local feature is, holds or lies in$`, func(version string) error {
		up, err := w.slice109Up()
		if err != nil {
			return err
		}
		if len(up.LocalFeatures) != 1 {
			return fmt.Errorf("the up call was given %d local features, want the Codex install: %q", len(up.LocalFeatures), up.Argv)
		}
		feature := up.LocalFeatures[0]
		text := feature.Files["devcontainer-feature.json"] + "\x00" + feature.Files["install.sh"]
		if !strings.Contains(text, version) || !strings.Contains(text, slice109SHA) {
			return fmt.Errorf("the feature %q is not an install of Codex %s checked against its SHA-256", feature.Key, version)
		}
		for _, rel := range w.slice109().locals {
			dir := filepath.Join(up.WorkspaceFolder, ".devcontainer", rel)
			if slice109Below(dir, feature.Dir) || slice109Below(feature.Dir, dir) {
				return fmt.Errorf("the install's folder %q and the project's %q overlap", feature.Dir, dir)
			}
		}
		return nil
	})
}

// slice109Up is the run's "up" call.
func (w *world) slice109Up() (slice98Call, error) {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 || calls[0].Verb != "up" {
		return slice98Call{}, fmt.Errorf("the devcontainer CLI was never called as up (%v)\n%s", err, w.report())
	}
	return calls[0], nil
}

// slice109Below is whether path is dir or lies below it.
func slice109Below(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (w *world) slice109RepairEngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on a Node image with no global fetch and no curl requesting offline at policy version "([^"]*)" with a codex-login grant and a private account home$`, func(version string) error {
		return w.slice109CheckoutOn(version, slice109OldNodeImage)
	})
	sc.Step(`^its configuration has the local features "\./itos-container-codex" and "\./tools/itos-container-codex", each installing its own marker$`, func() error {
		for rel, marker := range map[string]string{"itos-container-codex": "marker-1", "tools/itos-container-codex": "marker-2"} {
			install := "#!/bin/sh\nset -e\nmkdir -p /usr/local/share\necho " + marker + " >/usr/local/share/" + marker + "\n"
			if err := w.slice109LocalFeature(rel, marker, install); err != nil {
				return err
			}
		}
		return w.approvalManifest()
	})
	sc.Step(`^the product is asked to approve and then runs "([^"]*)" through the devcontainer CLI$`, func(command string) error {
		argv, err := commandWords(command)
		if err != nil {
			return err
		}
		if err := w.slice109Approve(); err != nil || w.exit != 0 {
			return err
		}
		return w.slice98Product(append([]string{"run", "--"}, argv...)...)
	})
}
