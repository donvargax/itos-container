//go:build linux && (amd64 || arm64)

package disk

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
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
	arch, numbers := uint32(unix.AUDIT_ARCH_X86_64), []uint32{unix.SYS_CHMOD, unix.SYS_FCHMOD, unix.SYS_FCHMODAT}
	if runtime.GOARCH == "arm64" {
		arch, numbers = unix.AUDIT_ARCH_AARCH64, []uint32{unix.SYS_FCHMOD, unix.SYS_FCHMODAT}
	}
	numbers = append(numbers, 452) // fchmodat2, the same number on both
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
