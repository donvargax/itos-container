package disk

import (
	"os"
	"reflect"
	"strconv"
	"testing"

	"golang.org/x/sys/unix"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/domain"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func credentialRefuse(t *testing.T, what string, err error) {
	t.Helper()
	t.Skipf("%s %s: %v (%s)", namespaceUnavailable, what, err, namespaceDiagnostics())
}

// credentialPivot makes dir the child's root, so every path the adapter walks
// belongs to the test user rather than to the overflow user.
func credentialPivot(t *testing.T, dir string) {
	t.Helper()
	credentialBind(t, dir, dir)
	for _, d := range []string{"proc", "old"} {
		if err := os.Mkdir(dir+"/"+d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := unix.Mount("/proc", dir+"/proc", "", unix.MS_BIND|unix.MS_REC, ""); err != nil {
		credentialRefuse(t, "bind /proc", err)
	}
	if err := unix.PivotRoot(dir, dir+"/old"); err != nil {
		credentialRefuse(t, "pivot_root", err)
	}
	if err := unix.Chdir("/"); err != nil {
		t.Fatal(err)
	}
	if err := unix.Unmount("/old", unix.MNT_DETACH); err != nil {
		credentialRefuse(t, "unmount /old", err)
	}
	if err := os.Remove("/old"); err != nil {
		t.Fatal(err)
	}
}

// credentialTree builds the base tree every row starts from.
func credentialTree(t *testing.T) {
	t.Helper()
	for _, d := range []string{"/w", "/w/checkout", "/w/state", "/w/state/private", "/w/fixed", "/w/fixed/private", "/w/vault", "/w/vault/a", "/w/vault/a/private", "/w/other", "/w/other/private"} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"/w/state/token", "/w/state/private/token", "/w/fixed/token", "/w/fixed/private/token", "/w/vault/token", "/w/vault/a/private/token", "/w/other/token", "/w/other/private/token"} {
		credentialToken(t, f)
	}
}

func credentialToken(t *testing.T, name string) {
	t.Helper()
	if err := os.WriteFile(name, []byte{'x'}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(name, 0o600); err != nil {
		t.Fatal(err)
	}
}

func credentialTmpfs(t *testing.T, target string) {
	t.Helper()
	if err := unix.Mount("tmpfs", target, "tmpfs", 0, "mode=0700"); err != nil {
		credentialRefuse(t, "tmpfs on "+target, err)
	}
}

func credentialStat(t *testing.T, name string) unix.Stat_t {
	t.Helper()
	var st unix.Stat_t
	if err := unix.Stat(name, &st); err != nil {
		t.Fatalf("stat %s: %v", name, err)
	}
	return st
}

type namespaceRow struct {
	name   string
	source string
	// mounts builds the row's layout and returns the identity of its target,
	// read before any covering tmpfs.
	mounts func(t *testing.T) unix.Stat_t
	// alias names a path that must hold the target's inode after the mounts.
	alias string
	// covered names a path whose device must differ from the target's.
	covered string
	// otherDevice requires the source's device to differ from the checkout's.
	otherDevice bool
	refused     bool
}

const credentialVault = "/w/vault/token"

// bindOnto records the target, then binds src onto dst.
func bindOnto(target, src, dst string) func(t *testing.T) unix.Stat_t {
	return func(t *testing.T) unix.Stat_t {
		st := credentialStat(t, target)
		credentialBind(t, src, dst)
		return st
	}
}

func runNamespaceRows(t *testing.T, rows []namespaceRow) {
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			credentialNamespace(t, func(t *testing.T, dir string) {
				credentialPivot(t, dir)
				credentialTree(t)
				source := row.source
				if source == "" {
					source = credentialVault
				}
				target := row.mounts(t)
				if got := credentialStat(t, source); got.Dev != target.Dev || got.Ino != target.Ino {
					t.Fatalf("layout: %s is %d:%d, want target %d:%d", source, got.Dev, got.Ino, target.Dev, target.Ino)
				}
				checkout := credentialStat(t, "/w/checkout")
				if row.alias != "" {
					if got := credentialStat(t, row.alias); got.Dev != target.Dev || got.Ino != target.Ino {
						t.Fatalf("layout: %s is %d:%d, want %d:%d", row.alias, got.Dev, got.Ino, target.Dev, target.Ino)
					}
				}
				if row.covered != "" {
					if got := credentialStat(t, row.covered); got.Dev == target.Dev {
						t.Fatalf("layout: %s still on device %d of the target", row.covered, got.Dev)
					}
				}
				if row.otherDevice && target.Dev == checkout.Dev {
					t.Fatalf("layout: source device %d equals the checkout's", target.Dev)
				}
				input := port.CredentialInput{
					Root: "/w/checkout", State: "/w/state", AccountState: "/w/fixed", OS: "linux", Architecture: "amd64",
					UID:          int64(os.Getuid()),
					PolicyDevice: strconv.FormatUint(uint64(checkout.Dev), 10), PolicyInode: strconv.FormatUint(checkout.Ino, 10),
				}
				got := domain.Credentials{FS: &CredentialFiles{}, Input: input}.Inspect([]policy.Credential{{Kind: "claude-token", Source: source}})
				var want []port.CredentialIssue
				if row.refused {
					want = []port.CredentialIssue{{Rule: "credential.location", Index: 0}}
				}
				if !reflect.DeepEqual(got.Issues, want) {
					info, _ := os.ReadFile("/proc/self/mountinfo")
					t.Errorf("issues %#v, want %#v\nmountinfo:\n%s", got.Issues, want, info)
				}
			})
		})
	}
}

