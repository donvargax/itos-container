package features

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// T-120 pins the devcontainer CLI through mise.toml and installs it in the engine shards.
// These rules read the files as text, so no TOML module is needed.

const (
	devcontainerInstallStep = "Install devcontainer CLI"
	devcontainerVersionStep = "Devcontainer CLI version"
)

var (
	miseActionUse     = regexp.MustCompile(`^jdx/mise-action@[0-9a-f]{40}$`)
	miseActionComment = regexp.MustCompile(`(?m)^\s*- name: ` + devcontainerInstallStep + `\n\s+uses: jdx/mise-action@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	miseReleaseExact  = regexp.MustCompile(`^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$`)
	miseToolLine      = regexp.MustCompile(`^"npm:@devcontainers/cli" = "[0-9]+\.[0-9]+\.[0-9]+"$`)
	miseOrCLIUse      = regexp.MustCompile(`\bmise\b|\bdevcontainer\s+[a-z-]`)
)

// miseTomlIssues holds item 1's shape: a [tools] table with the one pinned CLI line.
func miseTomlIssues(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{"mise.toml unreadable: " + err.Error()}
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) != 2 || lines[0] != "[tools]" || !miseToolLine.MatchString(lines[1]) {
		return []string{"mise.toml must hold exactly [tools] and one exact-version npm:@devcontainers/cli line"}
	}
	return nil
}

// devcontainerCLIWorkflowIssues holds the rules of item 2 for ci.yml, and the shape of mise.toml.
func devcontainerCLIWorkflowIssues(data []byte) []string {
	var w engineWorkflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		return []string{err.Error()}
	}
	issues := miseTomlIssues("../mise.toml")
	require := func(ok bool, issue string) {
		if !ok {
			issues = append(issues, issue)
		}
	}
	steps := w.Jobs["engine-shard"].Steps
	install, version := -1, -1
	for i, step := range steps {
		switch step.Name {
		case devcontainerInstallStep:
			install = i
		case devcontainerVersionStep:
			version = i
		}
	}
	if install < 0 {
		issues = append(issues, "devcontainer install step missing")
	} else {
		step := steps[install]
		require(miseActionUse.MatchString(step.Uses), "devcontainer install action must be pinned by a full commit SHA")
		require(miseActionComment.Match(data), "devcontainer install action needs its release tag as a trailing comment")
		require(len(step.With) == 1 && miseReleaseExact.MatchString(step.With["version"]), "devcontainer install inputs must be one exact mise release version")
		require(step.If == "" && !step.ContinueOnError && len(step.Env) == 0 && step.Timeout == 3, "devcontainer install step options")
	}
	if version < 0 {
		issues = append(issues, "devcontainer version step missing")
	} else {
		step := steps[version]
		require(step.Shell == "bash" && step.Timeout == 1 && step.If == "" && step.Uses == "" && len(step.Env) == 0 && !step.ContinueOnError, "devcontainer version step options")
		require(strings.Contains(step.Run, "mise.toml") && strings.Contains(step.Run, "devcontainer --version"), "devcontainer version step must compare mise.toml's pin with devcontainer --version")
	}
	if install >= 0 && version >= 0 {
		ordered := install == 3 && version == 4 && steps[2].Name == "Docker server preflight" && steps[5].Name == "Prepare engine fixture registry"
		require(ordered, "devcontainer step order: after Docker server preflight, before fixture preparation")
	}
	for name, job := range w.Jobs {
		if name == "engine-shard" {
			continue
		}
		for _, step := range job.Steps {
			if strings.HasPrefix(step.Uses, "jdx/mise-action") || miseOrCLIUse.MatchString(step.Run) {
				issues = append(issues, "devcontainer CLI used outside the engine shard job, in "+name)
			}
		}
	}
	return issues
}

// smokeCLIIssues holds the Claude smoke job to the engine job's pinned install:
// its doctor, approve and run need the CLI (slice-97), and it never runs it itself.
func smokeCLIIssues(ci, smoke []byte) []string {
	var engine, other engineWorkflow
	if err := yaml.Unmarshal(ci, &engine); err != nil {
		return []string{err.Error()}
	}
	if err := yaml.Unmarshal(smoke, &other); err != nil {
		return []string{err.Error()}
	}
	var pinned workflowStep
	for _, step := range engine.Jobs["engine-shard"].Steps {
		if step.Name == devcontainerInstallStep {
			pinned = step
		}
	}
	installs, issues := 0, []string{}
	for _, job := range other.Jobs {
		for _, step := range job.Steps {
			if step.Name == devcontainerInstallStep && step.Uses == pinned.Uses && maps.Equal(step.With, pinned.With) {
				installs++
			} else if strings.HasPrefix(step.Uses, "jdx/mise-action") {
				issues = append(issues, "e2e-claude.yml installs mise other than by the engine job's step")
			}
		}
	}
	if installs != 1 {
		issues = append(issues, "e2e-claude.yml needs the engine job's devcontainer CLI install step once")
	}
	if regexp.MustCompile(`\bdevcontainer\s+[a-z-]+\s+--`).Match(smoke) {
		issues = append(issues, "e2e-claude.yml runs devcontainer itself")
	}
	return issues
}

func TestEngineWorkflowDevcontainerCLI(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("real files", func(t *testing.T) {
		for _, issue := range devcontainerCLIWorkflowIssues(data) {
			t.Error(issue)
		}
		release, err := os.ReadFile("../.github/workflows/release.yml")
		if err != nil {
			t.Fatal(err)
		}
		if miseOrCLIUse.Match(release) {
			t.Error("release.yml installs mise or runs devcontainer")
		}
		smoke, err := os.ReadFile("../.github/workflows/e2e-claude.yml")
		if err != nil {
			t.Fatal(err)
		}
		for _, issue := range smokeCLIIssues(data, smoke) {
			t.Error(issue)
		}
		if without := strings.Replace(string(smoke), devcontainerInstallStep, "Something else", 1); len(smokeCLIIssues(data, []byte(without))) == 0 {
			t.Error("a smoke job without the pinned install step passed")
		}
	})

	installStep := func(w *engineWorkflow, change func(*workflowStep)) {
		changeStep(w, "engine-shard", devcontainerInstallStep, change)
	}
	versionStep := func(w *engineWorkflow, change func(*workflowStep)) {
		changeStep(w, "engine-shard", devcontainerVersionStep, change)
	}
	dropStep := func(name string) func(*engineWorkflow) {
		return func(w *engineWorkflow) {
			j := w.Jobs["engine-shard"]
			for i, s := range j.Steps {
				if s.Name == name {
					j.Steps = append(j.Steps[:i:i], j.Steps[i+1:]...)
					break
				}
			}
			w.Jobs["engine-shard"] = j
		}
	}
	for _, tc := range []struct {
		name, issue string
		breakIt     func(*engineWorkflow)
	}{
		{"missing install step", "install step missing", dropStep(devcontainerInstallStep)},
		{"tag pinned action", "pinned by a full commit SHA", func(w *engineWorkflow) { installStep(w, func(s *workflowStep) { s.Uses = "jdx/mise-action@v3" }) }},
		{"missing version input", "exact mise release", func(w *engineWorkflow) { installStep(w, func(s *workflowStep) { s.With = nil }) }},
		{"ranged version input", "exact mise release", func(w *engineWorkflow) {
			installStep(w, func(s *workflowStep) { s.With = map[string]string{"version": "latest"} })
		}},
		{"second with key", "exact mise release", func(w *engineWorkflow) {
			installStep(w, func(s *workflowStep) { s.With["install"] = "false" })
		}},
		{"missing version step", "version step missing", dropStep(devcontainerVersionStep)},
		{"steps in the other order", "step order", func(w *engineWorkflow) {
			j := w.Jobs["engine-shard"]
			j.Steps[3], j.Steps[4] = j.Steps[4], j.Steps[3]
			w.Jobs["engine-shard"] = j
		}},
		{"ignored install failure", "install step options", func(w *engineWorkflow) { installStep(w, func(s *workflowStep) { s.ContinueOnError = true }) }},
		{"conditional install", "install step options", func(w *engineWorkflow) { installStep(w, func(s *workflowStep) { s.If = "false" }) }},
		{"ignored version failure", "version step options", func(w *engineWorkflow) { versionStep(w, func(s *workflowStep) { s.ContinueOnError = true }) }},
		{"conditional version", "version step options", func(w *engineWorkflow) { versionStep(w, func(s *workflowStep) { s.If = "false" }) }},
		{"install in the platform job", "outside the engine shard", func(w *engineWorkflow) {
			j := w.Jobs["platform"]
			j.Steps = append(j.Steps, workflowStep{Uses: "jdx/mise-action@7e2b3c3d1450331892809a84e22e30e3f52c1e92"})
			w.Jobs["platform"] = j
		}},
		{"install in the ci job", "outside the engine shard", func(w *engineWorkflow) {
			j := w.Jobs["ci"]
			j.Steps = append(j.Steps, workflowStep{Uses: "jdx/mise-action@7e2b3c3d1450331892809a84e22e30e3f52c1e92"})
			w.Jobs["ci"] = j
		}},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			var broken engineWorkflow
			if err := yaml.Unmarshal(data, &broken); err != nil {
				t.Fatal(err)
			}
			tc.breakIt(&broken)
			fixture, err := yaml.Marshal(broken)
			if err != nil {
				t.Fatal(err)
			}
			if issues := strings.Join(devcontainerCLIWorkflowIssues(fixture), "; "); !strings.Contains(issues, tc.issue) {
				t.Errorf("negative control missed %q: %s", tc.issue, issues)
			}
		})
	}

	for _, tc := range []struct{ name, content string }{
		{"second tool", "[tools]\n\"npm:@devcontainers/cli\" = \"0.86.0\"\nnode = \"22\"\n"},
		{"range version", "[tools]\n\"npm:@devcontainers/cli\" = \"^0.86\"\n"},
		{"no tools table", "\"npm:@devcontainers/cli\" = \"0.86.0\"\n"},
		{"second table", "[tools]\n\"npm:@devcontainers/cli\" = \"0.86.0\"\n[settings]\n"},
	} {
		t.Run("reject mise.toml with "+tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "mise.toml")
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if issues := miseTomlIssues(path); len(issues) == 0 {
				t.Error("negative control missed")
			}
		})
	}
	t.Run("accept another exact version, comments and blank lines", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "mise.toml")
		if err := os.WriteFile(path, []byte("# why\n\n[tools]\n\"npm:@devcontainers/cli\" = \"1.2.3\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if issues := miseTomlIssues(path); len(issues) != 0 {
			t.Error(issues)
		}
	})

	t.Run("version step run text", func(t *testing.T) {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Skip("no bash on this machine")
		}
		var workflow engineWorkflow
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			t.Fatal(err)
		}
		var run string
		for _, step := range workflow.Jobs["engine-shard"].Steps {
			if step.Name == devcontainerVersionStep {
				run = step.Run
			}
		}
		if run == "" {
			t.Fatal("no version step run text")
		}
		for _, tc := range []struct {
			name, mise, printed string
			wantOK              bool
		}{
			{"matching version", "[tools]\n\"npm:@devcontainers/cli\" = \"0.86.0\"\n", "0.86.0", true},
			{"other version", "[tools]\n\"npm:@devcontainers/cli\" = \"0.86.0\"\n", "0.85.0", false},
			{"no pin", "[tools]\n", "0.86.0", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				bin := filepath.Join(dir, "bin")
				if err := os.Mkdir(bin, 0o700); err != nil {
					t.Fatal(err)
				}
				fake := "#!/bin/sh\nprintf '%s\\n' '" + tc.printed + "'\n"
				for name, content := range map[string]string{
					filepath.Join(bin, "devcontainer"): fake,
					filepath.Join(dir, "mise.toml"):    tc.mise,
					filepath.Join(dir, "step.sh"):      run,
				} {
					if err := os.WriteFile(name, []byte(content), 0o700); err != nil {
						t.Fatal(err)
					}
				}
				cmd := exec.Command(bash, "--noprofile", "--norc", "-eo", "pipefail", filepath.Join(dir, "step.sh"))
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
				out, err := cmd.CombinedOutput()
				if tc.wantOK && err != nil {
					t.Errorf("the step failed: %v\n%s", err, out)
				}
				if !tc.wantOK && err == nil {
					t.Errorf("the step passed:\n%s", out)
				}
			})
		}
	})
}
