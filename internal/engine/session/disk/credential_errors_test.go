package disk

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func credentialFaultOperations(s Credentials, operation string, at int) credentialOperations {
	calls := s.operations()
	count := 0
	fault := func(name string) bool {
		if name != operation {
			return false
		}
		count++
		return count == at
	}
	err := errors.New("synthetic credential filesystem failure")
	openRoot, openFile, stat, names := calls.openRoot, calls.openFile, calls.stat, calls.names
	calls.openRoot = func(path string) (*os.Root, error) {
		if fault("root") {
			return nil, err
		}
		return openRoot(path)
	}
	calls.openFile = func(root *os.Root, name string, flags int, mode fs.FileMode) (*os.File, error) {
		if fault("file") {
			return nil, err
		}
		return openFile(root, name, flags, mode)
	}
	calls.stat = func(file *os.File) (fs.FileInfo, error) {
		if fault("stat") {
			return nil, err
		}
		return stat(file)
	}
	calls.names = func(file *os.File, limit int) ([]string, error) {
		if fault("names") {
			return nil, err
		}
		return names(file, limit)
	}
	return calls
}

func TestCredentialStagingFilesystemErrors(t *testing.T) {
	for _, test := range []struct {
		name, operation string
		at              int
		want            port.Outcome
	}{
		{"base open", "root", 1, port.CredentialUnavailable},
		{"directory open", "file", 1, port.CredentialRefused},
		{"directory stat", "stat", 1, port.CredentialRefused},
		{"descriptor root", "root", 2, port.CredentialUnavailable},
		{"file create", "file", 2, port.CredentialRefused},
		{"file stat", "stat", 2, port.CredentialRefused},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
			s := fixture.Stager.(Credentials)
			calls := credentialFaultOperations(s, test.operation, test.at)
			s.ops = &calls
			r := fixture.Intent()
			failure := s.Stage(t.Context(), r, fixture.Sources, func(next port.CredentialStaging) port.Outcome { r.Credentials = next; return "" })
			if failure != test.want {
				t.Fatal("failed filesystem operation did not refuse staging", failure)
			}
			for range 2 {
				if failure := fixture.Stager.Remove(t.Context(), r); failure != "" {
					t.Fatal("partial staging lost cleanup authority", failure)
				}
			}
			if presence, failure := fixture.Stager.Observe(t.Context(), r); presence != "absent" || failure != "" {
				t.Fatal("recovery did not confirm staging absence", presence, failure)
			}
		})
	}
}

func TestCredentialObservationFilesystemErrors(t *testing.T) {
	for _, test := range []struct {
		name, operation string
		at              int
		want            port.Outcome
	}{
		{"base open", "root", 1, port.CredentialUnavailable},
		{"directory stat", "stat", 1, port.CredentialRefused},
		{"descriptor root", "root", 2, port.CredentialRefused},
		{"directory read", "names", 1, port.CredentialRefused},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
			r, failure := stageCredentialFixture(t, fixture)
			if failure != "" {
				t.Fatal("observation positive control failed", failure)
			}
			s := fixture.Stager.(Credentials)
			calls := credentialFaultOperations(s, test.operation, test.at)
			s.ops = &calls
			if presence, failure := s.Observe(t.Context(), r); presence != "unknown" || failure != test.want {
				t.Fatal("failed observation invented staging presence or absence", presence, failure)
			}
			if !fixture.Present(r.Credentials.Directory) {
				t.Fatal("read-only observation removed staging")
			}
			if failure := fixture.Stager.Remove(t.Context(), r); failure != "" {
				t.Fatal("fresh observation could not recover staging", failure)
			}
		})
	}
}

