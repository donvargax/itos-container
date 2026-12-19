package features

import (
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
)

// These engine steps execute the product binary, never an approval command or
// a product package. They retain early exits as observations for the Then step.
func (w *world) offlineRuntimeSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the offline argument fixture contains these exact JSON arguments$`, func(doc *godog.DocString) error {
		if err := json.Unmarshal([]byte(doc.Content), &w.offline.arguments); err != nil {
			return err
		}
		if len(w.offline.arguments) == 0 {
			return fmt.Errorf("empty argument fixture")
		}
		return nil
	})
	sc.Step(`^the worker report contains exactly those argument bytes in that order with no inserted or missing argument$`, w.offlineArguments)
	sc.Step(`^no offline shell marker exists in the checkout or host fixture$`, w.offlineNoShellMarkers)

}
