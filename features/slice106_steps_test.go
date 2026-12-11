package features

// slice-106's local steps (run.feature ID-RUN-53 to 55, egress.feature ID-EGRESS-22 to 27 and 31):
// an open run's generated configuration and the networks and proxy it creates, against the engine
// fixture of slice106_fixture_test.go. The real-engine rows' steps are in slice106_engine_test.go.

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/cucumber/godog"
)

const slice106Layer = "--cap-drop=ALL --security-opt=no-new-privileges --pids-limit=4096 --read-only --network=%s --tmpfs=/tmp:rw,exec,nosuid,nodev,mode=1777 --tmpfs=/var/devcontainer --tmpfs=/root:rw,exec,nosuid,nodev,mode=1777 --mount=type=bind,source=<environment-file>,target=/etc/environment"

var slice106Address = regexp.MustCompile(`^http://([0-9]{1,3}(?:\.[0-9]{1,3}){3}):([0-9]{1,5})$`)

func (w *world) slice106Steps(sc *godog.ScenarioContext) {
	w.slice106EngineSteps(sc)
	sc.Step(`^a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label$`, w.slice106Fixture)

	sc.Step(`^the generated configuration the devcontainer CLI was given had runArgs ending with the layer in which "--network=none" is "--network=" and the name of the run's internal network$`, func() error {
		name, err := w.slice106Internal()
		if err != nil {
			return err
		}
		return w.slice98RunArgs(fmt.Sprintf(slice106Layer, name))
	})
	sc.Step(`^its runArgs held no other "--network" or "--net" argument$`, func() error { return w.slice106NetworkArgs("") })
	sc.Step(`^the generated configuration the devcontainer CLI was given had no "--network" or "--net" argument but the run's own$`, func() error { return w.slice106NetworkArgs("") })
	sc.Step(`^its remoteEnv set "HTTPS_PROXY" and "https_proxy" to the run's proxy address on the internal network$`, func() error {
		_, err := w.slice106ProxyAddress()
		return err
	})
	sc.Step(`^the run's proxy address was the one the engine reported for the proxy container on that network$`, w.slice106ReportedAddress)
	sc.Step(`^its remoteEnv "HTTPS_PROXY" and "https_proxy" were the run's proxy address, not the project's$`, func() error {
		address, err := w.slice106ProxyAddress()
		if err != nil {
			return err
		}
		if err := w.slice106ReportedAddress(); err != nil {
			return err
		}
		if strings.Contains(address, "example.invalid") {
			return fmt.Errorf("the proxy address %q is the project's", address)
		}
		return nil
	})

	sc.Step(`^the generated configuration the devcontainer CLI was given had runArgs with "--network=none" and no other "--network" argument$`, func() error { return w.slice106NetworkArgs("none") })
	sc.Step(`^its remoteEnv held no "HTTPS_PROXY" or "https_proxy" the project did not write$`, func() error {
		over, project, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		env, _ := over["remoteEnv"].(map[string]any)
		written, _ := project["remoteEnv"].(map[string]any)
		for _, key := range []string{"HTTPS_PROXY", "https_proxy"} {
			if _, ok := env[key]; ok && !reflect.DeepEqual(env[key], written[key]) {
				return fmt.Errorf("remoteEnv %s is %v, not the project's %v", key, env[key], written[key])
			}
		}
		return nil
	})
	sc.Step(`^the engine fixture was asked to create no network and no container$`, func() error {
		e := w.slice106().engine
		e.mu.Lock()
		defer e.mu.Unlock()
		for _, event := range e.events {
			if event.Kind == "network-create" || event.Kind == "container-create" {
				return fmt.Errorf("the engine was asked to create %s %q", strings.TrimSuffix(event.Kind, "-create"), event.Name)
			}
		}
		return nil
	})

	sc.Step(`^the engine fixture was asked, in this order, to create an internal network, create an outside network, create and start the proxy container, and then the devcontainer CLI was called with "up"$`, w.slice106Order)
	sc.Step(`^both networks carried the label "itos-container\.run=<32 lowercase hex digits>" of the run$`, w.slice106Labels)
	sc.Step(`^the proxy container carried the label "itos-container\.run-proxy=<32 lowercase hex digits>" of the run and not the label "itos-container\.run"$`, w.slice106ProxyLabel)
	sc.Step(`^the proxy container was attached to the internal network and to the outside network$`, func() error {
		e := w.slice106().engine
		e.mu.Lock()
		defer e.mu.Unlock()
		internal, outside, err := e.pair()
		if err != nil {
			return err
		}
		for _, c := range e.madeCtrs {
			if !slices106Has(c.Nets, internal.ID) || !slices106Has(c.Nets, outside.ID) {
				return fmt.Errorf("the proxy container %q is attached to %d networks, not to both", c.Name, len(c.Nets))
			}
			return nil
		}
		return fmt.Errorf("the engine holds no proxy container")
	})
	sc.Step(`^only the proxy container was attached to the outside network$`, func() error {
		over, _, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		e := w.slice106().engine
		e.mu.Lock()
		defer e.mu.Unlock()
		_, outside, err := e.pair()
		if err != nil {
			return err
		}
		for _, arg := range slice98List(over["runArgs"]) {
			if text, _ := arg.(string); strings.Contains(text, outside.Name) {
				return fmt.Errorf("the container's own runArgs name the outside network: %s", text)
			}
		}
		for _, c := range e.madeCtrs {
			if slices106Has(c.Nets, outside.ID) && len(c.Nets) != 2 {
				return fmt.Errorf("the container %q is on the outside network and %d others", c.Name, len(c.Nets)-1)
			}
		}
		return nil
	})

	sc.Step(`^the command exits with code (\d+)$`, func(code int) error { return w.slice98Verb("exec", map[string]any{"code": code}) })
	sc.Step(`^the devcontainer CLI's up fails$`, func() error { return w.slice98Verb("up", map[string]any{"code": 1, "stderr": "boom"}) })
	sc.Step(`^the engine refuses to create the outside network$`, func() error { return w.slice106Refuse("outside network") })
	sc.Step(`^the engine refuses to start the proxy container$`, func() error { return w.slice106Refuse("proxy start") })
	sc.Step(`^the engine refuses to remove the internal network$`, func() error { return w.slice106Refuse("internal network removal") })
	sc.Step(`^the run is sent SIGTERM while the command runs$`, func() error {
		w.slice106().signal = "SIGTERM"
		return w.slice98Verb("exec", map[string]any{"hang": true})
	})
	sc.Step(`^the run is sent (SIGINT|SIGTERM) while the proxy is not yet ready$`, func(name string) error {
		e := w.slice106().engine
		e.mu.Lock()
		e.holdReady = true
		e.mu.Unlock()
		w.slice106().signal, w.slice106().proxyHeld = name, true
		return nil
	})
	sc.Step(`^it exits with code (\d+) and its error output says "([^"]*)"$`, func(code int, rule string) error {
		if err := w.exitsWith(code); err != nil {
			return err
		}
		return w.errorSays(rule)
	})
	sc.Step(`^the engine fixture removed what the run created, containers before networks$`, w.slice106Removed)
	sc.Step(`^no network and no container carries the run's label$`, func() error { return w.slice106Gone(nil) })

	sc.Step(`^itos-container runs two commands "([^"]*)" at once$`, w.slice106TwoRuns)
	sc.Step(`^each run created its own pair of networks and its own proxy container under its own label$`, w.slice106EachOwn)
	sc.Step(`^no network or container of one run carried the other's label$`, w.slice106NotShared)
	sc.Step(`^no network and no container carries either run's label$`, func() error { return w.slice106Gone(nil) })
}

