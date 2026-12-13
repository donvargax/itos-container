package features

// slice-108's real-engine row (harness-home.feature ID-TURN-08): two runs with the real devcontainer
// CLI and the host's Docker, each naming the session home, the checkout itself and the temporary
// directory with --mount and the session home as CLAUDE_CONFIG_DIR with --env. The command writes
// and reads synthetic files; no harness or account is involved. CI-only, by dispatch.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) slice108EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on the native engine requesting offline at policy version "([^"]*)"$`, func(version string) error {
		if err := w.devcontainerEngineCheckout(); err != nil {
			return err
		}
		policy := "version: " + version + "\nmanifest: .devcontainer/devcontainer.json\nnetwork:\n  mode: offline\n"
		return os.WriteFile(filepath.Join(w.doctor.checkout, "itos-container.yaml"), []byte(policy), 0o600)
	})
	sc.Step(`^synthetic caller directories ("[^"]*"(?: and "[^"]*")*) exist beside the checkout$`, func(list string) error {
		for _, m := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(list, -1) {
			path := filepath.Join(filepath.Dir(w.slice108Root()), m[1])
			if err := os.Mkdir(path, 0o700); err != nil {
				return err
			}
			w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(path) })
			w.slice108().dirs[m[1]] = path
		}
		return nil
	})
	sc.Step(`^run's own environment holds "([^"]*)" as the path of "([^"]*)"$`, func(name, dir string) error {
		w.slice108().values[name] = w.slice108().dirs[dir]
		return nil
	})
	sc.Step(`^the product runs "(.*)" with "([^"]*)"$`, func(command, flags string) error {
		s := w.slice108()
		if !s.approve {
			if err := w.slice98Approved(); err != nil {
				return err
			}
			s.approve = true
		}
		words, err := commandWords(w.slice108Text(command))
		if err != nil {
			return err
		}
		options, err := commandWords(w.slice108Text(flags))
		if err != nil {
			return err
		}
		args := append(append([]string{"run"}, options...), "--")
		if err := w.slice98Product(append(args, words...)...); err != nil {
			return err
		}
		s.runs = append(s.runs, slice108Run{w.exit, w.stderr})
		s.outputs = append(s.outputs, w.stdout)
		return nil
	})
	sc.Step(`^the second run printed "([^"]*)"$`, func(text string) error {
		s := w.slice108()
		if len(s.outputs) != 2 || strings.TrimSpace(s.outputs[1]) != text {
			return fmt.Errorf("the runs printed %q, want the second to print %q\n%s", s.outputs, text, w.report())
		}
		return nil
	})
	sc.Step(`^"([^"]*)" on the host holds "([^"]*)" with the checkout's absolute path and "([^"]*)" with "([^"]*)"$`, func(dir, where, session, text string) error {
		if got := w.slice108Read(dir, where); got != w.slice108Root() {
			return fmt.Errorf("%s holds %q, want the checkout's path %q", where, got, w.slice108Root())
		}
		if got := w.slice108Read(dir, session); got != text {
			return fmt.Errorf("%s holds %q, want %q", session, got, text)
		}
		return nil
	})
	sc.Step(`^"([^"]*)" on the host holds "([^"]*)"$`, func(dir, name string) error {
		if _, err := os.Stat(filepath.Join(w.slice108().dirs[dir], name)); err != nil {
			return fmt.Errorf("%s on the host holds no %s: %w", dir, name, err)
		}
		return nil
	})
	sc.Step(`^the second run asked for no approval$`, func() error {
		runs := w.slice108().runs
		if len(runs) != 2 {
			return fmt.Errorf("the row ran the product %d times, want 2", len(runs))
		}
		for i, r := range runs {
			if r.exit != 0 || strings.Contains(r.stderr, "needs approval") {
				return fmt.Errorf("run %d exited %d\n%s", i+1, r.exit, r.stderr)
			}
		}
		return nil
	})
	sc.Step(`^no container, no network carries either run's label$`, w.slice106NothingLeft)
}

// slice108Read is a file of a caller directory on the host, without its final newline.
func (w *world) slice108Read(dir, name string) string {
	data, _ := os.ReadFile(filepath.Join(w.slice108().dirs[dir], name))
	return strings.TrimSuffix(string(data), "\n")
}
