package features

import (
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const coverageGuard = "${{ needs.engine-shard.result == 'success' && (github.event_name != 'pull_request' || !github.event.pull_request.draft) && (github.event_name != 'workflow_dispatch' || inputs.red_scenarios == '') }}"
const counterGuard = "${{ success() && (github.event_name != 'workflow_dispatch' || inputs.red_scenarios == '') }}"

// coverageWorkflowIssues holds the coverage job and the shard steps that feed it: the job needs the
// shards, runs the floors once with the shards' counters, and is skipped only by a scoped red
// selection, whose shards legitimately have no counters; the shards write and upload theirs only
// outside such a selection.
func coverageWorkflowIssues(data []byte) []string {
	var w engineWorkflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		return []string{err.Error()}
	}
	var issues []string
	require := func(ok bool, issue string) {
		if !ok {
			issues = append(issues, issue)
		}
	}
	job := w.Jobs["coverage"]
	require(job.Name == "Coverage floors" && job.Runner == "ubuntu-latest" && slices.Equal(job.Needs, []string{"engine-shard"}) && job.Timeout == 60 && !job.ContinueOnError, "coverage job identity")
	require(job.If == coverageGuard, "coverage job guard")
	floors := false
	for _, step := range job.Steps {
		if step.Name == "Coverage floors" {
			floors = step.Run == "tools/bin/pinned itos-cc coverage floors" && step.Env["ITOS_CONTAINER_ENGINE_COUNTERS"] == "${{ runner.temp }}/engine-counters" && !step.ContinueOnError && step.If == ""
		}
	}
	require(floors, "coverage floors command")
	merged, uploaded := 0, 0
	for _, step := range w.Jobs["engine-shard"].Steps {
		switch step.Name {
		case "Merge engine counters":
			merged++
			require(step.If == counterGuard && !step.ContinueOnError, "shard counter steps")
		case "Upload engine counters":
			uploaded++
			require(step.If == counterGuard && !step.ContinueOnError && step.With["name"] == "engine-counters-${{ matrix.shard }}" && step.With["if-no-files-found"] == "error", "shard counter steps")
		}
	}
	require(merged == 1 && uploaded == 1, "shard counter steps")
	return issues
}

// TestCoverageWorkflowRejectsEachBrokenRequirement breaks the workflow one requirement at a time,
// so each new rule of the coverage split fails a check when it is lost.
func TestCoverageWorkflowRejectsEachBrokenRequirement(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, issue   string
		breakWorkflow func(*engineWorkflow)
	}{
		{"release without coverage dependency", "release prerequisites", func(w *engineWorkflow) {
			j := w.Jobs["release"]
			j.Needs = []string{"ci", "engine", "platform"}
			w.Jobs["release"] = j
		}},
		{"ci without coverage dependency", "ci dependency", func(w *engineWorkflow) {
			j := w.Jobs["ci"]
			j.Needs = []string{"engine"}
			w.Jobs["ci"] = j
		}},
		{"ci ignoring coverage", "coverage result propagation", func(w *engineWorkflow) {
			changeStep(w, "ci", "Require coverage floors", func(s *workflowStep) { s.Run = "true" })
		}},
		{"ci accepting skipped coverage anywhere", "coverage result propagation", func(w *engineWorkflow) {
			changeStep(w, "ci", "Require coverage floors", func(s *workflowStep) { s.Run = `test "$COVERAGE_RESULT" != failure` })
		}},
		{"coverage that runs no floors", "coverage floors command", func(w *engineWorkflow) {
			changeStep(w, "coverage", "Coverage floors", func(s *workflowStep) { s.Run = "true" })
		}},
		{"coverage without the shards' counters", "coverage floors command", func(w *engineWorkflow) {
			changeStep(w, "coverage", "Coverage floors", func(s *workflowStep) { delete(s.Env, "ITOS_CONTAINER_ENGINE_COUNTERS") })
		}},
		{"coverage on after a scoped red selection", "coverage job guard", func(w *engineWorkflow) {
			j := w.Jobs["coverage"]
			j.If = strings.ReplaceAll(j.If, " && (github.event_name != 'workflow_dispatch' || inputs.red_scenarios == '')", "")
			w.Jobs["coverage"] = j
		}},
		{"shard counters merged after a scoped red selection", "shard counter steps", func(w *engineWorkflow) {
			changeStep(w, "engine-shard", "Merge engine counters", func(s *workflowStep) { s.If = "${{ success() }}" })
		}},
		{"Linux platform running the scenarios again", "preserve ordinary full suite", func(w *engineWorkflow) {
			changeStep(w, "platform", "Tests", func(s *workflowStep) { s.Run = "go test ./... -count=1 -timeout=20m" })
		}},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			var broken engineWorkflow
			if err := yaml.Unmarshal(data, &broken); err != nil {
				t.Fatal(err)
			}
			tc.breakWorkflow(&broken)
			fixture, err := yaml.Marshal(broken)
			if err != nil {
				t.Fatal(err)
			}
			if issues := strings.Join(engineWorkflowIssues(fixture), "; "); !strings.Contains(issues, tc.issue) {
				t.Errorf("negative control missed %q: %s", tc.issue, issues)
			}
		})
	}
}
