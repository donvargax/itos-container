package domain_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
)

func TestCredentialIncompleteEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*porttest.CredentialFiles)
	}{
		{"state descriptor", func(f *porttest.CredentialFiles) { f.DescriptorErrors["/state"] = true }},
		{"checkout descriptor", func(f *porttest.CredentialFiles) { f.DescriptorErrors["/checkout"] = true }},
		{"missing mount ID", func(f *porttest.CredentialFiles) { n := f.Nodes["/vault/token"]; n.MountID = 42; f.Nodes[n.Path] = n }},
		{"descriptor names absent path", func(f *porttest.CredentialFiles) { f.DescriptorPaths = map[string]string{"/vault/token": "/absent"} }},
		{"source disappears on final stat", func(f *porttest.CredentialFiles) {
			n := f.Nodes["/vault/token"].CredentialNode
			f.StatSequence = map[string][]porttest.CredentialStat{"/vault/token": {{Node: n, OK: true}, {Node: n, OK: true}, {OK: false}}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c, grants := credentialDomainFixture()
			tc.change(f)
			if got := credentialInspect(c, grants); !reflect.DeepEqual(got.Issues, []port.CredentialIssue{{Rule: "credential.unavailable", Index: 0}}) {
				t.Fatal(got)
			}
			if f.Calls["checkout traversal"] != 0 {
				t.Fatalf("traversed the checkout: %v", f.Calls)
			}
		})
	}
}

// A failed stat proves nothing, whatever node comes back with it: an adapter
// may return the last metadata it saw. Each held pin is refused on the failure
// alone, even when that node still carries the pinned device and inode.
func TestCredentialFailedStatIgnoresItsReportedIdentity(t *testing.T) {
	for _, path := range []string{"/vault/token", "/vault", "/checkout", "/state"} {
		t.Run(path, func(t *testing.T) {
			f, c, grants := credentialDomainFixture()
			n := f.Nodes[path].CredentialNode
			// Only the first stat fails, so no later check can refuse instead.
			f.StatSequence = map[string][]porttest.CredentialStat{path: {{Node: n, OK: false}, {Node: n, OK: true}}}
			want := []port.CredentialIssue{{Rule: "credential.unavailable", Index: 0}}
			if got := credentialInspect(c, grants); !reflect.DeepEqual(got.Issues, want) {
				t.Fatalf("issues %#v, want %#v", got.Issues, want)
			}
		})
	}
}

func TestCredentialStateMountIdentityCannotChangeAtSameCoordinate(t *testing.T) {
	f, c, grants := credentialDomainFixture()
	n := f.Nodes["/state"]
	n.MountID = 2
	f.FinalNodes[n.Path] = n
	reads := 0
	f.Parser = func([]byte) ([]port.CredentialMount, bool) {
		reads++
		rows := []port.CredentialMount{{ID: 1, Device: 1, Root: "/", Point: "/", Filesystem: "ext4"}}
		if reads == 2 {
			rows = append(rows, port.CredentialMount{ID: 2, Device: 1, Root: "/state", Point: "/state", Filesystem: "ext4"})
		}
		return rows, true
	}
	if got := credentialInspect(c, grants); !reflect.DeepEqual(got.Issues, []port.CredentialIssue{{Rule: "credential.unavailable", Index: 0}}) {
		t.Fatal(got)
	}
}

func TestCredentialDeadlineCannotProduceSuccessAfterExpiry(t *testing.T) {
	expired, complete := false, false
	for beforeExpiry := 1; beforeExpiry <= 160; beforeExpiry++ {
		f, c, grants := credentialDomainFixture()
		f.ClockTicks = make([]time.Duration, beforeExpiry+1)
		f.ClockTicks[beforeExpiry] = 10 * time.Second
		got := credentialInspect(c, grants)
		if f.ClockReads > beforeExpiry {
			expired = true
			if len(got.Issues) == 0 {
				t.Fatalf("success after deadline at observation %d", beforeExpiry)
			}
		} else if len(got.Issues) == 0 {
			complete = true
		}
	}
	if !expired || !complete {
		t.Fatal("deadline fixtures did not bracket a complete observation")
	}
}
