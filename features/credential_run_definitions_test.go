package features

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

var credentialRunIDs = []string{"@ID-CREDRUN-08", "@ID-CREDRUN-09", "@ID-CREDRUN-10", "@ID-CREDRUN-11", "@ID-CREDRUN-12", "@ID-CREDRUN-15", "@ID-CREDRUN-19"}

func testCredentialRunRedInventory(t *testing.T, include []shardEntry) {
	t.Helper()
	for _, entry := range include {
		selection, err := selectScenarios("", ".", withPartition(shardEnvironment(map[string]string{
			shardFeaturesVariable: entry.Features,
			"GITHUB_EVENT_NAME":   "workflow_dispatch",
			redVariable:           strings.Join(credentialRunIDs, " "),
		}), include))
		if err != nil {
			t.Fatal(err)
		}
		if entry.Shard == "egress" {
			if selection.count != 12 || selection.skip != "" || !slices.Equal(selection.ids, credentialRunIDs) {
				t.Errorf("egress must select twelve credential run rows and seven IDs: count=%d ids=%v skip=%q", selection.count, selection.ids, selection.skip)
			}
		} else if selection.count != 0 || !strings.Contains(selection.skip, "other engine shard") {
			t.Errorf("shard %s must leave credential run rows to egress: count=%d skip=%q", entry.Shard, selection.count, selection.skip)
		}
	}
}

func TestCredentialRunNativeStepsDefined(t *testing.T) {
	const featurePath = "credentials-run.feature"
	var output strings.Builder
	options := &godog.Options{
		Paths: []string{featurePath}, Format: "progress", Output: &output, ShowStepDefinitions: true,
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatal(err)
	}
	suite := godog.TestSuite{
		Options:             options,
		ScenarioInitializer: func(sc *godog.ScenarioContext) { initializeScenario(sc, "unused-root", "unused-binary") },
	}
	if code := suite.Run(); code != 2 {
		t.Fatalf("definition listing exited %d", code)
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	var definitions []*regexp.Regexp
	for _, line := range strings.Split(ansi.ReplaceAllString(output.String(), ""), "\n") {
		expression, _, ok := strings.Cut(line, " # ")
		if ok {
			definitions = append(definitions, regexp.MustCompile(strings.TrimSpace(expression)))
		}
	}
	features, err := suite.RetrieveFeatures()
	if err != nil {
		t.Fatal(err)
	}
	rows, steps := 0, 0
	for _, feature := range features {
		for _, scenario := range feature.Pickles {
			selected := false
			for _, tag := range scenario.Tags {
				selected = selected || slices.Contains(credentialRunIDs, tag.Name)
			}
			if !selected {
				continue
			}
			rows++
			for _, step := range scenario.Steps {
				matches := 0
				for _, definition := range definitions {
					if definition.MatchString(step.Text) {
						matches++
					}
				}
				if matches != 1 {
					t.Errorf("step %q has %d definitions", step.Text, matches)
				}
				steps++
			}
		}
	}
	if rows != 12 || steps != 143 {
		t.Fatalf("checked %d rows and %d steps, expected 12 rows and 143 steps", rows, steps)
	}

	// The engine rows are inventoried here and run in CI. Execute the local
	// approval-help scenario here as well, against the product under test.
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := build(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	options.ShowStepDefinitions = false
	options.Tags = "@ID-CREDRUN-18,@ID-CREDRUN-20"
	options.Strict = true
	output.Reset()
	suite.ScenarioInitializer = func(sc *godog.ScenarioContext) { initializeScenario(sc, root, bin) }
	selected, err := suite.RetrieveFeatures()
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 1 || len(selected[0].Pickles) != 2 {
		t.Fatal("expected two approval-help scenarios")
	}
	if code := suite.Run(); code != 0 {
		t.Fatalf("approval-help scenario exited %d\n%s", code, output.String())
	}
}
