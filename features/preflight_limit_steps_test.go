package features

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

func (w *world) preflightLimitSteps(sc *godog.ScenarioContext) {
	var deadline startupDeadline
	sc.Step(`^the run assembly's startup deadline is reached before its timer reports it, with interrupt "([^"]*)"$`, func(signal string) error {
		return w.runReachedDeadline(signal, &deadline)
	})
	sc.Step(`^run exits (\d+) with "([^"]*)" and starts no observation, snapshot or launch$`, deadline.refused)
	var pin stalledCheckoutPin
	sc.Step(`^the run assembly's checkout pin does not return within its call limit$`, func() error {
		return w.runStalledPin("", &pin)
	})
	sc.Step(`^the run assembly's checkout pin returns as its deadline passes, before any timer reports it$`, func() error {
		return w.runStalledPin("late", &pin)
	})
	sc.Step(`^run exits (\d+) with "([^"]*)" and launches nothing from that late pin$`, pin.discarded)
	sc.Step(`^run exits (\d+) naming the "([^"]*)" that ran out of time and launches nothing$`, pin.timedOut)
	sc.Step(`^the checkout is released once that pin returns$`, pin.releasedLate)
	sc.Step(`^the checkout's devcontainer\.json lists its own claude-code feature$`, w.projectListsClaudeFeature)
	sc.Step(`^no call to the devcontainer CLI added a feature$`, w.noFeatureAdded)
	sc.Step(`^the engine behind those sessions now speaks only an unusable API$`, w.engineAPIUnusable)
	sc.Step(`^status and stop refuse that engine and change nothing$`, w.statusRefusesTheEngine)
	sc.Step(`^the proxy image inspection fails in the engine$`, func() error {
		return w.egressScript(func(a *localEgressAPI) error { a.proxyStatus = 500; return nil })
	})
	// An engine read that never ends takes its whole ten second limit, longer
	// than the general run step waits.
	sc.Step(`^run waits out the engine read it cannot finish$`, func() error {
		w.runFixture()
		return w.runPreflightProcess(w.env(), "run", "--", "fixture-workload")
	})
	sc.Step(`^run reports the call timeout of the "([^"]*)" after its last engine read, of "([^"]*)"$`, w.engineReadTimedOut)
	sc.Step(`^run is held at image inspection while "([^"]*)"$`, w.runHeldAtImage)
}

// runHeldAtImage starts run, changes the host state once run has read its
// approval and reached the image, and lets it go on to select that approval.
func (w *world) runHeldAtImage(change string) error {
	apply := map[string]func() error{
		"the approval record becomes readable by others": func() error { return os.Chmod(w.approval.record, 0644) },
		"a state location inside the checkout is registered": func() error {
			catalog := filepath.Join(w.doctor.env["SLICE_21_ACCOUNT_HOME"], ".local/state/itos-container/coordination")
			inside := filepath.Join(w.doctor.checkout, "state", "itos-container")
			if err := os.MkdirAll(inside, 0700); err != nil {
				return err
			}
			binding, err := controlBinding(inside, w.doctor.env["SLICE_21_ACCOUNT_HOME"], true)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(catalog, approvalHash(inside)+".json"), approvalJSON(binding), 0600)
		},
	}[change]
	if apply == nil {
		return fmt.Errorf("unknown change %q", change)
	}
	if err := w.seedControlLocations(); err != nil {
		return err
	}
	engine := w.doctor.engine
	engine.mu.Lock()
	engine.paused = true
	engine.mu.Unlock()
	w.runFixture()
	done := make(chan error, 1)
	go func() { done <- w.runPreflightProcess(w.env(), "run", "--", "fixture-workload") }()
	select {
	case err := <-done:
		return errors.Join(errors.New("run ended before it inspected the image"), err)
	case <-engine.reached:
		err := apply()
		engine.unpause()
		return errors.Join(err, <-done)
	case <-time.After(8 * time.Second):
		engine.unpause()
		return errors.Join(errors.New("run never inspected the image"), <-done)
	}
}

// engineReadTimedOut holds run's diagnostic to the operation that ran out of
// time, and the engine journal to that read being the one left waiting.
func (w *world) engineReadTimedOut(operation, read string) error {
	want := `run.call-timeout "": owned run could not be completed; operation ` + operation + "\n"
	if !strings.HasSuffix(w.stderr, want) || w.stdout != "" {
		return fmt.Errorf("want the diagnostic %q\nstdout %s\nstderr %s", want, w.stdout, w.stderr)
	}
	journal := w.doctor.engine.requests()
	if len(journal) == 0 {
		return fmt.Errorf("run never reached the engine")
	}
	last := doctorRequestPath(journal[len(journal)-1].Path)
	matched, err := path.Match(read, last)
	if err != nil || !matched {
		return fmt.Errorf("the last engine read was %s, not %s", last, read)
	}
	return nil
}

