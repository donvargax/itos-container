package features

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
)

func (w *world) codexRunNativeSteps(sc lifecycleStepRegistrar) {
	sc.Step(`^a CI Codex checkout whose host Codex home links auth.json into a private login directory, with matching "([^"]*)" approval$`, w.codexRunCheckout)
	sc.Step(`^a second independent approved version three project requests no credentials$`, w.codexRunSecondProject)
	sc.Step(`^the trusted Codex stand-in, its plan and every marker detector have independent positive controls$`, w.codexRunControls)
	sc.Step(`^the product inspects with JSON doctor then runs the Codex stand-in inspection through active plain and JSON status$`, w.codexRunInspection)
	sc.Step(`^the native fixture verification passed and JSON doctor reported every readiness check and the Codex source ready without a login directory warning$`, w.codexRunReady)
	sc.Step(`^the worker's only host binds are the checkout anchor and one read-write bind of the approved login directory at the fixed Codex path with all existing hardening$`, w.codexRunBinds)
	sc.Step(`^the stand-in reports as the non-root host UID that the bound directory holds only auth.json with the source's exact hash$`, w.codexRunDirectory)
	sc.Step(`^no controller-set environment or argv holds a login marker or sets CODEX_HOME$`, w.codexRunEnvironment)
	sc.Step(`^plain and JSON status show the codex-auth grant its login directory and the Codex disclosure and the record names that directory$`, w.codexRunStatus)
	sc.Step(`^the worker inspect Engine API traffic run output status session records and the checkout hold no login or canary marker nor any base64-offset encoding$`, func() error { return w.codexRunSurfaces(true) })
	sc.Step(`^run returns the observed workload exit (\d+) after confirmed removal of the worker and every other owned resource$`, w.codexRunExit)
	sc.Step(`^every file under the person's Codex directories is byte for byte unchanged with the same inode and the link unchanged$`, w.codexRunUnchanged)

	sc.Step(`^the product inspects with JSON doctor then runs the documented headless Codex command line with the stand-in as its harness$`, w.codexRunHeadless)
	sc.Step(`^the worker's command is exactly the documented Codex wrapper followed by the stand-in and its prompt$`, w.codexRunCommand)
	sc.Step(`^the stand-in reports a private CODEX_HOME under /tmp whose auth.json links to the bound login file$`, w.codexRunPrivateHome)
	sc.Step(`^the fake endpoint received through the owned proxy exactly one product bearer whose hash is the source access token's$`, func() error { return w.codexRunReceipt("bearer") })
	sc.Step(`^the fake endpoint received through the owned proxy exactly one product refresh whose hash is the source refresh token's$`, func() error { return w.codexRunReceipt("refresh") })
	sc.Step(`^the stand-in reports it saved the refreshed login by renaming a temporary file over the bound auth.json$`, w.codexRunSaved)
	sc.Step(`^after cleanup the approved host auth.json is a new private regular file holding exactly the refreshed login and the host link still resolves to it$`, w.codexRunRefreshedFile)
	sc.Step(`^the login directory holds only auth.json and the other files under the person's Codex home are byte for byte unchanged$`, w.codexRunOthersUnchanged)
	sc.Step(`^the worker inspect Engine API traffic run output session records and the checkout hold no login or canary marker nor any base64-offset encoding$`, func() error { return w.codexRunSurfaces(false) })

	sc.Step(`^the product inspects both projects with JSON doctor then runs both stand-in inspections concurrently and stops the Codex project while the other remains active$`, w.codexRunBoth)
	sc.Step(`^the no-grant worker has no login directory bind and its stand-in reports the fixed Codex path absent$`, w.codexRunNoGrant)
	sc.Step(`^stopping the Codex project removes only its own resources while the no-grant worker stays running$`, w.codexRunStopped)
	sc.Step(`^the no-grant run finishes and the fixture removes the Codex project's grant and independently seeds its matching no-grant approval$`, w.credentialRunRemoveGrant)
	sc.Step(`^the product runs a stand-in inspection in the Codex project's same checkout and project identity$`, w.codexRunLater)
	sc.Step(`^that later run has a fresh session with no login directory bind and its stand-in reports the fixed Codex path absent$`, w.codexRunLaterSession)
	sc.Step(`^every run confirms its owned cleanup and every file under the person's Codex directories is byte for byte unchanged$`, w.codexRunAllClean)
}

func (st *codexRunState) underPerson(path string) bool {
	return path == st.person || strings.HasPrefix(path, st.person+"/")
}

func (st *codexRunState) underHome(path string) bool {
	return path == st.home || strings.HasPrefix(path, st.home+"/")
}

