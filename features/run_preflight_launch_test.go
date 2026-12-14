package features

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

// The preflight scenarios' own process: how run is launched and what is observed of it.

type runProcess struct {
	approval map[string]runEntry
	cmd      *exec.Cmd
	cancel   context.CancelFunc
	done     chan struct{}
	out, err strings.Builder
	start    time.Time
	count    int64
	coverage string
}

func (w *world) startRun(env []string, args ...string) (*runProcess, error) {
	originalArgs := append([]string{}, args...)
	bin := w.bin
	if w.doctor.engine.offline != nil && len(args) > 0 && args[0] == "run" {
		var err error
		bin, err = w.sessionProbeBinary()
		if err != nil {
			return nil, err
		}
		args = append([]string{"-test.run=^TestLocalRunCommand$", "-test.count=1", "--"}, args...)
		env = append(env, "SLICE_17_LOCAL_RUN=1", "SLICE_17_LOCAL_MOUNT_ROOT="+w.doctor.checkout)
	}
	// The limit bounds the run, not a cold build of the assembly it runs.
	ctx, cancel := context.WithTimeout(context.Background(), w.runLimit())
	r := w.runFixture()
	bin = w.egressController(bin)
	if r.mask != "" {
		helper, err := os.Executable()
		if err != nil {
			cancel()
			return nil, err
		}
		args = append([]string{"-test.run=^TestRunMaskHelper$", "--", "slice-8-mask", r.mask, bin}, args...)
		bin = helper
	}
	approvalBefore, err := runTree(filepath.Dir(w.approval.record))
	if err != nil && !os.IsNotExist(err) {
		cancel()
		return nil, err
	}
	p := &runProcess{approval: approvalBefore, cancel: cancel, done: make(chan struct{}), start: time.Now(), count: w.doctor.engine.listener.connections.Load()}
	if cover := w.coverageDir(); cover != "" && r.mask != "" {
		dir, err := os.MkdirTemp(cover, "slice-8-mask-")
		if err != nil {
			cancel()
			return nil, err
		}
		p.coverage = dir
		env = setEnv(env, "GOCOVERDIR", dir)
	}
	p.cmd = exec.CommandContext(ctx, bin, args...)
	p.cmd.Env = env
	p.cmd.Dir = w.doctor.cwd
	p.cmd.Stdout = &p.out
	p.cmd.Stderr = &p.err
	p.cmd.WaitDelay = time.Second
	if err := w.slice105Attach(p); err != nil {
		cancel()
		return nil, err
	}
	var release func() <-chan struct{}
	if len(originalArgs) == 1 && originalArgs[0] == "approve" {
		// Bare approve is the person's: it runs at a terminal that answers yes, because no
		// fingerprint approves a devcontainer configuration.
		var err error
		if release, err = attachPerson(p.cmd, &p.out); err != nil {
			cancel()
			return nil, err
		}
	}
	if err := w.startLocalCommand(p.cmd); err != nil {
		cancel()
		return nil, err
	}
	var drained <-chan struct{}
	if release != nil {
		drained = release()
	}
	if a := w.doctor.engine.offline; a != nil {
		for i, arg := range originalArgs {
			if arg == "--" {
				a.mu.Lock()
				a.expected[p.cmd.Process.Pid] = append([]string{}, originalArgs[i+1:]...)
				a.mu.Unlock()
				break
			}
		}
	}
	go func() {
		_ = p.cmd.Wait()
		if drained != nil {
			<-drained
		}
		unlock := w.lockLocalAPI()
		defer unlock()
		close(p.done)
	}()
	return p, nil
}
func (w *world) finishRun(p *runProcess) (runObservation, error) {
	<-p.done
	p.cancel()
	r := runObservation{result: doctorResult{stdout: p.out.String(), stderr: p.err.String(), exit: p.cmd.ProcessState.ExitCode(), elapsed: time.Since(p.start)}, pid: p.cmd.Process.Pid, connections: w.doctor.engine.listener.connections.Load() - p.count}
	for _, request := range w.doctor.engine.requests() {
		if request.PID == r.pid {
			r.journal = append(r.journal, request)
		}
	}
	after, afterErr := runTree(filepath.Dir(w.approval.record))
	if afterErr != nil && !os.IsNotExist(afterErr) {
		r.approvalErr = afterErr
	} else if !reflect.DeepEqual(after, p.approval) {
		r.approvalErr = fmt.Errorf("run rewrote approval state")
	}
	r.info, r.snapshotErr = os.Lstat(w.runSnapshotPath())
	if r.snapshotErr == nil && r.info.Mode().IsRegular() {
		r.data, r.snapshotErr = os.ReadFile(w.runSnapshotPath())
	} else if r.snapshotErr == nil {
		r.snapshotErr = fmt.Errorf("snapshot is not a regular file")
	}
	if p.coverage != "" {
		defer func() { _ = os.RemoveAll(p.coverage) }()
		if err := exportApprovalKernelCoverage(p.coverage, w.coverageDir()); err != nil {
			return r, err
		}
	}
	return r, nil
}
func (w *world) runPreflightProcess(env []string, args ...string) error {
	if w.slice106World != nil && w.slice106World.proxyHeld {
		return w.slice106SignalledAtProxy(args, w.slice106World.signal)
	}
	if w.slice106World != nil && w.slice106World.signal != "" {
		return w.slice98SignalledBy(args, w.slice106World.signal) // slice-106: a row ends the run with SIGTERM
	}
	p, err := w.startRun(env, args...)
	if err != nil {
		return err
	}
	r, err := w.finishRun(p)
	w.run.results = append(w.run.results, r)
	w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
	return err
}
