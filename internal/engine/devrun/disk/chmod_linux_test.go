//go:build linux && (amd64 || arm64)

package disk

import (
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

const noChmod = "DISK_TEST_NO_CHMOD"

// TestCopyTreeRefusesAChmodTheSystemRefuses runs copyTree in a copy of the test binary under a
// seccomp filter that makes the chmod to the source file's mode fail with EPERM, as a filesystem
// that keeps no permission bits does: the folder is made, the file is written, and setting its mode
// is refused.
func TestCopyTreeRefusesAChmodTheSystemRefuses(t *testing.T) {
	if os.Getenv(noChmod) == "" {
		args := []string{"-test.run=^TestCopyTreeRefusesAChmodTheSystemRefuses$", "-test.count=1"}
		if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
			args = append(args, "-test.gocoverdir="+f.Value.String())
		}
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), noChmod+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	// A filter binds the thread that installs it, so the test stays on that thread.
	runtime.LockOSThread()
	if err := refuseChmodTo(0o400); err != nil {
		t.Skipf("no seccomp filter here: %v", err)
	}
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "f"), []byte("x"), 0o400); err != nil {
		t.Fatal(err)
	}
	err := copyTree(source, filepath.Join(t.TempDir(), "to"), 0)
	if err == nil || !strings.Contains(err.Error(), "not permitted") {
		t.Fatalf("err = %v, want the refused chmod", err)
	}
}

// refuseChmodTo installs a filter for this process: fchmodat, which os.Chmod makes, returns EPERM
// for that mode.
func refuseChmodTo(mode uint32) error {
	arch := uint32(unix.AUDIT_ARCH_X86_64)
	if runtime.GOARCH == "arm64" {
		arch = unix.AUDIT_ARCH_AARCH64
	}
	const (
		load = unix.BPF_LD | unix.BPF_W | unix.BPF_ABS
		jump = unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K
		ret  = unix.BPF_RET | unix.BPF_K
	)
	// The architecture, the call number and the low word of the third argument, the mode.
	return installFilter([]unix.SockFilter{
		{Code: load, K: 4},
		{Code: jump, K: arch, Jf: 5},
		{Code: load, K: 0},
		{Code: jump, K: unix.SYS_FCHMODAT, Jf: 3},
		{Code: load, K: 32},
		{Code: jump, K: mode, Jf: 1},
		{Code: ret, K: unix.SECCOMP_RET_ERRNO | uint32(unix.EPERM)},
		{Code: ret, K: unix.SECCOMP_RET_ALLOW},
	})
}

// refuse installs a filter for this process: each call the function names for the architecture
// returns EPERM.
func refuse(calls func(amd64 bool) []uint32) error {
	arch, numbers := uint32(unix.AUDIT_ARCH_X86_64), calls(true)
	if runtime.GOARCH == "arm64" {
		arch, numbers = unix.AUDIT_ARCH_AARCH64, calls(false)
	}
	const (
		load  = unix.BPF_LD | unix.BPF_W | unix.BPF_ABS
		jump  = unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K
		ret   = unix.BPF_RET | unix.BPF_K
		allow = unix.SECCOMP_RET_ALLOW
		deny  = unix.SECCOMP_RET_ERRNO | uint32(unix.EPERM)
	)
	// The architecture is checked first, then the call number against each refused one.
	filter := []unix.SockFilter{
		{Code: load, K: 4},
		{Code: jump, K: arch, Jt: 1},
		{Code: ret, K: allow},
		{Code: load, K: 0},
	}
	for i, n := range numbers {
		filter = append(filter, unix.SockFilter{Code: jump, K: n, Jt: uint8(len(numbers) - i), Jf: 0})
	}
	filter = append(filter, unix.SockFilter{Code: ret, K: allow}, unix.SockFilter{Code: ret, K: deny})
	return installFilter(filter)
}

// installFilter installs a seccomp filter for this process.
func installFilter(filter []unix.SockFilter) error {
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	program := unix.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}
	_, _, errno := unix.Syscall(unix.SYS_SECCOMP, unix.SECCOMP_SET_MODE_FILTER, 0, uintptr(unsafe.Pointer(&program)))
	if errno != 0 {
		return errno
	}
	return nil
}

const noLink = "DISK_TEST_NO_LINK"

// underFilter runs the named test again in a copy of the test binary and reports whether this is
// that copy. In the copy it runs prepare, then installs a filter that refuses the calls the function
// names, so what prepare makes is made with the calls still allowed.
func underFilter(t *testing.T, name string, calls func(amd64 bool) []uint32, prepare func()) bool {
	t.Helper()
	if os.Getenv(noLink) == "" {
		args := []string{"-test.run=^" + name + "$", "-test.count=1"}
		if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
			args = append(args, "-test.gocoverdir="+f.Value.String())
		}
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), noLink+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return false
	}
	// A filter binds the thread that installs it, so the test stays on that thread.
	runtime.LockOSThread()
	prepare()
	if err := refuse(calls); err != nil {
		t.Skipf("no seccomp filter here: %v", err)
	}
	return true
}

