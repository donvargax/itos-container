package features

// slice-118's real-engine rows (harness-home.feature ID-HOME-43, 44 and 46): the real pinned
// devcontainer CLI, the host's Docker and the pinned agy, offline, in the CI engine tier. The
// account home is the test assembly's private one and the login is synthetic. The command starts a
// stand-in endpoint inside the container over plain HTTP, so no row uses a model, an account or an
// outside network. A row that cannot pull the image fails in its setup.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

// slice118StandIn is the stand-in endpoint and the client of agy, run by the image's node as
// `node -e <this> print|acp`. It reports, one line each, what the Then steps read.
const slice118StandIn = `
const http = require('http'), crypto = require('crypto'), { spawn } = require('child_process')
const model = { displayName: 'Stand-in', model: 'MODEL_PLACEHOLDER_M1', apiProvider: 'API_PROVIDER_GOOGLE_GEMINI',
  modelProvider: 'MODEL_PROVIDER_GOOGLE', maxTokens: 100000, maxOutputTokens: 8192, recommended: true, quotaInfo: { remainingFraction: 1 } }
const tokens = new Set()
function answer(url, body) {
  if (url.includes('loadCodeAssist')) return { currentTier: { id: 'free-tier', name: 'Free' }, allowedTiers: [{ id: 'free-tier', isDefault: true }], cloudaicompanionProject: 'synthetic-project' }
  if (url.includes('fetchAvailableModels')) return { models: { 'stand-in': model }, defaultAgentModelId: 'stand-in', agentModelSorts: [{ displayName: 'Recommended', groups: [{ modelIds: ['stand-in'] }] }] }
  if (!url.includes('streamGenerateContent')) return {}
  const prompt = body.lastIndexOf('itos-prompt-two') > body.lastIndexOf('itos-prompt-one') ? 'two' : 'one'
  return 'data: ' + JSON.stringify({ response: { candidates: [{ content: { role: 'model', parts: [{ text: 'stand-in reply to ' + prompt }] }, finishReason: 'STOP' }] } }) + '\r\n\r\n'
}
const server = http.createServer((request, response) => {
  let body = ''
  request.on('data', d => { body += d })
  request.on('end', () => {
    const auth = request.headers.authorization || ''
    if (auth.startsWith('Bearer ')) tokens.add(crypto.createHash('sha256').update(auth.slice(7)).digest('hex'))
    const out = answer(request.url, body)
    response.writeHead(200, { 'content-type': typeof out === 'string' ? 'text/event-stream' : 'application/json' })
    response.end(typeof out === 'string' ? out : JSON.stringify(out))
  })
})
function done(code) {
  for (const token of tokens) console.log('token:' + token)
  process.exit(code)
}
setTimeout(() => { console.log('timeout'); done(70) }, 120000)
server.listen(8899, '127.0.0.1', () => {
  const endpoint = 'http://127.0.0.1:8899'
  if (process.argv[1] === 'print') {
    const agy = spawn('agy', ['-p', 'itos-prompt-one', '--print-timeout', '60s'], { env: { ...process.env, CLOUD_CODE_URL: endpoint }, stdio: ['ignore', 'inherit', 'inherit'] })
    agy.on('close', code => done(code))
    return
  }
  const agy = spawn('agy', ['acp', '--cloud_code_endpoint=' + endpoint], { stdio: ['pipe', 'pipe', 'inherit'] })
  const waiting = new Map(), updates = []
  let buffer = '', id = 0
  agy.on('close', code => { console.log('agy acp ended ' + code); done(71) })
  agy.stdout.on('data', data => {
    buffer += data
    for (let end; (end = buffer.indexOf('\n')) >= 0; buffer = buffer.slice(end + 1)) {
      const message = JSON.parse(buffer.slice(0, end))
      if (message.method === 'session/update') updates.push(message.params)
      else if (waiting.has(message.id)) waiting.get(message.id)(message)
    }
  })
  const call = (method, params) => new Promise(resolve => {
    waiting.set(++id, resolve)
    agy.stdin.write(JSON.stringify({ jsonrpc: '2.0', id, method, params }) + '\n')
  })
  ;(async () => {
    await call('initialize', { protocolVersion: 1, clientCapabilities: {} })
    const made = await call('session/new', { cwd: process.cwd(), mcpServers: [] })
    const session = made.result && made.result.sessionId
    const prompts = []
    for (const word of ['one', 'two']) {
      const from = updates.length
      const result = await call('session/prompt', { sessionId: session, prompt: [{ type: 'text', text: 'itos-prompt-' + word }] })
      // Only the updates that had arrived when the result did.
      const chunks = updates.slice(from).filter(u => u.update.sessionUpdate === 'agent_message_chunk')
      prompts.push({ word, sessions: chunks.map(u => u.sessionId), text: chunks.map(u => u.update.content.text).join(''), stop: result.result && result.result.stopReason })
    }
    console.log('acp:' + JSON.stringify({ session, prompts }))
    done(0)
  })()
})
`

