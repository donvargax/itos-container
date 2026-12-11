//go:build linux && (amd64 || arm64)

package devcontainer

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

const noReadlink = "DEVCONTAINER_TEST_NO_READLINK"

// TestFolderRefusesALinkItCannotRead runs the walk in a copy of the test binary under a seccomp
// filter that makes every readlink call fail with EPERM: the link is seen, and its text cannot be.
func TestFolderRefusesALinkItCannotRead(t *testing.T) {
	if os.Getenv(noReadlink) == "" {
		args := []string{"-test.run=^TestFolderRefusesALinkItCannotRead$", "-test.count=1"}
		if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
			args = append(args, "-test.gocoverdir="+f.Value.String())
		}
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), noReadlink+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	// A filter binds the thread that installs it, so the test stays on that thread.
	runtime.LockOSThread()
	if err := refuseReadlink(); err != nil {
		t.Skipf("no seccomp filter here: %v", err)
	}
	feature := t.TempDir()
	if err := os.Symlink("target", filepath.Join(feature, "link")); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := folder(feature); ok {
		t.Fatal("a link whose text cannot be read was covered")
	}
}

// refuseReadlink installs a filter for this process: readlink and readlinkat return EPERM.
func refuseReadlink() error {
	arch, numbers := uint32(unix.AUDIT_ARCH_X86_64), []uint32{unix.SYS_READLINK, unix.SYS_READLINKAT}
	if runtime.GOARCH == "arm64" {
		arch, numbers = unix.AUDIT_ARCH_AARCH64, []uint32{unix.SYS_READLINKAT}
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