func (w *world) codexRunReady() error {
	f := w.credentialRun
	st := f.codex
	if !f.verified || !f.controlled || !st.controlled {
		return errors.New("native fixture verification or positive controls were not recorded")
	}
	for i, p := range f.projects {
		if p.doctor == nil || p.doctor.exit != 0 {
			return fmt.Errorf("project %d JSON doctor did not exit successfully", i+1)
		}
		result := credentialRunObject(p.doctor.out)
		inspection, approval := object(result["inspection"]), object(result["approval"])
		problems, list := result["problems"].([]any)
		if result["ok"] != true || !list || len(problems) != 0 || inspection["ready"] != true ||
			len(object(inspection["checkout"])) == 0 || len(object(inspection["engine"])) == 0 ||
			len(object(inspection["image"])) == 0 || approval["status"] != "matching" {
			return fmt.Errorf("project %d did not report full readiness and matching approval", i+1)
		}
		if _, findings := result["credentials"]; findings {
			return fmt.Errorf("project %d reported unexpected credential findings", i+1)
		}
		if _, warned := result["codex_login_warnings"]; warned {
			return fmt.Errorf("project %d reported a login directory warning", i+1)
		}
		effective := object(approval["effective"])
		if effective["profile"] != p.w.approval.settings["profile"] ||
			!bytes.Equal(approvalJSON(effective["credentials"]), approvalJSON(p.w.approval.settings["credentials"])) {
			return fmt.Errorf("project %d did not report exactly the independently approved credential profile and grants", i+1)
		}
		_, present := effective["credentials"]
		if present != (len(p.w.credentialApproval.grants) != 0) {
			return fmt.Errorf("project %d reported unexpected credential grant presence", i+1)
		}
	}
	return nil
}

func (w *world) codexRunBinds() error {
	f := w.credentialRun
	st := f.codex
	p := f.projects[0]
	r := p.runs[0]
	if r.observed == nil || r.observed.worker == nil || r.observed.worker.HostConfig == nil {
		return credentialRunFailure(r, "worker was not observed")
	}
	if err := st.bindsOnly(r.observed.worker); err != nil {
		return err
	}
	return credentialRunHardened(r.observed.worker, p, codexInspectArgv())
}

// bindsOnly reads the worker's requested and materialized mounts: the checkout
// anchor, the worker tmpfs and exactly one read-write bind of the login directory.
func (st *codexRunState) bindsOnly(c *container.InspectResponse) error {
	anchor, tmp, login := 0, 0, 0
	for _, m := range c.Mounts {
		switch {
		case m.Destination == "/workspace" && m.Type == mount.TypeVolume && m.RW:
			anchor++
		case m.Destination == "/tmp" && m.Type == mount.TypeTmpfs && m.RW:
			tmp++
		case m.Destination == codexLoginTarget && m.Type == mount.TypeBind && m.RW && m.Source == st.loginDir && m.Propagation == mount.PropagationRPrivate:
			login++
		default:
			return fmt.Errorf("worker has an unexpected materialized mount at %s", m.Destination)
		}
		if st.underHome(m.Source) {
			return errors.New("a worker mount reaches the person's Codex home")
		}
	}
	if anchor != 1 || tmp != 1 || login != 1 || len(c.HostConfig.Mounts) != 2 {
		return errors.New("worker mounts are not exactly the anchor, the worker tmpfs and one login directory")
	}
	anchor, login = 0, 0
	for _, m := range c.HostConfig.Mounts {
		switch {
		case m.Target == "/workspace" && m.Type == mount.TypeVolume && !m.ReadOnly && m.VolumeOptions != nil && m.VolumeOptions.NoCopy:
			anchor++
		case m.Target == codexLoginTarget && m.Type == mount.TypeBind && !m.ReadOnly && m.Source == st.loginDir &&
			m.BindOptions == nil && m.VolumeOptions == nil && m.TmpfsOptions == nil && m.ImageOptions == nil && m.Consistency == "":
			login++
		default:
			return fmt.Errorf("worker requested an unexpected mount at %s", m.Target)
		}
	}
	if anchor != 1 || login != 1 {
		return errors.New("requested mounts are not exactly the anchor and one login directory bind")
	}
	return nil
}

func (w *world) codexRunDirectory() error {
	f := w.credentialRun
	st := f.codex
	r := f.projects[0].runs[0]
	if r.first.Nonce == "" || r.first.UID != os.Geteuid() || r.first.GID != os.Getegid() || r.first.Login != "present" ||
		!slices.Equal(r.first.Entries, []string{"auth.json"}) || r.first.Hash != credentialRunHash(st.loginBody) {
		return credentialRunFailure(r, "stand-in did not report the bound directory holding only the source")
	}
	return nil
}

