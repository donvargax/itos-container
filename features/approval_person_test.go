package features

import (
	"bytes"
	"errors"
	"io"
	"os/exec"

	"github.com/creack/pty"
)

// attachPerson gives cmd a terminal as its stdin and stdout, the way the person's terminal does:
// no fingerprint approves a devcontainer configuration, so an approval the harness needs is
// answered at a terminal. What the product prints goes to out. The caller starts cmd and then
// calls the returned function, which answers yes to the first review prompt and returns a channel
// that closes once everything the product printed has been copied.
func attachPerson(cmd *exec.Cmd, out io.Writer) (func() <-chan struct{}, error) {
	master, slave, err := pty.Open()
	if err != nil {
		return nil, err
	}
	cmd.Stdin, cmd.Stdout = slave, slave
	return func() <-chan struct{} {
		_ = slave.Close()
		drained := make(chan struct{})
		go func() {
			defer close(drained)
			defer func() { _ = master.Close() }()
			buf, seen, answered := make([]byte, 4096), bytes.Buffer{}, false
			for {
				n, err := master.Read(buf)
				if n > 0 {
					_, _ = out.Write(buf[:n])
					seen.Write(buf[:n])
					if !answered && bytes.Contains(seen.Bytes(), []byte("y/N")) {
						answered = true
						_, _ = master.Write([]byte("y\n"))
					}
				}
				if err != nil {
					return
				}
			}
		}()
		return drained
	}, nil
}

// approveAsPerson runs approve at a terminal and answers yes to its review, as the person does; for
// an approval that already matches there is no prompt. It leaves the run's output where doctor
// does.
func (w *world) approveAsPerson() error {
	p, err := w.startApproval("plain", "", "y")
	if err != nil {
		return err
	}
	p.answer("y")
	w.finishApproval(p)
	return nil
}

// approveAsPerson is the control-state fixture's: the result is kept as inspect keeps one.
func (f *controlFixture) approveAsPerson() {
	var err error
	f.before, err = f.inventory()
	f.err = errors.Join(f.err, err, f.p.approveAsPerson())
	f.results = append(f.results, doctorResult{exit: f.p.exit, stdout: f.p.stdout, stderr: f.p.stderr})
}

// approvalConsented is the end of an approval the person gave at a terminal: the product exited 0
// after its review. What it stored is checked by the steps that follow.
func (w *world) approvalConsented() error { return w.exitsWith(0) }
