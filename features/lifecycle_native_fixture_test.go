package features

import (
	"errors"
	"os"
	"time"
)

type lifecycleNative struct {
	fault       *lifecycleFaults
	stdin, pipe *os.File

	journalAtReturn []offlineRequest
	control         *world
	quiet           *lifecycleQuietEvidence
	err             error
	signalled       time.Time
	condition       string
	ready           time.Time
}

func (w *world) closeLifecycleNative() error {
	l := w.lifecycle
	if l == nil {
		return nil
	}
	err := w.closeRecoveryNative()
	l.fault.restore()
	if l.stdin != nil {
		_ = l.stdin.Close()
	}
	if l.pipe != nil {
		_ = l.pipe.Close()
	}
	if l.control != nil {
		c := l.control
		err = errors.Join(err, c.closeLifecycleNative(), c.closeRecoveryNative(), c.closeOfflineRuntime(), c.closeSession())
		c.closeDoctor()
	}
	return err
}
