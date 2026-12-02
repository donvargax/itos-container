package features

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// T-108: a failing race assertion says which path the row took. Every row runs
// in a bubble, so each offset is exact, against fixtures built in memory: the
// race processes are recoveryProcess values with their fields set, the journals
// are written here, and the holds are made through the rendezvous's own wait.
// No engine, product build or native worker runs.
func TestOverlapRaceDiagnostics(t *testing.T) {
	for name, test := range map[string]func(*testing.T){
		"native 0 and 0 with a timed-out create and a refusal":      testRaceNativeNeitherCreates,
		"a hold whose request ended before the release":             testRaceCancelledHold,
		"local holds are attributed by pid":                         testRaceLocalAttribution,
		"harness error with the rendezvous still held":              testRaceHeldAfterError,
		"ten holds print eight and the rest":                        testRaceHoldLimit,
		"processes that never started":                              testRaceUnknownOrigin,
		"private markers appear nowhere in a native block":          func(t *testing.T) { testRaceBlockIsPrivate(t, true) },
		"private markers appear nowhere in a local block":           func(t *testing.T) { testRaceBlockIsPrivate(t, false) },
		"a passing race returns nil":                                testRacePassing,
		"opening twice keeps the first instant and later holds run": testRaceOpenOnce,
	} {
		t.Run(name, func(t *testing.T) { synctest.Test(t, test) })
	}
}

type raceRig struct {
	t      *testing.T
	f      *overlapFixture
	origin time.Time
	state  string
}

// Two processes started at the bubble's start, nothing held and nothing in the
// journals. The ancestor's pid is 4001 and the descendant's 4002.
func newRaceRig(t *testing.T, native bool) *raceRig {
	t.Helper()
	r := &raceRig{t: t, origin: time.Now(), state: filepath.Join(t.TempDir(), "state")}
	f := &overlapFixture{worlds: map[string]*world{}, engines: map[string]*overlapEngine{}, native: native, rendezvous: newOverlapRendezvous()}
	var engine *overlapEngine
	if !native {
		engine = &overlapEngine{}
	}
	pids := t.TempDir()
	for i, name := range []string{"ancestor", "descendant"} {
		w := &world{approval: &approvalWorld{uid: "1000"}, doctor: &doctorWorld{checkout: filepath.Join(t.TempDir(), "checkout-"+name), env: map[string]string{"XDG_STATE_HOME": r.state}}}
		if native {
			w.offline = &offlineRuntime{api: &offlineAPI{}}
		}
		p := &recoveryProcess{done: make(chan struct{}), started: r.origin, pid: filepath.Join(pids, "pid-"+name)}
		if err := os.WriteFile(p.pid, []byte(strconv.Itoa(4001+i)), 0600); err != nil {
			t.Fatal(err)
		}
		run := &overlapRun{w: w, engine: engine, process: p, marker: "race-marker-" + name}
		f.worlds[name] = w
		if i == 0 {
			f.ancestor = run
		} else {
			f.descendant = run
		}
	}
	f.first, f.contender = f.ancestor, f.descendant
	r.f = f
	// A failed row must not leave a held reply behind: the bubble would deadlock.
	t.Cleanup(f.rendezvous.open)
	return r
}

func (r *raceRig) time(d time.Duration) time.Time { return r.origin.Add(d) }

// Advances the bubble's clock to d after the origin.
func (r *raceRig) at(d time.Duration) { time.Sleep(time.Until(r.time(d))) }

func (r *raceRig) hold(ctx context.Context, key int) {
	go r.f.rendezvous.wait(ctx, key)
	synctest.Wait()
}

func (r *raceRig) finish(p *recoveryProcess, exit int, after time.Duration, stderr string) {
	p.exit, p.finished = exit, r.time(after)
	_, _ = p.errout.Write([]byte(stderr))
	close(p.done)
}

// n entries in the sessions directory of the run's checkout.
func (r *raceRig) sessions(run *overlapRun, n int) {
	dir := filepath.Join(r.state, "itos-container", "sessions", run.w.recoveryIndexKey())
	for i := range n {
		if err := os.MkdirAll(filepath.Join(dir, fmt.Sprint("session-", i)), 0700); err != nil {
			r.t.Fatal(err)
		}
	}
}

func (r *raceRig) api(run *overlapRun) *offlineAPI { return run.w.offline.api }

func (r *raceRig) check(err error, first string, lines ...string) {
	r.t.Helper()
	want := first + "\n" + strings.Join(lines, "\n")
	if err == nil || err.Error() != want {
		r.t.Fatalf("race assertion differs\ngot:\n%v\nwant:\n%s", err, want)
	}
}

