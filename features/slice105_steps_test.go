package features

// slice-105's steps: standard input of itos-container run reaches the command, and the command's
// output passes through while it runs (run.feature ID-RUN-56, 57, 59; offline.feature ID-OFFLINE-51).
// The handshake has no sleeps to guess with: the fake command echoes each line it reads and waits
// for the file "release"; the harness creates it only after it read both echoes from the live run.

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cucumber/godog"
)

// liveOutput is a run's output as it arrives, readable while the run is alive.
type liveOutput struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (l *liveOutput) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *liveOutput) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// slice105World is a scenario's slice-105 state.
type slice105World struct {
	kind        string // "pipe", "file" or "socket" (slice-116): what the next run gets as standard input
	text        string // what it carries
	pipe        io.WriteCloser
	file        *os.File
	sockets     *slice116Streams
	out, err    liveOutput
	showed      bool   // both echoes were on both streams while the run was alive
	exitedEarly bool   // the run was already over when they were looked for
	seenOut     string // standard output when the echoes were seen
	seenErr     string
	timedOut    bool // a bound of the engine row expired and the run was killed
}

func (w *world) slice105() *slice105World {
	if w.slice105World == nil {
		w.slice105World = &slice105World{}
	}
	return w.slice105World
}

// slice105Attach gives the run about to start its standard input and live output, when the
// scenario asked for them.
func (w *world) slice105Attach(p *runProcess) error {
	s := w.slice105World
	if s == nil || s.kind == "" {
		return nil
	}
	p.cmd.Stdout = io.MultiWriter(&p.out, &s.out)
	p.cmd.Stderr = io.MultiWriter(&p.err, &s.err)
	switch s.kind {
	case "pipe":
		pipe, err := p.cmd.StdinPipe()
		if err != nil {
			return err
		}
		s.pipe = pipe
	case "file":
		path := filepath.Join(w.devcontainerDir, "stdin.txt")
		if err := os.WriteFile(path, []byte(s.text), 0o600); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		s.file = f
		p.cmd.Stdin = f
	case "socket":
		sockets, err := slice116Attach(p.cmd, p.cmd.Stdout, p.cmd.Stderr)
		if err != nil {
			return err
		}
		s.sockets = sockets
	}
	return nil
}

// slice105Run runs the product with the stream, waits until both echoes showed on both streams
// while the run is alive, then releases the command and finishes the run.
func (w *world) slice105Run(args, text, kind string) error {
	unquoted, err := strconv.Unquote(`"` + text + `"`)
	if err != nil {
		return err
	}
	s := w.slice105()
	s.kind, s.text = kind, unquoted
	fields, err := commandWords(args)
	if err != nil {
		return err
	}
	p, err := w.startRun(w.env(), fields...)
	if err != nil {
		return err
	}
	if s.pipe != nil {
		go func() {
			_, _ = io.WriteString(s.pipe, s.text)
			_ = s.pipe.Close()
		}()
	}
	lines := strings.Split(strings.TrimSuffix(s.text, "\n"), "\n")
	deadline := time.Now().Add(20 * time.Second)
	for {
		select {
		case <-p.done:
			s.exitedEarly = true
		default:
		}
		out, errText := s.out.text(), s.err.text()
		if slice105Ordered(out, lines) && slice105Ordered(errText, lines) {
			s.showed, s.seenOut, s.seenErr = !s.exitedEarly, out, errText
			break
		}
		if s.exitedEarly || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.WriteFile(filepath.Join(w.devcontainerDir, "release"), nil, 0o600); err != nil {
		p.cancel()
		return err
	}
	r, err := w.finishRun(p)
	if s.file != nil {
		_ = s.file.Close()
	}
	w.run.results = append(w.run.results, r)
	w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
	return err
}

// slice105Ordered says whether lines are whole lines of text, each after the one before: "none"
// is not a line "one", and a last line with no newline yet is not whole.
func slice105Ordered(text string, lines []string) bool {
	have := strings.Split(text, "\n")
	have = have[:len(have)-1]
	at := 0
	for _, line := range lines {
		for at < len(have) && have[at] != line {
			at++
		}
		if at == len(have) {
			return false
		}
		at++
	}
	return true
}

func (w *world) slice105Steps(sc *godog.ScenarioContext) {
	sc.Step(`^the devcontainer CLI's command exec echoes each line of its standard input to standard output and standard error, then waits for the harness's release before exiting with (\d+)$`, func(code int) error {
		return w.slice98Verb("exec", map[string]any{"echo": true, "code": code})
	})
	sc.Step(`^itos-container runs with "([^"]*)" and standard input "([^"]*)" as a (pipe|file)$`, w.slice105Run)
	sc.Step(`^its standard output and its error output each showed "([^"]*)" and then "([^"]*)" before the run exited$`, func(first, second string) error {
		s := w.slice105()
		if !s.showed || !slice105Ordered(s.seenOut, []string{first, second}) || !slice105Ordered(s.seenErr, []string{first, second}) {
			return fmt.Errorf("the echoes %q then %q were not on both streams while the run was alive (run already over: %v)\nstandard output seen: %q\nerror output seen: %q\n%s", first, second, s.exitedEarly, s.seenOut, s.seenErr, w.report())
		}
		return nil
	})
	sc.Step(`^the command's exec call read "([^"]*)" from its standard input$`, func(text string) error {
		want, err := strconv.Unquote(`"` + text + `"`)
		if err != nil {
			return err
		}
		got, err := os.ReadFile(filepath.Join(w.devcontainerDir, "stdin-read"))
		if err != nil || string(got) != want {
			return fmt.Errorf("the command read %q (%v), not %q", got, err, want)
		}
		return nil
	})
	sc.Step(`^the check "exec true" and "up" had standard input from /dev/null$`, func() error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		seen := 0
		for _, c := range calls {
			if c.Verb == "up" || c.Verb == "check" {
				seen++
				if !c.StdinNull {
					return fmt.Errorf("the %q call had standard input that was not /dev/null", c.Verb)
				}
			}
		}
		if seen != 2 {
			return fmt.Errorf("%d of up and the check were called, not 2", seen)
		}
		return nil
	})
	sc.Step(`^the product runs a two-line echo command through the devcontainer CLI, writing the second line only after reading the first echo from a pipe$`, w.slice105Engine)
	sc.Step(`^the product's standard output read "([^"]*)" and then "([^"]*)" while the pipe was still open$`, func(first, second string) error {
		s := w.slice105()
		if !s.showed || !slice105Ordered(s.seenOut, []string{first, second}) || s.timedOut {
			return fmt.Errorf("the echoes %q then %q did not come while the pipe was open (a bound expired: %v), the run exited %d\nstandard output: %q\nerror output: %q\n%s", first, second, s.timedOut, w.exit, s.seenOut, s.seenErr, w.report())
		}
		return nil
	})
}

