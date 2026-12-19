package port

import (
	"strconv"
	"time"

	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
)

// Checkout metadata inventories share these limits across readiness and source
// inspection. The credential scan refuses at its limits; the hard-link scan only
// reports the caps it passed (ScanCaps). Count and depth limits are inclusive.
const (
	MetadataBatchSize  = 128
	MetadataEntryLimit = 100000
	MetadataDepthLimit = 64
	MetadataBudget     = 10 * time.Second
)

// CredentialHandle pins an observed filesystem object until Close. Zero is the
// filesystem root's parent; Open(0, "/") starts a no-follow component walk.
type CredentialHandle uint64

// CredentialNode is metadata only. Mode uses the Unix file type and mode bits;
// Device and Inode retain their full native widths. No source bytes cross this port.
type CredentialNode struct {
	Device, Inode, Links uint64
	UID, Mode            uint32
	Size                 int64
}

type CredentialRead uint8

const (
	CredentialReadOK CredentialRead = iota
	CredentialReadMissing
	CredentialReadUnavailable
)

// CredentialDescriptor is a descriptor's independently observed mapping. MountID
// comes from statx STATX_MNT_ID; zero reports that required kernel evidence is
// unavailable, distinct from an unreadable pathname or inconsistent procfs data.
type CredentialDescriptor struct {
	Path    string
	MountID int
}

type CredentialMount struct {
	ID          int
	Device      uint64
	Root, Point string
	// Filesystem is mountinfo's type, used to warn about uncertain backing paths.
	Filesystem string
	// Unprojectable retains a valid mount row whose root is not a filesystem
	// path (for example nsfs or a deleted bind). It supplies no coordinate.
	Unprojectable bool
}

// CredentialFS supplies raw, pinned metadata. Open never follows a symbolic
// link or opens file data. Entries reads at most 128 names per call, without
// following links, and maintains one directory cursor per handle. Mounts must
// return a complete, bounded and validated table, or false, never a prefix.
//
// A refused Open returns handle zero, a zero node and a non-OK status, and
// retains no pin. Stat and Descriptor return their zero value and false on
// refusal. Entries returns nil, false, false, including after a partial batch.
// Callers judge refusals by status or the success boolean alone. A successful
// Descriptor with MountID zero reports unavailable kernel evidence.
//
// Stat, Descriptor and Entries refuse zero, closed and never-issued handles.
// Close ignores those handles. Open refuses closed and never-issued parents,
// and never reissues a handle within an instance.
type CredentialFS interface {
	Open(CredentialHandle, string) (CredentialHandle, CredentialNode, CredentialRead)
	Stat(CredentialHandle) (CredentialNode, bool)
	Descriptor(CredentialHandle) (CredentialDescriptor, bool)
	Entries(CredentialHandle) ([]string, bool, bool)
	Mounts() ([]CredentialMount, bool)
	Now() time.Time
	Close(CredentialHandle)
}

// AccountState is the fixed account-home control tree, independent of State.
// Both boundaries are required whenever grants are inspected. AccountHome is the
// looked-up account home that replaces ~/ in a written source; it is empty when
// the lookup failed, and AccountState is then empty too.
type CredentialInput struct {
	Root, State, AccountState, AccountHome, OS, Architecture string
	UID                                                      int64
	PolicyDevice, PolicyInode                                string
}

// PinnedCheckout exposes the policy pin without a second pathname walk or a
// checkout inventory. Credential exclusion must precede hard-link refusals.
type PinnedCheckout interface {
	PinnedIdentity() (CheckoutIdentity, Failure)
}

// CredentialObserver shares lexical state validation and fresh observations.
type CredentialObserver interface {
	Boundary() CredentialResult
	Inspect([]policy.Credential) CredentialResult
}

// CredentialIssue locates one first failure at the request's written index.
// Negative indices identify a shared boundary refusal rather than a source.
type CredentialIssue struct {
	Rule    string
	Index   int
	Subject string
}

// CredentialResult's Grants are the requested grants with ~/ replaced by the
// account home, in the written order. They are empty when the observation was
// refused before any expansion, and callers then keep the grants as written.
type CredentialResult struct {
	Grants   []policy.Credential
	Issues   []CredentialIssue
	Warnings CredentialWarnings
	// ExtraFiles is the codex-login directory when it holds anything besides the login file, all of
	// which a run's workload can read and change; "" otherwise.
	ExtraFiles string
}

// ExtraFilesWarning is doctor's line for that directory, or "" with none.
func (r *CredentialResult) ExtraFilesWarning() string {
	if r == nil || r.ExtraFiles == "" {
		return ""
	}
	return "warning credential.extra-files " + strconv.Quote(r.ExtraFiles) + ": the Codex login directory holds files besides the login file, which a run's workload can read and change; move them out"
}

func (r *CredentialResult) FilesystemWarnings() CredentialWarnings {
	if r == nil {
		return CredentialWarnings{}
	}
	return r.Warnings
}

// CredentialReadPaths names a retained metadata descriptor for the copying
// adapter. It opens no data and never returns an original policy pathname.
// ReadPath returns a distinct name for each live handle and "", false for any
// handle that is not live.
type CredentialReadPaths interface {
	ReadPath(CredentialHandle) (string, bool)
}
