package porttest

import (
	"testing"

	"github.com/donvargax/itos-container/internal/slices/run/port"
)

func TestResultsContract(t *testing.T) {
	ResultsContract(t, func() (port.Results, ResultsFixture) {
		results := &Results{Unopenable: map[string]bool{"bad": true}}
		return results, ResultsFixture{Good: "good", Bad: "bad", Read: func(path string) (port.Result, bool) {
			result, ok := results.Written[path]
			return result, ok
		}}
	})
}

func TestResultsRefuseASecondWrite(t *testing.T) {
	results := &Results{}
	file, _ := results.Open("p")
	if err := file.Write(port.Result{}); err != nil {
		t.Fatal(err)
	}
	if err := file.Write(port.Result{}); err == nil {
		t.Error("a second Write succeeded")
	}
}
