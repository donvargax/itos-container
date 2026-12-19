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
    Then the run Engine API journal contains inspection requests only
    And run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run.approval-changed: run approval changed at <pointers>; use itos container approve"
    And its error output does not say "sources/claude"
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
    And approval help states "Run delivers an approved claude-token as the CLAUDE_CODE_OAUTH_TOKEN environment variable of the devcontainer exec calls, never as a file; it refuses github-token, because GitHub credentials stay on the host."
    And approval help does not state "run still refuses version 3"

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

  # ===== Slice-118: the host's Antigravity login, with its whole data directory =====
  #
  # Authorities: the item slice-118, docs/charter.md "Built on the devcontainer CLI, 2026-12-04". The
  # pinned install and the real-engine rows are harness-home.feature's slice-118 block.
  #
  # What was tried with Antigravity CLI (agy) 1.5.27, only with synthetic logins and a stand-in
  # endpoint. With no system keyring, as in a container, `agy -p` and `agy acp` both read
  # ~/.gemini/antigravity-cli/antigravity-oauth-token. A refresh writes a temporary file beside it and
  # renames it over it, so a mount of that one file cannot take a refresh, and a link to the file is
  # replaced by a regular file. No flag or environment variable tried moves the login away from the
  # rest of the data directory. A link to the whole directory works.
  #
  # Threat model; the person accepted the risk on 2026-12-18. Protected: the person's Antigravity
  # login, past conversations, logs and settings. The attacker is hostile code in the checkout. The
  # way in is the read-write mount of ~/.gemini/antigravity-cli. The gain is reading or changing past
  # conversations, logs, the login and settings the host's agy reads later. Accepted, for the
  # person's own repositories only: never for untrusted code until a narrower mount exists. No guard
  # or refusal is added, and no keyring reaches the container.
  #
  # Rule 1, the grant. A version-3 credentials entry `- kind: agy-login`, with no other key. Its
  # source is always ~/.gemini/antigravity-cli/antigravity-oauth-token under the account home, so no
  # policy chooses which directory is mounted. A source key on it is policy.unknown_key at
  # /credentials/<i>/source. From there it is an ordinary ~/ source with the existing source checks.
  # The approval binds kind, source and target, never the bytes, so a refreshed login needs no new
  # approval. It may be held beside any other grant, and each is delivered. The fix of
  # policy.credential_kind names agy-login among the kinds.
  #
  # Rule 2, the mount. The whole ~/.gemini/antigravity-cli is bound read-write at
  # /run/itos-container/credentials/agy-login. Before the command starts, ~/.gemini/antigravity-cli
  # in the run's home leads to it. How that is made is the implementer's choice; the project's
  # lifecycle hooks are not changed. The product never reads the login's bytes into an argument, an
  # environment, a file or output, and never creates, moves or changes anything in the directory:
  # only agy does.
  #
  # Rule 3, the refresh. In the container there is no keyring, so agy saves a refreshed login to the
  # file only. A host agy that has a system keyring reads the keyring's copy first, and when it
  # saves, it updates the file too if the file exists. So a refresh made in the container does not
  # reach the host's keyring. Whether Google ever replaces the refresh token at a refresh, which is
  # when that would sign the host out, is not known. The review and the documents say so.
  #
  # Rule 4, a run without an agy-login grant is unchanged.
  #
  # Rule 5, documents. The feat commit adds to docs/CLI.md a section "### Headless Antigravity" with
  # the pinned version and SHA-256, the policy, the commands `itos container run -- agy -p "<prompt>"`
  # and `itos container run -- agy acp`, the accepted risk with "only for your own repositories,
  # never for untrusted code", and Rule 3's caveat; adds agy-login to docs/CONFIG.md and the
  # version-3 schema (source not allowed on it); and writes docs/proof/slice-118-agy-smoke.md as
  # "Not yet run" for the person, with room for the version, the commands and their results.
  #
  # Step rules. A Given writes files and starts fixtures only: it never runs the product and never
  # asserts. "itos-container is asked to approve at a terminal and is answered yes" keeps approve's
  # exit and output and never fails for them. Every login is synthetic, and no row reads or writes
  # the real account's ~/.gemini.
  #
  # Where each row fails today: agy-login is an unknown kind, so every product command reports
  # policy.credential_kind, exit 2, and each row fails at its first Then.

  @slice-118 @ID-CREDRUN-43
  Scenario: The agy-login entry takes no source and always names Antigravity's login file
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: [{kind: agy-login}]
      """
    When file-only doctor inspects that policy, then the same policy with a source on its agy-login entry
    Then the first reports the agy-login entry with source "~/.gemini/antigravity-cli/antigravity-oauth-token" and exit 0
    And the second reports exactly policy.unknown_key at "/credentials/0/source" with exit 2

  @slice-118 @ID-CREDRUN-44 @local-engine-fixture @linux
  Scenario: An agy-login run binds the whole Antigravity data directory read-write and nothing else of the home
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings.json
    And the credential approval request is "agy" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the generated configuration bound the account home's ".gemini/antigravity-cli" read-write at "/run/itos-container/credentials/agy-login"
    And the only host paths it bound were the checkout, the run's environment file and that directory
    And no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login
    And the account home's ".gemini" is unchanged
    And it exits with code 0

  @slice-118 @ID-CREDRUN-45 @local-engine-fixture @linux
  Scenario: The approval's review says what the shared Antigravity directory exposes
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings.json
    And the credential approval request is "agy" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    Then the approve output has the whole line "offline-credentials-v1: checkout directory mounted at /workspace plus the Antigravity data directory read-write at /run/itos-container/credentials/agy-login; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; ephemeral tmpfs; pids limit 4096"
    And the approve output has the whole line 'credentials: agy-login source="<account home>/.gemini/antigravity-cli/antigravity-oauth-token" directory="<account home>/.gemini/antigravity-cli" target="/run/itos-container/credentials/agy-login"'
    And the approve output has the whole line "The whole Antigravity data directory is shared read-write: the workload can read or change your past conversations, logs, login and the settings your host's agy reads later. Use this only for your own repositories, never for untrusted code."
    And the approve output has the whole line "A login refreshed in the container is saved to the login file only; a host agy that uses the system keyring keeps reading the keyring's copy."
    And it exits with code 0

  @slice-118 @ID-CREDRUN-46 @local-engine-fixture @linux
  Scenario Outline: An Antigravity login that fails the existing source checks ends the run before any call
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings.json
    And the credential approval request is "agy" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And after the approval the Antigravity login is "<state>"
    And itos-container runs with "run -- git status"
    Then it exits with code <exit>
    And its error output says "<rule>"
    And its error output names "itos-container.yaml/credentials/0/source" and no byte of the login
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | state                                    | rule               | exit |
      | removed                                  | credential.missing | 3    |
      | in a directory replaced by a link        | credential.symlink | 1    |

  # ===== Slice-100: the approved Claude token on the devcontainer CLI path =====
  #
  # Authorities: docs/charter.md "Slice-65 threat model, approved 2026-11-30" and "Built on the
  # devcontainer CLI, 2026-12-04", the item slice-100, docs/decisions/STANDING.md. No new guard:
  # credential handling is local only, with no broker and no API key.
  #
  # Acceptance and egress. The item names the allowlist api.anthropic.com. The acceptance run
  # (.github/workflows/e2e-claude.yml, `itos container run -- claude -p`) uses network.mode open
  # (slice-106) instead: the allowlist on the CLI path is slice-99's, deferred to lock-down. A
  # version-3 policy with a claude-token grant and network.mode open is the approved
  # open-credentials-v1 profile (fixed by slice-106). Rows here use "offline" unless they say
  # open, since the delivery is the same.
  #
  # Rule 1, what a grant does on this path. A claude-token grant, bound by the approval as
  # before, makes the generated configuration's remoteEnv hold CLAUDE_CODE_OAUTH_TOKEN set to
  # exactly "${localEnv:CLAUDE_CODE_OAUTH_TOKEN}" (run.feature, slice-100). The value is in the
  # environment of the devcontainer calls that need it (up, the check exec and the command's exec),
  # each one's environment being slice-98's names plus CLAUDE_CODE_OAUTH_TOKEN. It is never an
  # argument, never a file the run or the CLI writes, never printed. The approval's
  # read-configuration call has no such variable, so the fingerprint and everything shown hold the
  # reference, never a value, and a ${localEnv:...} reference resolves alike in the read and the
  # run apart from this one name (slice-111).
  #
  # Rule 2, the value. The run reads the approved source when it starts, as the old path did, through
  # the same checked read as the approval (the same walk, bounds and checks), so a token rotated at
  # the approved path after approval is delivered with no new approval. The value is the source's
  # bytes with the final newlines removed; the product's own environment is never the source. A
  # source that no longer passes the old path's checks ends the run before the CLI's up
  # and any container, with that path's own rule and exit code (credential.missing 3,
  # credential.size 1, credential.symlink 1, and the others of credentials-policy.feature), the
  # policy path of the source (itos-container.yaml/credentials/0/source) in the message and no byte
  # of it, and the run's directory removed.
  #
  # Rule 3, no grant. A run without a claude-token grant adds nothing: the calls' environments hold
  # no CLAUDE_CODE_OAUTH_TOKEN, even when the product's own environment has one, and the
  # configuration's remoteEnv holds none the project did not write.
  #
  # Out of scope here: github-token (still refused, ID-CREDRUN-16), Codex and OpenCode delivery
  # (slice-109), the allowlist (slice-99), any broker.

  @slice-100 @ID-CREDRUN-19 @local-engine-fixture @linux
  Scenario: A run with an approved claude-token grant gives the token to every exec, and not to up, as an environment variable
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "1"
    And the approved source's token ends with two newlines
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given set remoteEnv "CLAUDE_CODE_OAUTH_TOKEN" to exactly "${localEnv:CLAUDE_CODE_OAUTH_TOKEN}"
    And both "exec" calls had in their environment "CLAUDE_CODE_OAUTH_TOKEN" holding the source's bytes without the final newlines, and the "up" call none
    And each "exec" call had exactly the environment names "BUILDX_NO_DEFAULT_ATTESTATIONS CLAUDE_CODE_OAUTH_TOKEN DOCKER_HOST HOME PATH"
    And it exits with code 0

  @slice-100 @ID-CREDRUN-20 @local-engine-fixture @linux
  Scenario: The token appears in no argument, file, output or record of the run
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then no devcontainer call had the token in an argument or in its working directory
    And the generated configuration and every other file in the run's directory held no byte of the token while the calls ran
    And the run's standard output and error, the control state and the checkout held no byte of the token, in raw form or base64
    And it exits with code 0

  @slice-100 @ID-CREDRUN-21 @local-engine-fixture @linux
  Scenario: A token rotated at the approved path after approval is delivered without a new approval
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "1"
    And the approved source's bytes are replaced by a new synthetic token after the approval
    When itos-container runs with "run -- git status"
    Then both "exec" calls had "CLAUDE_CODE_OAUTH_TOKEN" holding the new token and none held the old one
    And it exits with code 0

  @slice-100 @ID-CREDRUN-22 @local-engine-fixture @linux
  Scenario: The approval's read never sees the variable and records no value of it
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "claude" on "offline"
    And the product's own environment holds a decoy "CLAUDE_CODE_OAUTH_TOKEN"
    When itos-container approves at a terminal and answers yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the read-configuration call's environment held no "CLAUDE_CODE_OAUTH_TOKEN"
    And the approval record held no byte of the token or the decoy
    And the approve output held no byte of the token or the decoy
    And the run's calls held the source's token and not the decoy
    And it exits with code 0

  # The review on the devcontainer CLI path says how the token arrives: as the
  # CLAUDE_CODE_OAUTH_TOKEN environment variable of the exec calls, never as a file. Its
  # profile line and its delivery line are each matched whole.
  @slice-100 @ID-CREDRUN-28 @local-engine-fixture @linux
  Scenario: The approval's review says the token is delivered as an environment variable
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "claude" on "offline"
    When itos-container approves at a terminal and answers yes
    Then the approve output has the whole line "offline-credentials-v1: checkout directory mounted at /workspace plus each approved credential as an environment variable of the devcontainer exec calls; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; ephemeral tmpfs; pids limit 4096"
    And the approve output has the whole line "Run delivers an approved claude-token as the CLAUDE_CODE_OAUTH_TOKEN environment variable of the devcontainer exec calls, never as a file; it refuses github-token, because GitHub credentials stay on the host."
    And the approve output has no line that says "read-only credential files" or "as a read-only file"

  # The same review's exposure, staging and credentials lines say what the CLI path does: the token's
  # value is readable by the workload as the environment variable, read from the source when the run
  # starts, and the credentials line gives the variable's name where the engine path gives a file target.
  @slice-100 @ID-CREDRUN-29 @local-engine-fixture @linux
  Scenario: The approval's review describes the environment delivery in its exposure, staging and credentials lines
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "claude" on "offline"
    When itos-container approves at a terminal and answers yes
    Then the approve output has the whole line "This profile grants credentials. The token's value will be readable by the workload as the CLAUDE_CODE_OAUTH_TOKEN environment variable; approval does not limit the token's provider permissions."
    And the approve output has the whole line "Each run reads the current source bytes when it starts and gives them only to the environment of the devcontainer exec calls, so lifecycle hooks that run during up see no token; the original source is never written."
    And the approve output has the credentials line of the claude-token grant with its source and the env name "CLAUDE_CODE_OAUTH_TOKEN" in place of a file target
    And the approve output has no credentials line that names "/run/itos-container/credentials/"
    And the approve output has no line that says "will be readable by the worker" or "memory-backed staging"

  # Measured with the devcontainer CLI 0.86.0: up needs no token. The container's label holds the
  # reference ${localEnv:CLAUDE_CODE_OAUTH_TOKEN} and exec expands it from its own environment, and
  # only in remoteEnv. A token in up's environment is expanded into anything in the configuration that
  # names the variable (containerEnv, a runArgs --env, a feature option) and read by lifecycle hooks,
  # which puts it in docker inspect and beyond the remoteEnv. So only the exec calls get it, and
  # lifecycle hooks during up see no token.
  @slice-100 @ID-CREDRUN-30 @local-engine-fixture @linux
  Scenario: The token is in the environment of the exec calls only and never of up
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "1"
    And the approved source's token ends with two newlines
    When itos-container runs with "run -- git status"
    Then the "up" call had no "CLAUDE_CODE_OAUTH_TOKEN" in its environment
    And the "up" call had exactly the environment names "BUILDX_NO_DEFAULT_ATTESTATIONS DOCKER_HOST HOME PATH"
    And both "exec" calls had "CLAUDE_CODE_OAUTH_TOKEN" holding the source's bytes without the final newlines
    And it exits with code 0

  # A grant the CLI path refuses is shown as refused, with no file target and no delivery. Run
  # refuses github-token (policy.credential_kind), so an approval holding one cannot start a run and
  # the review says so in its profile line and in the line that would describe the exposure.
  @slice-100 @ID-CREDRUN-31 @local-engine-fixture @linux
  Scenario: The approval's review shows a grant the run refuses as refused and delivers nothing
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "both" on "offline"
    When itos-container approves at a terminal and answers yes
    Then the approve output has the whole line "offline-credentials-v1: checkout directory mounted at /workspace, with no credential delivered because run refuses github-token; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; ephemeral tmpfs; pids limit 4096"
    And the approve output has the credentials line of the "github-token" grant shown as refused by run
    And the approve output has the credentials line of the claude-token grant with its source and the env name "CLAUDE_CODE_OAUTH_TOKEN" in place of a file target
    And the approve output has the whole line "This profile grants credentials that run refuses (github-token): a run with this approval does not start, so no credential value reaches a worker."
    And the approve output has no credentials line that names "/run/itos-container/credentials/"
    And the approve output has no line that says "will be readable by the workload" or "memory-backed staging"

  # Every run goes through the devcontainer CLI path, so the help and doctor say how the token is
  # delivered there: as the CLAUDE_CODE_OAUTH_TOKEN environment variable of the exec calls, never as
  # a file. ID-CREDRUN-18's file wording is replaced by this row.
  @slice-100 @ID-CREDRUN-32 @linux
  Scenario: Approval help states that a run delivers the token as an environment variable
    When itos-container runs with "approve --help"
    Then it exits with code 0
    And approval help states "Run delivers an approved claude-token as the CLAUDE_CODE_OAUTH_TOKEN environment variable of the devcontainer exec calls, never as a file; it refuses github-token, because GitHub credentials stay on the host."
    And approval help states "This profile grants credentials. The token's value will be readable by the workload as the CLAUDE_CODE_OAUTH_TOKEN environment variable; approval does not limit the token's provider permissions."
    And approval help states "Each run reads the current source bytes when it starts and gives them only to the environment of the devcontainer exec calls, so lifecycle hooks that run during up see no token; the original source is never written."
    And approval help does not state "as a read-only file"
    And approval help does not state "memory-backed staging"

  @slice-100 @ID-CREDRUN-33 @local-engine-fixture @linux
  Scenario: Doctor's credentials-only listing shows the environment variable and a refused grant
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "both" on "offline"
    When itos-container runs with "doctor --credentials-only"
    Then its standard output has the credentials-only line of the "claude-token" grant with the env name "CLAUDE_CODE_OAUTH_TOKEN"
    And its standard output has the credentials-only line of the "github-token" grant shown as refused by run
    And its standard output has no line that names "/run/itos-container/credentials/"

  @slice-100 @ID-CREDRUN-24 @local-engine-fixture @linux
  Scenario Outline: A source that cannot give a token ends the run with the old path's rule before any call
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "1"
    And after the approval the approved source is "<state>"
    When itos-container runs with "run -- git status"
    Then it exits with code <exit>
    And its error output says "<rule>"
    And its error output names "itos-container.yaml/credentials/0/source" and no byte of its contents
    And the devcontainer CLI was never called as "up" or "exec"
    And the run's private directory is gone

    Examples:
      | state                              | rule               | exit |
      | removed                            | credential.missing | 3    |
      | empty                              | credential.size    | 1    |
      | replaced by a link to another file | credential.symlink | 1    |

  # ===== Slice-117: pi headlessly, on the host's own pi login file =====
  #
  # Authorities: the item slice-117, docs/charter.md ("Built on the devcontainer CLI, 2026-12-04",
  # "Open network for the existing providers, 2026-12-02"), docs/decisions/STANDING.md (local
  # sandboxes share the host's own harness login files, refreshed in place). The install of pi is
  # harness-home.feature's (ID-PI-02 and ID-PI-05). No new guard or refusal. Every login here is
  # synthetic and the model is a fake.
  #
  # Rule 1, the grant. A version-3 credentials entry of kind pi-login, whose source is pi's own
  # login file (the person's is ~/.pi/agent/auth.json). The kind names the settled credential form,
  # the host's auth file shared writable. The approval binds kind, source and target and never the
  # bytes, so a refreshed login needs no new approval. policy.credential_kind's fix names every
  # accepted kind. github-token is still refused (ID-CREDRUN-16).
  #
  # Rule 2, the source. It is a regular source, checked as every grant's source is, in doctor,
  # approve and before a run's first devcontainer call, with the same rules and exit codes. pi's own
  # layout passes unchanged (~/.pi/agent mode 0755, auth.json mode 0600). The product never reads the
  # login into an argument, an environment, a file or output, and never creates, moves, links,
  # rewrites or changes the mode of anything of the host's pi folder. Nothing needs preparing on the
  # host. Only pi in the container writes the file.
  #
  # Rule 3, the mount and the agent folder. The source file alone is bound read-write at
  # /run/itos-container/credentials/pi-login, the grant's target. A single file works because pi
  # 1.4.0 writes auth.json in place (dist/core/auth-storage.js). The command's PI_CODING_AGENT_DIR is
  # <the run's home>/.pi/agent, in the run's tmpfs home, where auth.json is a link to the target.
  # The product owns that name while the grant is held: it replaces the project's value and a
  # caller's --env value, so no link is ever made in a folder the caller mounted. A caller resumes a
  # session with --mount and --env PI_CODING_AGENT_SESSION_DIR, which pi reads for its sessions
  # (the charter's "A caller's session home is mounted for resume"); otherwise sessions end with the
  # run. How the folder and the link are made is the implementer's choice; the project's lifecycle
  # hooks are not changed.
  #
  # Rule 4, what the person accepts, which the review states. auth.json holds every provider pi is
  # signed in to, so the workload gets all of them. pi locks the login with a folder beside the path
  # it was given, auth.json.lock, so the host's pi and the container's do not lock each other out:
  # both refreshing at once can lose a new token, and the person then signs in again. An entry whose
  # key is a command or an environment reference is resolved inside the container, where the command
  # or variable may be missing.
  #
  # Rule 5, documents. The feat commit adds docs/CLI.md "### Headless pi" with the install, the
  # policy and the command, adds pi-login to docs/CONFIG.md and the version-3 schema, and writes
  # docs/proof/slice-117-pi-smoke.md as "Not yet run" for the person. The policy:
  #   version: 3
  #   manifest: .devcontainer/devcontainer.json
  #   network:
  #     mode: open
  #   credentials:
  #     - kind: pi-login
  #       source: ~/.pi/agent/auth.json
  # The command, after `itos container approve`:
  #   itos container run -- pi -p --model <provider/model> "<prompt>"
  # Open mode is for logins of the existing providers (Anthropic, OpenAI) only; another provider
  # needs the allowlist, which the devcontainer CLI path does not run yet.
  #
  # Rule 6, ACP gap. pi 1.4.0 has no native ACP mode (--mode takes text, json or rpc). docs/CLI.md
  # says so beside the command. No adapter is built.
  #
  # The engine rows run offline with a fake model on the container's loopback: an open run's proxy is
  # egress.feature's (ID-EGRESS-28 to 30), and pi 1.4.0 reads HTTPS_PROXY. The real open run is the
  # person's smoke check.
  #
  # Where each row fails today: pi-login is an unknown kind, so approve and run exit 2 with
  # policy.credential_kind and no devcontainer call is made. Each row fails at its first Then. The
  # fixtures themselves, a seeded approval included, are made by the harness without the product.

  @slice-117 @ID-PI-01 @local-engine-fixture @linux
  Scenario: A pi-login run shares only the login file and points pi at a private agent folder
    Given a credential approval checkout with private synthetic sources
    And a synthetic pi agent folder of mode 0755 holding a synthetic login beside settings and a session
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "pi" on "offline"
    And the checkout's devcontainer.json also sets ""remoteEnv": {"PI_CODING_AGENT_DIR": "a-project-value"}"
    And a seeded matching approval at generation "1"
    And the synthetic pi login is rewritten in place after the approval
    And run's own environment holds "PI_CODING_AGENT_DIR" as a synthetic value
    When itos-container runs with "run --env PI_CODING_AGENT_DIR -- git status"
    Then the generated configuration bound the synthetic pi login file read-write at "/run/itos-container/credentials/pi-login"
    And the only host paths it bound were the checkout, the run's environment file and that file
    And its remoteEnv set "PI_CODING_AGENT_DIR" to the run's home followed by "/.pi/agent"
    And no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login
    And the synthetic pi agent folder holds the same files with the same bytes, modes and inodes as before the run
    And it exits with code 0

  @slice-117 @ID-PI-03 @local-engine-fixture @linux
  Scenario: The approval's review says every pi provider login is shared read-write
    Given a credential approval checkout with private synthetic sources
    And a synthetic pi agent folder of mode 0755 holding a synthetic login beside settings and a session
    And the credential approval request is "pi" on "offline"
    When itos-container approves at a terminal and answers yes
    Then the approve output has the whole line "offline-credentials-v1: checkout directory mounted at /workspace plus the pi login file read-write at /run/itos-container/credentials/pi-login; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; ephemeral tmpfs; pids limit 4096"
    And the approve output has the credentials line of the "pi-login" grant with its source and the target "/run/itos-container/credentials/pi-login"
    And the approve output has the whole line "The pi login file is shared, not copied: it is mounted read-write and holds the login of every provider pi is signed in to, so the workload can read, use, replace or empty all of them; approval does not limit their permissions."
    And the approve output has no line that says "CLAUDE_CODE_OAUTH_TOKEN variable" or "refused by run"

  @slice-117 @ID-PI-04 @local-engine-fixture @linux
  Scenario Outline: A pi login that no longer passes the source checks ends the run before any call
    Given a credential approval checkout with private synthetic sources
    And a synthetic pi agent folder of mode 0755 holding a synthetic login beside settings and a session
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "pi" on "offline"
    And a seeded matching approval at generation "1"
    And after the approval the pi login source is "<state>"
    When itos-container runs with "run -- git status"
    Then it exits with code <exit>
    And its error output says "<rule>"
    And its error output names "itos-container.yaml/credentials/0/source" and no byte of its contents
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | state                              | rule               | exit |
      | removed                            | credential.missing | 3    |
      | replaced by a link to another file | credential.symlink | 1    |

  # A workload that can write auth.json can leave an entry there that pi runs as a command, so the
  # next pi on the host would run it as the user. The person accepts that for trusted repositories
  # and workloads; the run says so on standard error before anything in the container starts. It asks
  # nothing and refuses nothing, and standard output stays the command's own. Today no run warns:
  # each row fails at its first Then.
  @slice-117 @ID-PI-08 @local-engine-fixture @linux
  Scenario Outline: A pi-login run warns on standard error before anything in the container runs
    Given a credential approval checkout with private synthetic sources
    And a synthetic pi agent folder of mode 0755 holding a synthetic login beside settings and a session
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "pi" on "offline"
    And a seeded matching approval at generation "1"
    And the "<call>" call writes "<printed>" to standard output and "itos-synthetic-later-line" to standard error and exits <code>
    When itos-container runs with "run -- git status"
    Then its error output has, before "itos-synthetic-later-line", the whole line "warning: Use pi only with repositories and workloads you trust. The workload can edit your shared auth.json so that pi later runs a command as you on the host."
    And its standard output is exactly "<printed>"
    And it exits with code <code>

    Examples:
      | call | printed                   | code |
      | exec | itos-synthetic-pi-printed | 0    |
      | up   |                           | 1    |

  # The real CLI and engine, on a Node image whose configuration installs no pi. The probe writes a
  # models.json in its own agent folder that points a provider at a fake model it starts on loopback,
  # then runs pi -p. The second row's probe rewrites "$PI_CODING_AGENT_DIR/auth.json" in place, as pi
  # saves a login.
  @slice-117 @ID-PI-06 @engine @linux
  Scenario: With the real CLI and engine a prompt reaches pi -p on the host's login and the reply reaches stdout
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with a pi-login grant
    When the product runs pi -p with a synthetic prompt against a fake model in the container through the devcontainer CLI
    Then the fake model received that prompt, authorized by the key of the synthetic login
    And run's standard output was the fake model's reply
    And the product returns zero and no container, no network carries the run's label

  @slice-117 @ID-PI-07 @engine @linux
  Scenario: With the real CLI and engine a login written in place by the container reaches the host file
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with a pi-login grant
    When the product runs a probe that lists pi's agent folder and rewrites the login in place through the devcontainer CLI
    Then the probe found the synthetic login and neither the host's pi settings nor its session
    And the host's login file holds the rewritten bytes and is still the same file with mode 0600
    And the host's pi folder holds no other change
    And no image the CLI built, no label and no inspect of the container held a byte of either login
    And the product returns zero and no container, no network carries the run's label

  # The generated configuration of a run with a claude-token grant (these rows live here and not in
  # run.feature, whose Background makes a checkout the credential steps cannot start from).
  # The acceptance run uses network.mode open (slice-106) instead of the allowlist
  # api.anthropic.com the item names: the allowlist on the CLI path is slice-99's, deferred to
  # lock-down. With a claude-token grant, remoteEnv gains CLAUDE_CODE_OAUTH_TOKEN set to exactly
  # "${localEnv:CLAUDE_CODE_OAUTH_TOKEN}", replacing any value the project wrote for that name,
  # since the product's setting is the only one the approval covers. No other key changes.

  @slice-100 @ID-CREDRUN-26 @local-engine-fixture @linux
  Scenario Outline: A run with a claude-token grant sets only the token reference, replacing the project's own value
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given set remoteEnv "CLAUDE_CODE_OAUTH_TOKEN" to exactly "${localEnv:CLAUDE_CODE_OAUTH_TOKEN}"
    And its remoteEnv held every other name the project wrote, and "HOME", and no other name
    And its runArgs were the layer's, unchanged by the grant
    And it exits with code 0

    Examples:
      | project keys                                                         |
      |                                                                      |
      | "remoteEnv": {"CLAUDE_CODE_OAUTH_TOKEN": "a-project-value", "X": "1"} |

  @slice-100 @ID-CREDRUN-27 @local-engine-fixture @linux
  Scenario: An open run with a claude-token grant joins the run's network and keeps the token from the proxy
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "claude" on "open"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given had the run's network, its proxy address and the token reference in remoteEnv
    And no request the engine fixture received held a byte of the token
    And it exits with code 0

  # The real CLI and engine: the token reaches the command only through the environment of the
  # calls. The project's image is node:22-bookworm-slim, since the claude-code feature (ID-HOME-35)
  # needs Debian and node to install. The probe prints the SHA-256 of the variable; the harness
  # compares it with the SHA-256 of the source it made, then scans the images the CLI built, the
  # container's inspect, its labels and the approval's output for the token (raw and base64 at all
  # three offsets).
  @slice-100 @ID-CREDRUN-25 @engine @linux
  Scenario: With the real CLI and engine the token reaches the command and nothing the CLI builds
    Given an engine approval checkout on a Node image requesting open at policy version "3" with a claude-token grant
    When the product runs the probe that prints the SHA-256 of "CLAUDE_CODE_OAUTH_TOKEN" through the devcontainer CLI
    Then the probe printed the SHA-256 of the source's token without its final newlines
    And no image the CLI built, no label and no inspect of the container held the token
    And the approval's output held no byte of the token
    And the product returns zero and no container, no network carries the run's label

  # ===== Slice-109: the host's Codex login, shared through a private directory =====
  #
  # Authorities: docs/charter.md "Codex comes next after Claude Code, 2026-12-08" and "Built on the
  # devcontainer CLI, 2026-12-04", the item slice-109, docs/decisions/STANDING.md. The install of
  # Codex is harness-home.feature's (ID-HOME-40 and 41).
  #
  # Threat model, approved by the person 2026-12-04 with the item. The attacker is a hostile
  # workload in the sandbox. Binding a private login directory, never ~/.codex, keeps config.toml,
  # AGENTS.md and other sessions out of what is mounted. It does not keep every host file safe from
  # the workload. Accepted: the workload replaces auth.json with a symbolic link, and a later refresh
  # by the host's Codex follows it and overwrites another file the person can write, config.toml and
  # AGENTS.md included (docs/CLI.md, "Headless Codex"). Also accepted: use or theft of the token
  # during a run, the workload replacing the login, leftovers and refresh races (Codex locks auth.lock in its own CODEX_HOME, so host and container do not share a lock).
  # No other guard or refusal is added. What slice-29 and slice-100 already check of a source is
  # reused unchanged. Decision 0033's identity binding and masks do not apply: the charter's line of
  # 2026-11-30 drops identity binding, and nothing of the Codex home is mounted.
  #
  # Rule 1, the grant. A version-3 credentials entry `- kind: codex-login`, with no other key. Its
  # source is always ~/.codex-login/auth.json under the account home, so no policy chooses which
  # directory is mounted. A source key on it is policy.unknown_key at /credentials/<i>/source, as
  # any key an entry does not take. File-only doctor reports the entry with source
  # "~/.codex-login/auth.json"; from there it is an ordinary ~/ source. The kind is new: codex-auth
  # stays an unknown kind (ID-CREDENTIALS-05). The approval binds kind, source and target, never the
  # bytes, so a refreshed login needs no new approval, and the review shows the exact place.
  # policy.credential_kind's fix becomes "use claude-token, codex-login or github-token". A
  # claude-token and a codex-login grant may be held together and each is delivered. github-token is
  # still refused (ID-CREDRUN-16). The older policy setting home.harness codex keeps its run gate
  # (ID-CODEXHOME-02).
  #
  # Rule 2, the mount. ~/.codex-login is bound read-write at
  # /run/itos-container/credentials/codex-login, the grant's target. It is bound as a directory
  # because Codex 0.177.3 saves a login by following the auth.json link, writing a temporary file
  # beside the target and renaming it over it (codex-rs/login/src/auth/storage.rs:274-293 and
  # storage_file.rs), which a bind of the one file refuses with EBUSY. The existing source check
  # already refuses a symbolic link in any component of the path (credential.symlink), so a
  # ~/.codex-login that leads to ~/.codex is not mounted. The product never reads the login's bytes
  # into an argument, an environment, a file or output, and never creates, moves or migrates
  # anything of the host's login: the person prepares it (rule 6).
  #
  # Rule 3, CODEX_HOME. The command's CODEX_HOME is always <the run's home>/.codex, in the run's
  # private tmpfs home. It replaces any value the project wrote or the caller passed with --env, as
  # HOME does, so the product writes nothing into a directory a caller mounted. Before the command
  # starts, auth.json there is a link to the mounted auth.json, and config.toml there holds the lines
  # ID-CREDRUN-39 names: Codex's own sandbox, update check, analytics and plugins off (the container
  # is the sandbox; charter milestone two step 3), and file storage for the login. It sets no
  # approval policy: Codex's default stands, so a caller that expects permission prompts still gets
  # them. Sessions end with the run; resuming a Codex session in a later run is not part of this
  # item. How the link and the file are made in the container is the implementer's choice; the
  # project's lifecycle hooks are not changed.
  #
  # Rule 4, a run without a codex-login grant is unchanged: no such mount, no CODEX_HOME, no
  # install.
  #
  # Rule 5, what doctor warns about. When ~/.codex-login holds any entry besides auth.json,
  # `doctor` and `doctor --credentials-only` print exactly this line, the directory quoted as the
  # credential.filesystem warning quotes a path:
  #   warning credential.extra-files "<dir>": the Codex login directory holds files besides the login file, which a run's workload can read and change; move them out
  # It is a warning only: exit codes, approval and run are unchanged. Run prints nothing for it.
  #
  # Rule 6, documents. The feat commit adds to docs/CLI.md a section "### Headless Codex" with the
  # pinned install (harness-home.feature's slice-109 block), the host preparation, the policy and
  # the command, adds codex-login to docs/CONFIG.md and the version-3 schema (source not allowed on
  # it), and writes docs/proof/slice-109-codex-smoke.md as "Not yet run" for the person. Host
  # preparation, run by the person on the host with no Codex running, the first time:
  #   mkdir -m 0700 ~/.codex-login
  #   mv -T --update=none-fail ~/.codex/auth.json ~/.codex-login/auth.json
  #   chmod 600 ~/.codex-login/auth.json
  #   ln -sT ~/.codex-login/auth.json ~/.codex/auth.json
  # That mv is for an absent destination only: with a login already at ~/.codex-login/auth.json it
  # fails and changes nothing. The host's Codex follows the link when it saves. `codex logout`
  # removes the link only, so ~/.codex-login/auth.json is still there, and a later login writes a
  # plain file in ~/.codex. The person then decides which login to keep, moves the other away
  # themselves, and runs the mv, chmod and ln again. The policy:
  #   version: 3
  #   manifest: .devcontainer/devcontainer.json
  #   network:
  #     mode: open
  #   credentials:
  #     - kind: codex-login
  #   The command, after `itos container approve` at a terminal:
  #   itos container run -- codex exec "<prompt>"
  #
  # ===== Step rules =====
  #
  # A Given writes files and starts fixtures only: it never runs the product and never asserts, so
  # none fails on the unknown kind. The existing "seeded matching approval" and "approves at a
  # terminal and answers yes" steps are not used here: the first cannot compute the added install,
  # and the second fails at its own step when approve refuses. The new step "itos-container is asked
  # to approve at a terminal and is answered yes" keeps approve's exit and output and never fails for
  # them. Engine Givens likewise only write the checkout, the policy and the synthetic login; their
  # When approves and runs and keeps every outcome, a refusal included, for Then. Engine rows run
  # the test assembly that takes a private account home (SLICE_21_ACCOUNT_HOME, as slice-65's do):
  # the real binary resolves ~ from the user database, and no row may read or write the real
  # account's ~/.codex-login or ~/.codex. Every auth.json here is synthetic; no real login, account
  # or model.
  #
  # Where each row fails today: codex-login is an unknown kind, so every product command reports
  # policy.credential_kind, exit 2, and each row fails at its first Then.

  @slice-109 @ID-CREDRUN-42
  Scenario: The codex-login entry takes no source and always names the private login directory
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: [{kind: codex-login}]
      """
    When file-only doctor inspects that policy, then the same policy with a source on its codex-login entry
    Then the first reports the codex-login entry with source "~/.codex-login/auth.json" and exit 0
    And the second reports exactly policy.unknown_key at "/credentials/0/source" with exit 2

  @slice-109 @ID-CREDRUN-34 @local-engine-fixture @linux
  Scenario: A codex-login run shares only the login directory and gives the command a private CODEX_HOME
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the generated configuration bound the account home's ".codex-login" read-write at "/run/itos-container/credentials/codex-login"
    And the only host paths it bound were the checkout, the run's environment file and that directory
    And its remoteEnv set "CODEX_HOME" to the run's home followed by "/.codex"
    And no devcontainer argument or environment, generated file, run output, control state or checkout file held a byte of the synthetic login
    And the account home's ".codex-login" and ".codex" are unchanged
    And it exits with code 0

  @slice-109 @ID-CREDRUN-40 @local-engine-fixture @linux
  Scenario: A run with both a claude-token and a codex-login grant delivers both
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "claude and codex" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the generated configuration bound the account home's ".codex-login" read-write at "/run/itos-container/credentials/codex-login"
    And its remoteEnv set "CODEX_HOME" to the run's home followed by "/.codex"
    And both "exec" calls had "CLAUDE_CODE_OAUTH_TOKEN" holding the source's bytes without the final newlines
    And it exits with code 0

  @slice-109 @ID-CREDRUN-35 @local-engine-fixture @linux
  Scenario: The approval's review names the login directory and says it is shared read-write
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    Then the approve output has the whole line "offline-credentials-v1: checkout directory mounted at /workspace plus the Codex login directory read-write at /run/itos-container/credentials/codex-login; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; ephemeral tmpfs; pids limit 4096"
    And the approve output has the whole line 'credentials: codex-login source="<account home>/.codex-login/auth.json" directory="<account home>/.codex-login" target="/run/itos-container/credentials/codex-login"'
    And the approve output has the whole line "The Codex login is shared, not copied: its directory is mounted read-write, so the workload can read, use, replace or delete the login and any other file there; approval does not limit the login's provider permissions."
    And the approve output has no line that says "CLAUDE_CODE_OAUTH_TOKEN variable" or "refused by run"
    And it exits with code 0

  @slice-109 @ID-CREDRUN-36 @local-engine-fixture @linux
  Scenario Outline: A login that does not pass the existing source checks ends the run before any call
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And after the approval the Codex login is "<state>"
    And itos-container runs with "run -- git status"
    Then it exits with code <exit>
    And its error output says "<rule>"
    And its error output names "itos-container.yaml/credentials/0/source" and no byte of the login
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | state                                              | rule               | exit |
      | removed                                            | credential.missing | 3    |
      | replaced by a link to another file                 | credential.symlink | 1    |
      | in a directory replaced by a link to the ".codex" | credential.symlink | 1    |

  @slice-109 @ID-CREDRUN-37 @local-engine-fixture @linux
  Scenario Outline: Doctor warns about other files in the login directory and refuses nothing
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    When itos-container runs "<command>", then again after a file "notes.txt" is added to the account home's ".codex-login"
    Then only the second output has the whole extra-files warning line naming that directory
    And both runs of the command exit with the same code and report no other difference
    And neither output holds a byte of the synthetic login
    And with that directory no longer listable, the command reports what it did before the file was added

    Examples:
      | command                   |
      | doctor --credentials-only |
      | doctor                    |

  @slice-109 @ID-CREDRUN-38 @local-engine-fixture @linux
  Scenario: A caller's CODEX_HOME never replaces the private one, so a login the caller mounts is left alone
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    And run's own environment holds "CODEX_HOME" as the path of a caller directory holding its own synthetic "auth.json"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "--mount" of that directory and "--env CODEX_HOME" before "-- git status"
    Then its remoteEnv set "CODEX_HOME" to the run's home followed by "/.codex"
    And the caller directory's "auth.json" is the same regular file with the same bytes
    And it exits with code 0

  # The real CLI and engine, offline. The probe runs under sh -c. The first run requires `codex login
  # status` to exit 0 (real Codex 0.177.3 reports a synthetic ChatGPT login offline, with an access
  # token that expires in the future and last_refresh now), then saves a new synthetic login as Codex
  # saves one: a temporary file beside the target of "$CODEX_HOME/auth.json", renamed over it. The
  # second run reads it back through "$CODEX_HOME/auth.json".
  @slice-109 @ID-CREDRUN-39 @engine @linux
  Scenario: With the real CLI and engine a login saved by one run reaches the host and the next run
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with a codex-login grant and a private account home
    When the product is asked to approve and then runs the probe that checks Codex's login status, reports CODEX_HOME and saves a new synthetic login by rename
    And the product runs the probe that prints the SHA-256 of "$CODEX_HOME/auth.json" through the devcontainer CLI
    Then the first probe's login status said "Logged in using ChatGPT"
    And CODEX_HOME was under the container's home, its auth.json linked into the mounted login directory, and it held no host Codex file
    And CODEX_HOME's config.toml has the whole lines 'sandbox_mode = "danger-full-access"', 'check_for_update_on_startup = false', 'cli_auth_credentials_store = "file"', 'enabled = false' under "[analytics]" and 'plugins = false' under "[features]"
    And the second probe printed the SHA-256 of the login the first one saved
    And the account home's login, read also through its ".codex/auth.json", holds that login with mode 0600
    And the account home's ".codex-login" holds only "auth.json"
    And the second run asked for no approval
    And no image the CLI built, no label and no inspect of the container held a byte of either login
    And the product returns zero and no container, no network carries the run's label