func slices106Has(list []string, id string) bool {
	for _, item := range list {
		if item == id {
			return true
		}
	}
	return false
}

// pair is the internal and the outside network the run created, the first of each; the caller holds e.mu.
func (e *slice106Engine) pair() (internal, outside *slice106Net, err error) {
	for _, n := range e.madeNets {
		switch {
		case n.Internal && internal == nil:
			internal = n
		case !n.Internal && outside == nil:
			outside = n
		}
	}
	if internal == nil || outside == nil {
		return nil, nil, fmt.Errorf("the engine holds %d networks, not an internal and an outside one", len(e.madeNets))
	}
	return internal, outside, nil
}

// slice106Internal is the name of the internal network the run asked the engine to create.
func (w *world) slice106Internal() (string, error) {
	e := w.slice106().engine
	if e == nil {
		return "", fmt.Errorf("the slice-106 engine fixture is absent")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, event := range e.events {
		if event.Kind == "network-create" && event.Internal {
			return event.Name, nil
		}
	}
	return "", fmt.Errorf("the engine was never asked to create an internal network")
}

// slice106NetworkArgs checks the generated runArgs name exactly one network: none, or the run's own
// internal network when want is empty.
func (w *world) slice106NetworkArgs(want string) error {
	over, _, _, err := w.slice98Override()
	if err != nil {
		return err
	}
	if want == "" {
		if want, err = w.slice106Internal(); err != nil {
			return err
		}
	}
	args := slice98List(over["runArgs"])
	var seen []string
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		if name != "--network" && name != "--net" {
			continue
		}
		if !joined && i+1 < len(args) {
			i++
			value, _ = args[i].(string)
		}
		seen = append(seen, name+"="+value)
	}
	if len(seen) != 1 || seen[0] != "--network="+want {
		return fmt.Errorf("the generated runArgs name the networks %v, want exactly --network=%s", seen, want)
	}
	return nil
}

