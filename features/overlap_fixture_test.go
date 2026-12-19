package features

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type overlapFixture struct {
	worlds  map[string]*world
	engines map[string]*overlapEngine
	native  bool

	runs []*overlapRun

	// the two race processes, whichever won

	rendezvous *overlapRendezvous
	gate       chan struct{}
	drainBound time.Duration // zero means overlapDrainBound
	first      *overlapRun
	firstName  string
}

// How long a covered fixture waits for its controllers to drain after the
// assertions. A healthy drain returns when its last controller joins, so this
// only lengthens the wait on a hung one. Once waitRun returns, the product's
// teardown takes 30 s, then
// the controller exits and Go exports its counters; this adds five seconds for
// that, which is also the 'stale controller exits' wait's 35 s. A timeout means
// a stuck controller: diagnose it, never raise this again.
const overlapDrainBound = 35 * time.Second

type overlapRun struct {
	w       *world
	engine  *overlapEngine
	process *recoveryProcess

	marker, id, token, worker, record, intent string
	owned, public, snapshot                   sessionRecord
	paused                                    bool
}

func (r *overlapRun) ended() bool {
	if r.process == nil {
		return true
	}
	select {
	case <-r.process.done:
		return true
	default:
		return false
	}
}

func (r *overlapRun) discover() {
	if r.engine != nil {
		for _, q := range r.engine.journal() {
			if q.method == "POST" && q.path == "/containers/create" && q.pid == r.pid() {
				r.token = q.token
				r.worker = approvalHash(map[string]any{"slice-16-worker": r.token})
			}
		}
	} else if r.w.offline != nil {
		a := r.w.offline.api
		a.mu.Lock()
		for _, q := range a.requests {
			if q.Method == "POST" && q.Path == "/containers/create" {
				cmd, _ := q.Body["Cmd"].([]any)
				if len(cmd) == 2 && cmd[1] == r.marker {
					r.token, _ = object(q.Body["Labels"])["io.itos-container.intent"].(string)
				}
			}
		}
		for id, identity := range a.identities {
			if identity["Name"] == "/itos-container-"+r.token {
				r.worker = id
			}
		}
		a.mu.Unlock()
	}
	root := filepath.Join(r.w.doctor.env["XDG_STATE_HOME"], "itos-container", "sessions", r.w.recoveryIndexKey())
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		path := filepath.Join(root, e.Name(), "record.json")
		data, _ := os.ReadFile(path)
		var record map[string]any
		if json.Unmarshal(data, &record) != nil {
			continue
		}
		ref, _ := record["intent"].(string)
		if (r.token != "" && strings.HasSuffix(ref, "/"+r.token+".json")) || (r.token == "" && r.paused && len(entries) == 1) {
			r.id, r.record, r.intent = e.Name(), path, filepath.Join(r.w.doctor.env["XDG_STATE_HOME"], "itos-container", ref)
			if r.token == "" {
				r.token = strings.TrimSuffix(filepath.Base(ref), ".json")
			}
		}
	}
}

func (r *overlapRun) pid() int {
	if r.process == nil {
		return -1
	}
	data, _ := os.ReadFile(r.process.pid)
	n, _ := strconv.Atoi(string(data))
	return n
}

func (r *overlapRun) capture() error {
	r.discover()
	var err error
	r.public, err = sessionReadRecord(r.record)
	if err != nil {
		return err
	}
	r.owned, err = sessionReadRecord(r.intent)
	if err != nil {
		return err
	}
	r.snapshot, err = sessionReadRecord(r.w.sessionSnapshotPath())
	return err
}

func (w *world) closeOverlap() error {
	f := w.overlap
	if f == nil {
		return nil
	}
	if f.rendezvous != nil {
		f.rendezvous.open()
	}
	if f.gate != nil {
		select {
		case <-f.gate:
		default:
			close(f.gate)
		}
	}
	var err error
	if !f.native && w.coverageDir() != "" {
		err = f.finishLocalWorkloads()
	}
	for _, p := range f.worlds {
		err = errors.Join(err, p.closeRecoveryNative(), p.closeOfflineRuntime(), p.closeSession())
		p.closeDoctor()
	}
	seen := map[*overlapEngine]bool{}
	for _, a := range f.engines {
		if !seen[a] {
			seen[a] = true
			a.close()
		}
	}
	return err
}

// Called only after a covered scenario's assertions. Complete the existing
// simulated workloads so their controllers can export measured counters on
// normal exit. Plain worlds retain cancellation and joining without waiting for
// product teardown that has no counters to export. Forced cleanup
// still joins every process if the bounded coverage drain fails.
func (f *overlapFixture) finishLocalWorkloads() error {
	var draining []*overlapRun
	for _, r := range f.runs {
		if r.ended() {
			continue
		}
		r.engine.mu.Lock()
		worker := r.engine.workers[r.worker]
		if worker != nil && !worker.removed && object(worker.value["State"])["Running"] == true {
			worker.exit()
			draining = append(draining, r)
		}
		r.engine.mu.Unlock()
	}
	bound := f.drainBound
	if bound == 0 {
		bound = overlapDrainBound
	}
	return overlapAwait("local controllers drain after assertions", bound, func() bool {
		for _, r := range draining {
			if !r.ended() {
				return false
			}
		}
		return true
	})
}
