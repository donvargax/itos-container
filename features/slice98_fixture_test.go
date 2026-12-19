package features

// slice-98's fixture: run goes through the devcontainer CLI. The fake CLI (features/testdata/
// devcontainer) records every call and what the generated configuration looked like while the
// call ran. The engine fixture below answers the two calls the product makes to remove what it
// labeled (a list by label and a force-remove) from that record, applying the label filter
// itself, so a product that lists everything or removes the wrong container is seen.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

var slice98Label = regexp.MustCompile(`^itos-container\.run=[0-9a-f]{32}$`)

// slice98UnrelatedID is the container with another label, when a row holds one.
var slice98UnrelatedID = strings.Repeat("a", 64)

// slice98World is a scenario's slice-98 state.
type slice98World struct {
	before map[string]runEntry // the checkout before the run
	api    *slice98API
	// resultDir is slice-107's private folder, which <result> names a file in.
	resultDir string
}

// slice98Call is one record of the fake's journal.
type slice98Call struct {
	Argv         []string `json:"argv"`
	Dir          string   `json:"dir"`
	Names        []string `json:"names"`
	DockerHost   string   `json:"docker_host"`
	Verb         string   `json:"verb"`
	StdinNull    bool     `json:"stdin_null"`
	OverridePath string   `json:"override_path"`
	Override     string   `json:"override"`
	OverrideMode uint32   `json:"override_mode"`
	DirMode      uint32   `json:"dir_mode"`
	EnvMode      uint32   `json:"env_mode"`
	EnvSize      int64    `json:"env_size"`
	EnvExists    bool     `json:"env_exists"`
	// slice-111: the CLI's folder options and the files beside its --config while it ran.
	WorkspaceFolder string            `json:"workspace_folder"`
	Config          string            `json:"config"`
	ConfigFiles     map[string]string `json:"config_files"`
	ConfigLinks     map[string]string `json:"config_links"`
	Lock            string            `json:"lock"`
	// slice-100: the SHA-256 of the call's CLAUDE_CODE_OAUTH_TOKEN and the run directory's files.
	TokenSHA string            `json:"token_sha"`
	RunDir   map[string]string `json:"run_dir"`
	// slice-108: the SHA-256 of each environment variable of the call.
	EnvSHA map[string]string `json:"env_sha"`
	// slice-109: the local features --additional-features named, as they lay while the call ran.
	LocalFeatures []struct {
		Key   string            `json:"key"`
		Dir   string            `json:"dir"`
		Files map[string]string `json:"files"`
	} `json:"local_features"`
	// slice-117: the content of the files beside --config.
	ConfigText map[string]string `json:"config_text"`
}

// label is the value after --id-label, "" when the call has none.
func (c slice98Call) label() string {
	for i, a := range c.Argv {
		if a == "--id-label" && i+1 < len(c.Argv) {
			return c.Argv[i+1]
		}
	}
	return ""
}

// slice98API is the engine endpoint's answer for the CLI path.
type slice98API struct {
	w         *world
	mu        sync.Mutex
	removeBad bool
	unrelated bool
	removed   map[string]bool
	open      *slice106Engine // slice-106: the run's own networks and proxy, when a row has them
}

func slice98ID(label string) string {
	sum := sha256.Sum256([]byte(label))
	return hex.EncodeToString(sum[:])
}

// containers is what the engine holds: one container for each up the fake received, and the
// unrelated one when the row holds it, less the removed.
func (a *slice98API) containers() map[string]map[string]string {
	out := map[string]map[string]string{}
	calls, _ := a.w.slice98Calls()
	for _, c := range calls {
		if c.Verb != "up" {
			continue
		}
		if label := c.label(); label != "" {
			key, value, _ := strings.Cut(label, "=")
			out[slice98ID(label)] = map[string]string{key: value}
		}
	}
	if a.open != nil {
		for id, labels := range a.open.labels() {
			out[id] = labels
		}
	}
	if a.unrelated {
		out[slice98UnrelatedID] = map[string]string{"other": "1"}
	}
	for id := range a.removed {
		delete(out, id)
	}
	return out
}

func slice98Filters(raw string) []string {
	var asList map[string][]string
	if json.Unmarshal([]byte(raw), &asList) == nil {
		return asList["label"]
	}
	var asSet map[string]map[string]bool
	if json.Unmarshal([]byte(raw), &asSet) == nil {
		var labels []string
		for label := range asSet["label"] {
			labels = append(labels, label)
		}
		return labels
	}
	return nil
}

