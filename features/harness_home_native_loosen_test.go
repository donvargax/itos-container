package features

import (
	"errors"
	"fmt"

	"github.com/cucumber/godog"
)

func (w *world) homeNativeLoosenSteps(sc *godog.ScenarioContext) {
	sc.Step(`^a first product run writes a home marker and sets its own home to mode 0755 and a second fresh product run reads the home$`, func() error {
		for _, mode := range []string{"write-loosen", "read"} {
			run := w.homeNativeRun(mode)
			w.home.native.runs = append(w.home.native.runs, run)
			if run.err != nil {
				return run.err
			}
		}
		return nil
	})
	sc.Step(`^the second run is not refused and its probe reports the approved IDs, a writable /home/itos owned by them with mode 0700 and the first run's home marker$`, func() error {
		return homeNativeLoosenedRead(w.home.native.runs, w.approval.uid, w.approval.gid)
	})
	sc.Step(`^both runs exit 0 and the home volume keeps the name and creation time it had after the first run$`, func() error {
		return homeNativeKeptHome(w.home.native.runs)
	})
}

// The first run's own chmod is not reported: its probe exits non-zero when the
// chmod fails, so a zero exit here is the only evidence the home was loosened.
func homeNativeLoosenedRead(runs []homeNativeRun, uid, gid string) error {
	if len(runs) != 2 {
		return errors.New("expected a loosening run and a later independently launched read")
	}
	if err := homeNativeProbeValid(runs[1], uid, gid, 0); err != nil {
		return fmt.Errorf("second run was refused or lost its private home: %w", err)
	}
	if r := runs[1].report; !r.HomeBefore || r.Marker != "retained" {
		return errors.New("second run did not read the first run's home marker")
	}
	return nil
}

func homeNativeKeptHome(runs []homeNativeRun) error {
	if len(runs) != 2 {
		return errors.New("expected a loosening run and a later independently launched read")
	}
	for i, run := range runs {
		if run.err != nil || run.exit != 0 {
			return fmt.Errorf("run %d exited %d: %v %s", i+1, run.exit, run.err, run.errout)
		}
	}
	first, second := runs[0].home, runs[1].home
	if first["Name"] == nil || first["Name"] == "" || first["CreatedAt"] == nil || first["CreatedAt"] == "" || !homeNativeSameVolume(first, second) {
		return errors.New("home volume changed its name or creation time between the runs")
	}
	return nil
}
