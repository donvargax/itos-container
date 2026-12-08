package tcp

import (
	"errors"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/egress/domain"
	"github.com/donvargax/itos-container/internal/engine/egress/port"
)

// scriptedLog fails the write numbered failAt (from 1) and keeps every other.
type scriptedLog struct {
	failAt int
	writes int
}

func (l *scriptedLog) Write(p []byte) (int, error) {
	l.writes++
	if l.writes == l.failAt {
		return 0, errors.New("write failed")
	}
	return len(p), nil
}

func newRecorder(out *scriptedLog, limit int, ended *[]port.Failure) *recorder {
	return &recorder{
		out:     out,
		numbers: domain.NewLog(limit),
		end:     func(f port.Failure) { *ended = append(*ended, f) },
	}
}

// TestRecorderEnds holds that a failed write ends the log at once, whichever
// record failed: the caller is told to stop, the failure is reported once and no
// later write reaches the log.
func TestRecorderEnds(t *testing.T) {
	refusal := port.Record{Event: port.Refused, Reason: port.NotListed, Target: "x"}
	t.Run("a failed record", func(t *testing.T) {
		var ended []port.Failure
		out := &scriptedLog{failAt: 1}
		r := newRecorder(out, 10, &ended)
		if r.write(refusal) {
			t.Error("write = true after the log failed; want false")
		}
		if r.write(refusal) {
			t.Error("a later write = true after the log failed; want false")
		}
		if out.writes != 1 {
			t.Errorf("the log took %d writes; want only the failed one", out.writes)
		}
		if len(ended) != 1 || ended[0] != port.LogFailed {
			t.Errorf("ended with %v; want one %v", ended, port.LogFailed)
		}
	})
	t.Run("a failed log-full record", func(t *testing.T) {
		var ended []port.Failure
		out := &scriptedLog{failAt: 2}
		r := newRecorder(out, 1, &ended)
		if r.write(refusal) {
			t.Error("write = true when its log-full record failed; want false")
		}
		if r.write(refusal) {
			t.Error("a later write = true after the log failed; want false")
		}
		if out.writes != 2 {
			t.Errorf("the log took %d writes; want the record and the failed log-full", out.writes)
		}
		if len(ended) != 1 || ended[0] != port.LogFailed {
			t.Errorf("ended with %v; want one %v", ended, port.LogFailed)
		}
	})
}
