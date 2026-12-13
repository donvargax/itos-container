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

// ResultFile takes the run's one result, writes it whole and releases the destination.
// It is written at most once.
type ResultFile interface {
	Write(Result) error
}
