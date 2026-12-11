package domain

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	"github.com/donvargax/itos-container/internal/engine/devrun/port/porttest"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

// openRig is a rig whose approved plan is an open run, with an egress that shares its order log
// with the engine's removals.
func openRig() (*rig, *porttest.Egress, *[]string) {
	r := newRig()
	r.files.PlanValue.Open = true
	log := &[]string{}
	egress := &porttest.Egress{Route: port.Route{Network: "run-net", Proxy: "http://172.30.1.2:3128"}, Log: log}
	r.engine.Log, r.engine.Found = log, []string{"found"}
	r.runner.Egress = egress
	return r, egress, log
}

func TestAnOpenRunStartsItsEgressBeforeUpAndJoinsTheContainerToIt(t *testing.T) {
	r, egress, log := openRig()
	order := []string{}
	r.cli.Do = func(_ context.Context, call port.Call) port.Result {
		order = append(order, call.Args[0]+":"+strings.Join(*log, ","))
		return port.Result{}
	}
	durable := approval.Durable{Frozen: approval.Frozen{Settings: "settings"}, ProxyImageID: "sha256:" + strings.Repeat("b", 64)}
	got := r.runner.Run(context.Background(), durable, []string{"git"}, session.Streams{})
	if got.Outcome != session.Complete && got.Outcome != "" || !got.Exited {
		t.Fatalf("result = %+v", got)
	}
	want := port.Open{Label: wantLabel, Token: strings.Repeat("0123456789abcdef", 4)[:32], UID: "1001", GID: "1002", ProxyImageID: durable.ProxyImageID}
	if len(egress.Opens) != 1 || egress.Opens[0] != want || egress.Endpoints[0] != "unix:///sock" {
		t.Errorf("egress was started with %+v at %v, want %+v at unix:///sock", egress.Opens, egress.Endpoints, want)
	}
	if order[0] != "up:start" {
		t.Errorf("the first CLI call saw the order log %q, want the egress started before up", order[0])
	}
	args := r.files.Written["runArgs"].([]any)
	if !reflect.DeepEqual(args[4], "--network=run-net") {
		t.Errorf("runArgs = %v, want the run's network in place of none", args)
	}
	if env := r.files.Written["remoteEnv"].(map[string]any); env["HTTPS_PROXY"] != "http://172.30.1.2:3128" || env["https_proxy"] != "http://172.30.1.2:3128" {
		t.Errorf("remoteEnv = %v", env)
	}
}

func TestAnOpenRunRemovesItsContainersBeforeItsNetworks(t *testing.T) {
	r, egress, log := openRig()
	r.runner.Run(context.Background(), approval.Durable{}, []string{"git"}, session.Streams{})
	// the workload by the run's label and the proxy container by its own, then the networks
	if want := []string{"start", "remove-container", "remove-container", "remove-networks"}; !reflect.DeepEqual(*log, want) {
		t.Errorf("order = %v, want %v", *log, want)
	}
	token := strings.TrimPrefix(wantLabel, port.LabelKey+"=")
	if want := []string{wantLabel, port.ProxyLabelKey + "=" + token}; !reflect.DeepEqual(r.engine.Labels, want) {
		t.Errorf("containers were listed by %v, want the run's label and the proxy's", r.engine.Labels)
	}
	if !reflect.DeepEqual(egress.Labels, []string{wantLabel}) {
		t.Errorf("networks were removed by the labels %v, want the run's %q", egress.Labels, wantLabel)
	}
}

func TestAnEgressThatCannotStartIsAFailedUpThatNeverCallsTheCLIAndStillCleans(t *testing.T) {
	r, egress, log := openRig()
	egress.StartErr = porttest.ErrFailure
	var errs bytes.Buffer
	got := r.runner.Run(context.Background(), approval.Durable{}, []string{"git"}, session.Streams{Err: &errs})
	if got.Outcome != session.UpFailed || len(r.cli.Calls) != 0 || r.files.Written != nil {
		t.Errorf("result = %+v after %d CLI calls, written %v", got, len(r.cli.Calls), r.files.Written)
	}
	if !strings.Contains(errs.String(), porttest.ErrFailure.Error()) {
		t.Errorf("standard error = %q, want the failure shown", errs.String())
	}
	if want := []string{"start", "remove-container", "remove-container", "remove-networks"}; !reflect.DeepEqual(*log, want) || !r.files.Removed {
		t.Errorf("order = %v, directory removed %v", *log, r.files.Removed)
	}
}

func TestASignalWhileTheEgressStartsKeepsTheSignalAndStillCleans(t *testing.T) {
	for _, signal := range []string{"SIGINT", "SIGTERM"} {
		ctx, cancel := context.WithCancelCause(context.Background())
		r, egress, log := openRig()
		egress.Wait = func(c context.Context) error {
			cancel(session.Interrupt{Signal: signal})
			<-c.Done()
			return c.Err()
		}
		var errs bytes.Buffer
		got := r.runner.Run(ctx, approval.Durable{}, []string{"git"}, session.Streams{Err: &errs})
		if got.Signal != signal || got.Outcome != "" || got.Cleanup != session.Complete || len(r.cli.Calls) != 0 {
			t.Errorf("%s: result = %+v after %d CLI calls", signal, got, len(r.cli.Calls))
		}
		if want := []string{"start", "remove-container", "remove-container", "remove-networks"}; !reflect.DeepEqual(*log, want) || !r.files.Removed {
			t.Errorf("%s: order = %v, directory removed %v", signal, *log, r.files.Removed)
		}
	}
}

func TestANetworkThatCannotBeRemovedIsIncompleteCleanup(t *testing.T) {
	r, egress, _ := openRig()
	egress.RemoveErr = porttest.ErrFailure
	if got := r.runner.Run(context.Background(), approval.Durable{}, []string{"git"}, session.Streams{}); got.Cleanup != session.Incomplete {
		t.Errorf("cleanup = %q, want incomplete", got.Cleanup)
	}
}

func TestAnOfflineRunNeverTouchesTheEgress(t *testing.T) {
	r := newRig()
	egress := &porttest.Egress{StartErr: porttest.ErrFailure, RemoveErr: porttest.ErrFailure}
	r.runner.Egress = egress
	got := r.run(context.Background(), session.Streams{}, "git")
	if len(egress.Opens) != 0 || len(egress.Labels) != 0 || got.Cleanup != session.Complete {
		t.Errorf("offline run started %v, removed %v, cleanup %q", egress.Opens, egress.Labels, got.Cleanup)
	}
}
