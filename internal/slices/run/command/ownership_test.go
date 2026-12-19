package command

import (
	"fmt"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestCheckoutOverlapReportsRefusalAndOriginalRecoveryGuidance(t *testing.T) {
	code, problems := Classify(fmt.Errorf("launch: %w", runFailure{outcome: port.CheckoutOverlap}))
	if code != 1 || len(problems) != 1 || problems[0].Exit != 1 || problems[0].Rule != "run.checkout-overlap" || !strings.Contains(problems[0].Fix, "original checkout") || !strings.Contains(problems[0].Message, "unfinished session") {
		t.Fatal("overlapping checkout lost its refusal or recovery guidance", code, problems)
	}
}

func TestAChangedLocalFeatureFolderNeedsApprovalAndNamesTheFeaturesPointer(t *testing.T) {
	code, problems := Classify(fmt.Errorf("launch: %w", runFailure{outcome: port.ApprovalChanged}))
	if code != 77 || len(problems) != 1 || problems[0].Exit != 77 || problems[0].Rule != "run.approval-changed" ||
		!strings.Contains(problems[0].Message, "run approval changed at /devcontainer/features") || !strings.Contains(problems[0].Message, "needs approval (exit 77)") || !strings.Contains(problems[0].Fix, "itos container approve") {
		t.Fatal("a changed feature folder was not an approval change", code, problems)
	}
}
