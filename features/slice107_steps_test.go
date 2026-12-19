package features

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

// slice107Steps are run-result.feature's: the result file `run --result <path>` writes. <result>
// in a run's arguments is a file in a private folder of the scenario, outside the checkout.

// resultProblem is one entry of the file's problems, as run-result.feature fixes it.
type resultProblem struct {
	Rule    string `json:"rule"`
	Exit    int    `json:"exit"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
}

// resultObject is the file's one object. Unknown keys fail the read, and a key that is absent is
// a failure and not a zero.
type resultObject struct {
	Schema      *int            `json:"schema"`
	Started     *bool           `json:"started"`
	Exit        *int            `json:"exit"`
	CommandExit *int            `json:"command_exit"`
	Problems    []resultProblem `json:"problems"`
}

func (w *world) resultPath() string {
	if w.slice98().resultDir == "" {
		w.slice98().resultDir = filepath.Join(w.dir, "slice107-result")
		_ = os.MkdirAll(w.slice98().resultDir, 0o700)
	}
	return filepath.Join(w.slice98().resultDir, "result.json")
}

// resultArgs gives <result> in a run's arguments its path.
func (w *world) resultArgs(args string) string {
	if !strings.Contains(args, "<result>") {
		return args
	}
	return strings.ReplaceAll(args, "<result>", w.resultPath())
}

// resultRead is the file's bytes, a single line ending in one newline, parsed strictly.
func (w *world) resultRead() (resultObject, error) {
	var object resultObject
	raw, err := os.ReadFile(w.resultPath())
	if err != nil {
		return object, fmt.Errorf("the run left no result file: %v\n%s", err, w.report())
	}
	if !bytes.HasSuffix(raw, []byte("\n")) || bytes.Contains(raw[:len(raw)-1], []byte("\n")) {
		return object, fmt.Errorf("the result file is not one line ending in a newline: %q", raw)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&object); err != nil {
		return object, fmt.Errorf("the result file is not one schema-1 object: %v: %q", err, raw)
	}
	if decoder.More() {
		return object, fmt.Errorf("the result file holds more than one object: %q", raw)
	}
	if object.Schema == nil || *object.Schema != 1 || object.Started == nil || object.Exit == nil || object.Problems == nil {
		return object, fmt.Errorf("the result file lacks schema 1, started, exit or problems: %q", raw)
	}
	return object, nil
}

func (w *world) slice107Steps(sc *godog.ScenarioContext) {
	sc.Step(`^the result file says started (true|false), exit (\d+) and (no command exit|command exit (\d+))$`, func(started string, exit int, command, commandText string) error {
		object, err := w.resultRead()
		if err != nil {
			return err
		}
		if *object.Started != (started == "true") || *object.Exit != exit {
			return fmt.Errorf("the result file says started %v and exit %d, not started %s and exit %d", *object.Started, *object.Exit, started, exit)
		}
		if commandText == "" {
			if object.CommandExit != nil {
				return fmt.Errorf("the result file has command exit %d, not none", *object.CommandExit)
			}
			return w.resultKey("command_exit")
		}
		if want, _ := strconv.Atoi(commandText); object.CommandExit == nil || *object.CommandExit != want {
			return fmt.Errorf("the result file has command exit %v, not %d", object.CommandExit, want)
		}
		return nil
	})
	sc.Step(`^the result file has no problem$`, func() error {
		object, err := w.resultRead()
		if err != nil {
			return err
		}
		if len(object.Problems) != 0 {
			return fmt.Errorf("the result file has problems %+v", object.Problems)
		}
		return nil
	})
	sc.Step(`^the result file has exactly one problem, with rule "([^"]*)" and exit (\d+), and a message and guidance$`, func(rule string, exit int) error {
		object, err := w.resultRead()
		if err != nil {
			return err
		}
		if len(object.Problems) != 1 {
			return fmt.Errorf("the result file has %d problems, not one: %+v", len(object.Problems), object.Problems)
		}
		p := object.Problems[0]
		if p.Rule != rule || p.Exit != exit || p.Message == "" || p.Fix == "" {
			return fmt.Errorf("the result file's problem is %+v, not rule %q, exit %d, a message and guidance", p, rule, exit)
		}
		return nil
	})
	sc.Step(`^the result file is one line of JSON and its path held nothing else$`, func() error {
		if _, err := w.resultRead(); err != nil {
			return err
		}
		entries, err := os.ReadDir(w.slice98().resultDir)
		if err != nil || len(entries) != 1 || entries[0].Name() != "result.json" {
			return fmt.Errorf("the result folder holds %v (%v), not only result.json", entries, err)
		}
		return nil
	})
	sc.Step(`^the result path holds an earlier run's result$`, func() error {
		stale := `{"schema":1,"started":false,"exit":99,"command_exit":null,"problems":[{"rule":"stale","exit":99,"message":"m","fix":"f"}]}` + "\n"
		return os.WriteFile(w.resultPath(), []byte(stale), 0o600)
	})
	sc.Step(`^no result file exists$`, func() error {
		if _, err := os.Lstat(w.resultPath()); !os.IsNotExist(err) {
			return fmt.Errorf("the result path exists or cannot be read (%v)", err)
		}
		return nil
	})
	sc.Step(`^the command was never run$`, func() error { return w.slice98CommandNeverRun(1) })
	sc.Step(`^its standard output is one run\.json-unsupported JSON refusal$`, func() error { return w.runJSONRefusal("run.json-unsupported", 2) })
}

// resultKey fails unless command_exit is present as an explicit null.
func (w *world) resultKey(name string) error {
	raw, err := os.ReadFile(w.resultPath())
	if err != nil {
		return err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return err
	}
	if string(keys[name]) != "null" {
		return fmt.Errorf("the result file's %s is %s, not null", name, keys[name])
	}
	return nil
}