const (
	raceTwoCreates = "concurrent nested runs must admit exactly one create; got 0 and 0"
	raceNoJournal  = "recorder requests=0 forwarded=0 answered=0 problem=none"
	raceOverlap    = "itos-container: run.checkout-overlap: another run owns the original checkout; finish or stop it and inspect the original checkout\n"
)

func testRaceNativeNeitherCreates(t *testing.T) {
	r := newRaceRig(t, true)
	a, d := r.f.ancestor, r.f.descendant
	a.process.started, d.process.started = r.time(0), r.time(10*time.Millisecond)
	r.at(100 * time.Millisecond)
	r.hold(context.Background(), 1)
	r.at(120 * time.Millisecond)
	r.hold(context.Background(), 2)
	r.at(200 * time.Millisecond)
	r.f.rendezvous.open()
	synctest.Wait()
	r.finish(a.process, 75, 2*time.Second, "itos-container: run.call-timeout: the engine did not answer; operation create response; retry\n")
	r.finish(d.process, 1, 1500*time.Millisecond, raceOverlap)
	r.sessions(a, 1)
	r.api(a).requests = []offlineRequest{
		{Method: "GET", Path: "/images/private-image/json", Status: 200, At: r.time(50 * time.Millisecond), Replied: r.time(60 * time.Millisecond)},
		{Method: "POST", Path: "/containers/create", Status: 502, Cancelled: true, Diagnostic: "recorder transport: context deadline exceeded", At: r.time(210 * time.Millisecond), Forwarded: r.time(220 * time.Millisecond), Replied: r.time(1210 * time.Millisecond)},
	}
	r.api(d).requests = []offlineRequest{
		{Method: "GET", Path: "/images/private-image/json", Status: 200, At: r.time(55 * time.Millisecond), Replied: r.time(65 * time.Millisecond)},
	}
	r.check(r.f.raceAssertion(), raceTwoCreates,
		"race origin=ancestor release=200ms holds=2",
		"ancestor exit=75 started=0s ended=2s rule=run.call-timeout operation=create response creates=0 sessions=1",
		"descendant exit=1 started=10ms ended=1.5s rule=run.checkout-overlap operation=none creates=0 sessions=0",
		"hold ancestor arrived=100ms outcome=released after=200ms",
		"hold descendant arrived=120ms outcome=released after=200ms",
		"ancestor recorder requests=2 forwarded=1 answered=0 problem=none",
		"launch requests=2 omitted=0",
		"GET /images/<resource>/json HTTP=200 cancelled=false replied=true reason=none arrival=50ms",
		"reply-after=10ms",
		"POST /containers/create HTTP=502 cancelled=true replied=true reason=deadline arrival=210ms",
		"reply-after=1s",
		"create arrival-to-forward=10ms forward-to-answer=missing answer-to-reply=missing",
		"descendant recorder requests=1 forwarded=0 answered=0 problem=none",
		"launch requests=1 omitted=1",
	)
}

