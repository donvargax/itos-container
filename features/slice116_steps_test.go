package features

// slice-116's steps: a chat client on socket pairs holds an ACP conversation with one command
// (run.feature ID-RUN-60, offline.feature ID-OFFLINE-52). The local row's agent is the fake
// devcontainer CLI's "acp" verb (testdata/devcontainer), the engine row's is slice116Agent.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cucumber/godog"
)

// slice116Agent is the engine row's stand-in ACP agent, run by the fixture image's sh. It reads the
// client's requests as slice116Request writes them: id first, no spaces.
const slice116Agent = `sid=session-$(cat /proc/sys/kernel/random/uuid)
while IFS= read -r line; do
  id=${line#*'"id":'}; id=${id%%,*}
  method=${line#*'"method":"'}; method=${method%%'"'*}
  echo "diagnostic $method" >&2
  case $method in
    initialize) printf '{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":1}}\n' "$id" ;;
    session/new) printf '{"jsonrpc":"2.0","id":%s,"result":{"sessionId":"%s"}}\n' "$id" "$sid" ;;
    session/prompt)
      case $line in
        *"\"sessionId\":\"$sid\""*)
          printf '{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"%s","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"synthetic reply"}}}}\n' "$sid"
          printf '{"jsonrpc":"2.0","id":%s,"result":{"stopReason":"end_turn"}}\n' "$id" ;;
        *) printf '{"jsonrpc":"2.0","id":%s,"error":{"code":-32602,"message":"unknown session"}}\n' "$id" ;;
      esac ;;
  esac
done
`