// slice106ProxyAddress is the address both proxy variables hold in remoteEnv, which must be one.
func (w *world) slice106ProxyAddress() (string, error) {
	over, _, _, err := w.slice98Override()
	if err != nil {
		return "", err
	}
	env, _ := over["remoteEnv"].(map[string]any)
	upper, _ := env["HTTPS_PROXY"].(string)
	lower, _ := env["https_proxy"].(string)
	if upper == "" || upper != lower || !slice106Address.MatchString(upper) {
		return "", fmt.Errorf("remoteEnv HTTPS_PROXY is %q and https_proxy %q, want one http://<address>:<port>", upper, lower)
	}
	return upper, nil
}

func (w *world) slice106ReportedAddress() error {
	address, err := w.slice106ProxyAddress()
	if err != nil {
		return err
	}
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	internal, _, err := e.pair()
	if err != nil {
		return err
	}
	want := fmt.Sprintf("172.30.%d.2", internal.Subnet)
	if got := slice106Address.FindStringSubmatch(address)[1]; got != want {
		return fmt.Errorf("the proxy address host is %s, the engine reported %s for the proxy on the internal network", got, want)
	}
	return nil
}

func (w *world) slice106Refuse(call string) error {
	e := w.slice106().engine
	if e == nil {
		return fmt.Errorf("the slice-106 engine fixture is absent")
	}
	e.mu.Lock()
	e.refuse = call
	e.mu.Unlock()
	return nil
}

// slice106Order reads the engine's record of the run's own calls against the CLI's journal: the
// proxy was started before the first "up" reached the fake.
func (w *world) slice106Order() error {
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	index := map[string]int{}
	for i, event := range e.events {
		key := event.Kind
		if event.Kind == "network-create" && event.Internal {
			key = "internal"
		} else if event.Kind == "network-create" {
			key = "outside"
		}
		if _, ok := index[key]; !ok {
			index[key] = i
		}
	}
	for _, key := range []string{"internal", "outside", "container-create", "container-start"} {
		if _, ok := index[key]; !ok {
			return fmt.Errorf("the engine was never asked for %s; its record is %v", key, e.events)
		}
	}
	if index["internal"] >= index["outside"] || index["outside"] >= index["container-create"] || index["container-create"] >= index["container-start"] {
		return fmt.Errorf("the engine saw the calls out of order: %v", e.events)
	}
	if ups := e.events[index["container-start"]].Ups; ups != 0 {
		return fmt.Errorf("the proxy was started after %d up calls", ups)
	}
	if e.ups() == 0 {
		return fmt.Errorf("the devcontainer CLI was never called with up")
	}
	return nil
}

func (w *world) slice106Labels() error {
	want, err := w.slice106RunToken()
	if err != nil {
		return err
	}
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.madeNets) != 2 {
		return fmt.Errorf("the run made %d networks, want an internal and an outside one", len(e.madeNets))
	}
	for _, n := range e.madeNets {
		if n.Labels[slice106Key] != want {
			return fmt.Errorf("the network %q carries %q, not the run's %q", n.Name, n.Labels[slice106Key], want)
		}
	}
	return nil
}

