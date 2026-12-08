package disk

import (
	"context"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/domain"
	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
	rf "github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type credentialSourceHandles struct {
	rp.CredentialFS
	live  map[rp.CredentialHandle]bool
	opens int
}

func (s *credentialSourceHandles) Open(parent rp.CredentialHandle, name string) (rp.CredentialHandle, rp.CredentialNode, rp.CredentialRead) {
	h, node, status := s.CredentialFS.Open(parent, name)
	if status == rp.CredentialReadOK {
		s.live[h] = true
		s.opens++
	}
	return h, node, status
}

func (s *credentialSourceHandles) Close(h rp.CredentialHandle) {
	s.CredentialFS.Close(h)
	delete(s.live, h)
}

type credentialSourceReadPaths struct {
	*credentialSourceHandles
	accessible bool
}

func (s credentialSourceReadPaths) ReadPath(h rp.CredentialHandle) (string, bool) {
	return "/proc/self/fd/" + strconv.FormatUint(uint64(h), 10), s.accessible
}

// domainObserver is the readiness inspection with no state boundary of its own.
type domainObserver struct{ readiness.Credentials }

func (domainObserver) Boundary() rp.CredentialResult { return rp.CredentialResult{} }

var credentialSourceInput = rp.CredentialInput{Root: "/checkout", State: "/state", AccountState: "/state", OS: "linux", Architecture: "amd64", UID: 1000, PolicyDevice: "1", PolicyInode: "2"}

func observeCredentialSources(fs rp.CredentialFS) rp.CredentialObserver {
	return domainObserver{readiness.Credentials{FS: fs, Input: credentialSourceInput}}
}

func checkedSourceFixture() (*CheckedSources, *rf.CredentialFiles, *credentialSourceHandles) {
	fs := rf.CredentialFixture()
	github := fs.Nodes["/vault/token"]
	github.Path, github.Inode = "/vault/github", 6
	fs.Nodes[github.Path] = github
	fs.MountsText = append(fs.MountsText, fs.MountsText...)
	fs.MountsText = append(fs.MountsText, fs.MountsText...)
	fs.Parser = func([]byte) ([]rp.CredentialMount, bool) {
		return []rp.CredentialMount{{ID: 1, Device: 1, Root: "/", Point: "/", Filesystem: "ext4"}}, true
	}
	handles := &credentialSourceHandles{CredentialFS: fs, live: map[rp.CredentialHandle]bool{}}
	sources := &CheckedSources{
		FS:      credentialSourceReadPaths{handles, true},
		Observe: observeCredentialSources,
		Grants:  []policy.Credential{{Kind: "claude-token", Source: "/vault/token"}},
	}
	return sources, fs, handles
}

func TestCredentialCheckedSourcesRefusals(t *testing.T) {
	for _, fault := range []string{"cancelled", "missing filesystem", "no grants", "duplicate kind", "unknown kind", "never observed", "refused observation", "read paths unavailable", "descriptor inaccessible"} {
		t.Run(fault, func(t *testing.T) {
			sources, fs, handles := checkedSourceFixture()
			defer sources.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			want := port.CredentialRefused
			grants := slices.Clone(sources.Grants)
			switch fault {
			case "refused observation":
				delete(fs.Nodes, "/vault/token")
			case "read paths unavailable":
				sources.FS = handles
				want = port.CredentialUnavailable
			case "descriptor inaccessible":
				sources.FS = credentialSourceReadPaths{handles, false}
			}
			if fault != "never observed" {
				result := sources.Inspect(grants)
				if (fault == "refused observation") != (len(result.Issues) != 0) {
					t.Fatal("observation did not match the fixture", result)
				}
			}
			switch fault {
			case "cancelled":
				cancel()
			case "missing filesystem":
				sources.FS = nil
			case "no grants":
				sources.Grants = nil
			case "duplicate kind":
				sources.Grants = append(sources.Grants, sources.Grants[0])
			case "unknown kind":
				sources.Grants[0].Kind = "unknown"
			}
			if failure := sources.Revalidate(ctx); failure != want {
				t.Fatal("unsafe source capability did not refuse", failure)
			}
			if len(sources.Checked()) != 0 {
				t.Fatal("failed source acquisition handed staging a descriptor")
			}
			if fault == "refused observation" && len(handles.live) != 0 {
				t.Fatal("refused observation retained descriptor access")
			}
		})
	}
}

