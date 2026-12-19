package features

import (
	"context"
)

type egressStep struct {
	Op, Name, Mode, Method, Target, Input, Nonce, URL string
	Count                                             int
}

type egressProbeResult struct {
	Op, Name, Mode, Method, Target, Input string
	OK, Closed                            bool
	Status, Body, Received                int
	Sent, Answered                        int
	Peer, Reply, Location, Error          string
}

type egressProbeReport struct {
	Env     map[string]string
	Results []egressProbeResult
	Done    bool
}

type egressNativeRun struct {
	cancel context.CancelFunc
	done   chan struct{}

	started bool
	// the harness's own extra attachments, recorded apart
	// the worker's registered session, read at the attach barrier when wanted
}

func (run *egressNativeRun) stop() {
	if !run.started {
		return
	}
	select {
	case <-run.done:
	default:
		run.cancel()
		<-run.done
	}
}
