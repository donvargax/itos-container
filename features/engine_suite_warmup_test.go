package features

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// The factory substitutes only fixture preparation. The launch, recorder and
// teardown are shared with TestFeatures; ordinary tests never enable Docker.
type engineWarmupSettings struct {
	guard   func() error
	fixture func(*world) error
	limit   time.Duration
}

type engineSuiteWarmup struct {
	once sync.Once
	err  error
}

var processEngineWarmup engineSuiteWarmup

func nativeEngineWarmup() engineWarmupSettings {
	return engineWarmupSettings{guard: doctorRealGuard, fixture: func(w *world) error {
		return w.sessionFixture(true, "0022")
	}, limit: 45 * time.Second}
}

func (s *engineSuiteWarmup) before(selection scenarioSelection, root string, output io.Writer, settings engineWarmupSettings) error {
	if !selection.engine || selection.count == 0 || selection.skip != "" {
		return nil
	}
	s.once.Do(func() { s.err = performEngineWarmup(root, output, settings) })
	return s.err
}

// Own every allocation from its first successful creation, including partial
// preparation. No scenario world or coverage destination is reused here.
func performEngineWarmup(root string, output io.Writer, settings engineWarmupSettings) (result error) {
	var w *world
	var origin time.Time
	var forwarder *warmupForwarder
	defer func() {
		var requests []offlineRequest
		if forwarder != nil {
			result = errors.Join(result, warmupStage("cleanup", forwarder.remove()))
			requests = forwarder.journal()
			forwarder.close()
		}
		if w != nil {
			result = errors.Join(result, warmupStage("fixture cleanup", w.closeSession()))
			w.closeDoctor()
			result = errors.Join(result, warmupStage("directory cleanup", os.RemoveAll(filepath.Dir(w.dir))))
		}
		interval, err := warmupInterval(origin, requests)
		result = errors.Join(result, warmupStage("timing", err))
		line := fmt.Sprintf("engine suite warm-up timing: %s outcome=%s\n", interval, timingOutcome(result != nil))
		n, err := io.WriteString(output, line)
		if err == nil && n != len(line) {
			err = io.ErrShortWrite
		}
		result = errors.Join(result, warmupStage("timing output", err))
	}()
	if settings.guard != nil {
		if err := settings.guard(); err != nil {
			return warmupStage("guard", err)
		}
	}
	dir, err := os.MkdirTemp("/tmp", "T-57-engine-suite-")
	if err != nil {
		return warmupStage("preparation", err)
	}
	w = &world{root: root, dir: filepath.Join(dir, "world"), socketRoot: dir}
	if err = os.Mkdir(w.dir, 0700); err != nil {
		return warmupStage("preparation", err)
	}
	if productCoverageRequested() {
		w.coverdir = filepath.Join(dir, "coverage")
		if err = os.Mkdir(w.coverdir, 0700); err != nil {
			return warmupStage("coverage preparation", err)
		}
	}
	// This folder has no engineBudgetTree sibling: the account-home assembly
	// must also compile the original checkout's production limits.
	w.bin, err = buildProduct(root, dir, false)
	if err != nil {
		return warmupStage("build", err)
	}
	if err = settings.fixture(w); err != nil {
		return warmupStage("preparation", err)
	}
	// The compiled product starts once, as the rows' first run would, so a covered build writes its
	// counters to the warm-up's private folder.
	if err = startWarmupProduct(w, settings.limit); err != nil {
		return warmupStage("launch", err)
	}
	forwarder = startWarmupForwarder(w)
	origin, err = invokeEngineWarmup(forwarder, w.doctor.imageID, settings.limit)
	return warmupStage("launch", err)
}

func startWarmupProduct(w *world, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, w.bin, "--help")
	cmd.Dir = w.dir
	cmd.Env = setEnv(w.env(), "ITOS_CC_TEST_COVERDIR", "")
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	cmd.WaitDelay = time.Second
	return errors.Join(cmd.Run(), ctx.Err())
}

// warmupForwarder is the recorder of the warm-up: run no longer creates a container through the
// engine API itself (the devcontainer CLI does), so the warm-up makes the one create call a run
// made, through this forwarder to the engine, and times it the same way: when it arrived, when it
// was forwarded and when the engine's answer reached the forwarder.
type warmupForwarder struct {
	server   *httptest.Server
	client   *http.Client
	mu       sync.Mutex
	requests []offlineRequest
	id       string
}

