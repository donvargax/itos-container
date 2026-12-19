package features

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

type credentialRunAccess struct {
	Kind, Hash, Mode, Errno string
	UID                     uint32
}

type credentialRunReport struct {
	Nonce, Phase                  string
	UID, GID                      int
	Target                        credentialRunAccess
	Forbidden                     map[string]credentialRunAccess
	Writes                        map[string]string
	CredentialEntries, ShmEntries []string
	CredentialListing, ShmListing string
	TokenEnv, MarkerInArgsOrEnv   bool
	Child                         egressProbeReport
	ChildError                    string
	Status                        int
	Reply, Proxy                  string
}

func (r credentialRunReport) hasFile(hash string) bool {
	return r.Nonce != "" && r.UID == os.Geteuid() && r.GID == os.Getegid() &&
		r.Target.Kind == "file" && r.Target.Hash == hash && r.Target.Mode == "0400" && r.Target.UID == uint32(os.Geteuid())
}

func (r credentialRunReport) writesDenied() bool {
	for _, op := range []string{"open", "create", "unlink", "rename"} {
		switch r.Writes[op] {
		case "EACCES", "EPERM", "EROFS", "EBUSY":
		default:
			return false
		}
	}
	return true
}

func credentialReport(out []byte, nonce, phase string) (credentialRunReport, bool) {
	var matched credentialRunReport
	for _, line := range bytes.Split(out, []byte("\n")) {
		var report credentialRunReport
		if json.Unmarshal(line, &report) != nil || report.Nonce != nonce || report.Phase != phase {
			continue
		}
		if matched.Nonce != "" || report.Target.Kind == "file" && len(report.Target.Hash) != 64 {
			return credentialRunReport{}, false
		}
		matched = report
	}
	return matched, matched.Nonce != ""
}

type credentialRunProcess struct {
	ctx             context.Context
	cancel          context.CancelFunc
	input           io.WriteCloser
	process         *os.Process
	processState    *os.ProcessState
	done            chan struct{}
	out, diagnostic offlineBuffer
	waitErr         error
	exit            int
	plan            credentialRunPlan

	session string

	approvalBefore, approvalAfter []byte
	staging                       string
	clean                         bool
	workerRaw                     json.RawMessage
}

func (p *credentialRunProject) start(index int) (*credentialRunProcess, error) {
	if index < 1 || index > len(p.plans) {
		return nil, errors.New("credential run plan was not prepared in Given")
	}
	argv := []string{"/workspace/credrun-probe", "/workspace/" + credentialPlanName(index)}
	return p.startCredentialRun(p.plans[index-1], argv)
}

func (p *credentialRunProject) startCredentialRun(plan credentialRunPlan, argv []string) (*credentialRunProcess, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	run := &credentialRunProcess{ctx: ctx, cancel: cancel, done: make(chan struct{}), exit: -1, plan: plan}
	approval, err := os.ReadFile(p.w.approval.record)
	if err != nil {
		cancel()
		return nil, err
	}
	run.approvalBefore = approval
	cmd := exec.CommandContext(ctx, p.w.bin, append([]string{"run", "--"}, argv...)...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = p.w.doctor.checkout, p.w.env(), &run.out, &run.diagnostic
	cmd.WaitDelay = time.Second
	run.input, err = cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		cancel()
		return nil, err
	}
	run.process = cmd.Process
	p.runs = append(p.runs, run)
	go func() {
		err := cmd.Wait()
		run.processState = cmd.ProcessState
		run.exit = cmd.ProcessState.ExitCode()
		var status *exec.ExitError
		if err != nil && !errors.As(err, &status) {
			run.waitErr = err
		}
		run.waitErr = errors.Join(run.waitErr, ctx.Err())
		close(run.done)
	}()
	return run, nil
}

func credentialRunObject(data []byte) map[string]any {
	var result map[string]any
	_ = json.Unmarshal(data, &result)
	return result
}

func credentialRunFailure(r *credentialRunProcess, detail string) error {
	select {
	case <-r.done:
		rule := "unreported"
		diagnostic := r.diagnostic.bytes()
		if bytes.Contains(diagnostic, []byte("policy.version")) && bytes.Contains(diagnostic, []byte("/version")) {
			rule = "policy.version at /version"
		}
		if rule == "unreported" && len(bytes.TrimSpace(diagnostic)) != 0 {
			// Run's own diagnostics hold no credential bytes; keep the first lines only.
			shown := bytes.TrimSpace(diagnostic)
			if len(shown) > 400 {
				shown = shown[:400]
			}
			rule = "stderr: " + strings.ReplaceAll(string(shown), "\n", " | ")
		}
		return fmt.Errorf("%s: run exited %d (%s)", detail, r.exit, rule)
	default:
		return fmt.Errorf("%s: live run lacked the expected observation", detail)
	}
}

func (p *credentialRunProject) runDoctor() error {
	res := p.w.homeNativeInvoke("doctor", "--json")
	p.doctor = &res
	return res.err
}