// projectListsClaudeFeature has the checkout choose its own Claude Code feature.
func (w *world) projectListsClaudeFeature() error {
	w.doctor.manifest["features"] = map[string]any{"ghcr.io/anthropics/devcontainer-features/claude-code:2": map[string]any{}}
	if err := w.approvalManifest(); err != nil {
		return err
	}
	return w.devcontainerWrite()
}

func (w *world) noFeatureAdded() error {
	calls, err := w.slice98Calls()
	if err != nil {
		return err
	}
	if len(calls) == 0 {
		return errors.New("the devcontainer CLI was never called")
	}
	for _, call := range calls {
		if strings.Contains(fmt.Sprint(call), "--additional-features") {
			return fmt.Errorf("the product added a feature: %v", call)
		}
	}
	return nil
}

// engineAPIUnusable replaces the daemon behind the seeded sessions' endpoint with
// one too old to speak to.
func (w *world) engineAPIUnusable() error {
	engine := w.doctor.engine
	engine.mu.Lock()
	defer engine.mu.Unlock()
	engine.version["ApiVersion"], engine.version["MinAPIVersion"] = "1.20", "1.12"
	w.doctor.api = "1.20"
	return nil
}

func (w *world) statusRefusesTheEngine() error {
	results := w.egressFixture().results
	if len(results) != 2 {
		return fmt.Errorf("want one status and one stop, got %d results", len(results))
	}
	for _, r := range results {
		if r.result.exit == 0 {
			return fmt.Errorf("the engine was accepted\n%s", egressStopText(r))
		}
		for _, request := range r.journal {
			if request.Method != http.MethodGet && request.Method != http.MethodHead {
				return fmt.Errorf("%s changed an engine resource: %+v", r.command, request)
			}
		}
	}
	return nil
}

// startupDeadline is what the command assembly reported.
type startupDeadline struct {
	Exit, Observations, Snapshots int
	Stdout, Stderr                string
	Launched                      bool
}

// runReachedDeadline runs run's assembly with a context whose deadline has passed
// although no cancellation has arrived, as a late timer leaves it.
func (w *world) runReachedDeadline(signal string, observed *startupDeadline) error {
	bin, err := w.sessionProbeBinary()
	if err != nil {
		return err
	}
	output := filepath.Join(w.dir, "t121-deadline.json")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	args := []string{"-test.run=^TestStartupDeadlineContractProbe$", "-test.count=1"}
	if cover := w.coverageDir(); cover != "" {
		args = append(args, "-test.gocoverdir="+cover)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(w.coverageEnv(os.Environ()), "T121_DEADLINE_OUTPUT="+output, "T121_DEADLINE_SIGNAL="+signal)
	if transcript, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("deadline contract: %w\n%s", err, transcript)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, observed)
}

func (o *startupDeadline) refused(exit int, rule string) error {
	if o.Exit != exit || !strings.Contains(o.Stderr, rule) || o.Stdout != "" || o.Observations != 0 || o.Snapshots != 0 || o.Launched {
		return fmt.Errorf("want exit %d and %s with no effect: %+v", exit, rule, *o)
	}
	return nil
}

// stalledCheckoutPin is what the command assembly reported.
type stalledCheckoutPin struct {
	Exit               int
	Stdout, Stderr     string
	Released, Launched bool
}

// runStalledPin runs run's assembly over this checkout with a pin that returns
// only after run has given up on it, or in "late" mode just as time runs out.
func (w *world) runStalledPin(mode string, observed *stalledCheckoutPin) error {
	bin, err := w.sessionProbeBinary()
	if err != nil {
		return err
	}
	output := filepath.Join(w.dir, "t121-pin.json")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := []string{"-test.run=^TestStalledCheckoutPinContractProbe$", "-test.count=1"}
	if cover := w.coverageDir(); cover != "" {
		args = append(args, "-test.gocoverdir="+cover)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = w.doctor.cwd
	cmd.Env = append(w.coverageEnv(w.env()), "T121_PIN_OUTPUT="+output, "T121_PIN_MODE="+mode)
	if transcript, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("stalled pin contract: %w\n%s", err, transcript)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, observed)
}

func (o *stalledCheckoutPin) timedOut(exit int, operation string) error {
	want := `run.call-timeout "": owned run could not be completed; operation ` + operation + "\n"
	if o.Exit != exit || !strings.HasSuffix(o.Stderr, want) || o.Stdout != "" || o.Launched {
		return fmt.Errorf("want exit %d and %q with no launch: %+v", exit, want, *o)
	}
	return nil
}

func (o *stalledCheckoutPin) discarded(exit int, rule string) error {
	if o.Exit != exit || !strings.Contains(o.Stderr, rule) || o.Stdout != "" || o.Launched {
		return fmt.Errorf("want exit %d and %s with no launch: %+v", exit, rule, *o)
	}
	return nil
}

func (o *stalledCheckoutPin) releasedLate() error {
	if !o.Released {
		return fmt.Errorf("the late pin was never released: %+v", *o)
	}
	return nil
}
