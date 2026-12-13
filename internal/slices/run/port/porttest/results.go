package porttest

import (
	"errors"

	"github.com/donvargax/itos-container/internal/slices/run/port"
)

// Results is the in-memory result destination: it does no I/O. A path in Unopenable fails to
// open, as a missing directory does; every opened path starts empty, as a truncated file does.
type Results struct {
	Unopenable map[string]bool
	Written    map[string]port.Result
	Opened     map[string]bool
}

var _ port.Results = (*Results)(nil)

// Open reports the destination opened, or refuses an unopenable one.
func (r *Results) Open(path string) (port.ResultFile, error) {
	if r.Unopenable[path] {
		return nil, errors.New("cannot open " + path)
	}
	if r.Opened == nil {
		r.Opened, r.Written = map[string]bool{}, map[string]port.Result{}
	}
	r.Opened[path] = true
	return resultSink{r, path}, nil
}

type resultSink struct {
	results *Results
	path    string
}

// Clear empties the destination, as truncating a file does; Open alone leaves what it held.
func (s resultSink) Clear() error {
	delete(s.results.Written, s.path)
	return nil
}

// Close releases the destination; the in-memory one holds nothing.
func (resultSink) Close() error { return nil }

// Write keeps a copy of the result, so a later change by the caller is not seen.
func (s resultSink) Write(result port.Result) error {
	if _, done := s.results.Written[s.path]; done {
		return errors.New("result already written")
	}
	result.Problems = append([]port.Problem{}, result.Problems...)
	if result.CommandExit != nil {
		code := *result.CommandExit
		result.CommandExit = &code
	}
	s.results.Written[s.path] = result
	return nil
}