func TestCredentialObservationRejectsMetadataWithError(t *testing.T) {
	fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
	r, failure := stageCredentialFixture(t, fixture)
	if failure != "" {
		t.Fatal("observation positive control failed", failure)
	}
	s := fixture.Stager.(Credentials)
	calls := s.operations()
	stat := calls.stat
	calls.stat = func(file *os.File) (fs.FileInfo, error) {
		info, err := stat(file)
		if err != nil {
			t.Fatal(err)
		}
		return info, errors.New("synthetic incomplete metadata observation")
	}
	s.ops = &calls
	if presence, failure := s.Observe(t.Context(), r); presence != "unknown" || failure != port.CredentialRefused {
		t.Fatal("metadata accompanied by an error authorized observation", presence, failure)
	}
	if failure := s.Remove(t.Context(), r); failure != port.CredentialRefused || !fixture.Present(r.Credentials.Directory) {
		t.Fatal("metadata accompanied by an error authorized removal", failure)
	}
	if failure := fixture.Stager.Remove(t.Context(), r); failure != "" {
		t.Fatal("fresh metadata did not restore owned cleanup", failure)
	}
}

type credentialSourceSelection struct {
	port.CredentialSources
	entries []port.CheckedCredential
	before  func()
}

func (s credentialSourceSelection) Checked() []port.CheckedCredential {
	if s.before != nil {
		s.before()
	}
	return s.entries
}

func TestCredentialStagingRejectsInvalidCapabilities(t *testing.T) {
	for _, fault := range []string{"invalid intent", "nil sources", "wrong kinds", "missing entry", "unknown kind", "wrong path", "duplicate kind", "invalid descriptor", "missing descriptor"} {
		t.Run(fault, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n"), "github-token": []byte("another\n")})
			r := fixture.Intent()
			selected := credentialSourceSelection{CredentialSources: fixture.Sources, entries: fixture.Sources.Checked()}
			var sources port.CredentialSources = selected
			switch fault {
			case "invalid intent":
				r.Credentials.Stage = "owned"
			case "nil sources":
				sources = nil
			case "wrong kinds":
				r.Credentials.Kinds.GitHub = false
			case "missing entry":
				selected.entries = selected.entries[:1]
			case "unknown kind":
				selected.entries[0].Kind = "unknown"
			case "wrong path":
				selected.entries[0].ReadPath = "/original/token"
			case "duplicate kind":
				selected.entries[1].Kind = selected.entries[0].Kind
			case "invalid descriptor":
				selected.entries[0].ReadPath = "/proc/self/fd/00"
			case "missing descriptor":
				selected.entries[0].ReadPath = "/proc/self/fd/999999999"
			}
			if sources != nil {
				sources = selected
			}
			if failure := fixture.Stager.Stage(t.Context(), r, sources, func(port.CredentialStaging) port.Outcome { return "" }); failure != port.CredentialRefused {
				t.Fatal("invalid credential capability reached a successful copy", failure)
			}
		})
	}
}

func TestCredentialStagingRejectsDescriptorBeforeEffects(t *testing.T) {
	control := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
	r, failure := stageCredentialFixture(t, control)
	if failure != "" {
		t.Fatal("checked descriptor positive control failed", failure)
	}
	if failure := control.Stager.Remove(t.Context(), r); failure != "" {
		t.Fatal("positive control cleanup failed", failure)
	}
	for _, number := range []string{"0", "00", "01", "+1", "-1", "x", "18446744073709551616"} {
		t.Run(number, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
			selected := credentialSourceSelection{CredentialSources: fixture.Sources, entries: fixture.Sources.Checked()}
			selected.entries[0].ReadPath = "/proc/self/fd/" + number
			s := fixture.Stager.(Credentials)
			s.before = func(string) { t.Fatal("invalid descriptor reached staging effects") }
			failure := s.Stage(t.Context(), fixture.Intent(), selected, func(port.CredentialStaging) port.Outcome {
				t.Fatal("invalid descriptor published staging ownership")
				return ""
			})
			if failure != port.CredentialRefused {
				t.Fatal("invalid descriptor was not refused", failure)
			}
		})
	}
}