func testRaceCancelledHold(t *testing.T) {
	r := newRaceRig(t, true)
	a, d := r.f.ancestor, r.f.descendant
	d.process.started = r.time(5 * time.Millisecond)
	r.api(a).created, r.api(d).created = []string{"worker"}, []string{"worker"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.at(100 * time.Millisecond)
	r.hold(ctx, 1)
	r.at(110 * time.Millisecond)
	r.hold(context.Background(), 2)
	r.at(150 * time.Millisecond)
	cancel()
	synctest.Wait()
	r.at(400 * time.Millisecond)
	r.f.rendezvous.open()
	synctest.Wait()
	r.finish(a.process, 0, 3*time.Second, "")
	r.finish(d.process, 0, 3*time.Second, "")
	r.check(r.f.raceAssertion(), "concurrent nested runs must admit exactly one create; got 1 and 1",
		"race origin=ancestor release=400ms holds=2",
		"ancestor exit=0 started=0s ended=3s rule=none operation=none creates=1 sessions=0",
		"descendant exit=0 started=5ms ended=3s rule=none operation=none creates=1 sessions=0",
		"hold ancestor arrived=100ms outcome=cancelled after=150ms",
		"hold descendant arrived=110ms outcome=released after=400ms",
		"ancestor "+raceNoJournal,
		"descendant "+raceNoJournal,
	)
}

func testRaceLocalAttribution(t *testing.T) {
	r := newRaceRig(t, false)
	a, d := r.f.ancestor, r.f.descendant
	a.engine.requests = []overlapRequest{
		{method: "POST", path: "/containers/create", pid: 4001, status: 201},
		{method: "GET", path: "/containers/worker/json", pid: 4001, status: 200},
		{method: "GET", path: "/containers/worker/json", pid: 4001, status: 200},
		{method: "GET", path: "/containers/other/json", pid: 4002, status: 404},
		{method: "GET", path: "/containers/other/json", pid: 4002, status: 404},
		{method: "GET", path: "/containers/other/json", pid: 9999, status: 404},
	}
	r.at(100 * time.Millisecond)
	r.hold(context.Background(), 4002)
	r.at(110 * time.Millisecond)
	r.hold(context.Background(), 4001)
	r.at(120 * time.Millisecond)
	r.hold(context.Background(), 9999)
	r.at(300 * time.Millisecond)
	r.f.rendezvous.open()
	synctest.Wait()
	r.finish(a.process, 0, time.Second, "")
	r.finish(d.process, 0, 2*time.Second, "")
	r.check(r.f.raceAssertion(), `nested contender must report run.checkout-overlap, exit 1 and empty stdout before create; got exit 0, created=false, stderr=""`,
		"race origin=ancestor release=300ms holds=3",
		"ancestor exit=0 started=0s ended=1s rule=none operation=none creates=1 sessions=0",
		"descendant exit=0 started=0s ended=2s rule=none operation=none creates=0 sessions=0",
		"hold descendant arrived=100ms outcome=released after=300ms",
		"hold ancestor arrived=110ms outcome=released after=300ms",
		"hold unattributed arrived=120ms outcome=released after=300ms",
		"ancestor engine requests=3",
		"descendant engine requests=2",
	)
}

func testRaceHeldAfterError(t *testing.T) {
	r := newRaceRig(t, true)
	d := r.f.descendant
	d.process.started = r.time(20 * time.Millisecond)
	r.finish(d.process, 1, time.Second, raceOverlap)
	// The sessions path is a file: reading it fails for another reason than absence.
	if err := os.MkdirAll(filepath.Dir(filepath.Join(r.state, "itos-container", "sessions", d.w.recoveryIndexKey())), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.state, "itos-container", "sessions", d.w.recoveryIndexKey()), nil, 0600); err != nil {
		t.Fatal(err)
	}
	r.f.err = errors.New("both processes did not reach successful preflight")
	r.at(100 * time.Millisecond)
	r.hold(context.Background(), 1)
	r.at(500 * time.Millisecond)
	r.check(r.f.raceAssertion(), "both processes did not reach successful preflight",
		"race origin=ancestor release=none holds=1",
		"ancestor exit=pending started=0s ended=pending rule=none operation=none creates=0 sessions=0",
		"descendant exit=1 started=20ms ended=1s rule=run.checkout-overlap operation=none creates=0 sessions=unavailable",
		"hold ancestor arrived=100ms outcome=open after=pending",
		"ancestor "+raceNoJournal,
		"descendant "+raceNoJournal,
	)
	r.f.rendezvous.open()
	synctest.Wait()
}

func testRaceHoldLimit(t *testing.T) {
	r := newRaceRig(t, true)
	d := r.f.descendant
	close(d.process.done)
	d.process.started = time.Time{}
	r.f.err = errors.New("race did not finish")
	for key := 1; key <= 10; key++ {
		r.at(time.Duration(key) * 10 * time.Millisecond)
		r.hold(context.Background(), key)
	}
	r.at(200 * time.Millisecond)
	r.f.rendezvous.open()
	synctest.Wait()
	r.check(r.f.raceAssertion(), "race did not finish",
		"race origin=ancestor release=200ms holds=10",
		"ancestor exit=pending started=0s ended=pending rule=none operation=none creates=0 sessions=0",
		"descendant exit=unstarted started=unknown ended=unstarted rule=none operation=none creates=0 sessions=0",
		"hold ancestor arrived=10ms outcome=released after=200ms",
		"hold descendant arrived=20ms outcome=released after=200ms",
		"hold unattributed arrived=30ms outcome=released after=200ms",
		"hold unattributed arrived=40ms outcome=released after=200ms",
		"hold unattributed arrived=50ms outcome=released after=200ms",
		"hold unattributed arrived=60ms outcome=released after=200ms",
		"hold unattributed arrived=70ms outcome=released after=200ms",
		"hold unattributed arrived=80ms outcome=released after=200ms",
		"hold omitted=2",
		"ancestor "+raceNoJournal,
		"descendant "+raceNoJournal,
	)
}

func testRaceUnknownOrigin(t *testing.T) {
	r := newRaceRig(t, true)
	for _, p := range []*recoveryProcess{r.f.ancestor.process, r.f.descendant.process} {
		p.started = time.Time{}
		close(p.done)
	}
	r.f.err = errors.New("neither process started")
	r.hold(context.Background(), 1)
	r.check(r.f.raceAssertion(), "neither process started",
		"race origin=unknown release=none holds=1",
		"ancestor exit=unstarted started=unknown ended=unstarted rule=none operation=none creates=0 sessions=0",
		"descendant exit=unstarted started=unknown ended=unstarted rule=none operation=none creates=0 sessions=0",
		"hold ancestor arrived=unknown outcome=open after=pending",
		"ancestor "+raceNoJournal,
		"descendant "+raceNoJournal,
	)
	r.f.rendezvous.open()
	synctest.Wait()
}

