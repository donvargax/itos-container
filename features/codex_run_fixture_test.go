package features

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"
)

const (
	codexPrompt  = "Reply with the single word OK."
	codexWrapper = `set -e; CODEX_HOME="$(mktemp -d)"; ln -s /run/itos-container/codex-login/auth.json "$CODEX_HOME/auth.json"; export CODEX_HOME; exec "$0" "$@"`
)

// codexRunState is the person's own Codex setup under one directory P, and the
// markers the native rows scan for: P/.codex-login holds only the login, and
// P/.codex holds the rest of the person's Codex home with auth.json a link.
type codexRunState struct {
	person, loginDir, login, home, link string
	loginBody                           []byte
	loginInfo                           os.FileInfo
	access, refresh, access2, refresh2  string
	before, homeBefore                  map[string]string
	plans                               map[*credentialRunProject]credentialRunPlan
	controlBearer, controlRefresh       string
	receipts                            []egressReceipt
	controlled                          bool
	loginAfter                          []byte
	loginAfterInfo                      os.FileInfo
	loginEntriesAfter                   []string
	homeAfter                           map[string]string
	linkAfter, linkResolved             string
}

func codexNonce() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(random[:]), nil
}

// codexRefreshed is the pair the fake endpoint derives from a refresh token.
func codexRefreshed(refresh string) (string, string) {
	derive := func(label string) string {
		sum := sha256.Sum256([]byte(label + ":" + refresh))
		return "itos-synthetic-credential-" + hex.EncodeToString(sum[:])[:32]
	}
	return derive("access"), derive("refresh")
}

func codexLoginBody(access, refresh string) []byte {
	return []byte(`{"tokens":{"access_token":"` + access + `","refresh_token":"` + refresh + `"}}` + "\n")
}

func (f *credentialRunFixture) trackMarker(marker []byte) {
	index := len(f.needles)/4 + 1
	f.needles = append(f.needles, credentialRunNeedle{fmt.Sprintf("marker-%d-raw", index), bytes.Clone(marker)})
	for offset := range 3 {
		encoded := encodeOffset(marker, offset)
		f.needles = append(f.needles, credentialRunNeedle{fmt.Sprintf("marker-%d-base64-%d", index, offset), []byte(encoded[4 : len(encoded)-4])})
	}
}

func (f *credentialRunFixture) codexMarker() (string, error) {
	marker, err := f.marker()
	return string(bytes.TrimRight(marker, "\n")), err
}

// build makes the person's directories under the project and records every file.
func (st *codexRunState) build(f *credentialRunFixture, p *credentialRunProject) error {
	var err error
	st.person = filepath.Join(filepath.Dir(p.sourceDir), "person")
	st.loginDir, st.home = filepath.Join(st.person, ".codex-login"), filepath.Join(st.person, ".codex")
	st.login, st.link = filepath.Join(st.loginDir, "auth.json"), filepath.Join(st.home, "auth.json")
	for _, directory := range []string{st.person, st.loginDir, st.home, filepath.Join(st.home, "sessions")} {
		if err := os.Mkdir(directory, 0700); err != nil {
			return err
		}
	}
	if st.access, err = f.codexMarker(); err != nil {
		return err
	}
	if st.refresh, err = f.codexMarker(); err != nil {
		return err
	}
	st.loginBody = codexLoginBody(st.access, st.refresh)
	if err := os.WriteFile(st.login, st.loginBody, 0600); err != nil {
		return err
	}
	if st.loginInfo, err = os.Lstat(st.login); err != nil {
		return err
	}
	st.access2, st.refresh2 = codexRefreshed(st.refresh)
	f.trackMarker([]byte(st.access2))
	f.trackMarker([]byte(st.refresh2))
	for _, name := range []string{"config.toml", "AGENTS.md", filepath.Join("sessions", "rollout.jsonl")} {
		canary, err := f.codexMarker()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(st.home, name), []byte(canary+"\n"), 0600); err != nil {
			return err
		}
	}
	if err := os.Symlink(st.login, st.link); err != nil {
		return err
	}
	if st.before, err = codexTree(st.person); err != nil {
		return err
	}
	st.homeBefore, err = codexTree(st.home)
	return err
}

