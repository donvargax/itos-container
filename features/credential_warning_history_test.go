package features

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) credentialWarningHistorySteps(sc *godog.ScenarioContext) {
	sc.Step(`^the seeded intent record also carries the credential warnings "([^"]*)" with omitted count (\d+)$`, func(text string, omitted int) error {
		want := warningExpectations(text, omitted)
		w.credentialApproval.warnings = want
		size := 0
		if strings.HasSuffix(text, "in a 65536-byte record") {
			size = 65536
		}
		if err := w.editCredentialIntent(size, want.apply); err != nil {
			return err
		}
		return w.recoveryCapture()
	})
	check := func(result doctorResult) error {
		obj := warningObject(result.stdout)
		sessions, _ := obj["sessions"].([]any)
		if len(sessions) != 1 {
			return fmt.Errorf("missing credential session")
		}
		return w.credentialApproval.warnings.check(object(sessions[0]))
	}
	sc.Step(`^JSON status lists exactly the recorded credential warnings and omitted count for that session$`, func() error {
		return check(w.approval.results[1])
	})
	sc.Step(`^plain status prints exactly the recorded credential warning lines after the session's credential grant lines$`, func() error {
		text := w.approval.results[0].stdout
		lines := w.credentialApproval.warnings.lines("session "+w.recoveryLocal.id, "was not checked")
		if !reflect.DeepEqual(warningLines(text), lines) {
			return fmt.Errorf("plain status warning lines differ")
		}
		first := strings.Index(text, lines[0])
		for _, g := range w.credentialApproval.grants {
			if at := strings.LastIndex(text, g.Source); at < 0 || at >= first {
				return fmt.Errorf("plain status warning did not follow frozen grants")
			}
		}
		return nil
	})
	sc.Step(`^status is invoked then the fixture applies the recorded warning defect "([^"]*)" and invokes status again$`, func(defect string) error {
		if err := w.runDoctor(w.env(), "status", "--json"); err != nil {
			return err
		}
		w.approval.results = []doctorResult{{stdout: w.stdout, stderr: w.stderr, exit: w.exit}}
		size := 0
		if defect == "the eight longest warnings in a 65537-byte record" {
			size = 65537
		}
		if err := w.editCredentialIntent(size, func(record map[string]any) { warningDefect(record, defect) }); err != nil {
			return err
		}
		if err := w.recoveryCapture(); err != nil {
			return err
		}
		return w.runDoctor(w.env(), "status", "--json")
	})
	sc.Step(`^the first status lists exactly the seeded credential warnings$`, func() error {
		return check(w.approval.results[0])
	})
}

func (w expectedWarnings) apply(record map[string]any) {
	record["credential_warnings"] = w.entries
	delete(record, "credential_warnings_omitted")
	if w.omitted != 0 {
		record["credential_warnings_omitted"] = w.omitted
	}
}

func (w *world) editCredentialIntent(size int, edit func(map[string]any)) error {
	path := w.sessionRecordPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	edit(record)
	data, err = json.Marshal(record)
	if err != nil {
		return err
	}
	if size != 0 {
		if len(data) > size {
			return fmt.Errorf("record already exceeds fixture size")
		}
		data = append(data[:len(data)-1], strings.Repeat(" ", size-len(data))+"}"...)
	}
	return os.WriteFile(path, data, 0600)
}

func warningDefect(record map[string]any, defect string) {
	const warnings = "credential_warnings"
	const omitted = "credential_warnings_omitted"
	entry := object(record[warnings].([]any)[0])
	series := func(n int, count any) {
		var list expectedWarnings
		for i := 1; i <= n; i++ {
			list.add(fmt.Sprintf("/m%d", i), "overlay")
		}
		list.apply(record)
		if count != nil {
			record[omitted] = count
		}
	}
	switch defect {
	case "nine warnings without an omitted count":
		series(9, nil)
	case "two warnings out of order":
		var list expectedWarnings
		list.add("/m2", "overlay")
		list.add("/m1", "overlay")
		list.apply(record)
	case "a repeated warning":
		record[warnings] = []any{entry, entry}
	case "an empty warnings array":
		record[warnings] = []any{}
	case "a rule other than credential.filesystem":
		entry["rule"] = "credential.owner"
	case "an extra member in the warning":
		entry["extra"] = "x"
	case "a relative path":
		entry["path"] = "vault"
	case "a path with a dot-dot component":
		entry["path"] = "/vault/../source"
	case "a filesystem containing a space":
		entry["filesystem"] = "fuse x"
	case "a 65-byte filesystem":
		entry["filesystem"] = strings.Repeat("a", 65)
	case "an omitted count of 2 beside one warning":
		record[omitted] = 2
	case "an omitted count of 0 beside eight warnings":
		series(8, 0)
	case "an omitted count of 2 without warnings":
		delete(record, warnings)
		record[omitted] = 2
	case "an omitted count written as a string beside eight warnings":
		series(8, "2")
	case "a 513-byte path":
		entry["path"] = "/vault/" + strings.Repeat("a", 506)
	case "the eight longest warnings in a 65537-byte record":
		warningExpectations("{eight longest}", 32760).apply(record)
	}
}
