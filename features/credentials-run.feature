@phase-1
Feature: Deliver the approved Claude token to one owned run
  Run copies the approved source's current bytes to a private read-only worker file.
  Approval binds the grant, not its contents. Provisioning exposes no token in
  configuration, records or diagnostics, and owned teardown removes the copy.

  # Authorities: charter milestone two step 2 and its "Settled by the person"
  # lines of 2026-11-30 (one delivery slice per harness, about ten scenarios,
  # every guard names what the hostile workload could do without it, the
  # slice-65 threat model and its accepted risks), docs/decisions/STANDING.md,
  # contract AC-02/03/22/23/28/29 and AC-36 as revised by q-56 (below), decisions
  # 0025, 0027, 0029, 0035 and 0041, docs/architecture.md "Slices" and arc42
  # "Credential run". q-52 is the settled rule that a credential grant is approved
  # only at a real terminal (STANDING.md:122). T-93's step rule is stated below
  # ("A Given or When that cannot finish ...").
  #
  # Ownership. slice-31 was dropped; slice-65 ("Run headless Claude Code with one
  # approved setup-token") takes its delivery rows 08 to 10, which T-95 landed
  # @wip with their native step definitions, and adds 15 to 18. T-96 (still in
  # progress) adds 11 and 12, controller-loss rows the charter's 2026-11-30 line
  # puts outside slice-65; they are not part of slice-65's acceptance. slice-31's
  # old local rows 01 to 07, 13 and 14 were dropped with it; their IDs stay unused.
  #
  # ===== Slice-65's rules =====
  #
  # Out of scope (charter, 2026-11-30): new host-side inode rechecks after engine
  # inspection, a tmpfs-only staging proof, controller-loss staging recovery,
  # directory and lock identity binding, alias and protected-tree inspections and
  # final host-source checks. What slice-29, slice-30 and T-48 already do there is
  # kept unchanged and gets no new row. Surviving mutants are reported, not
  # failed, under the person's decision of 2026-11-30 (T-100).
  #
  # Rule 1, run admits version 3. Today internal/engine/readiness/domain/inspect.go
  # refuses a valid version-3 policy for run with policy.version at /version, exit
  # 2, because cmd/itos-container/main.go sets Inspector.AllowVersion3 only for
  # doctor and approve. Run's assembly now sets AllowVersion3 too, so run gets the
  # same 4095-byte root bound, credential boundary and source metadata
  # observations as doctor and approve, and that policy.version refusal is gone.
  # A version-3 file with no grants runs exactly as the same version-2 file would.
  # The Codex home.harness gate for run stays (HomeHarnessGated, until slice-55).
  # That gate is keyed on !i.AllowVersion3 today (inspect.go:54), so setting
  # AllowVersion3 for run alone would lift it: its condition becomes i.Run, rule
  # 2's field, and the live ID-CODEXHOME-02 keeps passing unchanged.
  #
  # Rule 2, run refuses github-token. Inspector gains a field `Run bool`, set by
  # run's assembly only. With Run set and a valid policy, the refusal is placed
  # before the Codex gate (placement only: no row proves that order) and, as the
  # rows do prove, before any engine contact, a credentials entry of kind github-token
  # replaces the policy result with exactly one issue {Kind: policyport.CredentialKindGated, Path:
  # ["credentials", "<written index>", "kind"], Version: 3}, the same way
  # HomeHarnessGated replaces it today. CredentialKindGated is a new
  # policyport.Failure placed after HomeHarnessGated in
  # internal/engine/policy/port/source.go. Diagnostic
  # (internal/engine/policy/port/diagnostic.go) maps it to rule "credential_kind"
  # (printed policy.credential_kind), exit 2, file itos-container.yaml, message
  # "Credential kind is not accepted by this command yet", fix "remove the
  # github-token request to run; GitHub credentials stay on the host". No new
  # plumbing: run already wraps readiness policy issues in domain.Prerequisite,
  # which internal/slices/run/command/command.go prints through
  # approvalport.Problems as one stderr line per problem, so run's stderr is
  # exactly this line, its stdout is empty and it exits 2:
  #   itos-container: policy.credential_kind "itos-container.yaml/credentials/0/kind": Credential kind is not accepted by this command yet; remove the github-token request to run; GitHub credentials stay on the host
  # Doctor and approve leave Run unset and keep accepting and approving
  # github-token. Capability closed: T-48 can stage github-token, so without the
  # gate an approved grant would hand the hostile worker a GitHub token it could
  # push with; STANDING.md:39 keeps GitHub credentials on the host.
  #
  # Rule 3, a grant changed since approval refuses before the engine. The code
  # path is the existing one: PreflightContext (internal/slices/run/domain/
  # preflight.go) reads Status and ChangedPaths from the approval engine's View,
  # as for versions 1 and 2 (ID-APPROVAL-52 to 54). The canonical settings bind
  # /credentials, the sorted {kind,source,target} array, and /profile
  # (offline-credentials-v1 or allowlist-credentials-v1; docs/CONFIG.md "Approved
  # credential settings"). A grant added, removed or repointed since approval is
  # therefore "changed" in the local comparison, before any engine contact, and
  # ApprovalRefusal's existing branch in command.go prints exactly
  #   itos-container: run.approval-changed: run approval changed at /credentials; use itos container approve
  # or "at /credentials, /profile" when the first grant is added or the last
  # removed, with empty stdout and exit 1. Pointers only, never source paths.
  # Capability closed: the workload can write the checkout's
  # itos-container.yaml and point a grant at any host file the person can read;
  # the next unattended run would otherwise copy that file into a worker.
  #
  # Rule 4, delivery reuses T-48 unchanged. After a matching approval run freezes
  # the grants in its protected snapshot (approval.Durable) and sets the session
  # binding's StagingKinds from them (Claude only; rule 2 stops GitHub earlier).
  # cmd/itos-container/main.go assembles what T-48 built and left unbound:
  # sessiondomain.Runner gains Credentials (sessiondisk.Credentials, the
  # port.CredentialStager), Sources (a sessiondisk.CheckedSources holding the
  # source descriptors run's readiness observation already opened) and
  # StagingEntropy (sessionentropy.Random); sessiondomain.Recovery gains
  # Credentials, so status and stop handle schema-4 records (with a nil stager
  # cleanupCredentials answers port.Internal today). Runner.prepareCredentials
  # (internal/engine/session/domain/credentials.go) publishes the staging intent
  # and Stage copies once; internal/engine/session/docker/credentials.go binds
  # only the staged file read-only at the fixed target; Record.OwnsCredentialMounts
  # is the mount acceptance check before start; after the start wait and
  # slice-17's mount anchor detector (detectAnchor in registered_run.go, the
  # "applicable mount detector" below) the staged paths are unlinked; cleanup
  # removes staging with the worker. Slice-61's filesystem warnings already reach
  # the session record through approval.Durable.CredentialWarnings and status;
  # nothing changes there, and the native fixture's ext4/btrfs/xfs paths give none.
  #
  # Rule 5, image and egress. The harness image is the manifest's required
  # digest-pinned `image`, which approval binds at /image/id; the product pins no
  # Claude image of its own. Workload traffic goes only to the policy allowlist
  # through slice-27's proxy. The person lists the Anthropic hosts; CI lists
  # credential-ci.example, a fake endpoint, and never api.anthropic.com.
  #
  # Rule 6, the documented headless command line. docs/CLI.md gains a section
  # "### Headless Claude Code" holding, in one fenced sh block, exactly
  #   itos container run -- /bin/sh -c 'W' claude -p "<prompt>"
  # where W is exactly
  #   set -e; CLAUDE_CODE_OAUTH_TOKEN="$(cat /run/itos-container/credentials/claude-token)"; export CLAUDE_CODE_OAUTH_TOKEN; exec "$0" "$@"
  # The workload, not the controller, reads the file and exports the variable
  # Claude Code reads headless. $(...) strips every trailing newline, so the
  # harness sees the token without its final newlines. set -e stops before the
  # harness starts if the read fails. $0 is the harness executable: claude on the
  # image's PATH for the person, /workspace/claude-stand-in in 15; that is the only
  # difference between the documented line and 15's argv.
  #
  # Rule 7, consent text. CredentialGate in internal/engine/approval/port/
  # credentials.go becomes exactly "Run delivers an approved claude-token as a
  # read-only file at /run/itos-container/credentials/claude-token; it refuses
  # github-token, because GitHub credentials stay on the host." It appears where
  # the old sentence did (approve review, matching approve, approve --help);
  # status still omits it. The feat commit also updates credentialDisclosure[5]
  # in features/credential_approval_help_test.go and the quoted sentence in
  # credentials-approval.feature's header, so the live CREDAPPROVAL rows keep
  # passing. Without this the person would consent under a false statement.
  #
  # Rule 8, documents. The feat commit makes these exact changes:
  # - docs/CONFIG.md: replace the paragraph starting "Run still refuses every
  #   valid version-3 request" with: "Run accepts version 3. With no grants it
  #   runs as the same version-2 file would. With a `claude-token` grant and a
  #   matching approval it stages the source's current bytes once in private
  #   memory-backed staging and binds only that copy read-only at
  #   `/run/itos-container/credentials/claude-token` for that run's worker; the
  #   controller sets no environment variable from it. A `github-token` request
  #   refuses with `policy.credential_kind` at `/credentials/<index>/kind`, exit
  #   2, before any engine contact, because GitHub credentials stay on the
  #   host. A grant added, removed or repointed since
  #   approval refuses with `run.approval-changed` naming `/credentials` (and
  #   `/profile` when the first grant is added or the last removed), exit 1,
  #   before any engine contact. See [CLI](CLI.md#headless-claude-code)."
  # - docs/CLI.md: in the opening paragraph replace "run retains its credential
  #   gate. Credential delivery/accounts," with "run delivers an approved
  #   `claude-token` as a read-only file and refuses `github-token`. GitHub token
  #   delivery,"; replace the paragraph starting "Credential delivery is not
  #   available in this increment" with "Run delivers an approved `claude-token`
  #   and refuses `github-token`; see [Headless Claude Code](#headless-claude-code).
  #   File-only scopes accept its requests without inspecting the named host
  #   files."; add rule 6's section, followed by one paragraph saying the
  #   workload reads the file itself, the token never appears in the container's
  #   configuration, records, status or logs, the image is the manifest's
  #   digest-pinned image, the allowlist must name the Anthropic hosts, and the
  #   person's smoke record is docs/proof/slice-65-claude-smoke.md.
  # - docs/security.md: replace the two sentences from "**Delivery is still
  #   unavailable:**" to "no-grant version-3 policies." with: "Run delivers only
  #   `claude-token` and refuses `github-token`. The workload can read the token,
  #   use it at any allowed host and copy it into the writable checkout, where it
  #   could be committed and pushed. The person accepted that risk on 2026-11-30;
  #   GitHub secret scanning and push protection are enabled on this repository,
  #   and a leaked token is revoked and a new setup-token issued."
  # - docs/architecture/arc42.md, "### Credential run": replace its first
  #   paragraph ("**Proposed**, under ... including a smoke check.") with:
  #   "Implemented for `claude-token` by slice-65, with CI evidence from
  #   ID-CREDRUN-08 to 10 and 15 to 18; the real-harness smoke check is the
  #   person's (docs/proof/slice-65-claude-smoke.md). Run refuses `github-token`
  #   because GitHub credentials stay on the host. Codex delivery is slice-66's."
  #   In the increments table replace the slice-31 row's first two cells with
  #   "slice-65 — Claude token delivery" and "T-48 and slice-61", and in the
  #   sentence "Run still refuses all version-3 requests before manifest/engine/
  #   state access." replace it with "Run admits version 3: `claude-token` is
  #   delivered and `github-token` refused." No other arc42 text changes, so no
  #   decision record is needed.
  # - docs/proof/slice-65-claude-smoke.md, new, for the person to run once: a
  #   status line "Not yet run; the person runs it and records the result here.";
  #   prerequisites (Linux amd64, native Docker, an image with Claude Code at a
  #   version the person records, named by digest in the manifest's `image`);
  #   the source step (`claude setup-token` on the host, its output saved by the
  #   person to a file of mode 0600 in a directory of mode 0700 outside every
  #   checkout); a version-3 policy with network allowlist [api.anthropic.com] and
  #   one claude-token grant at that file; `itos container doctor`, then bare
  #   `itos container approve` at a terminal; rule 6's line with the prompt "Reply
  #   with the single word OK."; and a result table to fill in: date, image
  #   digest, Claude Code version, run's exit, whether stdout said OK, status's
  #   grant line, and the host names (names only) in the session's refusal log.
  #   It says never to paste the token or command output that holds it.
  # - features/harness-home.feature, the run-gate comment: replace "it gates
  #   version 3 (AllowVersion3, set for doctor and approve in
  #   cmd/itos-container/main.go). Doctor and approve opt in; run does not." with
  #   "it is keyed on Inspector.Run, set for run only in
  #   cmd/itos-container/main.go." and replace "then the version 3 gate (a version
  #   3 file reports policy.version at /version, exit 2, with or without the
  #   harness), then the Codex gate," with "then run's github-token refusal
  #   (credentials-run.feature, rule 2), then the Codex gate,".
  #
  # Rule 9, live scenarios this slice supersedes. Two live scenarios assert the
  # gate rules 1 and 2 remove, and every row of both fails after a correct
  # implementation. The feat commit, not the test commit (itos.yaml's
  # scenario-moves gate lets only feat and fix change a live scenario), deletes
  # both whole and says so in its body; their IDs stay unused:
  # - ID-CREDAPPROVAL-17 (credentials-approval.feature, "An approved credential
  #   profile still cannot deliver anything in this increment"). Its github and
  #   both rows now get policy.credential_kind, which ID-CREDRUN-16 owns, with a
  #   matching approval; its claude row now reaches the removed manifest, and
  #   approved claude delivery is ID-CREDRUN-08's. Terminal approval recording the
  #   candidate stays covered by the remaining CREDAPPROVAL rows.
  # - ID-CREDENTIALS-13 (credentials-policy.feature, "valid version 3 remains
  #   gated from run"). Both rows are run rows with the manifest absent; run no
  #   longer reports policy.version for a valid version 3. Admission with and
  #   without grants is ID-CREDRUN-08's and ID-CREDRUN-10's.
  # The feat commit also removes the step registrations only those scenarios use,
  # with any helper left unused: in features/credential_approval_history_test.go
  # "terminal credential approval is attempted then the manifest is removed and
  # run is invoked with literal argv", "the terminal attempt records the exact
  # credential candidate at generation ...", "the subsequent run reports ... at
  # ... with exit ...", "that run opens no manifest source data engine connection
  # or protected state", "that run publishes no snapshot intent session or staged
  # credential material" and "the approved record and all existing fixture
  # resources remain unchanged by run", and the credential-policy definition of
  # "the credential fixture keeps ... grants". Steps another scenario still uses
  # stay. It updates the header comments that describe the old gate, exactly:
  # - credentials-approval.feature: replace "Public run's version-3 delivery gate
  #   stays first; carry these checks into run when its gate lifts." with "Run
  #   applies them too since slice-65 lifted its version-3 gate." Replace the
  #   paragraph from "Run keeps slice-29's early policy.version gate" to "Their
  #   lifting alone must not request consent again for unchanged canonical
  #   grants." with "Slice-65 lifted run's version-3 gate (credentials-run.feature,
  #   rules 1 to 3): run delivers an approved claude-token, refuses github-token
  #   with policy.credential_kind and refuses a grant changed since approval with
  #   run.approval-changed. ID-CREDAPPROVAL-17, which proved the old gate, is
  #   retired and its ID stays unused. ID-CREDAPPROVAL-18 exercises the public
  #   changed-approval refusal by removing all grants and returning to version 1.
  #   ID-CREDAPPROVAL-19 exercises remaining grant changes through the real shared
  #   local preflight and run error classifier with raw port observations. Lifting
  #   the gate requests no new consent for unchanged canonical grants."
  # - credentials-policy.feature, decision 0027's paragraph: replace from "This
  #   adds no approval or delivery: ordinary doctor" to "preventing run before
  #   delivery." with "This adds no approval or delivery. Slice-30 lifted doctor's
  #   and approve's version-3 gate and slice-65 lifted run's
  #   (credentials-run.feature); ID-CREDENTIALS-13, which proved the run gate, is
  #   retired and its ID stays unused. Invalid version 3 reports its own policy
  #   problems first." In the comment above the old ID-CREDENTIALS-13, replace
  #   "Slice-30 supersedes the doctor/approve gate rows with
  #   credentials-approval.feature admission cases." with "Slice-65 retired
  #   ID-CREDENTIALS-13's run gate rows."
  # No other live scenario changes. Decision 0029's mentions of these IDs are
  # history and stay.
  #
  # ===== Fixtures added by slice-65 =====
  #
  # Claude stand-in: a new Go program, features/testdata/credentials-run/
  # claude-stand-in/main.go, package main, standard library only, built like the
  # credential probe (egressBuild, static linux/amd64) and installed with
  # installNativeProbe("claude-stand-in", ...) at the checkout root, mode 0700, so
  # the worker sees /workspace/claude-stand-in. Its plan is the checkout file
  # claude-stand-in.json (mode 0600, written by the Given before any observer is
  # armed): {"url":"https://credential-ci.example/v1/messages?n=<nonce>",
  # "certificate":"<the fixture authority's PEM, egressNative.authority, which
  # the endpoint's own control trusts>","nonce":"<32 hex>"}.
  # It accepts argv exactly ["-p", <nonempty prompt>], reads only the plan, its
  # environment and stdin, writes nothing to disk and never prints the token. It
  # follows the cooperative probe's stdin barrier protocol (features/testdata/
  # credentials-run/probe/main.go) so the harness can observe the parked worker:
  # 1. It exits 2 on other argv or a bad plan, 3 when CLAUDE_CODE_OAUTH_TOKEN is
  #    unset or empty, 4 when that value holds CR or LF, 5 without HTTPS_PROXY.
  # 2. It reads one stdin line and exits 2 unless it is "network-ready", which
  #    the harness sends after attaching the proxy to the endpoint's networks
  #    (credentialRunFixture.connectEgress), as the probe does for its child.
  # 3. It sends one POST to the plan URL through HTTPS_PROXY (CONNECT, SNI the
  #    URL host, the plan certificate as its only root) with "Authorization:
  #    Bearer <token>", and exits 9 when the request fails or answers other than
  #    200.
  # 4. It prints exactly one line {"nonce":"<nonce>","phase":"first",
  #    "status":200,"reply":"<body>","proxy":"<HTTPS_PROXY host:port>"} and
  #    parks, reading stdin.
  # 5. On the line "exit <n>" (0 to 255) it prints exactly one line
  #    {"nonce":"<nonce>","phase":"final"} and exits n; any other line or EOF
  #    exits 2.
  # Both lines decode as credentialRunReport (unknown fields ignored, Target
  # empty), so credentialReport finds them by the plan nonce and phase. Run
  # returns the workload's exit, so run's 0 in 15 is the "exit 0" the harness
  # sent after a successful "first" line; any earlier exit leaves no "first"
  # line and fails 15's stand-in step, which names the exit.
  # Fake endpoint: features/testdata/slice-27/endpoint/main.go gains a
  # /v1/messages handler. A POST whose Authorization is "Bearer " plus a nonempty
  # value records receipt {Kind:"bearer", Name: TLS server name, Nonce: query n,
  # Remote, Hash: lowercase hex SHA-256 of that value, Handshake:
  # r.TLS.HandshakeComplete} and answers 200 with the endpoint nonce; anything
  # else records Kind "bearer-missing" (same Handshake) and answers 401. The
  # existing handlers never set Handshake, so the new one must, because the
  # control and the bearer Then both require it. receipt and the harness's
  # egressReceipt gain the Hash field. The endpoint
  # stores only the hash. The Given's positive control sends one request of its
  # own, outside the product, with a fixture control value (never a marker) and
  # requires a bearer receipt with that value's hash, so a silent endpoint cannot
  # pass 15. The sources of the reused Given hold the marker plus "\n\n", so the
  # expected product hash is SHA-256 of the marker with both newlines removed.
  #
  # Landing order. The stand-in and the endpoint handler above land in a test
  # commit before any red dispatch, so 15's second Given can finish and 15 fails at "the worker's command is exactly the
  # documented wrapper" (run exits 2 and no worker exists), not at a Given. The
  # first red run (CI 46581636154 at 8b430f6) lacked both, so 15's second Given
  # failed on the missing build directory.
  #
  # Setup defect in 08, 09, 10 (same run). Each failed at its And "the
  # cooperative credential probe and every marker detector have independent
  # positive controls" with "credential hash probe did not distinguish the
  # approved control file from denied and absent paths", from positiveProbe, so
  # no worker Then ran. Cause: credentialRunPlan.Child is a json.RawMessage with
  # no omitempty, so a plan without a child marshals "Child":null; the probe
  # reads that as len(Child)=4, waits for "network-ready" on stdin and exits 2
  # on the control's "exit 0", printing no report. Fix: tag Child
  # `json:",omitempty"` in features/credential_run_fixture_test.go, so a plan
  # without a child omits it and the probe prints "first" at once. Rows with a
  # child (the allowlist egress plan) are unchanged. With the setup fixed, 08,
  # 09 and 10 fail at their first worker Then (run exits 2 and starts no
  # worker), which is the red evidence.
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
  # Delivery is T-48's existing mechanism (rule 4), not a new session lifecycle:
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
  # policy row (dropped with slice-31, so not on this tree) replaces it while run
  # is held at its post-freeze barrier; 10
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
  # selecting exactly this file's @engine rows that are on the tree and no other
  # shard selecting any. Slice-65's own are 08 (3 example rows), 09 (2), 10 (1)
  # and 15 (1): 7 rows. If T-96 has landed first, its 11 and 12 add 2 and 2; they
  # are selected the same way but are T-96's evidence, not slice-65's. Local rows
  # 16 to 18 carry no @engine tag and run in the ordinary non-engine tier.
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
  # red/green evidence. Run the local rows 16 to 18 with @wip removed only in a
  # throwaway local edit. If the shared sandbox's UID-65534 ancestors stop the
  # approval fixture with state.unsafe before the assertion
  # (p2-repair-platform-ci-fixtures), report that as an environment blocker and
  # ask the coordinator for a red_scenarios dispatch.
  #
  # Where each row fails today. Run refuses every valid version 3 with
  # policy.version at /version, exit 2, before any engine contact, while doctor
  # and approve accept it. In the engine rows the first Then (the fixture and
  # JSON doctor control, which every engine When runs before run) passes, and
  # the next Then fails because no worker exists: 08 at "the worker reports the
  # exact source hash", 09 at "both reads in that worker report", 10 at "each
  # credential worker reports only its own source hash", 15 at "the worker's
  # command is exactly". 16 passes its empty journal and exit 2 (policy.version
  # also exits 2) and fails at its error output naming policy.credential_kind.
  # 17 passes its empty journal and fails at "run refuses approval "changed"
  # with exit 1", as run exits 2. 18 passes exit 0 and fails at "approval help
  # states", as help still prints the old gate sentence. These are expected
  # failures, not executed evidence.
  #
  # Step handoff. Every step of 08 to 10 exists in
  # features/credential_run_steps_test.go (T-95), one definition each, checked by
  # TestCredentialRunNativeStepsDefined; their text is unchanged. 10's "the
  # fixture removes the first project's grant and independently seeds its
  # matching no-grant approval" is credentialRunRemoveGrant, which rewrites that
  # project's policy as version 3 without credentials and seeds the approval the
  # harness computes itself. Reused as they are in 15: the first Given
  # (credentialRunSingle), the ready Then (credentialRunReady) and the exit Then
  # (credentialRunExit, which needs r.session, r.final.Nonce, r.clean,
  # r.finished and r.exit). 15's new When, run on projects[0], does exactly:
  # f.arm(); p.runDoctor() (JSON doctor only, no plain doctor, approve or
  # status); start run with the stand-in argv in place of the probe's, through
  # credentialRunProject.start given an argv and a credentialRunPlan whose Nonce
  # is the stand-in plan's nonce, so r.plan.Nonce is that nonce and runs[0] is
  # this run; f.connectEgress(p, r); f.awaitAndObserve(p, r), which awaits the
  # stand-in's "first" line and, while the stand-in is parked, takes
  # f.observe's single snapshot, so r.workerRaw, r.session, r.staging and the
  # proxy captures come from the live worker as in 08; it also decodes that same
  # "first" line into the stand-in's status, reply and proxy for the stand-in
  # Then; then f.finish(p, r, &0), which sends "exit 0" (r.first.Nonce is set),
  # waits, reads r.final from the "final" line and audits cleanup. Every Then of
  # 15 reads only that run state: the command and environment Thens read
  # r.workerRaw's Config. Before the work run exits 2 and prints no "first"
  # line, so the When completes with r.first and r.workerRaw empty and the
  # command Then fails. Reused as they are in 16 and 17, from
  # the credential approval and run-preflight suites: "a credential approval
  # checkout with private synthetic sources", "the credential approval request
  # is ...", "a seeded matching approval at generation ...", "the run preflight
  # files are snapshotted", "itos-container runs with ...", "the Engine API
  # journal is empty", "it exits with code ...", "run refuses approval ...",
  # "its error output says ..." and "does not say ...", "its standard output is
  # empty", "it never prompts or records approval", "credential inspection is
  # read-only with no publication or source data access" and "run preflight has
  # changed no checkout or host state". New definitions: 15's second Given,
  # When and five new Thens, and 18's "approval help states/does not state",
  # which join whitespace like credentialApprovalHelpContains. The test commit
  # adds @ID-CREDRUN-15 to credentialRunIDs and updates
  # testCredentialRunRedInventory to 7 rows and 4 IDs and
  # TestCredentialRunNativeStepsDefined to 7 rows and 79 steps (15 has 10).
  #
  # No local mutation or whole-features race run. The implementer may commit
  # freely in its own workspace; the host makes the landing commits and handles
  # itos, submission, publication and review.
  #
  # ===== Slice-84's rules =====
  #
  # Authority: the refusal review the person accepted on 2026-12-02 (docs/
  # charter.md, "Refusal review, accepted 2026-12-02"; STANDING.md:18-25) drops
  # run.credential-unavailable for staging, and the person's 2026-11-30 line had
  # already put tmpfs-only staging outside the credential slices (docs/
  # charter.md:148). The work removes a check and adds no guard, so it needs no
  # threat model (STANDING.md:31-33). Scenarios: ID-CREDRUN-19 and
  # ID-CREDRUN-20 below. No new dependency.
  #
  # Rule A, staging no longer checks the filesystem type. Today
  # sessiondisk.Credentials.base() (internal/engine/session/disk/
  # credentials.go:29-39, :381-384) answers "not ok" unless statfs("/dev/shm")
  # reports the tmpfs magic 0x01021994. Stage then returns
  # port.CredentialUnavailable before any effect or publication, so run leaves
  # through owned cleanup with rule run.credential-unavailable (exit 75 by
  # internal/slices/run/command/command.go's default branch, read from the code,
  # not executed). Observe and Remove go through heldDirectory, which calls
  # base() too, so run's own cleanup, status and stop answer staging "unknown"
  # and credential-unavailable on such a host. After the work base() answers
  # "/dev/shm" whenever the OS value is "linux", whatever filesystem holds it,
  # and Stage, Observe and Remove behave there exactly as they do on tmpfs
  # today: the same directory name, a 0700 directory and 0400 files owned by
  # the host UID, the same descriptor and identity checks, the same unlink after
  # the start wait and the same cleanup. Nothing else moves. The staging root
  # stays /dev/shm, with no setting, environment variable or fallback location.
  # A non-Linux OS value still answers unavailable. A /dev/shm that cannot be
  # opened still answers credential-unavailable through openRoot. The tmpfs
  # hook field, credentialTmpfs and credentialFilesystem (credentials_linux.go,
  # credentials_other.go) are deleted once nothing uses them; credentialNoFollow
  # and credentialDirectory stay. The feat commit drops the tests that asserted
  # the refusal, since they specify the removed behaviour: the "non-tmpfs" fault
  # of the fake (internal/engine/session/port/porttest/credentials.go) and of
  # the shared contract's fault list (porttest/credential_contract.go), the
  # "non-tmpfs" row of TestCredentialStagingRefusals and diskCredentialFixture's
  # "non-tmpfs" fault (internal/engine/session/disk), and the "production root"
  # case of TestCredentialStagingFilesystemSelection, which it replaces with a
  # check that a zero Credentials with OS "linux" selects exactly "/dev/shm"
  # through base(). The "unavailable filesystem" case, a staging root that does
  # not exist, stays and still expects credential-unavailable with no effect.
  #
  # Rule B, the consent text stops promising memory. CredentialStaging in
  # internal/engine/approval/port/credentials.go becomes exactly "Each run
  # copies the current source bytes to private staging under /dev/shm,
  # memory-backed on a normal Linux host but not checked, retains the copy for
  # that worker, and drops it at teardown; the original source is never
  # written." It appears where the old sentence did (approve review, matching
  # approve, approve --help); status still omits it. Without this the person
  # would consent to "memory-backed staging" that run no longer verifies. The
  # feat commit also updates credentialDisclosure[1] in features/
  # credential_approval_help_test.go and the quoted sentence in
  # credentials-approval.feature's header comment to this text, so the live
  # CREDAPPROVAL rows keep passing on the specified sentence. The approval
  # fingerprint and canonical settings do not change, so no new consent is
  # requested for an existing approval.
  #
  # Rule C, documents. The feat commit makes these changes:
  # - docs/CONFIG.md: "prospective memory-backed copying" becomes "prospective
  #   copying into private staging under `/dev/shm`"; "in private memory-backed
  #   staging" becomes "in private staging under `/dev/shm` (memory-backed on a
  #   normal Linux host; run does not check its filesystem)".
  # - docs/CLI.md: "memory-backed staging retained for that worker until
  #   teardown" becomes "private staging under `/dev/shm` (memory-backed on a
  #   normal Linux host, not checked) retained for that worker until teardown".
  # - docs/security.md: "into memory-backed staging retained until that
  #   worker's teardown" becomes "into private staging under `/dev/shm` retained
  #   until that worker's teardown", and the paragraph gains the sentence "Run
  #   does not check that `/dev/shm` is a memory filesystem (refusal review,
  #   2026-12-02); where it is disk-backed, the staged copy sits on that disk
  #   until teardown removes it."
  # - docs/architecture/arc42.md: in "### Credential run" step 2, "Require tmpfs
  #   by `statfs`, directory mode `0700`" becomes "Require directory mode
  #   `0700`", and "Host swap remains a limit." becomes "Host swap, or a
  #   disk-backed `/dev/shm`, remains a limit; the filesystem type is not
  #   checked."; in the Deployment view row "Host `/dev/shm` staging", "tmpfs
  #   verified" becomes "filesystem type not checked (memory-backed on a normal
  #   Linux host)". Because arc42 changes, the same feat commit adds a decision
  #   record under docs/decisions/ with the next free number (0044 on this
  #   tree), naming both arc42 sections, recording the person's 2026-12-02 drop,
  #   and saying it supersedes decision 0025's sentence "Confirm with `statfs`
  #   that `/dev/shm` is tmpfs or delivery is unavailable."; docs/decisions/
  #   README.md lists it if it lists the others. Decision 0025's text is history
  #   and stays. docs/plans/ is unchanged.
  #
  # Rule D, ID-CREDRUN-19's fixture. No agent and no local host may change a
  # mount, and the product cannot be told to stage anywhere else (rule A), so
  # the only way to give the product a disk-backed /dev/shm without touching the
  # runner's own /dev/shm, which the egress shard's other credential rows need
  # as tmpfs, is a private mount namespace made through the runner's sudo. sudo
  # is allowed only under doctorRealGuard (the CI engine tier), so the row is
  # @engine although its engine is the local owned foreground Engine API
  # fixture: dockerd lives in the host mount namespace and could not see a
  # namespace-private staging path, and that fixture is the existing local
  # engine that completes an owned run. Its new Given, after the reused ones:
  # - makes one fixture directory D under /var/tmp, on the runner's disk
  #   filesystem, owned by root with mode 1777 like /dev/shm, through
  #   isolationSudo-style calls: sudo -n, the fixed PATH and LANG environment,
  #   fixed host tools only (install, mount, unshare, nsenter, setpriv, env or
  #   equivalents), no shell and no checkout program;
  # - makes a mount namespace that persists for the scenario (for example
  #   unshare --mount=<file> --propagation private on a private bind of a
  #   fixture directory) and bind-mounts D at /dev/shm inside it only;
  # - checks its own setup with a fixed host tool run in that namespace, never
  #   the product: /dev/shm there is a root-owned sticky directory whose statfs
  #   type is not tmpfs, and the host's /dev/shm is still tmpfs. A failed check
  #   returns an error at this Given (T-93): a fixture blocker, never red
  #   evidence;
  # - registers cleanup that unmounts, removes the namespace file and D, and
  #   runs after the Thens have read D.
  # The row reuses "the run preflight files are snapshotted" before that
  # Given, as approval.feature's local owned run row does: it calls runFixture,
  # so w.run is set and the run takes the local fixture's launch path, not
  # runDoctor's w.bin.
  # Its new When launches what startRun launches for a local owned run, never
  # the product binary w.bin: the session probe assembly w.sessionProbeBinary()
  # passed through w.egressController, with argv "-test.run=^TestLocalRunCommand$
  # -test.count=1 -- run -- fixture-workload", the environment w.env() that
  # "itos-container runs with" passes plus SLICE_17_LOCAL_RUN=1 and
  # SLICE_17_LOCAL_MOUNT_ROOT=<w.doctor.checkout> (coverage variables included,
  # so the engine tier's per-ID coverage check still finds counters), working
  # directory w.doctor.cwd and pipes for stdout and stderr. Only that assembly
  # replaces the process lookup for the fixture's worker PID and the workspace
  # stat (cmd/itos-container/local_run_probe_test.go); the real binary would
  # refuse the fixture's mount. It runs the assembly inside the namespace as
  # the runner's own non-root UID, GID and groups, with no terminal: sudo -n
  # nsenter --mount=<file> setpriv --reuid <uid> --regid <gid> --init-groups
  # env -i <that environment> <assembly> <that argv>.
  # The product's PID is not sudo's: sudo forks its command (with use_pty a
  # monitor sits between), and nsenter, setpriv and env exec in place. So the
  # When holds w.lockLocalAPI() from before Start, as startLocalCommand does,
  # until the product is registered: it walks /proc/<pid>/task/*/children from
  # sudo's PID, polling for at most 2 seconds, to the one descendant whose
  # /proc/<pid>/exe resolves to the assembly's path, sets a.expected[<that
  # PID>] to ["fixture-workload"] under a.mu, and only then releases the lock.
  # Every fixture request takes doctor.engine.mu first, so no request from the
  # product is answered before its PID is registered, and an early create
  # cannot record "create lost frozen argv". No such descendant within the
  # bound, or sudo exiting before one is found, returns an error at the When
  # (T-93): a fixture blocker, never red evidence. sudo -n writes to the shared
  # stderr only when it does not run its command, which that bound catches.
  # Its limit is startRun's 8 seconds. Cancelling the command would kill only
  # sudo, so at the limit the When sends SIGKILL to the registered product PID
  # itself (it runs as the runner) and then waits for sudo. It records the
  # result as finishRun and runPreflightProcess do, with the product's PID in
  # place of sudo's for the observation's pid and journal filter: the
  # observation joins w.run.results, and w.stdout, w.stderr and w.exit take
  # the product's output and exit, which sudo passes through because nsenter,
  # setpriv and env exec.
  # The local fixture gains what an owned credential run needs and nothing
  # more: its inspection reports each requested read-only bind as materialized
  # (Type bind, the requested Source and Destination, RW false), as dockerd
  # does; it accepts the schema-4 intent record; and when it answers the create
  # it captures, before replying, from D's side (D/itos-container-<hex>/
  # claude-token, read as the runner): the SHA-256 of the file's bytes, its
  # mode, link count and owner, its directory's mode and owner, and D's statfs
  # type. No existing check of the fixture is relaxed. "Binds only that run's
  # staged Claude file" reads the journaled create body: besides the checkout
  # anchor volume, HostConfig.Mounts holds exactly one entry, of Type bind,
  # ReadOnly true, Target /run/itos-container/credentials/claude-token and
  # Source "/dev/shm/itos-container-<32 lowercase hex>/claude-token", whose
  # directory equals the credentials directory in that run's intent record.
  # "The source's exact bytes" means the captured SHA-256 equals the hash of
  # the fixture's approved private claude source, final bytes included; the
  # harness hashes it, never the product; the captured
  # statfs type is not tmpfs; mode 0400 regular with one link and mode 0700
  # directory, both owned by the host UID. "No staging remains"
  # means D holds no itos-container-* entry after run returns, and the host's
  # own /dev/shm holds no entry with that run's staging name at any point the
  # fixture looked (before the When and after it).
  #
  # Where each row fails today. 19's Givens and When complete (the When records
  # run's refusal); it fails at "run completes the inspected owned foreground
  # worker with exit zero", because run refuses at staging with
  # run.credential-unavailable, a nonzero exit, and the fixture saw no create.
  # 20 passes "it exits with code 0" and fails at "approval help states", as
  # help still prints the memory-backed sentence. These are expected failures,
  # not executed evidence. 19 is engine-tier: its red comes from a
  # coordinator-dispatched red_scenarios CI run or at landing on the published
  # red commit. 20 is local: run it with @wip removed only in a throwaway edit.
  #
  # Step handoff. Reused unchanged: "a credential approval checkout with
  # private synthetic sources", "a local owned foreground Engine API fixture",
  # "the credential approval request is ... on ...", "a seeded matching
  # approval at generation ...", "run completes the inspected owned foreground
  # worker with exit zero", "it never prompts or records approval",
  # "the run preflight files are snapshotted", "itos-container runs with ...",
  # "it exits with code ...", "approval help states ..." and "approval help
  # does not state ...". New: 19's last Given, its When and its three new
  # Thens. The test commit adds @ID-CREDRUN-19 to credentialRunIDs and updates
  # testCredentialRunRedInventory to twelve rows and seven IDs and
  # TestCredentialRunNativeStepsDefined to 12 rows and 143 steps (19 has
  # twelve). The implementer may commit freely in its own workspace; the host
  # makes the landing commits and handles itos, submission, publication and
  # review.

  # Rule 2. Both written requests put github-token at index 0 (the fixture
  # writes it first), so both rows name /credentials/0/kind. Run's preflight path
  # (runPreflightProcess, startRun) never calls credentialApprovalWatch, so the
  # read-only step here proves no publication and no marker, not an absent
  # source read; the title claims only what the rows prove.
  # Smoke: run's github-token refusal through the real binary, with an empty engine journal, the
  # exact diagnostic and no state change
  @smoke
  @slice-65 @ID-CREDRUN-16 @local-engine-fixture @linux
  Scenario Outline: Run refuses a GitHub token request before contacting the engine
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "<request>" on "offline"
    And a seeded matching approval at generation "2"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the Engine API journal is empty
    And it exits with code 2
    And its error output says "policy.credential_kind"
    And its error output says "itos-container.yaml/credentials/0/kind"
    And its error output says "Credential kind is not accepted by this command yet; remove the github-token request to run; GitHub credentials stay on the host"
    And its error output does not say "policy.version"
    And its standard output is empty
    And it never prompts or records approval
    And credential inspection is read-only with no publication or source data access
    And run preflight has changed no checkout or host state

    Examples:
      | request |
      | github  |
      | both    |

  # Rule 3. The workload can rewrite itos-container.yaml between runs; these
  # rows add a first grant and repoint an approved one.
  @slice-65 @ID-CREDRUN-17 @local-engine-fixture @linux
  Scenario Outline: Run refuses a credential grant the checkout added or repointed since approval
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "<approved>" on "offline"
    And a seeded matching approval at generation "4"
    And the credential approval request is "<current>" on "offline"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the Engine API journal is empty
    And run refuses approval "changed" with exit 1 and names "itos container approve"
    And its error output says "run.approval-changed: run approval changed at <pointers>; use itos container approve"
    And its error output does not say "sources/claude"
    And its standard output is empty
    And it never prompts or records approval
    And credential inspection is read-only with no publication or source data access
    And run preflight has changed no checkout or host state

    Examples:
      | approved | current          | pointers               |
      | none     | claude           | /credentials, /profile |
      | claude   | repointed claude | /credentials           |

  # Rule 7: once run delivers, the old "run still refuses version 3" sentence
  # would be false at the moment the person consents.
  @slice-65 @ID-CREDRUN-18
  Scenario: Approval help states what run delivers and refuses
    When itos-container runs with "approve --help"
    Then it exits with code 0
    And approval help states "Run delivers an approved claude-token as a read-only file at /run/itos-container/credentials/claude-token; it refuses github-token, because GitHub credentials stay on the host."
    And approval help does not state "run still refuses version 3"

  # Slice-84, rule B: once run stops checking /dev/shm's filesystem, the old
  # "memory-backed staging" sentence would be a promise run no longer keeps.
  @wip @slice-84 @ID-CREDRUN-20
  Scenario: Approval help no longer promises memory-backed credential staging
    When itos-container runs with "approve --help"
    Then it exits with code 0
    And approval help states "Each run copies the current source bytes to private staging under /dev/shm, memory-backed on a normal Linux host but not checked, retains the copy for that worker, and drops it at teardown; the original source is never written."
    And approval help does not state "copies the current source bytes to memory-backed staging"

  # Real mount acceptance and cooperative provisioning absence, including a
  # nonempty ordinary refusal log in the allowlist row under q-56's limit.
  @slice-65 @ID-CREDRUN-08 @engine @linux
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

  # Slice-84, rule A, with rule D's fixture. @engine only because the private
  # mount namespace needs the CI runner's sudo; the engine is the local owned
  # foreground fixture, which never executes the workload. ID-CREDRUN-08 stays
  # the native proof on an ordinary tmpfs /dev/shm.
  @wip @slice-84 @ID-CREDRUN-19 @engine @linux
  Scenario: Run stages the approved Claude token when the host's /dev/shm is on a disk filesystem
    Given a credential approval checkout with private synthetic sources
    And a local owned foreground Engine API fixture
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "2"
    And the run preflight files are snapshotted
    And a private mount namespace for the product has a root-owned sticky /dev/shm on the runner's disk filesystem while the host's own /dev/shm stays tmpfs
    When itos-container runs with "run -- fixture-workload" inside that mount namespace as the host user
    Then run completes the inspected owned foreground worker with exit zero
    And it never prompts or records approval
    And the create request binds only that run's staged Claude file under /dev/shm read-only at the fixed Claude path
    And when the engine answered create the staged file on the disk-backed /dev/shm held the source's exact bytes as one mode-0400 link in a mode-0700 directory owned by the host UID
    And no staging directory remains on the disk-backed /dev/shm and none appeared on the host's own /dev/shm

  # Rules 5 and 6: the headline. The stand-in (see "Fixtures added by
  # slice-65") plays the harness: its argv is rule 6's line with $0 =
  # /workspace/claude-stand-in, the prompt "Reply with the single word OK.",
  # and the worker's Config.Cmd must equal ["/bin/sh", "-c", W,
  # "/workspace/claude-stand-in", "-p", "Reply with the single word OK."] with an
  # empty Entrypoint, while docs/CLI.md holds W byte for byte. "Through the owned
  # proxy to the approved name" means the stand-in's proxy is the HTTPS_PROXY run
  # set and the endpoint's bearer receipt names credential-ci.example with a
  # completed handshake. The product bearer's hash must equal SHA-256 of the
  # source minus its final "\n\n", and no other bearer receipt follows the
  # Given's control. The surface scan reuses the fixture's marker and base64
  # detectors over the worker inspect, every captured Engine API request and
  # response, run's stdout and stderr, the session's records and the checkout.
  @slice-65 @ID-CREDRUN-15 @engine @linux
  Scenario: The documented headless Claude command line authenticates to the approved endpoint with the staged token
    Given a CI Claude checkout with a private synthetic source and matching "allowlist" approval
    And the trusted Claude stand-in and its plan are in the checkout and the fake endpoint records a control bearer hash
    When the product inspects with JSON doctor then runs the documented headless Claude command line with the stand-in as its harness
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Claude source ready
    And the worker's command is exactly the documented wrapper followed by the stand-in and its prompt
    And the worker's environment sets no CLAUDE_CODE_OAUTH_TOKEN and neither its environment nor its argv holds the marker
    And the stand-in reports one successful request through the owned proxy to the approved name
    And the fake endpoint received exactly one product bearer whose hash is the source's without its final newlines
    And the worker inspect Engine API traffic run output run records and the checkout hold neither the raw marker nor any base64-offset encoding
    And run returns the observed workload exit 0 after confirmed removal of the worker staging and all other owned resources

  @slice-65 @ID-CREDRUN-09 @engine @linux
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

  @slice-65 @ID-CREDRUN-10 @engine @linux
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

  # T-96: a lost start acknowledgement after mount acquisition (decision 0025,
  # LIFECYCLE-03's rule). The recorder forwards the first start and withholds
  # the engine's accepted reply until the controller's own call limit ends that
  # request, then closes the connection unanswered and refuses any repeated
  # start. The run's workload is the probe in detached mode: it reports nothing,
  # ignores SIGTERM, SIGINT and SIGHUP, and exits 23 only on the harness's
  # SIGUSR1. The recorder holds the controller's first worker-ending request,
  # for at most half the engine tier's call budget, until the harness has seen
  # the staged path absent, an exec in that worker has read the source hash
  # from the fixed path, and the workload has exited 23 by itself. That exit is
  # observed, never one the controller caused. The removal column refuses every
  # worker DELETE with a synthetic 503 until run exits; a fresh stop then
  # completes the cleanup run could not.
  @wip @slice-31 @ID-CREDRUN-11 @engine @linux
  Scenario Outline: A lost start acknowledgement after mount acquisition is reconciled from the original worker
    Given a CI Claude checkout with a private synthetic source and matching "offline" approval
    And the cooperative credential probe and every marker detector have independent positive controls
    And the run probe waits detached with its own positive control and a separate exec read plan is prepared
    When the product inspects with JSON doctor then runs the detached probe while the recorder loses the accepted start reply and answers worker removal "<removal>" then runs fresh status and any stop it requires
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Claude source ready
    And the engine accepted exactly one create and one start of one worker and that start reply never reached the controller
    And the staged Claude path was absent before the first worker-ending request was forwarded and an exec in the running worker then read the exact source hash from the fixed Claude path as the non-root host UID
    And the workload exited 23 by itself and run returned 23 without a repeated start a replacement worker or a synthesized exit
    And run reports "<run cleanup>" cleanup for its registered session
    And fresh status reports that session with controller absent workload exit 23 credential staging "absent" and cleanup "<status cleanup>" in plain and JSON output
    And the final status after any required fresh stop reports complete cleanup and no worker staging or other owned resource remains
    And no provisioning surface of the recovery contains the raw marker or any base64-offset encoding
    And the source approval and unrelated resources are unchanged and the checkout differs only by the scenario's journaled policy edits

    Examples:
      | removal                  | run cleanup | status cleanup |
      | normally                 | complete    | complete       |
      | with 503 until run exits | incomplete  | pending        |

  # T-96: controller loss while the staged copy is still present (decision
  # 0025: stop removes staging by the intent's directory name after owner,
  # mode and expected-name checks). The recorder holds the engine's accepted
  # reply at the named barrier, and the harness SIGKILLs only the run
  # controller within that call and reaps it. The policy is then unlinked by
  # the journaled bracket before any fresh command, so status and stop work
  # from original protected authority alone. The detached workload never
  # exits by itself and stop runs with no controller present, so no workload
  # exit exists to report.
  @wip @slice-31 @ID-CREDRUN-12 @engine @linux
  Scenario Outline: A fresh controller recovers the staged credential after the run controller is killed at a held engine reply
    Given a CI Claude checkout with a private synthetic source and matching "offline" approval
    And the cooperative credential probe and every marker detector have independent positive controls
    And the run probe waits detached with its own positive control and a separate exec read plan is prepared
    When the product inspects with JSON doctor then runs the detached probe until the recorder holds the engine's reply "<barrier>" and the harness kills only the controller with SIGKILL
    And after reaping the controller the fixture unlinks the policy then the product runs fresh status then fresh stop then fresh status again
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Claude source ready
    And the controller was killed while the engine had accepted the held "<barrier>" call and the worker "<worker state>"
    And fresh status before stop reports the original session with controller absent cleanup pending no workload exit credential staging "present" and the exact stop retry in plain and JSON output
    And fresh stop removes the original worker and its host staging directory and confirms complete cleanup
    And fresh status after stop reports complete cleanup credential staging "absent" and no workload exit or stop retry
    And no start restart or create followed the kill and status and stop read neither the source nor the active approval without a current policy
    And no provisioning surface of the recovery contains the raw marker or any base64-offset encoding
    And the source approval and unrelated resources are unchanged and the checkout differs only by the scenario's journaled policy edits

    Examples:
      | barrier                            | worker state                                                          |
      | after accepted create before reply | was created and never started                                         |
      | after accepted start before reply  | ran and an exec read the exact source hash from the still staged copy |
