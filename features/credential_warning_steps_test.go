package features

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

const filesystemWarning = "credential.filesystem"

type expectedWarnings struct {
	entries []map[string]string
	omitted int
}

func warningExpectations(text string, omitted int) expectedWarnings {
	want := expectedWarnings{omitted: omitted}
	if strings.HasPrefix(text, "{eight longest}") {
		for i := 1; i <= 8; i++ {
			want.add("/"+strings.Repeat("<", 510)+strconv.Itoa(i), strings.Repeat("<", 64))
		}
		return want
	}
	for _, item := range strings.Split(text, "; ") {
		path, fs, _ := strings.Cut(strings.TrimSpace(item), " on ")
		if path == "{512-byte point}" {
			path = warningPoint(100)
		}
		want.add(path, fs)
	}
	return want
}

func warningPoint(last int) string {
	return "/checkout/" + strings.Repeat("a", 200) + "/" + strings.Repeat("a", 200) + "/" + strings.Repeat("a", last)
}

func (w *expectedWarnings) add(path, fs string) {
	w.entries = append(w.entries, map[string]string{"rule": filesystemWarning, "path": path, "filesystem": fs})
}

func (w expectedWarnings) check(obj map[string]any) error {
	var entries any
	_ = json.Unmarshal(approvalJSON(w.entries), &entries)
	count, present := obj["credential_warnings_omitted"]
	if !reflect.DeepEqual(obj["credential_warnings"], entries) ||
		present != (w.omitted != 0) || present && count != float64(w.omitted) {
		return fmt.Errorf("credential warning entries or omitted count differ")
	}
	return nil
}

func (w expectedWarnings) lines(prefix, conclusion string) []string {
	var lines []string
	for _, entry := range w.entries {
		lines = append(lines, fmt.Sprintf("%s warning credential.filesystem %q on %q: credential exposure through filesystems other than ext4, btrfs and xfs %s", prefix, entry["path"], entry["filesystem"], conclusion))
	}
	if w.omitted != 0 {
		lines = append(lines, fmt.Sprintf("%s warning credential.filesystem: %d more filesystem warnings omitted", prefix, w.omitted))
	}
	return lines
}

func warningLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, " warning credential.filesystem") {
			lines = append(lines, line)
		}
	}
	return lines
}

func warningObject(raw any) map[string]any {
	var obj map[string]any
	if text, ok := raw.(string); ok {
		_ = json.Unmarshal([]byte(text), &obj)
	}
	return obj
}