// codexTree records the hash, inode, mode and link count of every file under
// root, and the target of every link.
func codexTree(root string) (map[string]string, error) {
	tree := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		value := fmt.Sprintf("%v|%d", info.Mode(), info.Size())
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			value += "|link=" + target
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value += "|" + credentialRunHash(data) + "|" + inodeOf(info)
		default:
			value += "|" + inodeOf(info)
		}
		tree[path] = value
		return nil
	})
	return tree, err
}

func (w *world) codexRunCheckout(network string) error {
	f, err := w.openCredentialRun()
	if err != nil {
		return err
	}
	p, err := w.credentialRunProject(network, false)
	if err != nil {
		return err
	}
	st := &codexRunState{plans: map[*credentialRunProject]credentialRunPlan{}}
	f.codex = st
	if err := st.build(f, p); err != nil {
		return err
	}
	p.w.credentialApproval.grants = []credentialGrant{{Kind: "codex-auth", Source: st.login, Target: codexLoginTarget}}
	p.w.credentials.paths["codex-login"] = st.login
	if err := verifyCredentialRunFilesystem([]string{st.login}); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(p.w.doctor.checkout, "itos-container.yaml"), p.policy(), 0600); err != nil {
		return err
	}
	if err := p.seed("4"); err != nil {
		return err
	}
	if network == "allowlist" {
		if _, err := f.setupEgress(p); err != nil {
			return err
		}
	}
	return f.ready()
}

func (w *world) codexRunSecondProject() error {
	_, err := w.credentialRunProject("offline", false)
	return err
}

// codexRunControls installs the stand-in and a plan of its own nonce in every
// checkout, then gives it and every detector an independent positive control.
func (w *world) codexRunControls() error {
	f := w.credentialRun
	st := f.codex
	for _, p := range f.projects {
		if err := p.w.installNativeProbe("codex-stand-in", func(output string) error {
			return egressBuild(w.root, filepath.Join("features", "testdata", "credentials-run", "codex-stand-in"), output)
		}); err != nil {
			return err
		}
		nonce, err := codexNonce()
		if err != nil {
			return err
		}
		plan := map[string]string{"nonce": nonce}
		if f.egress != nil {
			name := f.egress.names[0]
			plan["certificate"] = string(f.egress.authority)
			plan["bearer"] = "https://" + name + "/v1/messages?n=" + nonce
			plan["refresh"] = "https://" + name + "/oauth/token?n=" + nonce
		}
		if err := os.WriteFile(filepath.Join(p.w.doctor.checkout, "codex-stand-in.json"), approvalJSON(plan), 0600); err != nil {
			return err
		}
		st.plans[p] = credentialRunPlan{Nonce: nonce}
	}
	if err := f.codexControlInspect(f.projects[0]); err != nil {
		return err
	}
	if f.egress != nil {
		if err := f.codexControlEndpoint(f.egress.names[0]); err != nil {
			return err
		}
	}
	st.controlled = true
	return f.positiveDetectors()
}

