package features

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

type recoveryNative struct {
	mode, id, worker string
	second           *world
	processes        []*recoveryProcess
}

type recoveryProcess struct {
	cmd                                 *exec.Cmd
	cancel                              context.CancelFunc
	done                                chan struct{}
	out, errout                         offlineBuffer
	exit                                int
	err                                 error
	journal, pid                        string
	started, finished                   time.Time
	coverageSource, coverageDestination string
}

func (w *world) recoveryStart(args ...string) *recoveryProcess {
	return w.recoveryStartWithin(120*time.Second, args...)
}

func (w *world) recoveryStartWithin(timeout time.Duration, args ...string) *recoveryProcess {
	return w.recoveryStartConfigured(timeout, w.bin, nil, args...)
}

func (w *world) recoveryStartConfigured(timeout time.Duration, executable string, env map[string]string, args ...string) *recoveryProcess {
	r := w.recovery
	p := &recoveryProcess{exit: -1, done: make(chan struct{})}
	if w.session != nil && w.session.api != nil {
		w.session.api.mu.Lock()
	}
	r.processes = append(r.processes, p)
	index := strconv.Itoa(len(r.processes))
	p.journal = filepath.Join(w.dir, "slice-11-sync-"+index+".jsonl")
	p.pid = filepath.Join(w.dir, "slice-11-pid-"+index)
	if w.session != nil && w.session.api != nil {
		w.session.api.mu.Unlock()
	}
	trace, err := w.recoveryTraceBinary()
	if err != nil {
		p.err = err
		close(p.done)
		return p
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	p.cancel = cancel
	state := filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container")
	localRun := w.doctor.real == nil && len(args) > 0 && args[0] == "run"
	if localRun {
		executable, err = w.sessionProbeBinary()
		if err != nil {
			p.err = err
			cancel()
			close(p.done)
			return p
		}
		args = append([]string{"-test.run=^TestLocalRunCommand$", "-test.count=1", "--"}, args...)
	}
	p.cmd = exec.CommandContext(ctx, trace, append([]string{p.journal, p.pid, state, executable}, args...)...)
	p.cmd.WaitDelay = time.Second
	p.cmd.Dir, p.cmd.Env = w.doctor.checkout, w.env()
	if w.recoveryLocal != nil && w.recoveryLocal.invocationDir != "" {
		p.cmd.Dir = w.recoveryLocal.invocationDir
	}
	for key, value := range w.doctor.env {
		p.cmd.Env = setEnv(p.cmd.Env, key, value)
	}
	p.cmd.Env = w.devcontainerEnv(p.cmd.Env)
	for key, value := range env {
		p.cmd.Env = setEnv(p.cmd.Env, key, value)
	}
	if w.anchors != nil {
		p.cmd.Env = setEnv(p.cmd.Env, "SLICE_17_ACCESS_TRACE", "1")
	}
	p.cmd.Env = setEnv(p.cmd.Env, "ITOS_ROOT", w.doctor.checkout)
	if localRun {
		p.cmd.Env = setEnv(p.cmd.Env, "SLICE_17_LOCAL_RUN", "1")
		p.cmd.Env = setEnv(p.cmd.Env, "SLICE_17_LOCAL_MOUNT_ROOT", w.doctor.checkout)
	}
	p.cmd.Stdout, p.cmd.Stderr = &p.out, &p.errout
	var release func() <-chan struct{}
	if w.recoveryPerson {
		// An approval the person gives at a terminal: no fingerprint approves a devcontainer configuration.
		if release, err = attachPerson(p.cmd, &p.out); err != nil {
			p.err = err
			cancel()
			close(p.done)
			return p
		}
	}
	p.started = time.Now()
	if err := w.startLocalCommand(p.cmd); err != nil {
		p.err = err
		cancel()
		close(p.done)
		return p
	}
	var drained <-chan struct{}
	if release != nil {
		drained = release()
	}
	go func() {
		defer close(p.done)
		defer cancel()
		err := p.cmd.Wait()
		if drained != nil {
			<-drained
		}
		unlock := w.lockLocalAPI()
		defer unlock()
		p.finished = time.Now()
		p.exit = 0
		if err != nil {
			var exited *exec.ExitError
			if errors.As(err, &exited) {
				p.exit = exited.ExitCode()
			} else {
				p.err = err
			}
		}
		if ctx.Err() != nil {
			p.err = errors.New("recovery product exceeded the harness deadline")
		}
	}()
	return p
}

func (p *recoveryProcess) wait() { <-p.done }

func (p *recoveryProcess) killController() error {
	select {
	case <-p.done:
		return fmt.Errorf("controller exited before the loss barrier (exit %d)", p.exit)
	default:
	}
	data, err := os.ReadFile(p.pid)
	if err != nil {
		return err
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil || pid <= 0 {
		return errors.New("observer did not record its child PID")
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	defer func() { _ = process.Release() }()
	return process.Kill()
}

var recoveryRetryPattern = regexp.MustCompile(`(?:^|\n)[^\n]*\bitos container stop ([0-9a-f]{64})(?:\r?\n|$)`)

func (w *world) closeRecoveryNative() error {
	if w.recovery == nil {
		return nil
	}
	r := w.recovery
	var coverageErr error
	for _, p := range r.processes {
		if p.cancel != nil {
			p.cancel() // tracer death kills only its controller, not another PID
		}
		p.wait()
		coverageErr = errors.Join(coverageErr, p.exportCoverage())
	}
	anchorErr := errors.Join(coverageErr, w.closeAnchorsForeign())
	if r.second != nil {
		other := r.second
		err := errors.Join(anchorErr, other.closeRecoveryNative(), other.closeOfflineRuntime(), other.closeAnchor(), other.closeSession())
		other.closeDoctor()
		return err
	}
	return anchorErr
}

func recoveryJSONEqual(data string, want map[string]any) bool {
	var got map[string]any
	return json.Unmarshal([]byte(data), &got) == nil && string(approvalJSON(got)) == string(approvalJSON(want))
}