// slice105Engine drives the real CLI as a ping-pong: it sends a line only after reading the echo of
// the one before, closes the pipe after the second echo, and reads the exit. The command echoes two
// lines and then reads to end of input, so neither echo can race its exit. A missing echo is
// recorded for the Then to judge, with what the run wrote and how it ended; only a setup or
// infrastructure failure fails here.
func (w *world) slice105Engine() error {
	if err := w.slice98Approved(); err != nil {
		return err
	}
	s := w.slice105()
	cmd := exec.Command(w.bin, "run", "--", "sh", "-c", `read a || exit 3; echo "$a"; read b || exit 3; echo "$b"; cat >/dev/null`)
	cmd.Env, cmd.Dir = w.env(), w.doctor.cwd
	var out, errOut liveOutput
	cmd.Stdout, cmd.Stderr = &out, &errOut
	cmd.WaitDelay = time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := w.startLocalCommand(cmd); err != nil {
		return err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	// ended waits for the run to end, up to limit, and kills it when it does not.
	ended := func(limit time.Duration) {
		select {
		case <-done:
		case <-time.After(limit):
			s.timedOut = true
			_ = cmd.Process.Kill()
			<-done
		}
	}
	lines := []string{"one", "two"}
	s.showed = true
	for i, line := range lines {
		if _, err := io.WriteString(in, line+"\n"); err != nil {
			select {
			case <-done: // the run is over: the echo it did not make is the Then's to judge
			default:
				_ = cmd.Process.Kill()
				<-done
				return fmt.Errorf("writing %q to the run: %v", line, err)
			}
		}
		deadline := time.Now().Add(180 * time.Second)
		for !slice105Ordered(out.text(), lines[:i+1]) && s.showed {
			select {
			case <-done:
				s.showed = slice105Ordered(out.text(), lines[:i+1])
			default:
				if time.Now().After(deadline) {
					s.timedOut, s.showed = true, false
					_ = cmd.Process.Kill()
					<-done
				} else {
					time.Sleep(50 * time.Millisecond)
				}
			}
		}
		if !s.showed {
			break
		}
	}
	if s.showed {
		s.seenOut = out.text()
	}
	_ = in.Close()
	ended(60 * time.Second)
	if !s.showed {
		s.seenOut = out.text()
	}
	s.seenErr = errOut.text()
	w.stdout, w.stderr, w.exit = out.text(), errOut.text(), cmd.ProcessState.ExitCode()
	return nil
}

func TestSlice105Ordered(t *testing.T) {
	for _, c := range []struct {
		text  string
		lines []string
		want  bool
	}{
		{"one\ntwo\n", []string{"one", "two"}, true},
		{"none\ntwo\n", []string{"one", "two"}, false},
		{"one\nstwo\n", []string{"one", "two"}, false},
		{"two\none\n", []string{"one", "two"}, false},
		{"one\ntwo", []string{"one", "two"}, false},
		{"", []string{"one"}, false},
	} {
		if got := slice105Ordered(c.text, c.lines); got != c.want {
			t.Errorf("slice105Ordered(%q, %q) = %v, want %v", c.text, c.lines, got, c.want)
		}
	}
}