// codexControlInspect runs the stand-in in a fixture container over a control
// login directory, so a stand-in that cannot see a bound directory fails here.
func (f *credentialRunFixture) codexControlInspect(p *credentialRunProject) (retErr error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := filepath.Join(f.root, "codex-control")
	directory := filepath.Join(root, "login")
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	body := []byte("{\"control\":\"stand-in inspection\"}\n")
	if err := os.WriteFile(filepath.Join(directory, "auth.json"), body, 0600); err != nil {
		return err
	}
	nonce, err := codexNonce()
	if err != nil {
		return err
	}
	planFile := filepath.Join(root, "plan.json")
	if err := os.WriteFile(planFile, approvalJSON(map[string]string{"nonce": nonce}), 0600); err != nil {
		return err
	}
	bind := func(source, target string, readOnly bool) mount.Mount {
		return mount.Mount{Type: mount.TypeBind, Source: source, Target: target, ReadOnly: readOnly}
	}
	created, err := f.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: "codex-control-" + nonce,
		Config: &container.Config{
			Image: p.w.doctor.imageID, User: p.w.approval.uid + ":" + p.w.approval.gid,
			Entrypoint: []string{}, Cmd: []string{"/codex-stand-in", "inspect"},
			OpenStdin: true, StdinOnce: true, AttachStdin: true, AttachStdout: true, AttachStderr: true,
			Labels: map[string]string{"credrun.control": nonce}, Healthcheck: &container.HealthConfig{Test: []string{"NONE"}},
		},
		HostConfig: &container.HostConfig{
			NetworkMode: "none", ReadonlyRootfs: true, CapDrop: []string{"ALL"}, SecurityOpt: []string{"no-new-privileges"},
			Mounts: []mount.Mount{
				bind(filepath.Join(p.w.doctor.checkout, "codex-stand-in"), "/codex-stand-in", true),
				bind(planFile, "/workspace/codex-stand-in.json", true), bind(directory, codexLoginTarget, true),
			},
		},
	})
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := f.cli.ContainerRemove(ctx, created.ID, client.ContainerRemoveOptions{Force: true})
		retErr = errors.Join(retErr, err)
	}()
	attach, err := f.cli.ContainerAttach(ctx, created.ID, client.ContainerAttachOptions{Stream: true, Stdin: true, Stdout: true, Stderr: true})
	if err != nil {
		return err
	}
	defer attach.Close()
	if err := attach.Conn.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	if _, err := f.cli.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
		return err
	}
	if _, err := io.WriteString(attach.Conn, "exit 0\n"); err != nil {
		return err
	}
	var output, diagnostic bytes.Buffer
	if _, err := stdcopy.StdCopy(&output, &diagnostic, io.LimitReader(attach.Reader, 1<<20)); err != nil {
		return err
	}
	report, ok := credentialReport(output.Bytes(), nonce, "first")
	_, finished := credentialReport(output.Bytes(), nonce, "final")
	if !ok || !finished || report.Login != "present" || len(report.Entries) != 1 || report.Entries[0] != "auth.json" ||
		report.Hash != credentialRunHash(body) || report.UID != os.Geteuid() || report.GID != os.Getegid() || diagnostic.Len() != 0 {
		return errors.New("Codex stand-in did not report the bound control login directory")
	}
	return nil
}

// codexControlEndpoint sends one bearer and one refresh of its own, with
// control values that are never markers, and requires both receipts.
func (f *credentialRunFixture) codexControlEndpoint(name string) error {
	const bearer, refresh = "slice-66-fixture-control-access", "slice-66-fixture-control-refresh"
	st, e := f.codex, f.endpoint
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(f.egress.authority) {
		return errors.New("Codex control has no fixture authority")
	}
	send := func(request string) (string, error) {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", net.JoinHostPort(e.address.String(), "443"),
			&tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots, ServerName: name})
		if err != nil {
			return "", err
		}
		defer func() { _ = conn.Close() }()
		if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
			return "", err
		}
		if _, err := io.WriteString(conn, request); err != nil {
			return "", err
		}
		reply, err := io.ReadAll(io.LimitReader(conn, 8192))
		return string(reply), err
	}
	st.controlBearer, st.controlRefresh = "control-"+egressNonce(), "control-"+egressNonce()
	reply, err := send(fmt.Sprintf("POST /v1/messages?n=%s HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", st.controlBearer, name, bearer))
	if err != nil || !bytes.HasPrefix([]byte(reply), []byte("HTTP/1.1 200 ")) {
		return errors.New("Codex bearer control did not receive the expected endpoint response")
	}
	body := `{"grant_type":"refresh_token","refresh_token":"` + refresh + `"}`
	reply, err = send(fmt.Sprintf("POST /oauth/token?n=%s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", st.controlRefresh, name, len(body), body))
	if err != nil || !bytes.HasPrefix([]byte(reply), []byte("HTTP/1.1 200 ")) || !bytes.Contains([]byte(reply), []byte(`"refresh_token"`)) {
		return errors.New("Codex refresh control did not receive the expected endpoint response")
	}
	receipts, err := e.receipts()
	if err != nil {
		return err
	}
	var gotBearer, gotRefresh bool
	for _, r := range receipts {
		gotBearer = gotBearer || r.Kind == "bearer" && r.Nonce == st.controlBearer && r.Name == name && r.Handshake && r.Hash == credentialRunHash([]byte(bearer))
		gotRefresh = gotRefresh || r.Kind == "refresh" && r.Nonce == st.controlRefresh && r.Name == name && r.Handshake && r.Hash == credentialRunHash([]byte(refresh))
	}
	if !gotBearer || !gotRefresh {
		return errors.New("Codex controls did not record the expected bearer and refresh hashes")
	}
	return nil
}