func (w *world) credentialWarningAdmissionSteps(sc *godog.ScenarioContext) {
	last := func() map[string]any {
		results := w.credentialApproval.admission.results
		return results[len(results)-1]
	}
	sc.Step(`^the varied admission succeeds exactly like its ext4 control apart from its credential warnings$`, func() error {
		f := w.credentialApproval.admission
		base, got := f.results[0], last()
		if base["Exit"] != float64(0) || got["Exit"] != base["Exit"] {
			return fmt.Errorf("admission exits differ: ext4 %v, varied %v", base["Exit"], got["Exit"])
		}
		if err := w.credentialAdmissionControls(1); err != nil {
			return err
		}
		for _, field := range []string{"Report", "Problems"} {
			if !reflect.DeepEqual(base[field], got[field]) {
				return fmt.Errorf("admission changed %s", field)
			}
		}
		for _, name := range []string{"engine opens", "prompts", "approval writes", "frozen publications", "source data reads"} {
			if object(base["Calls"])[name] != object(got["Calls"])[name] {
				return fmt.Errorf("admission changed call count for %s", name)
			}
		}
		if strings.Contains(f.command, "--json") {
			a, b := warningObject(base["Stdout"]), warningObject(got["Stdout"])
			if a == nil || b == nil {
				return fmt.Errorf("expected two JSON objects")
			}
			delete(b, "credential_warnings")
			delete(b, "credential_warnings_omitted")
			if !reflect.DeepEqual(a, b) {
				return fmt.Errorf("warning changed doctor JSON")
			}
		} else if base["Stdout"] != got["Stdout"] || strings.HasPrefix(f.command, "doctor") && json.Valid([]byte(strings.TrimSpace(got["Stdout"].(string)))) {
			return fmt.Errorf("warning changed plain admission stdout or mode")
		}
		var clean []string
		for _, line := range strings.Split(got["Stderr"].(string), "\n") {
			if !strings.Contains(line, " warning credential.filesystem") {
				clean = append(clean, line)
			}
		}
		if strings.Join(clean, "\n") != base["Stderr"] {
			return fmt.Errorf("warning changed other stderr lines")
		}
		return nil
	})
	sc.Step(`^the varied admission reports exactly the credential warnings "([^"]*)" with omitted count (\d+)$`, func(text string, omitted int) error {
		got := last()
		want := warningExpectations(text, omitted)
		if strings.Contains(w.credentialApproval.admission.command, "--json") {
			if err := want.check(warningObject(got["Stdout"])); err != nil {
				return err
			}
		}
		stderr := got["Stderr"].(string)
		if !reflect.DeepEqual(warningLines(stderr), want.lines("itos-container:", "is not checked")) {
			return fmt.Errorf("admission warning lines differ")
		}
		first := strings.Index(stderr, " warning credential.filesystem")
		for _, line := range strings.Split(stderr, "\n") {
			if strings.Contains(line, " warning credential.filesystem") {
				continue
			}
			at := strings.Index(stderr, line)
			if strings.Contains(line, "/credentials/") && at > first ||
				strings.Contains(line, "Review with itos container approve") && at < first {
				return fmt.Errorf("credential warning appears out of order")
			}
		}
		return nil
	})
	sc.Step(`^the varied admission reports no credential.filesystem problem$`, func() error {
		if credentialAdmissionProblemText(last(), filesystemWarning) != nil {
			return fmt.Errorf("filesystem warning is listed as a problem")
		}
		return nil
	})
	sc.Step(`^the accepted controls report no credential warning$`, func() error {
		for _, got := range w.credentialApproval.admission.results[:3] {
			obj := warningObject(got["Stdout"])
			if obj["credential_warnings"] != nil || obj["credential_warnings_omitted"] != nil || len(warningLines(got["Stderr"].(string))) != 0 {
				return fmt.Errorf("accepted filesystem produced a warning")
			}
		}
		return nil
	})
	sc.Step(`^the varied admission reads no source data and enumerates no state record$`, func() error {
		calls := object(last()["Calls"])
		for _, name := range []string{"source data reads", "state enumeration", "state metadata"} {
			if n, _ := calls[name].(float64); n != 0 {
				return fmt.Errorf("admission performed %s", name)
			}
		}
		return nil
	})
	sc.Step(`^the admission contract runs "([^"]*)" with the all-ext4 control then with filesystem layout "([^"]*)"$`, func(command, layout string) error {
		f := w.credentialApproval.admission
		f.command = command
		if err := w.credentialAdmissionRun(command, "", "", "", "", 0); err != nil {
			return err
		}
		f.configure = func(o *credentialObservation) { credentialWarningLayout(o, layout) }
		return w.credentialAdmissionRun(command, "", "", "", "", 0)
	})
	sc.Step(`^the admission contract runs "([^"]*)" with "overlay" at "source ancestor" in the "first" mount observation and claude-a "([^"]*)"$`, func(command, defect string) error {
		f := w.credentialApproval.admission
		f.command = command
		f.configure = func(o *credentialObservation) {
			const source = "/vault/claude-a"
			node := o.Nodes[source]
			switch defect {
			case "group-readable mode 0640":
				node.Mode = 0100640
			case "two links":
				node.Links = 2
			case "owner UID 1001":
				node.UID = 1001
			case "an alias inside the checkout":
				alias := node
				alias.Path, alias.MountID = "/checkout/alias", 1
				o.Nodes[alias.Path] = alias
			}
			o.Nodes[source] = node
		}
		return w.credentialAdmissionRun(command, "", "", "source ancestor|first", "overlay", 0)
	})
	sc.Step(`^the varied admission reports "([^"]*)" at "([^"]*)" with exit (\d+) and no usable approval candidate$`, func(rule, path string, exit int) error {
		if err := w.credentialAdmissionRefusal(rule, exit); err != nil {
			return err
		}
		r := last()
		obj := warningObject(r["Stdout"])
		problems, ok := obj["problems"].([]any)
		if !ok {
			problems, _ = r["Problems"].([]any)
		}
		for _, raw := range problems {
			if p := object(raw); p["rule"] == rule && p["path"] == path {
				return nil
			}
		}
		return fmt.Errorf("admission did not locate %s at %s", rule, path)
	})
	sc.Step(`^the refused admission publishes neither approval nor frozen input and reads no source data$`, w.credentialAdmissionNoPublication)
	w.credentialWarningPreflightSteps(sc, last)
}

