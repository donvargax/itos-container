package command

import (
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	shared "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/slices/approve/port/porttest"
)

type printer struct {
	*porttest.UI
	printed int
}

func (p *printer) Report(approval.View) approval.Report      { return approval.Report{} }
func (p *printer) Problems(approval.View) []approval.Problem { return nil }
func (p *printer) Print(approval.View, bool) int             { p.printed++; return 0 }

func TestApprovePrintsOneScanCapWarning(t *testing.T) {
	for _, caps := range []readiness.ScanCaps{0, readiness.ScanEntries, readiness.ScanDepth | readiness.ScanTime} {
		ready := shared.Ready()
		ready.ScanCaps, ready.ScanRoot = caps, "/checkout"
		service := &porttest.Service{View: approval.View{Inspection: ready, Status: "matching"}}
		ui := &printer{UI: &porttest.UI{IsTerminal: true, Yes: true}}
		var stdout, stderr strings.Builder
		c := CLI{Service: service, Presentation: ui}
		if code := c.Run(&cli.UI{Stdout: &stdout, Stderr: &stderr}); code != 0 || ui.printed != 1 {
			t.Fatal(code, ui.printed)
		}
		want := ""
		if caps != 0 {
			want = "itos-container: " + readiness.ScanCapWarningLine("/checkout", caps) + "\n"
		}
		if stderr.String() != want || stdout.Len() != 0 {
			t.Fatalf("caps %v: stderr = %q, want %q", caps, stderr.String(), want)
		}
	}
}