type slice116Request struct {
	ID      int            `json:"id"`
	JSONRPC string         `json:"jsonrpc"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
}

// slice116Message is one line of the agent's standard output.
type slice116Message struct {
	ID      *int            `json:"id"`
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  slice116Session `json:"params"`
	Result  *slice116Result `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type slice116Session struct {
	SessionID string `json:"sessionId"`
}

type slice116Result struct {
	SessionID  string `json:"sessionId"`
	StopReason string `json:"stopReason"`
}

var slice116Methods = []string{"initialize", "session/new", "session/prompt", "session/prompt"}

// slice116World is a scenario's slice-116 state.
type slice116World struct {
	replies []slice116Message // the replies read while the run was alive and its input open, in order
	missing string            // why the conversation stopped early
	out     string            // standard output of the whole run
	err     string
}

// slice116Streams are a run's three socket pairs, seen from the client.
type slice116Streams struct {
	in           *os.File
	parents      []*os.File
	children     []*os.File
	copies       sync.WaitGroup
	outTo, errTo io.Writer
}

// slice116Attach gives cmd, not yet started, one end of a socket pair for each standard stream; the
// run's output arrives in out and errOut once started is called.
func slice116Attach(cmd *exec.Cmd, out, errOut io.Writer) (*slice116Streams, error) {
	s := &slice116Streams{outTo: out, errTo: errOut}
	for range 3 {
		parent, child, err := socketPair()
		if err != nil {
			s.close()
			return nil, err
		}
		s.parents, s.children = append(s.parents, parent), append(s.children, child)
	}
	s.in = s.parents[0]
	cmd.Stdin, cmd.Stdout, cmd.Stderr = s.children[0], s.children[1], s.children[2]
	return s, nil
}

// started drops the client's hold on the run's ends and reads its output as it arrives.
func (s *slice116Streams) started() {
	for _, child := range s.children {
		_ = child.Close()
	}
	for i, to := range []io.Writer{s.outTo, s.errTo} {
		from := s.parents[i+1]
		s.copies.Go(func() { _, _ = io.Copy(to, from) })
	}
}

// drain waits for the end of both outputs, bounded, and closes the client's ends.
func (s *slice116Streams) drain() {
	done := make(chan struct{})
	go func() { s.copies.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
	}
	s.close()
	<-done
}

func (s *slice116Streams) close() {
	for _, f := range append(slices.Clone(s.parents), s.children...) {
		_ = f.Close()
	}
}

// slice116Reply is the reply to request id among the whole lines of out.
func slice116Reply(out string, id int) (slice116Message, bool) {
	lines := strings.Split(out, "\n")
	for _, line := range lines[:len(lines)-1] {
		var m slice116Message
		if json.Unmarshal([]byte(line), &m) == nil && m.Method == "" && m.ID != nil && *m.ID == id {
			return m, true
		}
	}
	return slice116Message{}, false
}

// slice116Converse sends each request only after the reply to the one before, then closes the input.
// A reply that does not come is recorded for the Then to judge. ended reports a run already over.
func (s *slice116World) slice116Converse(in io.WriteCloser, out *liveOutput, ended <-chan struct{}, limit time.Duration) {
	defer func() { _ = in.Close() }()
	over := func() bool {
		select {
		case <-ended:
			return true
		default:
			return false
		}
	}
	session := ""
	for i, method := range slice116Methods {
		id := i + 1
		params := map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}}
		switch method {
		case "session/new":
			params = map[string]any{"cwd": "/", "mcpServers": []any{}}
		case "session/prompt":
			params = map[string]any{"sessionId": session, "prompt": []any{map[string]any{"type": "text", "text": "synthetic prompt"}}}
		}
		line, err := json.Marshal(slice116Request{ID: id, JSONRPC: "2.0", Method: method, Params: params})
		if err != nil {
			s.missing = err.Error()
			return
		}
		if _, err := in.Write(append(line, '\n')); err != nil {
			s.missing = fmt.Sprintf("sending %s (request %d): %v", method, id, err)
			return
		}
		deadline := time.Now().Add(limit)
		for {
			reply, found := slice116Reply(out.text(), id)
			if over() {
				s.missing = fmt.Sprintf("the run was over at the reply to %s (request %d)", method, id)
				return
			}
			if found {
				s.replies = append(s.replies, reply)
				if method == "session/new" && reply.Result != nil {
					session = reply.Result.SessionID
				}
				break
			}
			if time.Now().After(deadline) {
				s.missing = fmt.Sprintf("no reply to %s (request %d) within %v", method, id, limit)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func (w *world) slice116() *slice116World {
	if w.slice116World == nil {
		w.slice116World = &slice116World{}
	}
	return w.slice116World
}

// slice116Run is the When of both rows: "<agent>" marks the engine row, which approves first and
// runs the shell stand-in.
func (w *world) slice116Run(args string) error {
	w.lastArgs = args
	fields, err := commandWords(args)
	if err != nil {
		return err
	}
	if i := slices.Index(fields, "<agent>"); i >= 0 {
		return w.slice116Engine(slices.Replace(fields, i, i+1, "sh", "-c", slice116Agent))
	}
	s, live := w.slice116(), w.slice105()
	live.kind = "socket"
	p, err := w.startRun(w.env(), fields...)
	if err != nil {
		return err
	}
	live.sockets.started()
	s.slice116Converse(live.sockets.in, &live.out, p.done, 20*time.Second)
	select {
	case <-p.done:
	case <-time.After(20 * time.Second):
		p.cancel()
		<-p.done
	}
	live.sockets.drain()
	r, err := w.finishRun(p)
	w.run.results = append(w.run.results, r)
	w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
	s.out, s.err = w.stdout, w.stderr
	return err
}

func (w *world) slice116Engine(fields []string) error {
	if err := w.slice98Approved(); err != nil {
		return err
	}
	s := w.slice116()
	cmd := exec.Command(w.bin, fields...)
	cmd.Env, cmd.Dir = w.env(), w.doctor.cwd
	var out, errOut liveOutput
	streams, err := slice116Attach(cmd, &out, &errOut)
	if err != nil {
		return err
	}
	if err := w.startLocalCommand(cmd); err != nil {
		streams.close()
		return err
	}
	streams.started()
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	s.slice116Converse(streams.in, &out, done, 180*time.Second)
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
	streams.drain()
	w.stdout, w.stderr, w.exit = out.text(), errOut.text(), cmd.ProcessState.ExitCode()
	s.out, s.err = w.stdout, w.stderr
	return nil
}

func (w *world) slice116Failure(what string) error {
	s := w.slice116()
	return fmt.Errorf("%s (%d of %d replies read; %s)\nstandard output: %q\nerror output: %q\n%s", what, len(s.replies), len(slice116Methods), s.missing, s.out, s.err, w.report())
}

func (w *world) slice116Steps(sc *godog.ScenarioContext) {
	sc.Step(`^the devcontainer CLI's command exec is a stand-in ACP agent$`, func() error {
		return w.slice98Verb("exec", map[string]any{"acp": true})
	})
	sc.Step(`^a chat client runs itos-container with "([^"]*)" over socket pairs and holds an ACP conversation of two prompts$`, w.slice116Run)
	sc.Step(`^the chat client read the replies to initialize, session/new and both prompts, each before it sent anything further$`, func() error {
		if len(w.slice116().replies) != len(slice116Methods) {
			return w.slice116Failure("the chat client did not read every reply while the run was alive")
		}
		return nil
	})
	sc.Step(`^both prompts were answered in the one session that session/new returned$`, func() error {
		s := w.slice116()
		if len(s.replies) != len(slice116Methods) || s.replies[1].Result == nil || s.replies[1].Result.SessionID == "" {
			return w.slice116Failure("session/new returned no session")
		}
		for _, reply := range s.replies[2:] {
			if reply.Error != nil || reply.Result == nil || reply.Result.StopReason != "end_turn" {
				return w.slice116Failure("a prompt was not answered with a result")
			}
		}
		var updates []string
		for _, line := range strings.Split(s.out, "\n") {
			var m slice116Message
			if json.Unmarshal([]byte(line), &m) == nil && m.Method == "session/update" {
				updates = append(updates, m.Params.SessionID)
			}
		}
		session := s.replies[1].Result.SessionID
		if !slices.Equal(updates, []string{session, session}) {
			return w.slice116Failure(fmt.Sprintf("the prompts' updates name %q, not session %q twice", updates, session))
		}
		return nil
	})
	sc.Step(`^the diagnostic lines were on standard error alone, in request order$`, func() error {
		s := w.slice116()
		lines := strings.Split(s.out, "\n")
		if lines[len(lines)-1] != "" {
			return w.slice116Failure("standard output does not end with a newline")
		}
		for _, line := range lines[:len(lines)-1] {
			var m slice116Message
			if json.Unmarshal([]byte(line), &m) != nil || m.JSONRPC != "2.0" {
				return w.slice116Failure(fmt.Sprintf("standard output holds a line that is not JSON-RPC: %q", line))
			}
		}
		var got, want []string
		for _, line := range strings.Split(s.err, "\n") {
			if strings.HasPrefix(line, "diagnostic ") {
				got = append(got, line)
			}
		}
		for _, method := range slice116Methods {
			want = append(want, "diagnostic "+method)
		}
		if !slices.Equal(got, want) {
			return w.slice116Failure(fmt.Sprintf("standard error holds the diagnostic lines %q, not %q", got, want))
		}
		return nil
	})
}
