package features

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

// Slice-87: the approval identity holds the checkout by root and inodes only.
// These steps compute every device-free byte from fixture inputs and independent
// stat observations; none calls the product's canonicalizer.
func (w *world) approvalDeviceSteps(sc *godog.ScenarioContext) {
	sc.Step(`^doctor inspects the checkout as JSON and approve records doctor's exact fingerprint$`, w.deviceDoctorApprove)
	sc.Step(`^doctor's effective checkout is exactly root, inode and git_inode with the fixture's observed values$`, w.deviceEffectiveCheckout)
	sc.Step(`^doctor's fingerprint is the independently calculated device-free fingerprint$`, w.deviceFingerprint)
	sc.Step(`^the only active approval is at the independently calculated device-free project path with the independently calculated record bytes at generation "([^"]*)"$`, w.deviceOnlyApproval)
	sc.Step(`^a seeded device-free matching approval at generation "([^"]*)"$`, func(g string) error {
		if err := w.approvalSeed(g, false); err != nil {
			return err
		}
		if w.doctor.engine.offline != nil {
			return w.seedControlLocations()
		}
		return nil
	})
	sc.Step(`^doctor inspects the checkout as JSON and then itos-container runs "([^"]*)"$`, func(args string) error {
		if err := w.deviceInspect(); err != nil {
			return err
		}
		return w.runWith(w.env(), args)
	})
	sc.Step(`^doctor reports approval "([^"]*)" at generation "([^"]*)" with exit 0$`, w.deviceDoctorMatching)
	sc.Step(`^the protected run snapshot is exactly the seeded device-free approval at generation "([^"]*)"$`, w.runSnapshot)
	sc.Step(`^the session's protected intent record anchors the checkout at the device and inode the fixture observes$`, w.deviceAnchor)
	sc.Step(`^an approval of the current settings in the earlier format with device and git_device placed "([^"]*)"$`, w.deviceEarlierRecord)
	sc.Step(`^doctor reports approval "([^"]*)" and run refuses approval "([^"]*)" with exit 1, both naming "([^"]*)"$`, w.deviceRefusals)
	sc.Step(`^the earlier-format record keeps its bytes and no other approval record or frozen input is produced$`, w.deviceEarlierUnchanged)
}

// deviceCheckout is the independently observed identity the approval holds.
func deviceCheckout(full map[string]any) map[string]any {
	return map[string]any{"root": full["root"], "inode": full["inode"], "git_inode": full["git_inode"]}
}

func (w *world) deviceInspect() error {
	if err := w.runDoctor(w.env(), "doctor", "--json"); err != nil {
		return err
	}
	a := w.approval
	a.doctorOut, a.doctorExit = w.stdout, w.exit
	return nil
}

func (w *world) deviceDoctorView() (map[string]any, error) {
	var obj map[string]any
	if err := json.Unmarshal([]byte(w.approval.doctorOut), &obj); err != nil {
		return nil, fmt.Errorf("doctor output is not JSON: %w\n%s", err, w.approval.doctorOut)
	}
	view, ok := obj["approval"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("doctor output has no approval object\n%s", w.approval.doctorOut)
	}
	return view, nil
}

func (w *world) deviceDoctorApprove() error {
	if err := w.approvalOracle(); err != nil {
		return err
	}
	if err := w.deviceInspect(); err != nil {
		return err
	}
	view, err := w.deviceDoctorView()
	if err != nil {
		return err
	}
	fingerprint, _ := view["fingerprint"].(string)
	if err := w.runDoctor(w.env(), "approve", "--json", "--fingerprint="+fingerprint); err != nil {
		return err
	}
	return w.exitsWith(0)
}

func (w *world) deviceEffectiveCheckout() error {
	view, err := w.deviceDoctorView()
	if err != nil {
		return err
	}
	effective, _ := view["effective"].(map[string]any)
	identity, err := doctorCheckoutIdentity(w.doctor.checkout)
	if err != nil {
		return err
	}
	want := deviceCheckout(identity)
	if !bytes.Equal(approvalJSON(effective["checkout"]), approvalJSON(want)) {
		return fmt.Errorf("approval.effective.checkout = %s, want %s", approvalJSON(effective["checkout"]), approvalJSON(want))
	}
	return nil
}

func (w *world) deviceFingerprint() error {
	view, err := w.deviceDoctorView()
	if err != nil {
		return err
	}
	if view["fingerprint"] != w.approval.fingerprint {
		return fmt.Errorf("doctor fingerprint = %v, want %s", view["fingerprint"], w.approval.fingerprint)
	}
	return nil
}

