package native

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/terminal/port"
)

func TestUnsupportedBeforeFileAccess(t *testing.T) {
	l, err := New(nil, "unsupported").Acquire(context.Background())
	var failure *port.Failure
	if l != nil || !errors.As(err, &failure) || failure.Kind != port.Unsupported {
		t.Fatalf("unsupported OS = %v, %v", l, err)
	}
}

// New is a provider over one file that is both input and output.
func New(file *os.File, osName string) *Provider { return &Provider{file: file, osName: osName} }
