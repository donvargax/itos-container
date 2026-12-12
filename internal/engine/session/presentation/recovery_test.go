package presentation_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/engine/session/presentation"
)

func TestRecoveryPresentationOrdersEveryProblemAndSession(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	wantProblems := []port.RecoveryFailure{{Session: a, Outcome: port.Incomplete}, {Session: a, Outcome: port.Unsafe}, {Session: b, Outcome: port.Invalid}}
	wantRules := []string{"recovery.temporary", "recovery.unsafe-state", "recovery.invalid-state"}
	// Both input orders exercise ordering independently of the upstream domain.
	// Duplicate facts must survive rendering rather than becoming deduplicated.
	for _, reverse := range []bool{false, true} {
		problems := slices.Clone(wantProblems)
		sessions := []port.RecoveryEntry{{ID: a}, {ID: a}, {ID: b}}
		if reverse {
			slices.Reverse(problems)
			slices.Reverse(sessions)
		}
		var out, errout bytes.Buffer
		code := (presentation.UI{Out: &out, Err: &errout}).Print(port.RecoveryResult{Failures: problems, Entries: sessions}, true)
		var got struct {
			Problems []presentation.Problem
			Sessions []port.RecoveryEntry
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil || code != 75 || len(got.Problems) != 3 || len(got.Sessions) != 3 {
			t.Fatal("lost recovery facts", out.String(), code, err)
		}
		for n, p := range got.Problems {
			if p.Session != wantProblems[n].Session || p.Rule != wantRules[n] {
				t.Fatal("problems are not ordered by session then rule", got.Problems)
			}
		}
		if got.Sessions[0].ID != a || got.Sessions[1].ID != a || got.Sessions[2].ID != b {
			t.Fatal("sessions are not ordered or a duplicate was lost", got.Sessions)
		}
	}
}

func TestRecoveryPresentationClassifiesAndSortsWithoutRawErrors(t *testing.T) {
	for _, example := range []struct {
		failure port.Outcome
		rule    string
		code    int
	}{{port.Usage, "usage", 2}, {port.Refused, "not-owned", 1}, {port.Unsafe, "unsafe-state", 1}, {port.Invalid, "invalid-state", 2}, {port.Environment, "environment", 3}, {port.EnvironmentMissing, "environment", 3}, {port.Uncertain, "temporary", 75}, {port.Incomplete, "temporary", 75}, {port.IntentWrite, "temporary", 75}, {port.OwnershipWrite, "temporary", 75}, {port.CompletionWrite, "temporary", 75}, {port.ExecutionFailed, "temporary", 75}, {port.Internal, "internal", 70}, {"raw-sensitive-marker", "internal", 70}} {
		var out, errout bytes.Buffer
		r := port.RecoveryResult{Failures: []port.RecoveryFailure{{Session: "raw-sensitive-marker", Outcome: example.failure}}}
		code := (presentation.UI{Out: &out, Err: &errout}).Print(r, true)
		var report struct {
			Schema   int
			OK       bool
			Problems []presentation.Problem
			Sessions []port.RecoveryEntry
		}
		if json.Unmarshal(out.Bytes(), &report) != nil || code != example.code || report.Schema != 1 || report.OK || report.Sessions == nil || len(report.Problems) != 1 || report.Problems[0].Rule != "recovery."+example.rule || report.Problems[0].Session != "" || strings.Contains(out.String()+errout.String(), "raw-sensitive-marker") {
			t.Fatal(example, out.String(), errout.String(), code)
		}
	}
	var out, errout bytes.Buffer
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	r := port.RecoveryResult{Failures: []port.RecoveryFailure{{Session: b, Outcome: port.Invalid}, {Session: a, Outcome: port.Incomplete}, {Session: a, Outcome: port.Unsafe}, {Session: a, Outcome: port.Unsafe}}, Entries: []port.RecoveryEntry{{ID: b}, {ID: a}, {ID: a}}}
	if code := (presentation.UI{Out: &out, Err: &errout}).Print(r, true); code != 75 {
		t.Fatal(code)
	}
	var report struct {
		Problems []presentation.Problem
		Sessions []port.RecoveryEntry
	}
	if json.Unmarshal(out.Bytes(), &report) != nil {
		t.Fatal(out.String())
	}
	if report.Problems[0].Session != a || report.Problems[0].Rule != "recovery.temporary" || report.Problems[3].Session != b || report.Sessions[0].ID != a || report.Sessions[2].ID != b {
		t.Fatal(report)
	}
}
func TestPlainRecoveryExplainsEmptyUnknownAndKnownOutcomes(t *testing.T) {
	var out, errout bytes.Buffer
	u := presentation.UI{Out: &out, Err: &errout}
	if u.Print(port.RecoveryResult{}, false) != 0 || !strings.Contains(out.String(), "No owned sessions") {
		t.Fatal(out.String())
	}
	out.Reset()
	exit := 7
	id := strings.Repeat("b", 64)
	r := port.RecoveryResult{Entries: []port.RecoveryEntry{{ID: id, State: "running", Resource: "running", Controller: "absent", Cleanup: "pending", StopCandidate: true, Retry: []string{"itos", "container", "stop", id}}, {ID: strings.Repeat("a", 64), State: "stopped", Resource: "absent", Cleanup: "complete", WorkloadExit: &exit}}}
	if u.Print(r, false) != 0 || !strings.Contains(out.String(), "workload_exit unknown") || !strings.Contains(out.String(), "workload_exit 7") || !strings.Contains(out.String(), "itos container stop "+id) {
		t.Fatal(out.String())
	}
}

func TestPlainStatusGivesTheCredentialLinesWhetherTheApprovalWasMadeOnTheCLIPath(t *testing.T) {
	for _, cli := range []bool{false, true} {
		var seen [][2]bool
		ui := presentation.UI{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}, Credentials: func(_ []approval.CredentialGrant, network, onCLI bool) []string {
			seen = append(seen, [2]bool{network, onCLI})
			return []string{"credential line"}
		}}
		var out bytes.Buffer
		ui.Out = &out
		entry := port.RecoveryEntry{ID: strings.Repeat("a", 64), Credentials: []approval.CredentialGrant{{Kind: "claude-token"}}, CredentialNetwork: true, CredentialCLI: cli}
		ui.Print(port.RecoveryResult{Entries: []port.RecoveryEntry{entry}}, false)
		if len(seen) != 1 || seen[0] != [2]bool{true, cli} || !strings.Contains(out.String(), "credential line") {
			t.Errorf("CLI path %v: the credential lines were asked for %v, output %q", cli, seen, out.String())
		}
	}
}