func startWarmupForwarder(w *world) *warmupForwarder {
	f := &warmupForwarder{client: w.doctor.real.client}
	f.server = httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, in *http.Request) {
		at := time.Now()
		body, _ := io.ReadAll(in.Body)
		upstream, err := http.NewRequestWithContext(in.Context(), in.Method, "http://engine"+in.URL.RequestURI(), bytes.NewReader(body))
		if err != nil {
			http.Error(out, err.Error(), http.StatusBadGateway)
			return
		}
		upstream.Header = in.Header.Clone()
		forwarded := time.Now()
		response, err := f.client.Do(upstream)
		answered := time.Now()
		if err != nil {
			f.record(in, at, forwarded, answered, 0, true)
			http.Error(out, err.Error(), http.StatusBadGateway)
			return
		}
		defer func() { _ = response.Body.Close() }()
		data, _ := io.ReadAll(response.Body)
		f.record(in, at, forwarded, answered, response.StatusCode, false)
		out.Header().Set("Content-Type", response.Header.Get("Content-Type"))
		out.WriteHeader(response.StatusCode)
		_, _ = out.Write(data)
	}))
	return f
}

func (f *warmupForwarder) record(in *http.Request, at, forwarded, answered time.Time, status int, cancelled bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, offlineRequest{Method: in.Method, Path: in.URL.Path, At: at, Forwarded: forwarded, Answered: answered, Status: status, Cancelled: cancelled})
}

func (f *warmupForwarder) journal() []offlineRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]offlineRequest(nil), f.requests...)
}

func (f *warmupForwarder) close() { f.server.Close() }

