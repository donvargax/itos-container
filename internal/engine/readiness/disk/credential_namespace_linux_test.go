package disk

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

const (
	namespaceDirEnv         = "ITOS_CONTAINER_CREDENTIAL_NAMESPACE"
	namespaceParentEnv      = "ITOS_CONTAINER_CREDENTIAL_NAMESPACE_PARENT"
	namespaceUnavailable    = "credential-namespace-unavailable:"
	namespaceOutputTailSize = 64 << 10
)

type namespaceOutcome int

const (
	namespaceFailed namespaceOutcome = iota
	namespacePassed
	namespaceRefused
)

// judgeNamespaceChild decides the parent's verdict from the child's exit
// status and combined output alone.
func judgeNamespaceChild(name string, exit int, output string) (namespaceOutcome, string) {
	tail := output
	if len(tail) > namespaceOutputTailSize {
		tail = tail[len(tail)-namespaceOutputTailSize:]
	}
	fail := func(reason string) (namespaceOutcome, string) {
		return namespaceFailed, fmt.Sprintf("%s (exit %d); child output:\n%s", reason, exit, tail)
	}
	if exit != 0 {
		return fail("child failed")
	}
	if strings.Contains(output, "testing: warning: no tests to run") {
		return fail("child selector matched no tests")
	}
	var passed, skipped bool
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimLeft(line, " ")
		passed = passed || strings.HasPrefix(line, "--- PASS: "+name+" (")
		skipped = skipped || strings.HasPrefix(line, "--- SKIP: "+name+" (")
	}
	switch {
	case passed:
		return namespacePassed, ""
	case skipped && strings.Contains(output, namespaceUnavailable):
		return namespaceRefused, namespaceReason(output)
	}
	return fail("child neither passed nor reported the namespace unavailable")
}

// namespaceDiagnostics names, on one line, the host facts that decide whether an
// unprivileged process keeps its capabilities in a new user namespace, so a
// refusal on a hosted runner reports why for the person to review.
func namespaceDiagnostics() string {
	read := func(file string) string {
		data, err := os.ReadFile(file)
		if err != nil {
			return "unreadable"
		}
		return strings.TrimSpace(string(data))
	}
	capEff := "unknown"
	for _, line := range strings.Split(read("/proc/self/status"), "\n") {
		if value, ok := strings.CutPrefix(line, "CapEff:"); ok {
			capEff = strings.TrimSpace(value)
		}
	}
	return fmt.Sprintf("uid=%d CapEff=%s apparmor_restrict_unprivileged_userns=%s unprivileged_userns_clone=%s max_user_namespaces=%s apparmor=%q",
		os.Getuid(), capEff,
		read("/proc/sys/kernel/apparmor_restrict_unprivileged_userns"),
		read("/proc/sys/kernel/unprivileged_userns_clone"),
		read("/proc/sys/user/max_user_namespaces"),
		read("/proc/self/attr/current"))
}

func namespaceReason(output string) string {
	_, after, _ := strings.Cut(output, namespaceUnavailable)
	line, _, _ := strings.Cut(after, "\n")
	return namespaceUnavailable + strings.TrimRight(line, "\r")
}

type namespaceReporter interface {
	Helper()
	Skipf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// namespaceRefusal skips locally and fails when the CI value is non-empty, so a
// hosted runner that refuses the namespace is a failure, never a silent skip.
func namespaceRefusal(r namespaceReporter, ci, reason string) {
	r.Helper()
	if ci == "" {
		r.Skipf("%s", reason)
		return
	}
	r.Fatalf("%s", reason)
}

func namespaceLinks(t testing.TB) string {
	t.Helper()
	var links []string
	for _, name := range []string{"user", "mnt"} {
		link, err := os.Readlink("/proc/self/ns/" + name)
		if err != nil {
			t.Fatal(err)
		}
		links = append(links, link)
	}
	return strings.Join(links, " ")
}

// credentialNamespace re-runs this test binary in a private user and mount
// namespace and calls body there with a private directory. The calling test's
// name must hold no regular-expression metacharacter.
func credentialNamespace(t *testing.T, body func(t *testing.T, dir string)) {
	t.Helper()
	if dir := os.Getenv(namespaceDirEnv); dir != "" {
		if err := unix.Mount("", "/", "", unix.MS_REC|unix.MS_PRIVATE, ""); err != nil {
			t.Skipf("%s mount / private: %v (%s)", namespaceUnavailable, err, namespaceDiagnostics())
		}
		body(t, dir)
		return
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	uid, gid := os.Getuid(), os.Getgid()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v=true")
	cmd.Env = append(os.Environ(), namespaceDirEnv+"="+dir, namespaceParentEnv+"="+namespaceLinks(t), "TMPDIR="+tmp)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:  syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS,
		UidMappings: []syscall.SysProcIDMap{{ContainerID: uid, HostID: uid, Size: 1}},
		GidMappings: []syscall.SysProcIDMap{{ContainerID: gid, HostID: gid, Size: 1}},
		AmbientCaps: []uintptr{unix.CAP_SYS_ADMIN},
	}
	if err := cmd.Start(); err != nil {
		namespaceRefusal(t, os.Getenv("CI"), fmt.Sprintf("%s start child: %v", namespaceUnavailable, err))
		return
	}
	exit := 0
	if err := cmd.Wait(); err != nil {
		exit = -1
		var exited *exec.ExitError
		if errors.As(err, &exited) {
			exit = exited.ExitCode()
		}
	}
	outcome, message := judgeNamespaceChild(t.Name(), exit, output.String())
	switch outcome {
	case namespaceRefused:
		namespaceRefusal(t, os.Getenv("CI"), message)
	case namespaceFailed:
		t.Fatal(message)
	}
	if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
		t.Fatalf("child left %d entries in its TMPDIR: %v", len(entries), err)
	}
}

