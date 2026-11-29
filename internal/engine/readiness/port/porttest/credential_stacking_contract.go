package porttest

import (
	"reflect"
	"strings"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func credentialStackingContract(t Reporter, observe func(*CredentialFiles, []policy.Credential, port.CredentialInput) port.CredentialResult, grants []policy.Credential, input port.CredentialInput) {
	input.AccountState = "/fixed"
	// Every unnamed type warns, including nfsd; controls use the three named types.
	for _, filesystem := range []string{"overlay", "fuse", "fuseblk", "fuse.bindfs", "fuse.sshfs", "fuseblk.ntfs", "nfs", "nfs4", "9p", "nfsd", "tmpfs", "cifs", "smb3", "ceph", "virtiofs", "ecryptfs", "zfs", "unlistedfs", "EXT4", "ext4", "btrfs", "xfs"} {
		for _, point := range []string{"/", "/checkout", "/checkout/private", "/checkout/private/token", "/state", "/state/private", "/fixed", "/fixed/private", "/vault", "/vault/token", "/unrelated", "/checkout-sibling", "/state-sibling", "/fixed-sibling"} {
			for _, observation := range []string{"both", "first", "final"} {
				f := CredentialFixture()
				fixed := f.Nodes["/state"]
				fixed.Path, fixed.Inode = "/fixed", 90
				f.Nodes[fixed.Path] = fixed
				for i := range f.MountsText {
					kind := filesystem
					if observation == "first" && i == 1 || observation == "final" && i == 0 {
						kind = "ext4"
					}
					f.MountsText[i] += "2 1 0:64 / " + point + " rw - " + kind + " backing rw\n"
				}
				for path, n := range f.Nodes {
					if path == point || strings.HasPrefix(path, strings.TrimSuffix(point, "/")+"/") {
						n.MountID, n.Device = 2, 64
						f.Nodes[path] = n
					}
				}
				var want port.CredentialWarnings
				if filesystem != "ext4" && filesystem != "btrfs" && filesystem != "xfs" && point != "/unrelated" && !strings.HasSuffix(point, "-sibling") {
					want = filesystemWarnings(filesystem, point)
				}
				got := observe(f, grants, input)
				if len(got.Issues) != 0 || got.Warnings != want {
					t.Errorf("%s at %s in %s observation: %#v want warnings %#v", filesystem, point, observation, got, want)
				}
				if f.Calls["state enumeration"] != 0 || f.Calls["state metadata"] != 0 || len(f.handles) != 0 {
					t.Errorf("stacking observation visited state records or retained handles: %v %d", f.Calls, len(f.handles))
				}
			}
		}
	}
	for _, layout := range []string{"covered checkout", "covered state", "covered account state", "absent state", "absent account state", "source ancestor", "known identity", "source symlink", "unsafe ancestor"} {
		f := CredentialFixture()
		fixed := f.Nodes["/state"]
		fixed.Path, fixed.Inode = "/fixed", 90
		f.Nodes[fixed.Path] = fixed
		point, rule := "/checkout", ""
		switch layout {
		case "covered state", "absent state":
			point = "/state"
		case "covered account state", "absent account state":
			point = "/fixed"
		case "source ancestor":
			point = "/vault"
			n := f.Nodes[point]
			n.MountID, n.Device = 2, 64
			f.Nodes[point] = n
		case "known identity":
			n := f.Nodes["/vault/token"]
			n.Path = "/checkout/token"
			f.Nodes[n.Path] = n
			rule = "credential.location"
		case "source symlink":
			n := f.Nodes["/vault/token"]
			n.Mode = 0120777
			f.Nodes[n.Path] = n
			rule = "credential.symlink"
		case "unsafe ancestor":
			n := f.Nodes["/vault"]
			n.Mode = 0040777
			f.Nodes[n.Path] = n
			rule = "credential.ancestor"
		}
		if strings.HasPrefix(layout, "absent") {
			delete(f.Nodes, point)
			point += "/private"
		}
		for i := range f.MountsText {
			f.MountsText[i] += "2 1 0:64 / " + point + " rw - overlay backing rw\n"
			if layout == "source ancestor" {
				// A normal file bind covers the source itself; its ancestor still
				// sits on the overlay and must warn.
				f.MountsText[i] += "3 2 0:1 /vault/token /vault/token rw - ext4 ext4 rw\n"
				n := f.Nodes["/vault/token"]
				n.MountID = 3
				f.Nodes[n.Path] = n
			}
			if strings.HasPrefix(layout, "covered") {
				// No held boundary descriptor uses the hidden row's ID 2;
				// the full table must still reserve its backing.
				f.MountsText[i] += "3 1 0:1 " + point + " " + point + " rw - ext4 ext4 rw\n"
				if n, exists := f.Nodes[point]; exists {
					n.MountID = 3
					f.Nodes[point] = n
				}
			}
		}
		got := observe(f, grants, input)
		var issues []port.CredentialIssue
		if rule != "" {
			issues = []port.CredentialIssue{{Rule: rule, Index: 0}}
		}
		want := filesystemWarnings("overlay", point)
		if !reflect.DeepEqual(got.Issues, issues) || got.Warnings != want {
			t.Errorf("stacking %s: %#v want issues %#v and warnings %#v", layout, got, issues, want)
		}
	}
}

func filesystemWarnings(filesystem string, paths ...string) port.CredentialWarnings {
	w := port.CredentialWarnings{Used: len(paths)}
	for i, path := range paths {
		w.Entries[i] = port.CredentialWarning{Rule: "credential.filesystem", Path: path, Filesystem: filesystem}
	}
	return w
}