// slice106RunToken is the token of the run's label, read from the first call that carried it.
func (w *world) slice106RunToken() (string, error) {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return "", fmt.Errorf("the devcontainer CLI was never called: %v", err)
	}
	if !slice98Label.MatchString(calls[0].label()) {
		return "", fmt.Errorf("the up call's label is %q", calls[0].label())
	}
	return strings.TrimPrefix(calls[0].label(), slice106Key+"="), nil
}

// slice106ProxyLabel is the proxy container's own label, which is not the one the CLI looks for.
func (w *world) slice106ProxyLabel() error {
	want, err := w.slice106RunToken()
	if err != nil {
		return err
	}
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.madeCtrs) != 1 {
		return fmt.Errorf("the run made %d containers, want the proxy container", len(e.madeCtrs))
	}
	for _, c := range e.madeCtrs {
		if c.Labels[slice106ProxyKey] != want {
			return fmt.Errorf("the container %q carries %q as its proxy label, not the run's %q", c.Name, c.Labels[slice106ProxyKey], want)
		}
		if v, ok := c.Labels[slice106Key]; ok {
			return fmt.Errorf("the proxy container %q carries the run label %q, which the devcontainer CLI would take for the workload", c.Name, v)
		}
	}
	return nil
}

// slice106Removed says every network and container the run created was removed, the containers
// first, since an engine refuses to remove a network that still has an endpoint.
func (w *world) slice106Removed() error {
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	created, removed := map[string]string{}, map[string]int{}
	lastContainer, firstNetwork := -1, len(e.events)
	for i, event := range e.events {
		switch event.Kind {
		case "network-create", "container-create":
			created[event.ID] = event.Kind
		case "container-remove":
			removed[event.ID] = i
			lastContainer = i
		case "network-remove":
			removed[event.ID] = i
			firstNetwork = min(firstNetwork, i)
		}
	}
	if len(created) == 0 {
		return fmt.Errorf("the run created nothing")
	}
	for id, kind := range created {
		if _, ok := removed[id]; !ok {
			return fmt.Errorf("the run created %s %s and never removed it; the engine's record is %v", kind, id[:12], e.events)
		}
	}
	if lastContainer > firstNetwork {
		return fmt.Errorf("a network was removed before a container: %v", e.events)
	}
	return nil
}

// slice106Gone is no network and no container of the engine carrying the run's label key.
func (w *world) slice106Gone(_ []string) error {
	e := w.slice106().engine
	if err := e.stillLabeled(); err != nil {
		return err
	}
	calls, _ := w.slice98Calls()
	for _, c := range calls {
		if c.Verb != "up" {
			continue
		}
		if _, still := w.slice98().api.containers()[slice98ID(c.label())]; still {
			return fmt.Errorf("the workload's container %s still carries the run's label", c.label())
		}
	}
	return nil
}

// stillLabeled names a network or container of the engine that carries the run's label key.
func (e *slice106Engine) stillLabeled() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, n := range e.networks {
		if _, ok := n.Labels[slice106Key]; ok {
			return fmt.Errorf("the network %q still carries the run's label", n.Name)
		}
	}
	for _, c := range e.containers {
		_, run := c.Labels[slice106Key]
		_, proxy := c.Labels[slice106ProxyKey]
		if run || proxy {
			return fmt.Errorf("the container %q still carries the run's label", c.Name)
		}
	}
	return nil
}

