package features

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (w *world) credentialRunReady() error {
	f := w.credentialRun
	if !f.verified || !f.controlled {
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
		if _, issues := result["credentials"]; issues {
			return fmt.Errorf("project %d reported unexpected credential findings", i+1)
		}
		effective := object(approval["effective"])
		if effective["profile"] != p.w.approval.settings["profile"] ||
			!bytes.Equal(approvalJSON(effective["credentials"]), approvalJSON(p.w.approval.settings["credentials"])) {
			return fmt.Errorf("project %d did not report exactly the independently approved credential profile and grants", i+1)
		}
		_, present := effective["credentials"]
		if present != (p.source != "") {
			return fmt.Errorf("project %d reported unexpected credential grant presence", i+1)
		}
	}
	return nil
}

func credentialStageFile(path string) bool {
	parent := filepath.Dir(path)
	return filepath.Dir(parent) == "/dev/shm" && credentialStageName(filepath.Base(parent)) && filepath.Base(path) == "claude-token"
}

func credentialStageName(name string) bool {
	suffix, ok := strings.CutPrefix(name, "itos-container-")
	return ok && len(suffix) == 32 && strings.Trim(suffix, "0123456789abcdef") == ""
}

func credentialCannotOpen(report credentialRunReport, paths ...string) bool {
	for _, path := range paths {
		a := report.Forbidden[path]
		if a.Kind != "absent" && a.Kind != "denied" {
			return false
		}
	}
	return true
}

func credentialOriginalFile(path string, original []byte, before os.FileInfo) bool {
	actual, err := os.Lstat(path)
	if err != nil || before == nil || !actual.Mode().IsRegular() || actual.Mode() != before.Mode() || !os.SameFile(before, actual) {
		return false
	}
	content, err := os.ReadFile(path)
	return err == nil && bytes.Equal(content, original)
}

func (f *credentialRunFixture) scan(surface string, data []byte) error {
	if hits := f.hits(data); len(hits) != 0 {
		return fmt.Errorf("synthetic credential detector %s matched %s", hits[0], surface)
	}
	return nil
}

func (f *credentialRunFixture) scanTranscript(surface string, result *homeNativeResult) error {
	if result == nil || result.err != nil || len(result.out)+len(result.errout) == 0 {
		return fmt.Errorf("missing %s transcript", surface)
	}
	return errors.Join(f.scan(surface+" stdout", result.out), f.scan(surface+" stderr", result.errout))
}

func (f *credentialRunFixture) scanCredentialRunTrees(roots ...string) error {
	for _, root := range roots {
		if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return errors.New("could not read a provisioning surface file")
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			// A hostile filename is itself provisioning output. Scan it before
			// using it as a diagnostic label.
			if err := f.scan("provisioning filename", []byte(rel)); err != nil {
				return err
			}
			return f.scan("provisioning file "+rel, data)
		}); err != nil {
			return err
		}
	}
	return nil
}
