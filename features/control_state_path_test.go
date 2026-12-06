package features

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

// controlPathMove holds what the person's repair step leaves behind: the entry
// at its new path, the inventory right after the move and one after each later
// inspection, which must leave the moved entry and the changed directory as they
// were.
type controlPathMove struct {
	moved string
	after map[string]string
	later []map[string]string
}

func (w *world) controlPathSteps(sc *godog.ScenarioContext) {
	sc.Step(`^both problems name the "([^"]*)" as the changed path and the "([^"]*)" as the entry to move aside$`, func(changed, repair string) error {
		f := w.control
		if f.err != nil {
			return f.err
		}
		if len(f.results) != 2 {
			return errors.New("both tracking inspections were not captured")
		}
		changedPath, repairPath := f.pathNamed(changed), f.pathNamed(repair)
		for _, r := range f.results {
			f.p.exit, f.p.stdout, f.p.stderr = r.exit, r.stdout, r.stderr
			obj, err := f.p.json()
			if err != nil {
				return err
			}
			problems, _ := obj["problems"].([]any)
			found := false
			for _, raw := range problems {
				p, _ := raw.(map[string]any)
				if p["rule"] != "approval.state.path" {
					continue
				}
				found = true
				if p["path"] != changedPath || p["field"] != "approval" {
					return fmt.Errorf("problem path = %v field = %v, want %q and approval\n%s", p["path"], p["field"], changedPath, f.p.report())
				}
				if err := pathGuidance(fmt.Sprint(p["message"]), fmt.Sprint(p["fix"]), changedPath, repairPath); err != nil {
					return fmt.Errorf("%w\n%s", err, f.p.report())
				}
			}
			if !found {
				return fmt.Errorf("missing approval.state.path\n%s", f.p.report())
			}
		}
		return nil
	})
	sc.Step(`^P invokes plain doctor, plain exact-fingerprint approve and run against the same defect$`, func() {
		f := w.control
		f.results = nil
		f.p.deadline = 8 * time.Second
		for _, args := range [][]string{{"doctor"}, {"approve", "--fingerprint", f.p.approval.fingerprint}, {"run", "--", "slice-21-workload"}} {
			var err error
			f.before, err = f.inventory()
			f.err = errors.Join(f.err, err)
			f.err = errors.Join(f.err, f.p.runEnv(f.p.doctor.cwd, f.p.env(), f.p.bin, args...))
			f.err = errors.Join(f.err, f.unchanged(), f.inspectionOnly(), f.p.approvalRecordUnchanged())
			f.results = append(f.results, doctorResult{exit: f.p.exit, stdout: f.p.stdout, stderr: f.p.stderr})
		}
	})
	sc.Step(`^each reports approval.state.path with exit 1 naming the "([^"]*)" and the "([^"]*)" without repair or engine mutation$`, func(changed, repair string) error {
		f := w.control
		if f.err != nil {
			return f.err
		}
		if len(f.results) != 3 {
			return errors.New("doctor, approve and run were not all captured")
		}
		changedPath, repairPath := f.pathNamed(changed), f.pathNamed(repair)
		for i, r := range f.results {
			if r.exit != 1 || (i == 2 && r.stdout != "") {
				return fmt.Errorf("plain inspection %d exited %d with stdout %q\n%s", i, r.exit, r.stdout, r.stderr)
			}
			prefix := "approval.state.path: "
			if i == 2 {
				prefix = "approval.state.path " + strconv.QuoteToASCII(changedPath) + ": "
			}
			found := false
			for _, line := range strings.Split(r.stderr, "\n") {
				text, ok := strings.CutPrefix(strings.TrimPrefix(line, "itos-container: "), prefix)
				if !ok {
					continue
				}
				found = true
				message, fix, ok := strings.Cut(text, "; ")
				if !ok {
					return fmt.Errorf("plain inspection %d lacks a fix: %s", i, line)
				}
				if err := pathGuidance(message, fix, changedPath, repairPath); err != nil {
					return fmt.Errorf("plain inspection %d: %w\n%s", i, err, r.stderr)
				}
			}
			if !found {
				return fmt.Errorf("plain inspection %d lacks a %q line\n%s", i, prefix, r.stderr)
			}
		}
		return nil
	})
	sc.Step(`^the fixture moves the "([^"]*)" aside and fresh P doctor and exact-fingerprint approve inspect again as JSON$`, func(repair string) {
		f := w.control
		f.results = nil
		repairPath := f.pathNamed(repair)
		moved := filepath.Join(f.home, "moved-record.json")
		if repairPath == f.fixedRoot() {
			moved = filepath.Join(f.home, ".local", "state", "itos-container.moved")
		}
		f.err = errors.Join(f.err, os.Rename(repairPath, moved))
		f.moved = &controlPathMove{moved: moved}
		var err error
		f.moved.after, err = f.inventory()
		f.err = errors.Join(f.err, err)
		for _, args := range [][]string{{"doctor", "--json"}, {"approve", "--json", "--fingerprint", f.p.approval.fingerprint}} {
			p := f.traceCommand(args...)
			p.wait()
			f.err = errors.Join(f.err, p.err)
			f.results = append(f.results, doctorResult{exit: p.exit, stdout: string(p.out.bytes()), stderr: string(p.errout.bytes())})
			var after map[string]string
			after, err = f.inventory()
			f.err = errors.Join(f.err, err)
			f.moved.later = append(f.moved.later, after)
		}
	})
	sc.Step(`^both report matching approval with exit 0 and P approval keeps its generation and bytes$`, func() error {
		f := w.control
		if f.err != nil {
			return f.err
		}
		if len(f.results) != 2 {
			return errors.New("both repaired inspections were not captured")
		}
		for _, r := range f.results {
			f.p.exit, f.p.stdout, f.p.stderr = r.exit, r.stdout, r.stderr
			if err := f.p.approvalSuccess(); err != nil {
				return err
			}
		}
		return f.p.approvalRecordUnchanged()
	})
	sc.Step(`^neither command changed the "([^"]*)" or the moved "([^"]*)"$`, func(changed, repair string) error {
		f := w.control
		if f.moved == nil {
			return errors.New("nothing was moved aside")
		}
		return errors.Join(f.err, f.keptSinceMove(f.pathNamed(changed), f.pathNamed(repair)))
	})
}