// Failures of one session and rule keep the order recovery reported them in, whichever it was, and
// then the rules order them: a sort that were free to swap equal keys would print them either way.
func TestEqualProblemsAndEntriesKeepTheOrderRecoveryReportedThem(t *testing.T) {
	a := strings.Repeat("a", 64)
	one := port.RecoveryFailure{Session: a, Outcome: port.Unsafe, HomeClaims: []port.HomeClaim{{StateRoot: "/one", Session: a}}}
	two := port.RecoveryFailure{Session: a, Outcome: port.Unsafe, HomeClaims: []port.HomeClaim{{StateRoot: "/two", Session: a}}}
	for _, failures := range [][]port.RecoveryFailure{{one, two}, {two, one}} {
		entries := []port.RecoveryEntry{{ID: a, State: "first"}, {ID: a, State: "second"}, {ID: a, State: "third"}}
		var out bytes.Buffer
		(presentation.UI{Out: &out, Err: &bytes.Buffer{}}).Print(port.RecoveryResult{Failures: failures, Entries: entries}, true)
		var report struct {
			Problems []presentation.Problem
			Sessions []port.RecoveryEntry
		}
		if err := json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Problems) != 2 || len(report.Sessions) != 3 {
			t.Fatal(err, out.String())
		}
		for i, f := range failures {
			if !strings.Contains(report.Problems[i].Fix, f.HomeClaims[0].StateRoot) {
				t.Errorf("problem %d fix %q, want the one reported %d-th: %q", i, report.Problems[i].Fix, i+1, f.HomeClaims[0].StateRoot)
			}
		}
		for i, state := range []string{"first", "second", "third"} {
			if report.Sessions[i].State != state {
				t.Errorf("session %d is %q, want %q: equal entries changed places", i, report.Sessions[i].State, state)
			}
		}
	}
}

func TestProblemsOfOneSessionAreOrderedByRuleWhateverTheReportedOrder(t *testing.T) {
	a := strings.Repeat("a", 64)
	temporary, unsafe := port.RecoveryFailure{Session: a, Outcome: port.Incomplete}, port.RecoveryFailure{Session: a, Outcome: port.Unsafe}
	for _, failures := range [][]port.RecoveryFailure{{temporary, unsafe}, {unsafe, temporary}} {
		var out bytes.Buffer
		(presentation.UI{Out: &out, Err: &bytes.Buffer{}}).Print(port.RecoveryResult{Failures: failures}, true)
		var report struct{ Problems []presentation.Problem }
		if err := json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Problems) != 2 || report.Problems[0].Rule != "recovery.temporary" || report.Problems[1].Rule != "recovery.unsafe-state" {
			t.Fatal(err, out.String())
		}
	}
}
