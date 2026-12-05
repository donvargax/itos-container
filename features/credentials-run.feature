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
  # here is synthetic. No GitHub delivery, automatic environment export, harness
  # init or new privilege belongs here. Slice-65 added no Codex kind; slice-66
  # adds codex-auth under its own rules below.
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
  # ===== Slice-66's rules: Codex through a dedicated login directory =====
  #
  # Item: slice-66, "Run Codex with the approved host login at CODEX_HOME". It
  # depends on slice-65, which has landed: rules 1 to 9 above are on the tree,
  # rows 08 to 10 and 15 to 18 are live (no @wip), and run already admits
  # version 3, refuses github-token (rule 2), refuses a grant changed since
  # approval (rule 3) and stages claude-token through T-48 (rule 4). Rows 11 and
  # 12 stay T-96's (@wip @slice-31). Slice-66 builds on that tree and changes
  # none of it except where a rule below says so.
  #
  # Authority: the threat model the person approved on 2026-12-04 in answer to
  # the host's hold ("Approve"), which also approved the standing-line changes in
  # rule 19 and settled its side question: doctor warns, and never refuses, when
  # the login directory holds anything besides the login file. It replaces the
  # earlier single-file bind (slice-32, dropped), which cannot work: decision
  # 0025:15-37 and arc42 "Credentials (proposed)" record that Codex 0.167.0 saves
  # auth.json by writing a temporary sibling and renaming it over the file, and a
  # rename over a single-file bind fails with EBUSY. The person's own reading of
  # FileAuthStorage::save in codex-rs/login/src/auth/storage.rs, with its symlink
  # tests, confirms the approach used here: the save resolves a symbolic link,
  # writes through to its target and keeps the link. The person's host runs
  # Codex 0.174.0; the repository's earlier reading pinned rust-v0.167.0.
  # The person's smoke run (rule 18) checks the real Codex; CI proves the
  # mechanism with a stand-in that saves the same way.
  #
  # What is protected: the person's Codex login (ChatGPT access and refresh
  # tokens in auth.json) and the rest of the host Codex home: config.toml,
  # AGENTS.md, sessions/ and the history files. The outsider: the hostile
  # workload (checkout code, its tools, a prompt-injected Codex) and anyone it
  # sends data to. The person, their machine, accounts and credential sources
  # are trusted. Guards and the rows that prove them:
  # 1. Only a login directory that holds only the login is bound, never
  #    ~/.codex: rows 22 and 23. Stops reading other projects' sessions and
  #    history and rewriting host config.toml or AGENTS.md.
  # 2. The controller binds by path and never reads, copies or prints the
  #    login: rows 22 and 23's surface scans. Stops the login leaking through
  #    checkout files or CI annotations.
  # 3. Approval at a real terminal binds kind and path, shows the directory,
  #    and run refuses a grant added or repointed since: rows 20 and 21. Stops
  #    a hostile checkout repointing the grant at, say, ~/.ssh/id_ed25519 and
  #    getting ~/.ssh bound read-write.
  # 4. Only the approved run's worker gets the directory; cleanup removes the
  #    worker and never touches host files: row 24 (and 22, 23). Stops another
  #    project's worker or a later no-grant run getting the login.
  # Accepted risks, unchanged from the approved model: use and theft of the
  # token during the run (sign out on chatgpt.com and run codex login again);
  # replacing or corrupting the host login, including a symbolic link planted
  # in the directory, which the next doctor or run refuses under the existing
  # credential.regular rule; leftover files in the login directory; a grant
  # naming a crowded directory (doctor warns, rule 13); refresh races between
  # host and worker, each locking its own auth.lock; open egress; overlay and
  # FUSE sources only warn (decision 0041). Left out: directory and lock
  # device/inode binding, decision 0033's masks, unknown-file findings,
  # host-side inode rechecks and final host-source checks. Adding any of them
  # needs a new approved threat model.
  #
  # Rule 10, the codex-auth kind. Policy version 3 accepts the case-sensitive
  # kind "codex-auth" beside claude-token and github-token, each at most once
  # (internal/engine/policy/domain/credentials.go's kind switch). Its source
  # follows the existing grammar; no new key, refusal or check is added. The
  # source names the login file the person keeps alone in its own private
  # directory, by convention ~/.codex-login/auth.json (rule 17's line links
  # auth.json, so the docs tell the person to keep that name; nothing refuses
  # another name). policy.credential_kind's fix becomes "use claude-token,
  # codex-auth or github-token" (internal/engine/policy/port/diagnostic.go:86).
  # docs/schemas/itos-container-v3.schema.json adds "codex-auth" to the kind
  # enum. Run's github-token refusal (rule 2) and run's home.harness codex gate
  # (HomeHarnessGated) are unchanged and independent of codex-auth.
  # Live scenario this changes: ID-CREDENTIALS-05 (credentials-policy.feature)
  # lists codex-auth among refused kinds. The feat commit deletes that one
  # example row and retitles the scenario "only the decided credential kinds
  # are accepted"; its other rows stay. No other live scenario changes.
  #
  # Rule 11, target and approval. The codex-auth target is the fixed directory
  # /run/itos-container/codex-login, wherever a target is derived from a kind
  # today: doctor (internal/slices/doctor/command/credentials.go:46 and
  # readiness.go:116), approval presentation (presentation/credentials.go:53)
  # and canonical settings (canonical/json.go:170). canonical validGrants
  # accepts codex-auth only with exactly that target and keeps the existing
  # /run/itos-container/credentials/<kind> rule for the others. Grants stay
  # sorted by kind (claude-token, codex-auth, github-token); the profiles stay
  # offline-credentials-v1 and allowlist-credentials-v1. Approval binds kind
  # and path only, never contents or inode (decision 0029), and a codex-auth
  # grant is approved only at a real terminal like every grant (STANDING.md:165).
  # A grant added, removed or repointed since approval is refused by rule 3's
  # existing path (row 21).
  #
  # Rule 12, review and disclosure text (internal/engine/approval/port/
  # credentials.go and presentation/credentials.go). New constant
  # CredentialCodexLogin, exactly:
  #   Run binds the directory of an approved codex-auth file read-write at /run/itos-container/codex-login instead of copying it; the worker can read, change and replace every file in that directory, and its changes reach the host.
  # grantLines prints, for a codex-auth grant, its usual line and then
  #   credentials: codex-auth directory=<jsonText(D)> read-write
  # where D is the directory run binds (rule 14). CredentialLines prints
  # CredentialExposure, then CredentialStaging only when a claude-token or
  # github-token grant is present, then CredentialCodexLogin only when a
  # codex-auth grant is present, then the rest unchanged. CredentialHelp (approve
  # --help) adds CredentialCodexLogin on its own line right after CredentialGate,
  # which is unchanged, so ID-CREDRUN-18 keeps passing. restriction()'s mount
  # text becomes, with only codex-auth, "checkout-only host directory mount at
  # /workspace plus the read-write Codex login directory at
  # /run/itos-container/codex-login"; with codex-auth and another kind,
  # "checkout-only host directory mount at /workspace plus read-only credential
  # files under /run/itos-container/credentials and the read-write Codex login
  # directory at /run/itos-container/codex-login". Requests without codex-auth
  # print exactly what they print today. Status uses the same CredentialLines.
  #
  # Rule 13, doctor's login-directory warning (the person's settlement). For
  # each codex-auth source whose walk pinned its parent directory, doctor lists
  # that directory through CredentialFS.Entries on the pinned handle (names
  # only, no link followed, no file opened), inside the scan's existing budget
  # and deadline, stopping at the first name other than the source's own final
  # component. Such a name, or a listing that cannot complete, gives one warning
  # {rule "credential.codex_login", path D}. It is never a refusal and never
  # changes an exit code, a problem list, the approval or the session record;
  # approve and run do not print it. Plain doctor writes it on stderr, after any
  # credential.filesystem warning, exactly:
  #   itos-container: warning credential.codex_login <strconv.Quote(D)>: the Codex login directory holds more than its login file, and run binds all of it read-write
  # JSON doctor, in the ordinary report and in the credentials scope, adds a
  # top-level member "codex_login_warnings": [{"rule":"credential.codex_login",
  # "path":D}], omitted when there is none.
  #
  # Rule 14, run binds the directory. With a codex-auth grant and a matching
  # approval, run takes the grant from the frozen approval snapshot, never from
  # the current policy, and D is the source's lexical parent (path.Dir, no
  # resolution; readiness already refuses a source reached through a symbolic
  # link). session port.Binding gains CodexLogin (D, or empty), and
  # Binding.Credentials grows from [2] to [3] grants. StagingKinds never
  # includes codex-auth: a Codex-only run stages nothing and its record keeps
  # schema 2 or 3; with claude-token as well, claude staging is rule 4's and
  # the record is schema 4. The worker's create configuration gains exactly
  # one mount {Type: bind, Source: D, Target: /run/itos-container/codex-login,
  # ReadOnly: false} with no bind, volume, tmpfs or image options; nothing else
  # from the host's Codex home or the source's ancestors is mounted. The
  # controller never opens the source's data: run's CheckedSources holds the
  # staged kinds only (and run passes no CheckedSources at all when no staged
  # kind is granted, since prepareCredentials refuses Sources with empty
  # StagingKinds), and readiness's metadata descriptor for a codex-auth source
  # is closed without a read. The controller sets no environment
  # variable for Codex, CODEX_HOME included. Mount acceptance before start:
  # port.Observation gains CodexLogin, filled by observeWorkerMounts
  # (internal/engine/session/docker/credentials.go) from a requested mount of
  # exactly that shape and a materialized mount with RW true, the same source
  # and destination and Propagation "rprivate"; any other mount at that target
  # leaves the observation unaccepted, as an unknown credential mount does
  # today. Record.OwnsCredentialMounts also requires o.CodexLogin ==
  # r.CodexLogin, and every existing mount-count and safeMounts check
  # (home_boundary.go, egress_worker.go) counts that one extra mount. Cleanup
  # and stop remove the worker as today and never open, change or remove D or
  # anything in it.
  #
  # Rule 15, the session record member. The intent record (port.Record) gains a
  # top-level JSON member "codex_login": a plain string holding D exactly as
  # derived in rule 14, present only when the frozen grants hold codex-auth
  # (Go field CodexLogin, `json:"codex_login,omitempty"`). Binding.Intent sets
  # it, no transition changes it (ValidTransition's equality covers it) and
  # ValidCredentials requires it to equal the binding's. The session codec
  # accepts it in a record of any schema only as a string that is "/" or a
  # valid credential path (policy domain ValidCredentialPath); any other value
  # is state.invalid. Records without it decode exactly as today. It is a path,
  # never a secret. State stays v0 with no compatibility promise
  # (STANDING.md:224).
  #
  # Rule 16, image and egress, as rule 5. The harness image is the manifest's
  # digest-pinned image that approval binds; the product pins no Codex image.
  # The person's allowlist names chatgpt.com and auth.openai.com, plus
  # api.openai.com if Codex needs it, or uses open mode once slice-72 lands.
  # CI lists only credential-ci.example, the fake endpoint, and never an
  # OpenAI host.
  #
  # Rule 17, the documented headless Codex command line. docs/CLI.md gains a
  # section "### Headless Codex", after "### Headless Claude Code", holding in
  # one fenced sh block exactly
  #   itos container run -- /bin/sh -c 'W' codex exec "<prompt>"
  # where W is exactly
  #   set -e; CODEX_HOME="$(mktemp -d)"; ln -s /run/itos-container/codex-login/auth.json "$CODEX_HOME/auth.json"; export CODEX_HOME; exec "$0" "$@"
  # The workload makes a private Codex home in the worker's TMPDIR (the
  # worker tmpfs, decision 0008), links its auth.json to the bound login file
  # and sets CODEX_HOME before Codex starts. Codex's sessions, history and
  # auth.lock stay in that private home. A refresh in the worker follows the
  # link and renames inside the bound directory, so it lands in the host file.
  # $0 is the harness executable: codex on the image's PATH for the person,
  # /workspace/codex-stand-in in row 23; that is the only difference between
  # the documented line and row 23's argv.
  #
  # Rule 18, documents. The feat commit makes these changes:
  # - docs/CONFIG.md, "Policy version 3": "The case-sensitive kinds are
  #   `claude-token` and `github-token`, each at most once. There is no Codex
  #   kind, inline value," becomes "The case-sensitive kinds are
  #   `claude-token`, `codex-auth` and `github-token`, each at most once. There
  #   is no inline value,". After the run paragraph ending
  #   "[CLI](CLI.md#headless-claude-code).", add: "With a `codex-auth` grant
  #   and a matching approval, run binds the directory holding the approved
  #   file read-write at `/run/itos-container/codex-login`, and nothing else
  #   from the host's Codex home; the controller never reads, copies or prints
  #   the login. Keep the login alone in its own private directory, named
  #   `auth.json`, with the host's `~/.codex/auth.json` a symbolic link to it.
  #   Doctor warns with `credential.codex_login`, and never refuses, when that
  #   directory holds anything besides the approved file. See
  #   [CLI](CLI.md#headless-codex)."
  # - docs/CLI.md: rule 17's section, opening with the one-time host setup
  #   (create ~/.codex-login with mode 0700, move ~/.codex/auth.json into it,
  #   keep it mode 0600, make ~/.codex/auth.json a symbolic link to the moved
  #   file), then a policy with one codex-auth grant naming that file, then the
  #   line, then one paragraph: the workload, not the controller, makes the
  #   private home and the link; the login never appears in the container's
  #   configuration, records, status or logs; host and worker refreshes both
  #   land in the shared file; the image is the manifest's digest-pinned image
  #   and the allowlist must name the OpenAI hosts; the person's smoke record
  #   is docs/proof/slice-66-codex-smoke.md.
  # - docs/security.md: after the claude-token paragraph slice-65 wrote, add
  #   the accepted risks above in plain sentences, and that a leaked login is
  #   revoked by signing out all sessions on chatgpt.com and running codex
  #   login again.
  # - docs/architecture/arc42.md: in "### Credential run" replace "Codex
  #   delivery is slice-66's." with "Codex delivery is slice-66's: run binds
  #   the dedicated login directory of an approved codex-auth file read-write
  #   at /run/itos-container/codex-login (decision 0044)."; in
  #   "Credentials (proposed)" replace from "No Codex kind/delivery is defined"
  #   to "real use waits on question 5." with "Decision 0044 shares the login
  #   through a dedicated directory bound read-write, so a rename stays inside
  #   the bind." The section change is recorded by decision 0044 in the same
  #   pull request (STANDING.md:133).
  # - docs/proof/slice-66-codex-smoke.md, new, for the person, shaped like
  #   slice-65's: a status line "Not yet run; the person runs it and records
  #   the result here."; prerequisites (Linux amd64, native Docker, an image
  #   with Codex at a recorded version, named by digest in the manifest); the
  #   setup from docs/CLI.md; a check that host `codex login status` still
  #   works through the link; a version-3 policy with allowlist [chatgpt.com,
  #   auth.openai.com, api.openai.com] and one codex-auth grant; doctor, then
  #   bare approve at a terminal; rule 17's line with the prompt "Reply with
  #   the single word OK."; and a table to fill in: date, image digest, Codex
  #   version in the image and on the host, run's exit, whether stdout said OK,
  #   whether ~/.codex/auth.json is still a link to the login file after the
  #   run and after a host refresh, whether ~/.codex-login holds only auth.json,
  #   and host `codex login status` afterwards. It says never to paste the login
  #   or output holding it.
  #
  # Rule 19, decision and standing lines (the person's approval covers them).
  # The feat commit writes docs/decisions/0044-share-the-codex-login-through-
  # a-dedicated-login-directory.md (the next free number at landing if 0044 is
  # taken, with every reference here following it): decided by the person on
  # 2026-12-04; supersedes decision 0033; states the new fact, the setup, guards
  # 1 to 4, the accepted and left-out items above, the warning settlement and
  # the source reading with both Codex versions. Decision 0033 gains one first
  # line "Superseded by decision 0044 (2026-12-04)." In docs/decisions/
  # STANDING.md, the bullet at lines 62-68 keeps its text except that "gets the
  # host's Codex home mounted read-write as a directory, with the worker's
  # `auth.json` a symlink into it." becomes "gets a dedicated login directory,
  # holding only its `auth.json` with the host's `~/.codex/auth.json` a
  # symlink into it, mounted read-write as a directory, with the worker's
  # `auth.json` a symlink into it (2026-12-04, decision 0044)." The two bullets
  # at lines 72-81 (identity binding and masks) are replaced by one bullet:
  # "- The Codex grant binds kind and path like every grant, with no directory
  #   or lock identity and no masks. Run binds only the dedicated login
  #   directory, never the Codex home; doctor warns, and never refuses, when
  #   that directory holds anything besides the login file. 2026-12-04.
  #   `docs/decisions/0044-share-the-codex-login-through-a-dedicated-login-directory.md`"
  #
  # ===== Fixtures added by slice-66 =====
  #
  # Local (rows 19 to 21), in the credential approval fixture
  # (features/credential_approval_steps_test.go): credentialApprovalCheckout
  # also makes two private login directories beside its existing sources,
  # codex-login-a and codex-login-b, each mode 0700 holding only auth.json
  # (mode 0600, one link) with a synthetic login (below). c.paths["codex-a"] and
  # ["codex-b"] name those files. credentialApprovalRequest learns "codex"
  # (codex-auth codex-a), "repointed codex" (codex-auth codex-b) and "claude and
  # codex" (claude-token claude-a, codex-auth codex-a). credentialApprovalSettings
  # sets the codex-auth target to /run/itos-container/codex-login and every
  # other target as today, so the existing rows keep their expectations.
  # "the codex-a login directory also holds <extra>" makes, in codex-login-a,
  # nothing, a regular file config.toml (mode 0600), a directory sessions
  # (mode 0700) or a regular file .auth.json.tmp (mode 0600), each holding no
  # marker.
  #
  # Synthetic login: the JSON object {"tokens":{"access_token":A,
  # "refresh_token":R}} plus one newline, where A and R are fresh
  # "itos-synthetic-credential-" markers (32 random lower hex digits each).
  # The local rows' existing read-only and leak steps scan for both markers.
  #
  # Native (rows 22 to 24), beside the Claude native fixture and under the same
  # private 0700 root, account-home seam and independent verification (the
  # "@engine means" paragraph above), applied to the login file and every
  # ancestor: a person directory P holding .codex-login (0700) with auth.json
  # (0600, synthetic login) and .codex (0700) with config.toml, AGENTS.md and
  # sessions/rollout.jsonl (each 0600, holding a distinct canary marker of the
  # same shape) and auth.json, an absolute symbolic link to
  # P/.codex-login/auth.json, as the person's own setup has. The grant names
  # P/.codex-login/auth.json; the Given seeds the matching approval it
  # computes itself, as credentialRunSingle does. Before any product command
  # the Given records the SHA-256, inode, mode and link count of every file
  # under P and the target of the link.
  #
  # Codex stand-in: a new Go program, features/testdata/credentials-run/
  # codex-stand-in/main.go, package main, standard library only, built and
  # installed like the Claude stand-in (installNativeProbe("codex-stand-in",
  # ...), mode 0700, so the worker sees /workspace/codex-stand-in). Its plan is
  # the checkout file codex-stand-in.json (mode 0600, written by the Given
  # before any observer is armed): {"nonce":"<32 hex>","certificate":"<the
  # fixture authority's PEM>","bearer":"https://credential-ci.example/v1/
  # messages?n=<nonce>","refresh":"https://credential-ci.example/oauth/token?
  # n=<nonce>"}. It never prints a token and writes nothing under /workspace.
  # Two modes, chosen by argv:
  # - ["inspect"]: it prints one line {"nonce","phase":"first","uid","gid",
  #   "login":"absent"|"present","entries":[sorted names in
  #   /run/itos-container/codex-login],"hash":"<SHA-256 hex of
  #   /run/itos-container/codex-login/auth.json, or empty>"} and parks.
  # - ["exec", <nonempty prompt>], the harness mode: it exits 2 on bad argv or
  #   plan, 3 when CODEX_HOME is unset, not absolute or not a directory, 4 when
  #   $CODEX_HOME/auth.json is not a symbolic link, 5 without HTTPS_PROXY. It
  #   reads one stdin line and exits 2 unless it is "network-ready". It reads
  #   the login through $CODEX_HOME/auth.json (exit 6 if it is not the login
  #   shape), sends one POST to the bearer URL with "Authorization: Bearer A"
  #   (exit 9 unless 200), then one POST to the refresh URL with the JSON body
  #   {"grant_type":"refresh_token","refresh_token":R} (exit 10 unless 200 with
  #   a JSON object holding nonempty access_token and refresh_token). It saves
  #   the refreshed login {"tokens":{"access_token":A2,"refresh_token":R2}} plus
  #   one newline the way Codex's FileAuthStorage::save does: it resolves the
  #   link with filepath.EvalSymlinks, creates a temporary file in the
  #   resolved file's directory with os.CreateTemp(dir, ".auth.json.tmp-*")
  #   (mode 0600), writes, fsyncs and closes it, and renames it over the
  #   resolved file, removing the temporary on any failure (exit 11). It
  #   prints one line {"nonce","phase":"first","codex_home":CODEX_HOME,
  #   "link":<readlink of $CODEX_HOME/auth.json after the save>,"bearer":200,
  #   "refresh":200,"saved":true,"proxy":"<HTTPS_PROXY host:port>"} and parks.
  # In both modes, on the line "exit <n>" it prints {"nonce","phase":"final"}
  # and exits n; any other line or EOF exits 2. Both lines decode as
  # credentialRunReport (unknown fields ignored), so the existing report
  # reader finds them by nonce and phase.
  # Fake endpoint: features/testdata/slice-27/endpoint/main.go keeps its
  # /v1/messages bearer handler for A and gains /oauth/token. A POST whose JSON
  # body holds grant_type "refresh_token" and a nonempty refresh_token records
  # receipt {Kind:"refresh", Name: TLS server name, Nonce: query n, Remote,
  # Hash: SHA-256 hex of that value, Handshake} and answers 200 with
  # {"access_token":A2,"refresh_token":R2}, where A2 and R2 are
  # "itos-synthetic-credential-" plus the first 32 hex digits of SHA-256 of
  # "access:"+R and of "refresh:"+R; anything else records Kind
  # "refresh-missing" and answers 400. The harness derives A2 and R2 from R
  # itself, so no value passes through the endpoint's configuration. The
  # Given's positive control sends one bearer and one refresh of its own with
  # fixture control values (never markers) and requires both receipts, so a
  # silent endpoint cannot pass row 23.
  # Surface scans reuse the slice-65 marker and base64-offset detectors, each
  # first run on its own positive-control file, over every marker of the row:
  # A and R (and A2 and R2 in row 23) and the three canaries.
  #
  # Steps. Rows 19 to 24 reuse every step whose text appears unchanged in
  # slice-65's or slice-30's rows ("a credential approval checkout with private
  # synthetic sources", "the credential approval request is ...", "a seeded
  # matching approval at generation ...", "the run preflight files are
  # snapshotted", "itos-container runs with ...", "doctor reports the
  # independently calculated credential fingerprint and complete effective
  # settings", "its credential profile is ... with exactly the sorted grants and
  # fixed targets", "doctor reports approval ... and names ...", "it exits with
  # code ...", "bare approve runs at a terminal and receives ... after the
  # review", "the sole active approval is the exact candidate at generation ...
  # in protected host state", "credential consent writes only approval state
  # and reads no source data", "approval help states ...", "the Engine API
  # journal is empty", "run refuses approval ... with exit ... and names ...",
  # "its error output says ..." and "does not say ...", "its standard output is
  # empty", "it never prompts or records approval", "credential inspection is
  # read-only with no publication or source data access" and "run preflight
  # has changed no checkout or host state"), extended only through the fixture
  # vocabulary above. No Claude-named step is generalised or renamed, and
  # credentialRunIDs, testCredentialRunRedInventory and
  # TestCredentialRunNativeStepsDefined (11 rows, 131 steps) stay unchanged.
  # Every other step text in rows 19 to 24 is new and gets exactly one new
  # definition in a new file, features/codex_run_steps_test.go, registered from
  # initializeScenario beside the credential run steps; none of their texts may
  # match an existing definition. The new Whens follow row 15's handoff
  # ("Step handoff" above: arm the observer, JSON doctor on every project, start run through
  # credentialRunProject.start with the stand-in's argv and plan nonce,
  # connectEgress where the network is allowlist, awaitAndObserve for the
  # "first" line and the live snapshot, then finish with "exit 0" and the
  # cleanup audit), keeping doctor's and run's results for the Thens even when
  # they refuse. The test commit also adds features/codex_run_definitions_test.go
  # with codexRunIDs = 22, 23 and 24 and TestCodexRunNativeStepsDefined,
  # shaped like TestCredentialRunNativeStepsDefined: every step of those rows
  # has exactly one definition, over 3 rows and 35 steps.
  #
  # Landing, @wip and evidence. The spec commit adds rows 19 to 24 @wip. The
  # implementer's test commit adds the fixtures, stand-in, endpoint handler and
  # step definitions with @wip kept. The feat commit removes @wip from rows 19
  # to 24 (scenario-moves lets only feat and fix change a live scenario's
  # tags) and makes rules 10 to 19's changes, ID-CREDENTIALS-05's included.
  # Red evidence: rows 19 to 21 locally with @wip lifted in a throwaway edit
  # (if the UID-65534 ancestors stop the approval fixture first, report an
  # environment blocker and ask for a red_scenarios dispatch); rows 22 to 24
  # only through the coordinator's red_scenarios dispatch, in the egress shard
  # that already runs this whole file (T-77). The shard keeps its 180-second
  # warning target and 600-second hang guard; three more rows may pass the
  # warning, which only warns.
  #
  # Done when, after the feat commit, each of these passes (rows 22 to 24 in
  # CI's egress engine shard, which sets the engine variables), having failed
  # with @wip lifted before the work:
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDRUN-19)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDRUN-20)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDRUN-21)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDRUN-22)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDRUN-23)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDRUN-24)$'
  #
  # Where each row fails today. Policy version 3 refuses codex-auth with
  # policy.credential_kind at /credentials/<index>/kind, exit 2, so: 19 fails at
  # "doctor reports the independently calculated credential fingerprint and
  # complete effective settings" (doctor exits 2 with no candidate); 20 fails
  # at "the credential review shows each grant, the Codex login directory and
  # the Codex disclosure before one y/N prompt" (approve stops at the policy
  # problem with no review); 21 passes its empty journal and fails at "run
  # refuses approval "changed" with exit 1", as run exits 2 on the policy; 22,
  # 23 and 24 fail at their first Then, "... the Codex source ready without a
  # login directory warning", because JSON doctor reports the policy problem
  # and run starts no worker. These are expected failures, not executed
  # evidence.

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

  # Rules 10, 11 and 13. "none" means no codex_login_warnings member and no
  # warning line; "the codex-a login directory" means exactly one warning naming
  # the directory holding c.paths["codex-a"], in JSON and on plain stderr, as
  # rule 13 writes them. The leftover temporary is what a Codex killed mid-save
  # leaves; it warns like any other entry.
  @wip @slice-66 @ID-CREDRUN-19 @local-engine-fixture @linux
  Scenario Outline: Doctor accepts a Codex login grant and warns when its directory holds anything else
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "codex" on "offline"
    And the codex-a login directory also holds "<extra>"
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated credential fingerprint and complete effective settings
    And its credential profile is "offline-credentials-v1" with exactly the sorted grants and fixed targets
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And its JSON Codex login warnings are "<warning>"
    And credential inspection is read-only with no publication or source data access
    When itos-container runs with "doctor"
    Then it exits with code 0
    And its error output has the Codex login warning line for "<warning>"

    Examples:
      | extra                            | warning                     |
      | nothing                          | none                        |
      | a regular file config.toml       | the codex-a login directory |
      | a directory sessions             | the codex-a login directory |
      | a regular file .auth.json.tmp    | the codex-a login directory |

  # Rules 11 and 12, guard 3. The new review Then requires, before exactly one
  # y/N prompt, rule 12's restriction text for the request and, in this order:
  # one grant line per kind in kind order, with codex-auth's directory line
  # right after its own; CredentialExposure; CredentialStaging only in the
  # "claude and codex" row; CredentialCodexLogin; CredentialOutput and
  # CredentialGate. D is the directory holding c.paths["codex-a"]; paths are
  # escaped as grantLines does. The help sentence is CredentialCodexLogin.
  @wip @slice-66 @ID-CREDRUN-20 @local-engine-fixture @linux
  Scenario Outline: Terminal approval shows the Codex login directory run binds read-write before consent
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "<request>" on "offline"
    When bare approve runs at a terminal and receives "y" after the review
    Then the credential review shows each grant, the Codex login directory and the Codex disclosure before one y/N prompt
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And credential consent writes only approval state and reads no source data
    When itos-container runs with "approve --help"
    Then it exits with code 0
    And approval help states "Run binds the directory of an approved codex-auth file read-write at /run/itos-container/codex-login instead of copying it; the worker can read, change and replace every file in that directory, and its changes reach the host."

    Examples:
      | request          |
      | codex            |
      | claude and codex |

  # Rule 11 through rule 3's existing path, guard 3. Without it a checkout
  # could repoint the grant at any host file and have its directory bound
  # read-write by the next unattended run. Pointers only, never paths.
  @wip @slice-66 @ID-CREDRUN-21 @local-engine-fixture @linux
  Scenario Outline: Run refuses a Codex login grant the checkout added or repointed since approval
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "<approved>" on "offline"
    And a seeded matching approval at generation "4"
    And the credential approval request is "<current>" on "offline"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the Engine API journal is empty
    And run refuses approval "changed" with exit 1 and names "itos container approve"
    And its error output says "run.approval-changed: run approval changed at <pointers>; use itos container approve"
    And its error output does not say "codex-login-"
    And its standard output is empty
    And it never prompts or records approval
    And credential inspection is read-only with no publication or source data access
    And run preflight has changed no checkout or host state

    Examples:
      | approved | current          | pointers               |
      | none     | codex            | /credentials, /profile |
      | codex    | repointed codex  | /credentials           |
      | claude   | claude and codex | /credentials           |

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

  # Rules 14 and 15, guards 1 and 2. "The fixed Codex path" in these rows is
  # /run/itos-container/codex-login. The stand-in runs in inspect mode on an
  # offline network and exits 0 on the harness's "exit 0" after status.
  # "Only host binds" reads the worker inspect: HostConfig
  # .Mounts holds the checkout anchor volume and exactly one bind, source
  # P/.codex-login, target /run/itos-container/codex-login, not read-only, no
  # options; the materialized mounts agree (RW, rprivate); no mount source is
  # P/.codex or under it; slice-14's hardening is unchanged. Status runs plain
  # and JSON while the stand-in is parked: both show the codex-auth grant line,
  # its directory line and CredentialCodexLogin, and the session record holds
  # "codex_login" equal to P/.codex-login. The surface scan covers the worker
  # inspect, every captured Engine API request and response, run's stdout and
  # stderr, both status outputs, the session's records and the checkout.
  @wip @slice-66 @ID-CREDRUN-22 @engine @linux
  Scenario: Run binds only the approved Codex login directory read-write and never exposes the login
    Given a CI Codex checkout whose host Codex home links auth.json into a private login directory, with matching "offline" approval
    And the trusted Codex stand-in, its plan and every marker detector have independent positive controls
    When the product inspects with JSON doctor then runs the Codex stand-in inspection through active plain and JSON status
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Codex source ready without a login directory warning
    And the worker's only host binds are the checkout anchor and one read-write bind of the approved login directory at the fixed Codex path with all existing hardening
    And the stand-in reports as the non-root host UID that the bound directory holds only auth.json with the source's exact hash
    And no controller-set environment or argv holds a login marker or sets CODEX_HOME
    And plain and JSON status show the codex-auth grant its login directory and the Codex disclosure and the record names that directory
    And the worker inspect Engine API traffic run output status session records and the checkout hold no login or canary marker nor any base64-offset encoding
    And run returns the observed workload exit 0 after confirmed removal of the worker and every other owned resource
    And every file under the person's Codex directories is byte for byte unchanged with the same inode and the link unchanged

  # Rules 16 and 17, guards 1 and 2: the headline. The stand-in plays Codex: its
  # argv is rule 17's line with $0 = /workspace/codex-stand-in and the prompt
  # "Reply with the single word OK.", and the worker's Config.Cmd must equal
  # ["/bin/sh", "-c", W, "/workspace/codex-stand-in", "exec", "Reply with the
  # single word OK."] with an empty Entrypoint, while docs/CLI.md holds W byte
  # for byte. "Through the owned proxy to the approved name" means the
  # stand-in's proxy is the HTTPS_PROXY run set and the receipts name
  # credential-ci.example with completed handshakes; no other bearer or refresh
  # receipt follows the Given's controls. "A new private regular file" means
  # P/.codex-login/auth.json, read by the harness after cleanup, parses as
  # exactly A2 and R2, is a regular file owned by the host UID, mode 0600, one
  # link, with an inode other than the original (the rename, not an in-place
  # write), and P/.codex/auth.json is still a symbolic link with its original
  # target. The surface scan is row 22's without status.
  @wip @slice-66 @ID-CREDRUN-23 @engine @linux
  Scenario: The documented headless Codex command line uses the bound login and its refresh reaches the host file
    Given a CI Codex checkout whose host Codex home links auth.json into a private login directory, with matching "allowlist" approval
    And the trusted Codex stand-in, its plan and every marker detector have independent positive controls
    When the product inspects with JSON doctor then runs the documented headless Codex command line with the stand-in as its harness
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Codex source ready without a login directory warning
    And the worker's command is exactly the documented Codex wrapper followed by the stand-in and its prompt
    And the stand-in reports a private CODEX_HOME under /tmp whose auth.json links to the bound login file
    And the fake endpoint received through the owned proxy exactly one product bearer whose hash is the source access token's
    And the fake endpoint received through the owned proxy exactly one product refresh whose hash is the source refresh token's
    And the stand-in reports it saved the refreshed login by renaming a temporary file over the bound auth.json
    And after cleanup the approved host auth.json is a new private regular file holding exactly the refreshed login and the host link still resolves to it
    And the login directory holds only auth.json and the other files under the person's Codex home are byte for byte unchanged
    And the worker inspect Engine API traffic run output session records and the checkout hold no login or canary marker nor any base64-offset encoding
    And run returns the observed workload exit 0 after confirmed removal of the worker and every other owned resource

  # Rule 14 and guard 4, mirroring row 10. The second project is a separate
  # checkout with its own approved version-3 policy and no grants; the
  # stand-in Given installs the stand-in and a plan of its own nonce in both
  # checkouts. Its worker
  # and the later no-grant run in the first checkout must show no mount at
  # /run/itos-container/codex-login and no mount whose source is P or under it,
  # and their stand-ins report "login":"absent". Stopping the Codex project
  # removes its worker and owned resources only; the no-grant worker is still
  # running and parked afterwards. The later run keeps the first project's
  # checkout and project identity under a new session.
  @wip @slice-66 @ID-CREDRUN-24 @engine @linux
  Scenario: Only the approved run's worker gets the Codex login directory
    Given a CI Codex checkout whose host Codex home links auth.json into a private login directory, with matching "offline" approval
    And a second independent approved version three project requests no credentials
    And the trusted Codex stand-in, its plan and every marker detector have independent positive controls
    When the product inspects both projects with JSON doctor then runs both stand-in inspections concurrently and stops the Codex project while the other remains active
    Then the native fixture verification passed and JSON doctor reported every readiness check and the Codex source ready without a login directory warning
    And the no-grant worker has no login directory bind and its stand-in reports the fixed Codex path absent
    And stopping the Codex project removes only its own resources while the no-grant worker stays running
    When the no-grant run finishes and the fixture removes the Codex project's grant and independently seeds its matching no-grant approval
    And the product runs a stand-in inspection in the Codex project's same checkout and project identity
    Then that later run has a fresh session with no login directory bind and its stand-in reports the fixed Codex path absent
    And every run confirms its owned cleanup and every file under the person's Codex directories is byte for byte unchanged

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