// pathNamed resolves the scenario's names to the fixture's paths.
func (f *controlFixture) pathNamed(name string) string {
	other := filepath.Join(f.workers.worlds["W"].doctor.env["XDG_STATE_HOME"], "itos-container")
	switch name {
	case "cataloged root":
		return other
	case "cataloged root's parent":
		return filepath.Dir(other)
	case "coordination directory":
		return f.coordination()
	case "cataloged root's location record":
		return filepath.Join(f.coordination(), approvalHash(other)+".json")
	case "fixed state tree":
		return f.fixedRoot()
	}
	panic("unknown path name " + name)
}

// keptSinceMove compares the moved entry and the changed directory, which moved
// with the tree when the tree is the entry, with the inventory taken right after
// the move.
func (f *controlFixture) keptSinceMove(changed, repair string) error {
	if rest, ok := strings.CutPrefix(changed, repair+string(filepath.Separator)); ok && repair == f.fixedRoot() {
		changed = filepath.Join(f.moved.moved, rest)
	}
	for _, now := range f.moved.later {
		for _, root := range []string{f.moved.moved, changed} {
			for path, value := range f.moved.after {
				if (path == root || strings.HasPrefix(path, root+string(filepath.Separator))) && now[path] != value {
					return fmt.Errorf("an inspection changed %s", path)
				}
			}
		}
	}
	return nil
}

func pathGuidance(message, fix, changed, repair string) error {
	if !strings.Contains(message, strconv.Quote(changed)) {
		return fmt.Errorf("message does not name the changed path %s: %s", strconv.Quote(changed), message)
	}
	if !strings.Contains(fix, strconv.Quote(repair)) || !strings.Contains(fix, "itos container doctor") {
		return fmt.Errorf("fix does not name the entry %s and doctor: %s", strconv.Quote(repair), fix)
	}
	if strings.Contains(fix, "itos container approve") {
		return fmt.Errorf("fix asks for approve: %s", fix)
	}
	return nil
}