// linkSource is a folder holding one link, made before a filter is installed.
func linkSource(t *testing.T, source *string) func() {
	return func() {
		*source = t.TempDir()
		if err := os.Symlink("target", filepath.Join(*source, "link")); err != nil {
			t.Fatal(err)
		}
	}
}

// A link whose text cannot be read is the checkout's folder not being what was approved.
func TestCopyTreeCallsALinkItCannotReadAChange(t *testing.T) {
	var source string
	if !underFilter(t, "TestCopyTreeCallsALinkItCannotReadAChange", func(amd64 bool) []uint32 {
		if amd64 {
			return []uint32{unix.SYS_READLINK, unix.SYS_READLINKAT}
		}
		return []uint32{unix.SYS_READLINKAT}
	}, linkSource(t, &source)) {
		return
	}
	if err := copyTree(source, filepath.Join(t.TempDir(), "to"), 0); !errors.Is(err, port.ErrChanged) {
		t.Fatalf("err = %v", err)
	}
}

// A link that cannot be made in the copy is a failure to write it, not a change.
func TestCopyTreeCallsALinkItCannotMakeAnErrorNotAChange(t *testing.T) {
	var source string
	if !underFilter(t, "TestCopyTreeCallsALinkItCannotMakeAnErrorNotAChange", func(amd64 bool) []uint32 {
		if amd64 {
			return []uint32{unix.SYS_SYMLINK, unix.SYS_SYMLINKAT}
		}
		return []uint32{unix.SYS_SYMLINKAT}
	}, linkSource(t, &source)) {
		return
	}
	if err := copyTree(source, filepath.Join(t.TempDir(), "to"), 0); err == nil || errors.Is(err, port.ErrChanged) {
		t.Fatalf("err = %v", err)
	}
}

// A run directory whose mode, or whose environment file's mode, the system refuses to set is
// removed again. os.Chmod makes fchmodat; the file's own Chmod makes fchmod.
func TestCreateRemovesTheDirectoryWhenItsModeCannotBeSet(t *testing.T) {
	createUnderRefusal(t, "TestCreateRemovesTheDirectoryWhenItsModeCannotBeSet", unix.SYS_FCHMODAT)
}

func TestCreateRemovesWhatItMadeWhenTheEnvironmentFileCannotBeMade(t *testing.T) {
	createUnderRefusal(t, "TestCreateRemovesWhatItMadeWhenTheEnvironmentFileCannotBeMade", unix.SYS_FCHMOD)
}

func createUnderRefusal(t *testing.T, name string, call uint32) {
	t.Helper()
	var state string
	if !underFilter(t, name, func(bool) []uint32 { return []uint32{call} }, func() {
		state = t.TempDir()
		if err := os.Mkdir(filepath.Join(state, "runs"), 0o700); err != nil {
			t.Fatal(err)
		}
	}) {
		return
	}
	if _, err := (Files{Root: state}).Create("token"); err == nil || !strings.Contains(err.Error(), "not permitted") {
		t.Fatalf("err = %v, want the refused chmod", err)
	}
	if _, err := os.Lstat(filepath.Join(state, "runs", "token")); !os.IsNotExist(err) {
		t.Errorf("Create left its directory behind: %v", err)
	}
}

// A new folder whose mode or name the system refuses leaves nothing behind.
func TestAFolderThatCannotBePublishedLeavesNothing(t *testing.T) {
	refused := map[string][]uint32{
		"mode": {unix.SYS_FCHMODAT},
		"name": {unix.SYS_RENAMEAT2, unix.SYS_RENAMEAT},
	}
	for kind, numbers := range refused {
		t.Run(kind, func(t *testing.T) {
			var state string
			if !underFilter(t, "TestAFolderThatCannotBePublishedLeavesNothing/"+kind, func(bool) []uint32 { return numbers }, func() { state = t.TempDir() }) {
				return
			}
			if err := mkdirPrivate(filepath.Join(state, "runs")); err == nil || !strings.Contains(err.Error(), "not permitted") {
				t.Fatalf("err = %v, want the refused call", err)
			}
			if entries, err := os.ReadDir(state); err != nil || len(entries) != 0 {
				t.Errorf("left %v behind, %v", entries, err)
			}
		})
	}
}

// Where the file system has no rename that refuses to replace, the folder is published all the same.
func TestAFolderIsPublishedWithoutTheExclusiveRename(t *testing.T) {
	var state string
	if !underFilter(t, "TestAFolderIsPublishedWithoutTheExclusiveRename", func(bool) []uint32 { return []uint32{unix.SYS_RENAMEAT2} }, func() { state = t.TempDir() }) {
		return
	}
	runs := filepath.Join(state, "runs")
	if err := mkdirPrivate(runs); err != nil {
		t.Fatal(err)
	}
	modes(t, map[string]os.FileMode{runs: 0o700})
}