// Revalidate walks and compares nothing: every change after the observation
// leaves the observed descriptor as it was handed over.
func TestCredentialCheckedSourcesHandOverTheObservedDescriptorWithoutAnotherWalk(t *testing.T) {
	for _, change := range []string{"none", "inode replaced", "size changed", "mode changed", "links changed", "removed"} {
		t.Run(change, func(t *testing.T) {
			sources, fs, handles := checkedSourceFixture()
			defer sources.Close()
			if result := sources.Inspect(sources.Grants); len(result.Issues) != 0 {
				t.Fatal("observation refused", result)
			}
			if len(handles.live) != 1 {
				t.Fatal("observation did not retain exactly the approved source", len(handles.live))
			}
			opens := handles.opens
			node := fs.Nodes["/vault/token"]
			switch change {
			case "inode replaced":
				node.Inode++
			case "size changed":
				node.Size++
			case "mode changed":
				node.Mode |= 0040
			case "links changed":
				node.Links++
			case "removed":
				delete(fs.Nodes, node.Path)
			}
			if change != "removed" {
				fs.Nodes[node.Path] = node
			}
			for range 2 {
				if failure := sources.Revalidate(t.Context()); failure != "" {
					t.Fatal("the observed descriptor was refused", failure)
				}
			}
			checked := sources.Checked()
			if len(checked) != 1 || checked[0].Kind != "claude-token" || !strings.HasPrefix(checked[0].ReadPath, "/proc/self/fd/") {
				t.Fatal("staging was not handed the observed descriptor", checked)
			}
			if handles.opens != opens || len(handles.live) != 1 {
				t.Fatal("revalidation walked a path again", handles.opens, opens)
			}
			sources.Close()
			if len(sources.Checked()) != 0 || len(handles.live) != 0 {
				t.Fatal("closing the capability retained descriptor access")
			}
		})
	}
}

func TestCredentialCheckedSourcesRetainOnlyTheLatestObservation(t *testing.T) {
	sources, _, handles := checkedSourceFixture()
	defer sources.Close()
	for range 2 {
		if result := sources.Inspect(sources.Grants); len(result.Issues) != 0 {
			t.Fatal("observation refused", result)
		}
		if len(handles.live) != 1 {
			t.Fatal("a repeated observation leaked a descriptor", len(handles.live))
		}
	}
}

type sourceMetadata struct{ *rf.CredentialFiles }

func (s sourceMetadata) ReadPath(h rp.CredentialHandle) (string, bool) {
	return "/proc/self/fd/" + strconv.FormatUint(uint64(h), 10), true
}
func TestCredentialCheckedSourcesRetainObservedInode(t *testing.T) {
	for _, kinds := range []port.CredentialKinds{{Claude: true}, {GitHub: true}, {Claude: true, GitHub: true}} {
		t.Run(strings.Join(kinds.List(), "+"), func(t *testing.T) {
			testCredentialCheckedSources(t, kinds)
		})
	}
}

func testCredentialCheckedSources(t *testing.T, kinds port.CredentialKinds) {
	t.Helper()
	fs := rf.CredentialFixture()
	github := fs.Nodes["/vault/token"]
	github.Path, github.Inode = "/vault/github", 6
	fs.Nodes[github.Path] = github
	fs.MountsText = append(fs.MountsText, fs.MountsText...)
	fs.MountsText = append(fs.MountsText, fs.MountsText...)
	fs.Parser = func([]byte) ([]rp.CredentialMount, bool) {
		return []rp.CredentialMount{{ID: 1, Device: 1, Root: "/", Point: "/", Filesystem: "ext4"}}, true
	}
	var grants []policy.Credential
	if kinds.Claude {
		grants = append(grants, policy.Credential{Kind: "claude-token", Source: "/vault/token"})
	}
	if kinds.GitHub {
		grants = append(grants, policy.Credential{Kind: "github-token", Source: "/vault/github"})
	}
	sources := &CheckedSources{FS: sourceMetadata{fs}, Observe: observeCredentialSources, Grants: grants}
	defer sources.Close()
	if sources.Kinds() != kinds {
		t.Fatal("checked sources changed the requested kinds")
	}
	if result := sources.Inspect(grants); len(result.Issues) != 0 {
		t.Fatal("source observation refused", result)
	}
	if fail := sources.Revalidate(t.Context()); fail != "" {
		t.Fatal("checked source acquisition refused", fail)
	}
	first := sources.Checked()
	if len(first) != len(grants) {
		t.Fatal("checked source set incomplete")
	}
	for index, grant := range grants {
		if first[index].Kind != grant.Kind || !strings.HasPrefix(first[index].ReadPath, "/proc/self/fd/") {
			t.Fatal("checked descriptor lost the selected kind")
		}
	}
	// A replacement after the observation changes nothing staging is handed.
	n := fs.Nodes[grants[0].Source]
	n.Inode++
	fs.Nodes[n.Path] = n
	if fail := sources.Revalidate(t.Context()); fail != "" {
		t.Fatal("a later replacement refused the observed source", fail)
	}
	if again := sources.Checked(); !slices.Equal(again, first) {
		t.Fatal("revalidation replaced the observed descriptor")
	}
	sources.Close()
	if len(sources.Checked()) != 0 {
		t.Fatal("closed capability retained access")
	}
}
