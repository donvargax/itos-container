package features

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

func TestHomeNativeProbeCompiles(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	// Compilation only. Native probes are never executed on this host.
	if err := recoveryBuildHelper(root, filepath.Join(t.TempDir(), "probe"), homeNativeProbeSource); err != nil {
		t.Fatal(err)
	}
}

func TestHomeNativeStepDefinitions(t *testing.T) {
	var output strings.Builder
	suite := godog.TestSuite{Options: &godog.Options{Paths: []string{"harness-home.feature"}, Format: "progress", Output: &output, ShowStepDefinitions: true}, ScenarioInitializer: func(sc *godog.ScenarioContext) { initializeScenario(sc, "unused-root", "unused-binary") }}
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
	count := 0
	for _, feature := range features {
		for _, scenario := range feature.Pickles {
			selected := false
			for _, tag := range scenario.Tags {
				selected = selected || tag.Name == "@ID-HOME-01"
			}
			if !selected {
				continue
			}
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
				count++
			}
		}
	}
	if count != 12 {
		t.Fatalf("checked %d home steps, expected 12 policy steps", count)
	}
}
