package port

import (
	"strings"
	"testing"
)

func TestCredentialHelpDescribesTheEnvironmentDeliveryOfEveryRun(t *testing.T) {
	help := CredentialHelp()
	for _, want := range []string{CredentialExposureEnvironment, CredentialStagingEnvironment, CredentialOutput, CredentialNetwork, CredentialLogs, CredentialGateEnvironment} {
		if !strings.Contains(help, want+"\n") {
			t.Errorf("help lacks %q", want)
		}
	}
	for _, old := range []string{CredentialExposure, CredentialStaging, CredentialGate} {
		if strings.Contains(help, old) {
			t.Errorf("help still holds the file wording %q", old)
		}
	}
}
