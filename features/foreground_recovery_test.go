package features

import (
	"encoding/binary"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type foregroundRecovery struct {
	fault         string
	block         bool
	trailing      bool
	lateStdin     bool
	waits         int
	discarded     int64
	exitCode      int
	started, exit chan struct{}
	finish        sync.Once
	began         sync.Once
	signals       []string
	startup       chan time.Time
	draining      chan struct{}
	signaled      chan struct{}
	done          chan struct{}
	notified      sync.Once
	expired       bool
}

const recoveryTailOut = "final stdout\x00\xff\n"
const recoveryTailErr = "final stderr\x00\xfe\n"

func (a *localOfflineAPI) recoveryStart(out http.ResponseWriter, resource map[string]any, id string) {
	f := a.recovery
	resource["State"] = map[string]any{"Status": "running", "Running": true, "Pid": 123, "StartedAt": "2026-01-01T00:00:00Z"}
	conn := a.attached[id]
	switch f.fault {
	case "stdout", "stderr":
		stream := byte(1)
		if f.fault == "stderr" {
			stream = 2
		}
		frame := make([]byte, 8)
		frame[0] = stream
		binary.BigEndian.PutUint32(frame[4:], 5)
		_, a.problem = conn.Write(append(frame, []byte("probe")...))
	case "stdin":
		// The read must finish before reporting exit, as a cat-like worker does.
		_, a.problem = io.Copy(io.Discard, conn)
		_ = conn.Close()
	case "unread stdin":
		// Reject input once the first wait is acknowledged. This forces the real
		// input-closure notification to cancel that wait before exit reconciliation.
	case "replaced git", "missing git":
		git := filepath.Join(a.w.doctor.checkout, ".git")
		a.problem = os.Rename(git, git+".before-run")
		if a.problem == nil && f.fault == "replaced git" {
			a.problem = os.Mkdir(git, 0700)
		}
		_ = conn.Close()
	}
	out.WriteHeader(204)
}
