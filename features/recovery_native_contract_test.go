package features

import (
	"strings"
	"testing"
)

func TestRecoveryPrintedArgv(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"itos container stop " + id, true},
		{"cleanup failed\nRetry: itos container stop " + id + "\nUse the same effective project.\n", true},
		{"itos container stop <session>", false},
		{"itos container stop " + strings.ToUpper(id), false},
		{"itos container stop " + id + "a", false},
		{"itos container stop " + id + "; touch marker", false},
		{"itos container stop " + id + " --all", false},
		{"itos container stop intents/" + id + ".json", false},
	} {
		matches := recoveryRetryPattern.FindAllStringSubmatch(tc.text, -1)
		valid := len(matches) == 1 && matches[0][1] == id
		if valid != tc.want {
			t.Fatalf("retry extraction for %q = %v, expected %v", tc.text, valid, tc.want)
		}
	}
}
