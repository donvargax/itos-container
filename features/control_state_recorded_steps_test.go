package features

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

// A session an earlier version of the launcher registered, and never completed,
// is left as the location it enrolled and the admission it wrote. No command of
// this version writes either for a run, so the fixture writes both itself.
func (f *controlFixture) recordSession(complete bool) error {
	w := f.workers.worlds["W"]
	root := filepath.Dir(filepath.Dir(filepath.Dir(w.approval.record)))
	// The account's own binding comes first: a catalog without it is refused.
	for _, location := range []string{f.fixedRoot(), root} {
		if _, err := f.seedBinding(location); err != nil {
			return err
		}
	}
	uid, checkout, id := w.approval.uid, w.doctor.checkout, strings.Repeat("a", 64)
	key := func(value string) string {
		return fmt.Sprintf("%x", sha256.Sum256([]byte("itos-container/session-index/v1\x00"+uid+"\x00"+value)))
	}
	index := key(checkout)
	data, err := json.Marshal(map[string]any{"schema": 1, "root": checkout, "id": id,
		"intent": "intents/" + index + "/" + strings.Repeat("1", 64) + ".json", "complete": complete})
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "admission")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, key(index+"/"+id)+".json"), data, 0600)
}

func (w *world) controlRecordedSteps(sc *godog.ScenarioContext) {
	exposed := func() error {
		f := w.control
		return errors.Join(f.err, f.p.approvalProblem("approval.state.exposed", 1, ""), f.p.approvalCandidate())
	}
	sc.Step(`^an earlier version of the launcher recorded a session of W that never completed$`, func() error {
		return w.control.recordSession(false)
	})
	sc.Step(`^a fresh P doctor inspects that location in "([^"]*)"$`, func(format string) { w.control.inspect("doctor", format) })
	sc.Step(`^P approve receives its independently calculated exact fingerprint in "([^"]*)"$`, func(format string) { w.control.inspect("approve", format) })
	sc.Step(`^P reports approval.state.exposed with exit 1 instead of usable approval$`, exposed)
	sc.Step(`^a fresh P doctor selects a missing safe textual-prefix state root while that session stays recorded$`, func() { w.control.safeDoctor() })
	sc.Step(`^the recorded session is completed and the person approves P at a terminal$`, func() {
		f := w.control
		f.err = errors.Join(f.err, f.recordSession(true))
		f.approveAsPerson()
	})
	sc.Step(`^P publishes the approval$`, func() error {
		f := w.control
		return errors.Join(f.err, f.p.approvalConsented())
	})
	sc.Step(`^doctor reports missing approval with exit 0 and leaves that safe location uncreated$`, func() error {
		f := w.control
		if err := errors.Join(f.err, f.p.exitsWith(0), f.p.approvalStatus("missing"), f.unchanged()); err != nil {
			return err
		}
		selected := filepath.Join(f.p.doctor.env["XDG_STATE_HOME"], "itos-container") + string(filepath.Separator)
		for path := range f.before {
			if strings.HasPrefix(path, selected) {
				return errors.New("safe control was not a missing selected tree")
			}
		}
		return nil
	})
	sc.Step(`^a fresh P run inspects that location$`, func() {
		f := w.control
		var err error
		f.before, err = f.inventory()
		f.err = errors.Join(f.err, err)
		f.p.deadline = 8 * time.Second
		f.err = errors.Join(f.err, f.p.runEnv(f.p.doctor.cwd, f.p.env(), f.p.bin, "run", "--", "slice-21-workload"))
	})
	sc.Step(`^P run reports approval.state.exposed with exit 1 without requesting reapproval$`, func() error {
		f := w.control
		if err := errors.Join(f.err, f.p.runProblem("approval.state.exposed", 1, "")); err != nil {
			return err
		}
		if strings.Contains(f.p.stderr, "run.approval-") || strings.Contains(f.p.stderr, "itos container approve") {
			return errors.New("run reported exposed control state as an approval problem and asked for approval: " + f.p.stderr)
		}
		return nil
	})
	sc.Step(`^fresh approval processes use distinct XDG state homes and different child HOME values beside that recorded session$`, func() {
		f := w.control
		p := f.p
		for _, project := range []*world{p, f.workers.worlds["W"]} {
			f.p = project
			f.tracedApproval()
			f.results = append(f.results, doctorResult{exit: project.exit, stdout: project.stdout, stderr: project.stderr})
		}
		f.p = p
	})
}