func (a *slice98API) serve(out http.ResponseWriter, r *http.Request) bool {
	path := doctorRequestPath(r.URL.Path)
	if a.open != nil && a.open.serve(out, r, path) {
		return true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case r.Method == http.MethodGet && path == "/containers/json":
		filters := slice98Filters(r.URL.Query().Get("filters"))
		list := []map[string]any{}
		for id, labels := range a.containers() {
			match := true
			for _, want := range filters {
				key, value, hasValue := strings.Cut(want, "=")
				got, ok := labels[key]
				if !ok || (hasValue && got != value) {
					match = false
				}
			}
			if match {
				list = append(list, map[string]any{"Id": id, "Names": []string{"/" + id[:12]}, "Labels": labels, "State": "running"})
			}
		}
		out.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(out).Encode(list)
		return true
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/containers/") && strings.HasSuffix(path, "/json"):
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/containers/"), "/json")
		labels, ok := a.containers()[id]
		if !ok {
			http.Error(out, `{"message":"no such container"}`, http.StatusNotFound)
			return true
		}
		out.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(out).Encode(map[string]any{"Id": id, "Config": map[string]any{"Labels": labels}, "State": map[string]any{"Status": "running", "Running": true}})
		return true
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/containers/"):
		id := strings.TrimPrefix(path, "/containers/")
		if _, ok := a.containers()[id]; !ok {
			http.Error(out, `{"message":"no such container"}`, http.StatusNotFound)
			return true
		}
		if a.removeBad {
			http.Error(out, `{"message":"fixture failure"}`, http.StatusInternalServerError)
			return true
		}
		a.removed[id] = true
		if a.open != nil {
			a.open.removeContainer(id)
		}
		out.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// slice98Calls is every call the fake received, in order. A fake that never ran has no journal.
func (w *world) slice98Calls() ([]slice98Call, error) {
	if w.devcontainerDir == "" {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(w.devcontainerDir, "journal"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var calls []slice98Call
	for _, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var c slice98Call
		if err := json.Unmarshal(line, &c); err != nil {
			return nil, err
		}
		calls = append(calls, c)
	}
	return calls, nil
}

// slice98After is the calls after the configuration reads: up, the check and the command.
func (w *world) slice98After() ([]slice98Call, error) {
	calls, err := w.slice98Calls()
	var after []slice98Call
	for _, c := range calls {
		if c.Verb != "read-configuration" {
			after = append(after, c)
		}
	}
	return after, err
}

func (w *world) slice98() *slice98World {
	if w.slice98World == nil {
		w.slice98World = &slice98World{}
	}
	return w.slice98World
}

// slice98Fixture is the Given of every local row: the engine endpoint of the CLI path, and the
// checkout as it is before the run.
func (w *world) slice98Fixture(unrelated, removeBad bool) error {
	if w.doctor == nil || w.doctor.engine == nil {
		return fmt.Errorf("the slice-98 engine fixture needs an approval checkout first")
	}
	w.runFixture()
	api := &slice98API{w: w, unrelated: unrelated, removeBad: removeBad, removed: map[string]bool{}}
	w.doctor.engine.mu.Lock()
	w.doctor.engine.cli = api
	w.doctor.engine.mu.Unlock()
	w.slice98().api = api
	return w.slice98Snapshot()
}

func (w *world) slice98Snapshot() error {
	before, err := runTree(w.doctor.checkout)
	w.slice98().before = before
	return err
}

func (w *world) slice98Unchanged() error {
	got, err := runTree(w.doctor.checkout)
	if err != nil {
		return err
	}
	before := w.slice98().before
	if before == nil {
		return fmt.Errorf("no checkout was recorded before the run")
	}
	for path, want := range before {
		have, ok := got[path]
		if !ok {
			return fmt.Errorf("the run removed %s from the checkout", path)
		}
		if fmt.Sprint(have) != fmt.Sprint(want) {
			return fmt.Errorf("the run changed %s in the checkout", path)
		}
	}
	for path := range got {
		if _, ok := before[path]; !ok {
			return fmt.Errorf("the run added %s to the checkout", path)
		}
	}
	return nil
}

// slice98Verb sets what the fake does for "up", "check" or "exec".
func (w *world) slice98Verb(name string, set map[string]any) error {
	dc := w.dc()
	if dc.verbs == nil {
		dc.verbs = map[string]map[string]any{}
	}
	dc.verbs[name] = set
	return w.devcontainerWrite()
}

// slice98StateRoot is the control state the approval and the snapshot live in.
func (w *world) slice98StateRoot() string {
	return filepath.Dir(filepath.Dir(filepath.Dir(w.approval.record)))
}

func slice98Under(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != "." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && rel != ".."
}

// slice98Runs waits for the fake to receive its command, then ends the run the way a person
// would: with an interrupt.
func (w *world) slice98Signalled(args string) error {
	args = w.resultArgs(args)
	fields, err := commandWords(args)
	if err != nil {
		return err
	}
	return w.slice98SignalledBy(fields, "SIGINT")
}

// slice98SignalledBy ends the run with the named signal, SIGINT or SIGTERM, once its command runs.
func (w *world) slice98SignalledBy(fields []string, name string) error {
	if err := w.slice98Verb("exec", map[string]any{"hang": true}); err != nil {
		return err
	}
	p, err := w.startRun(w.env(), fields...)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		calls, _ := w.slice98After()
		if len(calls) >= 3 && calls[len(calls)-1].Verb == "exec" {
			break
		}
		select {
		case <-p.done:
			if slices.ContainsFunc(fields, func(f string) bool { return strings.HasPrefix(f, "--result") }) {
				// slice-107: a --result run that ends by itself before its command started is
				// observed as it ended, and the Then asserts the exit the signal should have given.
				return w.slice98Observed(p)
			}
			return fmt.Errorf("the run ended before its command started\n%s", p.err.String())
		default:
		}
		if time.Now().After(deadline) {
			p.cancel()
			return fmt.Errorf("the command never started")
		}
		time.Sleep(50 * time.Millisecond)
	}
	signal := os.Interrupt
	if name == "SIGTERM" {
		signal = syscall.SIGTERM
	}
	if err := p.cmd.Process.Signal(signal); err != nil {
		return err
	}
	return w.slice98Observed(p)
}

// slice98Observed is the finished run's streams and exit, as the Then steps read them.
func (w *world) slice98Observed(p *runProcess) error {
	r, err := w.finishRun(p)
	w.run.results = append(w.run.results, r)
	w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
	return err
}
