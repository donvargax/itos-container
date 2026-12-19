package port_test

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestAKeyNamesCodexByItsLastPathElement(t *testing.T) {
	for key, want := range map[string]bool{
		"ghcr.io/jsburckhardt/devcontainer-features/codex:1":       true,
		"ghcr.io/other/features/codex@sha256:aaaa":                 true,
		"registry:5000/features/codex":                             true,
		"./codex":                                                  true,
		"codex":                                                    true,
		"ghcr.io/x/codex-tools:1":                                  false,
		"ghcr.io/codex/features/node:1":                            false,
		"ghcr.io/anthropics/devcontainer-features/claude-code:1.0": false,
	} {
		if got := port.NamesCodex(key); got != want {
			t.Errorf("NamesCodex(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestTheExtraFilesWarningQuotesTheDirectoryAndIsEmptyWithNone(t *testing.T) {
	var none *port.CredentialResult
	if none.ExtraFilesWarning() != "" || (&port.CredentialResult{}).ExtraFilesWarning() != "" {
		t.Fatal("a warning with no extra files")
	}
	got := (&port.CredentialResult{ExtraFiles: `/h/a "b"`}).ExtraFilesWarning()
	want := `warning credential.extra-files "/h/a \"b\"": the Codex login directory holds files besides the login file, which a run's workload can read and change; move them out`
	if got != want {
		t.Fatalf("%q", got)
	}
}
