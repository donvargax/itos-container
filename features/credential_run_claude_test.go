package features

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
)

const (
	claudeWrapper = `set -e; CLAUDE_CODE_OAUTH_TOKEN="$(cat /run/itos-container/credentials/claude-token)"; export CLAUDE_CODE_OAUTH_TOKEN; exec "$0" "$@"`
	claudePrompt  = "Reply with the single word OK."
)

func (w *world) claudeStandInSteps(sc lifecycleStepRegistrar) {
	sc.Step(`^the trusted Claude stand-in and its plan are in the checkout and the fake endpoint records a control bearer hash$`, w.prepareClaudeStandIn)
	sc.Step(`^the product inspects with JSON doctor then runs the documented headless Claude command line with the stand-in as its harness$`, w.runClaudeStandIn)
	sc.Step(`^the worker's command is exactly the documented wrapper followed by the stand-in and its prompt$`, w.claudeStandInCommand)
	sc.Step(`^the worker's environment sets no CLAUDE_CODE_OAUTH_TOKEN and neither its environment nor its argv holds the marker$`, w.claudeStandInEnvironment)
	sc.Step(`^the stand-in reports one successful request through the owned proxy to the approved name$`, w.claudeStandInRequest)
	sc.Step(`^the fake endpoint received exactly one product bearer whose hash is the source's without its final newlines$`, w.claudeStandInBearer)
	sc.Step(`^the worker inspect Engine API traffic run output run records and the checkout hold neither the raw marker nor any base64-offset encoding$`, func() error {
		return w.scanCredentialRunSurfaces(false)
	})
}

func claudeStandInArgv() []string {
	return []string{"/bin/sh", "-c", claudeWrapper, "/workspace/claude-stand-in", "-p", claudePrompt}
}

