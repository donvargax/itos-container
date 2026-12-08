package features

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// ID-CREDRUN-19: the source changes between run's one observation and staging,
// while the recorder holds run's first image inspection.
const (
	credentialChangeMode    = "made the source group-readable"
	credentialChangeLink    = "given the source a second hard link beside it"
	credentialChangeReplace = "replaced the source with a different valid private file"
)

func (w *world) credentialRunSourceChangeSteps(sc lifecycleStepRegistrar) {
	sc.Step(`^the product inspects with JSON doctor then runs the credential probe with workload exit 0 while the recorder holds run's first image inspection until the fixture has "([^"]*)"$`, w.credentialRunChangeWhen)
	sc.Step(`^the recorder held run's first image inspection until the fixture's change "([^"]*)" was complete$`, w.credentialRunChangeHeld)
	sc.Step(`^the source path shows exactly the fixture's change "([^"]*)" and the checkout approval and unrelated resources are unchanged$`, w.credentialRunChangeShown)
}

func (f *credentialRunFixture) changeSource(p *credentialRunProject, change string) error {
	switch change {
	case credentialChangeMode:
		return os.Chmod(p.source, 0640)
	case credentialChangeLink:
		return os.Link(p.source, p.source+".second")
	case credentialChangeReplace:
		stage := filepath.Join(p.sourceDir, "claude-token.next")
		if err := os.WriteFile(stage, f.rotated, 0600); err != nil {
			return err
		}
		return os.Rename(stage, p.source)
	}
	return fmt.Errorf("unknown fixture change %q", change)
}

func (w *world) credentialRunChangeWhen(change string) error {
	f := w.credentialRun
	p := f.projects[0]
	switch change {
	case credentialChangeMode, credentialChangeLink:
	case credentialChangeReplace:
		var err error
		if f.rotated, err = f.marker(); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown fixture change %q", change)
	}
	if err := f.arm(); err != nil {
		return err
	}
	if err := p.runDoctor(); err != nil {
		return err
	}
	f.journal.arm(credentialRunFaults{HoldImage: func() error { return f.changeSource(p, change) }})
	defer f.journal.clear()
	r, err := p.start(1)
	if err != nil {
		return err
	}
	if err := f.awaitAndObserve(p, r); err != nil {
		return err
	}
	log := f.journal.faultLog()
	if !log.ImageHeld || log.ImageChangeErr != nil {
		return errors.Join(errors.New("the recorder did not hold run's first image inspection for the fixture's change"), log.ImageChangeErr)
	}
	zero := 0
	return f.finish(p, r, &zero)
}

func (w *world) credentialRunChangeHeld(change string) error {
	log := w.credentialRun.journal.faultLog()
	if !log.ImageHeld || log.ImageChangeErr != nil || log.ImageChangeDone.IsZero() || log.ImageForwarded.Before(log.ImageChangeDone) {
		return fmt.Errorf("the recorder did not hold run's first image inspection until %q was complete", change)
	}
	return nil
}

func (w *world) credentialRunChangeShown(change string) error {
	f := w.credentialRun
	p := f.projects[0]
	if err := f.checkSourceChange(p, change); err != nil {
		return err
	}
	return w.credentialRunUnchangedExceptSource()
}

func (f *credentialRunFixture) checkSourceChange(p *credentialRunProject, change string) error {
	info, err := os.Lstat(p.source)
	if err != nil || !info.Mode().IsRegular() {
		return errors.Join(errors.New("source path is not a regular file"), err)
	}
	body, err := os.ReadFile(p.source)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("source path has no link count")
	}
	same := os.SameFile(p.sourceInfo, info)
	switch change {
	case credentialChangeMode:
		if info.Mode().Perm() != 0640 || !same || stat.Nlink != 1 || !bytes.Equal(body, p.originalSource) {
			return errors.New("source is not the original inode at mode 0640 with one link")
		}
	case credentialChangeLink:
		second, err := os.Lstat(p.source + ".second")
		if err != nil || info.Mode().Perm() != 0600 || !same || stat.Nlink != 2 || !os.SameFile(info, second) || !bytes.Equal(body, p.originalSource) {
			return errors.Join(errors.New("source is not the original inode at mode 0600 with exactly the second link"), err)
		}
	case credentialChangeReplace:
		if info.Mode().Perm() != 0600 || same || stat.Nlink != 1 || !bytes.Equal(body, f.rotated) {
			return errors.New("source is not a different inode at mode 0600 holding exactly the fresh value")
		}
	default:
		return fmt.Errorf("unknown fixture change %q", change)
	}
	return nil
}