// slice118Script reports what the command sees of the data directory, the certificates and the
// installed version, then hands over to the stand-in.
const slice118Script = `echo "data:$(readlink -f "$HOME/.gemini/antigravity-cli")"
test -s /etc/ssl/certs/ca-certificates.crt && echo ca:present
agy --version
exec node -e "$1" "$2"`

// slice118Engine is a real-engine row's state.
type slice118Engine struct{ approved int }

// slice118OldImage is Node 16 on bookworm-slim, pinned by digest: it has no global fetch, no curl and
// no wget, and it has apt.
const slice118OldImage = "node:16-bookworm-slim@sha256:89061680359f5d9103d24f0066e2c96a8018c24d5c4fe8eb8d59d16dd4ab64ba"

// slice118OldCheckout is slice118Checkout on slice118OldImage.
func (w *world) slice118OldCheckout(version string) error {
	if err := w.slice118Checkout(version); err != nil {
		return err
	}
	d := w.doctor
	_, digest, _ := strings.Cut(slice118OldImage, "@")
	response, err := d.real.client.Post("http://engine/images/create?fromImage=node&tag="+digest, "application/json", nil)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		return err
	}
	if response.StatusCode != 200 {
		return fmt.Errorf("pulling %s: HTTP %d", slice118OldImage, response.StatusCode)
	}
	d.cleanup = append(d.cleanup, func() { w.slice98RemoveContainers(slice118OldImage, d.imageID) })
	d.image = slice118OldImage
	d.manifest["image"] = slice118OldImage
	return w.approvalManifest()
}

func (w *world) slice118Checkout(version string) error {
	if err := w.devcontainerEngineCheckout(); err != nil {
		return err
	}
	d := w.doctor
	if err := w.slice100Pull(); err != nil {
		return err
	}
	if err := w.slice118Directory(); err != nil {
		return err
	}
	policy := "version: " + version + "\nmanifest: .devcontainer/devcontainer.json\nnetwork:\n  mode: offline\ncredentials:\n  - kind: agy-login\n"
	if err := os.WriteFile(filepath.Join(d.checkout, "itos-container.yaml"), []byte(policy), 0o600); err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() { w.slice98RemoveContainers(slice100Image, d.imageID) })
	d.image = slice100Image
	d.manifest["image"] = slice100Image
	return w.approvalManifest()
}

// slice118Run approves at a terminal and runs the command, keeping every outcome, a refusal
// included, for Then.
func (w *world) slice118Run(command ...string) error {
	if err := w.slice98Person(); err != nil {
		return err
	}
	w.slice118().engine = &slice118Engine{approved: w.exit}
	approved := w.stdout + w.stderr
	p, err := w.slice98Start(append([]string{"run", "--"}, command...)...)
	if err != nil {
		return err
	}
	select {
	case <-p.done:
	case <-time.After(10 * time.Minute):
		p.cancel()
	}
	w.slice98Finish(p)
	if w.slice118().engine.approved != 0 {
		w.stderr = "approve:\n" + approved + "\nrun:\n" + w.stderr
	}
	return nil
}

// slice118Printed is whether the command printed the whole line.
func (w *world) slice118Printed(line string) error {
	if !slice98Lines(w.stdout)[line] {
		return fmt.Errorf("the command did not print the line %q\n%s", line, w.report())
	}
	return nil
}

type slice118ACP struct {
	Session string
	Prompts []struct {
		Word, Text, Stop string
		Sessions         []string
	}
}

