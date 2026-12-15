package disk

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/slices/run/port"
	"github.com/donvargax/itos-container/internal/slices/run/port/porttest"
)

func TestResultsContract(t *testing.T) {
	porttest.ResultsContract(t, func() (port.Results, porttest.ResultsFixture) {
		dir := t.TempDir()
		fixture := porttest.ResultsFixture{Good: filepath.Join(dir, "result.json"), Bad: filepath.Join(dir, "missing", "result.json"),
			Read: func(path string) (port.Result, bool) {
				raw, err := os.ReadFile(path)
				if err != nil || len(raw) == 0 {
					return port.Result{}, false
				}
				var wire wireResult
				if err := json.Unmarshal(raw, &wire); err != nil {
					t.Fatalf("%q: %v", raw, err)
				}
				result := port.Result{Started: wire.Started, Exit: wire.Exit, CommandExit: wire.CommandExit, Problems: []port.Problem{}}
				for _, p := range wire.Problems {
					result.Problems = append(result.Problems, port.Problem(p))
				}
				return result, true
			}}
		return Results{}, fixture
	})
}

func TestResultIsOneLineOfTheWireFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(path, []byte("stale and much longer than the result that replaces it, which keeps going\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := Results{}.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Clear(); err != nil {
		t.Fatal(err)
	}
	if err := file.Write(port.Result{Exit: 77, Problems: []port.Problem{{Rule: "run.approval-missing", Exit: 77, Message: "a <b> & c", Fix: "d"}}}); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	want := `{"schema":1,"started":false,"exit":77,"command_exit":null,"problems":[{"rule":"run.approval-missing","exit":77,"message":"a <b> & c","fix":"d"}]}` + "\n"
	if !bytes.Equal(raw, []byte(want)) {
		t.Errorf("file = %q, want %q", raw, want)
	}
}

func TestClearReportsAClosedResultFile(t *testing.T) {
	file, err := Results{}.Open(filepath.Join(t.TempDir(), "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Clear(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("Clear on closed file = %v, want closed file error", err)
	}
}

func TestClearLeavesAPipeWritable(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
	}()
	file := resultFile{writer}
	if err = file.Clear(); err == nil {
		err = file.Write(port.Result{Exit: 3})
	}
	if err := errors.Join(err, file.Close()); err != nil {
		t.Fatal(err)
	}
	var got wireResult
	if err := json.NewDecoder(reader).Decode(&got); err != nil || got.Schema != 1 || got.Exit != 3 {
		t.Fatalf("pipe result = %+v, error %v", got, err)
	}
}

func TestNoProblemsIsAnEmptyList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result.json")
	file, _ := Results{}.Open(path)
	code := 0
	if err := file.Write(port.Result{Started: true, CommandExit: &code}); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	raw, _ := os.ReadFile(path)
	want := `{"schema":1,"started":true,"exit":0,"command_exit":0,"problems":[]}` + "\n"
	if string(raw) != want {
		t.Errorf("file = %q, want %q", raw, want)
	}
}

// An open that is abandoned only closes: the bytes the path held stay, so a caller still reading
// the earlier run's result is not given an empty file by a run that never accepted the destination.
func TestAnOpenThatIsOnlyClosedLeavesTheBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(path, []byte("earlier result\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := Results{}.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(path); string(raw) != "earlier result\n" {
		t.Errorf("file = %q, want the earlier bytes", raw)
	}
}
