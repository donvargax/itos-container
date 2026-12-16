package porttest

import (
	"reflect"

	"github.com/donvargax/itos-container/internal/slices/run/port"
)

// Reporter is the testing output the contract uses.
type Reporter interface {
	Helper()
	Errorf(string, ...any)
	Fatalf(string, ...any)
}

// ResultsFixture names a destination that opens, one that cannot, and how the test reads back what
// a destination holds: the result and whether anything is there.
type ResultsFixture struct {
	Good, Bad string
	Read      func(path string) (port.Result, bool)
}

// ResultsContract runs the same assertions against the fake and the disk adapter.
func ResultsContract(t Reporter, open func() (port.Results, ResultsFixture)) {
	t.Helper()
	exit := 42
	want := port.Result{Started: true, Exit: 75, CommandExit: &exit, Problems: []port.Problem{{Rule: "run.cleanup-temporary", Exit: 75, Message: "m <&>", Fix: "f"}}}
	results, fixture := open()
	if file, err := results.Open(fixture.Bad); err == nil || file != nil {
		t.Errorf("Open(%q) = %v, %v; want a failure and no file", fixture.Bad, file, err)
	}
	if _, ok := fixture.Read(fixture.Bad); ok {
		t.Errorf("a destination that failed to open holds a result")
	}
	file, err := results.Open(fixture.Good)
	if err != nil {
		t.Fatalf("Open(%q) = %v", fixture.Good, err)
	}
	if err := file.Write(want); err != nil {
		t.Fatalf("Write = %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	if got, ok := fixture.Read(fixture.Good); !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("destination holds %+v, %v; want %+v", got, ok, want)
	}
	// An open the run abandons only closes: the earlier result stays.
	file, err = results.Open(fixture.Good)
	if err != nil {
		t.Fatalf("second Open = %v", err)
	}
	if got, ok := fixture.Read(fixture.Good); !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("an opened destination holds %+v, %v; want the earlier result until it is cleared", got, ok)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	// An accepted destination is empty before the run writes. An empty problem list and an
	// unobserved command exit read back as they were written.
	file, err = results.Open(fixture.Good)
	if err != nil {
		t.Fatalf("third Open = %v", err)
	}
	if err := file.Clear(); err != nil {
		t.Fatalf("Clear = %v", err)
	}
	if _, ok := fixture.Read(fixture.Good); ok {
		t.Errorf("a cleared destination still holds the earlier result")
	}
	bare := port.Result{Exit: 77, Problems: []port.Problem{}}
	if err := file.Write(bare); err != nil {
		t.Fatalf("Write = %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	if got, ok := fixture.Read(fixture.Good); !ok || !reflect.DeepEqual(got, bare) {
		t.Errorf("destination holds %+v, %v; want %+v", got, ok, bare)
	}
}