func (w *world) slice118ACP() (slice118ACP, error) {
	var out slice118ACP
	for _, line := range strings.Split(w.stdout, "\n") {
		if text, ok := strings.CutPrefix(line, "acp:"); ok {
			err := json.Unmarshal([]byte(text), &out)
			return out, err
		}
	}
	return out, fmt.Errorf("the ACP client reported no session\n%s", w.report())
}

func (w *world) slice118EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on a Node image requesting offline at policy version "([^"]*)" with an agy-login grant and a private account home$`, w.slice118Checkout)
	sc.Step(`^the product is asked to approve and then runs "agy --version" and "agy -p" against the stand-in endpoint through the devcontainer CLI$`, func() error {
		return w.slice118Run("sh", "-c", slice118Script, "sh", slice118StandIn, "print")
	})
	sc.Step(`^the product is asked to approve and then runs an ACP client that sends "initialize", "session/new" and two prompts to "agy acp" against the stand-in endpoint through the devcontainer CLI$`, func() error {
		return w.slice118Run("sh", "-c", slice118Script, "sh", slice118StandIn, "acp")
	})
	sc.Step(`^an engine approval checkout on a Node image with no global fetch and no curl requesting offline at policy version "([^"]*)" with an agy-login grant and a private account home$`, w.slice118OldCheckout)
	sc.Step(`^the product is asked to approve and then runs "agy --version" through the devcontainer CLI$`, func() error {
		return w.slice118Run("agy", "--version")
	})
	sc.Step(`^the command printed the line "([^"]*)"$`, w.slice118Printed)
	sc.Step(`^the command printed the stand-in's reply$`, func() error { return w.slice118Printed("stand-in reply to one") })
	sc.Step(`^the stand-in endpoint received the synthetic login's access token$`, func() error {
		return w.slice118Printed("token:" + slice100SHA(w.slice118().access))
	})
	sc.Step(`^"~/\.gemini/antigravity-cli" in the container led to the mounted directory, and the image had CA certificates$`, func() error {
		if err := w.slice118Printed("data:" + slice118Target); err != nil {
			return err
		}
		return w.slice118Printed("ca:present")
	})
	sc.Step(`^the account home's data directory holds the run's new conversation beside the earlier one and the same login$`, func() error {
		data := w.slice118Data()
		if _, err := os.Stat(filepath.Join(data, "conversations", "earlier.note")); err != nil {
			return fmt.Errorf("the earlier conversation is gone: %w", err)
		}
		made, err := filepath.Glob(filepath.Join(data, "conversations", "*.db"))
		if err != nil || len(made) == 0 {
			return fmt.Errorf("the run left no new conversation in the account home (%v)\n%s", err, w.report())
		}
		raw, err := os.ReadFile(filepath.Join(data, slice118LoginFile))
		if err != nil {
			return err
		}
		var login struct {
			Token map[string]any `json:"token"`
		}
		if err := json.Unmarshal(raw, &login); err != nil || login.Token["access_token"] != w.slice118().access || login.Token["refresh_token"] != w.slice118().refresh {
			return fmt.Errorf("the login in the account home is not the one the row wrote (%v)", err)
		}
		return nil
	})
	sc.Step(`^both prompts went to the one session that "session/new" returned$`, func() error {
		report, err := w.slice118ACP()
		if err != nil {
			return err
		}
		if report.Session == "" || len(report.Prompts) != 2 {
			return fmt.Errorf("session %q with %d prompts\n%s", report.Session, len(report.Prompts), w.report())
		}
		for _, prompt := range report.Prompts {
			for _, session := range prompt.Sessions {
				if session != report.Session {
					return fmt.Errorf("prompt %q was answered in session %q, not %q", prompt.Word, session, report.Session)
				}
			}
		}
		return nil
	})
	sc.Step(`^each prompt got its own reply from the stand-in in "agent_message_chunk" updates before its result, which had stop reason "([^"]*)"$`, func(stop string) error {
		report, err := w.slice118ACP()
		if err != nil {
			return err
		}
		for _, prompt := range report.Prompts {
			if prompt.Text != "stand-in reply to "+prompt.Word || prompt.Stop != stop {
				return fmt.Errorf("prompt %q got %q with stop reason %q", prompt.Word, prompt.Text, prompt.Stop)
			}
		}
		return nil
	})
}
