package port_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/egress/port"
)

// TestFailureText holds each failure's text and that the failures are a closed
// set. The handler may print the text, so it is written here as the person would
// read it and holds no Go error text. A full refusal log is no failure: the run
// goes on past it, so the set is exactly the four ways Serve can end.
func TestFailureText(t *testing.T) {
	for failure, want := range map[port.Failure]string{
		port.ListInvalid:  "egress allowlist is invalid",
		port.ListenFailed: "egress proxy could not listen",
		port.AcceptFailed: "egress proxy stopped accepting connections",
		port.LogFailed:    "egress proxy could not write its refusal log",
	} {
		if got := failure.Error(); got != want {
			t.Errorf("Failure(%q).Error() = %q; want %q", string(failure), got, want)
		}
		var err error = failure
		if !errors.Is(err, failure) || err.Error() != want {
			t.Errorf("%q does not behave as an error", want)
		}
	}

	file, err := parser.ParseFile(token.NewFileSet(), "port.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			value := spec.(*ast.ValueSpec)
			if id, ok := value.Type.(*ast.Ident); ok && id.Name == "Failure" {
				for _, name := range value.Names {
					got = append(got, name.Name)
				}
			}
		}
	}
	names := []string{"ListInvalid", "ListenFailed", "AcceptFailed", "LogFailed"}
	if len(got) != len(names) {
		t.Fatalf("Failure values = %v; want %v", got, names)
	}
	for i := range names {
		if got[i] != names[i] {
			t.Errorf("Failure value %d = %s; want %s", i, got[i], names[i])
		}
	}
}
