package disk

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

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

type info struct {
	mode fs.FileMode
	size int64
}

func (info) Name() string        { return "claude-token" }
func (i info) Size() int64       { return i.size }
func (i info) Mode() fs.FileMode { return i.mode }
func (info) ModTime() time.Time  { return time.Time{} }
func (i info) IsDir() bool       { return i.mode.IsDir() }
func (info) Sys() any            { return nil }

func TestTokenSourceAcceptsOnlyAPrivateRegularFileWithinTheBound(t *testing.T) {
	good := info{0o600, 10}
	if !tokenSource(good, nil) {
		t.Fatal("a private regular file of ten bytes was refused")
	}
	for _, ok := range []info{{0o400, 1}, {0o600, tokenBound}} {
		if !tokenSource(ok, nil) {
			t.Errorf("%+v was refused", ok)
		}
	}
	// Each case has exactly one fault, so each refusal is that check's alone.
	faults := map[string]struct {
		info info
		err  error
	}{
		"not examinable":   {good, errors.New("stat failed")},
		"a directory":      {info{fs.ModeDir | 0o600, 10}, nil},
		"a named pipe":     {info{fs.ModeNamedPipe | 0o600, 10}, nil},
		"a device":         {info{fs.ModeDevice | 0o600, 10}, nil},
		"group readable":   {info{0o640, 10}, nil},
		"group writable":   {info{0o620, 10}, nil},
		"group executable": {info{0o610, 10}, nil},
		"other readable":   {info{0o604, 10}, nil},
		"other writable":   {info{0o602, 10}, nil},
		"other executable": {info{0o601, 10}, nil},
		"empty":            {info{0o600, 0}, nil},
		"past the bound":   {info{0o600, tokenBound + 1}, nil},
	}
	for name, fault := range faults {
		if tokenSource(fault.info, fault.err) {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestTokenSourceNeverLooksAtTheInfoWhenTheStatFailed(t *testing.T) {
	if tokenSource(nil, errors.New("stat failed")) {
		t.Error("a failed stat was accepted")
	}
}
