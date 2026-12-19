package porttest

import (
	"bytes"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	"testing"
)

func TestEgressConnectionContract(t *testing.T) {
	EgressConnectionContract(t, func() (port.RunEngine, port.Binding, port.Record) {
		b, _, e := Fixture()
		b = EgressBinding(b)
		engine, r := &RunEngine{Engine: e, Exit: 137}, EgressRecords(b)[8]
		engine.SeedEgress(r, b)
		return engine, b, r
	})
}
func TestRefusalLogContract(t *testing.T) {
	for _, gap := range []bool{false, true} {
		log := &RefusalLog{}
		input := []byte(ProxyStdout)
		report := port.RefusalReport{}
		if gap {
			input = []byte("{\"schema\":1,\"seq\":1,\"time\":\"2026-11-09T12:00:00Z\",\"event\":\"ready\"}\n{\"schema\":1,\"seq\":3,\"time\":\"2026-11-09T12:00:01Z\",\"event\":\"refused\",\"reason\":\"not-listed\"}\n")
			report = port.RefusalReport{Outcome: port.RefusalLogGap, Gaps: []port.RefusalGap{{First: 2, Last: 2}}}
		}
		replacement := bytes.ReplaceAll(input, []byte("not-listed"), []byte("port"))
		RefusalLogContract(t, RefusalLogFixture{Log: log, Read: func(id string) []byte { return log.Copies[id] }, Fault: func(f string) { log.Fault = f }, Report: func(r port.RefusalReport) { log.Report = r }}, input, input, replacement, replacement, report)
	}
}
