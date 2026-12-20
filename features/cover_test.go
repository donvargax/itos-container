package features

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func assertCoverageEntries(t *testing.T, dir string, want []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("coverage entries: got %v, want %v", got, want)
	}
}

// Reuse the execution selector's IDs, including manual red selections in CI.
// Metadata alone cannot stand in for executed product coverage.
func readScenarioCoverage(t *testing.T, dir string, tags []string) map[string]string {
	t.Helper()
	ids := make([]string, 0, len(tags))
	for _, tag := range tags {
		ids = append(ids, strings.TrimPrefix(tag, "@"))
	}
	assertCoverageEntries(t, dir, ids)
	profiles := make(map[string]string, len(ids))
	for _, id := range ids {
		profiles[id] = readProductCoverage(t, filepath.Join(dir, id))
	}
	return profiles
}

func readProductCoverage(t *testing.T, dir string) string {
	t.Helper()
	for _, pattern := range []string{"covmeta.*", "covcounters.*"} {
		files, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil || len(files) == 0 {
			t.Fatalf("missing %s in %s (%v)", pattern, dir, err)
		}
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil || len(data) == 0 {
				t.Fatalf("unreadable or empty coverage file %s (%v)", file, err)
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	profile := filepath.Join(t.TempDir(), "coverage.out")
	cmd := exec.CommandContext(ctx, "go", "tool", "covdata", "textfmt", "-i="+dir, "-o="+profile)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("read product coverage: %v\n%s", err, out)
	}
	data, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "mode: atomic\n") || !executedCoverage(text, "/internal/") {
		t.Fatalf("%s lacks atomic executed product coverage", dir)
	}
	return text
}

func executedCoverage(profile, source string) bool {
	for line := range strings.SplitSeq(profile, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && strings.Contains(fields[0], source) && !strings.Contains(fields[0], "/porttest/") && !strings.Contains(fields[0], "_test.go:") && fields[2] != "0" {
			return true
		}
	}
	return false
}