// remove force-removes the container the warm-up created, if it made one.
func (f *warmupForwarder) remove() error {
	f.mu.Lock()
	id := f.id
	f.mu.Unlock()
	if id == "" {
		return nil
	}
	request, err := http.NewRequest(http.MethodDelete, f.server.URL+"/containers/"+id+"?force=1", nil)
	if err != nil {
		return err
	}
	response, err := f.server.Client().Do(request)
	if err != nil {
		return err
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent && response.StatusCode != http.StatusNotFound {
		return fmt.Errorf("removal answered %d", response.StatusCode)
	}
	return nil
}

// Keep diagnostics stage-specific and data-free: subprocess transcripts and
// helper errors can contain host paths or arbitrary engine response bodies.
func warmupStage(stage string, err error) error {
	if err == nil {
		return nil
	}
	return warmupFailure{stage: stage, cause: err}
}

type warmupFailure struct {
	stage string
	cause error
}

func (e warmupFailure) Error() string { return "engine suite warm-up: " + e.stage + " failed" }
func (e warmupFailure) Unwrap() error { return e.cause }

// invokeEngineWarmup makes the create call of a throwaway container from the fixture image: the
// literal /bin/true, no network. The container is never started.
func invokeEngineWarmup(f *warmupForwarder, image string, limit time.Duration) (time.Time, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	body := fmt.Sprintf(`{"Image":%q,"Cmd":["/bin/true"],"NetworkDisabled":true,"HostConfig":{"NetworkMode":"none"}}`, image)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, f.server.URL+"/containers/create", strings.NewReader(body))
	if err != nil {
		return time.Time{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	origin := time.Now()
	response, err := f.server.Client().Do(request)
	if err != nil {
		return origin, err
	}
	defer func() { _ = response.Body.Close() }()
	var created struct{ ID string }
	data, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusCreated || json.Unmarshal(data, &created) != nil || created.ID == "" {
		return origin, fmt.Errorf("create answered %d", response.StatusCode)
	}
	f.mu.Lock()
	f.id = created.ID
	f.mu.Unlock()
	return origin, nil
}

func warmupInterval(origin time.Time, requests []offlineRequest) (string, error) {
	var creates []offlineRequest
	for _, r := range requests {
		if r.Method == http.MethodPost && r.Path == "/containers/create" {
			creates = append(creates, r)
		}
	}
	values := []string{"missing", "missing", "missing", "missing"}
	var err error
	if len(creates) != 1 {
		err = errors.New("expected one create")
	} else {
		r := creates[0]
		for i, stamp := range []time.Time{r.At, r.Forwarded, r.Answered} {
			if !origin.IsZero() && !stamp.IsZero() {
				values[i] = fmt.Sprint(stamp.Sub(origin).Nanoseconds())
			}
		}
		if !r.Forwarded.IsZero() && !r.Answered.IsZero() {
			values[3] = fmt.Sprint(r.Answered.Sub(r.Forwarded).Nanoseconds())
		}
		if origin.IsZero() || r.At.Before(origin) || r.Forwarded.Before(r.At) || r.Answered.Before(r.Forwarded) || r.Status != http.StatusCreated || r.Cancelled {
			err = errors.New("incomplete or unordered create")
		}
	}
	return fmt.Sprintf("arrival_ns=%s forwarded_ns=%s answer_ns=%s forward_to_answer_ns=%s", values[0], values[1], values[2], values[3]), err
}

func TestEngineSuiteWarmup(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("Linux amd64 product and Unix-socket fixture")
	}
	t.Setenv("GOCOVERDIR", "")
	t.Setenv("ITOS_CC_TEST_COVERDIR", "")
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("create through the forwarder", func(t *testing.T) {
		var suite engineSuiteWarmup
		var output bytes.Buffer
		var w *world
		var engine *warmupEngine
		settings := engineWarmupSettings{limit: 45 * time.Second, fixture: func(candidate *world) error {
			w = candidate
			var err error
			engine, err = warmupLocalFixture(w)
			return err
		}}
		if err := suite.before(scenarioSelection{engine: true, count: 1}, root, &output, settings); err != nil {
			t.Fatal(err)
		}
		if w == nil || engine == nil {
			t.Fatal("missing warm-up create before engine rows")
		}
		engine.mu.Lock()
		defer engine.mu.Unlock()
		if engine.created != 1 || engine.removed != 1 || len(engine.live) != 0 {
			t.Fatalf("warm-up left its container: created=%d removed=%d live=%d", engine.created, engine.removed, len(engine.live))
		}
		var create map[string]any
		if err := json.Unmarshal(engine.createBody, &create); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(create["Cmd"], []any{"/bin/true"}) || create["Image"] != w.doctor.imageID {
			t.Fatal("warm-up did not create the literal argv from the fixture image", create)
		}
		if strings.Count(output.String(), "engine suite warm-up timing:") != 1 || !strings.Contains(output.String(), "outcome=passed\n") {
			t.Fatal("missing warm-up create interval", output.String())
		}
		if _, err := os.Stat(w.dir); !os.IsNotExist(err) {
			t.Fatal("warm-up retained its disposable world", err)
		}
	})
	t.Run("selection and native guard", testWarmupSelection)
	t.Run("timing failures", testWarmupIntervals)
	t.Run("entry point wiring", testWarmupEntryWiring)
	t.Run("scheduling", func(t *testing.T) { testWarmupScheduling(t, root) })
	t.Run("failure controls", func(t *testing.T) { testWarmupFailures(t, root) })
	t.Run("coverage isolation", func(t *testing.T) { testWarmupCoverage(t, root) })
}

// warmupEngine is the engine the unit tests of the warm-up answer with: it creates and removes
// containers and counts them. A control may answer a request itself.
type warmupEngine struct {
	mu         sync.Mutex
	created    int
	removed    int
	live       map[string]bool
	createBody []byte
}

// warmupLocalFixture prepares the session fixture's world and puts warmupEngine behind the world's
// engine client, so the warm-up's create and removal reach no real engine.
func warmupLocalFixture(w *world, controls ...func(*warmupEngine, http.ResponseWriter, *http.Request) bool) (*warmupEngine, error) {
	if err := w.sessionFixture(false, "0022"); err != nil {
		return nil, err
	}
	a := &warmupEngine{live: map[string]bool{}}
	server := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
		for _, control := range controls {
			if control(a, out, request) {
				return
			}
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		switch path := doctorRequestPath(request.URL.Path); {
		case request.Method == http.MethodPost && path == "/containers/create":
			a.created++
			a.createBody, _ = io.ReadAll(request.Body)
			id := fmt.Sprintf("%064d", a.created)
			a.live[id] = true
			out.Header().Set("Content-Type", "application/json")
			out.WriteHeader(http.StatusCreated)
			_, _ = fmt.Fprintf(out, `{"Id":%q}`, id)
		case request.Method == http.MethodDelete && strings.HasPrefix(path, "/containers/"):
			id := strings.TrimPrefix(path, "/containers/")
			if !a.live[id] {
				http.Error(out, `{"message":"no such container"}`, http.StatusNotFound)
				return
			}
			delete(a.live, id)
			a.removed++
			out.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(out, request)
		}
	}))
	transport := &http.Transport{DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}}
	w.doctor.real = &doctorReal{transport: transport, client: &http.Client{Transport: transport, Timeout: 5 * time.Second}}
	w.doctor.cleanup = append(w.doctor.cleanup, func() {
		server.Close()
		transport.CloseIdleConnections()
	})
	return a, nil
}
