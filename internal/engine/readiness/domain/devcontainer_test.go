package domain

import (
	"context"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

type devcontainerReader struct {
	request port.DevcontainerRequest
	reads   int
	read    port.Devcontainer
	issue   port.Issue
	block   chan struct{}
	takes   time.Duration
}

func (d *devcontainerReader) Read(request port.DevcontainerRequest) (port.Devcontainer, port.Issue) {
	d.request, d.reads = request, d.reads+1
	time.Sleep(d.takes)
	if d.block != nil {
		<-d.block
	}
	return d.read, d.issue
}

func TestDevcontainerIsReadOnceAfterEveryOtherCheckPassed(t *testing.T) {
	i, input, _, _ := fixture()
	reader := &devcontainerReader{read: port.Devcontainer{Configuration: `{"a":1}`}}
	i.Devcontainers = reader
	result := i.Inspect(input)
	if !result.Ready || result.Devcontainer == nil || result.Devcontainer.Configuration != `{"a":1}` || reader.reads != 1 {
		t.Fatalf("%#v reads %d", result, reader.reads)
	}
	if reader.request.Root != "/checkout" || reader.request.Manifest != "worker.json" || reader.request.Endpoint == "" {
		t.Fatalf("request %+v", reader.request)
	}
}

// Doctor observes the engine again after the inspection, against the engine
// deadline: the time the CLI took must not come out of it.
func TestDevcontainerReadDoesNotSpendTheEngineDeadline(t *testing.T) {
	i, input, engine, _ := fixture()
	deadline := time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	engine.Session.DeadlineValue = deadline
	i.Devcontainers = &devcontainerReader{read: port.Devcontainer{Configuration: "{}"}, takes: 30 * time.Millisecond}
	if got := i.Inspect(input).EngineDeadline.Sub(deadline); got < 30*time.Millisecond || got > 10*time.Second {
		t.Fatalf("engine deadline moved by %s", got)
	}
}

func TestDevcontainerRefusalLeavesNoMemberAndIsNotReady(t *testing.T) {
	i, input, _, _ := fixture()
	i.Devcontainers = &devcontainerReader{issue: port.Issue{Kind: port.DevcontainerLock, Subject: "worker.json"}}
	result := i.Inspect(input)
	if result.Ready || result.Devcontainer != nil || len(result.Issues) != 1 || result.Issues[0].Kind != port.DevcontainerLock {
		t.Fatalf("%#v", result)
	}
}

func TestDevcontainerIsNotReadAfterAnotherRefusalOrWithoutAReader(t *testing.T) {
	i, input, _, _ := fixture()
	reader := &devcontainerReader{}
	i.Devcontainers = reader
	input.OS = "plan9"
	if result := i.Inspect(input); result.Ready || reader.reads != 0 {
		t.Fatalf("read after a refusal: %#v", result)
	}
	i, input, _, _ = fixture()
	if result := i.Inspect(input); !result.Ready || result.Devcontainer != nil {
		t.Fatalf("%#v", result)
	}
	// The same input with a reader is read once and carries what it read.
	i, input, _, _ = fixture()
	reader = &devcontainerReader{read: port.Devcontainer{Configuration: "{}"}}
	i.Devcontainers = reader
	if result := i.Inspect(input); !result.Ready || result.Devcontainer == nil || reader.reads != 1 {
		t.Fatalf("a ready input was not read: %#v reads %d", result, reader.reads)
	}
}

func TestBoundedDevcontainerReadGivesUpWhenTheInvocationEnds(t *testing.T) {
	reader := &devcontainerReader{block: make(chan struct{})}
	defer close(reader.block)
	ctx, cancel := context.WithCancel(context.Background())
	bounded := boundedDevcontainers{reader, ctx}
	done := make(chan port.Issue, 1)
	go func() { _, issue := bounded.Read(port.DevcontainerRequest{Manifest: "m.json"}); done <- issue }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case issue := <-done:
		if issue.Kind != port.DevcontainerUnavailable || issue.Subject != "m.json" {
			t.Fatalf("%+v", issue)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the read outlived the invocation")
	}
}

func TestBoundedDevcontainerReadReturnsItsAnswer(t *testing.T) {
	want := port.Devcontainer{Configuration: "{}"}
	bounded := boundedDevcontainers{&devcontainerReader{read: want}, context.Background()}
	if got, issue := bounded.Read(port.DevcontainerRequest{}); issue.Kind != port.None || got.Configuration != "{}" {
		t.Fatalf("%+v %+v", got, issue)
	}
}

func TestContextReadinessBoundsTheDevcontainerRead(t *testing.T) {
	i, input, _, _ := fixture()
	i.Devcontainers = &devcontainerReader{read: port.Devcontainer{Configuration: "{}"}}
	r := i.InspectBeforeEngineContext(context.Background(), input, func(port.Result) bool { return true })
	if !r.Ready || r.Devcontainer == nil {
		t.Fatalf("%#v", r)
	}
	// An invocation that has ended gets no configuration, and so no readiness.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	i, input, _, _ = fixture()
	i.Devcontainers = &devcontainerReader{read: port.Devcontainer{Configuration: "{}"}}
	if r := i.InspectBeforeEngineContext(ctx, input, func(port.Result) bool { return true }); r.Ready {
		t.Fatalf("%#v", r)
	}
}
