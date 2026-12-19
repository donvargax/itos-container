package features

// slice-109's real-engine rows (credentials-run.feature ID-CREDRUN-39, harness-home.feature
// ID-HOME-41): the real pinned devcontainer CLI, the host's Docker and the pinned Codex on a Node
// image, run by the test assembly that takes a private account home. The login is synthetic and
// the model endpoint a stand-in inside the container; no account, model or real login. CI-only, by
// dispatch.

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

// slice109Engine is a real-engine row's state.
type slice109Engine struct {
	seen  []string // the raw inspect of the workload's container and of each image the CLI built
	first string   // the first probe's standard output
}

// The first probe says what Codex and CODEX_HOME are, then saves another synthetic login as Codex
// saves one: a temporary file beside the target of auth.json, renamed over it. The new login is made
// inside the container and only its SHA-256 is printed.
const slice109Probe = `while [ ! -e go ]; do sleep 0.1; done
echo "login:$(codex login status 2>&1 | tr '\n' ' ')"
echo "codex-home:$CODEX_HOME"
echo "home:$HOME"
target=$(readlink -f "$CODEX_HOME/auth.json")
echo "link:$target"
ls -A "$CODEX_HOME" | sed 's/^/file:/'
sed 's/^/config:/' "$CODEX_HOME/config.toml"
dir=$(dirname "$target")
(umask 077 && sed 's/itos-synthetic-refresh/itos-synthetic-saved/' "$CODEX_HOME/auth.json" >"$dir/auth.json.new") && mv "$dir/auth.json.new" "$target"
echo "saved:$(sha256sum <"$target" | cut -d' ' -f1)"`

const slice109SecondProbe = `echo "second:$(sha256sum <"$CODEX_HOME/auth.json" | cut -d' ' -f1)"`

// slice109StandIn is a Responses endpoint that asks Codex for one shell command, which writes a
// file, and then answers. It reports the SHA-256 of the authorization it received, never the value.
const slice109StandIn = `const http = require('http'), crypto = require('crypto');
let n = 0;
http.createServer((q, r) => {
  q.resume();
  q.on('end', () => {
    if (!q.url.includes('responses')) { r.writeHead(404); return r.end(); }
    console.log('standin-auth:' + crypto.createHash('sha256').update(q.headers.authorization || '').digest('hex'));
    r.writeHead(200, {'content-type': 'text/event-stream'});
    const send = o => r.write('event: ' + o.type + '\ndata: ' + JSON.stringify(o) + '\n\n');
    const id = 'resp_' + (++n);
    send({type: 'response.created', response: {id}});
    const item = n === 1
      ? {type: 'custom_tool_call', call_id: 'c1', name: 'exec', input: 'await tools.exec_command({cmd:"echo edited-by-codex > edited-by-codex.txt"})'}
      : {type: 'message', role: 'assistant', content: [{type: 'output_text', text: 'done'}]};
    send({type: 'response.output_item.done', item});
    send({type: 'response.completed', response: {id, usage: {input_tokens: 0, output_tokens: 0, total_tokens: 0}}});
    r.end();
  });
}).listen(8787, '127.0.0.1');
`

const slice109Exec = `codex --version
node standin.js >/tmp/standin.log 2>&1 &
server=$!
sleep 1
codex exec -c model_provider=standin -c 'model_providers.standin={name="standin",base_url="http://127.0.0.1:8787/v1",wire_api="responses",requires_openai_auth=true,supports_websockets=false}' "write the file" </dev/null
code=$?
kill $server
cat /tmp/standin.log
exit $code`

func (w *world) slice109EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on a Node image requesting offline at policy version "([^"]*)" with a codex-login grant and a private account home$`, w.slice109Checkout)
	sc.Step(`^the product is asked to approve and then runs the probe that checks Codex's login status, reports CODEX_HOME and saves a new synthetic login by rename$`, func() error {
		if err := w.slice109Approve(); err != nil {
			return err
		}
		if w.exit == 0 {
			if err := w.slice109Inspected(slice109Probe); err != nil {
				return err
			}
		}
		w.slice109().engine.first = w.stdout
		w.slice108().runs = append(w.slice108().runs, slice108Run{w.exit, w.stderr})
		return nil
	})
	sc.Step(`^the product runs the probe that prints the SHA-256 of "\$CODEX_HOME/auth\.json" through the devcontainer CLI$`, func() error {
		// A refused approval stays the outcome: there is nothing to run.
		if runs := w.slice108().runs; len(runs) == 1 && runs[0].exit == 0 {
			if err := w.slice98Product("run", "--", "sh", "-c", slice109SecondProbe); err != nil {
				return err
			}
		}
		w.slice108().runs = append(w.slice108().runs, slice108Run{w.exit, w.stderr})
		return nil
	})
	sc.Step(`^the product is asked to approve and then runs "codex --version" and a headless "codex exec" against the stand-in endpoint through the devcontainer CLI$`, func() error {
		if err := os.WriteFile(filepath.Join(w.doctor.checkout, "standin.js"), []byte(slice109StandIn), 0o600); err != nil {
			return err
		}
		if err := w.slice109Approve(); err != nil || w.exit != 0 {
			return err
		}
		return w.slice98Product("run", "--", "sh", "-c", slice109Exec)
	})
	w.slice109EngineThens(sc)
}