func (w *world) approvalsRoot() string {
	return filepath.Dir(filepath.Dir(w.approval.record))
}

func (w *world) deviceOnlyApproval(generation string) error {
	if err := w.approvalStored(generation); err != nil {
		return err
	}
	entries, err := os.ReadDir(w.approvalsRoot())
	if err != nil {
		return err
	}
	if len(entries) != 1 || entries[0].Name() != w.approval.project {
		return fmt.Errorf("approvals holds %d entries, want only %s", len(entries), w.approval.project)
	}
	return nil
}

func (w *world) deviceDoctorMatching(status, generation string) error {
	a := w.approval
	if a.doctorExit != 0 {
		return fmt.Errorf("doctor exit = %d\n%s", a.doctorExit, a.doctorOut)
	}
	view, err := w.deviceDoctorView()
	if err != nil {
		return err
	}
	if view["status"] != status || view["generation"] != generation {
		return fmt.Errorf("doctor approval = %v at generation %v, want %s at %s\n%s", view["status"], view["generation"], status, generation, a.doctorOut)
	}
	return nil
}

func (w *world) deviceAnchor() error {
	state := w.doctor.env["XDG_STATE_HOME"]
	if state == "" {
		state = filepath.Join(w.doctor.env["HOME"], ".local/state")
	}
	dir := filepath.Join(state, "itos-container", "intents", w.approval.project)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("no intent records for the project: %w", err)
	}
	var records []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") && !strings.HasSuffix(e.Name(), ".egress.json") {
			records = append(records, e.Name())
		}
	}
	if len(records) != 1 {
		return fmt.Errorf("intent records = %v, want exactly one", records)
	}
	data, err := os.ReadFile(filepath.Join(dir, records[0]))
	if err != nil {
		return err
	}
	var record struct{ Anchor map[string]string }
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	identity, err := doctorCheckoutIdentity(w.doctor.checkout)
	if err != nil {
		return err
	}
	if record.Anchor["device"] != identity["device"] || record.Anchor["inode"] != identity["inode"] || identity["device"] == "" {
		return fmt.Errorf("anchor = %v, want device %v inode %v", record.Anchor, identity["device"], identity["inode"])
	}
	return nil
}

// deviceEarlierRecord writes what the earlier build would have approved: the same
// settings with the checkout's device and git_device, under the project hash that
// included them, then places it as the scenario row says.
func (w *world) deviceEarlierRecord(placement string) error {
	a := w.approval
	if err := w.approvalOracle(); err != nil {
		return err
	}
	full, err := doctorCheckoutIdentity(w.doctor.checkout)
	if err != nil {
		return err
	}
	settings := approvalClone(a.settings)
	settings["checkout"] = full
	project := approvalHash(map[string]any{"schema": 1, "uid": a.uid, "checkout": full})
	record := approvalJSON(map[string]any{"schema": 1, "project": project, "generation": "1", "fingerprint": "sha256:" + approvalHash(settings), "settings": settings})
	root := w.approvalsRoot()
	switch placement {
	case "at the project path keyed with the device":
		a.earlier = filepath.Join(root, project, "current.json")
	case "at the device-free project path":
		a.earlier = a.record
	default:
		return fmt.Errorf("unknown placement %q", placement)
	}
	if err := writeManifestFixture(a.earlier, record, 0600); err != nil {
		return err
	}
	a.earlierBytes = record
	if w.doctor.engine.offline != nil {
		if err := w.seedControlLocations(); err != nil {
			return err
		}
	}
	return w.approvalCapture()
}

func (w *world) deviceRefusals(doctorStatus, runStatus, guidance string) error {
	a := w.approval
	if a.doctorOut == "" {
		return fmt.Errorf("doctor was not inspected")
	}
	view, err := w.deviceDoctorView()
	if err != nil {
		return err
	}
	if view["status"] != doctorStatus {
		return fmt.Errorf("doctor approval = %v, want %s\n%s", view["status"], doctorStatus, a.doctorOut)
	}
	if err := w.exitsWith(1); err != nil {
		return err
	}
	if !strings.Contains(w.stdout+w.stderr, runStatus) || !strings.Contains(w.stdout+w.stderr, guidance) {
		return fmt.Errorf("run did not refuse %s naming %q\n%s", runStatus, guidance, w.report())
	}
	return nil
}

func (w *world) deviceEarlierUnchanged() error {
	a := w.approval
	data, err := os.ReadFile(a.earlier)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, a.earlierBytes) {
		return fmt.Errorf("earlier-format record changed")
	}
	return w.approvalSameTree()
}