// credentialBind makes a bind mount in the child, treating a refusal as the
// namespace being unavailable.
func credentialBind(t *testing.T, src, dst string) {
	t.Helper()
	if err := unix.Mount(src, dst, "", unix.MS_BIND, ""); err != nil {
		t.Skipf("%s bind %s onto %s: %v (%s)", namespaceUnavailable, src, dst, err, namespaceDiagnostics())
	}
}

type recordingReporter struct{ skips, fatals []string }

func (*recordingReporter) Helper() {}
func (r *recordingReporter) Skipf(format string, args ...any) {
	r.skips = append(r.skips, fmt.Sprintf(format, args...))
}
func (r *recordingReporter) Fatalf(format string, args ...any) {
	r.fatals = append(r.fatals, fmt.Sprintf(format, args...))
}

func TestCredentialNamespaceHarness(t *testing.T) {
	t.Run("verdict", func(t *testing.T) {
		const name = "TestX"
		long := "HEAD" + strings.Repeat("a", namespaceOutputTailSize) + "TAIL"
		for _, tc := range []struct {
			label   string
			exit    int
			output  string
			want    namespaceOutcome
			message func(string) bool
		}{
			{"pass", 0, "=== RUN   TestX\n--- PASS: TestX (0.00s)\nPASS\n", namespacePassed, nil},
			{"unavailable skip", 0, "--- SKIP: TestX (0.00s)\n    f.go:1: " + namespaceUnavailable + " bind: EPERM\n", namespaceRefused, func(m string) bool { return m == namespaceUnavailable+" bind: EPERM" }},
			{"skip without prefix", 0, "--- SKIP: TestX (0.00s)\n    f.go:1: other\n", namespaceFailed, nil},
			{"no tests to run", 0, "testing: warning: no tests to run\nPASS\n", namespaceFailed, nil},
			{"non-zero exit with pass line", 1, "--- PASS: TestX (0.00s)\nFAIL\n", namespaceFailed, nil},
			{"long output", 1, long, namespaceFailed, func(m string) bool {
				return strings.HasSuffix(m, long[len(long)-namespaceOutputTailSize:]) && !strings.Contains(m, "HEAD") && len(m) < namespaceOutputTailSize+200
			}},
		} {
			got, message := judgeNamespaceChild(name, tc.exit, tc.output)
			if got != tc.want {
				t.Errorf("%s: outcome %v, want %v (%q)", tc.label, got, tc.want, message)
			}
			if tc.want == namespacePassed && message != "" {
				t.Errorf("%s: message %q", tc.label, message)
			}
			if tc.message != nil && !tc.message(message) {
				t.Errorf("%s: unexpected message %.200q", tc.label, message)
			}
		}
	})
	t.Run("unavailable", func(t *testing.T) {
		const reason = namespaceUnavailable + " clone: EPERM"
		for _, tc := range []struct {
			ci    string
			skips int
			fatal int
		}{{"", 1, 0}, {"true", 0, 1}, {"1", 0, 1}} {
			var r recordingReporter
			namespaceRefusal(&r, tc.ci, reason)
			if len(r.skips) != tc.skips || len(r.fatals) != tc.fatal {
				t.Errorf("CI=%q: skips %v fatals %v", tc.ci, r.skips, r.fatals)
				continue
			}
			if got := append(r.skips, r.fatals...); len(got) != 1 || !strings.Contains(got[0], reason) {
				t.Errorf("CI=%q: message %q lacks reason", tc.ci, got)
			}
		}
	})
	t.Run("diagnostics", func(t *testing.T) {
		got := namespaceDiagnostics()
		for _, want := range []string{"uid=" + strconv.Itoa(os.Getuid()), " CapEff=", " apparmor_restrict_unprivileged_userns=", " unprivileged_userns_clone=", " max_user_namespaces=", " apparmor="} {
			if !strings.Contains(got, want) {
				t.Errorf("diagnostics %q lack %q", got, want)
			}
		}
		if strings.Contains(got, "CapEff=unknown") || strings.Contains(got, "\n") {
			t.Errorf("diagnostics %q", got)
		}
	})
	t.Run("namespace", func(t *testing.T) {
		credentialNamespace(t, func(t *testing.T, _ string) {
			for file, id := range map[string]int{"/proc/self/uid_map": os.Getuid(), "/proc/self/gid_map": os.Getgid()} {
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.TrimSpace(string(data)), "\n")
				want := []string{strconv.Itoa(id), strconv.Itoa(id), "1"}
				if len(lines) != 1 || strings.Join(strings.Fields(lines[0]), " ") != strings.Join(want, " ") {
					t.Errorf("%s = %q, want %v", file, data, want)
				}
			}
			if parent, own := strings.Fields(os.Getenv(namespaceParentEnv)), strings.Fields(namespaceLinks(t)); len(parent) != 2 || len(own) != 2 || parent[0] == own[0] || parent[1] == own[1] {
				t.Errorf("namespaces not private: parent %v child %v", parent, own)
			}
			data, err := os.ReadFile("/proc/self/mountinfo")
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				fields := strings.Fields(line)
				for _, field := range fields[min(6, len(fields)):] {
					if field == "-" {
						break
					}
					if strings.HasPrefix(field, "shared:") {
						t.Errorf("shared mount: %s", line)
					}
				}
			}
		})
	})
}

