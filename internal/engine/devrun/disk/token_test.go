package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

func source(t *testing.T, data string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude-token")
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTokenIsTheSourcesBytesWithoutTheFinalNewlines(t *testing.T) {
	got, err := Files{}.Token(port.Plan{Token: source(t, "abc\ndef\n\n", 0o600)})
	if err != nil || got != "abc\ndef" {
		t.Errorf("Token = %q, %v; want the bytes with the final newlines gone", got, err)
	}
}

func TestTokenRefusesASourceThatCannotGiveOne(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.WriteFile(real, []byte("token"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"missing":          filepath.Join(dir, "absent"),
		"empty":            source(t, "", 0o600),
		"only newlines":    source(t, "\n\n", 0o600),
		"group readable":   source(t, "token", 0o640),
		"too large":        source(t, strings.Repeat("x", 65537), 0o600),
		"a link":           link,
		"a directory":      dir,
		"holds a NUL byte": source(t, "to\x00ken", 0o600),
	}
	for name, path := range cases {
		if got, err := (Files{}).Token(port.Plan{Token: path}); !errors.Is(err, port.ErrToken) || got != "" {
			t.Errorf("%s: Token = %q, %v; want ErrToken", name, got, err)
		}
	}
	if got, err := (Files{}).Token(port.Plan{Token: source(t, strings.Repeat("x", 65536), 0o600)}); err != nil || len(got) != 65536 {
		t.Errorf("a source of exactly 65536 bytes: %d bytes, %v", len(got), err)
	}
}

const (
	claudeID     = "ghcr.io/anthropics/devcontainer-features/claude-code:1"
	claudeDigest = "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

func approved(id string) []approvedFeature {
	digest := claudeDigest
	return []approvedFeature{{ID: id, Type: "oci", Digest: &digest}}
}

func TestHarnessNamesTheAddedFeatureByItsApprovedDigest(t *testing.T) {
	got, err := harness(map[string]any{"image": "x"}, true, approved(claudeID))
	want := `{"ghcr.io/anthropics/devcontainer-features/claude-code@` + claudeDigest + `":{}}`
	if err != nil || got != want {
		t.Errorf("harness = %q, %v; want %q", got, err, want)
	}
}

func TestHarnessAddsNothingWithoutAGrant(t *testing.T) {
	if got, err := harness(map[string]any{}, false, approved(claudeID)); err != nil || got != "" {
		t.Errorf("harness = %q, %v; want none", got, err)
	}
}

func TestHarnessAddsNothingWhenTheProjectListsTheFeatureUnderAnyTagOrDigest(t *testing.T) {
	for _, key := range []string{
		"ghcr.io/anthropics/devcontainer-features/claude-code",
		"ghcr.io/anthropics/devcontainer-features/claude-code:1",
		"ghcr.io/anthropics/devcontainer-features/claude-code:latest",
		"ghcr.io/anthropics/devcontainer-features/claude-code@" + claudeDigest,
	} {
		project := map[string]any{"features": map[string]any{key: map[string]any{}}}
		if got, err := harness(project, true, approved(key)); err != nil || got != "" {
			t.Errorf("a project listing %q: harness = %q, %v; want none", key, got, err)
		}
	}
}

func TestHarnessAddsTheFeatureForAProjectThatListsOnlyOthers(t *testing.T) {
	project := map[string]any{"features": map[string]any{"ghcr.io/anthropics/devcontainer-features/claude-code-extra:1": map[string]any{}, "ghcr.io/devcontainers/features/node:1": map[string]any{}}}
	if got, err := harness(project, true, approved(claudeID)); err != nil || got == "" {
		t.Errorf("harness = %q, %v; want the feature added", got, err)
	}
}

func TestHarnessRefusesAGrantWhoseApprovalHoldsNoFeature(t *testing.T) {
	if _, err := harness(map[string]any{}, true, nil); err == nil {
		t.Error("an approval with a grant and no feature was accepted")
	}
}

func TestPinsLeaveOutTheFeatureTheProductAdds(t *testing.T) {
	if got := pinsOf(approved(claudeID), true); len(got) != 0 {
		t.Errorf("pins = %+v, want none for the added feature", got)
	}
	if got := pinsOf(approved(claudeID), false); len(got) != 1 {
		t.Errorf("pins = %+v, want the project's own listing of the feature kept", got)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestReadTokenRefusesASourceThatCannotBeReadOrGrewPastTheBound(t *testing.T) {
	if got, err := readToken(failingReader{}); !errors.Is(err, port.ErrToken) || got != "" {
		t.Errorf("a reader that fails: %q, %v; want ErrToken", got, err)
	}
	if got, err := readToken(strings.NewReader(strings.Repeat("x", 65537))); !errors.Is(err, port.ErrToken) || got != "" {
		t.Errorf("a source that grew past the bound: %d bytes, %v; want ErrToken", len(got), err)
	}
	if got, err := readToken(strings.NewReader("tok\n")); err != nil || got != "tok" {
		t.Errorf("a token: %q, %v", got, err)
	}
}