func (w *world) codexRunEnvironment() error {
	f := w.credentialRun
	r := f.projects[0].runs[0]
	config, err := claudeWorkerConfig(r)
	if err != nil {
		return err
	}
	for _, entry := range config.Env {
		if name, _, _ := strings.Cut(entry, "="); name == "CODEX_HOME" {
			return errors.New("the controller set CODEX_HOME")
		}
	}
	return errors.Join(f.scan("worker environment", approvalJSON(config.Env)), f.scan("worker argv", approvalJSON(config.Cmd)))
}

func (w *world) codexRunRecords() ([]map[string]any, error) {
	f := w.credentialRun
	p := f.projects[0]
	matches, err := filepath.Glob(filepath.Join(f.state, "itos-container", "intents", p.w.approval.project, "*.json"))
	if err != nil {
		return nil, err
	}
	var records []map[string]any
	for _, path := range matches {
		if strings.HasSuffix(path, ".egress.json") {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		records = append(records, credentialRunObject(data))
	}
	return records, nil
}

func (w *world) codexRunStatus() error {
	f := w.credentialRun
	st := f.codex
	r := f.projects[0].runs[0]
	if r.status == nil || r.jsonStatus == nil || r.session == "" {
		return errors.New("active status was not observed")
	}
	plain := strings.ReplaceAll(string(r.status.out), "\r\n", "\n")
	for _, line := range []string{
		"credentials: codex-auth source=" + credentialApprovalEscape(string(approvalJSON(st.login))) + " target=" + string(approvalJSON(codexLoginTarget)),
		"credentials: codex-auth directory=" + credentialApprovalEscape(string(approvalJSON(st.loginDir))) + " read-write",
		codexLoginDisclosure,
	} {
		if !strings.Contains(plain, line+"\n") {
			return fmt.Errorf("plain status lacks %q", line)
		}
	}
	sessions, _ := credentialRunObject(r.jsonStatus.out)["sessions"].([]any)
	shown := false
	for _, entry := range sessions {
		session := object(entry)
		if session["id"] != r.session {
			continue
		}
		grants, _ := session["credentials"].([]any)
		shown = len(grants) == 1 && object(grants[0])["kind"] == "codex-auth" && object(grants[0])["source"] == st.login && object(grants[0])["target"] == codexLoginTarget
	}
	if !shown {
		return errors.New("JSON status does not show the codex-auth grant")
	}
	records, err := w.codexRunRecords()
	if err != nil {
		return err
	}
	if len(records) != 1 || records[0]["codex_login"] != st.loginDir {
		return errors.New("the session record does not name the login directory")
	}
	return nil
}

func (w *world) codexRunSurfaces(status bool) error {
	f := w.credentialRun
	if err := w.scanCredentialRunSurfaces(false); err != nil {
		return err
	}
	r := f.projects[0].runs[0]
	if status {
		if err := errors.Join(f.scanTranscript("plain active status", r.status), f.scanTranscript("JSON active status", r.jsonStatus)); err != nil {
			return err
		}
	}
	records, err := w.codexRunRecords()
	if err != nil {
		return err
	}
	for _, record := range records {
		if err := f.scan("session record", approvalJSON(record)); err != nil {
			return err
		}
	}
	return nil
}

func (w *world) codexRunExit(exit int) error {
	r := w.credentialRun.projects[0].runs[0]
	if !r.clean || !r.finished || r.session == "" || r.final.Nonce == "" || r.exit != exit {
		return credentialRunFailure(r, "run did not return the observed exit after owned cleanup")
	}
	return nil
}

func (w *world) codexRunUnchanged() error {
	st := w.credentialRun.codex
	after, err := codexTree(st.person)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(st.before, after) {
		return errors.New("a file under the person's Codex directories changed")
	}
	return nil
}

func (w *world) codexRunCommand() error {
	r := w.credentialRun.projects[0].runs[0]
	config, err := claudeWorkerConfig(r)
	if err != nil {
		return err
	}
	if len(config.Entrypoint) != 0 || !slices.Equal(config.Cmd, codexStandInArgv()) {
		return errors.New("worker command did not match the stand-in argv and empty entrypoint")
	}
	doc, err := os.ReadFile(filepath.Join(w.root, "docs", "CLI.md"))
	if err != nil {
		return err
	}
	_, section, found := strings.Cut(string(doc), "\n### Headless Codex\n")
	section, _, _ = strings.Cut(section, "\n### ")
	line := "itos container run -- /bin/sh -c '" + codexWrapper + `' codex exec "<prompt>"`
	if !found || !strings.Contains(section, "\x60\x60\x60sh\n"+line+"\n\x60\x60\x60") {
		return errors.New("CLI documentation does not contain the exact headless Codex wrapper")
	}
	return nil
}

func (w *world) codexRunPrivateHome() error {
	r := w.credentialRun.projects[0].runs[0]
	home := r.first.CodexHome
	if r.first.Nonce == "" || !strings.HasPrefix(home, "/tmp/") || strings.Contains(home[len("/tmp/"):], "/") ||
		r.first.Link != codexLoginTarget+"/auth.json" {
		return credentialRunFailure(r, "stand-in did not report a private CODEX_HOME linked to the bound login file")
	}
	return nil
}

// codexRunReceipt requires exactly one product receipt of the kind, through the
// owned proxy to the approved name, whose hash is the source token's.
func (w *world) codexRunReceipt(kind string) error {
	f := w.credentialRun
	st := f.codex
	p := f.projects[0]
	r := p.runs[0]
	if err := codexThroughProxy(f, r); err != nil {
		return err
	}
	want := credentialRunHash([]byte(st.access))
	if kind == "refresh" {
		want = credentialRunHash([]byte(st.refresh))
	}
	var family []egressReceipt
	for _, receipt := range st.receipts {
		if strings.HasPrefix(receipt.Kind, kind) {
			family = append(family, receipt)
		}
	}
	if len(family) != 1 {
		return fmt.Errorf("endpoint did not record exactly one product %s", kind)
	}
	receipt := family[0]
	if receipt.Kind != kind || !receipt.Handshake || receipt.Name != f.egress.names[0] || receipt.Nonce != r.plan.Nonce || receipt.Hash != want {
		return fmt.Errorf("product %s did not match the approved name and the source token's hash", kind)
	}
	return nil
}

func codexThroughProxy(f *credentialRunFixture, r *credentialRunProcess) error {
	if r.first.Nonce == "" || r.first.Bearer != 200 || r.first.Refresh != 200 || r.observed == nil || r.observed.proxy == nil ||
		r.observed.proxy.NetworkSettings == nil || r.observed.worker == nil || r.observed.worker.NetworkSettings == nil || r.observed.worker.Config == nil {
		return credentialRunFailure(r, "stand-in did not report its requests through the owned proxy")
	}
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

func (w *world) codexRunSaved() error {
	r := w.credentialRun.projects[0].runs[0]
	if r.first.Nonce == "" || !r.first.Saved || r.first.Link != codexLoginTarget+"/auth.json" {
		return credentialRunFailure(r, "stand-in did not report saving the refreshed login through the link")
	}
	return nil
}

func fileOwner(info os.FileInfo) (uint32, bool) {
	field := reflect.Indirect(reflect.ValueOf(info.Sys())).FieldByName("Uid")
	if !field.IsValid() || !field.CanUint() {
		return 0, false
	}
	return uint32(field.Uint()), true
}

func fileLinks(info os.FileInfo) (uint64, bool) {
	field := reflect.Indirect(reflect.ValueOf(info.Sys())).FieldByName("Nlink")
	if !field.IsValid() || !field.CanUint() {
		return 0, false
	}
	return field.Uint(), true
}

func (w *world) codexRunRefreshedFile() error {
	st := w.credentialRun.codex
	info := st.loginAfterInfo
	uid, uidOK := fileOwner(info)
	links, linksOK := fileLinks(info)
	if info == nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || !uidOK || uid != uint32(os.Geteuid()) || !linksOK || links != 1 ||
		os.SameFile(st.loginInfo, info) {
		return errors.New("the approved host file is not a new private regular file")
	}
	if !bytes.Equal(st.loginAfter, codexLoginBody(st.access2, st.refresh2)) {
		return errors.New("the approved host file does not hold exactly the refreshed login")
	}
	resolved, err := filepath.EvalSymlinks(st.login)
	if err != nil || st.linkAfter != st.login || st.linkResolved != resolved {
		return errors.New("the host link no longer resolves to the approved file")
	}
	return nil
}

func (w *world) codexRunOthersUnchanged() error {
	st := w.credentialRun.codex
	if !slices.Equal(st.loginEntriesAfter, []string{"auth.json"}) {
		return fmt.Errorf("the login directory holds %v", st.loginEntriesAfter)
	}
	if !reflect.DeepEqual(st.homeBefore, st.homeAfter) {
		return errors.New("a file under the person's Codex home changed")
	}
	return nil
}

func (w *world) codexRunBoth() error {
	f := w.credentialRun
	st := f.codex
	if err := f.arm(); err != nil {
		return err
	}
	for _, p := range f.projects {
		if err := p.runDoctor(); err != nil {
			return err
		}
	}
	for _, p := range f.projects {
		if _, err := p.startCredentialRun(st.plans[p], codexInspectArgv()); err != nil {
			return err
		}
	}
	allLive := true
	for _, p := range f.projects {
		if err := f.awaitAndObserve(p, p.runs[0]); err != nil {
			return err
		}
		allLive = allLive && p.runs[0].first.Nonce != ""
	}
	for _, p := range f.projects {
		if p.runs[0].first.Nonce == "" {
			if err := f.finish(p, p.runs[0], nil); err != nil {
				return err
			}
		}
	}
	if !allLive {
		return nil
	}
	first, second := f.projects[0], f.projects[1]
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	before, err := second.engine(f.cli).owned(ctx)
	if err != nil {
		return err
	}
	slices.Sort(before)
	if session := first.runs[0].session; session != "" {
		stop := first.w.homeNativeInvoke("stop", session)
		first.stop = &stop
		if stop.err != nil {
			return stop.err
		}
		if stop.exit == 0 {
			if err := f.finish(first, first.runs[0], nil); err != nil {
				return err
			}
		}
	}
	r := second.runs[0]
	if r.observed == nil || r.observed.worker == nil {
		return nil
	}
	after, err := second.engine(f.cli).owned(ctx)
	if err != nil {
		return err
	}
	slices.Sort(after)
	if !slices.Equal(before, after) {
		return nil
	}
	var raw json.RawMessage
	if err := second.w.doctor.real.read("/containers/"+r.observed.worker.ID+"/json", &raw, 200); err != nil {
		return err
	}
	r.peerSurvived = object(credentialRunObject(raw)["State"])["Running"] == true
	return nil
}

// codexNoLogin reports that no mount reaches the login directory or anything
// under the person's directory, and the stand-in saw the fixed path absent.
func (w *world) codexNoLogin(r *credentialRunProcess) error {
	st := w.credentialRun.codex
	if r.first.Nonce == "" || r.first.UID != os.Geteuid() || r.first.Login != "absent" || len(r.first.Entries) != 0 || r.first.Hash != "" || !credentialRunMounts(r, false) {
		return credentialRunFailure(r, "worker did not prove the fixed Codex path absent with only the anchor mount")
	}
	for _, m := range r.observed.worker.Mounts {
		if m.Destination == codexLoginTarget || st.underPerson(m.Source) {
			return errors.New("a mount reaches the Codex login directory or the person's directory")
		}
	}
	for _, m := range r.observed.worker.HostConfig.Mounts {
		if m.Target == codexLoginTarget || st.underPerson(m.Source) {
			return errors.New("a requested mount reaches the Codex login directory or the person's directory")
		}
	}
	return nil
}

func (w *world) codexRunNoGrant() error {
	return w.codexNoLogin(w.credentialRun.projects[1].runs[0])
}

func (w *world) codexRunStopped() error {
	f := w.credentialRun
	first, second := f.projects[0], f.projects[1]
	if first.stop == nil || first.stop.exit != 0 || !first.runs[0].clean || !second.runs[0].peerSurvived {
		return errors.New("stop did not remove just the Codex project's resources while the no-grant worker stayed running")
	}
	return nil
}

func (w *world) codexRunLater() error {
	f := w.credentialRun
	p := f.projects[0]
	if err := f.arm(); err != nil {
		return err
	}
	r, err := p.startCredentialRun(f.codex.plans[p], codexInspectArgv())
	if err != nil {
		return err
	}
	f.later = r
	if err := f.awaitAndObserve(p, r); err != nil {
		return err
	}
	exit := 0
	return f.finish(p, r, &exit)
}

func (w *world) codexRunLaterSession() error {
	f := w.credentialRun
	r := f.later
	if r.session == "" || r.session == f.projects[0].runs[0].session {
		return credentialRunFailure(r, "later run did not have a fresh session")
	}
	return w.codexNoLogin(r)
}

func (w *world) codexRunAllClean() error {
	f := w.credentialRun
	for _, p := range f.projects {
		for index, r := range p.runs {
			if !r.clean || !r.finished || r.session == "" || (index != 0 || p.stop == nil) && (r.final.Nonce == "" || r.exit != 0) {
				return credentialRunFailure(r, "owned cleanup or workload completion was not observed")
			}
		}
	}
	return w.codexRunUnchanged()
}
