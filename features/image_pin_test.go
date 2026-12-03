package features

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) imagePinSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the doctor manifest pins the image name "([^"]*)" at the fixture image ID$`, w.doctorImageNameAtID)
	sc.Step(`^a local Engine API fixture that knows the image only by its ID$`, w.doctorKnowsImageByID)
	sc.Step(`^the Engine API journal holds the reference inspection answered not found, then one inspection by the image ID$`, w.doctorReferenceThenID)
	sc.Step(`^its JSON problems are exactly "([^"]*)" with exit (\d+)$`, w.doctorOnlyProblem)
}

func (w *world) doctorImageNameAtID(name string) error {
	w.doctor.image = name + "@" + doctorImageID
	w.doctor.manifest["image"] = w.doctor.image
	data, err := json.Marshal(w.doctor.manifest)
	if err != nil {
		return err
	}
	return writeManifestFixture(filepath.Join(w.doctor.checkout, ".devcontainer/devcontainer.json"), data, 0600)
}

func (w *world) doctorKnowsImageByID() error {
	if err := w.doctorLocalAPI(false); err != nil {
		return err
	}
	a := w.doctor.engine
	a.byID = true
	a.image["RepoDigests"] = []string{}
	a.image["RepoTags"] = []string{"worker:latest"}
	return nil
}

func (w *world) doctorReferenceThenID() error {
	if err := w.doctorAllowedJournal(true); err != nil {
		return err
	}
	if w.doctor.engine == nil {
		return fmt.Errorf("missing API fixture")
	}
	requests := w.doctor.engine.requests()
	seen := map[string]bool{}
	reference, id := -1, -1
	referencePath, idPath := "/images/"+w.doctor.image+"/json", doctorImageIDPath(w.doctor.image)
	for i, r := range requests {
		path := doctorRequestPath(r.Path)
		seen[path] = true
		switch {
		case path == referencePath && reference < 0:
			reference = i
		case path == referencePath || path == idPath && id >= 0:
			return fmt.Errorf("journal repeats %s: %+v", path, requests)
		case path == idPath:
			id = i
		case strings.HasPrefix(path, "/images/"):
			return fmt.Errorf("journal holds another image path %s", path)
		}
	}
	for _, path := range []string{"/_ping", "/version", "/info"} {
		if !seen[path] {
			return fmt.Errorf("API journal lacks %s", path)
		}
	}
	if reference < 0 || id < 0 || id < reference {
		return fmt.Errorf("journal lacks the reference inspection followed by the ID inspection: %+v", requests)
	}
	for _, r := range []doctorRequest{requests[reference], requests[id]} {
		if r.Method != http.MethodGet || r.Query != "" {
			return fmt.Errorf("image inspection is not a plain GET: %+v", r)
		}
	}
	if requests[reference].Status != http.StatusNotFound {
		return fmt.Errorf("reference inspection was answered %d, want 404", requests[reference].Status)
	}
	return nil
}

func (w *world) doctorOnlyProblem(rule string, exit int) error {
	if err := w.doctorProblem(rule, exit); err != nil {
		return err
	}
	obj, err := w.doctorJSON()
	if err != nil {
		return err
	}
	if problems, _ := obj["problems"].([]any); len(problems) != 1 {
		return fmt.Errorf("want only %s, have %d problems\n%s", rule, len(problems), w.report())
	}
	return nil
}
