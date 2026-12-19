package features

// slice-117's real-engine rows (harness-home.feature ID-PI-05, credentials-run.feature ID-PI-06 and
// 07): the real pinned devcontainer CLI and the host's Docker, in the CI engine tier, on a Node image
// whose configuration installs no pi. The login is synthetic and the model is testdata/pi/model.js on
// the container's loopback. A row that cannot pull the image fails in its setup, which is neither red
// evidence nor a pass.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

const (
	slice117Prompt = "itos-synthetic-pi-prompt"
	slice117Reply  = "itos-synthetic-pi-reply"
)

// slice117Probe lists what of pi's folder the workload sees, then saves the new login in place.
const slice117Probe = `while [ ! -e go ]; do sleep 0.1; done
dir="$PI_CODING_AGENT_DIR"
echo "login:$(sha256sum "$dir/auth.json" | cut -d' ' -f1)"
if grep -rqs -e itos-synthetic-pi-settings -e itos-synthetic-pi-session "$dir" "$HOME" /tmp /run/itos-container; then echo "host-files:present"; else echo "host-files:absent"; fi
cat new-login > "$dir/auth.json"`

// slice117Engine is a real-engine row's host state before the run.
type slice117Engine struct {
	login, replacement []byte
}

func (w *world) slice117EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on a Node image requesting offline at policy version "([^"]*)" with a pi-login grant$`, w.slice117Checkout)
	sc.Step(`^the product runs pi -p with a synthetic prompt against a fake model in the container through the devcontainer CLI$`, func() error {
		model, err := os.ReadFile(filepath.Join("testdata", "pi", "model.js"))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(w.doctor.checkout, "model.js"), model, 0o600); err != nil {
			return err
		}
		return w.slice117Run("run", "--", "sh", "-c", `exec node model.js "$@"`, "pi-model", slice117Prompt, slice117Reply)
	})
	sc.Step(`^the fake model received that prompt, authorized by the key of the synthetic login$`, func() error {
		data, err := os.ReadFile(filepath.Join(w.doctor.checkout, "model-seen.json"))
		if err != nil {
			return fmt.Errorf("the fake model received no request: %w\n%s", err, w.report())
		}
		var seen struct{ Authorization, Body string }
		if err := json.Unmarshal(data, &seen); err != nil {
			return err
		}
		if seen.Authorization != "Bearer "+w.slice117().keys[0] || !strings.Contains(seen.Body, slice117Prompt) {
			return fmt.Errorf("the fake model's request held the prompt %v and the login's key %v", strings.Contains(seen.Body, slice117Prompt), seen.Authorization == "Bearer "+w.slice117().keys[0])
		}
		return nil
	})
	sc.Step(`^run's standard output was the fake model's reply$`, func() error {
		if err := w.exitsWith(0); err != nil {
			return err
		}
		if got := strings.TrimRight(w.stdout, "\r\n"); got != slice117Reply {
			return fmt.Errorf("run's standard output is %q, want %q\n%s", got, slice117Reply, w.report())
		}
		return nil
	})
	sc.Step(`^the product runs a probe that lists pi's agent folder and rewrites the login in place through the devcontainer CLI$`, func() error {
		p := w.slice117()
		key, err := slice117Key()
		if err != nil {
			return err
		}
		p.keys = append(p.keys, key)
		p.engine.replacement = slice117Auth(key)
		if err := os.WriteFile(filepath.Join(w.doctor.checkout, "new-login"), p.engine.replacement, 0o600); err != nil {
			return err
		}
		return w.slice100Run(slice117Probe)
	})
	sc.Step(`^the probe found the synthetic login and neither the host's pi settings nor its session$`, func() error {
		lines := slice98Lines(w.stdout)
		for _, want := range []string{fmt.Sprintf("login:%x", sha256.Sum256(w.slice117().engine.login)), "host-files:absent"} {
			if !lines[want] {
				return fmt.Errorf("the probe's report lacks the line %q\n%s", want, w.report())
			}
		}
		return nil
	})
	sc.Step(`^the host's login file holds the rewritten bytes and is still the same file with mode 0600$`, func() error {
		p := w.slice117()
		info, err := os.Lstat(p.login)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p.login)
		if err != nil {
			return err
		}
		if string(data) != string(p.engine.replacement) || info.Mode().Perm() != 0o600 || !os.SameFile(info, p.before[p.login].info) {
			return fmt.Errorf("the host's login file was not rewritten in place with mode 0600\n%s", w.report())
		}
		return nil
	})
	sc.Step(`^the host's pi folder holds no other change$`, func() error {
		p := w.slice117()
		return p.unchanged(p.login)
	})
	sc.Step(`^no image the CLI built, no label and no inspect of the container held a byte of either login$`, func() error {
		seen := w.slice100Real().seen
		if len(seen) == 0 {
			return fmt.Errorf("the row saw no inspect to scan")
		}
		if slice100Holds(strings.Join(seen, "\x00"), w.slice117().keys...) != "" {
			return fmt.Errorf("a login is in what the engine showed")
		}
		return nil
	})
}

// slice117Checkout is the engine checkout with a Node image, an offline policy and a pi-login grant
// whose source is a synthetic agent folder of pi's own layout.
func (w *world) slice117Checkout(version string) error {
	if err := w.devcontainerEngineCheckout(); err != nil {
		return err
	}
	d := w.doctor
	if err := w.slice100Pull(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "itos-container-s117-")
	if err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() { _ = os.RemoveAll(dir) })
	if err := w.slice117Folder(filepath.Join(dir, "agent")); err != nil {
		return err
	}
	p := w.slice117()
	if p.engine.login, err = os.ReadFile(p.login); err != nil {
		return err
	}
	if p.before, err = p.snapshot(); err != nil {
		return err
	}
	policy := "version: " + version + "\nmanifest: .devcontainer/devcontainer.json\nnetwork:\n  mode: offline\ncredentials:\n  - kind: pi-login\n    source: " + p.login + "\n"
	if err := os.WriteFile(filepath.Join(d.checkout, "itos-container.yaml"), []byte(policy), 0o600); err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() { w.slice98RemoveContainers(slice100Image, d.imageID) })
	d.image = slice100Image
	d.manifest["image"] = slice100Image
	return w.approvalManifest()
}

// slice117Run approves as the person does and runs the product, on the row's own image. A product
// that refuses the kind leaves its refusal for the Then.
func (w *world) slice117Run(args ...string) error {
	if err := w.slice98Person(); err != nil {
		return err
	}
	switch {
	case w.slice117Refused():
		return nil
	case w.exit != 0:
		return fmt.Errorf("the person's approval failed\n%s", w.report())
	}
	return w.slice98Product(args...)
}
