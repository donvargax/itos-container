package port_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
)

func TestProblemsDistinguishesUnavailableStateFromUncertainPublication(t *testing.T) {
	for _, tc := range []struct {
		failure port.Failure
		want    port.Problem
	}{
		{
			failure: "state.unavailable",
			want: port.Problem{
				Rule: "approval.state.unavailable", Exit: 3, Field: "approval",
				Message: "Approval state is unavailable",
				Fix: "resolve the cause and inspect again with itos container doctor; approve cannot clear it. The effective user needs a local /etc/passwd entry with an existing absolute home directory, so LDAP or SSSD-only accounts are refused. " +
					"A state location the catalog retains may be missing or unreadable, which refuses every selection on the account until the host user restores the original directory or removes its record under the account home's .local/state/itos-container/coordination after confirming no worker uses it. " +
					"Admission, session or intent records with no catalog beside them refuse the selection that holds them, and every selection when they are in the account home's .local/state/itos-container, so choosing another XDG_STATE_HOME does not help there; the host user moves those directories out of the tree after confirming no worker uses them",
			},
		},
		{
			failure: "state.path",
			want: port.Problem{
				Rule: "approval.state.path", Exit: 1, Field: "approval",
				Message: "Approval state path is unsafe or was substituted",
				Fix:     "use a stable state tree outside the checkout without symbolic links; the account home's own path must have none either, and XDG_STATE_HOME cannot move that anchor",
			},
		},
		{
			failure: "state.location",
			want: port.Problem{
				Rule: "approval.state.location", Exit: 2, Field: "approval",
				Message: "Host state location must be absolute, valid UTF-8 and at most 4095 bytes",
				Fix:     "set an absolute XDG_STATE_HOME, or an absolute HOME for its fallback, whose selected state path including /itos-container is valid UTF-8 and at most 4095 bytes",
			},
		},
		{
			failure: "state.write",
			want: port.Problem{
				Rule: "approval.state.write", Exit: 75, Field: "approval",
				Message: "Approval publication could not be confirmed durable",
				Fix:     "inspect actual state with itos container doctor before retrying approval",
			},
		},
	} {
		t.Run(string(tc.failure), func(t *testing.T) {
			view := port.View{Failure: tc.failure}
			view.Inspection.Ready = true
			if got := port.Problems(view); !reflect.DeepEqual(got, []port.Problem{tc.want}) {
				t.Fatalf("Problems = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestProblemsNameTheChangedPathAndTheEntryToMoveAside(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change port.PathChange
		fix    string
	}{
		{
			name:   "location",
			change: port.PathChange{Changed: "/state/p\n", Repair: "/fixed/coordination/a.json", Location: "/state/p\n/itos-container"},
			fix:    `restore the original directory at "/state/p\n", or, after confirming no worker uses state recorded under "/state/p\n/itos-container", move its catalog record "/fixed/coordination/a.json" out of the coordination directory; then inspect again with itos container doctor`,
		},
		{
			name:   "fixed tree",
			change: port.PathChange{Changed: "/fixed/coordination", Repair: "/fixed"},
			fix:    `restore the original directory at "/fixed/coordination", or, after confirming no worker runs on this account, move "/fixed" aside; then inspect again with itos container doctor`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := port.View{Failure: port.PathFailure(tc.change)}
			view.Inspection.Ready = true
			path := tc.change.Changed
			want := port.Problem{
				Rule: "approval.state.path", Exit: 1, Field: "approval", Path: &path,
				Message: "Approval state path " + strconv.Quote(path) + " no longer has the identity the control-state catalog recorded",
				Fix:     tc.fix,
			}
			if got := port.Problems(view); !reflect.DeepEqual(got, []port.Problem{want}) {
				t.Fatalf("Problems = %+v, want %+v", got, want)
			}
			if strings.Contains(want.Message, "; ") {
				t.Fatalf("message would split the plain line: %s", want.Message)
			}
		})
	}
}

func TestPathFailureKeepsItsRuleAndDetail(t *testing.T) {
	change := port.PathChange{Changed: "/a", Repair: "/b", Location: "/c"}
	failure := port.PathFailure(change)
	if got, ok := failure.PathChange(); !ok || got != change {
		t.Fatalf("PathChange = %+v %t", got, ok)
	}
	if failure.Rule() != "state.path" {
		t.Fatalf("Rule = %q", failure.Rule())
	}
	for _, plain := range []port.Failure{"state.path", "state.exposed", "", port.Failure("state.path\x00\x00/b\x00"), port.Failure("state.unsafe\x00/a\x00/b\x00")} {
		if _, ok := plain.PathChange(); ok {
			t.Errorf("%q carries a path change", plain)
		}
	}
	if port.Failure("state.exposed").Rule() != "state.exposed" {
		t.Fatal("a plain failure changed its rule")
	}
}

func TestProblemsNamesTheManifestOfSettingsTooLargeToRecord(t *testing.T) {
	inspection := porttest.Ready()
	inspection.Manifest.Path = "worker.json"
	problems := port.Problems(port.View{Inspection: inspection, Failure: port.TooLarge})
	if len(problems) != 1 || problems[0].Rule != "devcontainer.complexity" || problems[0].Exit != 2 || problems[0].Field != "worker.json" {
		t.Fatalf("%+v", problems)
	}
}
