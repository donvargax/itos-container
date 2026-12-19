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

// slice118Needles are what of the synthetic login must appear nowhere.
func (w *world) slice118Needles() []string {
	return []string{w.slice118().access, w.slice118().refresh}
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

	sc.Step(`^the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings\.json$`, w.slice118Directory)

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

	sc.Step(`^the "up" call was given the product's install of Antigravity CLI "([^"]*)" with that release archive's SHA-256, below its workspace folder's "([^"]*)"$`, func(version, folder string) error {
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 || calls[0].Verb != "up" {
			return fmt.Errorf("the devcontainer CLI was never called as up (%v)\n%s", err, w.report())
		}
		up := calls[0]
		if len(up.LocalFeatures) != 1 {
			return fmt.Errorf("the up call was given %d local features, want the product's install alone: %q", len(up.LocalFeatures), up.Argv)
		}
		below := filepath.ToSlash(filepath.Join(up.WorkspaceFolder, folder)) + "/"
		for _, feature := range up.LocalFeatures {
			path, files := filepath.ToSlash(feature.Dir), feature.Files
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
}