func TestCredentialStagingRejectsBareDescriptorBeforeEffects(t *testing.T) {
	fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
	selected := credentialSourceSelection{CredentialSources: fixture.Sources, entries: fixture.Sources.Checked()}
	// A canonical descriptor number alone parses, but is a relative pathname,
	// not the retained /proc/self/fd capability the adapter is allowed to read.
	selected.entries[0].ReadPath = filepath.Base(selected.entries[0].ReadPath)
	s := fixture.Stager.(Credentials)
	s.before = func(string) { t.Fatal("relative source caused staging effects") }
	failure := s.Stage(t.Context(), fixture.Intent(), selected, func(port.CredentialStaging) port.Outcome {
		t.Fatal("relative source published staging authority")
		return ""
	})
	if failure != port.CredentialRefused {
		t.Fatal("bare descriptor pathname was not refused", failure)
	}
}

// Staging reads the observed descriptor's bytes once. It compares nothing with
// the observation, so a later mode or link change does not refuse; only the
// byte limits readiness states for a source apply.
func TestCredentialCopyReadsTheObservedDescriptorOnce(t *testing.T) {
	for _, fault := range []string{"healthy", "group-readable", "unlinked", "empty", "oversized"} {
		t.Run(fault, func(t *testing.T) {
			data := []byte("synthetic\n")
			switch fault {
			case "empty":
				data = nil
			case "oversized":
				data = bytes.Repeat([]byte("s"), 65537)
			}
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": data})
			s := fixture.Stager.(Credentials)
			selected := credentialSourceSelection{CredentialSources: fixture.Sources, entries: fixture.Sources.Checked()}
			switch fault {
			case "group-readable":
				if err := os.Chmod(selected.entries[0].ReadPath, 0640); err != nil {
					t.Fatal(err)
				}
			case "unlinked":
				path, err := os.Readlink(selected.entries[0].ReadPath)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
			reads := 0
			s.read = func(file *os.File, buffer []byte) (int, error) {
				reads++
				return file.Read(buffer)
			}
			r := fixture.Intent()
			failure := s.Stage(t.Context(), r, selected, func(next port.CredentialStaging) port.Outcome { r.Credentials = next; return "" })
			if fault == "empty" || fault == "oversized" {
				if failure != port.CredentialRefused || reads == 0 {
					t.Fatal("source outside the byte limits was not refused after reading it", failure, reads)
				}
			} else if failure != "" || reads == 0 {
				t.Fatal("changed source was not read once through its descriptor", failure, reads)
			}
			if failure := fixture.Stager.Remove(t.Context(), r); failure != "" {
				t.Fatal("source staging lost partial staging cleanup", failure)
			}
		})
	}
}

func TestCredentialStagingCancellationBoundaries(t *testing.T) {
	for _, boundary := range []string{"checked", "mkdir", "root", "read", "file", "copy", "write"} {
		t.Run(boundary, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
			s := fixture.Stager.(Credentials)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			selected := credentialSourceSelection{CredentialSources: fixture.Sources, entries: fixture.Sources.Checked()}
			if boundary == "checked" {
				selected.before = cancel
			}
			s.before = func(event string) {
				if event == boundary {
					cancel()
				}
			}
			calls := s.operations()
			openRoot := calls.openRoot
			calls.openRoot = func(path string) (*os.Root, error) {
				if boundary == "root" && path != s.root {
					cancel()
				}
				return openRoot(path)
			}
			s.ops = &calls
			s.write = func(file *os.File, data []byte) (int, error) {
				n, err := file.Write(data)
				if boundary == "write" {
					cancel()
				}
				return n, err
			}
			r := fixture.Intent()
			if failure := s.Stage(ctx, r, selected, func(next port.CredentialStaging) port.Outcome { r.Credentials = next; return "" }); failure == "" {
				t.Fatal("cancelled staging reported a successful copy")
			}
			if fixture.Present(r.Credentials.Directory) {
				t.Fatal("cancelled staging left a copy after its syscall returned")
			}
		})
	}
}

