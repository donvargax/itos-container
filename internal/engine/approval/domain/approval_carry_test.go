package domain

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// carryingReadiness records the observation Approve asks it to carry.
type carryingReadiness struct {
	*porttest.Readiness
	carried *readiness.CredentialResult
	calls   int
}

func (r *carryingReadiness) InspectCarrying(c *readiness.CredentialResult) readiness.Result {
	r.calls++
	r.carried = c
	result := r.Result
	result.Credentials = &readiness.CredentialResult{Warnings: readiness.CredentialWarnings{Omitted: 9}}
	return result
}

func TestApproveObservesNoSourceAfterConsent(t *testing.T) {
	for _, carrying := range []bool{true, false} {
		service, ready, _, store := serviceFixture()
		reviewed := &readiness.CredentialResult{Warnings: readiness.CredentialWarnings{Omitted: 3}}
		ready.Result.Credentials = reviewed
		review := service.Inspect()
		var spy *carryingReadiness
		if carrying {
			spy = &carryingReadiness{Readiness: ready}
			service.Readiness = spy
		}
		reads := ready.Reads
		got := service.Approve(review)
		if got.Failure != "" || store.Writes != 1 {
			t.Fatalf("carrying=%v: approval did not publish: %#v", carrying, got)
		}
		if got.Inspection.Credentials != reviewed {
			t.Fatalf("carrying=%v: the approval did not keep the review's observation: %#v", carrying, got.Inspection.Credentials)
		}
		if carrying && (spy.calls != 1 || spy.carried != reviewed || ready.Reads != reads) {
			t.Fatalf("approve did not ask for a carried inspection: %d %v", spy.calls, ready.Reads-reads)
		}
	}
}

func TestApproveRefusalKeepsTheReviewedObservation(t *testing.T) {
	service, ready, host, _ := serviceFixture()
	reviewed := &readiness.CredentialResult{Warnings: readiness.CredentialWarnings{Omitted: 3}}
	ready.Result.Credentials = reviewed
	review := service.Inspect()
	host.GID = "4000"
	got := service.Approve(review)
	if got.Failure != "approve.changed" || got.Inspection.Credentials != reviewed {
		t.Fatalf("a changed review lost its observation: %#v", got)
	}
}