func TestCredentialNamespacePositiveControl(t *testing.T) {
	credentialNamespace(t, func(t *testing.T, dir string) {
		src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
		for _, d := range []string{src, dst} {
			if err := os.Mkdir(d, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(src, "marker"), []byte{'x'}, 0o600); err != nil {
			t.Fatal(err)
		}
		var s0 int
		var source port.CredentialMount
		before := map[int]bool{}
		t.Run("without_bind", func(t *testing.T) {
			f := &CredentialFiles{}
			h, _, status := f.Open(0, src)
			if status != port.CredentialReadOK {
				t.Fatalf("open src: %v", status)
			}
			defer f.Close(h)
			d, ok := f.Descriptor(h)
			if !ok || d.MountID == 0 {
				t.Fatalf("src descriptor %#v %v", d, ok)
			}
			s0 = d.MountID
			mounts, ok := f.Mounts()
			if !ok {
				t.Fatal("mounts unavailable")
			}
			found := 0
			for _, m := range mounts {
				before[m.ID] = true
				if m.Point == dst {
					t.Errorf("dst is already a mount point: %#v", m)
				}
				if m.ID == s0 {
					found++
					source = m
				}
			}
			if rel, err := filepath.Rel(source.Point, src); found != 1 || err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
				t.Fatalf("source mount %#v found %d rel %q %v", source, found, rel, err)
			}
			g := &CredentialFiles{}
			dh, _, status := g.Open(0, dst)
			if status != port.CredentialReadOK {
				t.Fatalf("open dst: %v", status)
			}
			defer g.Close(dh)
			if dd, ok := g.Descriptor(dh); !ok || dd.MountID != s0 {
				t.Fatalf("dst descriptor %#v %v, want mount %d", dd, ok, s0)
			}
		})
		if t.Failed() {
			return
		}
		credentialBind(t, src, dst)
		t.Run("with_bind", func(t *testing.T) {
			f := &CredentialFiles{}
			marker := dst + "/marker"
			h, node, status := f.Open(0, marker)
			if status != port.CredentialReadOK || node.Mode&0o170000 != 0o100000 {
				t.Fatalf("open marker: %v %#v", status, node)
			}
			defer f.Close(h)
			d, ok := f.Descriptor(h)
			if !ok || d.Path != marker || d.MountID == 0 || d.MountID == s0 || before[d.MountID] {
				t.Fatalf("marker descriptor %#v %v (source mount %d, before %v)", d, ok, s0, before)
			}
			mounts, ok := f.Mounts()
			if !ok {
				t.Fatal("mounts unavailable")
			}
			var rows []port.CredentialMount
			for _, m := range mounts {
				if m.ID == d.MountID {
					rows = append(rows, m)
				}
			}
			if len(rows) != 1 {
				t.Fatalf("rows for mount %d: %#v", d.MountID, rows)
			}
			rel, err := filepath.Rel(source.Point, src)
			if err != nil {
				t.Fatal(err)
			}
			row := rows[0]
			if row.Point != dst || row.Root != path.Join(source.Root, rel) || row.Device != source.Device || row.Device != node.Device || row.Unprojectable {
				t.Errorf("bind row %#v, source %#v, node device %d", row, source, node.Device)
			}
		})
	})
}
