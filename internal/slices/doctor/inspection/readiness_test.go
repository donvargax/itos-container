package inspection

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/domain"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	readinessfake "github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
	"github.com/donvargax/itos-container/internal/slices/doctor/port"
	"github.com/donvargax/itos-container/internal/slices/doctor/port/porttest"
)

func TestReadinessContract(t *testing.T) {
	porttest.ReadinessContract(t, func(kind readiness.Failure) port.Readiness {
		return Readiness{Inspector: domain.Inspector{Checkout: &readinessfake.Checkout{Failure: kind}}, Input: readiness.Input{Root: "/checkout"}}
	})
}

// The carried inspection reaches the shared inspector with the readiness input:
// a refused checkout pin is reported with that root and no observation.
func TestReadinessInspectCarryingUsesTheInput(t *testing.T) {
	carried := &readiness.CredentialResult{Warnings: readiness.CredentialWarnings{Omitted: 1}}
	r := Readiness{Inspector: domain.Inspector{Checkout: &readinessfake.Checkout{Failure: readiness.CheckoutUnavailable}}, Input: readiness.Input{Root: "/checkout"}}
	got := r.InspectCarrying(carried)
	if got.Ready || len(got.Issues) != 1 || got.Issues[0] != (readiness.Issue{Kind: readiness.CheckoutUnavailable, Subject: "/checkout"}) {
		t.Fatalf("carried inspection ignored the input: %#v", got)
	}
}
