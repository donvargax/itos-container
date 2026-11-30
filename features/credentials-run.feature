@phase-1
Feature: Deliver the approved Claude token to one owned run
  Run copies the approved source's current bytes to a private read-only worker file.
  Approval binds the grant, not its contents. Provisioning exposes no token in
  configuration, records or diagnostics, and owned teardown removes the copy.

  # Authorities: charter milestone two step 2, contract AC-02/03/22/23/28/29 and
  # AC-36 AS REVISED BY q-56, decisions 0025, 0027, 0029, 0035 and 0041,
  # architecture.md Slices, arc42 Credential run, q-52/67/69 and T-93's step rule.
  # Rows land in stages from slice-31's breakdown: T-95 lands 08 to 10 @wip with
  # their native steps and the shared harness; T-96 adds 11 and 12; the local rows
  # 01 to 07, 13 and 14 join with the items that own them. slice-31's complete
  # reviewed header, with the admission, recheck, presentation, raw-contract and
  # supersession rules those items carry, is this file at 48ce147. That commit is
  # not reachable from this tree, so the slice-62 block below restates every rule
  # rows 01 to 07 and 15 need and is the authority for them.
  #
  # Decision 0035: container runs may use real credentials, the person's smoke
  # check included; Claude gets a claude setup-token token, staged as below for
  # the workload to export as CLAUDE_CODE_OAUTH_TOKEN. No scenario uses a real
  # credential, provider/model call, login, refresh or account: every source
  # here is synthetic. No Codex kind, GitHub delivery, automatic environment
  # export, harness init or new privilege belongs here.
  # Decision 0041: a source filesystem type that by itself prevents excluding a
  # backing alias raises credential.filesystem as a warning naming the path and
  # type, in doctor and in run status, and the run continues; an independently
  # observed prohibited location or any other independent refusal still applies.
  #
  # q-56 supersedes ADR 0025's open question 6 and blanket log-absence wording:
  # provisioning must not leak, but hostile workload output/traffic is unredacted.
  # A workload can put token bytes in a refused hostname; proxy stdout, Docker's
  # proxy log and the retained refusal log can then contain them. Verbatim target
  # logging remains. p1-platform-log-redaction owns scrubbing and the adversarial
  # hostname-marker probe; neither blocks these rows. Preserve that disclosure,
  # do not hash hostnames here, and do not claim general AC-36 closure.
  #
  # Delivery is T-48's existing mechanism, not a new session lifecycle:
  # retain checked descriptors, reopen /proc/self/fd/<n> rather than source names,
  # and copy once without trimming, including final newlines. Intent precedes
  # private tmpfs staging under /dev/shm/itos-container-<32 lowercase hex digits>,
  # directory 0700, file 0400, host UID. Bind ONLY the staged regular file
  # read-only at /run/itos-container/credentials/claude-token. The original
  # source, siblings and host staging directory are never mounted. Keep all
  # existing hardening, private IPC, worker /dev/shm, literal argv as the main
  # process and no restart. Never put source bytes in controller-set Env/argv,
  # Engine API bodies, labels, inspect, approvals, snapshots, intents, recovery,
  # diagnostics or files under checkout/state. The workload may explicitly read
  # the file and export CLAUDE_CODE_OAUTH_TOKEN; the controller does not do that
  # or call a shell on its behalf. After start wait and the applicable mount
  # detector, attempt staged unlink on every path; an acquired mount survives
  # unlink. Completion requires worker AND staging absence plus every existing
  # owned resource, never just a missing pathname. The staged file is that run's
  # own copy (decision 0035): rotating valid contents or inode at the approved
  # path between runs is not an approval change, never replaces a live worker's
  # copy, and reaches only a later run's staging.
  #
  # Sources contain only fresh "itos-synthetic-credential-" plus 32 random lower
  # hex digits, with optional padding/final newlines. Hashes are calculated by the
  # harness and cooperative worker only, never production approval/provisioning.
  # Hash-only probe reports include nonce, path, mode/UID and attempted operations;
  # absent reports cannot satisfy either positive or isolation assertions.
  # Scan raw markers and base64 at all three offsets, with positive-control
  # files for EVERY detector. Scan all request/response metadata (including error
  # bodies), full worker inspect, text/JSON status, doctor/approve output, run/stop
  # diagnostics, approval/snapshot/intent/recovery and all checkout/state files.
  # Checkout absence is also continuous, not only final: each When first arms a
  # recursive inotify write observer on every checkout directory (create,
  # modify, attrib, close-write, moves, delete and queue overflow) and proves it
  # with a fixture-made transient create, write and remove of its own. Later
  # fixture control writes go only to one fixture control directory and are
  # journaled by exact name. The cooperative probe and any child it runs write
  # nothing under /workspace, only under the worker's private tmpfs /tmp.
  # Sources, state roots and the account home lie outside every checkout, so
  # their fixture edits are not checkout events. The only fixture edits inside a
  # checkout are three policy edits, each a single
  # journaled operation on that checkout's exact itos-container.yaml path: 05's
  # policy row replaces it while run is held at its post-freeze barrier; 10
  # replaces the first project's after every earlier run's controller has
  # exited and before the later run starts; 12 unlinks it after the killed
  # controller has been reaped and before any fresh status or stop.
  # A replacement never writes through the policy path. The harness writes and
  # closes the new policy in a staging file in the private fixture root outside
  # every checkout, checks it shares the checkout's st_dev (else a fixture
  # blocker), records its inode and SHA-256, and then makes exactly one
  # rename(2) over the policy path. An unlink is exactly one unlink(2). The
  # harness's edit helper journals every mutating syscall it issues in a
  # bracket, with its path, and the bracket requires exactly one rename or one
  # unlink there and no open-for-write, write or truncate. That journal, not
  # the inotify count, attributes the fixture's own mutation.
  # One inotify instance per checkout keeps its events in order. The harness
  # brackets each edit with uniquely named begin and end sentinel creates in the
  # control directory, and in the same When calibrates the expected event kinds
  # by the identical operation on a calibration file there: one rename of a
  # staged file over an existing one, or one unlink. Inside a bracket the
  # policy path must show exactly that calibrated move-to or delete event and
  # no modify, close-write, attrib or create event. Every other writer is
  # accounted for by event kind: a write, truncate or recreation on that name
  # by anyone emits an event the calibrated sequence lacks, and coalescing can
  # merge repeats only into one such event, never into the expected one. A
  # second rename carries its own cookie and a second delete needs a create
  # between them, so neither coalesces into the calibrated event. Every other
  # writer is also held for the bracket: each product process the harness
  # launched is reaped or parked at its journaled, unreleased barrier, and each
  # live worker's cooperative probe is parked at a barrier that writes nothing.
  # After the end sentinel the policy path's inode and SHA-256 equal the staged
  # file's, or the path is absent after an unlink. The observer stays armed
  # throughout. Any other checkout event, an extra or out-of-bracket event on
  # the policy path, a missing or extra journaled mutation, a changed staged
  # result, a missing bracketed edit, an unjournaled name or an overflow fails
  # every provisioning-surface assertion, even when the final marker scan and
  # checkout comparison pass.
  # The red-first test commit also adds an engine-free harness regression,
  # TestCredentialRunPolicyEditBracket, run by ordinary go test over a
  # disposable checkout with the observer armed. Its negative controls open the
  # policy file once and make two writes through that one descriptor inside one
  # bracket: before a scheduled replacement, after it on the new file, and
  # before a scheduled unlink. Each must fail the bracket check. Its positive
  # control, the calibrated single replacement or unlink alone, must pass. It
  # tests the harness, so it passes before and after the work and is not
  # scenario red evidence.
  # Include proxy stdout, its Docker log and retained refusal log in 08's allowlist
  # row, whose ordinary refusal hostname contains NO marker. Require a nonempty
  # observed refusal and a successful controlled TLS exchange, not empty logs.
  # In 08 invoke doctor in plain/JSON and matching bare approve at a terminal
  # without an answer, retaining their output before run; collect plain/JSON
  # status while the hash probe waits after startup. Require successful results
  # and no new consent/publication. Do not scan absent command transcripts.
  # Fixture-owned sources, staged bytes while authorized, positive controls and
  # fixture-only journals containing inputs are excluded from searches of product
  # persistence; actual Engine API captures and product state are never excluded.
  # Workload transport carries only hashes in these cooperative probes. Failure
  # messages identify the leaking surface, never print markers or full records.
  #
  # @engine means guarded Linux amd64 native Docker CI ONLY, using the cached
  # image and non-root host UID/GID. Native fixture: one private 0700 root under
  # /var/tmp, as slice-29's credential fixture uses, holds the checkout, the
  # selected XDG_STATE_HOME, the source directory and the account home that the
  # existing engine probe assembly receives as SLICE_21_ACCOUNT_HOME. Only that
  # seam relocates the fixed <account home>/.local/state/itos-container boundary;
  # a private HOME or XDG_STATE_HOME does not, and the runner's real account
  # state is never used. Before any product command the Given independently
  # verifies, by its own statfs, statx(STATX_MNT_ID) and mountinfo parse and
  # never the product observer, for the source, checkout, selected state root,
  # fixed account state root and every ancestor of each: ext4, btrfs or xfs; a
  # mount ID naming exactly one row with a path root; no row of any other type
  # at, below or covering those four paths; every ancestor owned by root or the
  # host UID and not group/other-writable unless root-owned sticky; and /dev/shm
  # a root-owned sticky tmpfs. A failed verification fails that Given at its own
  # step (T-93), naming only path, type and UID: a fixture blocker, never red
  # evidence. The three types are required so doctor reports the source ready
  # with no credential.filesystem warning (decision 0041); the list is never
  # widened to admit a runner. Each @engine When then runs JSON doctor on every
  # fixture checkout before run. Doctor's readiness passes today, so it proves
  # the fixture clears shared readiness and an unrelated readiness refusal
  # cannot stand in for the credential red.
  #
  # Shard placement: T-77 put the whole file in the egress shard (ci.yml's egress
  # include and egressShardFiles); it is no longer pending once on the tree. Keep
  # four shards, whole files, the 180-second warning target and the 600-second
  # hang guard. Red dispatch and activation must each show the egress shard
  # selecting exactly this file's @engine rows (08 to 10: 3, 2 and 1 rows; with
  # T-96's 11 and 12: 3, 2, 1, 2 and 2) and no other shard selecting any.
  #
  # Helpers built by the harness run only inside disposable workers. No real
  # service/credential, pull/build, fallback image or agent Docker access. The
  # allowlist row reuses slice-27's isolated fake endpoint and positive controls.
  # Audit product effects before bounded identity-checked harness cleanup; that
  # cleanup is never evidence of product teardown. No credential bytes are
  # deliberately written into the checkout, even for a negative-control probe.
  #
  # A Given or When that cannot finish its own setup or action (a fixture,
  # barrier, readiness wait, timeout or harness engine call that fails) returns
  # that error at its own step (T-93). A When keeps for Then only what the
  # product was observed to do: exits, streams, probe reports, records and
  # engine observations, an early refusal included. Commit missing steps red
  # first with @wip retained; use only coordinator-dispatched CI for engine
  # red/green evidence. Today run refuses version 3 with policy.version at
  # /version, exit 2, before any engine contact, while doctor and approve accept
  # it, so 08 to 12's first Then, the fixture and doctor control, passes today
  # and they fail at the next Then. These are expected failures, not executed
  # evidence. No local mutation or whole-features race run. The implementer may
  # commit freely in its own workspace; the host makes the landing commits and
  # handles itos, submission, publication and review.

  # Slice-62: run admits no-grant and Claude-only version 3, rechecks the source
  # after engine inspection, and stages the checked inode as the read-only token
  # file, or it starts nothing. It owns the local rows 01 to 07 and 15. It does
  # not own 08 to 10 (native, @slice-31, turned green by slice-63), 11 and 12
  # (T-96, then slice-64), 13 (run help, slice-63) or 14 (status staging line,
  # slice-64); 13 and 14 are not in this file and this slice adds neither. Extra
  # authorities: decision 0028 (run wiring) and STANDING.md:120-122, whose
  # "version 3 stays gated until credential delivery lands" this slice meets for
  # Claude alone; STANDING.md is the person's and is not edited.
  #
  # Rule 1, the gate. Run keeps its policy.version refusal at /version, exit 2,
  # with today's message and fix (the fix names doctor --policy-only and doctor
  # --credentials-only), before the manifest, any source, the engine or protected
  # state, only for a valid version 3 whose credentials list names github-token,
  # alone or beside claude-token. A version 3 with no credentials member, or
  # whose one grant is claude-token, passes the gate. Invalid version 3 still
  # reports its own policy problems first. Every version 1 and 2 path is
  # unchanged. The readiness Inspector keeps AllowVersion3 for doctor and
  # approve and gains a second field, set by approvalServices for run alone,
  # that admits such a version 3 past the version gate and turns on the root
  # length check and both source observations exactly as AllowVersion3 does.
  # Setting AllowVersion3 for run is wrong: it would also open the
  # home.harness gate, which stays keyed on AllowVersion3 alone and still
  # applies to run. So a version 3 that passes the version gate and sets
  # home.harness now reports policy.home_harness at /home/harness, exit 2, as
  # version 1 and 2 do, while one naming github-token still reports
  # policy.version first.
  #
  # Rule 2, inspection and located refusals. Past the gate run inspects exactly
  # as doctor does through the shared inspector (readiness domain
  # InspectBeforeEngine): checkout pin, policy, credential boundary, a first
  # source observation, manifest, checkout inspection, the approval comparison
  # at the local checkpoint before Engine.Open, engine inspection, then a second
  # source observation after engine inspection. A version-3 approval mismatch
  # gives today's run.approval-changed, exit 1, naming "itos container approve"
  # and the differing pointers, before any engine connection. A source refusal in
  # either observation goes through run's existing prerequisite presentation
  # with readiness port CredentialDiagnostic's rule, exit, message and fix, as
  # one standard-error line of the form
  #   <rule> "itos-container.yaml/credentials/<i>/source": <message>; <fix>
  # where <i> is the grant's written index. That table is authoritative:
  #   credential.missing      3  Credential source is absent; provide the requested source at a safe host path
  #   credential.unavailable  3  Credential metadata or exclusion evidence is unavailable; provide complete stable source, checkout and mount metadata
  #   credential.mount_id     3  Credential mount identity STATX_MNT_ID is unavailable; use a host kernel that exposes STATX_MNT_ID for every source and protected boundary
  #   credential.symlink      1  Credential path contains a symbolic link; use a source with no symbolic link in any path component
  #   credential.ancestor     1  Credential ancestor is unsafe; use root- or host-owned ancestors without group or other write permissions
  #   credential.location     1  Credential source is exposed in a protected tree; use an independent source outside checkout and protected state
  #   credential.regular      1  Credential source is not a regular file; provide a private regular file
  #   credential.owner        1  Credential source belongs to another user; use a file owned by the effective host user
  #   credential.permissions  1  Credential source permissions expose it to another user; remove every group and other permission bit
  #   credential.links        1  Credential source has another filesystem link; provide an independent file with exactly one link
  #   credential.size         1  Credential source size is outside the supported bounds; provide a file of 1 through 65536 bytes
  #   credential.duplicate    1  Credential source repeats an earlier inode; use independent files for each credential kind
  # In the scenarios "at /credentials/0/source" names that pointer; the line
  # shows it after "itos-container.yaml". Either refusal publishes no snapshot,
  # intent, session, staging directory or worker and reads no source data. The
  # first makes no engine connection; the second has made only readiness's
  # inspection requests. Run's JSON refusal (run.json-unsupported) is unchanged,
  # so every run row is plain.
  #
  # Rule 3, the checked inode. After the second source observation, once the
  # matching view is frozen and before the snapshot is published, run captures
  # each approved source by a full walk (session disk CheckedSources.Revalidate
  # over the CredentialFS readiness observed through) and keeps those
  # descriptors open until staging returns. The capture seam, all new:
  # - session port CredentialCapture, Capture(ctx, []approval.CredentialGrant,
  #   device, inode string) (CredentialSources, Outcome). Device and inode are
  #   the policy pin's root identity, which the caller supplies.
  # - session disk SourceCapture{FS, Input}: it converts the grants to
  #   CheckedSources.Grants, builds CheckedSources over FS with the input its
  #   Input function completes from the given device and inode, and calls
  #   Revalidate once, which is that instance's first capture. It returns
  #   Revalidate's outcome, or credential-unavailable when Input cannot
  #   complete the input, including when device or inode is empty.
  # - session domain Runner gains a Capture field and a pointer-receiver
  #   Admit(ctx, grants, device, inode) Outcome. With no claude-token grant it
  #   leaves Sources nil and returns "", so no-grant runs still pass
  #   session/domain/credentials.go's empty-kinds check. With one, it sets
  #   Sources to the captured instance, or returns credential-refused when
  #   Capture is nil.
  # - run port Admission, Admit(ctx, []approval.CredentialGrant, device, inode
  #   string) session.Outcome. Run domain gains PreflightAdmitted(ctx, approval,
  #   admission, snapshots): PreflightContext with one step between Freeze and
  #   Publish. When admission is not nil it passes the view's effective policy
  #   credentials as {kind, source}, plus the Device and Inode of the view's
  #   Inspection.Checkout (empty when that is nil). That is the root identity
  #   Checkout.Inspect returned from the pin's own root stat, the same one
  #   PinnedIdentity gave readiness's two observations, so readiness and the
  #   capture prove one identity. The pin itself is closed by then
  #   (InspectBeforeEngine defers Checkout.Close), so nothing asks it again. A
  #   nonempty outcome returns a capture
  #   refusal carrying it, which run's Classify presents as rule 6's
  #   run.credential-refused or run.credential-unavailable, and no snapshot is
  #   published. PreflightContext(ctx, a, s) is PreflightAdmitted with no
  #   admission and is otherwise unchanged. Run's command passes its Runner as
  #   the admission when the Runner implements Admission, which is why main.go
  #   assigns &runner. Descriptors captured before a later refusal are
  #   released when the process exits.
  # The identity compared is readiness port CredentialNode: device, inode, link
  # count, owner UID, mode and size; mtime and ctime are not compared. Staging
  # walks the approved path again and refuses with run.credential-refused
  # (rule 6) when either the new walk fails or its node, or the retained
  # descriptor's node, differs from the captured one in any of those six. It
  # then copies from the retained descriptor, never from the path. A rewrite
  # that keeps all six (same length, in place) is not a change: the copy holds
  # the bytes one read returns at copy time, as decision 0035 makes in-place
  # rotation no approval change. After the snapshot exists run reads no policy,
  # manifest or active approval again; the frozen selection alone decides what
  # is delivered.
  #
  # Rule 4, delivery is T-48's built seam, only now reachable. Its kinds come
  # from the frozen record, and no other code sets them: session codec's
  # binding() (internal/engine/session/codec/json.go), which Frozen and
  # Snapshot both use, sets Binding.StagingKinds.Claude when the frozen
  # settings' credentials hold a claude-token grant, and StagingKinds.GitHub
  # for a github-token grant, which run never reaches past rule 1. So the
  # prepared intent, the registered session and recovery's
  # Record.ValidCredentials all see the same kinds, and those kinds equal the
  # captured CheckedSources' Kinds(). Every no-grant, version 1 and version 2
  # binding keeps empty kinds. Record.ValidCredentials is unchanged: a schema
  # 1 to 3 record beside nonempty kinds stays valid only at stage "reserved"
  # or "cancelled", the stages a grant-bearing run reaches before its schema-4
  # staging intent. No production run wrote a grant-bearing record before
  # this slice, because run refused every version 3, but landed test fixtures
  # pair a grant-bearing snapshot with a schema 1 or 2 record at stage
  # "intent" or "absent"; those now decode as Invalid and are re-seeded as the
  # supersession list below states. The session intent first records schema 4 credentials {directory
  # "/dev/shm/itos-container-<32 lowercase hex>", stage "intent", kinds claude}.
  # The disk stager makes that directory 0700 for the host UID and publishes its
  # identity (stage "owned"), creates claude-token there with O_EXCL as 0400 for
  # the host UID with one link, publishes its identity, then writes the bytes of
  # one read of /proc/self/fd/<n>, 1 to 65536 bytes, untrimmed. The worker create
  # requests exactly one credential mount: Type bind, Source
  # "<directory>/claude-token", Target
  # "/run/itos-container/credentials/claude-token", ReadOnly true, and no bind,
  # volume, tmpfs or image options or consistency. No other mount of any
  # container names the source, its directory or the staging directory, and no
  # Env, Cmd, Entrypoint, label or other Engine API body carries source bytes.
  # The worker's inspection must show that bind exactly before start, else
  # run.isolation-unverified, exit 1, with no start. The existing post-start
  # unlink, owned teardown and exit rules then apply; the intent's credentials
  # stage ends "absent", and run returns the observed workload exit.
  #
  # Rule 5, filesystem warnings (decision 0041, slice-61 rules 3, 5 and 7). Run
  # passes the preflight's Durable to the session store unchanged, so its first
  # intent carries the second observation's warnings as top-level
  # "credential_warnings": [{"rule":"credential.filesystem","path":P,
  # "filesystem":F}, ...] (1 to 8, sorted by P then F) and, beside exactly 8,
  # "credential_warnings_omitted": n, and keeps both byte for byte in every later
  # save. P is the detected row's decoded mount point, so a source that is
  # itself a mount gives its own path. A warning never refuses run; run prints
  # no warning line of its own, and status shows them as ID-CREDAPPROVAL-37
  # proves. Any independent refusal, credential.location included, still
  # applies beside a warning.
  #
  # Rule 6, two new run rules. Session outcomes credential-refused and
  # credential-unavailable are classified by run's command (internal/slices/
  # run/command Classify) as follows; when owned cleanup is not confirmed the
  # existing run.cleanup-<cause> rules apply instead, unchanged.
  #   run.credential-refused, exit 1. Message "run.credential-refused <Q(ref)>:
  #   the approved credential source changed or could not be copied after
  #   inspection; no workload was started", fix "Check the credential source
  #   with itos container doctor, then run again."
  #   run.credential-unavailable, exit 75. Message "run.credential-unavailable
  #   <Q(ref)>: memory-backed credential staging under /dev/shm was unavailable or
  #   incomplete; no workload was started", fix "Retry the run; /dev/shm must be
  #   a writable tmpfs."
  # <Q(ref)> is the reference run's classifier already quotes. Neither names a
  # source path, a staging path or any byte of a source. The disk stager
  # (internal/engine/session/disk/credentials.go) already decides the outcome:
  # refused for a denied reopen of /proc/self/fd/<n>, a node differing from the
  # checked one, a short read, a node change after the full read, a wrong owner
  # or mode on the staging directory or file, or an existing name; unavailable
  # for a /dev/shm that is absent or not tmpfs, a cancelled context and a short
  # or failed write. Run help is not changed here (CREDRUN-13, slice-63); its
  # existing exit 1 and 75 lines already cover these classes.
  #
  # Fixtures and shorthands.
  # - "a local Claude run checkout with private synthetic sources requesting
  #   R on N" builds "a credential approval checkout with private synthetic
  #   sources" (credential_approval_steps_test.go) inside one private 0700 root
  #   under /var/tmp, holding the checkout, XDG_STATE_HOME, the source directory
  #   and the account home given through SLICE_21_ACCOUNT_HOME, then applies
  #   "the credential approval request is R on N". It rewrites claude-a as its
  #   marker followed by two newlines, 0600, one link. It reuses T-95's own
  #   filesystem verification (credential_run_filesystem_test.go) for those four
  #   paths and their ancestors, and requires /dev/shm to be a root-owned sticky
  #   tmpfs; a failure there fails this Given at its own step, naming only path,
  #   type and UID, as a fixture blocker and never as red evidence. Its engine is
  #   the checkout's local Engine API, completing owned foreground runs as the
  #   local owned foreground Engine API fixture does (ID-EGRESS-03) for offline
  #   and as the egress-capable local Engine API fixture does (ID-EGRESS-02) for
  #   allowlist, extended to accept, record and echo the credential bind in the
  #   worker's inspection. Every step defined over the approval checkout applies
  #   unchanged.
  # - Requests, as credentialApprovalRequest defines them: "none" writes
  #   version 3 with no credentials member; "claude" is [claude-token from
  #   claude-a]; "github" is [github-token from github-a]; "both" is
  #   [github-token from github-a, claude-token from claude-a]; "repointed
  #   claude" is [claude-token from claude-b]. Each is version 3 and offline or
  #   the allowlist "api.example.com registry.example.org".
  # - "the local Claude workload with exit E": run -- fixture-workload, with the
  #   local Engine API's wait answering exit E. When the worker's start is
  #   requested, the fixture (never the product) stats and reads the file at
  #   the bind's Source and records its SHA-256, mode, owner, links and inode
  #   and its directory's mode and owner; that read is the only access to
  #   staged bytes and is excluded from every scan.
  # - "the Claude source is rebuilt with credential layout L" applies slice-29's
  #   layout vocabulary (credentials_source_layout_test.go) to claude-a's name in
  #   this fixture's source directory, checkout and selected state, and points
  #   the request's claude-token at the result, before the seeded approval:
  #   absent leaf (the path names nothing), leaf symlink to private source,
  #   world-readable regular file (0644), private regular file of zero bytes,
  #   private source with a hard link outside checkout (a second link in the
  #   source directory), private file below protected state
  #   (<XDG_STATE_HOME>/itos-container/private/claude-a) and private file below
  #   checkout hidden folder (<checkout>/.hidden/claude-a).
  # - "the local Claude run detectors have independent positive controls"
  #   reuses T-95's marker detectors (raw marker and base64 at all three
  #   offsets) with their positive-control files, T-95's inotify checkout
  #   observer with its calibrated policy-edit bracket, and slice-30's source
  #   data-access observer, each proven by its own control before the When.
  #   Scans cover every Engine API request and response the local API saw
  #   (paths, headers, bodies, error bodies), run, doctor and status output,
  #   approval, snapshot, intent, session and recovery records, and every file
  #   under the checkout and state roots. Sources, the fixture's staged-file
  #   read and the controls are excluded.
  # - Barriers. The image-inspection pause is ID-CREDAPPROVAL-13's: the local
  #   API holds run's first image inspection, which readiness makes after the
  #   first source observation and before the second, while the fixture applies
  #   its change, then releases it. The post-snapshot barrier holds the first
  #   Engine API request run sends after its protected snapshot exists, checks
  #   then that the snapshot exists, and records the names of the
  #   /dev/shm/itos-container-* entries present at that moment. After the run,
  #   the Then reads the staging directory named in this run's own session
  #   intent (its schema-4 credentials directory, recorded at stage "intent"
  #   before any staging) and requires that name was absent from the recorded
  #   listing. Entries of other rows or other runs on the host never decide
  #   the row; an intent with no credentials directory fails it. A run that
  #   exits before reaching
  #   its pause or barrier is kept by the When as an observed early refusal, so
  #   the first Then that needs the barrier fails, never the When.
  # - Source edits: "rewrite in place keeping its length" opens the file once
  #   O_WRONLY without truncation and writes a fresh marker with the same final
  #   newlines; "to another length" does the same and then appends one byte;
  #   "a valid new inode" writes a fresh 0600 file beside it and renames it over
  #   the source; "a second link outside the checkout" links it into the
  #   source directory; "make it group-readable" chmods 0640; "a symbolic link
  #   to a private file" renames a symlink to a fresh private file over it;
  #   "remove it" unlinks it. The policy row is one of the three bracketed
  #   checkout edits above: one rename of a staged file requesting no
  #   credentials over the checkout's itos-container.yaml.
  # - "the run delivery contract" extends TestCredentialAdmissionProcess's
  #   "preflight" route (the one ID-CREDAPPROVAL-36 uses, with the admission
  #   observation fixture's raw ext4 observation of /vault/claude-a) with a
  #   "run" route. The route uses only functions and fields the base tree
  #   has, so the red step commit compiles. In this order it:
  #   1. calls approvalServices("run", ...) and takes its
  #      inspection.Readiness. It replaces the Inspector's Checkout (the pin
  #      fake), Policy (yaml Source over the policy fake), Files (the
  #      manifest fake), Engine (the readiness engine fake) and Sources
  #      (readiness source Credentials whose FS is the raw fake, wrapped so
  #      ReadPath gives /proc/self/fd/<n> for a retained handle, with the pin
  #      fake as Checkout, the account fake as Account and the preflight
  #      route's CredentialInput), and the Readiness's Input (the preflight
  #      route's), and stores the Readiness back in the service.
  #      AllowVersion3, rule 1's run field, Names, Parser, References,
  #      Digests, Executables and ProxyImage stay as production set them.
  #   2. calls sessionServices(service) while service.Store is still the
  #      production approvaldisk.Store it type-asserts (construction opens
  #      nothing). The Runner's Capture, StagingEntropy and Entropy stay as
  #      production set them, so Capture walks step 1's FS.
  #   3. replaces the Runner's Store (session porttest's memory Store with the
  #      real session codec), Registry (session porttest Registry), Engine
  #      (session porttest RunEngine), Workspace (session porttest
  #      Workspace), Refusals (session porttest RefusalLog), Homes (nil; the
  #      fixture requests no home) and Credentials (session porttest
  #      CredentialStager holding the source's bytes under its checked read
  #      path).
  #   4. replaces service.Store with approval porttest's Store holding the
  #      seeded matching record and service.Host with the preflight route's
  #      Host fake. It then builds run's CLI as main.go's run case does:
  #      Approval is approval domain Preflight{Service, Local: step 1's
  #      Readiness, Canonical}, Snapshots is approval porttest Snapshots,
  #      Runner is &runner, Context is background and argv is
  #      "-- fixture-workload". The UI's Classify is run's Classify. Then it
  #      calls Run.
  #   So production supplies the gate value, inspection, preflight, the
  #   capture, the Runner's domain, CheckedSources, and run's classifier and
  #   presentation. On the base tree the same route stops at policy.version,
  #   exit 2. One request is one run: the process assembles steps 1 to 4 once
  #   and calls Run once. A row's control and its varied or faulted run are two
  #   processes, each with its own input and output files and freshly
  #   assembled services, so no Runner, and no Sources an earlier Admit set,
  #   carries over. The route repeats the fixture's mount-table pair once per
  #   walk its run can make (two readiness observations, the capture and the
  #   stager's re-walk), so no run runs out of tables. In
  #   CREDRUN-15's protected-location run, the varied mount row keeps its
  #   placement: "source" moves with the source to its new path below the
  #   state, and "selected state root" stays at /state. A fault is the
  #   stager's Fault field: "read" for a denied source open, "short read",
  #   a new "size change" (refused after a full read, before any staged file),
  #   "non-tmpfs" and "short write". A bind defect is an After hook on the
  #   RunEngine's "verify" event, which fires after CreateRun has stored the
  #   created resource and before VerifyRun reads it
  #   (internal/engine/session/port/porttest/run.go); the hook edits that
  #   worker's entry in RunEngine.Resources: CredentialExact false for a
  #   writable bind, the claude mount's Source set to the source path, or its
  #   Target set to /run/itos-container/credentials/other. "The fault was
  #   applied" for these rows means the hook ran and the stored entry differed
  #   from the requested mount when VerifyRun read it. The hook edits
  #   Resources without RunEngine's unexported lock. That is safe because
  #   nothing else touches Resources during verify and the route runs one run
  #   at a time. Each row first runs the unchanged contract as its control.
  #   Apart from its input and output files and the assembly's own
  #   working-directory and executable lookups, the route touches no host
  #   file, socket or engine.
  #
  # Architecture. Run stays a thin slice. Only cmd assembles. sessionServices
  # reads service.Readiness when it is called and sets the Runner's Capture to
  # session disk SourceCapture over the readiness inspector's own Sources value
  # (readiness source Credentials). Its FS is that value's FS, the same
  # CredentialFS instance readiness observes through. Its Input completes that
  # value's CredentialInput from the device and inode Admit passes, as
  # PolicyDevice and PolicyInode, then AccountInput from its Account. It never
  # calls a fresh PinnedIdentity, because the pin is closed by then. It does
  # this through a method readiness source gains, taking device and inode,
  # which Inspect itself then calls with PinnedIdentity's result, so the two
  # complete the input the same way. sessionServices also sets
  # Credentials to session disk Credentials{OS: runtime.GOOS} and
  # StagingEntropy to session entropy Random, and gives Recovery the same
  # stager. Sources is never assembled: only Admit sets it, per run, for a
  # frozen claude-token grant, so version 1, version 2 and no-grant runs keep
  # a nil Sources. No slice imports another, and no dependency is added.
  #
  # Supersession in the feat commit, explained in its body:
  # - credentials-policy.feature ID-CREDENTIALS-13 becomes "valid version 3
  #   naming a GitHub token remains gated from run": its source table's kind
  #   becomes github-token, the "none" row is deleted, every step stays.
  # - credentials-approval.feature ID-CREDAPPROVAL-17 loses its "claude |
  #   offline" row and becomes "An approved credential profile naming a GitHub
  #   token still cannot deliver anything in this increment"; its comment
  #   "Public run stays closed" becomes "Public run stays closed to GitHub
  #   grants". Its header paragraph "Run keeps slice-29's early policy.version
  #   gate for ALL version 3 requests" and ID-CREDAPPROVAL-36's comment "Public
  #   run on main still refuses version 3" are reworded to rule 1.
  # - Approval review and plain approve print "Credential delivery is not
  #   available in this increment; run still refuses version 3 before manifest,
  #   engine or host state access." only when the effective settings grant
  #   github-token, not for every version 3. The disclosure step definitions in
  #   credential_approval_native_test.go (lines 119, 126 and 128 today) pass
  #   that condition as credentialApprovalDisclosure's warning flag instead of
  #   true. With the flag false, credentialApprovalDisclosure
  #   (credential_approval_native_helpers_test.go) also fails when that line
  #   appears anywhere in the text. credentialApprovalDescribe's no-grant
  #   branch (credential_approval_native_helpers_test.go) fails the same way
  #   when that line appears, so a no-grant version-3 approve that still prints
  #   it fails. credentials-approval.feature's header line
  #   "Approval review/status then says:" (line 149 today) gains "when the
  #   request names a GitHub token". Approve help's prospective limits
  #   paragraph is unchanged here.
  # - harness-home.feature's run-order comment "(a version 3 file reports
  #   policy.version at /version, exit 2, with or without the harness)" (lines
  #   822-823 today) becomes "(a version 3 file naming github-token reports
  #   policy.version at /version, exit 2, with or without the harness; any
  #   other valid version 3 with the harness reaches the Codex gate)", as
  #   rule 1 states.
  # - Rule 4's kinds make every landed fixture that pairs a claude-token or
  #   github-token snapshot with a schema 1 to 3 intent past "reserved",
  #   decoded through the real session codec, Invalid. Each is re-seeded as a
  #   record the product itself writes, and no scenario text, Then or
  #   ValidCredentials changes. A schema-4 re-seed is not used: it needs an
  #   anchor, and status would then observe staging and the anchor volume,
  #   which these rows never exercised.
  #   - The Given "an independently seeded stopped credential session on N
  #     with both frozen grants" (credentialApprovalSession, used by
  #     ID-CREDAPPROVAL-21, 22, 37 and 38): after recoverySeed writes its
  #     stopped record and the snapshot is replaced, it rewrites the seeded
  #     intent's stage to "cancelled" and container_id to "", with schema and
  #     every other member unchanged, then captures (recoveryCapture). The
  #     recovery record stays "stopped". That is a grant-bearing run cancelled
  #     before create, which ValidCredentials accepts. Status proves worker
  #     absence from the validated no-create record and still reports the
  #     session's fingerprint, frozen grants and warnings, with cleanup
  #     complete and no engine call; no row asserts an engine call.
  #     ID-CREDAPPROVAL-22's second status still refuses at the snapshot
  #     decode, its own reason.
  #   - TestCredentialWarningsThroughStatus (cmd/itos-container/
  #     credential_warning_status_test.go) seeds its intent the same way:
  #     stage "cancelled", empty container ID.
  #   - ID-CREDAPPROVAL-36's credentialWarningIntent (cmd/itos-container/
  #     credential_warning_contract_test.go) publishes with Store.Prepare
  #     instead of Store.New, as run's registered path does. Its next valid
  #     save is the prepared record at stage "cancelled" with no container
  #     ID. Each refused save is that cancelled record with only its warnings
  #     added, changed or dropped, so the warnings alone make it refused.
  #     credentials-approval.feature's comment on that route ("Store.New",
  #     "intent to owned, with a full container ID") is reworded to match.
  #   - TestSessionStoreCredentialWarningPublication's "new with warning" and
  #     "new without warnings" cases (cmd/itos-container/session_store_test.go)
  #     now expect New to return Invalid and leave no bytes at that reference,
  #     because a schema-1 "intent" record cannot carry claude kinds. The two
  #     Prepare cases still prove both stores copy the list, since New and
  #     Prepare share newIntent. credentials-approval.feature's comment on
  #     that test ("four publications", "New and Prepare") is reworded to
  #     match.
  #   Any further fixture of this shape that fails on the feat commit is
  #   re-seeded the same way and named in the commit body.
  # - This file's "Today run refuses version 3 ..." sentence above moves to the
  #   past tense, as true before slice-62.
  #
  # Red first. The step commit keeps every row @wip; 01 to 05 and 07 run
  # locally on Linux amd64 with @wip removed temporarily, and 06 and 15 run on
  # any host. Each fails today because run refuses every valid version 3 with
  # policy.version at /version, exit 2, before any engine contact: 01 at its
  # exit Then, 02 and 07 at their first-run Then, 03 at its located-rule Then,
  # 04 at its source-problem Then, 05 at its barrier Then, and 06 and 15 at
  # their first Then (rule and exit, and the varied run reaching start). The
  # When of every row completes and keeps the early refusal it observed.
  # A host whose /var/tmp ancestors fail the Given's verification (see
  # p2-repair-platform-ci-fixtures) blocks local rows at that Given; that is a
  # fixture blocker, and CI's Linux job then supplies the evidence.

  # Delivery acceptance on the local Engine API. The fixture reads the bind
  # source when start is requested, so a missing, partial or trimmed copy fails.
  @wip @slice-62 @ID-CREDRUN-01 @local-engine-fixture @linux
  Scenario Outline: An approved version-3 Claude request runs with one read-only staged copy of the checked source
    Given a local Claude run checkout with private synthetic sources requesting "claude" on "<network>"
    And a seeded matching approval at generation "3"
    And the local Claude run detectors have independent positive controls
    When the product runs the local Claude workload with exit <exit>
    Then run returned the workload exit <exit> after confirmed removal of the worker, the staging directory and every other owned resource
    And the worker create requested exactly one read-only bind of the staged claude-token file at the fixed Claude target and no container names the source or staging path in any other mount
    And at start the staged file held exactly the source bytes including both final newlines as a 0400 one-link host-UID file in a 0700 host-UID directory whose identities the session intent recorded
    And no Engine API exchange, controller-set environment, argv or label carries the raw marker or any base64-offset encoding
    And no run output, approval, snapshot, intent, session record or checkout or state file carries the raw marker or any base64-offset encoding
    And the session intent ends with its credential staging absent and neither credential warning member
    And status JSON lists the completed session with exactly the approved claude-token grant
    And the checkout observer saw no product write and the source and active approval are unchanged

    Examples:
      | network   | exit |
      | offline   | 0    |
      | offline   | 17   |
      | allowlist | 0    |

  # The first run proves the gate lifted for Claude; each gated request then has
  # its own matching approval, so only rule 1 can refuse it.
  @wip @slice-62 @ID-CREDRUN-02 @local-engine-fixture @linux
  Scenario Outline: A request naming a GitHub token keeps run's version-3 gate after a Claude run succeeds
    Given a local Claude run checkout with private synthetic sources requesting "claude" on "<network>"
    And a seeded matching approval at generation "2"
    When the product runs the local Claude workload with exit 0 then the request becomes "<gated>" on "<network>" with its own seeded matching approval and run is invoked again
    Then the first run returned exit 0 after delivering one staged Claude copy and confirmed owned cleanup
    And the second run reports exactly "policy.version" at "/version" with exit 2 and its fix names doctor --policy-only and doctor --credentials-only
    And the second run opened no manifest, source data, engine connection or protected state and published no snapshot, intent, session, staging or worker
    And the active approval bytes and generation are unchanged

    Examples:
      | network   | gated  |
      | offline   | github |
      | offline   | both   |
      | allowlist | both   |

  # Rule 2's first observation on real layouts. The location rows are the
  # independently observed prohibited locations decision 0041 keeps refusing.
  @wip @slice-62 @ID-CREDRUN-03 @local-engine-fixture @linux
  Scenario Outline: An unsafe Claude source refuses run with its located diagnostic before the engine
    Given a local Claude run checkout with private synthetic sources requesting "claude" on "offline"
    And the Claude source is rebuilt with credential layout "<layout>"
    And a seeded matching approval at generation "4"
    And the local Claude run detectors have independent positive controls
    When itos-container runs with "run -- credential-fixture-never-executed"
    Then run reports exactly "<rule>" at "/credentials/0/source" with exit <exit> and that rule's message and fix
    And run makes no engine connection and publishes no approval snapshot or session
    And run created no session intent, staging directory or worker
    And the product opens and reads no credential source data
    And the active approval bytes and generation are unchanged

    Examples:
      | layout                                           | rule                   | exit |
      | absent leaf                                      | credential.missing     | 3    |
      | leaf symlink to private source                   | credential.symlink     | 1    |
      | world-readable regular file                      | credential.permissions | 1    |
      | private regular file of zero bytes               | credential.size        | 1    |
      | private source with a hard link outside checkout | credential.links       | 1    |
      | private file below protected state               | credential.location    | 1    |
      | private file below checkout hidden folder        | credential.location    | 1    |

  # Decision 0041 moved slice-31's tmpfs and nfs4 rows of 03 here: through the
  # run delivery contract's raw observation they now warn and run proceeds,
  # while the same filesystem with the source below protected state refuses.
  @wip @slice-62 @ID-CREDRUN-15
  Scenario Outline: A Claude run whose filesystem only warns proceeds and records the warning, while a protected location still refuses
    Given a credential admission observation fixture requesting "claude" with independent matching policy and source-checkout pins
    When the run delivery contract runs the approved claude grant with ext4 then "<filesystem>" at "<placement>" in the "<observation>" mount observation, then again with that filesystem and the source below the selected protected state
    Then the varied run reached worker start with one staged Claude copy and returned exit 0 after confirmed owned cleanup
    And its first session intent and every later save carry exactly the credential warnings "<path> on <filesystem>" and no omitted count member
    And the ext4 control run also returned exit 0 and its intent has neither credential warning member
    And the protected-location run reports exactly "credential.location" at "/credentials/0/source" with exit 1 and requested no staging or worker
    And the run delivery contract read source bytes only through the stager's checked read path

    Examples:
      | filesystem | placement           | observation | path            |
      | tmpfs      | source              | first       | /vault/claude-a |
      | nfs4       | selected state root | final       | /state          |

  # Rule 2's second observation. A premature gate exits before the pause; the
  # When keeps that, and the source-problem Then fails.
  @wip @slice-62 @ID-CREDRUN-04 @local-engine-fixture @linux
  Scenario Outline: A Claude source that becomes unsafe during engine inspection refuses run before the snapshot
    Given a local Claude run checkout with private synthetic sources requesting "claude" on "offline"
    And a seeded matching approval at generation "5"
    And the local Claude run detectors have independent positive controls
    When the product runs the local Claude workload with exit 0 through a paused image inspection, then runs again while the fixture applies "<change>" to the Claude source during that pause
    Then the second run reports exactly "<rule>" at "/credentials/0/source" with exit <exit> and that rule's message and fix
    And the fixture applied its change while the second run's first image inspection was held and released it afterward
    And the second run made only readiness inspection requests, read no source data and published no snapshot, intent, session, staging or worker
    And the paused control run returned exit 0 after delivering one staged Claude copy and confirmed owned cleanup
    And the active approval bytes and generation are unchanged

    Examples:
      | change                                            | rule                   | exit |
      | make it group-readable                            | credential.permissions | 1    |
      | replace it with a symbolic link to a private file | credential.symlink     | 1    |
      | add a second link outside the checkout            | credential.links       | 1    |
      | remove it                                         | credential.missing     | 3    |

  # Rules 3 and 5's frozen selection. The policy row is the bracketed checkout
  # edit; the same-length row shows in-place rotation is no change of identity.
  @wip @slice-62 @ID-CREDRUN-05 @local-engine-fixture @linux
  Scenario Outline: After the snapshot, only the frozen grant and the checked inode decide what run stages
    Given a local Claude run checkout with private synthetic sources requesting "claude" on "offline"
    And a seeded matching approval at generation "6"
    And the local Claude run detectors have independent positive controls
    When the product runs the local Claude workload with exit 0 while the fixture applies "<edit>" at run's post-snapshot barrier
    Then the run reached its post-snapshot barrier before the staging directory its own intent names existed and the fixture applied its edit there
    And the held run's result is "<result>"
    And a worker was started only when the result stages a copy, and every owned resource and staging directory was removed
    And the run's snapshot holds the originally approved claude-token grant and the active approval bytes and generation are unchanged
    And no run output, approval, snapshot, intent, session record or checkout or state file carries the raw marker or any base64-offset encoding
    And the checkout observer saw no product write and no fixture event outside the policy edit's bracket

    Examples:
      | edit                                                  | result                                        |
      | replace the policy with one requesting no credentials | exit 0 with the original source bytes staged  |
      | rewrite the source in place keeping its length        | exit 0 with the rewritten source bytes staged |
      | rewrite the source in place to another length         | run.credential-refused with exit 1            |
      | replace the source with a valid new inode             | run.credential-refused with exit 1            |
      | add a second link to the source outside the checkout  | run.credential-refused with exit 1            |

  # Rule 6 and rule 4's inspected bind, through the run delivery contract; each
  # row's unchanged control runs first in the same fixture.
  @wip @slice-62 @ID-CREDRUN-06
  Scenario Outline: A staging or bind fault gives its own run rule and starts no workload
    Given a credential admission observation fixture requesting "claude" with independent matching policy and source-checkout pins
    When the run delivery contract runs the approved claude grant unchanged, then again with the fault "<fault>"
    Then the faulted run reports exactly "<rule>" with exit <exit>, with rule 6's message and fix for a credential rule, and names no source path, staging path or marker
    And the faulted run's fault was applied and no workload start was requested
    And the faulted run removed every staged file, the staging directory, any created worker and every other owned resource
    And the unchanged control run reached worker start and returned exit 0 after confirmed owned cleanup

    Examples:
      | fault                                        | rule                       | exit |
      | a denied source open                         | run.credential-refused     | 1    |
      | a short source read                          | run.credential-refused     | 1    |
      | a size change after a full read              | run.credential-refused     | 1    |
      | a non-tmpfs staging root                     | run.credential-unavailable | 75   |
      | a short staged write                         | run.credential-unavailable | 75   |
      | a writable credential bind                   | run.isolation-unverified   | 1    |
      | a credential bind naming the original source | run.isolation-unverified   | 1    |
      | a credential bind at another target          | run.isolation-unverified   | 1    |

  # Rule 1's no-grant version 3, then rule 2's approval comparison. Neither run
  # opens source data: the first names none, the second refuses before staging.
  @wip @slice-62 @ID-CREDRUN-07 @local-engine-fixture @linux
  Scenario: A no-grant version-3 run stages nothing, and adding a Claude grant needs a new approval
    Given a local Claude run checkout with private synthetic sources requesting "none" on "offline"
    And a seeded matching approval at generation "7"
    And the local Claude run detectors have independent positive controls
    When the product runs the local Claude workload with exit 0 then the request becomes "claude" on "offline" without a new approval and run is invoked again
    Then the first run returned exit 0 after confirmed owned cleanup with no credential mount, staging directory or credential record member
    And run refuses approval "changed" with exit 1 and names "itos container approve"
    And the run change diagnostic lists exactly "/credentials /profile"
    And the second run made no engine connection and published no snapshot, intent, session, staging or worker
    And the product opens and reads no credential source data
    And no run output, approval, snapshot, intent, session record or checkout or state file carries the raw marker or any base64-offset encoding
    And the active approval bytes and generation are unchanged

  # Real mount acceptance and cooperative provisioning absence, including a
  # nonempty ordinary refusal log in the allowlist row under q-56's limit.
  @wip @slice-31 @ID-CREDRUN-08 @engine @linux
  Scenario Outline: The approved workload alone reads a read-only staged Claude file
    Given a CI Claude checkout with a private synthetic source and matching "<network>" approval
    And the cooperative credential probe and every marker detector have independent positive controls
    When the product inspects with doctor and matching terminal approve then runs the credential probe through active status and workload exit <exit>
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Claude source ready
    And the worker reports the exact source hash including final newlines from the fixed Claude path as the non-root host UID
    And native inspection and worker probes show one read-only mode-0400 regular Claude file and all existing hardening
    And write attempts fail and the original host source its sibling and host staging directory cannot be opened from the worker
    And no controller-set environment or argv contains a token or automatically exports CLAUDE_CODE_OAUTH_TOKEN
    And its network evidence is "<network evidence>"
    And every specified cooperative provisioning surface contains neither the raw marker nor any base64-offset encoding
    And staged paths are absent after acknowledged startup while the worker can still read the copy
    And run returns the observed workload exit <exit> after confirmed removal of the worker staging and all other owned resources
    And the checkout source approval and unrelated resources are unchanged

    Examples:
      | network   | exit | network evidence                                                            |
      | offline   | 0    | network none with no proxy or refusal log                                   |
      | offline   | 17   | network none with no proxy or refusal log                                   |
      | allowlist | 0    | successful controlled TLS and an ordinary denied hostname in all log copies |

  @wip @slice-31 @ID-CREDRUN-09 @engine @linux
  Scenario Outline: A live worker keeps its copy and the next run reads the rotated source
    Given a CI Claude checkout with a private synthetic source and matching "offline" approval
    And a second distinct synthetic source value is reserved for rotation by "<rotation>"
    When the product inspects with JSON doctor then starts a waiting hash probe then the fixture rotates the source and releases a second read
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Claude source ready
    And both reads in that worker report the original hash and the source reports only the rotated value
    When that worker exits and the product runs a fresh hash probe without another approval
    Then the fresh worker reports the rotated hash through a newly staged Claude file
    And both runs keep the original approval fingerprint and generation without a consent prompt
    And both runs confirm complete owned cleanup and no cooperative provisioning leak

    Examples:
      | rotation                            |
      | rewriting the private file in place |
      | replacing it with a valid new inode |

  @wip @slice-31 @ID-CREDRUN-10 @engine @linux
  Scenario: One project's grant cannot supply another worker or a later no-grant run
    Given two independent CI Claude projects with distinct synthetic sources and separately matching approvals
    And a third independent approved version three project requests no credentials
    When the product inspects every project with JSON doctor then runs their probes concurrently and stops the first project while the other probes remain active
    Then the native fixture verification passed and JSON doctor reported every readiness check and each Claude source ready
    And each credential worker reports only its own source hash and cannot open the other project's source or staged path
    And the no-grant worker executes its probe and cannot open either token or the fixed Claude path
    And stopping the first project removes only its resources while the second still reads its original copy
    When the remaining probes finish and the fixture removes the first project's grant and independently seeds its matching no-grant approval
    And the product runs the no-grant token probe in the first project's same checkout and project identity
    Then that later run has a fresh session and its probe reports a nonce-bearing denial from the fixed Claude path
    And that later run executes without source reads staging credential mounts or residual token access
    And every run confirms its owned cleanup without modifying any original source or leaking a marker through provisioning