// differentDevice puts a tmpfs on dir, writes a token in it and binds it onto
// the vault, so the source's device differs from the checkout's.
func differentDevice(dir string) func(t *testing.T) unix.Stat_t {
	return func(t *testing.T) unix.Stat_t {
		credentialTmpfs(t, dir)
		credentialToken(t, dir+"/token")
		st := credentialStat(t, dir+"/token")
		credentialBind(t, dir, "/w/vault")
		return st
	}
}

// covered binds dir onto the vault, then covers dir with a tmpfs.
func covered(token, dir string) func(t *testing.T) unix.Stat_t {
	return func(t *testing.T) unix.Stat_t {
		st := bindOnto(token, dir, "/w/vault")(t)
		credentialTmpfs(t, dir)
		return st
	}
}

// nestedIntermediate binds /w/other onto /w/vault/a, then dir onto
// /w/vault/a/private.
func nestedIntermediate(token, dir string) func(t *testing.T) unix.Stat_t {
	return func(t *testing.T) unix.Stat_t {
		st := bindOnto(token, "/w/other", "/w/vault/a")(t)
		credentialBind(t, dir, "/w/vault/a/private")
		return st
	}
}

func TestCredentialNamespaceAlias(t *testing.T) {
	runNamespaceRows(t, []namespaceRow{
		{name: "control_independent", mounts: func(t *testing.T) unix.Stat_t { return credentialStat(t, credentialVault) }},
		{name: "control_other_dir", mounts: bindOnto("/w/other/token", "/w/other", "/w/vault")},
		{name: "control_other_descendant", mounts: bindOnto("/w/other/private/token", "/w/other/private", "/w/vault")},
		{name: "control_inverse_directory", alias: "/w/other/private/token", mounts: bindOnto(credentialVault, "/w/vault", "/w/other/private")},
		{name: "control_different_device", otherDevice: true, mounts: differentDevice("/w/other/private")},
		{name: "control_covered", covered: "/w/other/private", mounts: covered("/w/other/private/token", "/w/other/private")},
		{name: "control_covered_root", covered: "/w/other", mounts: covered("/w/other/token", "/w/other")},
		{name: "state_root", refused: true, mounts: bindOnto("/w/state/token", "/w/state", "/w/vault")},
		{name: "state_descendant", refused: true, mounts: bindOnto("/w/state/private/token", "/w/state/private", "/w/vault")},
		{name: "state_inverse_directory", refused: true, alias: "/w/state/private/token", mounts: bindOnto(credentialVault, "/w/vault", "/w/state/private")},
		{name: "state_different_device", refused: true, otherDevice: true, mounts: differentDevice("/w/state/private")},
		{name: "state_covered", refused: true, covered: "/w/state/private", mounts: covered("/w/state/private/token", "/w/state/private")},
		{name: "state_covered_root", refused: true, covered: "/w/state", mounts: covered("/w/state/token", "/w/state")},
		{name: "fixed_root", refused: true, mounts: bindOnto("/w/fixed/token", "/w/fixed", "/w/vault")},
		{name: "fixed_descendant", refused: true, mounts: bindOnto("/w/fixed/private/token", "/w/fixed/private", "/w/vault")},
		{name: "fixed_inverse_directory", refused: true, alias: "/w/fixed/private/token", mounts: bindOnto(credentialVault, "/w/vault", "/w/fixed/private")},
		{name: "fixed_different_device", refused: true, otherDevice: true, mounts: differentDevice("/w/fixed/private")},
		{name: "fixed_covered", refused: true, covered: "/w/fixed/private", mounts: covered("/w/fixed/private/token", "/w/fixed/private")},
		{name: "fixed_covered_root", refused: true, covered: "/w/fixed", mounts: covered("/w/fixed/token", "/w/fixed")},
	})
}

func TestCredentialNamespaceCrossing(t *testing.T) {
	const deep = "/w/vault/a/private/token"
	runNamespaceRows(t, []namespaceRow{
		{name: "control_other_file", mounts: bindOnto("/w/other/token", "/w/other/token", credentialVault)},
		{name: "control_inverse_file", alias: "/w/other/private/token", mounts: bindOnto(credentialVault, credentialVault, "/w/other/private/token")},
		{name: "control_other_intermediate", source: deep, mounts: bindOnto("/w/other/private/token", "/w/other", "/w/vault/a")},
		{name: "control_nested_intermediate", source: deep, mounts: nestedIntermediate("/w/other/private/token", "/w/other/private")},
		{name: "state_file", refused: true, mounts: bindOnto("/w/state/private/token", "/w/state/private/token", credentialVault)},
		{name: "state_inverse_file", refused: true, alias: "/w/state/private/token", mounts: bindOnto(credentialVault, credentialVault, "/w/state/private/token")},
		{name: "state_intermediate", refused: true, source: deep, mounts: bindOnto("/w/state/private/token", "/w/state", "/w/vault/a")},
		{name: "state_nested_intermediate", refused: true, source: deep, mounts: nestedIntermediate("/w/state/private/token", "/w/state/private")},
		{name: "fixed_file", refused: true, mounts: bindOnto("/w/fixed/private/token", "/w/fixed/private/token", credentialVault)},
		{name: "fixed_inverse_file", refused: true, alias: "/w/fixed/private/token", mounts: bindOnto(credentialVault, credentialVault, "/w/fixed/private/token")},
		{name: "fixed_intermediate", refused: true, source: deep, mounts: bindOnto("/w/fixed/private/token", "/w/fixed", "/w/vault/a")},
		{name: "fixed_nested_intermediate", refused: true, source: deep, mounts: nestedIntermediate("/w/fixed/private/token", "/w/fixed/private")},
	})
}
