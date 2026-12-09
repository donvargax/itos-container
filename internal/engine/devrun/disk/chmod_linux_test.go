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
// seccomp filter that makes every chmod call fail with EPERM, as a filesystem that keeps no
// permission bits does: the file is written, and setting its mode is refused.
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
	if err := refuseChmod(); err != nil {
		t.Skipf("no seccomp filter here: %v", err)
	}
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := copyTree(source, filepath.Join(t.TempDir(), "to"), 0)
	if err == nil || !strings.Contains(err.Error(), "not permitted") {
		t.Fatalf("err = %v, want the refused chmod", err)
	}
}

// refuseChmod installs a filter for this process: chmod, fchmod, fchmodat and fchmodat2 return EPERM.
func refuseChmod() error {
	return refuse(func(amd64 bool) []uint32 {
		numbers := []uint32{unix.SYS_FCHMOD, unix.SYS_FCHMODAT, 452} // 452 is fchmodat2, the same on both
		if amd64 {
			numbers = append(numbers, unix.SYS_CHMOD)
		}
		return numbers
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
