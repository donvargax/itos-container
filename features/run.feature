@phase-1
Feature: Run invocation refusals
  Run requires an explicit nonempty executable after -- and refuses wrapper JSON
  before attempting startup. These local cases introduce the run command; they
  prove no container isolation or successful workload execution.

  # Authorities: docs/plans/offline-run-lifecycle.md, Arguments and JSON (T-11,
  # AC-21/22), docs/CLI.md, and docs/architecture/arc42.md, slice-7. The future
  # implementation belongs in internal/slices/run under the Slices rules. Reuse
  # the pinned kong v1.16.1 and generic UI; no engine client belongs in this item.
  # Domain tests supplement these black-box cases with I/O-free port fakes and
  # zero resource calls; a recorder alone is not runtime isolation evidence.
  # All cases are local, without @engine. Core dispatch is represented by its
  # inherited ITOS_JSON=1 at the extension entry point, never the installed itos.
  # Keep every scenario @wip for the implementer's red step-definition commit.
  # Undefined steps are not red evidence. Remove @wip for assertion-level runs
  # only after those steps exist, before implementing, then demonstrate green.

  # Existing policy fixtures are reused only as harness infrastructure. They
  # create private host directories, a TCP connection recorder (no daemon), and
  # harmless git/docker/devcontainer/sh/bash/npm executables that record calls.
  # PATH names only those executables; the generated manifest contains a host
  # hook sentinel, not permission to run it. No sandbox policy or approval exists.
  # The snapshot records checkout/host-state bytes and modes after setup. These
  # Givens only prepare fixtures; all effect checks are explicit Then steps.
  Background:
    Given policy inspection has isolated host state and a recording engine endpoint
    And inspection helper sentinels are installed
    And the policy inspection files are snapshotted

  # Required-command guidance must beat the old generic unknown-command error
  # and missing-policy errors. A later nonempty argument cannot replace an empty
  # executable, even when it looks like a wrapper flag or another separator.
  # NEW assertion: "its standard output is empty" checks zero bytes.
  @ID-RUN-01 @slice-7
  Scenario Outline: Run requires a nonempty executable after the separator
    When itos-container runs with "<arguments>"
    Then its error output says "run requires a nonempty command after --"
    And its error output says "itos container run -- <command>"
    And its error output says "itos-container:"
    And it exits with code 2
    And its standard output is empty
    And the engine recorder has no connections
    And no inspection helper sentinel was executed
    And the policy inspection files are unchanged

    Examples:
      | arguments           |
      | run                 |
      | run --              |
      | run -- ''           |
      | run -- '' git       |
      | run -- '' --json    |
      | run -- '' --help    |
      | run -- '' -- git    |

  # T-11 requires the separator, not merely a positional command. Do not infer
  # a shell or silently move arguments across the missing separator.
  @ID-RUN-02 @slice-7
  Scenario: Run refuses a command supplied without the separator
    When itos-container runs with "run git status"
    Then its error output says "run requires a nonempty command after --"
    And its error output says "itos container run -- <command>"
    And its error output says "itos-container:"
    And it exits with code 2
    And its standard output is empty
    And the engine recorder has no connections
    And no inspection helper sentinel was executed
    And the policy inspection files are unchanged

  # Existing When steps capture redirected streams. Redirection never enables
  # batch execution. Wrapper options are accepted on either side of "run", up
  # to --. A workload --no-json cannot cancel a wrapper or inherited request.
  # NEW assertion below parses the entire stdout as exactly one JSON object,
  # with schema 1, ok false, and exactly one problem with the given rule and
  # numeric exit. Require nonblank message and fix; message explains run's JSON
  # refusal and fix directs removal of both --json and ITOS_JSON=1. Allow additive
  # fields per CLI.md, but no other stdout or second document. Wording is human
  # guidance, not byte-for-byte JSON serialization. Stderr stays separate.
  # Smoke: run refuses wrapper and inherited JSON before any startup effects and keeps workload
  # flags separate
  @smoke
  @ID-RUN-03 @slice-7
  Scenario Outline: Run refuses wrapper and inherited JSON with redirected streams
    When itos-container runs with "<arguments>" and the environment "ITOS_JSON=<inherited>"
    Then its run JSON reports exactly one refusal with rule "run.json-unsupported" and exit 2
    And it exits with code 2
    And its error output says "itos-container:"
    And its error output says "run"
    And its error output says "JSON"
    And the engine recorder has no connections
    And no inspection helper sentinel was executed
    And the policy inspection files are unchanged

    Examples:
      | arguments                  | inherited |
      | --json run -- git           | 0         |
      | run --json -- git           | 0         |
      | run -- git                  | 1         |
      | run --json -- git --json    | 0         |
      | run --json -- git --no-json | 0         |
      | run -- git --json           | 1         |
      | run -- git --no-json        | 1         |
      | run -- --no-json            | 1         |
      | --json run -- git --no-json | 1         |

  # NEW When step: the same literal argv/environment as runWith, but stdin and
  # stdout are a real pseudoterminal; stderr is captured independently. Allocate
  # and verify the terminal before launching the binary, drain its output, and
  # close/reap it with a bounded harness deadline. Do not fake TTY detection or
  # merge stderr into the JSON channel. A fixture failure is a failure, no skip.
  # Select github.com/creack/pty v1.1.24 for this test-only fixture on the initial
  # Linux target: maintained PTY allocation avoids handwritten ioctl/session
  # plumbing. Preserve its MIT notice; pin it when the implementer adds steps.
  # Source: https://github.com/creack/pty/releases/tag/v1.1.24 . Existing pinned
  # golang.org/x/term v0.46.0 can verify terminal descriptors. This selection
  # adds no runtime dependency, engine access, or additional host support claim.
  # @linux excludes this fixture before setup on other platforms; portable
  # refusal cases still run there. Allocation failures on Linux remain failures.
  @ID-RUN-04 @slice-7 @linux
  Scenario Outline: Run refuses JSON at a terminal as it does with redirected streams
    When itos-container runs at a terminal with "<arguments>" and the environment "ITOS_JSON=<inherited>"
    Then its run JSON reports exactly one refusal with rule "run.json-unsupported" and exit 2
    And it exits with code 2
    And its error output says "itos-container:"
    And its error output says "run"
    And its error output says "JSON"
    And the engine recorder has no connections
    And no inspection helper sentinel was executed
    And the policy inspection files are unchanged

    Examples:
      | arguments                  | inherited |
      | --json run -- git           | 0         |
      | run --json -- git --no-json | 0         |
      | run -- git --no-json        | 1         |

  # Interface choice for competing invocation failures: the requested JSON
  # refusal wins over missing argv/separator. Emit the single T-11 refusal,
  # never a usage object, combined problem list, or a plain-text-only error.
  @ID-RUN-05 @slice-7
  Scenario Outline: A JSON request is refused even when the command is missing
    When itos-container runs with "<arguments>" and the environment "ITOS_JSON=<inherited>"
    Then its run JSON reports exactly one refusal with rule "run.json-unsupported" and exit 2
    And it exits with code 2
    And its error output says "itos-container:"
    And its error output says "run"
    And its error output says "JSON"
    And the engine recorder has no connections
    And no inspection helper sentinel was executed
    And the policy inspection files are unchanged

    Examples:
      | arguments        | inherited |
      | --json run       | 0         |
      | run --json --    | 0         |
      | run --json -- '' | 0         |
      | run              | 1         |
      | run --           | 1         |
      | run -- ''        | 1         |
      | run --json git   | 0         |

  # Slice-8 preflight and frozen publication (AC-02/03/04/05/06/38/41).
  # Authorities: the charter, arc42 Foreground run steps 1/2, decision 0003,
  # features/approval.feature's canonical settings/storage/frozen-input contracts,
  # and the coordinator's settled slice-8 decisions. Preserve slice-7's JSON and
  # argv precedence. Reuse strict policy/manifest/readiness and slice-4's identity,
  # canonicalization and approval selection; do not add a second resolver/loader.
  #
  # Refusal ordering and journal contract:
  # Invalid invocation/input and approval failures decidable without a daemon
  # leave the Engine API journal EMPTY. Inspect local checkout identity, files,
  # effective host IDs and protected active approval first. Compare locally known
  # canonical fields with that record before engine access; this is a preliminary
  # refusal check, never enough to establish matching approval. Missing, corrupt,
  # unsafe or locally changed approval must not need a reachable daemon.
  # Compare validated effective values, never raw policy/manifest bytes. Equivalent
  # spelling must reach fresh engine inspection and publish the SAME approved
  # canonical snapshot; ID-RUN-13 supplies this positive control for local matching.
  # In particular, a changed manifest image reference is locally known: refuse
  # before inspecting either image. A missing cached image or changed inspected
  # image config digest with the SAME requested reference needs engine inspection.
  # Never fill unobserved engine/image fields from approval to claim a match.
  # Checks needing daemon/image observations MAY inspect. Permit only HEAD/GET
  # ping, GET version/info and GET inspection of the exact requested image, with
  # the existing SDK negotiation. No mutation, pull, build, alternate image or
  # helper execution is permitted, even on a failed/redirected request. Revalidate
  # checkout/socket/daemon identities as readiness already requires. Preflight
  # refusals before publication publish no snapshot and never prompt, write consent
  # or repair unsafe state. The later unimplemented-startup refusal follows a
  # successful preflight and DOES retain its durable snapshot (ID-RUN-13/19).
  # ID-RUN-08/09/10 require an empty journal; ID-RUN-11/12 require a nonempty
  # inspection-only journal. ID-RUN-14 names the required class for each change.
  # An empty journal cannot satisfy an inspection-only expectation. Check each
  # invocation's own journal, not the combined requests of a multi-run scenario.
  # Empty-journal process cases also assert zero connections to the selected
  # Unix API fixture, so connecting without sending a request cannot pass.
  #
  # Effective UID identifies the host user; root is refused. Effective UID/GID
  # override all image Config.User values. Both manifest users must equal that
  # UID or be omitted and resolve to it. Never use USER/LOGNAME/UID/GID/SUDO_* as
  # identity, look up image usernames, inherit supplementary groups or chown.
  #
  # Presentation choice: preserve shared prerequisite rule IDs, subjects, exits,
  # messages and fixes (docs/decisions/0004-share-inspection-diagnostic-contracts.md),
  # including doctor.* names; do not flatten them into run.approval-invalid.
  # Plain run stderr, prefixed itos-container:,
  # identifies the rule, safe field/path/image subject and actionable guidance.
  # No new JSON mode. Empty stdout holds before any workload exists. Missing,
  # locally changed, invalid and superseded approval retain exit 1 and explicit
  # itos container approve guidance. Identity root/mismatch exit 1; unavailable
  # IDs exit 3, with the existing approval.identity.* rules. Never print raw
  # rejected values, argv, host environment or engine response bodies.
  #
  # Publication choice: a snapshot is immutable material for later sessions,
  # not a session ID, ownership record, current-approval substitute or run permit.
  # Store it at snapshots/<project>/<generation>.json under the SAME protected
  # itos-container state root as approval. project/generation come only from
  # slice-4's successful atomic Freeze, never from argv or checkout path text.
  # Reuse its canonical envelope {schema:1,project,generation,fingerprint,settings}
  # and validation/size/depth rules, with settings the exact selected canonical
  # object. Store no timestamp, argv, inherited environment or workload output.
  # This choice avoids allocating lifecycle/session IDs before their owning spec.
  # Later session records may reference this material; retention here cannot
  # authorize a future run without full fresh preflight and current approval.
  #
  # Apply slice-4's outside-checkout, pinned/no-follow, ownership, safe-ancestor,
  # link-count and regular-file rules to snapshot paths too: effective-UID-owned
  # 0700 directories, 0600 files, independent of umask. Never chmod/chown existing
  # unsafe state. Serialize publication per project; write a private temporary
  # file, check complete writes, fsync it, atomically publish, fsync the parent
  # and persist any newly created ancestor directory entries before returning a
  # usable result. An existing identical, safely validated snapshot is reusable
  # without rewriting its bytes/inode/mtime; a conflicting or malformed record
  # refuses, never overwrites. Concurrent publishers cannot expose partial bytes
  # or replace one another's valid snapshot. Re-establish durability on reuse
  # before returning, including after a previous parent-fsync uncertainty.
  #
  # Publication consumes only the independent Frozen value. Return the exact
  # frozen value and durable snapshot reference to run's later startup boundary;
  # no checkout reread or current.json alias may supply that handoff. Freeze's
  # atomic active-generation check is the selection point: replacement before it
  # refuses as superseded, replacement after it cannot change selected settings.
  # Later approval or request edits neither rewrite A nor widen A's handoff.
  # A fresh invocation must revalidate even when A's snapshot already exists.
  #
  # Snapshot path/ownership/link failures use run.snapshot.unsafe, corrupt or
  # conflicting records run.snapshot.invalid (exit 1); publication I/O failures
  # use run.snapshot.write (exit 75). Give safe host-state guidance, never suggest
  # chmod/chown or automatically approve. Before publication, failure leaves no
  # final snapshot; after rename/parent-fsync uncertainty it may leave a COMPLETE
  # record but returns no usable snapshot/handoff and never claims success.
  # Existing approval and unrelated snapshots stay unchanged. No resource call
  # can follow either refusal. Temporary files are never accepted as snapshots.
  #
  # Scope and implementation boundary:
  # Extend internal/slices/run/{command,domain,port,<named adapter siblings>}.
  # Shared preflight composition, frozen values and protected snapshot storage
  # belong in the existing approval/readiness engines under the Slices rules.
  # Keep all I/O behind ports, assemble only in cmd, and run shared contracts
  # against I/O-free port/porttest fakes and actual adapters. Reuse pinned
  # github.com/moby/moby/client v0.6.2 and api v1.56.1 for inspection, existing
  # parsers/canonical codec/store protections, Go 1.27.3 file/JSON/hash APIs and
  # golang.org/x/sys v0.48.0 for unavailable no-follow/locking calls. No new
  # dependency, hand-written parser/client, allowlist change or production test
  # switch. Pass OS as a value. No worker create/start, intent/recovery schema,
  # stop/status promise, resource budget change, hooks or runtime proof here.
  #
  # Successful preflight still reaches the exit-3 unimplemented-startup refusal
  # and existing doctor --policy-only guidance; that guidance is not permission.
  # Slice-8 supersedes ONLY the blanket unchanged-host-state expectations of
  # ID-RUN-06/07 and ID-APPROVAL-26: the implementer replaces them with exact
  # snapshot-only changes, preserving argv ownership, no engine mutation/pull,
  # no checkout/approval rewrite, no helpers, empty stdout and the interim refusal.
  # Their unrelated policy fixture must be snapshotted/compared with the expected
  # new snapshot accounted for. Do not re-tag or weaken those live scenarios.
  # Sibling feature edits belong to implementation, not this specification commit.
  #
  # Fixture and new-step handoff:
  # Existing approval checkout/seed, image Config.User, misleading identity env,
  # generic CLI, refusal, journal and sentinel steps are reused unchanged. All
  # run-preflight/snapshot-specific phrases below are NEW. The Background's TCP
  # trap is separate from the Unix HTTP Engine API journal, never a substitute.
  # The approval checkout also replaces PATH, so the Background's helper tools
  # are no longer selected. Install the existing executable marker fixtures in
  # that checkout and its selected PATH before seeding approval/checkpointing;
  # check both recorders. Marker Givens write harmless tools/hooks/build inputs,
  # never run them. The new multi-run assertions check this active recorder too.
  # @local-engine-fixture selects Linux amd64 before setup. Every slice-8 scenario
  # using the real disk store also carries @linux, including memory/disk contracts
  # ID-RUN-15/16/18. ID-RUN-10 uses I/O-free ports and remains portable. No real
  # Docker or operator state is used. Seed canonical approvals from the independent
  # fixture oracle, never by invoking approve, and snapshot only AFTER all edits.
  # New checkpoint steps capture bytes, mode, owner, links, inode and mtime of
  # checkout/approval/outside targets; ignore access times and API journals.
  # Refusal assertions compare the entire before/after tree, including absence
  # of any new snapshot or lock, and absence of all helper markers/chown effects.
  # Positive assertions allow only the specified snapshot subtree/locking entries.
  # Allow parent-directory mtime changes and link-count increases due to the new
  # subdirectories only; preserve existing directory modes, owners and inodes.
  # Preserve every existing regular file's bytes, mode, owner, links, inode and
  # mtime. Never follow symlinks or open FIFOs while checkpointing; observe them
  # with lstat/readlink like slice-4.
  # The NEW child-umask Given records only a launch option. Apply it to the product
  # child with the existing trusted test-wrapper pattern, preserving literal argv;
  # do not change the test process's umask or create fixtures under that mask.
  #
  # Local-defect Givens change one named fixture field/file only. Local approval
  # conditions below mean absent state, a copy only inside checkout, malformed
  # current.json, a different literal APP environment, historical A plus active B,
  # or 0644 current.json as named. For "manifest image differs from A", seed A
  # first, then change only manifest.image to the same repository with a different
  # valid sha256 digest. Keep current.json and the API fixture's cached image A
  # unchanged; no replacement image is prepared or acquired. This is a local
  # approval mismatch even though inspecting the replacement would fail readiness.
  # No Given calls the product or asserts it.
  # ID-RUN-13's NEW input-spelling Given runs AFTER seeding approval A. "unchanged"
  # leaves both files alone; other values reuse slice-4's approvalEdit fixture
  # transformations: reorder policy keys and add comments/whitespace, spell out
  # default workspaceFolder and empty containerEnv, omit the explicit matching
  # manifest users, or replace a character in manifest.image with its equivalent
  # JSON Unicode escape. These edits touch only the temporary request files.
  # Retain the original seed's expected settings/fingerprint/generation; do not
  # reseed approval or recalculate the expected snapshot from the edited files.
  # Each baseline uses the default workspace and empty environment, so those
  # explicit defaults are equivalent. The omitted-user row starts with BOTH
  # explicit host-UID fields. The image's decoded reference must stay unchanged,
  # including in the API fixture; string escaping cannot select another image.
  # Checkpoint after the edit so snapshot-only effects exclude fixture writes.
  # Engine-defect Givens modify only the synthetic API responses after seeding
  # approval: blank info.ID; version product Podman; version/info architecture
  # arm64; image 404; RepoDigests containing only a different digest; image arm64;
  # missing Config; or devcontainer.metadata [{"containerUser":"1000"}].
  # Read-only journal assertions require at least one inspection request
  # where stated, and reject EVERY other request, even one answered with failure.
  # Validate method, version-normalized path and an empty query string for every
  # request, reusing the existing journal allowlist rather than counting verbs.
  # Require version/info observations for daemon refusals and the exact pinned
  # image inspection for image refusals; do not require image access after an
  # earlier daemon refusal or fix the number of SDK negotiation/recheck calls.
  # Paused-response actions wait for the barrier OR process exit with a bounded
  # harness deadline; missing inspection must reach Then, never hang in setup.
  # Replacements are wholly inside the temporary parent and captured before resume.
  #
  # A run-preflight problem assertion checks the actual process exit, rule, subject,
  # cause and fix on stderr, empty stdout and no startup-success/prompt claim.
  # Subject aliases "checkout path", "requested image" and "snapshot path" mean
  # the actual fixture root, pinned image reference and protected snapshot path;
  # compare their safely escaped rendering, never those literal alias words.
  # Exact wording is not fixed beyond existing required guidance. Snapshot
  # assertions decode the WHOLE record and independently calculate bytes/hash,
  # project, generation, resolved UID/GID, modes/owner and placement; finding any
  # file or searching for a substring is insufficient. Check the immutable record
  # after each invocation, not only after the last one. Multi-run When steps
  # capture each result and observation even when the first invocation refuses.
  # ID-RUN-14 deletes or truncates only current.json for its approval-state edits;
  # it leaves the first snapshot intact. Capture the edited state before run two,
  # so an unchanged-approval assertion never attributes the fixture edit to run.
  # Its "manifest requests another digest" edit changes only manifest.image as
  # above. "cached image config digest" instead changes only the API's image Id
  # to another valid sha256 digest, retaining the manifest reference and attested
  # RepoDigests. The latter therefore requires inspection to find the mismatch.
  # Partition API requests by invocation; run one's inspections cannot hide a
  # forbidden call or supply a missing observation in run two's journal.
  # The second-run assertion's "empty" class also requires zero connections in
  # that invocation; run one's connection count is excluded, not reset globally.
  # ID-RUN-19 requires ping, version, info and the exact requested image inspection
  # in EACH run's own journal, including the third run reusing an existing record.
  # All other requests fail. For concurrent children sharing the same approved
  # endpoint, the Linux Unix-socket fixture records connections by peer PID and
  # associates requests with the child process; do not infer ownership from timing
  # or split a combined journal arbitrarily. This is test-only observation, with
  # no product flag/header or different endpoint that would change approval.
  # Hold each child's first image response until both children reach that barrier
  # or exit, then release them; use a bounded harness deadline and retain early
  # exits for Then. Start the third child only after both previous children exit.
  #
  # Contract scenarios use a test-only cmd assembly of the REAL run preflight and
  # shared approval/snapshot contracts, like the existing slice-4 contract probe.
  # Root/unavailable IDs are supplied through identity ports, never privilege or
  # environment overrides. Selection/handoff barriers are port-bound test support,
  # not product flags. Exercise publication faults with the same suite against
  # the memory fake AND filesystem adapter in a temporary tree; adapter-specific
  # I/O fault seams must drive real file writes/fsync/rename, not fake verdicts.
  # Feature steps read subprocess results, never import/read production source.
  # Thin compileable unavailable stubs are allowed in the red step commit.
  # Every action retains early failure as data and reaches its Then assertion.
  # The A/B contract actions install B's valid request and active record before
  # the fresh invocation. For the post-selection action, mutate the caller's
  # input and copies returned to consumers during the When, retain the original
  # handoff, and observe both snapshots; the Then steps only compare observations.
  # "No checkout reads after selection" applies within each invocation, not to
  # the next invocation's required fresh preflight. Contract positive publication
  # and independence controls run against both memory and disk stores as faults do.
  # ID-RUN-18 captures the first result and visible record BEFORE clearing the
  # fault, then retries full fresh preflight against the same store/state. The
  # cleared-fault retry is a positive control, not permission to retry a failed
  # write inside the first invocation. Record file and required directory fsyncs
  # on the fake and real adapter; a retry handoff must follow successful durability
  # operations, even when the first attempt left a complete reusable snapshot.
  # Compare that record's bytes/inode/mtime across retry; never delete it to force
  # the fresh-file path. A failure before any first snapshot exists still reaches
  # Then; it must not become a setup failure in the retry or visibility checks.
  #
  # Commit steps red first with @wip; run each example locally with @wip removed
  # and require assertion-level red, then green after implementation. No @engine
  # case is added. Expected failures below are a handoff, NOT observed red proof.

  # Current run collapses all prerequisite diagnostics into approval invalid.
  @slice-8 @ID-RUN-08 @local-engine-fixture @linux
  Scenario Outline: Run preserves local validation refusals before engine inspection
    Given an approval checkout and isolated host state
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And a seeded matching approval at generation "1"
    And run preflight has local defect "<defect>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then run reports preflight problem "<rule>" with exit <exit> and subject "<subject>"
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And run preflight has changed no checkout or host state
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | defect                                      | rule                       | exit | subject                     |
      | policy is missing                           | policy.missing             | 2    | itos-container.yaml         |
      | policy requests network mode online         | policy.network_mode        | 2    | /network/mode               |
      | selected manifest is missing                | manifest.missing           | 2    | .devcontainer/devcontainer.json |
      | manifest has a duplicate image key          | manifest.duplicate         | 2    | /image                      |
      | embedded .git is a symlink outside checkout  | doctor.checkout.path       | 1    | checkout path               |

  # A missing or changed approval stops run after its read-only inspection, with exit 77 and
  # the review on standard output (slice-97); an invalid one is refused locally with exit 1.
  @slice-8 @ID-RUN-09 @local-engine-fixture @linux
  Scenario Outline: Run stops for a missing or changed approval after inspection and refuses an invalid one locally
    Given an approval checkout and isolated host state
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And run preflight has local approval condition "<condition>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the run's Engine API journal is "<journal>"
    And run refuses approval "<reason>" with exit <exit> and names "itos container approve"
    And its error output says "run.approval-<reason>"
    And the run's standard output is "<output>"
    And run preflight has changed no checkout or host state
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | condition                              | reason  | exit | journal         | output     |
      | no host approval                       | missing | 77   | inspection only | the review |
      | approval only inside the checkout      | missing | 77   | inspection only | the review |
      | truncated active approval              | invalid | 1    | empty           | empty      |
      | manifest environment differs from A    | changed | 77   | inspection only | the review |
      | manifest image differs from A          | changed | 77   | inspection only | the review |
      | historical A with active B             | changed | 77   | inspection only | the review |
      | active approval has mode 0644          | invalid | 1    | empty           | empty      |

  # The real run entry currently flattens these failures, and inspects the engine
  # before resolving host identity. The contract first checks the specific cause.
  @slice-8 @ID-RUN-10
  Scenario Outline: Run refuses unusable effective host identity before engine access
    Given a run preflight contract fixture with effective UID "<uid>" and GID "<gid>"
    When the run preflight contract receives valid explicit argv
    Then the run preflight contract reports "<rule>" with exit <exit>
    And the run preflight contract made no engine call, snapshot write or startup handoff

    Examples:
      | uid         | gid         | rule                          | exit |
      | 0           | 1000        | approval.identity.root        | 1    |
      | unavailable | 1000        | approval.identity.unavailable | 3    |
      | 1000        | unavailable | approval.identity.unavailable | 3    |

  # These refusals need inspection; an empty journal would be the wrong oracle.
  # Current run returns generic approval invalid instead of each shared cause.
  @slice-8 @ID-RUN-11 @local-engine-fixture @linux
  Scenario Outline: Engine and cached image refusals preserve their cause without acquisition
    Given an approval checkout and isolated host state
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And a seeded matching approval at generation "1"
    And run preflight has engine observation "<observation>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then run reports preflight problem "<rule>" with exit <exit> and subject "<subject>"
    And the run Engine API journal contains inspection requests only
    And no engine mutation or image acquisition was attempted
    And run preflight has changed no checkout or host state
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | observation                       | rule                   | exit | subject                  |
      | missing daemon ID                 | doctor.engine.identity | 1    | DOCKER_HOST              |
      | engine reports linux arm64        | doctor.image.platform  | 1    | requested image          |
      | requested image returns not found | doctor.image.missing   | 3    | requested image          |
      | image reports linux arm64         | doctor.image.platform  | 1    | requested image          |
      | image response has no Config      | doctor.image.inspect   | 75   | requested image          |

  # Existing readiness detects these races, but run loses their diagnostic.
  @slice-8 @ID-RUN-12 @local-engine-fixture @linux
  Scenario Outline: Run refuses identity substitution during inspection before freezing
    Given an approval checkout and isolated host state
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And a seeded matching approval at generation "1"
    And run preflight pauses the Engine API before its image response
    And the run preflight files are snapshotted
    When run starts and the fixture replaces "<identity>" before releasing the image response
    Then run reports preflight problem "<rule>" with exit 1 and subject "<subject>"
    And the run Engine API journal contains inspection requests only
    And run preflight has changed no checkout or host state apart from the fixture replacement
    And no engine mutation or image acquisition was attempted
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | identity            | rule                    | subject       |
      | checkout root       | doctor.checkout.changed | checkout path |
      | embedded .git       | doctor.checkout.changed | checkout path |
      | daemon ID           | doctor.engine.changed   | DOCKER_HOST   |
      | socket device/inode | doctor.engine.changed   | DOCKER_HOST   |

  # Current run discards Frozen and writes nothing; the snapshot assertion fails.
  # Image user is excluded from canonical settings; changing it cannot choose UID.
  # Equivalent request edits after approval exercise local comparison without
  # weakening changed-input refusals or allowing cached engine observations.
  @slice-8 @ID-RUN-13 @local-engine-fixture @linux
  Scenario Outline: Approved preflight publishes exact settings with host identity
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And the run manifest users are "<users>"
    And the inspected image Config.User is "<image-user>"
    And misleading USER, LOGNAME, UID, GID, SUDO_UID and SUDO_GID fixture values
    And a seeded matching approval at generation "1"
    And the run input spelling is "<spelling>"
    And the run child has umask "<umask>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload '' 'two words' --json"
    Then the protected run snapshot is exactly the independently calculated approval at generation "1"
    And the snapshot resolves both manifest users to the effective UID and binds the effective GID
    And run completes the inspected owned foreground worker with exit zero
    And its standard output is empty
    And it never prompts or records approval
    And only protected snapshot intent and public session records were added without chown or checkout changes
    And the local foreground journal contains only inspections and owned worker operations
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | users              | image-user | umask | spelling                                         |
      | omitted            |            | 0000  | unchanged                                        |
      | omitted            | 0:0        | 0000  | unchanged                                        |
      | effective host UID | root       | 0000  | unchanged                                        |
      | effective host UID | 9999:8888  | 0000  | unchanged                                        |
      | omitted            |            | 0777  | unchanged                                        |
      | omitted            | 0:0        | 0777  | unchanged                                        |
      | effective host UID | root       | 0777  | unchanged                                        |
      | effective host UID | 9999:8888  | 0777  | unchanged                                        |
      | omitted            | root       | 0000  | reordered keys with comments and whitespace       |
      | effective host UID | root       | 0000  | equivalent JSON string escaping                  |

  # A cached snapshot must never become an alternate approval/readiness source.
  # Capture the first run's snapshot before editing; today it is absent.
  @slice-8 @ID-RUN-14 @local-engine-fixture @linux
  Scenario Outline: A later run revalidates even when a frozen snapshot exists
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And a seeded matching approval at generation "1"
    And the run preflight files are snapshotted
    When run is invoked, the fixture changes "<change>", and run is invoked again
    Then the first run published the exact protected snapshot for generation "1"
    And the second run reports "<rule>" with exit <exit> and journal "<journal>"
    And the first snapshot and active approval were not rewritten by either run
    And the second run published no snapshot and made no startup handoff
    And the first run completed owned execution and the second made no startup effects
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | change                           | rule                 | exit | journal         |
      | active approval is removed       | run.approval-missing | 77   | inspection only |
      | active approval is truncated     | run.approval-invalid | 1    | empty           |
      | literal manifest environment     | run.approval-changed | 77   | inspection only |
      | manifest requests another digest | run.approval-changed | 77   | inspection only |
      | daemon ID at the same endpoint   | run.approval-changed | 77   | inspection only |
      | cached image config digest       | run.approval-changed | 77   | inspection only |
      | requested image becomes absent   | doctor.image.missing | 3    | inspection only |

  # Exercise run's actual selection-to-publication ordering, not just slice-4's
  # already-proven Select refusal. A fresh B result must publish as a control.
  @slice-8 @ID-RUN-15 @linux
  Scenario: Superseded selection cannot publish while a fresh selection can
    Given a run preflight contract with independently seeded approvals A and B
    When approval B replaces A after run inspects A but before frozen selection and a fresh run selects B
    Then the fresh run publishes exactly B and returns its durable frozen handoff
    And the stale run reports "run.approval-superseded" with exit 1 and approve guidance
    And the stale run published no snapshot and made no startup handoff
    And neither contract run attempted engine mutation or image acquisition

  # After Freeze succeeds, later changes cannot alter snapshot or returned input.
  # The controller's subsequent phase receives the durable value, not file paths
  # from which to reconstruct settings. No real workload is run by this contract.
  @slice-8 @ID-RUN-16 @linux
  Scenario Outline: Snapshot and handoff retain selected settings after later edits
    Given a run preflight contract with independently seeded approvals A and B
    When run selects A, the fixture makes "<change>" before publication and handoff, and a fresh run follows with B's approved inputs
    Then the published snapshot and startup handoff contain exactly A's canonical bytes and approval identifiers
    And the snapshot and retained handoff are unchanged by the fixture's caller-input and returned-buffer mutations
    And no checkout settings are read after frozen selection
    And a fresh run of approved B publishes B without changing A
    And neither contract run attempted engine mutation or image acquisition

    Examples:
      | change                                         |
      | policy now requests forbidden online networking |
      | manifest now requests a forbidden extra mount   |
      | active approval is replaced by B                |

  # Only the snapshots subtree is unsafe; valid approval remains readable.
  # Today run ignores this subtree and reaches exit 3 instead of this refusal.
  @slice-8 @ID-RUN-17 @local-engine-fixture @linux
  Scenario Outline: Snapshot publication refuses unsafe or conflicting existing state
    Given an approval checkout and isolated host state
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And a seeded matching approval at generation "1"
    And the run snapshot path has "<defect>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then run reports preflight problem "<rule>" with exit 1 and subject "snapshot path"
    And run preflight has changed no checkout or host state
    And no engine mutation or image acquisition was attempted
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | defect                               | rule                 |
      | snapshots directory is a symlink      | run.snapshot.unsafe  |
      | project directory is a symlink        | run.snapshot.unsafe  |
      | project directory has mode 0777       | run.snapshot.unsafe  |
      | final record is a symlink             | run.snapshot.unsafe  |
      | final record is a FIFO                | run.snapshot.unsafe  |
      | final record has another hard link    | run.snapshot.unsafe  |
      | final record has mode 0644            | run.snapshot.unsafe  |
      | final record is truncated JSON        | run.snapshot.invalid |
      | final record contains other settings  | run.snapshot.invalid |

  # Same contract runs against memory and disk, with real run error translation.
  # Current run has no publication stage, so cannot report a publication failure.
  @slice-8 @ID-RUN-18 @linux
  Scenario Outline: Failed durable publication never yields a usable startup input
    Given a run snapshot contract with publication failure "<failure>"
    When approved run preflight attempts publication through each store implementation and fresh preflight retries after the fault is cleared
    Then each first run reports "run.snapshot.write" with exit 75 and returns no durable handoff
    And each first attempt leaves final snapshot "<visible>" and no partial snapshot is accepted
    And each retry returns exactly A's frozen handoff only after durable snapshot publication
    And any complete snapshot left by the first attempt is reused without changing its bytes, inode or mtime
    And active approval, prior snapshots and outside targets remain unchanged
    And no failed attempt made a later startup call
    And neither attempt made an engine mutation or image acquisition call

    Examples:
      | failure                    | visible                    |
      | private file creation      | absent                     |
      | short write                | absent                     |
      | file fsync                 | absent                     |
      | rename                     | absent                     |
      | parent directory fsync     | absent or complete A       |
      | new ancestor fsync         | absent or complete A       |

  # This positive control prevents a publisher from satisfying all fault cases
  # by always refusing. Compare each process's result and independently read file.
  @slice-8 @ID-RUN-19 @local-engine-fixture @linux
  Scenario Outline: Repeated and concurrent preflights reuse one complete immutable snapshot
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And a seeded matching approval at generation "1"
    And the run preflight files are snapshotted
    When two runs for the same approval execute "<schedule>" and a third run follows
    Then all three runs observe the same exact protected snapshot for generation "1"
    And all three complete owned foreground execution with exit zero and empty stdout
    And each run's Engine API journal contains fresh inspection and only its owned worker operations
    And the final snapshot is never partial and its inode and mtime remain unchanged after publication
    And the active approval bytes and generation are unchanged
    And only protected snapshot intent and public session records were added without chown or checkout changes
    And the local foreground journal contains only inspections and owned worker operations
    And no inspection helper sentinel was executed
    And no executable marker was created

    Examples:
      | schedule     |
      | sequentially |
      | concurrently |

  # Slice-98: run goes through the devcontainer CLI. Step 4 of the move onto the CLI (the person,
  # 2026-12-04, "Go"; docs/charter.md, "The devcontainer CLI spike reported; steps 3 and 4
  # approved"). This block adds no guard beyond what the owner approved for step 4: the read-only
  # root, cap-drop ALL, no-new-privileges, a pids limit, three tmpfs mounts, network none, and a
  # fresh /etc/environment file per run. Everything below is @wip until the fix commit; the old
  # engine-path scenarios it supersedes are listed after the block and go in that same commit.
  #
  # The flow, after the approval of slice-97 matches or a terminal yes publishes it (unchanged):
  # 1. Run makes a fresh run ID (32 lowercase hex digits) and a private directory for it in the
  #    product's control state, outside the checkout (0700; its files 0600 but the /etc/environment
  #    file, below). Under it run writes the generated configuration "override.json".
  # 2. override.json is the project's devcontainer.json (comments and trailing commas read as the
  #    CLI reads them) with the product's layer added, and nothing else changed or removed. The
  #    layer: runArgs gets, after the project's own runArgs, exactly
  #      --cap-drop=ALL  --security-opt=no-new-privileges  --pids-limit=4096  --read-only
  #      --network=none  --tmpfs=/tmp  --tmpfs=/var/devcontainer  --tmpfs=<the remote user's home>
  #    where the home is /root for remoteUser (else containerUser, else the image's configured
  #    User, else root) "root" and /home/<name> otherwise, with the option "mode=1777"; and, last,
  #    --mount=type=bind,source=<run dir>/environment,target=/etc/environment, a bind of the run's
  #    empty file at /etc/environment (slice-111: in runArgs and not in mounts, because the CLI
  #    records mounts in the label of the features image, whose tag is stable, and a per-run path
  #    there made every run build a new image). A project runArgs entry the layer sets itself
  #    (--network, --net, --pids-limit, --read-only, a --tmpfs at the layer's paths) is replaced by
  #    the layer's, since docker refuses a second network. The file is created per run, empty, mode 0666 (the spike: a root with every
  #    capability dropped cannot write a file only its owner can). No other key is added; every
  #    key the project wrote stays, `privileged` and `capAdd` included, since approval covered it.
  # 3. Run calls, one after the other, each with stdin from /dev/null, the working directory "/" and
  #    the environment of slice-97's read (names exactly DOCKER_HOST HOME PATH, so what was
  #    approved is what runs, and from slice-111 BUILDX_NO_DEFAULT_ATTESTATIONS=1 beside them, in the
  #    read as well, so a ${localEnv:...} resolves alike in both and a
  #    containerd image store gives the features image one ID for every run of an approval):
  #      devcontainer up   --workspace-folder <root> --config <project file> --override-config <override.json> --id-label <label>
  #      devcontainer exec --workspace-folder <root> --config <project file> --override-config <override.json> --id-label <label> true
  #      devcontainer exec --workspace-folder <root> --config <project file> --override-config <override.json> --id-label <label> <argv>
  #    <label> is itos-container.run=<run ID>. The check exec exists because up can report success
  #    after a silent failure (spike, d6). A real-CLI finding of this item (0.86.0): --config
  #    pointing outside the checkout refuses a project-local feature ("Resolved path must be a child
  #    of the .devcontainer/ folder"), so the item's "passed with --config" cannot hold; the project's
  #    file stays --config, which keeps every relative path and local feature resolving as the
  #    approved read resolved them, and the generated file is --override-config, which replaces
  #    the file's content and keeps its location. This reopens the item's wording for the owner.
  # 4. The run's exit code is the command's. up or the check failing is exit 1 (rule run.up-failed
  #    or run.check-failed), with the CLI's standard error, at most its last 64 KiB, on run's standard
  #    error, and the command not run. Standard output and error of the command pass through.
  # 5. On every ending (exit, failure, SIGINT, SIGTERM) run removes what carries the label: it
  #    lists containers filtered by that exact label through the engine (the CLI has no down) and
  #    force-removes each one, each call within the ten-second call limit, then deletes the run
  #    directory. A container with any other label is never touched. A removal that fails is exit 75
  #    (rule run.cleanup-temporary, naming the label), unless the command's own nonzero exit was
  #    observed: that exit wins, as it does today ("An observed nonzero workload exit wins").
  # 6. Run keeps slice-8's frozen snapshot publication. It writes no session intent, no public
  #    session record, no volume and no checkout anchor, and starts no proxy: the label is the
  #    only ownership. Stop and recovery of a run whose controller died are not in this slice.
  #
  # Bounds (STANDING.md:233-235): the check exec, the command's startup and every engine call keep
  # the ten-second call limit. `devcontainer up` builds or pulls and cannot: the spike measured 203 s
  # cold (235 s with --build-no-cache), 16 to 68 s with the images cached and the container gone, and
  # 0.5 to 1.7 s warm. The owner settled it (docs/charter.md, "`devcontainer up` gets 600 seconds,
  # 2026-12-08", and STANDING.md): up alone gets 600 s, the startup budget of 120 s covers everything
  # but up, and an up past its bound is exit 75, rule run.startup-timeout, process group killed, label
  # removed. Every other call keeps 10 s. No scenario below waits that long.
  #
  # The scenarios say "a local Engine API fixture that lists and removes containers by label",
  # not the old "a local owned foreground Engine API fixture", whose handler serves the old create
  # and attach path and stays until the fix commit removes the scenarios that use it.
  #
  # Step definitions (NEW, for the red turn): the fake CLI (features/testdata/devcontainer) learns
  # up and exec: it appends each call to its journal with the file its stdin was (/dev/null or
  # not), reports a container for the label to the engine fixture on up, and takes its codes and
  # standard error from the report. The local Engine API fixture answers a list filtered by
  # label and a force-remove, and its journal lists both. "the run's label" is read from the up
  # call's argv. Real-CLI rows are in offline.feature (@engine).

  @slice-98 @ID-RUN-21 @local-engine-fixture @linux
  Scenario: A run approves, brings the container up with a generated configuration, checks it and runs the command
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And the run preflight files are snapshotted
    And the policy inspection files are snapshotted
    When itos-container runs with "run -- git status"
    Then the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "git status" after "--", each with the project's file as --config and the generated file as --override-config
    And every call after the read named the same run label "itos-container.run=<32 lowercase hex digits>"
    And every call after the read had standard input from /dev/null and the environment names "BUILDX_NO_DEFAULT_ATTESTATIONS DOCKER_HOST HOME PATH"
    And every call after the read was given the approved user and group as containerUser and remoteUser
    And it exits with code 0
    And the checkout is unchanged
    And the policy inspection files differ only by protected snapshot intent and public session records

  # Slice-78: DOCKER_CONTEXT, DOCKER_TLS_VERIFY, DOCKER_CERT_PATH and DOCKER_API_VERSION in the
  # caller's environment neither refuse nor bind the run, and none reaches the CLI, whose environment
  # is exactly DOCKER_HOST, HOME and PATH (and, from slice-111, BUILDX_NO_DEFAULT_ATTESTATIONS) with DOCKER_HOST the inspected endpoint.
  @slice-78 @ID-RUN-20 @local-engine-fixture @linux
  Scenario Outline: Run goes on with DOCKER_HOST while Docker context, TLS and API variables are set
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And the run preflight files are snapshotted
    And the policy inspection files are snapshotted
    When itos-container runs with "run -- git status" and the environment "<environment>"
    Then the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "git status" after "--", each with the project's file as --config and the generated file as --override-config
    And every call after the read had standard input from /dev/null and the environment names "BUILDX_NO_DEFAULT_ATTESTATIONS DOCKER_HOST HOME PATH"
    And it exits with code 0
    And its standard output is empty
    And the policy inspection files differ only by protected snapshot intent and public session records

    Examples:
      | environment                                                                                |
      | DOCKER_CONTEXT=remote                                                                      |
      | DOCKER_CONTEXT=remote;DOCKER_TLS_VERIFY=1;DOCKER_CERT_PATH=/unused;DOCKER_API_VERSION=1.24 |

  # The generated file: the project's keys kept, the layer added, outside the checkout, gone after.
  @slice-98 @ID-RUN-22 @local-engine-fixture @linux
  Scenario Outline: The generated configuration is the project's file plus exactly the product's layer
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given held every project key unchanged, and in "runArgs" and "mounts" the project's entries first
    And its runArgs ended with exactly "--cap-drop=ALL --security-opt=no-new-privileges --pids-limit=4096 --read-only --network=none --tmpfs=/tmp:rw,exec,nosuid,nodev,mode=1777 --tmpfs=/var/devcontainer --tmpfs=<home>:rw,exec,nosuid,nodev,mode=1777 --mount=type=bind,source=<environment-file>,target=/etc/environment"
    And the run's empty environment file was bound at "/etc/environment"
    And the generated configuration and that file were outside the checkout, in a private directory of the control state, and are gone after the run
    And the generated configuration held no key beyond the project's, the approved user keys, "updateRemoteUserUID", the workspace keys, "remoteEnv", "runArgs" and "mounts"
    And the checkout is unchanged

    Examples:
      | project keys                                                                                  | home  |
      | "remoteUser": "<uid>"                                                                         | /root |
      | "remoteUser": null, "containerUser": "<uid>"                                                   | /root |
      | "remoteUser": null, "containerUser": null, "containerEnv": {"A": "b"}, "workspaceFolder": "/workspace" | /root |

  @slice-98 @ID-RUN-23 @local-engine-fixture @linux
  Scenario Outline: The run's exit code is the command's, and its output passes through
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec writes "out" to standard output, "err" to standard error and exits with <code>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then it exits with code <code>
    And its standard output is exactly "out"
    And its error output says "err"
    And the engine removed every container labeled with the run's label and no other

    Examples:
      | code |
      | 0    |
      | 1    |
      | 42   |
      | 126  |

  # Slice-105: stdin of the run reaches the command. When itos-container's standard input is a pipe
  # or a regular file, the command's "exec" call (the one after "--", never up and never the check
  # exec) is given that same stream as its standard input, and its standard output and standard
  # error pass through as they are written, not when it exits. A terminal, a closed descriptor
  # and /dev/null keep /dev/null, as slice-98 has it; up and the check exec always read /dev/null.
  # The run's exit code stays the command's. The handshake has no sleep and no timing guess:
  # the fake CLI's command exec reads its standard input line by line, writes each line to its
  # standard output and to its standard error as soon as it reads it, and after the last line
  # (end of input) waits for a release file beside the call journal before it exits. The harness
  # reads the run's output pipes while the run is alive and writes the release file only once both
  # echoes have arrived, so "before the run exited" cannot hold unless the output was passed through
  # live. A run that buffers until exit never sees the release (the harness gives up at its bounded
  # deadline and the step fails at the assertion). A run that gives the command no input fails there
  # without waiting: the fake reads end of input with no line, echoes nothing and exits at once, so
  # the "showed one and then two" step fails on the assertion, never on a harness timeout. Whether
  # stdin is passed as the same descriptor or copied is the implementer's call: the command's exec is
  # judged by the bytes it read, never by the descriptor it held. Only up and the check exec are
  # judged by their kind: /dev/null.
  # NEW Given: the devcontainer CLI's command exec echoes each line of its standard input to standard
  #   output and standard error, then waits for the harness's release before exiting with <code>.
  # NEW When: itos-container runs with "..." and standard input "<text>" as a pipe | a file. The pipe is a real os.Pipe the harness writes and closes; the file is a regular
  #   file the run opens read-only.
  # NEW Then: its output showed "<a>" then "<b>" before the run exited, on standard output and on
  #   standard error; the command's exec call read "<text>" from its standard input; up and the check
  #   exec had standard input from /dev/null.
  @slice-105 @ID-RUN-56 @local-engine-fixture @linux
  Scenario: A piped standard input reaches the command and its output shows both echoes before the run exits
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec echoes each line of its standard input to standard output and standard error, then waits for the harness's release before exiting with 0
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- cat" and standard input "one\ntwo\n" as a pipe
    Then its standard output and its error output each showed "one" and then "two" before the run exited
    And the command's exec call read "one\ntwo\n" from its standard input
    And the check "exec true" and "up" had standard input from /dev/null
    And it exits with code 0
    And its standard output is exactly "one\ntwo\n"

  @slice-105 @ID-RUN-57 @local-engine-fixture @linux
  Scenario: A redirected file reaches the command and its output shows both echoes before the run exits
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec echoes each line of its standard input to standard output and standard error, then waits for the harness's release before exiting with 0
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- cat" and standard input "one\ntwo\n" as a file
    Then its standard output and its error output each showed "one" and then "two" before the run exited
    And the command's exec call read "one\ntwo\n" from its standard input
    And the check "exec true" and "up" had standard input from /dev/null
    And it exits with code 0
    And its standard output is exactly "one\ntwo\n"

  # Invariant, not a scenario (it passes on the tree without the work, so it cannot go red): a
  # terminal, a closed descriptor 0 and /dev/null keep /dev/null for every call, as ID-RUN-21 has it.
  # The implementer keeps it as Go regression tests beside the cli adapter and the run domain
  # (terminal and closed cases), outside this feature file.

  @slice-105 @ID-RUN-59 @local-engine-fixture @linux
  Scenario Outline: With a piped standard input the run's exit code is still the command's
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec echoes each line of its standard input to standard output and standard error, then waits for the harness's release before exiting with <code>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- cat" and standard input "one\ntwo\n" as a pipe
    Then its standard output and its error output each showed "one" and then "two" before the run exited
    And it exits with code <code>
    And the engine removed every container labeled with the run's label and no other

    Examples:
      | code |
      | 0    |
      | 42   |
      | 126  |

  # Slice-116: a socket counts as live input, as a pipe and a regular file do (slice-105 above).
  # A Linux Node child started with stdio "pipe" gets a Unix socket pair, not a FIFO (Node 26.15.1:
  # fd 0 isSocket true, isFIFO false), so a chat client that starts "run" for a long-lived ACP agent
  # is read as closed input today. The command's "exec" is given the socket; a terminal, a closed
  # descriptor and /dev/null keep /dev/null, and up and the check exec still read /dev/null.
  # ID-RUN-56 and ID-OFFLINE-51 stay as the FIFO rows. Measured with the devcontainer CLI 0.86.0:
  # its exec hands a Node socket stdin on, and both replies of a two-line exchange came back before
  # end of input with standard error separate, so no copying by the product is needed.
  # The callers are ACP adapters ("codex-acp" of @agentclientprotocol/codex-acp, "opencode acp").
  # Both rows run a deterministic stand-in, never a harness, a model or a credential.
  # NEW Given: the devcontainer CLI's command exec is a stand-in ACP agent. It reads newline-ended
  #   JSON-RPC requests and answers each as it reads it: initialize, session/new (a session id fresh
  #   to this process) and session/prompt (a session/update notification naming the session, then
  #   the result). A prompt naming another session gets a JSON-RPC error. For each request it writes
  #   one line "diagnostic <method>" to standard error. At end of input it exits with 0 at once.
  # NEW When: a chat client runs itos-container with "<arguments>" over socket pairs and holds an ACP
  #   conversation of two prompts. Standard input, output and error are each one end of a Unix
  #   socket pair, as Node's stdio "pipe" makes them. The client sends initialize, session/new, a
  #   first and a second session/prompt, each only after it read the reply to the one before, then
  #   closes its input and reads the exit. A reply that does not come, or a run already over, is
  #   recorded for the Then to judge, never a failure of the When; every wait is bounded. The step
  #   keeps the arguments for the step that compares the exec's words.
  # NEW Then: the client read all four replies, each while the run was alive and its input open; the
  #   two prompts were answered as results, not errors, in the session that session/new returned;
  #   standard output held only JSON-RPC lines and standard error the four diagnostic lines in order.
  @slice-116 @ID-RUN-60 @local-engine-fixture @linux
  Scenario Outline: A chat client on a socket pair gets two prompt replies from one command before it closes its input
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec is a stand-in ACP agent
    And a seeded matching approval at generation "1"
    When a chat client runs itos-container with "<arguments>" over socket pairs and holds an ACP conversation of two prompts
    Then the chat client read the replies to initialize, session/new and both prompts, each before it sent anything further
    And both prompts were answered in the one session that session/new returned
    And the diagnostic lines were on standard error alone, in request order
    And the devcontainer CLI's command exec received exactly the words after the separator, in order, as its command and arguments
    And the check "exec true" and "up" had standard input from /dev/null
    And it exits with code 0

    Examples:
      | arguments           |
      | run -- codex-acp    |
      | run -- opencode acp |

  # Cleanup on every ending, and a failure of the CLI's own steps.
  @slice-98 @ID-RUN-24 @local-engine-fixture @linux
  Scenario Outline: The container the run labeled is removed on every ending and no other is touched
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label and holds an unrelated one
    And the devcontainer CLI <fault>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status" <action>
    Then it exits with code <code>
    And the engine listed containers by exactly the run's label and force-removed each one it listed
    And the unrelated container was never removed
    And the generated configuration and the run's directory are gone
    And <report>

    Examples:
      | fault                                        | action                        | code | report                                                                            |
      | succeeds                                     | and the command is signalled  | 130  | its error output says "run.cancelled"                                              |
      | fails its "up" with code 3 and says "boom"   | and nothing else             | 1    | its error output says "run.up-failed" and "boom" and the command was never run   |
      | fails its check "exec" with code 1           | and nothing else             | 1    | its error output says "run.check-failed" and the command was never run           |
      | succeeds                                     | and nothing else             | 0    | the call list ended with the command's "exec"                                      |

  @slice-98 @ID-RUN-25 @local-engine-fixture @linux
  Scenario Outline: A removal that fails is exit 75 unless the command's own nonzero exit was observed
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists containers by label and fails to remove them
    And the devcontainer CLI's command exec exits with <command>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then it exits with code <code>
    And its error output says "<rule>" and the run's label

    Examples:
      | command | code | rule                      |
      | 0       | 75   | run.cleanup-temporary     |
      | 42      | 42   | run.cleanup-temporary     |

  # ID-RUN-26 was dropped: a run that needs approval, or whose CLI is missing, already starts and
  # removes nothing on the tree without this item, so a scenario for it passed red and added no
  # behavior. ID-RUN-09 and ID-APPROVAL-83 hold those refusals.

  # Argument delivery: the literal argv, after the CLI's own options, never parsed by it.
  @slice-98 @ID-RUN-27 @local-engine-fixture @linux
  Scenario Outline: Arguments after the separator reach the CLI's exec as the command and nothing else
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "<arguments>"
    Then the devcontainer CLI's command exec received exactly the words after the separator, in order, as its command and arguments
    And it exits with code 0
    And its standard output is empty
    And the engine removed every container labeled with the run's label and no other

    Examples:
      | arguments                     |
      | run -- git --json             |
      | run -- git --help             |
      | run -- git -- '' 'two words' - |
      | run -- --help                 |
      | run -- --                     |

  # Two runs never share a label, so one run's cleanup cannot remove the other's container.
  @slice-98 @ID-RUN-28 @local-engine-fixture @linux
  Scenario: Each run names a fresh label
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status" twice in a row
    Then the two runs' labels are different and each is "itos-container.run=" and 32 lowercase hex digits

  # --tty hands a terminal to the worker; the CLI path reads /dev/null until the later slices.
  # Proposal, for the manager to confirm or strike: refuse it, never ignore it.
  @slice-98 @ID-RUN-29 @local-engine-fixture @linux
  Scenario: A run that asks for a terminal is refused until a terminal is supported
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --tty -- git status"
    Then its error output says "run.tty-unsupported"
    And it exits with code 2
    And the devcontainer CLI was never called as "up" or "exec"
    And the engine journal holds no list by label, no container creation and no removal

  # The CLI's updateRemoteUserUID step builds a user image named vsc-<checkout>-<hash>-uid on every
  # up, and the build is not reproducible, so every run would replace an engine image. The approved
  # UID and GID are already given to the CLI, so the rewrite has nothing to do and is turned off.
  @slice-98 @ID-RUN-30 @local-engine-fixture @linux
  Scenario: The generated configuration turns off the CLI's own user image
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given updateRemoteUserUID false in its generated configuration
    And it exits with code 0

  # The CLI mounts the checkout at /workspaces/<name> whatever workspaceFolder says, but the approval
  # validated /workspace, or /workspace/<sub>, as where the command works. So the generated file binds
  # the checkout at /workspace itself and gives workspaceFolder the approved value.
  @slice-98 @ID-RUN-31 @local-engine-fixture @linux
  Scenario Outline: The generated configuration binds the checkout at /workspace and works in the approved folder
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given workspaceMount "type=bind,source=<the approved checkout>,target=/workspace" and workspaceFolder "<folder>"
    And it exits with code 0

    Examples:
      | project keys                              | folder           |
      | "containerEnv": {}                        | /workspace       |
      | "workspaceFolder": "/workspace"           | /workspace       |
      | "workspaceFolder": "/workspace/nested"    | /workspace/nested |

  # A user with no passwd entry gets HOME "/", the read-only root. The command's HOME is the tmpfs home
  # the run mounts for it.
  @slice-98 @ID-RUN-32 @local-engine-fixture @linux
  Scenario: The generated configuration gives the command the writable home the run mounts
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given remoteEnv HOME equal to the tmpfs home in its runArgs
    And it exits with code 0

  # devcontainer exec parses its own flags before the command, so a command whose first word starts
  # with "-" would be read as the CLI's. A "--" right before the command ends the CLI's options; it
  # is checked against the pinned CLI 0.86.0 that the command then gets every word exactly and never
  # gets the separator.
  @slice-98 @ID-RUN-33 @local-engine-fixture @linux
  Scenario Outline: The command is given to the CLI after a separator that ends its own options
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- <command>"
    Then the devcontainer CLI's command call put "--" right before "<command>"
    And it exits with code 0

    Examples:
      | command         |
      | git status      |
      | --help          |
      | -x -- b --json  |

  # Docker mounts a tmpfs noexec by default, and go test, go run and anything else that runs a
  # temporary binary needs /tmp and the home to allow execution. nosuid and nodev stay.
  @slice-98 @ID-RUN-34 @local-engine-fixture @linux
  Scenario: The run mounts /tmp and the home as tmpfs that allow execution but not set-user-ID or devices
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read mounted "/tmp" and the home as tmpfs with "rw,exec,nosuid,nodev,mode=1777"
    And it exits with code 0

  # The approval covers one configuration. The generated file is built from that approved
  # configuration, never from a later read of the checkout, where a workload that already runs can
  # change the file after the approval was selected. The pinned CLI 0.86.0 takes its configuration only
  # from the generated file when both are given: what the checkout's file holds is not merged.
  @slice-98 @ID-RUN-35 @local-engine-fixture @linux
  Scenario: The generated configuration is the approved one, whatever the checkout's file holds by then
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And the checkout's devcontainer.json is replaced, once the CLI has read it, by one that adds a host bind mount and "--privileged"
    When itos-container runs with "run -- git status"
    Then every call after the read was given a generated configuration with none of what the checkout's file was replaced by
    And it exits with code 0

  # slice-108: a caller that resumes a harness session names its per-turn directories and variables
  # on run's own command line (charter, "A caller's session home is mounted for resume, 2026-12-08").
  # --mount <absolute host directory>, repeatable, binds that directory read-write at the same
  # absolute path in the container; --env NAME, repeatable, passes NAME's value from run's own
  # environment to the command. Both come from the caller's command line, not the checkout, so they
  # are outside the approval's threat, enter no fingerprint and add no guard: the flags take an
  # absolute directory and a variable NAME, and nothing else is checked here. Decisions the spec makes:
  #  - The bind is a "--mount=type=bind,source=D,target=D" entry in runArgs, after the project's and
  #    the layer's, never in "mounts": the CLI records "mounts" in the features image's label, so a
  #    per-turn path there would build a new image every turn (layer.go).
  #  - When the checkout's own path lies in a mounted directory (equal to it or below it), the
  #    checkout is bound at its own path instead of /workspace and workspaceFolder is that path plus
  #    the approved folder below it, so the command works at the path the caller wrote in its prompts.
  #    A mount equal to the checkout is bound once, by workspaceMount, and has no runArgs entry of its
  #    own: the same target is never bound twice. A checkout under no mount stays at /workspace
  #    (ID-RUN-31, which already covers it).
  #  - --env NAME sets remoteEnv NAME to exactly ${localEnv:NAME}, as slice-100 does for the token:
  #    the value is in the environment of the exec calls and never of up, and in no argument or file.
  #    It replaces a value the project wrote for that name. A name the product already sets (HOME,
  #    the proxy names, CLAUDE_CODE_OAUTH_TOKEN) is not decided here: the implementer reports the
  #    actual conflict and the person decides.
  # A directory whose name holds a comma is passed to Docker as CSV, so it stays one field: "<bind NAME>"
  # is the "type=bind,source=D,target=D" of the directory NAME, written with the standard library's CSV
  # encoding (the comma directory's source and target are quoted, a plain directory's are not).
  # NEW Given: "synthetic caller directories "<names>" exist under the isolated host state" makes
  # each an empty directory with an absolute path; "<dir NAME>" in a run's arguments is that path,
  # "<checkout>" the approval checkout's root and "<checkout parent>" its parent folder.
  @slice-108 @ID-TURN-01 @local-engine-fixture @linux
  Scenario: Each mount binds its directory read-write at the same absolute path, after the project's own entries
    Given an approval checkout and isolated host state
    And synthetic caller directories "session,one" and "tmp" exist under the isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets ""runArgs": ["--init"]"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --mount <dir session,one> --mount <dir tmp> -- git status"
    Then every call after the read had in "runArgs" "--mount=<bind session,one>" then "--mount=<bind tmp>" after the project's "--init" and the product's layer
    And no generated configuration set a "mounts" entry for either directory
    And no bind of either directory was read-only
    And it exits with code 0

  @slice-108 @ID-TURN-02 @local-engine-fixture @linux
  Scenario Outline: A checkout inside a mounted directory is bound and worked in at its own path
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run <mounts> -- git status"
    Then every call after the read was given workspaceMount "type=bind,source=<checkout>,target=<target>" and workspaceFolder "<folder>"
    And the checkout's path was the target of exactly one bind in each generated configuration, counting its workspaceMount and its runArgs
    And it exits with code 0

    Examples:
      | mounts                          | project keys                           | target       | folder              |
      | --mount <checkout parent>       | "containerEnv": {}                     | <checkout>   | <checkout>          |
      | --mount <checkout>              | "containerEnv": {}                     | <checkout>   | <checkout>          |
      | --mount <checkout parent>       | "workspaceFolder": "/workspace/nested" | <checkout>   | <checkout>/nested   |

  @slice-108 @ID-TURN-03 @local-engine-fixture @linux
  Scenario: A directory beside the checkout, or one that only shares its name prefix, leaves the checkout at /workspace
    Given an approval checkout and isolated host state
    And synthetic caller directories "session" exist under the isolated host state
    And a synthetic caller directory named like the checkout with a suffix exists beside it
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --mount <dir session> --mount <checkout sibling> -- git status"
    Then every call after the read was given workspaceMount "type=bind,source=<checkout>,target=/workspace" and workspaceFolder "/workspace"
    And it exits with code 0

  @slice-108 @ID-TURN-04 @local-engine-fixture @linux
  Scenario: Each env name reaches the command as a reference the CLI resolves, with its value only in the exec calls' environment
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets ""remoteEnv": {"TURN_A": "a-project-value", "KEEP": "1"}"
    And a seeded matching approval at generation "1"
    And run's own environment holds "TURN_A" as a synthetic value and "TURN_B" as another
    When itos-container runs with "run --env TURN_A --env TURN_B -- git status"
    Then the generated configuration the devcontainer CLI was given set remoteEnv "TURN_A" to exactly "${localEnv:TURN_A}" and "TURN_B" to exactly "${localEnv:TURN_B}"
    And its remoteEnv held every other name the project wrote, and "HOME", and no other name
    And both "exec" calls had in their environment "TURN_A" and "TURN_B" holding the synthetic values, and the "up" call neither
    And it exits with code 0

  @slice-108 @ID-TURN-05 @local-engine-fixture @linux
  Scenario: A value passed with --env appears in no argument, file, output or record of the run
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And run's own environment holds "TURN_A" as a synthetic value and "TURN_B" as another
    When itos-container runs with "run --env TURN_A -- git status"
    Then no devcontainer call had the value of "TURN_A" in an argument or in its working directory
    And the generated configuration and every other file in the run's directory did not hold the whole value of "TURN_A" while the calls ran
    And the run's standard output and error, the control state and the checkout did not hold the whole value of "TURN_A"
    And it exits with code 0

  # A per-turn path or variable must never need a terminal yes: every turn would wait for the person.
  @slice-108 @ID-TURN-06 @local-engine-fixture @linux
  Scenario Outline: Other mounts and variables each turn run under the one approval without asking again
    Given an approval checkout and isolated host state
    And synthetic caller directories "one" and "two" exist under the isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And run's own environment holds "TURN_A" as a synthetic value and "TURN_B" as another
    When itos-container runs with "run <arguments> -- git status"
    And itos-container runs with "run --mount <dir two> --env TURN_B -- git status"
    Then both runs exited with code 0 and neither asked for approval
    And the seeded approval record is unchanged at generation "1"

    Examples:
      | arguments                      |
      |                                |
      | --mount <dir one> --env TURN_A |
      | --mount <checkout parent>      |

  # Old-path scenarios this item supersedes. The fix commit removes each, as AGENTS.md allows for
  # a behavior that no longer exists, and does not touch the dead code (T-121). Replacement noted.
  #   run.feature:   ID-RUN-06 -> RUN-21; ID-RUN-07 -> RUN-27; both ID-RUN-20 (DOCKER_* variables,
  #                  arm64) -> RUN-21 with the same environment, since the approval checks the
  #                  engine and platform before the CLI starts; ID-RUN-13/14/16/17/19's closing
  #                  Thens on owned worker operations change to RUN-21's calls, their snapshot
  #                  Thens stay.
  #   offline.feature: ID-OFFLINE-01..05, 25..38, 15, 16 (owned launch, boundary and mount
  #                  verification, anchors, durable intent) go with the engine path they check;
  #                  06 -> OFFLINE-40, 07 -> RUN-23, 08/09/10/11/12 -> OFFLINE-39, 13 and 14 ->
  #                  OFFLINE-40 and RUN-23, 29/30 -> RUN-24/25.
  #   Other features that call `run` through the old path (run_terminal, lifecycle,
  #   foreground_recovery, run_exit, session, sockets and hardlinks scenarios that end in a worker)
  #   are found by running them in the fix commit; the report names each and its disposition.

  # Slice-111: the generated configuration is built from the whole approved configuration (see
  # approval.feature's slice-111 block for the snapshot's manifest.configuration, which the plan
  # reads in place of slice-98's five fields). The product's layer is what it was: applied after the
  # project's runArgs and mounts, so a later flag wins where docker lets the last one win, and the
  # keys the product owns are set by it whatever the project wrote.
  #
  # Which side wins where both name the same thing: the product's. workspaceMount: the product's
  # bind of the checkout at /workspace stays, the project's own workspaceMount is replaced, because
  # the approved workspaceFolder and the command's place in the checkout are defined against that
  # bind (ID-RUN-31); a project that wants more of the host mounts it through "mounts", which stay.
  # containerUser, remoteUser and updateRemoteUserUID: the product's, as in ID-RUN-30 and RUN-21.
  # remoteEnv: the project's entries stay, and HOME is the product's tmpfs home.
  #
  # A named user's home. The run's user is the approved uid:gid whatever the file names; the name
  # only decides which tmpfs path HOME points at, and it is built into a --tmpfs argument, so it
  # must not be able to turn into another path or another option. The name (remoteUser, else
  # containerUser, as today) gives /home/<name> only when it is a portable user name
  # ([a-z_][a-z0-9_-]{0,31}, which has no '.', '/', ',', ':' or space) and is not "root"; anything
  # else, a number, none, or a name outside that pattern, gives /root. No refusal: a name that is
  # no user name just has no home of its own.

  @slice-111 @ID-RUN-36 @local-engine-fixture @linux
  Scenario Outline: A key the restricted profile refused reaches the generated configuration unchanged
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given held "<kept>" exactly as the approved configuration holds it
    And in "runArgs" and "mounts" the project's entries came first and the product's layer last
    And it exits with code 0

    Examples:
      | project keys                                                       | kept                                  |
      | "privileged": true                                                 | privileged                            |
      | "capAdd": ["SYS_PTRACE"], "securityOpt": ["seccomp=unconfined"]     | capAdd securityOpt                    |
      | "runArgs": ["--init", "--label=a=b"]                               | runArgs                               |
      | "mounts": ["type=volume,target=/cache"]                            | mounts                                |
      | "features": {"./local-tool": {"flag": true}}                       | features                              |
      | "postCreateCommand": "true", "onCreateCommand": ["true"]            | postCreateCommand onCreateCommand     |
      | "initializeCommand": "true", "userEnvProbe": "none"                 | initializeCommand userEnvProbe        |
      | "remoteEnv": {"A": "b"}, "forwardPorts": [3000], "init": true       | remoteEnv forwardPorts init           |
      | "customizations": {"anyEditor": {"a": 1}}, "hostRequirements": {"cpus": 2} | customizations hostRequirements |

  # RUN-35 holds for a configuration that was an image only. This holds the larger one: a file that
  # lost every key after the approval changes nothing the run gives the CLI.
  @slice-111 @ID-RUN-37 @local-engine-fixture @linux
  Scenario: The whole approved configuration is used even when the checkout's file later drops it
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets ""privileged": true, "runArgs": ["--init"], "postCreateCommand": "true""
    And a seeded matching approval at generation "1"
    And the checkout's devcontainer.json is replaced, once the CLI has read it, by one with the image alone
    When itos-container runs with "run -- git status"
    Then every call after the read was given a generated configuration holding "privileged", "runArgs" and "postCreateCommand" as approved
    And it exits with code 0

  @slice-111 @ID-RUN-38 @local-engine-fixture @linux
  Scenario Outline: The product's own keys are the product's, whatever the project's file sets
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given workspaceMount "type=bind,source=<the approved checkout>,target=/workspace" and workspaceFolder "/workspace"
    And every call after the read was given the approved user and group as containerUser and remoteUser and updateRemoteUserUID false
    And every call after the read was given remoteEnv HOME equal to the tmpfs home in its runArgs
    And its runArgs ended with the product's layer after every project entry
    And it exits with code 0

    Examples:
      | project keys                                                                              |
      | "workspaceMount": "type=bind,source=/etc,target=/workspace"                               |
      | "updateRemoteUserUID": true, "remoteEnv": {"HOME": "/elsewhere", "KEEP": "1"}              |
      | "runArgs": ["--network=host", "--read-only=false", "--pids-limit=1", "--cap-add=ALL"]     |

  # The home a name gives. The row's tmpfs argument is read from the CLI's generated runArgs.
  @slice-111 @ID-RUN-39 @local-engine-fixture @linux
  Scenario Outline: A user name gives a home only when it is a portable user name
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout's devcontainer.json also sets "<project keys>"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read mounted the home as tmpfs at exactly "<home>" and gave remoteEnv HOME exactly "<home>"
    And the generated runArgs held no tmpfs argument other than "/tmp", "/var/devcontainer" and that home
    And it exits with code 0

    Examples:
      | project keys                                         | home           |
      | "remoteUser": "vscode"                               | /home/vscode   |
      | "remoteUser": null, "containerUser": "node"          | /home/node     |
      | "remoteUser": "vscode", "containerUser": "node"      | /home/vscode   |
      | "remoteUser": "_svc-1"                               | /home/_svc-1   |
      | "remoteUser": "root"                                 | /root          |
      | "remoteUser": "1000"                                 | /root          |
      | "remoteUser": ".."                                   | /root          |
      | "remoteUser": "../etc"                               | /root          |
      | "remoteUser": "a/b"                                  | /root          |
      | "remoteUser": "a,b"                                  | /root          |
      | "remoteUser": "a:ro"                                 | /root          |
      | "remoteUser": "Name With Space"                      | /root          |
      | "remoteUser": ""                                     | /root          |

  # Slice-111, after review: local features come from a copy kept in the control state and named by
  # the approval (approval.feature's slice-111 block, "A stable copy").
  @slice-111 @ID-RUN-40 @local-engine-fixture @linux
  Scenario: A run with a local feature gives the CLI a copy of the approved feature folder in its private directory
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And the checkout's devcontainer.json also sets ""mounts": ["source=${localWorkspaceFolder}/data,target=/data,type=bind"]"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given the approved copy's directory in the control state as --workspace-folder and a "devcontainer.json" in a folder named ".devcontainer" under it as --config
    And that folder held the approved "local-tool" folder, with the digest the approval holds
    And the generated configuration held the approved checkout's root where the mount said "${localWorkspaceFolder}"
    And no call after the read named a path in the checkout as --workspace-folder or --config
    And it exits with code 0

  @slice-111 @ID-RUN-42 @local-engine-fixture @linux
  Scenario: Two runs with one approval use the same copy, so the CLI derives the same image name
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status" twice in a row
    Then the two runs gave the CLI the same --workspace-folder, in the control state under "features" and named by 64 lowercase hex digits
    And that folder still holds the approved "local-tool" folder after both runs
    And it exits with code 0

  @slice-111 @ID-RUN-41 @local-engine-fixture @linux
  Scenario: A local feature changed after the readiness compare is refused before the CLI is called
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And a seeded matching approval at generation "1"
    And the checkout's local feature "local-tool" has "devcontainer-feature.json" replaced by one that adds a host bind mount and "privileged", once the CLI has read the configuration
    When itos-container runs with "run -- git status"
    Then run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run approval changed at /devcontainer/features;"
    And the devcontainer CLI was never called as "up" or "exec"
    And the run's private directory is gone

  # Review findings on the kept copy: the CLI reads the lock file beside --config, and the CLI's own
  # boundary for a local feature is the workspace's .devcontainer folder, not the manifest's folder.
  @slice-111 @ID-RUN-46 @local-engine-fixture @linux
  Scenario: The kept copy holds the approved lock file beside its configuration
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout holds the lock file
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given the approved copy's directory in the control state as --workspace-folder and a "devcontainer.json" in a folder named ".devcontainer" under it as --config
    And that folder held the approved lock file as "devcontainer-lock.json", with the content the approval holds
    And it exits with code 0

  @slice-111 @ID-RUN-47 @local-engine-fixture @linux
  Scenario: A manifest in a folder below .devcontainer runs with a feature beside that folder
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the approval manifest is moved to ".devcontainer/service/devcontainer.json"
    And the checkout holds the local feature folder ".devcontainer/shared-feature"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given the approved copy's directory in the control state as --workspace-folder and the file ".devcontainer/service/devcontainer.json" under it as --config
    And that folder held the approved "shared-feature" folder, with the digest the approval holds
    And no call after the read named a path in the checkout as --workspace-folder or --config
    And it exits with code 0

  @slice-111 @ID-RUN-49 @local-engine-fixture @linux
  Scenario: The kept copy holds a link in a local feature folder as a link, and what it points to is never read
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And the local feature folder holds a link to a file outside the checkout that its owner cannot read
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given the approved copy's directory in the control state as --workspace-folder and a "devcontainer.json" in a folder named ".devcontainer" under it as --config
    And that folder held "secret" in "local-tool" as a link to the file outside the checkout, not as its bytes
    And it exits with code 0

  # Review finding on the pins: a feature that only another feature names (dependsOn by tag) is
  # approved with its digest but is not in the configuration's features, so a pinned key cannot
  # reach it. The CLI reads the lock file beside --config for every feature, so the copy's lock
  # file names each approved OCI feature by its digest, over the project's own lock where it has one.
  @slice-111 @ID-RUN-50 @local-engine-fixture @linux
  Scenario: A feature that only another feature names reaches the CLI at its approved digest
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI reports the feature sources:
      | id                                    | type | digest or path                                                          |
      | ghcr.io/devcontainers/features/node:1 | oci  | sha256:1111111111111111111111111111111111111111111111111111111111111111 |
    And the devcontainer CLI also reports the dependency "ghcr.io/devcontainers/features/common-utils:2" at "sha256:2222222222222222222222222222222222222222222222222222222222222222"
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read found beside its configuration a lock file that names "ghcr.io/devcontainers/features/common-utils:2" at "sha256:2222222222222222222222222222222222222222222222222222222222222222"
    And it exits with code 0

  @slice-111 @ID-RUN-51 @local-engine-fixture @linux
  Scenario: A feature that only another feature names reaches the CLI at its approved digest when the project has a lock file
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI reports the feature sources:
      | id                                    | type | digest or path                                                          |
      | ghcr.io/devcontainers/features/node:1 | oci  | sha256:1111111111111111111111111111111111111111111111111111111111111111 |
    And the devcontainer CLI also reports the dependency "ghcr.io/devcontainers/features/common-utils:2" at "sha256:2222222222222222222222222222222222222222222222222222222222222222"
    And the checkout holds the lock file
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read found beside its configuration a lock file that names "ghcr.io/devcontainers/features/common-utils:2" at "sha256:2222222222222222222222222222222222222222222222222222222222222222"
    And it exits with code 0

  # Review finding: the CLI takes the working directory of initializeCommand and every path from
  # the workspace folder, so a run with no local feature keeps the checkout as that folder, and
  # only its configuration and the lock file beside it come from the approved copy.
  @slice-111 @ID-RUN-52 @local-engine-fixture @linux
  Scenario: A tagged OCI feature and no local feature leaves the checkout as the workspace folder
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI reports the feature sources:
      | id                                    | type | digest or path                                                          |
      | ghcr.io/devcontainers/features/node:1 | oci  | sha256:1111111111111111111111111111111111111111111111111111111111111111 |
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then every call after the read was given the checkout as --workspace-folder and the approved copy's "devcontainer.json" in the control state as --config
    And every call after the read found beside its configuration a lock file that names "ghcr.io/devcontainers/features/node:1" at "sha256:1111111111111111111111111111111111111111111111111111111111111111"
    And it exits with code 0

  # Slice-106: the generated configuration of an open run. The block's flow, the proxy and the
  # engine rows are egress.feature's slice-106 block; these rows say only what the generated
  # configuration holds. For a run whose approved network.mode is open, the product creates the
  # run's own network and proxy before `devcontainer up` (egress.feature) and the layer differs
  # from slice-98's in exactly two places, and offline's layer is unchanged:
  #   --network=none becomes --network=<the run's internal network name>, and remoteEnv gains
  #   HTTPS_PROXY and https_proxy, both http://<proxy name>:<port> (lower case too: measured
  #   need is curl, git and Go reading one form each, and both cost nothing).
  # A project's own runArgs --network is replaced either way, as slice-98 says: in open mode the
  # run's network wins, since a second --network makes docker refuse the container or, with
  # host, bypasses the proxy and the internal network the mode exists to provide. A project's
  # own HTTPS_PROXY in remoteEnv is replaced too, for the same reason.

  @slice-106 @ID-RUN-53 @local-engine-fixture @linux
  Scenario: An open run's generated configuration joins the run's network and names its proxy
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given had runArgs ending with the layer in which "--network=none" is "--network=" and the name of the run's internal network
    And its runArgs held no other "--network" or "--net" argument
    And its remoteEnv set "HTTPS_PROXY" and "https_proxy" to the run's proxy address on the internal network
    And the run's proxy address was the one the engine reported for the proxy container on that network
    And it exits with code 0

  @slice-106 @ID-RUN-54 @local-engine-fixture @linux
  Scenario Outline: An open run replaces the project's own network and proxy settings
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And the checkout's devcontainer.json also sets "<project keys>"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given had no "--network" or "--net" argument but the run's own
    And its remoteEnv "HTTPS_PROXY" and "https_proxy" were the run's proxy address, not the project's
    And it exits with code 0

    Examples:
      | project keys                                                                              |
      | "runArgs": ["--network=host"]                                                             |
      | "runArgs": ["--net", "bridge"]                                                            |
      | "remoteEnv": {"HTTPS_PROXY": "http://example.invalid:3128", "https_proxy": "http://example.invalid:3128"} |

  @slice-106 @ID-RUN-55 @local-engine-fixture @linux
  Scenario: An offline run's configuration is what it was and creates no network or proxy
    Given an approval checkout and isolated host state
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the generated configuration the devcontainer CLI was given had runArgs with "--network=none" and no other "--network" argument
    And its remoteEnv held no "HTTPS_PROXY" or "https_proxy" the project did not write
    And the engine fixture was asked to create no network and no container
    And it exits with code 0

  # Bug-27: ID-RUN-13's rule, that a run does not depend on the caller's umask, on the path the
  # product takes now. The 0000 rows are the permissive controls. The mask is set on the product's
  # process alone ("the run child has umask"), never on the test process. Everything the run creates
  # gets the mode it already intends, whatever the umask: the run's directory 0700, its generated
  # configuration 0600, its environment file 0666, a kept copy's folders 0700 and its
  # configuration 0600, and a copied feature folder the approved modes. A directory that exists
  # before the run keeps its mode, and the fix does not change the process's umask: what the CLI and
  # the command create is theirs. No new guard. These rows use the fake CLI; they say nothing about
  # what the real CLI does under 0777.
  #
  # Step definitions (for the red turn): one new step, the kept copy's modes. The fake CLI
  # (features/testdata/devcontainer) inherits the mask, so it must set its journal's mode itself
  # after creating it, or its next call cannot open the journal.
  @bug-27 @ID-RUN-61 @local-engine-fixture @linux
  Scenario Outline: A run completes under the caller's umask and gives what it creates its intended modes
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And the run child has umask "<umask>"
    And the run preflight files are snapshotted
    And the policy inspection files are snapshotted
    When itos-container runs with "run -- git status"
    Then it exits with code 0
    And the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "git status" after "--", each with the project's file as --config and the generated file as --override-config
    And the run's empty environment file was bound at "/etc/environment"
    And the generated configuration and that file were outside the checkout, in a private directory of the control state, and are gone after the run
    And the checkout is unchanged
    And the policy inspection files differ only by protected snapshot intent and public session records

    Examples:
      | umask |
      | 0000  |
      | 0777  |

  @bug-27 @ID-RUN-62 @local-engine-fixture @linux
  Scenario Outline: A run that keeps a copy of a local feature completes under the caller's umask
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And a seeded matching approval at generation "1"
    And the run child has umask "<umask>"
    When itos-container runs with "run -- git status"
    Then it exits with code 0
    And the call list ended with the command's "exec"
    And that folder held the approved "local-tool" folder, with the digest the approval holds
    And the kept copy's folders in the control state have mode 0700 and its "devcontainer.json" has mode 0600
    And the checkout is unchanged

    Examples:
      | umask |
      | 0000  |
      | 0777  |

  # Each engine read of run's preflight has its own time limit: an engine that
  # stops answering ends run before anything is created.
  @T-121 @ID-RUN-63 @local-engine-fixture @linux
  Scenario Outline: run stops at the time limit of an engine read that never ends
    Given an approval checkout and isolated host state
    And a local Engine API fixture that "<failure>"
    When run waits out the engine read it cannot finish
    Then it exits with code 75
    And run reports the call timeout of the "<operation>" after its last engine read, of "<read>"
    And the whole Engine API journal holds no request to create, start or connect anything

    Examples:
      | failure                            | operation                   | read            |
      | never completes ping               | engine connection           | /_ping          |
      | never completes version            | engine version              | /version        |
      | never completes info               | preflight engine inspection | /info           |
      | never completes the image response | image inspection            | /images/*/*/json |

  # run selects the approval again after its inspection, so a record or state
  # location that stops being trustworthy in between is refused.
  @T-121 @ID-RUN-64 @local-engine-fixture @linux
  Scenario Outline: run refuses host state that changes while it inspects
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When run is held at image inspection while "<change>"
    Then it exits with code <exit>
    And its error output says "<diagnostic>"
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | change                                             | exit | diagnostic           |
      | the approval record becomes readable by others     | 1    | run.approval-invalid |
      | a state location inside the checkout is registered | 1    | approval.state.path  |

  # A deadline counts from the moment it is reached, also when the timer that
  # reports it has not run yet.
  @T-121 @ID-RUN-65 @linux
  Scenario Outline: run starts nothing once its startup deadline is reached
    Given the run assembly's startup deadline is reached before its timer reports it, with interrupt "<interrupt>"
    Then run exits <exit> with "<diagnostic>" and starts no observation, snapshot or launch

    Examples:
      | interrupt | exit | diagnostic          |
      |           | 75   | run.startup-timeout |
      | SIGTERM   | 143  | run.cancelled       |

  @T-121 @ID-RUN-66 @local-engine-fixture @linux
  Scenario: run gives up on a checkout pin that does not return, and releases it late
    Given an approval checkout and isolated host state
    When the run assembly's checkout pin does not return within its call limit
    Then run exits 75 naming the "checkout pin" that ran out of time and launches nothing
    And the checkout is released once that pin returns

  @T-121 @ID-RUN-67 @local-engine-fixture @linux
  Scenario: run does not use a checkout pin that returns once its time has passed
    Given an approval checkout and isolated host state
    When the run assembly's checkout pin returns as its deadline passes, before any timer reports it
    Then run exits 75 with "run.startup-timeout" and launches nothing from that late pin
    And the checkout is released once that pin returns