// slice109Checkout writes the engine checkout with a Node image, the codex-login policy and the
// prepared host in the private account home.
func (w *world) slice109Checkout(version string) error {
	return w.slice109CheckoutOn(version, slice100Image)
}

// slice109CheckoutOn is that checkout on a Node image of the caller's choice.
func (w *world) slice109CheckoutOn(version, image string) error {
	if err := w.devcontainerEngineCheckout(); err != nil {
		return err
	}
	d := w.doctor
	if err := w.slice100PullImage(image); err != nil {
		return err
	}
	if err := w.slice109Host(".codex-login", ".codex"); err != nil {
		return err
	}
	policy := "version: " + version + "\nmanifest: .devcontainer/devcontainer.json\nnetwork:\n  mode: offline\ncredentials:\n  - kind: codex-login\n"
	if err := os.WriteFile(filepath.Join(d.checkout, "itos-container.yaml"), []byte(policy), 0o600); err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() { w.slice98RemoveContainers(image, d.imageID) })
	d.image = image
	d.manifest["image"] = image
	return w.approvalManifest()
}

// slice109Approve is the person's approval; its outcome, a refusal included, is kept.
func (w *world) slice109Approve() error {
	if err := w.slice98Person(); err != nil {
		return err
	}
	w.slice100().approved = w.stdout + "\n" + w.stderr
	return nil
}