// The copy stats the source neither before nor after its read, so a change
// made while it reads (here a mode change) does not refuse; cancellation does.
func TestCredentialCopyChecksNothingAfterTheRead(t *testing.T) {
	for _, fault := range []string{"healthy", "changed mode", "cancelled"} {
		t.Run(fault, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
			s := fixture.Stager.(Credentials)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			read := false
			s.read = func(file *os.File, buffer []byte) (int, error) {
				read = true
				n, err := file.Read(buffer)
				if fault == "changed mode" {
					if err := file.Chmod(0640); err != nil {
						t.Fatal(err)
					}
				}
				if fault == "cancelled" {
					cancel()
				}
				return n, err
			}
			calls := s.operations()
			stat := calls.stat
			sourceStats := 0
			calls.stat = func(file *os.File) (fs.FileInfo, error) {
				if file.Name() == fixture.Sources.Checked()[0].ReadPath {
					sourceStats++
				}
				return stat(file)
			}
			s.ops = &calls
			created := false
			s.before = func(event string) {
				if event == "file" {
					created = true
					if fault == "cancelled" {
						t.Fatal("a cancelled read reached token file creation")
					}
				}
			}
			r := fixture.Intent()
			failure := s.Stage(ctx, r, fixture.Sources, func(next port.CredentialStaging) port.Outcome { r.Credentials = next; return "" })
			if !read || sourceStats != 0 {
				t.Fatal("fixture did not read the source once without a stat of it", read, sourceStats)
			}
			if fault == "cancelled" {
				if failure != port.CredentialRefused {
					t.Fatal("cancellation did not retain its refusal", failure)
				}
			} else if failure != "" || !created {
				t.Fatal("unchanged or changed source was refused", failure)
			}
			if failure := fixture.Stager.Remove(t.Context(), r); failure != "" {
				t.Fatal("source staging lost cleanup authority", failure)
			}
		})
	}
}

func TestCredentialCleanupLateFilesystemChanges(t *testing.T) {
	for _, change := range []string{"cancelled", "missing directory", "new entry"} {
		t.Run(change, func(t *testing.T) {
			fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
			r, failure := stageCredentialFixture(t, fixture)
			if failure != "" {
				t.Fatal(failure)
			}
			s := fixture.Stager.(Credentials)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			s.before = func(string) {
				if change == "cancelled" {
					cancel()
				}
			}
			path := filepath.Join(s.root, filepath.Base(r.Credentials.Directory))
			s.unlink = func(root *os.Root, name string) error {
				if err := root.Remove(name); err != nil {
					return err
				}
				if change == "missing directory" {
					return os.Remove(path)
				}
				return os.WriteFile(filepath.Join(path, "unexpected"), nil, 0400)
			}
			if failure := s.Remove(ctx, r); failure == "" {
				t.Fatal("cleanup ignored a late cancellation or filesystem change")
			}
		})
	}
}

func TestCredentialMetadataUnavailable(t *testing.T) {
	if _, ok := credentialNode(nil); ok {
		t.Fatal("missing metadata supplied an identity")
	}
	info, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []any{nil, "unsupported", struct{ Dev uint64 }{1}, struct{ Dev int64 }{1}} {
		if _, ok := credentialNode(credentialStatInfo{info, raw}); ok {
			t.Fatal("unavailable native metadata supplied an identity")
		}
	}
}

func TestCredentialObservationRefusesInvalidAuthority(t *testing.T) {
	fixture := diskCredentialFixture(t, map[string][]byte{"claude-token": []byte("synthetic\n")})
	if presence, failure := fixture.Stager.Observe(t.Context(), port.Record{}); presence != "unknown" || failure != port.CredentialRefused {
		t.Fatal("observation accepted missing staging authority")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if presence, failure := fixture.Stager.Observe(ctx, fixture.Intent()); presence != "unknown" || failure != port.CredentialUnavailable {
		t.Fatal("cancelled observation invented staging presence or absence")
	}
}
