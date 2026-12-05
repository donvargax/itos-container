package features

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

var codexRunIDs = []string{"@ID-CREDRUN-22", "@ID-CREDRUN-23", "@ID-CREDRUN-24"}

func TestCodexRunNativeStepsDefined(t *testing.T) {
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
				selected = selected || slices.Contains(codexRunIDs, tag.Name)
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
	if rows != 3 || steps != 35 {
		t.Fatalf("checked %d rows and %d steps, expected 3 rows and 35 steps", rows, steps)
	}
}