func codexInspectArgv() []string { return []string{"/workspace/codex-stand-in", "inspect"} }

func codexStandInArgv() []string {
	return []string{"/bin/sh", "-c", codexWrapper, "/workspace/codex-stand-in", "exec", codexPrompt}
}

// codexRunInspection is row 22's When: run the stand-in in inspect mode, read
// plain and JSON status while it is parked, then release it with exit 0.
func (w *world) codexRunInspection() error {
	f := w.credentialRun
	p := f.projects[0]
	if err := f.arm(); err != nil {
		return err
	}
	if err := p.runDoctor(); err != nil {
		return err
	}
	r, err := p.startCredentialRun(f.codex.plans[p], codexInspectArgv())
	if err != nil {
		return err
	}
	if err := f.awaitAndObserve(p, r); err != nil {
		return err
	}
	if r.first.Nonce != "" {
		status := p.w.homeNativeInvoke("status")
		jsonStatus := p.w.homeNativeInvoke("status", "--json")
		r.status, r.jsonStatus = &status, &jsonStatus
		if err := errors.Join(status.err, jsonStatus.err); err != nil {
			return err
		}
	}
	exit := 0
	return f.finish(p, r, &exit)
}

// codexRunHeadless is row 23's When: run the documented wrapper around the
// stand-in through the owned proxy and keep the product's endpoint receipts.
func (w *world) codexRunHeadless() error {
	f := w.credentialRun
	st := f.codex
	p := f.projects[0]
	if err := f.arm(); err != nil {
		return err
	}
	if err := p.runDoctor(); err != nil {
		return err
	}
	r, err := p.startCredentialRun(st.plans[p], codexStandInArgv())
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
	for _, receipt := range receipts {
		if receipt.Nonce == st.controlBearer || receipt.Nonce == st.controlRefresh {
			continue
		}
		if receipt.Kind == "conn" || receipt.Kind == "nonce" || receipt.Kind == "redirect" {
			continue
		}
		st.receipts = append(st.receipts, receipt)
	}
	return st.readAfter()
}

// readAfter records the person's files once the run's cleanup is confirmed.
func (st *codexRunState) readAfter() error {
	var err error
	if st.loginAfter, err = os.ReadFile(st.login); err != nil {
		return err
	}
	if st.loginAfterInfo, err = os.Lstat(st.login); err != nil {
		return err
	}
	entries, err := os.ReadDir(st.loginDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		st.loginEntriesAfter = append(st.loginEntriesAfter, entry.Name())
	}
	if st.homeAfter, err = codexTree(st.home); err != nil {
		return err
	}
	if st.linkAfter, err = os.Readlink(st.link); err != nil {
		return err
	}
	st.linkResolved, err = filepath.EvalSymlinks(st.link)
	return err
}

func encodeOffset(marker []byte, offset int) string {
	return base64.StdEncoding.EncodeToString(append(bytes.Repeat([]byte("x"), offset), marker...))
}

func inodeOf(info os.FileInfo) string {
	stat := reflect.Indirect(reflect.ValueOf(info.Sys()))
	value := ""
	for _, name := range []string{"Ino", "Nlink", "Uid"} {
		if field := stat.FieldByName(name); field.IsValid() {
			value += fmt.Sprintf("%s=%v;", name, field.Interface())
		}
	}
	return value
}