// slice106TwoRuns starts two runs whose commands hang, waits until both commands run, then ends both
// with an interrupt, so the two overlap for certain.
func (w *world) slice106TwoRuns(args string) error {
	fields, err := commandWords(args)
	if err != nil {
		return err
	}
	if err := w.slice98Verb("exec", map[string]any{"hang": true}); err != nil {
		return err
	}
	var runs []*runProcess
	for i := 0; i < 2; i++ {
		p, err := w.startRun(w.env(), fields...)
		if err != nil {
			return err
		}
		runs = append(runs, p)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		calls, _ := w.slice98After()
		if len(calls) >= 6 {
			break
		}
		if time.Now().After(deadline) {
			for _, p := range runs {
				p.cancel()
			}
			return fmt.Errorf("the two commands never both started; %d calls after the read", len(calls))
		}
		time.Sleep(50 * time.Millisecond)
	}
	for _, p := range runs {
		// A run that has already ended is a fact the rows below read, not an error here.
		if err := p.cmd.Process.Signal(syscall.SIGINT); err != nil && !os.IsNotExist(err) && !errors.Is(err, os.ErrProcessDone) {
			return err
		}
	}
	for _, p := range runs {
		r, err := w.finishRun(p)
		w.run.results = append(w.run.results, r)
		w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
		if err != nil {
			return err
		}
	}
	return w.slice106Overlapped()
}

// slice106Overlapped is the engine's own order saying the two runs were alive together: both proxy
// containers were created before either was removed, whenever the runs were signalled or ended.
func (w *world) slice106Overlapped() error {
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	creates, firstRemove := 0, -1
	for i, event := range e.events {
		switch event.Kind {
		case "container-create":
			if firstRemove < 0 {
				creates++
			}
		case "container-remove":
			if firstRemove < 0 {
				firstRemove = i
			}
		}
	}
	if creates != 2 {
		return fmt.Errorf("%d proxy containers were created before the first was removed, want both runs alive together: %v", creates, e.events)
	}
	return nil
}

// slice106Runs groups the engine's record by the label each created object carried.
func (e *slice106Engine) byLabel() map[string][]slice106Event {
	out := map[string][]slice106Event{}
	for _, event := range e.events {
		if event.Kind == "network-create" || event.Kind == "container-create" {
			out[event.Label] = append(out[event.Label], event)
		}
	}
	return out
}

func (w *world) slice106EachOwn() error {
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	groups := e.byLabel()
	if len(groups) != 2 {
		return fmt.Errorf("the engine saw objects under %d labels, want one for each of two runs", len(groups))
	}
	for label, events := range groups {
		var internal, outside, proxies int
		for _, event := range events {
			switch {
			case event.Kind == "container-create":
				proxies++
			case event.Internal:
				internal++
			default:
				outside++
			}
		}
		if label == "" || internal != 1 || outside != 1 || proxies != 1 {
			return fmt.Errorf("under the label %q the engine saw %d internal networks, %d outside networks and %d proxy containers, want one of each", label, internal, outside, proxies)
		}
	}
	return nil
}

func (w *world) slice106NotShared() error {
	e := w.slice106().engine
	e.mu.Lock()
	defer e.mu.Unlock()
	names := map[string]string{}
	for label, events := range e.byLabel() {
		for _, event := range events {
			if other, ok := names[event.Name]; ok && other != label {
				return fmt.Errorf("%q was created under two runs' labels", event.Name)
			}
			names[event.Name] = label
		}
	}
	calls, _ := w.slice98Calls()
	labels := map[string]bool{}
	for _, c := range calls {
		if c.Verb == "up" {
			labels[strings.TrimPrefix(c.label(), slice106Key+"=")] = true
		}
	}
	for label := range e.byLabel() {
		if !labels[label] {
			return fmt.Errorf("the engine's label %q is not the label of any run's up call %v", label, labels)
		}
	}
	return nil
}

// slice106SignalledAtProxy starts the run, waits until it is reading the proxy's logs for a ready
// record that never comes, then ends it with the signal.
func (w *world) slice106SignalledAtProxy(fields []string, name string) error {
	p, err := w.startRun(w.env(), fields...)
	if err != nil {
		return err
	}
	e := w.slice106().engine
	deadline := time.Now().Add(60 * time.Second)
	for {
		e.mu.Lock()
		polled := e.polled
		e.mu.Unlock()
		if polled > 0 {
			break
		}
		select {
		case <-p.done:
			return fmt.Errorf("the run ended before it waited for the proxy\n%s", p.err.String())
		default:
		}
		if time.Now().After(deadline) {
			p.cancel()
			return fmt.Errorf("the run never waited for the proxy")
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
	r, err := w.finishRun(p)
	w.run.results = append(w.run.results, r)
	w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
	return err
}