func testRaceBlockIsPrivate(t *testing.T, native bool) {
	const marker = "private-marker"
	{
		{
			r := newRaceRig(t, native)
			for _, run := range []*overlapRun{r.f.ancestor, r.f.descendant} {
				_, _ = run.process.out.Write([]byte(marker + "-stdout"))
				r.finish(run.process, 75, time.Second, "itos-container: run.private-marker-rule: "+marker+"-message; operation "+marker+"-operation; "+marker+"-fix\n"+marker+"-workload\n")
				run.w.doctor.checkout = filepath.Join(filepath.Dir(run.w.doctor.checkout), marker+"-path")
			}
			r.f.ancestor.w.doctor.checkout += "-a"
			r.sessions(r.f.ancestor, 2)
			if native {
				for _, run := range []*overlapRun{r.f.ancestor, r.f.descendant} {
					api := r.api(run)
					api.problem = errors.New(marker + "-problem")
					api.created = []string{marker + "-id"}
					api.requests = []offlineRequest{
						{Method: "GET", Path: "/images/" + marker + "-image/json", Query: "name=" + marker + "-query", Status: 200, At: r.time(time.Millisecond), Replied: r.time(2 * time.Millisecond), Body: map[string]any{"Cmd": marker + "-body"}},
						{Method: "POST", Path: "/containers/create", Query: "name=" + marker + "-query", Status: 500, Diagnostic: marker + "-diagnostic", At: r.time(3 * time.Millisecond), Forwarded: r.time(4 * time.Millisecond), Answered: r.time(5 * time.Millisecond), Replied: r.time(6 * time.Millisecond)},
						{Method: "DELETE", Path: "/volumes/" + marker + "-volume", Status: 409, Diagnostic: marker + " is in use", At: r.time(7 * time.Millisecond)},
					}
				}
			} else {
				r.f.ancestor.engine.requests = []overlapRequest{{method: "POST", path: "/containers/create", root: marker + "-root", token: marker + "-token", pid: 4001, status: 201}}
			}
			r.f.err = errors.New("fixture error")
			key := 1
			if !native {
				key = 4001
			}
			r.hold(context.Background(), key)
			r.f.rendezvous.open()
			synctest.Wait()
			got := r.f.raceAssertion()
			if got == nil || strings.Contains(got.Error(), marker) {
				t.Fatalf("block exposed private input:\n%v", got)
			}
			for _, want := range []string{"rule=unrecognized operation=unrecognized", "hold ancestor arrived=0s outcome=released"} {
				if !strings.Contains(got.Error(), want) {
					t.Errorf("missing %q in\n%v", want, got)
				}
			}
			if native && !strings.Contains(got.Error(), "ancestor recorder requests=3 forwarded=1 answered=1 problem=present") {
				t.Errorf("recorder line differs:\n%v", got)
			}
		}
	}
}

func testRacePassing(t *testing.T) {
	r := newRaceRig(t, true)
	r.api(r.f.ancestor).created = []string{"worker"}
	r.hold(context.Background(), 1)
	r.hold(context.Background(), 2)
	r.f.rendezvous.open()
	synctest.Wait()
	r.finish(r.f.ancestor.process, 0, 3*time.Second, "")
	r.finish(r.f.descendant.process, 1, time.Second, raceOverlap)
	if err := r.f.raceAssertion(); err != nil {
		t.Fatalf("a race with one create and a proper refusal failed:\n%v", err)
	}
}

func testRaceOpenOnce(t *testing.T) {
	r := newRaceRig(t, true)
	rv := r.f.rendezvous
	r.at(10 * time.Millisecond)
	rv.open()
	r.at(20 * time.Millisecond)
	rv.open()
	// A reply arriving after the release is not held: its wait returns at once.
	r.hold(context.Background(), 1)
	r.f.err = errors.New("opened twice")
	r.check(r.f.raceAssertion(), "opened twice",
		"race origin=ancestor release=10ms holds=1",
		"ancestor exit=pending started=0s ended=pending rule=none operation=none creates=0 sessions=0",
		"descendant exit=pending started=0s ended=pending rule=none operation=none creates=0 sessions=0",
		"hold ancestor arrived=20ms outcome=released after=20ms",
		"ancestor "+raceNoJournal,
		"descendant "+raceNoJournal,
	)
}
