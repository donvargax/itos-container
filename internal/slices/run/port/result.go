package port

// Problem is one diagnostic run reports in its result file: the rule, the exit run gives it,
// and the sentences the standard error line and the guidance carry.
type Problem struct {
	Rule    string
	Exit    int
	Message string
	Fix     string
}

// Result is what `run --result <path>` leaves at its path (features/run-result.feature).
// Started is true once the command was invoked; CommandExit is its exit when run observed
// it, nil when it did not; Exit is the exit code run itself returns.
type Result struct {
	Started     bool
	Exit        int
	CommandExit *int
	Problems    []Problem
}

// Results opens the destination of a result before anything starts, so a destination that
// cannot be written fails the run while nothing has begun.
type Results interface {
	Open(path string) (ResultFile, error)
}

// ResultFile takes the run's one result, written whole at most once, and is closed after. A
// destination that stalls (a FIFO with no reader, a full pipe) never returns from Open or Write, so
// the caller bounds both and closes a file that opened late.
type ResultFile interface {
	// Clear empties the destination once the run has accepted it, before the command starts, so a
	// caller never reads the previous run's result beside this run. Open leaves the bytes alone: an
	// open the run abandoned only closes.
	Clear() error
	Write(Result) error
	Close() error
}