func credentialWarningLayout(o *credentialObservation, layout string) {
	add := func(id int, point, fs string) {
		for i := range o.Mounts {
			o.Mounts[i] += fmt.Sprintf("%d 1 0:%d / %s rw - %s disk rw\n", id, id, point, fs)
		}
	}
	checkout := func(first, last string) {
		credentialAdmissionFilesystem(o, "checkout root|first", first, "/checkout", "/state")
		o.Mounts[1] = strings.Replace(o.Mounts[1], "/checkout rw - ext4", "/checkout rw - "+last, 1)
	}
	switch layout {
	case "tmpfs at / beside the ext4 root":
		for i := range o.Mounts {
			o.Mounts[i] = "2 0 0:2 / / rw - tmpfs tmpfs rw\n1 2 0:1 / / rw - ext4 disk rw\n"
		}
	case "fuse.sshfs at the source ancestor and overlay below the checkout":
		credentialAdmissionFilesystem(o, "source ancestor|first", "fuse.sshfs", "/checkout", "/state")
		o.Mounts[1] = o.Mounts[0]
		add(3, "/checkout/subtree", "overlay")
	case "overlay on nine mounts below the checkout":
		for i := 9; i > 0; i-- {
			add(i+1, fmt.Sprintf("/checkout/m%d", i), "overlay")
		}
	case "a 65-byte type at the checkout root":
		fs := strings.Repeat("x", 65)
		checkout(fs, fs)
	case "a type holding an escaped space at the checkout root":
		checkout(`fuse\040x`, `fuse\040x`)
	case "a mount point holding byte 0xff below the checkout":
		add(2, `/checkout/\377`, "overlay")
	case "overlay then fuse at the checkout root":
		checkout("overlay", "fuse")
	case "overlay at the checkout root in both observations":
		checkout("overlay", "overlay")
	case "a 512-byte mount point below the checkout":
		add(2, warningPoint(100), "overlay")
	case "a 513-byte mount point below the checkout":
		add(2, warningPoint(101), "overlay")
	}
}

func (w *world) credentialWarningObservationSteps(sc *godog.ScenarioContext) {
	sc.Step(`^its credential JSON reports exactly the claude-token grant at "([^"]*)", no problems and the credential warnings "([^"]*)" with omitted count (\d+)$`, func(source, warnings string, omitted int) error {
		obj, err := w.json()
		if err != nil {
			return err
		}
		want := []any{map[string]any{"kind": "claude-token", "source": w.credentials.paths[source], "target": "/run/itos-container/credentials/claude-token"}}
		if obj["ok"] != true || !reflect.DeepEqual(obj["credentials"], want) || !reflect.DeepEqual(obj["problems"], []any{}) {
			return fmt.Errorf("unexpected credential grants or problems")
		}
		return warningExpectations(warnings, omitted).check(obj)
	})
}

func (w *world) credentialWarningPreflightSteps(sc *godog.ScenarioContext, last func() map[string]any) {
	sc.Step(`^the admission contract runs the real local preflight for the approved claude grant with ext4 then "([^"]*)" at "([^"]*)" in the "([^"]*)" mount observation and publishes each first session intent$`, func(filesystem, placement, observation string) error {
		f := w.credentialApproval.admission
		f.prior, f.publish = "claude", true
		for _, fs := range []string{"ext4", filesystem} {
			if err := w.credentialAdmissionRun("preflight", "", "", placement+"|"+observation, fs, 0); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the varied preflight succeeds and its selection carries exactly the credential warnings "([^"]*)" with omitted count (\d+)$`, func(text string, omitted int) error {
		got := last()
		if got["Exit"] != float64(0) {
			return fmt.Errorf("varied preflight exited %v", got["Exit"])
		}
		want := warningExpectations(text, omitted)
		w.credentialApproval.warnings = want
		return want.check(object(object(got["Extra"])["selection"]))
	})
	sc.Step(`^the varied first intent record carries exactly those credential warnings and no omitted count member$`, func() error {
		return w.credentialApproval.warnings.check(warningObject(object(last()["Extra"])["intent"]))
	})
	sc.Step(`^the ext4 first intent record has neither credential warning member$`, func() error {
		control := w.credentialApproval.admission.results[0]
		obj := warningObject(object(control["Extra"])["intent"])
		if _, entries := obj["credential_warnings"]; entries || obj == nil {
			return fmt.Errorf("ext4 intent missing or has warning entries")
		}
		if _, omitted := obj["credential_warnings_omitted"]; omitted {
			return fmt.Errorf("ext4 intent has omitted count")
		}
		return nil
	})
	sc.Step(`^the next valid save keeps the recorded warnings byte for byte while saves that add change or drop them are refused$`, func() error {
		control := object(w.credentialApproval.admission.results[0]["Extra"])
		extra := object(last()["Extra"])
		if control["save"] != true || control["immutable"] != true || extra["save"] != true || extra["immutable"] != true {
			return fmt.Errorf("warning record did not survive valid save or accepted altered warnings")
		}
		return w.credentialApproval.warnings.check(warningObject(extra["savedIntent"]))
	})
	sc.Step(`^the preflight contract reads no source data and opens the engine exactly as often as its ext4 control$`, func() error {
		a := object(w.credentialApproval.admission.results[0]["Extra"])
		b := object(last()["Extra"])
		if a["engines"] != float64(1) || b["engines"] != a["engines"] || a["sourceData"] != float64(0) || b["sourceData"] != a["sourceData"] {
			return fmt.Errorf("warning changed preflight access")
		}
		return nil
	})
}
