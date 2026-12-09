//go:build unix

package devcontainer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func writeFile(t *testing.T, path, text string) os.FileInfo {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return mustStat(t, path)
}

func TestFileBytesAreBoundedByWhatTheFolderHasLeft(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	// Exactly what is left is covered.
	w := &walker{bytes: maxBytes - 4}
	if _, err := w.file(path, writeFile(t, path, "four")); err != nil || w.bytes != maxBytes {
		t.Fatalf("the last bytes left were refused: %v, %d", err, w.bytes)
	}
	// One byte more is refused by its size, before any of it is read.
	w = &walker{bytes: maxBytes - 4}
	if _, err := w.file(path, writeFile(t, path, "fives")); err == nil || w.bytes != maxBytes-4 {
		t.Fatalf("a file over the bound was read: %v, %d", err, w.bytes)
	}
	// A file that grows after its size was checked is read one byte past what is
	// left, so it is refused and never digested cut short.
	info := writeFile(t, path, "ab")
	writeFile(t, path, "abcdefghij")
	w = &walker{bytes: maxBytes - 4}
	if sum, err := w.file(path, info); err == nil || sum != "" || w.bytes != maxBytes+1 {
		t.Fatalf("a grown file was digested: %q %v, %d", sum, err, w.bytes)
	}
}

func TestFileRefusesWhatItCannotOpenOrRead(t *testing.T) {
	dir := t.TempDir()
	info := writeFile(t, filepath.Join(dir, "a"), "a")
	if _, err := (&walker{}).file(filepath.Join(dir, "gone"), info); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a file removed before its open: %v", err)
	}
	other := filepath.Join(dir, "b")
	writeFile(t, other, "b")
	if _, err := (&walker{}).file(other, info); err == nil || !strings.Contains(err.Error(), "changed while it was read") {
		t.Fatalf("another file at the same path: %v", err)
	}
	// A regular file whose first read fails.
	const unreadable = "/proc/self/mem"
	mem, err := os.Stat(unreadable)
	if err != nil {
		t.Skip("no " + unreadable)
	}
	if sum, err := (&walker{}).file(unreadable, mem); !errors.Is(err, syscall.EIO) || sum != "" {
		t.Fatalf("a failed read: %q %v", sum, err)
	}
}

func TestDirectoryRefusesWhatChangedOrCannotBeListed(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	if err := (&walker{}).directory(filepath.Join(first, "gone"), "", mustStat(t, first)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a folder removed before its open: %v", err)
	}
	if err := (&walker{}).directory(second, "", mustStat(t, first)); err == nil || !strings.Contains(err.Error(), "changed while it was read") {
		t.Fatalf("another folder at the same path: %v", err)
	}
	path := filepath.Join(first, "f")
	info := writeFile(t, path, "")
	if err := (&walker{}).directory(path, "", info); !errors.Is(err, syscall.ENOTDIR) {
		t.Fatalf("a file listed as a folder: %v", err)
	}
}

func TestFolderBoundsAreInclusive(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, strings.Repeat("d/", maxDepth)), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := folder(root); !ok {
		t.Fatal("a folder at the depth bound was refused")
	}
	one := t.TempDir()
	writeFile(t, filepath.Join(one, "f"), "")
	last := &walker{entries: make([]entry, maxEntries-1)}
	if err := last.directory(one, "", mustStat(t, one)); err != nil || len(last.entries) != maxEntries {
		t.Fatalf("the last entry allowed was refused: %v", err)
	}
	full := &walker{entries: make([]entry, maxEntries)}
	if err := full.directory(one, "", mustStat(t, one)); err == nil {
		t.Fatal("an entry past the bound was covered")
	}
}

func TestModeKeepsSetgidAndSticky(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	writeFile(t, file, "")
	dir := t.TempDir()
	for _, tc := range []struct {
		path string
		set  os.FileMode
		want string
	}{{file, os.ModeSetgid | 0o755, "2755"}, {dir, os.ModeSticky | 0o755, "1755"}} {
		if err := os.Chmod(tc.path, tc.set); err != nil {
			t.Fatal(err)
		}
		if got := mode(mustStat(t, tc.path)); got != tc.want {
			t.Fatalf("mode %s, want %s", got, tc.want)
		}
	}
}

func TestFolderDigestIsTheDigestTheApprovalHolds(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "install.sh"), "one")
	resolved, digest, ok := FolderDigest(dir)
	wantResolved, wantDigest, wantOK := folder(dir)
	if !ok || !wantOK || resolved != wantResolved || digest != wantDigest || !strings.HasPrefix(digest, "sha256:") {
		t.Fatalf("%q %q %v, want %q %q %v", resolved, digest, ok, wantResolved, wantDigest, wantOK)
	}
	writeFile(t, filepath.Join(dir, "install.sh"), "two")
	if _, changed, _ := FolderDigest(dir); changed == digest {
		t.Error("a changed file kept its digest")
	}
	if _, _, ok := FolderDigest(filepath.Join(dir, "absent")); ok {
		t.Error("an absent folder digested")
	}
}

// Names and link targets are bytes, and two that differ only in bytes that are not UTF-8 must not
// share a digest: the approval would cover an install the person never saw.
func TestFolderDigestTellsApartNamesAndTargetsThatDifferOnlyInInvalidBytes(t *testing.T) {
	digest := func(t *testing.T, set func(dir string)) string {
		t.Helper()
		dir := t.TempDir()
		set(dir)
		_, sum, ok := folder(dir)
		if !ok {
			t.Fatal("the folder was refused")
		}
		return sum
	}
	link := func(target string) func(string) {
		return func(dir string) {
			if err := os.Symlink(target, filepath.Join(dir, "l")); err != nil {
				t.Fatal(err)
			}
		}
	}
	name := func(file string) func(string) {
		return func(dir string) { writeFile(t, filepath.Join(dir, file), "x") }
	}
	for _, row := range []struct {
		what string
		a, b func(string)
	}{
		{"link targets", link("install\xff.sh"), link("install\xfe.sh")},
		{"a link target and the replacement character", link("install\xff.sh"), link("install�.sh")},
		{"file names", name("a\xff"), name("a\xfe")},
	} {
		if one, other := digest(t, row.a), digest(t, row.b); one == other {
			t.Errorf("%s that differ only in invalid bytes share the digest %s", row.what, one)
		}
	}
}