func (w *world) prepareClaudeStandIn() error {
	f := w.credentialRun
	p := f.projects[0]
	if err := p.w.installNativeProbe("claude-stand-in", func(output string) error {
		return egressBuild(w.root, filepath.Join("features", "testdata", "credentials-run", "claude-stand-in"), output)
	}); err != nil {
		return err
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	nonce := hex.EncodeToString(random[:])
	name := f.egress.names[0]
	body := approvalJSON(map[string]string{
		"url":         "https://" + name + "/v1/messages?n=" + nonce,
		"certificate": string(f.egress.authority), "nonce": nonce,
	})
	if err := os.WriteFile(filepath.Join(p.w.doctor.checkout, "claude-stand-in.json"), body, 0600); err != nil {
		return err
	}
	f.claudePlan = credentialRunPlan{Nonce: nonce}
	if err := f.controlClaudeBearer(name); err != nil {
		return err
	}
	return f.positiveDetectors()
}

func (f *credentialRunFixture) controlClaudeBearer(name string) error {
	const value = "slice-65-fixture-control"
	nonce := "control-" + egressNonce()
	e := f.endpoint
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(f.egress.authority) {
		return errors.New("Claude control has no fixture authority")
	}
	dial := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(dial, "tcp", net.JoinHostPort(e.address.String(), "443"), &tls.Config{
		MinVersion: tls.VersionTLS12, RootCAs: roots, ServerName: name,
	})
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(conn, "POST /v1/messages?n=%s HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", nonce, name, value); err != nil {
		return err
	}
	reply, err := io.ReadAll(io.LimitReader(conn, 8192))
	if err != nil || !bytes.HasPrefix(reply, []byte("HTTP/1.1 200 ")) || !bytes.HasSuffix(reply, []byte("\r\n\r\n"+e.nonce)) {
		return errors.New("Claude control did not receive the expected endpoint response")
	}
	receipts, err := e.receipts()
	if err != nil {
		return err
	}
	for _, receipt := range receipts {
		if receipt.Kind == "bearer" && receipt.Nonce == nonce && receipt.Name == name && receipt.Handshake &&
			receipt.Hash == credentialRunHash([]byte(value)) {
			f.claudeControlNonce = nonce
			return nil
		}
	}
	return errors.New("Claude control did not record the expected bearer hash")
}

func (w *world) runClaudeStandIn() error {
	f := w.credentialRun
	p := f.projects[0]
	if err := f.arm(); err != nil {
		return err
	}
	if err := p.runDoctor(); err != nil {
		return err
	}
	r, err := p.startCredentialRun(f.claudePlan, claudeStandInArgv())
	if err != nil {
		return err
	}
	if err := f.connectEgress(p, r); err != nil {
		return err
	}
	if err := f.awaitAndObserve(p, r); err != nil {
		return err
	}
	exit := 0
	if err := f.finish(p, r, &exit); err != nil {
		return err
	}
	receipts, err := f.endpoint.receipts()
	if err != nil {
		return err
	}
	skippedControl := false
	for _, receipt := range receipts {
		if !skippedControl && receipt.Kind == "bearer" && receipt.Nonce == f.claudeControlNonce {
			skippedControl = true
			continue
		}
		if strings.HasPrefix(receipt.Kind, "bearer") {
			r.bearerReceipts = append(r.bearerReceipts, receipt)
		}
	}
	return nil
}

func claudeWorkerConfig(r *credentialRunProcess) (*container.Config, error) {
	var inspect struct{ Config *container.Config }
	if json.Unmarshal(r.workerRaw, &inspect) != nil || inspect.Config == nil {
		return nil, credentialRunFailure(r, "worker configuration could not be observed")
	}
	return inspect.Config, nil
}

func (w *world) claudeStandInCommand() error {
	r := w.credentialRun.projects[0].runs[0]
	config, err := claudeWorkerConfig(r)
	if err != nil {
		return err
	}
	if len(config.Entrypoint) != 0 || !slices.Equal(config.Cmd, claudeStandInArgv()) {
		return errors.New("worker command did not match the stand-in argv and empty entrypoint")
	}
	doc, err := os.ReadFile(filepath.Join(w.root, "docs", "CLI.md"))
	if err != nil {
		return err
	}
	_, sectionBody, found := strings.Cut(string(doc), "\n### Headless Claude Code\n")
	sectionBody, _, _ = strings.Cut(sectionBody, "\n### ")
	line := "itos container run -- /bin/sh -c '" + claudeWrapper + `' claude -p "<prompt>"`
	if !found || !strings.Contains(sectionBody, "\x60\x60\x60sh\n"+line+"\n\x60\x60\x60") {
		return errors.New("CLI documentation does not contain the exact headless wrapper")
	}
	return nil
}

func (w *world) claudeStandInEnvironment() error {
	f := w.credentialRun
	config, err := claudeWorkerConfig(f.projects[0].runs[0])
	if err != nil {
		return err
	}
	for _, entry := range config.Env {
		name, _, _ := strings.Cut(entry, "=")
		if name == "CLAUDE_CODE_OAUTH_TOKEN" {
			return errors.New("the controller set the Claude token environment variable")
		}
	}
	return errors.Join(f.scan("worker environment", approvalJSON(config.Env)), f.scan("worker argv", approvalJSON(config.Cmd)))
}

func (w *world) claudeStandInRequest() error {
	f := w.credentialRun
	r := f.projects[0].runs[0]
	if r.first.Nonce == "" || r.first.Status != http.StatusOK || r.first.Reply != f.endpoint.nonce ||
		r.observed == nil || r.observed.proxy == nil || r.observed.proxy.NetworkSettings == nil ||
		r.observed.worker == nil || r.observed.worker.NetworkSettings == nil || r.observed.worker.Config == nil {
		return credentialRunFailure(r, "stand-in did not report a successful request through the owned proxy")
	}
	// The product's internal network is the worker's only network and the only
	// one it shares with the proxy. The fixture attached the proxy elsewhere.
	for name := range r.observed.worker.NetworkSettings.Networks {
		attachment := r.observed.proxy.NetworkSettings.Networks[name]
		if attachment != nil && attachment.IPAddress.Is4() {
			host := net.JoinHostPort(attachment.IPAddress.String(), "3128")
			if r.first.Proxy == host && slices.Contains(r.observed.worker.Config.Env, "HTTPS_PROXY=http://"+host) {
				return nil
			}
		}
	}
	return errors.New("stand-in proxy did not match the owned proxy on the worker network")
}

func (w *world) claudeStandInBearer() error {
	f := w.credentialRun
	p := f.projects[0]
	r := p.runs[0]
	if len(r.bearerReceipts) != 1 {
		return errors.New("endpoint did not record exactly one product bearer")
	}
	receipt := r.bearerReceipts[0]
	want := credentialRunHash(bytes.TrimRight(p.originalSource, "\n"))
	if receipt.Kind != "bearer" || !receipt.Handshake || receipt.Name != f.egress.names[0] ||
		receipt.Nonce != r.plan.Nonce || receipt.Hash != want {
		return errors.New("product bearer did not match the approved name and trimmed source hash")
	}
	return nil
}
