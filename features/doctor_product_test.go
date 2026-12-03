package features

import (
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

func (w *world) doctorProductSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the Engine API reports product "([^"]*)" and operating system "([^"]*)"$`, func(product, operatingSystem string) {
		w.doctor.engine.version["Platform"] = map[string]string{"Name": product}
		w.doctor.engine.info["OperatingSystem"] = operatingSystem
	})
	sc.Step(`^a native Linux Moby 29\.9\.2 Engine API fixture$`, func() error {
		if err := w.doctorLocalAPI(false); err != nil {
			return err
		}
		a := w.doctor.engine
		a.version["Platform"] = map[string]string{"Name": ""}
		a.version["Version"] = "29.9.2"
		a.version["Components"] = []any{map[string]any{"Name": "Engine", "Version": "29.9.2"}}
		a.info["ServerVersion"] = "29.9.2"
		return nil
	})
	sc.Step(`^doctor reports engine product "([^"]*)" in (JSON|plain) with inspection ready$`, w.doctorProduct)
	sc.Step(`^its JSON engine product agrees with the native CI engine observations$`, w.doctorRealProduct)
}

func (w *world) doctorProduct(product, mode string) error {
	if mode == "JSON" {
		if err := w.doctorReady(); err != nil {
			return err
		}
		obj, err := w.doctorJSON()
		if err != nil {
			return err
		}
		inspection, _ := obj["inspection"].(map[string]any)
		engine, _ := inspection["engine"].(map[string]any)
		if engine["product"] != product {
			return fmt.Errorf("expected inspection.engine.product %q, got %#v\n%s", product, engine["product"], w.report())
		}
		return nil
	}
	line := fmt.Sprintf("engine: %s (%s; product: %s)", w.doctor.env["DOCKER_HOST"], w.doctor.engineID, product)
	if w.exit != 0 || !strings.Contains(w.stdout, "inspection ready\n") || !strings.Contains("\n"+w.stdout, "\n"+line+"\n") {
		return fmt.Errorf("expected ready inspection, exit 0 and plain line %q\n%s", line, w.report())
	}
	return nil
}

func (w *world) doctorRealProduct() error {
	if err := doctorRealGuard(); err != nil {
		return err
	}
	var version struct{ Platform struct{ Name string } }
	if err := w.doctor.real.read("/version", &version, 200); err != nil {
		return err
	}
	// The CI fixture independently requires native Community or Enterprise Docker.
	// This row compares its advertised product verbatim; local rows cover other names.
	return w.doctorProduct(version.Platform.Name, "JSON")
}
