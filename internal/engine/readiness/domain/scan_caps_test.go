package domain

import (
	"context"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
)

func TestResultCopiesTheCapsThePinPassed(t *testing.T) {
	for _, test := range []struct {
		name  string
		setup func(*Inspector, *porttest.Engine, *porttest.Checkout)
		ready bool
		want  port.ScanCaps
	}{
		{"ready", func(_ *Inspector, _ *porttest.Engine, c *porttest.Checkout) { c.InspectCaps = port.ScanEntries }, true, port.ScanEntries},
		{"within the caps", func(*Inspector, *porttest.Engine, *porttest.Checkout) {}, true, 0},
		{"hard link refusal", func(_ *Inspector, _ *porttest.Engine, c *porttest.Checkout) {
			c.InspectCaps = port.ScanDepth
			c.LinkCounts = map[string]uint64{"a/file": 2}
		}, false, port.ScanDepth},
		{"unreadable refusal", func(_ *Inspector, _ *porttest.Engine, c *porttest.Checkout) {
			c.InspectCaps = port.ScanTime
			c.Unreadable = true
		}, false, port.ScanTime},
		{"image refusal", func(_ *Inspector, e *porttest.Engine, c *porttest.Checkout) {
			c.InspectCaps = port.ScanEntries
			delete(e.Session.Images, porttest.Reference)
		}, false, port.ScanEntries},
		{"cap only the recheck passed", func(_ *Inspector, e *porttest.Engine, c *porttest.Checkout) {
			c.UnchangedCaps = port.ScanDepth
		}, true, port.ScanDepth},
		{"union with the recheck", func(_ *Inspector, e *porttest.Engine, c *porttest.Checkout) {
			c.InspectCaps, c.UnchangedCaps = port.ScanEntries, port.ScanDepth
		}, true, port.ScanEntries | port.ScanDepth},
		{"changed recheck", func(_ *Inspector, e *porttest.Engine, c *porttest.Checkout) {
			c.UnchangedCaps = port.ScanTime
			e.Session.AfterImage = func() { c.LinkCounts = map[string]uint64{"a/file": 2} }
		}, false, port.ScanTime},
		{"failed pin", func(_ *Inspector, _ *porttest.Engine, c *porttest.Checkout) {
			c.Passed, c.InspectCaps, c.Failure = port.ScanDepth, port.ScanDepth, port.CheckoutUnavailable
		}, false, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, bounded := range []bool{false, true} {
				i, input, e, c := fixture()
				test.setup(&i, e, c)
				var result port.Result
				if bounded {
					result = i.InspectBeforeEngineContext(context.Background(), input, nil)
				} else {
					result = i.Inspect(input)
				}
				if result.Ready != test.ready || result.ScanCaps != test.want {
					t.Fatalf("bounded=%t ready=%t caps=%v issues=%v; want ready=%t caps=%v", bounded, result.Ready, result.ScanCaps, result.Issues, test.ready, test.want)
				}
				if (test.want == 0) != (result.ScanRoot == "") || test.want != 0 && result.ScanRoot != input.Root {
					t.Fatalf("bounded=%t scan root = %q", bounded, result.ScanRoot)
				}
			}
		})
	}
}

func TestBoundedCheckoutReportsNoneOnceTheBudgetEnded(t *testing.T) {
	c := &porttest.Checkout{Passed: port.ScanDepth}
	gate := make(chan struct{}, 1)
	gate <- struct{}{}
	ctx, cancel := context.WithCancel(context.Background())
	b := boundedCheckout{c, ctx, gate}
	if got := b.ScanCaps(); got != port.ScanDepth {
		t.Fatalf("caps = %v", got)
	}
	cancel()
	if got := b.ScanCaps(); got != 0 {
		t.Fatalf("caps after the budget ended = %v", got)
	}
	if got := (boundedCheckout{noReport{}, context.Background(), gate}).ScanCaps(); got != 0 {
		t.Fatalf("caps of a checkout that cannot report = %v", got)
	}
}

type noReport struct{ port.Checkout }

// limitedCheckout still claims its recheck stopped at a ceiling. No ceiling
// exists, so that claim must change nothing: a failed recheck is a changed
// checkout.
type limitedCheckout struct{ *porttest.Checkout }

func (limitedCheckout) ScanLimited() bool { return true }

func TestRecheckFailureIsChanged(t *testing.T) {
	for _, bounded := range []bool{false, true} {
		i, input, _, c := fixture()
		c.Changed = true
		i.Checkout = limitedCheckout{c}
		var result port.Result
		if bounded {
			result = i.InspectBeforeEngineContext(context.Background(), input, nil)
		} else {
			result = i.Inspect(input)
		}
		if result.Ready || len(result.Issues) != 1 || result.Issues[0].Kind != port.CheckoutChanged {
			t.Errorf("bounded=%t: ready=%t issues=%v, want one %v", bounded, result.Ready, result.Issues, port.CheckoutChanged)
		}
	}
}
