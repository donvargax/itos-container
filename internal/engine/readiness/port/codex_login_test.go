package port

import "testing"

func TestCodexLoginWarningLineQuotesTheDirectory(t *testing.T) {
	got := CodexLoginWarningLine(CodexLoginWarning{Rule: CodexLoginWarningRule, Path: "/vault/lo\"gin"})
	want := `warning credential.codex_login "/vault/lo\"gin": the Codex login directory holds more than its login file, and run binds all of it read-write`
	if got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}

func TestCodexLoginWarningsOfAMissingResultAreEmpty(t *testing.T) {
	var none *CredentialResult
	if none.CodexLoginWarnings() != nil {
		t.Fatal("a nil result reported warnings")
	}
	list := []CodexLoginWarning{{Rule: CodexLoginWarningRule, Path: "/a"}}
	if got := (&CredentialResult{CodexLogin: list}).CodexLoginWarnings(); len(got) != 1 || got[0] != list[0] {
		t.Fatalf("%v", got)
	}
}
