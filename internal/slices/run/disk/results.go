// Package disk writes run's result file: one schema-1 object on one line.
package disk

import (
	"encoding/json"
	"os"

	"github.com/donvargax/itos-container/internal/slices/run/port"
)

// Results opens result paths on the host's file system.
type Results struct{}

// Open creates the file the ordinary way, truncating what the path held.
func (Results) Open(path string) (port.ResultFile, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666) //nolint:gosec // the caller selects the result path, and the file is created with the ordinary mode
	if err != nil {
		return nil, err
	}
	return resultFile{file}, nil
}

type resultFile struct{ file *os.File }

type wireProblem struct {
	Rule    string `json:"rule"`
	Exit    int    `json:"exit"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
}

type wireResult struct {
	Schema      int           `json:"schema"`
	Started     bool          `json:"started"`
	Exit        int           `json:"exit"`
	CommandExit *int          `json:"command_exit"`
	Problems    []wireProblem `json:"problems"`
}

// Write encodes the result as one line and closes the file; a failure of either is the error.
func (f resultFile) Write(result port.Result) error {
	wire := wireResult{Schema: 1, Started: result.Started, Exit: result.Exit, CommandExit: result.CommandExit, Problems: []wireProblem{}}
	for _, p := range result.Problems {
		wire.Problems = append(wire.Problems, wireProblem(p))
	}
	encoder := json.NewEncoder(f.file)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(wire)
	if closed := f.file.Close(); err == nil {
		err = closed
	}
	return err
}