// slice109Inspected runs the script in the workload and reads the workload's container and every
// image the CLI built while the script waits for the file "go". A run that ends first is kept as
// the outcome.
func (w *world) slice109Inspected(script string) error {
	p, err := w.slice98Start("run", "--", "sh", "-c", script)
	if err != nil {
		return err
	}
	e := &w.slice109().engine
	deadline := time.Now().Add(15 * time.Minute)
	for len(e.seen) == 0 {
		select {
		case <-p.done:
			w.slice98Finish(p)
			return nil
		default:
		}
		ids, err := w.slice98Labeled()
		if err != nil {
			p.cancel()
			return err
		}
		if len(ids) == 1 {
			if raw, err := w.slice100Raw("/containers/" + ids[0] + "/json"); err == nil {
				e.seen = append(e.seen, raw)
				continue
			}
		}
		if time.Now().After(deadline) {
			p.cancel()
			return fmt.Errorf("no container carried the run's label within 15 minutes")
		}
		time.Sleep(500 * time.Millisecond)
	}
	images, err := w.slice98Images()
	if err != nil {
		p.cancel()
		return err
	}
	for name, id := range images {
		if !strings.HasPrefix(name, "vsc-") {
			continue
		}
		for _, path := range []string{"/images/" + url.PathEscape(id) + "/json", "/images/" + url.PathEscape(id) + "/history"} {
			if raw, err := w.slice100Raw(path); err == nil {
				e.seen = append(e.seen, raw)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(w.doctor.checkout, "go"), nil, 0o600); err != nil {
		p.cancel()
		return err
	}
	w.slice98Finish(p)
	return nil
}

// slice109Reported is the first probe's value of the name.
func (w *world) slice109Reported(name string) []string {
	var values []string
	for _, line := range strings.Split(w.slice109().engine.first, "\n") {
		if value, ok := strings.CutPrefix(line, name+":"); ok {
			values = append(values, strings.TrimSpace(value))
		}
	}
	return values
}

func (w *world) slice109One(name string) string {
	if values := w.slice109Reported(name); len(values) == 1 {
		return values[0]
	}
	return ""
}

func (w *world) slice109Failed(what string) error {
	return fmt.Errorf("%s\n%s\nfirst probe:\n%s\napproval:\n%s", what, w.report(), w.slice109().engine.first, w.slice100().approved)
}

func (w *world) slice109EngineThens(sc *godog.ScenarioContext) {
	sc.Step(`^the first probe's login status said "([^"]*)"$`, func(text string) error {
		if !strings.Contains(w.slice109One("login"), text) {
			return w.slice109Failed("the login status did not say " + text)
		}
		return nil
	})
	sc.Step(`^CODEX_HOME was under the container's home, its auth\.json linked into the mounted login directory, and it held no host Codex file$`, func() error {
		home := w.slice109One("home")
		if home == "" || w.slice109One("codex-home") != home+"/.codex" || w.slice109One("link") != slice109Target+"/auth.json" {
			return w.slice109Failed("CODEX_HOME or its auth.json is not where it should be")
		}
		for _, name := range w.slice109Reported("file") {
			if name == "AGENTS.md" {
				return w.slice109Failed("CODEX_HOME holds the host's AGENTS.md")
			}
		}
		if strings.Contains(w.slice109().engine.first, slice109HostMarker) {
			return w.slice109Failed("CODEX_HOME holds a host Codex file")
		}
		return nil
	})
	sc.Step(`^CODEX_HOME's config\.toml has the whole lines '([^']*)', '([^']*)', '([^']*)', '([^']*)' under "([^"]*)" and '([^']*)' under "([^"]*)"$`, func(first, second, third, fourth, table, fifth, other string) error {
		lines, section := map[string]bool{}, ""
		for _, line := range w.slice109Reported("config") {
			if strings.HasPrefix(line, "[") {
				section = line
				continue
			}
			lines[section+"\n"+line] = true
		}
		for _, want := range []string{"\n" + first, "\n" + second, "\n" + third, table + "\n" + fourth, other + "\n" + fifth} {
			if !lines[want] {
				return w.slice109Failed(fmt.Sprintf("config.toml lacks %q", want))
			}
		}
		return nil
	})
	sc.Step(`^the second probe printed the SHA-256 of the login the first one saved$`, func() error {
		saved := w.slice109One("saved")
		if saved == "" || !slice98Lines(w.stdout)["second:"+saved] {
			return w.slice109Failed("the second probe did not read the saved login")
		}
		return nil
	})
	sc.Step(`^the account home's login, read also through its "([^"]*)", holds that login with mode 0600$`, func(link string) error {
		saved := w.slice109One("saved")
		for _, path := range []string{".codex-login/auth.json", link} {
			path = filepath.Join(w.slice109AccountHome(), path)
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if slice100SHA(string(data)) != saved || info.Mode().Perm() != 0o600 {
				return w.slice109Failed(fmt.Sprintf("%s does not hold the saved login with mode 0600: mode %o", path, info.Mode().Perm()))
			}
		}
		return nil
	})
	sc.Step(`^the account home's "([^"]*)" holds only "([^"]*)"$`, func(dir, name string) error {
		entries, err := os.ReadDir(filepath.Join(w.slice109AccountHome(), dir))
		if err != nil || len(entries) != 1 || entries[0].Name() != name {
			return fmt.Errorf("%s holds %v, want only %s (%v)", dir, entries, name, err)
		}
		return nil
	})
	sc.Step(`^no image the CLI built, no label and no inspect of the container held a byte of either login$`, func() error {
		e := w.slice109().engine
		if len(e.seen) == 0 {
			return fmt.Errorf("the row saw no inspect to scan")
		}
		// The saved login differs from the first one in its refresh token's prefix alone.
		secrets := w.slice109().login.secrets
		for _, secret := range w.slice109().login.secrets {
			secrets = append(secrets, strings.Replace(secret, "itos-synthetic-refresh", "itos-synthetic-saved", 1))
		}
		for _, text := range append(e.seen, e.first, w.stdout, w.stderr) {
			if slice100Holds(text, secrets...) != "" {
				return fmt.Errorf("a login is in what the engine or the CLI showed")
			}
		}
		return nil
	})
	sc.Step(`^the command printed the line "([^"]*)"$`, func(line string) error {
		if !slice98Lines(w.stdout)[line] {
			return w.slice109Failed("the output lacks the line " + line)
		}
		return nil
	})
	sc.Step(`^the stand-in endpoint received the synthetic login's access token$`, func() error {
		if !slice98Lines(w.stdout)["standin-auth:"+slice100SHA("Bearer "+w.slice109().login.access)] {
			return w.slice109Failed("the stand-in did not receive the access token")
		}
		return nil
	})
	sc.Step(`^the checkout holds the file the stand-in asked Codex to write$`, func() error {
		data, err := os.ReadFile(filepath.Join(w.doctor.checkout, "edited-by-codex.txt"))
		if err != nil || string(data) != "edited-by-codex\n" {
			return w.slice109Failed(fmt.Sprintf("the file holds %q (%v)", data, err))
		}
		return nil
	})
	sc.Step(`^the account home's login still holds the synthetic login$`, func() error {
		data, err := os.ReadFile(filepath.Join(w.slice109AccountHome(), ".codex-login", "auth.json"))
		if err != nil {
			return err
		}
		for _, secret := range w.slice109().login.secrets {
			if !strings.Contains(string(data), secret) {
				return fmt.Errorf("the account home's login no longer holds the synthetic login")
			}
		}
		return nil
	})
}
