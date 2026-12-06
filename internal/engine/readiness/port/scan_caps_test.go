package port_test

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestScanCapWarningLine(t *testing.T) {
	const entries, depth, timed = "the 100000-entry cap", "the depth-64 cap", "the 10-second cap"
	for _, test := range []struct {
		name string
		caps port.ScanCaps
		want string
	}{
		{"none", 0, ""},
		{"entries", port.ScanEntries, entries},
		{"depth", port.ScanDepth, depth},
		{"time", port.ScanTime, timed},
		{"entries and depth", port.ScanEntries | port.ScanDepth, entries + ", " + depth},
		{"entries and time", port.ScanEntries | port.ScanTime, entries + ", " + timed},
		{"depth and time", port.ScanDepth | port.ScanTime, depth + ", " + timed},
		{"all", port.ScanEntries | port.ScanDepth | port.ScanTime, entries + ", " + depth + ", " + timed},
	} {
		t.Run(test.name, func(t *testing.T) {
			want := ""
			if test.want != "" {
				want = `warning checkout.scan-cap "/work/check\"out": the hard-link scan passed ` + test.want + " and went on to the end"
			}
			if got := port.ScanCapWarningLine(`/work/check"out`, test.caps); got != want {
				t.Fatalf("line = %q, want %q", got, want)
			}
		})
	}
}

func TestResultScanCaps(t *testing.T) {
	var first port.Result
	first.MergeScanCaps(port.Result{ScanCaps: port.ScanDepth, ScanRoot: "/a"})
	first.MergeScanCaps(port.Result{ScanCaps: port.ScanTime, ScanRoot: "/b"})
	if first.ScanCaps != port.ScanDepth|port.ScanTime || first.ScanRoot != "/a" {
		t.Fatalf("merged %v %q", first.ScanCaps, first.ScanRoot)
	}
	if got, want := first.ScanCapWarning(), port.ScanCapWarningLine("/a", first.ScanCaps); got != want {
		t.Fatalf("warning %q, want %q", got, want)
	}
	if got := (port.Result{ScanRoot: "/a"}).ScanCapWarning(); got != "" {
		t.Fatalf("warning for none: %q", got)
	}
}
