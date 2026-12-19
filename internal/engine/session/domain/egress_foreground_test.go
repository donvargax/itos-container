package domain

import (
	"github.com/donvargax/itos-container/internal/engine/session/port"
	f "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
	"testing"
)

func TestEgressGapAndRemovalFailureRemainSeparate(t *testing.T) {
	runner, registry, engine, id, _ := seedEgressSession(t, 9)
	log := runner.Refusals.(*f.RefusalLog)
	log.Report = port.RefusalReport{Outcome: port.RefusalLogGap, Gaps: []port.RefusalGap{{First: 2, Last: 2}}}
	engine.EgressFault = "egress-network remove"
	result := (Recovery{Registry: registry, Engine: engine, Refusals: log}).Stop(t.Context(), id)
	if len(result.Failures) != 2 || result.Failures[0].Outcome != port.RefusalLogGap || result.Failures[1].Outcome != port.Incomplete || len(result.Entries) != 1 || len(result.Entries[0].Retry) == 0 || len(engine.Resources) != 0 || len(engine.Networks) != 2 {
		t.Errorf("gap hid removal failure: %#v", result)
	}
	engine.EgressFault = ""
	result = (Recovery{Registry: registry, Engine: engine, Refusals: log}).Stop(t.Context(), id)
	if len(result.Failures) != 0 || result.Entries[0].Cleanup != "complete" || len(log.Copies[id]) == 0 {
		t.Errorf("remaining cleanup lost published log: %#v", result)
	}
}
