package port_test

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func TestCredentialWarningsRequireCanonicalEntries(t *testing.T) {
	first := port.CredentialWarning{Rule: port.FilesystemWarningRule, Path: "/fixture", Filesystem: "9p"}
	second := port.CredentialWarning{Rule: port.FilesystemWarningRule, Path: "/fixture", Filesystem: "overlay"}
	for _, test := range []struct {
		name          string
		first, second port.CredentialWarning
		used, omitted int
		valid         bool
	}{
		{"sorted entries", first, second, 2, 0, true},
		{"empty unused slot", first, port.CredentialWarning{}, 1, 0, true},
		{"omitted warning with spare capacity", first, second, 2, 1, false},
		{"populated unused slot", first, second, 1, 0, false},
		{"duplicate entries", first, first, 2, 0, false},
		{"out of order entries", second, first, 2, 0, false},
		{"invalid entry", port.CredentialWarning{}, second, 2, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			warnings := port.CredentialWarnings{
				Entries: [port.MaxCredentialWarnings]port.CredentialWarning{test.first, test.second},
				Used:    test.used,
				Omitted: test.omitted,
			}
			if got := warnings.Valid(); got != test.valid {
				t.Fatalf("Valid() = %t, want %t", got, test.valid)
			}
		})
	}
}
