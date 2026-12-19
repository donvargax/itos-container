package features

// slice-100's real-engine rows (credentials-run.feature ID-CREDRUN-25, harness-home.feature
// ID-HOME-39): the real pinned devcontainer CLI and the host's Docker, in the CI engine tier. The
// project's image is node:22-bookworm-slim, which the claude-code feature needs to install on, and the
// approval is the person's, at a terminal that answers yes. The token is a synthetic one the row writes
// to a private source file; a row that cannot pull the image fails in its setup, which is neither red
// evidence nor a pass.

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

const slice100Image = "node:22-bookworm-slim"

var slice100Version = regexp.MustCompile(`(?m)^[0-9]+\.[0-9]+\.[0-9]+ \(Claude Code\)$`)

// slice100Engine is a real-engine row's state: the synthetic token, what the engine showed while the
// workload ran, and what the product's approval printed.
type slice100Engine struct {
	token    string
	approved string
	seen     []string // the raw inspect of the workload's container and of each image the CLI built
}

func (w *world) slice100Real() *slice100Engine {
	if w.slice100().engine == nil {
		w.slice100().engine = &slice100Engine{}
	}
	return w.slice100().engine
}

func (w *world) slice100EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on a Node image requesting open at policy version "([^"]*)" with a claude-token grant$`, w.slice100Checkout)
	sc.Step(`^the product runs the probe that prints the SHA-256 of "([A-Z][A-Z0-9_]*)" through the devcontainer CLI$`, func(name string) error {
		return w.slice100Run(`while [ ! -e go ]; do sleep 0.1; done` + "\n" + `echo "token:$(printf %s "$` + name + `" | sha256sum | cut -d' ' -f1)"`)
	})
	sc.Step(`^the product runs the Claude Code version check through the devcontainer CLI$`, func() error {
		return w.slice100Run(`while [ ! -e go ]; do sleep 0.1; done` + "\n" + `exec claude --version`)
	})
	sc.Step(`^the probe printed the SHA-256 of the source's token without its final newlines$`, func() error {
		want := "token:" + slice100SHA(w.slice100Real().token)
		if !slice98Lines(w.stdout)[want] {
			return fmt.Errorf("the probe's report lacks the line %q\n%s", want, w.report())
		}
		return nil
	})
	sc.Step(`^no image the CLI built, no label and no inspect of the container held the token$`, func() error {
		r := w.slice100Real()
		if len(r.seen) == 0 {
			return fmt.Errorf("the row saw no inspect to scan")
		}
		for _, text := range append(r.seen, w.stdout, w.stderr) {
			if slice100Holds(text, r.token) != "" {
				return fmt.Errorf("the token is in what the engine or the CLI showed")
			}
		}
		return nil
	})
	sc.Step(`^the approval's output held no byte of the token$`, func() error {
		r := w.slice100Real()
		if r.approved == "" || slice100Holds(r.approved, r.token) != "" {
			return fmt.Errorf("the approval's output was empty or held the token")
		}
		return nil
	})
	sc.Step(`^the command printed a version of Claude Code$`, func() error {
		if err := w.exitsWith(0); err != nil {
			return err
		}
		if !slice100Version.MatchString(w.stdout) {
			return fmt.Errorf("the output holds no \"<version> (Claude Code)\" line\n%s", w.report())
		}
		return nil
	})
}

// slice100Checkout is the engine checkout with a Node image, an open policy and a claude-token grant
// whose source holds a synthetic token that ends with a newline.
func (w *world) slice100Checkout(version string) error {
	if err := w.devcontainerEngineCheckout(); err != nil {
		return err
	}
	d := w.doctor
	if err := w.slice100Pull(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "itos-container-s100-")
	if err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() { _ = os.RemoveAll(dir) })
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	r := w.slice100Real()
	r.token = fmt.Sprintf("itos-synthetic-credential-%x", random)
	source := filepath.Join(dir, "claude-token")
	if err := os.WriteFile(source, []byte(r.token+"\n"), 0o600); err != nil {
		return err
	}
	policy := "version: " + version + "\nmanifest: .devcontainer/devcontainer.json\nnetwork:\n  mode: open\ncredentials:\n  - kind: claude-token\n    source: " + source + "\n"
	if err := os.WriteFile(filepath.Join(d.checkout, "itos-container.yaml"), []byte(policy), 0o600); err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() { w.slice98RemoveContainers(slice100Image, d.imageID) })
	d.image = slice100Image
	d.manifest["image"] = slice100Image
	return w.approvalManifest()
}

// slice100Pull pulls the Node image through the engine and waits for its end.
func (w *world) slice100Pull() error { return w.slice100PullImage(slice100Image) }

// slice100PullImage pulls a public image named as repository:tag or repository:tag@digest.
func (w *world) slice100PullImage(image string) error {
	name, digest, pinned := strings.Cut(image, "@")
	repository, tag, _ := strings.Cut(name, ":")
	if pinned {
		tag = digest
	}
	response, err := w.doctor.real.client.Post("http://engine/images/create?fromImage="+repository+"&tag="+tag, "application/json", nil)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		return err
	}
	if response.StatusCode != 200 {
		return fmt.Errorf("pulling %s: HTTP %d", image, response.StatusCode)
	}
	return nil
}

// slice100Run approves through the product, runs the script in the workload, reads the workload's
// container and every image the CLI built from outside while the script waits for the file "go", then
// releases it.
func (w *world) slice100Run(script string) error {
	if err := w.slice98Person(); err != nil {
		return err
	}
	if w.slice117Refused() {
		return nil
	}
	if w.exit != 0 {
		return fmt.Errorf("the person's approval failed\n%s", w.report())
	}
	r := w.slice100Real()
	r.approved = w.stdout + "\n" + w.stderr
	p, err := w.slice98Start("run", "--", "sh", "-c", script)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(15 * time.Minute)
	for {
		select {
		case <-p.done:
			w.slice98Finish(p)
			return fmt.Errorf("the run ended before its container could be inspected\n%s", w.report())
		default:
		}
		ids, err := w.slice98Labeled()
		if err != nil {
			p.cancel()
			return err
		}
		if len(ids) == 1 {
			if raw, err := w.slice100Raw("/containers/" + ids[0] + "/json"); err == nil {
				r.seen = append(r.seen, raw)
				break
			}
		}
		if time.Now().After(deadline) {
			p.cancel()
			return fmt.Errorf("no container carried the run's label within 15 minutes")
		}
		time.Sleep(500 * time.Millisecond)
	}
	images, err := w.slice98Images()
	if err != nil {
		p.cancel()
		return err
	}
	for name, id := range images {
		if !strings.HasPrefix(name, "vsc-") {
			continue
		}
		for _, path := range []string{"/images/" + url.PathEscape(id) + "/json", "/images/" + url.PathEscape(id) + "/history"} {
			if raw, err := w.slice100Raw(path); err == nil {
				r.seen = append(r.seen, raw)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(w.doctor.checkout, "go"), nil, 0o600); err != nil {
		p.cancel()
		return err
	}
	w.slice98Finish(p)
	return nil
}

// slice100Raw is an engine answer as text.
func (w *world) slice100Raw(path string) (string, error) {
	response, err := w.doctor.real.client.Get("http://engine" + path)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil || response.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d %v", response.StatusCode, err)
	}
	return string(data), nil
}
