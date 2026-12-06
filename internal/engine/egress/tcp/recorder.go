package tcp

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/donvargax/itos-container/internal/engine/egress/domain"
	"github.com/donvargax/itos-container/internal/engine/egress/port"
)

// recorder writes the refusal log: one JSON object and a newline to a write,
// numbered and written under one lock, so seq is the order of the writes. After
// a failed write or stop, or once the limit's log-full record is written, it
// writes nothing more.
type recorder struct {
	out     port.Log
	numbers *domain.Log
	end     func(port.Failure)

	mu   sync.Mutex
	over bool
	full bool
}

// write stamps and writes one record. It reports whether the caller may go on:
// false means the log has ended, with the failure that ended it already reported.
// Once the log is full it writes nothing and the caller still goes on.
func (r *recorder) write(record port.Record) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.over {
		return false
	}
	if r.full {
		return true
	}
	stamped, full := r.numbers.Stamp(time.Now(), record)
	if r.emit(stamped) != nil {
		r.over = true
		r.end(port.LogFailed)
		return false
	}
	if full {
		last, _ := r.numbers.Stamp(time.Now(), port.Record{Event: port.LogFull})
		if r.emit(last) != nil {
			r.over = true
			r.end(port.LogFailed)
			return false
		}
		r.full = true
	}
	return true
}

// emit encodes a record and writes it in one call.
func (r *recorder) emit(record port.Record) error {
	line, _ := json.Marshal(record)
	_, err := r.out.Write(append(line, '\n'))
	return err
}

// stop ends the log: no record is written after it returns.
func (r *recorder) stop() {
	r.mu.Lock()
	r.over = true
	r.mu.Unlock()
}
