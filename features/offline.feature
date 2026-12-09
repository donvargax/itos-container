@phase-1
Feature: Hardened offline foreground run
  An approved run executes explicit argv in one owned offline worker.
  Launch uses frozen settings and verified ownership; cleanup retains the
  observed workload result and reports failures without claiming removal.
  Isolation holds before the first workload instruction; foreground exit ends
  the worker and its temporary storage while preserving checkout edits.
  Slice-10 owns boundary and durable-ownership refusals (02/03), literal argv
  and foreground streams (06/07), and the explicit shell workspace (13).
  Slice-13 owns the launch and cleanup contract (01/04/05/15).
  Slice-14 owns native isolation and teardown proof (08/09/10/11/12/14/16).
  Slice-17 owns inode-bound checkout sources and their foreground lifetime
  (25-34); slice-18's recovery is integrated here under q-36.

  # Authorities: docs/charter.md, docs/plans/offline-run-lifecycle.md (AC-07/08,
  # offline AC-10/11, AC-21/22/23/25/37), docs/architecture.md (Slices), and
  # docs/architecture/arc42.md, Foreground run and the person's A2/A3/A4.
  # Settled: Linux amd64/native Docker; NetworkMode none inspected before start;
  # effective host UID/GID, never root; read-only root; checkout-only host mount;
  # CapDrop ALL and no-new-privileges; pids 4096; no memory/CPU quota claim.
  # A2 excludes persistent worker volumes/profiles/caches: checkout plus tmpfs.
  # No hooks, proxy, service container, session network, published ports, image
  # acquisition, credentials, host helpers, auto-remove or restart policy.
  # A3 leaves a surviving worker isolated after controller death until stop.
  # Slice-10 review regressions in foreground_recovery.feature now cover local
  # signal handling, forwarding failures and checkout-independent owned cleanup.
  # Slice-12 retains native loss/cancellation/signal proof and aggregate
  # 10 s call / 120 s startup / 30 s teardown budgets, not a workload time limit.
  # These budgets still constrain calls here; no unbounded controller operation.
  # Slice-11 owns status/stop, public session IDs and executable retry guidance.
  # Slice-11 adds the registered public ID and exact executable stop retry;
  # incomplete cleanup also retains the original protected intent reference.
  #
  # Extend internal/slices/run/{command,domain,port,<named adapters>} and shared
  # internal/engine/session/{domain,port,<named adapters>}. Reuse the actual
  # approval/readiness/snapshot and durable ownership contracts from slices 8/9.
  # Only cmd assembles; domain/porttest fakes do no I/O. Shared contracts run
  # against memory fakes and adapters; adapters' HTTP fixtures stay test support.
  # Dependency choice: existing github.com/moby/moby/client v0.6.2 and api
  # v1.56.1 provide create/inspect/attach/start/wait/remove and stream framing;
  # reuse their maintained APIs instead of a shell CLI or handwritten client.
  # Use existing Go 1.27.3 and golang.org/x/sys v0.48.0 adapters for filesystem,
  # process and descriptor work; no new library/service or allowlist expansion.
  # Preserve all dependency notices and keep OS-dependent logic value-driven.
  #
  # Concrete runtime choices within the accepted design:
  # - Bind the safely revalidated checkout root read/write at /workspace with
  #   private propagation and without importing nested host mounts. workspaceFolder
  #   selects the existing working directory, never another mount source.
  #   Revalidate root/.git/workspace identity at the
  #   mount/launch boundary; never follow a replacement symlink or create a missing
  #   source. Frozen policy values do not excuse stale filesystem identity.
  # - Add one explicit tmpfs at /tmp, rw,exec,nosuid,nodev,mode=1777: moby
  #   prepends noexec to every tmpfs list and only a later exec token clears
  #   it, so the executable /tmp names exec. HOME and TMPDIR
  #   are /tmp; tools may make private subdirectories there. No persistent volume
  #   or host tmp/home mount. Do not claim a tmpfs memory quota. Engine-managed
  #   proc/sys/dev, /dev/shm and generated hosts/hostname/resolv.conf files are
  #   ordinary runtime facilities, not extra configurable host-source grants.
  #   The requested mount set has exactly the checkout bind and this tmpfs.
  #   A host-side nested mount below checkout is not another authorized source.
  # - Override image User, WorkingDir, Entrypoint and Cmd with frozen host UID:GID,
  #   workspaceFolder, an empty entrypoint and the complete literal supplied argv.
  #   Image entrypoints and default commands never precede or wrap the workload.
  #   Use the frozen immutable image config ID, never a tag or replacement image.
  #   Preserve approved image environment defaults except controller HOME/TMPDIR;
  #   overlay approved literal containerEnv. Forward no controller environment,
  #   supplementary groups, engine socket or SSH agent. No implicit shell.
  # - Use private PID/IPC/UTS/mount/network namespaces, no host namespace modes,
  #   no privilege/device/capability additions and no disabled engine confinement.
  #   Runtime probes cover these namespaces; no user-namespace support claim.
  # - Attach stdin/stdout/stderr before start, with engine TTY disabled, preserving
  #   separate byte streams even when redirected. No new TTY option is specified.
  #   stdin EOF closes only worker stdin, not output drains or the session. Drain
  #   final stdout/stderr after observed exit; controller diagnostics use stderr.
  #   A successful run adds no controller bytes to workload stdout.
  #
  # Required sequence: normal invocation/preflight/freeze/publication, durable
  # intent, one unstarted create, fresh full-ID inspection, durable concrete
  # ownership, full boundary verification, attach, start, observed primary exit,
  # owned cleanup, full-ID absence confirmation and durable completion. Inspect
  # actual configuration, not just the outgoing create request. No ready/start
  # on absent, contradictory or unavailable observations; no implicit retry create.
  # Reuse slice-9 ownership bindings before each mutation. Run-capable create and
  # cleanup now recognize exactly the frozen checkout/tmpfs boundary and a worker
  # which ran; do not simply remove the existing no-mount/never-started guards.
  # Keep slice-9's unstarted-only contract intact as its own restricted operation.
  # Cleanup of run resources must still refuse foreign/mismatched identity and
  # revalidate original snapshot/daemon/full ID. It need not reread current policy
  # or approval. No deletion by name, prune, shared-image or volume deletion.
  # A boundary mismatch on an otherwise owned unstarted resource forbids start
  # but permits safe owned cleanup; a mismatched ownership identity forbids mutation.
  #
  # Observed nonzero primary exit wins over cleanup failure, including 1/2/3/70/75.
  # Zero is returned only for known workload success AND confirmed durable cleanup.
  # Ordinary primary exit also removes still-running descendants; their lifetime
  # cannot keep the session alive. Required removal may terminate those descendants
  # only on the revalidated owned worker. No detached mode or exec command here.
  # Cleanup cause mapping follows T-11: ownership refusal 1, invalid recovery
  # configuration 2, missing engine environment 3, unclassified controller error
  # 70, transient engine failure 75. Keep workload and cleanup outcomes separate.
  # New plain stderr rules are run.isolation-unverified (observed mismatch, 1),
  # run.isolation-inspection (unavailable observation, 75), and run.cleanup-<cause>
  # with causes ownership/configuration/environment/internal/temporary as below.
  # Existing prerequisite/snapshot/ownership failures keep their specific causes.
  # No raw argv, environment, response body or copied workload output belongs in
  # diagnostics or ownership records. Deliberate workload streams are not logs.
  #
  # Supersession for the IMPLEMENTER, not edits in this specification commit:
  # ID-RUN-06/07/13/19 and ID-APPROVAL-26 lose ONLY their temporary startup-unavailable
  # expectations and snapshot-only effect limits. ID-RUN-14's first successful run
  # can now create/execute/clean; its later refusal still has no startup effects.
  # Update those local HTTP fixtures to model actual owned startup/cleanup and
  # assert exact argv, matching approval, immutable snapshots, fresh preflight,
  # no consent/pull/build/host execution and only owned resource effects. They
  # remain local, never silently become real-engine tests or @wip regressions.
  # For executable-looking --json/--help/--, the fixture observes that exact Cmd;
  # wrapper parsing cannot consume it. Do not require a real executable of that
  # name on the host. This file supplies the new actual execution evidence.
  #
  # Fixture/step handoff: EVERY step phrase in this file is NEW. Givens prepare
  # disposable checkout/state, independent canonical approval seeds, trusted probe
  # files and fault/barrier configuration only. They never invoke approve, product
  # run or production code to manufacture their expected results. Checkpoint after
  # fixture edits; record later fixture writes separately from product effects.
  # Never touch operator state. All actions preserve early returns as observations
  # for Then; missing launch/inspection must not hang or fail a setup prerequisite.
  #
  # Local cases use a test-only cmd assembly of the real run command/domain and
  # session engine, with both I/O-free fake contracts and the disk/SDK adapters
  # against a Unix HTTP Engine API fixture. No real engine, production injection
  # switch or product imports in feature steps. Wire a compileable unavailable
  # boundary in the red step commit if needed; it must return data, not fake success.
  # Positive controls traverse the same assembly and adapters as fault rows.
  # Exact event ordering comes from port-bound observation and real disk durability
  # operations; a file merely existing is not fsync evidence. Capture every request,
  # including refused/failed requests and hijacked attach streams. Fresh inspection
  # and recorded identity must precede each start/removal; create replies are not proof.
  #
  # @engine uses only features/README.md's guarded Linux amd64 CI tier and T-20's
  # independently inspected cached digest/config ID/host UID/GID. Extend existing
  # test-only native request recording for attach/start/wait/remove, preserving
  # doctor's read-only recorder. Runtime cases invoke the actual product binary.
  # Audit resources by independently observed full IDs and preserve unrelated
  # resources, image references, approvals and snapshots. Always-cleanup is bounded,
  # identity-checked harness work, recorded AFTER product observations and never
  # counted as product cleanup. No image pull/build/substitute in any scenario.
  # Trusted probes may be standard-library Go helpers built by the harness into
  # the disposable checkout, run only in the worker, not new image contents or
  # consumer scripts on the host. No test-only helper is production code.
  #
  # Network probes are the explicit executable's earliest application operations,
  # before any blocking handshake; repeat them during foreground execution. There
  # is no earlier image entrypoint or setup. Use per-attempt nonces and listener
  # receipts, not exit status alone. Each denied route has the SAME probe/client
  # reach it from a trusted positive-control context before and after the worker
  # attempt. Use fixture-owned dual-stack listeners/resolvers and an isolated
  # control network; never query public DNS, real cloud metadata or real credentials.
  # The fixture may own a bridge/control container using the SAME cached image;
  # those are test controls, never product-created resources or a product topology.
  # Arrange synthetic private/link-local metadata routes entirely inside that
  # controlled topology. Inability to establish any named positive control fails
  # the test, never skips it or turns a timeout/NXDOMAIN into isolation evidence.
  # Worker loopback can reach its own listeners; it cannot reach host/control
  # listeners, including services on the host's loopback at the same port.
  # Every denial assertion requires a complete, nonempty report identifying each
  # planned route and both phases with an attempted operation and its result;
  # absent execution/reports or an empty receipt list alone cannot satisfy it.
  #
  # Commit step definitions red first with all these @wip tags retained. Local
  # assertion-level red/green runs remove @wip for the run; engine red runs use
  # only the coordinator's guarded CI red_scenarios dispatch, as README specifies.
  # Every example must fail at its named Then before implementation. Undefined
  # steps, unavailable fixture controls and today's startup refusal are not
  # recorded red evidence until the assertions actually run. This spec records
  # expected failures only and supplies no runtime or mutation evidence.
  # Coordinator exception (2026-11-06), also standing for slice-14: cases already
  # passing against earlier slices are accepted regressions after confirming they
  # check product behavior; record the earlier slice above the tag and turn it live.
  # Engine red checkpoint for 06/07/13 is accepted from run 42138046011 at ba71f14;
  # their passing runtime evidence still belongs to CI at the actual pushed head.

  # Slice-13 carries ID-OFFLINE-01/04/05/15 from slice-10, as q-7 directs.
  # These IDs were allocated in 7920219 and retagged, still @wip, in dad6d1f;
  # they are preserved, not newly minted or replacements for sibling scenarios.
  # Specification source: slice-10 at 2ce7bec52abc114008bd9e17d805841fdbc2def1.
  # Main at the specification base ffe148d5a2cfcaad65bd9df721b053105e385c25
  # still stopped after preflight. Slice-10 has since merged into main.
  # Integration retains one copy of each ID and this slice-13 handoff, with
  # all slice-10/14 scenarios and their dependency-branch tag states intact.
  # The following handoff applies only to slice-13 cases 01/04/05/15.
  #
  # Authorities: docs/charter.md, docs/plans/offline-run-lifecycle.md (AC-05,
  # AC-21/22/23/41), docs/architecture.md (Slices), docs/architecture/arc42.md,
  # and the person's A2/A3/A4. The source feature and decision 0008 on slice-10
  # supply the settled foreground boundary. This spec adds no security mechanism.
  # Linux amd64/native Docker is the target, not a runtime support claim.
  # All four cases are LOCAL @linux contracts: no real engine in setup, actions
  # or cleanup. Slice-14 owns native isolation and teardown proof; slice-12 owns
  # cancellation, controller loss and aggregate budgets; slice-11 owns status/stop.
  # Calls/startup/teardown remain bounded to 10/120/30 s, never a workload limit.
  # No hooks, image acquisition, proxy, service/network creation, ports,
  # credentials, persistent worker state, detached execution or exec command.
  # Checkout edits and protected approval/snapshot/ownership records survive.
  #
  # Extend internal/slices/run/{command,domain,port,<named adapters>} and shared
  # internal/engine/session/{domain,port,<named adapters>}; only cmd assembles.
  # Reuse slice-8 preflight/frozen publication and slice-9 durable ownership.
  # Preserve slice-9's separate unstarted-only capability and cleanup contract.
  # Reuse the pinned github.com/moby/moby/client v0.6.2 and api v1.56.1 for
  # engine calls and stream framing, Go 1.27.3 and golang.org/x/sys v0.48.0
  # for existing filesystem/process adapters. No new dependency or service;
  # no shell client, handwritten protocol or standard-library allowlist change.
  # Preserve licenses/notices and value-driven OS logic. Domains and porttest
  # fakes do no I/O; run shared contracts against both fakes and adapters.
  #
  # Exact frozen runtime boundary, inherited from slice-10:
  # - Immutable image config ID, effective non-root host UID:GID, no extra groups;
  #   frozen workspaceFolder, literal supplied argv, empty image entrypoint.
  #   Disable image healthchecks and the daemon init wrapper. Preserve approved
  #   image environment defaults, overlay literal containerEnv, then set HOME
  #   and TMPDIR to /tmp. No controller environment, host helper or chown.
  # - Sole host source: revalidated checkout bound read/write at /workspace,
  #   private/nonrecursive, no imported nested host mounts or source creation.
  #   workspaceFolder selects an existing directory beneath it, not a mount.
  #   One requested tmpfs at /tmp, rw,exec,nosuid,nodev,mode=1777. No named/anonymous
  #   volumes, extra host directory, host /tmp/home/socket or persistent cache.
  #   Engine-managed proc/sys/dev, /dev/shm and generated hostname/hosts/resolver
  #   files are runtime facilities, not configurable host-source grants.
  # - NetworkMode none, no extra network attachment or published ports; private
  #   namespaces, read-only root, CapDrop ALL, no-new-privileges, pids 4096.
  #   No privilege/device/capability additions or disabled engine confinement;
  #   no memory/CPU/tmpfs quota or user-namespace support claim.
  # - No auto-remove/restart policy. Engine workload logging disabled. Attach
  #   separate streams before start with TTY disabled. Observed primary exit,
  #   final output drain and confirmed durable owned cleanup precede success.
  #
  # Required ordering: preflight and durable frozen selection, durable intent,
  # one unstarted create, independent full-ID ownership inspection, durable
  # concrete-ID publication, actual boundary verification, attach, fresh
  # identity/boundary revalidation before start, observed exit, owned removal,
  # full-ID absence confirmation and durable completion. Never trust only a
  # create response or outgoing request. No implicit create retry. Revalidate
  # trusted record/snapshot, daemon and full resource identity before mutation.
  # A boundary mismatch on an owned worker prevents launch but permits owned
  # cleanup; a foreign/mismatched ownership identity permits no mutation.
  # Cleanup uses original protected bindings, not current request/approval values.
  # No name-only removal, prune, shared-image deletion or deletion of host files.
  #
  # Step handoff: these four cases still need step definitions. Reuse the
  # existing feature helpers in offline_local_steps_test.go,
  # session_probe_test.go, session_fixture_test.go and offline_contract_engine_test.go
  # from slice-10, plus its cmd/itos-container/offline_contract_test.go assembly.
  # Those presently bind OFFLINE-02/03, not these four IDs. Extend their protocol
  # and observations; feature steps import no product packages and assert only
  # actual command results, file effects and port/HTTP observations. Do not return
  # a precomputed RunResult or derive expected settings from a create request.
  #
  # Each Given only prepares disposable checkout/state, independently encoded
  # canonical approval/snapshot fixtures, cached-image API responses, synthetic
  # markers and fault/barrier configuration. It invokes neither approve nor run,
  # and never calls production canonicalization to manufacture expected records.
  # No operator state or real credentials. Checkpoint bytes/modes after setup;
  # keep later fixture writes distinct from product effects in the event journal.
  # The When executes the real command, preflight, session domain and classifier
  # through a test-only cmd assembly with both in-memory ports and disk/SDK
  # adapters against a Unix HTTP Engine API fixture. No product injection flag.
  # Both backends traverse production decisions; the SDK tier observes actual
  # create/inspect/attach/start/wait/remove calls and real disk durability calls.
  # In-memory ports never perform filesystem/process/socket work themselves.
  # Every fault case has a fault-free control through the same backend/assembly.
  #
  # Actions retain early returns, missing observations and unreached barriers as
  # data for Then. Race each barrier with subprocess exit and a finite fixture
  # deadline; no missing start can hang or become a Given failure. A successful
  # always-refuse implementation cannot satisfy any case's positive control.
  # Record request failures as well as successes and attach-stream operations.
  # File existence alone is not durability: require successful write, file fsync,
  # atomic publication and parent fsync in the same ordered operation trace.
  # Harness cleanup happens after product observations and cannot satisfy Then.
  #
  # Historical evidence handoff at the slice-13 specification commit:
  # Before slice-10 merged, startup-unavailable was the expected failure at
  # 01's first launch assertion, 04's first A-launch assertion, every 05 row's
  # exit-1 identity assertion and every 15 row's separate cleanup-rule assertion.
  # A refusal or undefined step alone is not evidence: first commit steps with
  # @wip retained, remove @wip only for local assertion-level red/green runs, and
  # record each result. Slice-10 already implements Runner, Workspace, frozen
  # create settings and most result precedence; do not claim they are absent.
  # The reviewed slice-10 head lacked cleanup-environment/3 for case 15.
  # Recheck all rows against the merged dependency before production edits.
  # Settled coordinator decision q-9 (extending q-6): a case already passing
  # against an earlier slice is accepted regression coverage after confirming
  # it checks product behavior. Comment its origin above the tag and turn it live;
  # never force a failure, rewrite the assertion or claim red for that case.
  # The q-7 split does not waive slice-13's evidence requirement. No engine or
  # local mutation run is needed here; CI owns changed-code proof at implementation.

  # Owned launch ordering and refusal boundaries. The positive row must run;
  # an implementation which always refuses cannot satisfy this contract.
  # The fixture seeds one approved checkout with a workspace subdirectory,
  # literal environment values, harmless helper sentinels and an unrelated
  # same-image worker with a different ownership tuple. Inspect requests AND
  # independently held observations against these inputs; record the full
  # create-to-durable-completion trace and both workload/result streams.
  # The local argv probe is a fixture engine response, never a host executable.
  # Regression from slice-9 durable ownership and slice-10 inspected launch;
  # passed through both local backends before slice-13 production changes (q-9).
  @slice-13 @ID-OFFLINE-01 @linux
  Scenario: Run verifies durable ownership and the full boundary before launch
    Given an offline run contract fixture with approved settings and successful engine observations
    When the offline contract executes an argv probe through both fake and disk SDK adapters
    Then each offline run starts exactly one inspected owned worker after durable intent, owned ID, boundary verification and attach
    And each create and inspection has the exact frozen image, UID GID, workspace, argv, environment and hardened runtime configuration
    And each offline run observes exit zero and confirms owned removal before returning zero
    And no offline operation acquires images, executes host helpers or changes unrelated resources

  # Change one inspected field after an otherwise correctly configured create.
  # "missing" and "unavailable" are observation faults, not a compliant default.
  # Full-ID ownership still matches, allowing cleanup without executing the worker.
  # Passed before activation: slice-10 commit f069faa already verifies the fresh
  # inspected boundary and refuses launch while retaining owned cleanup authority.
  # Accepted as regression coverage under the coordinator's 2026-11-06 decision.
  @slice-10 @ID-OFFLINE-02 @linux
  Scenario Outline: A created worker with an unverified boundary never starts
    Given an offline run contract fixture whose pre-start inspection has "<defect>"
    When the offline contract attempts launch through both fake and disk SDK adapters
    Then each offline run reports "<rule>" with exit <exit> before any start
    And each offline run attempted one create but no entrypoint, exec or workload instruction
    And each offline run cleans only the independently revalidated owned unstarted worker

    Examples:
      | defect                              | rule                      | exit |
      | network mode bridge                 | run.isolation-unverified  | 1    |
      | additional network attachment       | run.isolation-unverified  | 1    |
      | published port                      | run.isolation-unverified  | 1    |
      | root user                           | run.isolation-unverified  | 1    |
      | different primary GID               | run.isolation-unverified  | 1    |
      | supplementary group                 | run.isolation-unverified  | 1    |
      | writable root                       | run.isolation-unverified  | 1    |
      | extra host bind                     | run.isolation-unverified  | 1    |
      | different checkout bind source      | run.isolation-unverified  | 1    |
      | shared bind propagation             | run.isolation-unverified  | 1    |
      | missing tmpfs                       | run.isolation-unverified  | 1    |
      | named volume                        | run.isolation-unverified  | 1    |
      | anonymous volume                    | run.isolation-unverified  | 1    |
      | missing CapDrop ALL                 | run.isolation-unverified  | 1    |
      | added capability                    | run.isolation-unverified  | 1    |
      | missing no-new-privileges            | run.isolation-unverified  | 1    |
      | privileged mode                     | run.isolation-unverified  | 1    |
      | host PID mode                       | run.isolation-unverified  | 1    |
      | host IPC mode                       | run.isolation-unverified  | 1    |
      | host UTS mode                       | run.isolation-unverified  | 1    |
      | extra device mapping                | run.isolation-unverified  | 1    |
      | disabled seccomp confinement         | run.isolation-unverified  | 1    |
      | pids limit other than 4096           | run.isolation-unverified  | 1    |
      | restart policy always               | run.isolation-unverified  | 1    |
      | auto-remove enabled                 | run.isolation-unverified  | 1    |
      | image entrypoint retained           | run.isolation-unverified  | 1    |
      | changed command argument            | run.isolation-unverified  | 1    |
      | wrong working directory             | run.isolation-unverified  | 1    |
      | changed literal environment         | run.isolation-unverified  | 1    |
      | missing security configuration      | run.isolation-inspection  | 75   |
      | unavailable boundary inspection     | run.isolation-inspection  | 75   |

  # The write fault applies to every owned-record publication, including cleanup.
  # The complete pre-create intent survives. Clearing the fault is a separate
  # explicit cleanup action, not permission to launch after a failed publication.
  # Passed before slice-10: slice-9 established durable concrete-ID publication
  # before mutation and recovery from retained intent after a persistent fsync fault.
  # This accepted regression now exercises that contract through the foreground runner.
  @slice-10 @ID-OFFLINE-03 @linux
  Scenario: Run cannot execute a worker whose concrete ownership is not durable
    Given an offline run contract fixture with persistent owned-record fsync failure
    When the offline contract attempts launch and later retries cleanup after clearing the fault
    Then each first offline run reports ownership publication failure with no start or usable launch handoff
    And each first offline run retains the complete protected intent and independently observed unstarted worker
    And each later cleanup persists the reconciled ID before removal and confirms absence without starting work
    And the original run failure is not replaced by later cleanup success

  # Only request contents/current approval change; original path identities and
  # snapshot remain intact. One selected session uses A; a new invocation uses B.
  # Prepare /workspace/a and /workspace/b and distinct literal APP values in A/B.
  # Keep checkout identity, engine, cached image and effective UID/GID the same;
  # neither a host identity change nor a new permission is needed for this case.
  # Given stores A as active and B as independently encoded fixture material.
  # When pauses after A's durable selection, edits manifest bytes in place and
  # installs B's active approval as a separate fixture operation, then releases
  # A. Start a fresh invocation only after A finishes. The fixture never approves.
  # Observe both real starts, exact A/B bindings, untouched A snapshot bytes and
  # post-selection input reads for each invocation. Frozen snapshot reads and
  # filesystem identity checks remain allowed; re-reading request values is not.
  # Regression from slice-8 frozen selection and slice-10 launch consumption;
  # passed through both local backends before slice-13 production changes (q-9).
  @slice-13 @ID-OFFLINE-04 @linux
  Scenario: Launch consumes the selected frozen settings after checkout and approval edits
    Given an offline run contract fixture with independently seeded approved settings A and B
    When run freezes A and the fixture replaces manifest environment, workspace request and active approval with B before create and a fresh run follows
    Then the first offline worker actually starts with exactly A's image, UID GID, mounts, working directory and literal environment
    And the fresh offline worker starts with exactly B while A's snapshot remains unchanged
    And neither invocation rereads policy or manifest values after its frozen selection
    And both offline runs preserve ownership, isolation and confirmed cleanup

  # Unlike edits to request contents, replaced filesystem identity cannot be used
  # as the mount source. The When replaces paths inside a disposable parent only.
  # Every barrier races with early process exit so the red implementation reaches Then.
  # Given seeds a real embedded .git directory, an existing workspace subdirectory
  # and a distinct outside target/sentinel, all beneath a private fixture parent.
  # It only arms a barrier; When selects/freezes the valid original checkout.
  # Pause before the last pre-create identity check, or after unstarted create
  # and durable ownership but before the final pre-start identity check. Rename
  # the selected original aside and put an outside symlink at its old name.
  # Real disk cases perform these replacements; memory cases change the matching
  # identity observations without I/O. Keep snapshot, daemon and owned ID intact.
  # Require zero creates for before-create rows, one unstarted owned create for
  # after-create rows, no start in either, and owned removal/confirmed absence for
  # the latter. Outside bytes/modes stay unchanged, and no request uses that source.
  # Restore paths only in harness teardown AFTER observations; restoration cannot
  # rescue product cleanup. Do not relax ownership checks to clean a foreign ID.
  # All five rows regress slice-10 workspace pinning and identity revalidation,
  # including its checkout-independent cleanup fix; baseline passed (q-9).
  @slice-13 @ID-OFFLINE-05 @linux
  Scenario Outline: Checkout substitution cannot redirect the worker mount or working directory
    Given an offline run contract fixture with a launch barrier at "<boundary>"
    When the offline run reaches that barrier and the fixture replaces "<path>" with an outside symlink before release
    Then the offline run refuses the changed checkout identity with exit 1 and no start
    And the outside target is neither mounted, modified nor used as the working directory
    And any already created owned worker is cleaned without touching the substituted source

    Examples:
      | boundary                     | path                  |
      | before create                | checkout root         |
      | before create                | embedded .git         |
      | before create                | workspace subdirectory |
      | after create before start    | checkout root         |
      | after create before start    | workspace subdirectory |

  # Slice-17: close the interval AFTER the final checkout identity check and
  # BEFORE the daemon resolves the worker's source. OFFLINE-05 remains the
  # earlier-check refusal contract; another stat or a pathname comparison does
  # not close this interval. At specification base 7e7acfa, session/docker/run.go
  # still sends binding.Checkout.Root as Source. Workspace pins detect changes
  # but supply no inode-bound source to Docker, and ownership records describe
  # only the worker. This is still true at the drafter's base ba0ba6b. Native
  # red evidence is accepted for 29/30 below; the local steps and assertion-level
  # red checkpoint for all 25 rows of 25-28/31/32 are also committed, as below.
  #
  # Authorities: the charter, pilot AC-05/06/07/22/23/25, the offline lifecycle
  # contract, arc42's Foreground run/Recovery, and slice-17's registry brief.
  # Settled scope: provide a protected inode-bound source through shared engine
  # ports/adapters, record ownership before use, retain checkout edits and the
  # sole-host-source boundary, and cover foreground teardown and failure retention.
  # Slice-16 owns overlapping-checkout admission. These cases inject replacement
  # from a trusted disposable fixture, so refusing overlaps cannot satisfy them.
  # Slice-18 owns discovering/releasing retained anchors with fresh status/stop,
  # controller-loss recovery, repeated stop and cross-session recovery conflicts.
  # Coordinator q-36 merges slice-18 into slice-17 to resolve the integration
  # cycle. Implement features/anchors.feature here with its own red evidence
  # before activating anchored runs. Preserve live recovery; no unattended restart.
  #
  # Source and lifetime decisions:
  # Coordinator q-19, 2026-11-06 ~22:55 UTC, and q-27, ~23:50 UTC, supersede
  # earlier mechanism, verification timing and retention requirements. The
  # person reviews these decisions later; they are settled for implementation.
  # The anchor is an owned Docker local volume with type=none, o=bind and
  # device=/proc/<controller-pid>/fd/<n>, naming the controller's own O_PATH
  # descriptor for the validated checkout. Hold that descriptor from the final
  # identity check until ContainerStart returns. The worker mounts the volume
  # at /workspace, with copying disabled, instead of binding the checkout path.
  # dockerd performs the bind; the controller gains no CAP_SYS_ADMIN, performs
  # no host mount and starts no new long-lived helper. The kernel must resolve
  # the descriptor to the original inode, never a readlink-derived pathname.
  # Prove the Moby/kernel hypothesis first in native CI with assertion-level
  # red then green for the post-check substitution. If Moby resolves the device
  # by name or rejects /proc, stop with the evidence; do not select a substitute
  # mechanism. The local SDK fixture is not evidence of kernel resolution.
  # The labelled volume is the durable anchor record, published before worker
  # create and released last, after confirmed worker removal. After start the
  # worker mount retains the inode for the worker's life; no descriptor holder
  # must outlive the controller. Slice-18 adds recovery's volume release.
  #
  # An anchor is an owned mount-source resource which continues to name the exact
  # validated checkout directory's device/inode despite renaming or replacing
  # its original path or an ancestor. It exposes the SAME writable files, not a
  # copy, snapshot, hard-linked reconstruction or new project volume. A symlink
  # to the original pathname, a resolved pathname, matching bytes, or a descriptor
  # which the daemon turns back into that mutable pathname is not an anchor.
  # Its namespace entry and lifetime are protected from the worker. Matching
  # host/worker UID or a random name alone provides no protection. Neither anchor
  # management paths nor their parents/control records enter the worker mount.
  #
  # The worker still gets exactly one host source, read/write at /workspace,
  # private and nonrecursive, excluding nested host mounts; workspaceFolder
  # remains an existing directory under it. Retain /tmp tmpfs, the frozen image,
  # argv/environment, host non-root UID:GID and every other offline restriction.
  # No extra worker mount, copied checkout, chown, persistent worker volume,
  # checkout helper execution, engine reconfiguration or elevated worker is allowed.
  # The anchor is session control infrastructure, not a new permission in the
  # manifest or approval; keep the original checkout identity in frozen settings.
  # This one owned local volume replaces the earlier raw checkout bind; it is
  # the sole exception to this file's earlier no-volume/no-volume-deletion rules.
  # Other named/anonymous volumes and persistent worker data remain forbidden.
  # Only the independently verified anchor may be consumed by create/start.
  # Protected-path spelling alone cannot replace the identity observation.
  # Unsupported anchoring refuses; there is no original-path fallback.
  #
  # Retain existing refusal when identity replacement is observed BEFORE the
  # final launch check (OFFLINE-05). For the post-check substitutions below,
  # the already submitted start must use the pinned ORIGINAL inode or refuse
  # without executing in a substituted checkout, with owned teardown and no
  # path fallback. Q-27 (2026-11-06 ~23:50 UTC) settles the detector: immediately
  # after ContainerStart returns, inspect State.Pid. Q-39 (2026-11-08 ~06:35 UTC)
  # refines this: hold a pidfd, freshly confirm the same live PID via full-ID
  # inspect, then stat /proc/<pid>/root/workspace and compare device/inode.
  # Check the held process around stat so numeric PID reuse cannot verify a mount.
  # The worker runs as the host UID with no-new-privileges. Use the PID from
  # fresh inspection of the owned full ID, never a cached PID, the controller's
  # own /workspace, a volume mountpoint or the current checkout pathname.
  # A mismatch or other unreadable workspace means immediate owned kill/removal
  # and mount refusal. Q-42 refines unavailable stat: on ENOENT, ESRCH or EACCES,
  # poll the held pidfd. An exited worker follows q-39; a still-live worker records
  # "not observed: worker root changed" and continues without claiming verification.
  # The descriptor-backed volume prevents
  # substitution; this check
  # detects a failed anchor and cannot precede the first workload instruction.
  # If fresh owned inspection establishes that the worker exited before the
  # observation, retain its actual wait result and tear down normally. Persist
  # mount_detector as "not observed: worker exited" and show it in status; never
  # claim verification. Unavailable inspection or an unusable PID while the worker
  # still runs requires refusal. Do not wait for normal workload completion
  # or a graceful-stop interval before attempting owned kill/removal. Preserve
  # the existing bounded calls/teardown and ownership checks for every mutation.
  # No gate binary, extra mount, privilege or long-lived helper is authorized.
  # A detector refusal after successful start must fail native acceptance, even
  # if teardown precedes probe output. Stop with evidence if Moby rejects the
  # /proc source or resolves it by name; do not select another mechanism.
  # Do not repair, reapprove, copy or restore the substituted checkout path.
  # A healthy no-substitution control must work through its own anchor; always
  # refusing is not an implementation of this capability.
  #
  # Ownership decisions, observable in protected state and ordered I/O traces:
  # After fresh preflight/frozen publication and public session registration,
  # durably publish anchor intent BEFORE any anchor allocation. Bind it to the
  # session ID, original project/snapshot/fingerprint, effective host IDs,
  # selected socket/daemon, validated checkout device/inode and a fresh random
  # operation identity. Reuse the existing 256-bit entropy and protected-store
  # rules. Independently observe the allocated volume's concrete identity,
  # labels and exact options, then durably publish ownership BEFORE worker
  # create. Detect a mounted backing-inode mismatch immediately after start as
  # specified above; volume allocation alone has not yet established that mount.
  # Record the relationship to the worker intent/full ID when one exists.
  # A returned source string or create response alone is never ownership proof.
  #
  # Anchor records use the existing protected host state, outside the checkout,
  # with no-follow/pinned ancestors, private directories/files and strict decoding.
  # Version or explicitly discriminate mount-bearing ownership so a reader that
  # cannot account for its anchor refuses instead of declaring cleanup complete.
  # Preserve old unstarted-only records and their no-mount capability unchanged.
  # Use complete writes, file fsync, atomic publication and parent/ancestor fsync;
  # mere file existence is insufficient. Failed publication returns no usable
  # source or launch handoff. A possibly allocated anchor keeps its original
  # durable intent and observed identity for reconciliation, never an untracked
  # best-effort resource or a second allocation after an uncertain response.
  # Concrete Go types are adapter-owned; q-19 fixes the local driver's options
  # and /proc/<controller-pid>/fd/<n> device form, not a resolved source path.
  #
  # Keep the descriptor through ContainerStart's return and the owned volume
  # through workload execution and uncertain create/start/remove operations.
  # Release the volume only after the worker is confirmed
  # absent by full ID, or positively proven never created because no create was
  # issued. A name-only 404, failed request, stopped workload, closed connection
  # or controller exit is not that proof. Incomplete removal retains the volume
  # and protected ownership even AFTER the foreground controller exits. Do not
  # require the /proc descriptor path to remain usable after that exit or a
  # stopped worker's mount to persist. Recovery must never recreate the volume
  # from the current checkout pathname. Do not mark the session stopped until
  # worker absence, anchor release/absence and durable completion all succeed.
  # Cleanup uses protected original ownership, not mutable checkout paths or
  # current approval. Never remove checkout contents, a foreign anchor or an
  # unrelated resource, and never force/lazily detach an unverified mount.
  #
  # Presentation decisions: new plain stderr rules run.mount-write (75) for
  # anchor intent/ownership publication failure, run.mount-unavailable (3) for
  # an unsupported/unavailable anchoring facility, run.mount-refused (1) for
  # unsafe/mismatched source identity, and run.mount-uncertain (75) when source
  # allocation cannot be settled. Q-27/q-39 detector failures, including an unmade
  # stat while the worker still runs, report run.mount-refused with classification
  # 1; preserve any actually observed nonzero workload exit separately under the
  # existing result rule.
  # A post-start refusal never claims that the worker did not execute. State
  # the cause and safe corrective guidance; never suggest falling back to a
  # path, weakening isolation or auto-approving.
  # Anchor teardown uses existing run.cleanup-ownership (1) and
  # run.cleanup-temporary (75), separate from observed workload exit. A nonzero
  # workload result wins; zero plus incomplete cleanup is nonzero. Retain the
  # registered session ID and protected evidence. The existing executable stop
  # retry remains a live contract: new anchor-bearing sessions must not make it
  # unusable. Q-33 accepts foreground retention's red evidence. Q-36 brings
  # slice-18's accepted recovery specification and implementation into this item;
  # it does not waive recovery's separate local and native red-first evidence.
  # No raw argv, environment, response body or copied output enters diagnostics
  # or ownership records. Existing prerequisite failures keep their own rules.
  # Calls/startup/teardown keep 10/120/30 s budgets; no new workload lifetime limit.
  #
  # Implementation handoff: extend internal/slices/run and shared
  # internal/engine/session domain/port/named adapters, reusing readiness and
  # approval ports; only cmd assembles. Run shared anchor contracts against
  # I/O-free port/porttest fakes and adapters. Reuse pinned Moby client v0.6.2 /
  # api v1.56.1 for engine transport, Go 1.27.3 and x/sys v0.48.0 for native
  # adapter operations rather than a shell client or handwritten engine protocol.
  # No new dependency/service or allowlist expansion is selected. OS is a value;
  # retain notices and architecture import boundaries. If an adapter needs a new
  # privilege/topology outside this contract, stop and report that design gap.
  # Decision 0020-descriptor-backed-checkout-anchor.md and arc42 already record
  # the planned mechanism and q-27 detector. In the implementation PR, update
  # their implementation/evidence status and affected Building-block view,
  # Foreground run, Recovery, Deployment view and ownership descriptions. Keep
  # native proof, local contracts and pending slice-18 integration distinct.
  #
  # Supersession is limited to raw checkout-path equality as proof of a source:
  # adapt OFFLINE-01/02/04's local request/inspection oracles and OFFLINE-09's
  # native mount oracle to verify the owned anchor plus ORIGINAL backing inode.
  # Keep the wrong-source, additional-mount, nonrecursive, writable-checkout and
  # protected-state denials. Preserve OFFLINE-05 and all unrelated live behavior;
  # do not re-tag live cases or relax them to accept arbitrary protected paths.
  #
  # Recovery integration prerequisite, exposed by the discarded implementation
  # draft recorded in decision 0020, now scheduled together under q-36:
  # - Live RECOVERY-21 executes run's printed retry after failed removal;
  #   RECOVERY-22 discovers/stops a worker after controller death; RECOVERY-23
  #   requires independent stops to complete only their selected session.
  # - Live LIFECYCLE-16 reconciles interrupted create/start/removal, and the now
  #   live LIFECYCLE-15 also requires fresh status/stop after controller loss.
  # These cases invoke the current run, so their newly created sessions will
  # carry anchors. Preserving only legacy worker-only records cannot satisfy
  # them. Nor can refusing every new schema, leaking a volume after reporting
  # completion, retagging a live case, or restoring the unsafe pathname mount.
  # Unknown mount-bearing records must still fail closed; that safety rule is
  # not successful recovery for a valid session created by the same version.
  # The shared registered runner already uses Recovery.stop for foreground
  # teardown and concurrent-stop reconciliation. Keep that shared engine path;
  # do not make a private foreground-only cleanup stand in for fresh recovery.
  # Existing local regressions include TestLifecycleEngineLossRetainsRecoverableFailure,
  # TestPublicRecoveryBudgetRegressions and TestRegisteredWaitReconcilesConcurrentStop.
  # Q-36 merges slice-18's reviewed features/anchors.feature (769ff5c) into this
  # branch and authorizes both specifications in this one pull request. This
  # supersedes the earlier separate-delivery prerequisite and scope prohibition.
  # Keep all IDs, live regressions and the shared Recovery.stop authority.
  # Slice-18's local and native cases still require their own step checkpoint
  # and assertion-level red before implementation. Commit native steps @wip and
  # return blocked for the coordinator's guarded CI red dispatch of 09-13.
  # The coordinating loop consolidates the registry; do not edit it by hand.
  # Q-19's descriptor anchor and q-27's post-start detector remain settled.
  # OFFLINE-30 proves retention for that handoff, never fresh-process release.
  #
  # Step handoff at ba0ba6b: local cases 25-28/31/32 are defined in
  # offline_anchor_local_steps_test.go and offline_anchor_local_assertions_test.go,
  # using offline_launch_fixture_test.go and
  # cmd/itos-container/offline_contract_test.go for registered-run assemblies.
  # Native 29/30 are defined in
  # offline_anchor_steps_test.go with offline_anchor_fixture_test.go,
  # offline_anchor_engine_test.go, offline_anchor_assertions_test.go and
  # offline_anchor_retention_test.go. Keep their submitted-start barrier,
  # independent observations and positive controls; their accepted red evidence
  # remains separate from local evidence. No new step phrase or definition is
  # introduced by this handoff update. Feature steps observe subprocess results
  # and files; they import no production packages.
  # No Given invokes run/approve or asserts product behavior. Each only prepares
  # disposable files, independent approval seeds, synthetic observations, probes,
  # fault settings and checkpoints. No real state folder or credential is used.
  #
  # Local cases run the real registered command/domain with both memory ports
  # and disk/SDK adapters against HTTP fixtures. They prove decisions, mapping
  # and real storage durability, never native mounting. Native anchor operations
  # and ALL real-engine setup/actions/cleanup remain CI-only @engine. Keep kernel
  # fault seams and HTTP responses at adapter boundaries, not precomputed CLI
  # results; fake ports do no I/O. Fault-free controls use the same assembly and
  # backends and must exercise actual anchor ownership, worker launch and cleanup.
  # Record failed operations too; never infer an unused fault was exercised.
  # Thin unavailable stubs may make the red step commit compile, but cannot
  # supply fake successful behavior. A missing capability reaches Then as data.
  #
  # Whens race barriers against child exit and finite deadlines; early refusal,
  # unreached barriers and missing records reach Then, not setup failure/hang.
  # Never demand an anchor already exists as a precondition for the red action.
  # Checkpoints separate fixture replacements from product effects. Observe
  # outcomes, resources and records BEFORE bounded, identity-checked harness
  # cleanup, including after a failed assertion. Harness cleanup is not proof.
  # Local steps were committed red first in bb19503, with contextual diagnostics
  # and both-backend assertion reporting corrected in 4c57651. Decision 0019
  # records a run with @wip removed only for execution: every one of the 25 rows
  # of 25-28/31/32 failed at its first Then on both memory and disk/SDK backends,
  # without undefined steps or setup failures. Missing allocation fails 25/31;
  # missing publication/source refusal fails 26/27; missing immediate detector
  # teardown fails 32; missing retained anchor authority fails 28. State ancestry
  # preflight failures in the restricted filesystem sandbox are not that evidence.
  # The discarded prototype's local green is not implemented or native proof.
  # The coordinator has accepted guarded CI red for EVERY row of 29/30 below.
  # That checkpoint kept all eight IDs @wip. The combined q-36 implementation
  # subsequently activated them after local green; ordinary native green CI
  # at the actual pushed head remains required. Undefined steps, skips or broken
  # controls provide no evidence.
  # No local engine or mutation run.

  # Current launch has no anchor intent/resource or bound source, so the first
  # Then fails even though its existing worker can run and clean successfully.
  @slice-17 @ID-OFFLINE-25 @linux
  Scenario: Run durably owns an inode-bound source before using it and releases it last
    Given a mount-anchor contract fixture with approved settings and a writable checkout
    When the registered run completes through both fake and disk SDK mount-anchor adapters
    Then each run durably records anchor intent before allocation and verified concrete anchor ownership before worker create
    And each worker mounts its owned local volume at /workspace with copying disabled and the exact descriptor-backed driver options
    And each worker consumes only that anchor backed by the validated checkout inode with the unchanged offline boundary
    And each controller holds the validated descriptor through the start response and immediately checks the mounted device and inode using the freshly inspected worker PID
    And each owned volume is retained until confirmed worker absence and released before durable session completion
    And each run returns zero with the checkout edit preserved and no owned ephemeral resource remaining
    And mount-anchor operations leave approval snapshots outside targets and unrelated resources unchanged

  # Fault the named anchor publication, not the existing worker-record write.
  # Short writes/file fsync fail before final publication; parent fsync may
  # leave an absent or complete record but yields no usable source. Hold the
  # named fault through the first attempt. After intent failure no anchor is
  # allocated. After concrete-ownership failure, any allocated anchor must be
  # independently released or retained with its durable original intent and an
  # explicit incomplete-cleanup result; never forgotten or consumed by a worker.
  # Today these publications do not occur and run reaches worker create instead
  # of the first Then's mount-write refusal. Include a separate healthy control.
  @slice-17 @ID-OFFLINE-26 @linux
  Scenario Outline: Anchor publication failure prevents worker creation
    Given a mount-anchor contract fixture with persistent publication fault "<fault>"
    When the registered run and its fault-free control execute through both mount-anchor backends
    Then each faulted run reports "run.mount-write" with exit 75 and no worker create or start
    And anchor allocation occurs only after durable intent and no failed publication yields a usable source
    And every possibly allocated anchor is accounted for by confirmed release or retained protected ownership with incomplete cleanup
    And each fault-free control launches through its owned anchor and confirms complete cleanup
    And mount-anchor operations leave approval snapshots outside targets and unrelated resources unchanged

    Examples:
      | fault                         |
      | anchor intent short write     |
      | anchor intent file fsync      |
      | anchor intent parent fsync    |
      | anchor intent ancestor fsync  |
      | anchor ownership short write  |
      | anchor ownership file fsync   |
      | anchor ownership parent fsync |

  # These faults precede worker create. The descriptor row compares the opened
  # source's device/inode with validation before allocation; it cannot inspect
  # a mounted backing inode on an as-yet unmounted local volume. OFFLINE-32
  # covers the mounted-inode mismatch after start, as q-27 requires. The
  # replaced-source row changes the independently observed volume's ownership
  # tuple or exact driver options after publication, keeping its name the same.
  # Allocation uncertainty includes unavailable follow-up inspection and MUST
  # retain intent, not retry allocation or infer absence.
  # Same-name foreign resources are fixture-owned and must remain untouched.
  # Today no source capability is requested/verified, so the first Then fails.
  @slice-17 @ID-OFFLINE-27 @linux
  Scenario Outline: Run refuses an unavailable or unverified inode-bound source without fallback
    Given a mount-anchor contract fixture with source fault "<fault>"
    When the registered run and its fault-free control execute through both mount-anchor backends
    Then each faulted run reports "<rule>" with exit <exit> and no worker create or start
    And no operation falls back to the original pathname or allocates a replacement after uncertainty
    And source uncertainty retains the original anchor intent and source mismatch authorizes no foreign-resource mutation
    And each fault-free control launches through its owned anchor and confirms complete cleanup

    Examples:
      | fault                                                    | rule                  | exit |
      | anchoring facility unavailable                           | run.mount-unavailable | 3    |
      | opened checkout descriptor has a different checkout inode | run.mount-refused     | 1    |
      | protected source replaced after ownership publication     | run.mount-refused     | 1    |
      | allocation response lost and reconciliation unavailable   | run.mount-uncertain   | 75   |

  # Q-27's detector runs after successful start, never before worker create or
  # the first workload instruction. Given seeds normal anchor/worker ownership
  # inputs and arms only the named observation fault; it does not launch, assert
  # readiness or fabricate the command's result. When invokes the registered
  # runner and records start, fresh full-ID inspect, host stat and owned teardown
  # in order, through both backends. These are LOCAL adapter fault observations,
  # not a native substituted mount or evidence that the anchor itself is safe.
  # The device/inode rows change only the named component, retaining the other.
  # The unusable PID row returns State.Pid=0; the stat-unavailable row returns
  # a permission error for the inspected PID's /proc/<pid>/root/workspace.
  # The inspect fault affects only the detector observation; teardown's fresh
  # ownership inspections and removal remain available in all five rows.
  # Faults activate only after a successful start response. A missing detector
  # must reach Then as missing observations, not fail setup or block a barrier.
  # The healthy control independently supplies the validated device/inode and
  # requires that exact post-start inspect/stat sequence before normal waiting.
  # The worker may already have executed. Assert immediate owned kill/removal,
  # not absence of workload output, and do not invent an exit for a killed task.
  # No graceful-stop wait, fallback, second create/start or gate binary may
  # substitute for the detector. Keep the volume until full-ID worker absence;
  # failed cleanup retains protected evidence under OFFLINE-28's existing rule.
  # Current Start only calls ContainerStart and returns; the first Then fails
  # because there is no mounted-identity detector or teardown on its failure.
  # All five detector rows have the committed local red checkpoint above.
  @slice-17 @ID-OFFLINE-32 @linux
  Scenario Outline: A post-start anchor detector failure immediately tears down the owned worker
    Given a mount-anchor contract fixture with post-start detector fault "<fault>"
    When the registered run and its fault-free control execute through both mount-anchor backends
    Then each faulted run attempts the post-start mounted-identity check and immediately kills and removes only its revalidated owned worker
    And each detector refusal reports "run.mount-refused" with classification 1 and a nonzero result while preserving any observed nonzero workload exit
    And no detector refusal claims the worker never started or falls back to a pathname or another create or start
    And each owned volume is retained until confirmed worker absence and released before durable session completion
    And each fault-free control launches through its owned anchor and confirms complete cleanup
    And mount-anchor operations leave approval snapshots outside targets and unrelated resources unchanged

    Examples:
      | fault                                      |
      | mounted workspace device differs           |
      | mounted workspace inode differs            |
      | post-start inspection unavailable          |
      | post-start inspection has no live init PID  |
      | mounted workspace stat unavailable         |

  # Q-41 requires safe controller diagnostics before the next native attempt.
  # A fake engine supplies the worker; syscall failures use the disk adapter.
  # The absent-pidfd row keeps the engine worker running throughout bounded
  # exit reconciliation; no engine exit observation can justify success.
  # These local cases prove diagnostic delivery, never the Moby/kernel hypothesis.
  @slice-17 @ID-OFFLINE-35 @linux
  Scenario Outline: Mount refusals expose the failed observation without leaking payloads
    Given an anchor diagnostic fixture with "<fault>" failure
    When the registered command encounters that mount observation failure
    Then the mount refusal identifies "<check>" and the expected identity with the observed identity or syscall errno
    And diagnostic detail preserves refusal and immediate owned cleanup without private error paths or workload arguments

    Examples:
      | fault       | check             |
      | device      | mounted-identity  |
      | inode       | mounted-identity  |
      | stat        | mounted-stat      |
      | pidfd       | pidfd-open        |
      | invalid PID | worker-init-pid   |

  # Q-39 refines q-27: the descriptor-backed volume is the protection. A worker
  # that exits before the detector can observe its mount keeps its real result.
  # Record the unobserved detector durably and expose it through fresh status.
  # For a running worker hold a pidfd, re-inspect its full ID and same init PID,
  # then stat; never accept a recycled PID's otherwise matching workspace.
  @slice-17 @ID-OFFLINE-33
  Scenario Outline: Short-lived workers retain their exit without claiming mount verification
    Given an anchor detector fixture with exit <exit> at "<checkpoint>"
    When the registered command runs and fresh status reads its completed record
    Then the command returns workload exit <exit> without a mount refusal and completes owned cleanup
    And the durable record and JSON and text status report "not observed: worker exited" for the mount detector
    And the detector releases every process handle and never signals the exited worker

    Examples:
      | exit | checkpoint               |
      | 0    | before inspection        |
      | 7    | before inspection        |
      | 0    | between inspect and stat |
      | 7    | between inspect and stat |

  # Docker can still report running after the kernel has reported process
  # absence. Q-39 requires the real result, not an immediate mount refusal.
  # The fixture keeps inspections running until an exact-ID engine wait yields
  # the exit. Reconcile within the existing 10-second call budget, then freshly
  # validate owned exited state. A still-running or changed worker, unavailable
  # wait or deadline cannot supply exit evidence. Ordinary syscall failures do
  # not authorize waiting; preserve immediate refusal and PID-reuse guards.
  @slice-17 @ID-OFFLINE-36
  Scenario Outline: Kernel exit preceding Docker state publication retains the workload result
    Given an anchor detector fixture with exit <exit> at "<checkpoint>"
    When the registered command runs and fresh status reads its completed record
    Then the command returns workload exit <exit> without a mount refusal and completes owned cleanup
    And the durable record and JSON and text status report "not observed: worker exited" for the mount detector
    And the detector releases every process handle and never signals the exited worker
    And the detector awaits the engine exit notification before accepting the unobserved result

    Examples:
      | exit | checkpoint                                    |
      | 0    | before pidfd open with delayed engine exit     |
      | 7    | before pidfd open with delayed engine exit     |
      | 0    | before stat with delayed engine exit           |
      | 7    | before stat with delayed engine exit           |
      | 0    | during stat with delayed engine exit           |
      | 7    | during stat with delayed engine exit           |

  @slice-17 @ID-OFFLINE-34
  Scenario: A fresh inspection prevents a reused init PID from verifying the mount
    Given an anchor detector fixture with exit 0 at "PID reused"
    When the registered command runs and fresh status reads its completed record
    Then the detector pins the inspected PID and refuses its changed identity before reading any mount
    And the detector kills only the revalidated owned worker and completes worker then anchor cleanup

  # Q-39 includes the interval after kernel exit but before the parent reaps
  # the worker. Use a real local child and the production pidfd adapter, with
  # engine inspections held running until wait consumes that child's exit.
  # No container engine or real workspace mount is needed for this regression.
  @slice-17 @ID-OFFLINE-37 @linux
  Scenario Outline: An unreaped worker retains its exit when its workspace is already gone
    Given an anchor detector fixture with exit <exit> at "<checkpoint>"
    When the registered command runs and fresh status reads its completed record
    Then the command returns workload exit <exit> without a mount refusal and completes owned cleanup
    And the durable record and JSON and text status report "not observed: worker exited" for the mount detector
    And the detector releases every process handle and never signals the exited worker
    And the detector awaits the unreaped child's engine exit notification with status <exit>

    Examples:
      | exit | checkpoint          |
      | 0    | unreaped before stat |
      | 7    | unreaped before stat |
      | 0    | unreaped during stat |
      | 7    | unreaped during stat |

  # Q-42 models the stat errors from a changed root or namespace while a real
  # local child stays alive behind its production pidfd. The disk stat seam
  # supplies each errno; the engine wait later releases the child and returns
  # its actual exit. This proves detector handling, not native chroot support.
  @slice-17 @ID-OFFLINE-38 @linux
  Scenario Outline: A live worker with a changed root retains its result without mount verification
    Given an anchor detector fixture with exit <exit> at "root changed <error>"
    When the registered command runs and fresh status reads its completed record
    Then the command returns workload exit <exit> without a mount refusal and completes owned cleanup
    And the durable record and JSON and text status report "not observed: worker root changed" for the mount detector
    And the detector observes a live held process after the changed root stat before normal workload wait
    And the detector releases every process handle and never signals the exited worker

    Examples:
      | exit | error  |
      | 0    | ENOENT |
      | 7    | ENOENT |
      | 0    | ESRCH  |
      | 7    | ESRCH  |
      | 0    | EACCES |
      | 7    | EACCES |

  # Both rows acquire and durably own the anchor before the worker fault. The
  # mismatch row returns a wrong runtime boundary for an otherwise owned
  # unstarted full ID; cleanup must confirm that ID absent before source release.
  # The lost-create row sends create, loses its reply and returns name-only 404
  # during reconciliation: the request may still finish, so keep the anchor and
  # original intent even when no worker ID can yet be observed. No second create.
  # Neither row runs a workload or invents its exit. Today no owned anchor can
  # satisfy the first Then, regardless of the existing worker failure handling.
  @slice-17 @ID-OFFLINE-31 @linux
  Scenario Outline: Failed startup releases a source only when no worker can still use it
    Given a mount-anchor contract fixture with worker startup fault "<fault>"
    When the registered run and its fault-free control execute through both mount-anchor backends
    Then each faulted run accounts for its durably owned anchor as "<anchor>"
    And each faulted run reports "<rule>" with exit <exit> and no start or invented workload result
    And no worker create is retried and a name-only absence never permits anchor release
    And each fault-free control launches through its owned anchor and confirms complete cleanup
    And mount-anchor operations leave approval snapshots outside targets and unrelated resources unchanged

    Examples:
      | fault                                           | anchor                              | rule                     | exit |
      | owned unstarted worker fails boundary inspection | released after full-ID absence      | run.isolation-unverified | 1    |
      | worker create reply lost and name lookup absent  | retained while creation is uncertain | run.create-uncertain    | 75   |

  # Observe workload exit zero first, then inject the named fault. For the
  # missing worker observation, make removal uncertain and full-ID inspection
  # unavailable, never a 404. For the foreign anchor, change its observed tuple
  # after worker removal; a similar name cannot permit release. Completion fsync
  # faults occur after actual anchor absence, so records may describe absence
  # without durable completion; do not falsely assert the anchor still exists.
  # The first Then fails today: there is no retained mount ownership. Later
  # result assertions also expose ignored anchor-release/publication failures.
  @slice-17 @ID-OFFLINE-28 @linux
  Scenario Outline: Incomplete foreground cleanup retains anchor evidence and never claims completion
    Given a mount-anchor contract fixture with a zero-exit workload and cleanup fault "<fault>"
    When the registered run and its fault-free control execute through both mount-anchor backends
    Then each faulted run retains protected anchor ownership and reports its actual worker and anchor observations as incomplete cleanup
    And each faulted run returns <exit> with separate "<rule>" guidance and its registered session ID
    And no anchor release precedes confirmed worker absence or mutates a foreign source
    And no session completion is reported before anchor absence and durable completion publication
    And each fault-free control launches through its owned anchor and confirms complete cleanup
    And mount-anchor operations leave approval snapshots outside targets and unrelated resources unchanged

    Examples:
      | fault                                      | rule                  | exit |
      | worker removal fails and full ID remains   | run.cleanup-temporary | 75   |
      | worker removal and absence remain unknown  | run.cleanup-temporary | 75   |
      | owned anchor release fails                 | run.cleanup-temporary | 75   |
      | anchor identity is now foreign             | run.cleanup-ownership | 1    |
      | anchor completion file fsync fails         | run.cleanup-temporary | 75   |
      | anchor completion parent fsync fails       | run.cleanup-temporary | 75   |

  # Native race fixture: independent original/replacement device-inode pairs,
  # distinct nonce files, the SAME trusted reporting probe in both trees, and
  # an approved /workspace/subdir. Both targets are harmless temporary trees;
  # no host home, credentials or real socket is substituted. Prepare writable
  # nonce controls in both, plus a nested host mount with an outside sentinel.
  # A host control verifies the nested mount before and after the worker probe.
  # Independently inspect T-20's cached fixture; never pull/build/substitute it.
  #
  # The native recorder holds the actual POST /containers/<full-id>/start AFTER
  # the controller has submitted it, before forwarding it to the daemon. Thus
  # all product pre-start identity checks have finished. Rename the root or its
  # parent aside and put the example's real directory/symlink at the old name,
  # then forward that exact request unchanged. Ancestor replacement contains
  # the same relative checkout name, pointing at the replacement tree. Keep the
  # original reachable only at its moved fixture location until observations end.
  # No sleeps, production test flag, earlier validation barrier or post-mount swap.
  # The recorder must allow the old build's original-source request to reach the
  # harmless substitute; recorder rejection cannot masquerade as product safety.
  # Retain normal identity restrictions for all unrelated resources/requests.
  #
  # Probe reports /workspace's device/inode, nonce, working directory, and writes
  # a fresh nonce in subdir. Compare with independently recorded host identity
  # and the moved original's new edit, not with the outgoing request or path text.
  # Copied files cannot satisfy inode equality. The worker also attempts the
  # nested sentinel and anchor-control paths; the latter stay outside its view.
  # Capture the actual anchor/worker relationship while start is held and while
  # running, then their absence before harness teardown. A no-substitution run
  # with its own session is the working control and must exercise the same source.
  # Record protection needs attempted mutations as well as denied reads. While
  # start is held, inventory the actual protected anchor intent/ownership record
  # paths independently and send them as probe input, never as extra mounts.
  # At a live workload handshake, checkpoint those records before the probe
  # attempts append, rename to a sibling name and unlink on each regular file.
  # Require all attempts to fail and the records to retain their identities,
  # bytes and modes before releasing the workload to exit/cleanup. Distinguish
  # any controller writes in the journal from probe effects. The probe must first
  # and afterwards succeed at the same operations on separate regular-file
  # controls in its /tmp, under the same UID/GID. Never mutate protected records
  # for a positive control. Both race and no-substitution runs need a complete,
  # nonempty target/operation report; missing records, an unexecuted probe or
  # guessed nonexistent paths cannot satisfy either read or mutation denial.
  # A refused race must have reached the submitted-start barrier, leave no
  # workload report/edit, report a nonzero refusal and confirm owned teardown.
  # Missing prerequisites or a recorder refusal do not establish product safety.
  # Current code can start on the substitute; the first Then is the required CI
  # red assertion per row. A no-substitution control must execute successfully.
  # Accepted q-22 red evidence, 2026-11-06 ~23:20 UTC: run 42309692365 at
  # 51a9f48 failed this first Then in all four rows on Docker 28.0.4. The
  # worker saw 2049:7602225/7602226 and the replacement nonce instead of the
  # validated 2049:7602190. Q-27 keeps the independent probe as anchor proof:
  # a detector refusal after successful start cannot pass, even if teardown
  # beats probe output. Native green for the selected anchor remains pending.
  @slice-17 @ID-OFFLINE-29 @engine
  Scenario Outline: Substitution after the final identity check cannot redirect a submitted start
    Given a CI mount-anchor checkout with the cached image original and replacement nonce trees and a reporting probe
    And the native recorder is armed to pause the submitted worker start before daemon source resolution
    When run reaches that barrier and the fixture makes "<replacement>" before forwarding the unchanged start request
    Then the worker executes in the original checkout inode and approved subdirectory or run refuses without executing in a substituted checkout
    And the independently observed protected anchor was owned before use and the worker has exactly the original nonrecursive checkout host source
    And any started worker cannot read the replacement nonce nested host sentinel or anchor control records
    And each started worker fails every append rename and unlink attempt against the actual anchor control records while the same operations succeed on worker-local controls
    And run confirms worker and anchor absence preserving any original edit and leaving the replacement untouched
    And the no-substitution control executes through its own inode-bound anchor and confirms cleanup

    Examples:
      | replacement                               |
      | checkout root replaced by outside symlink |
      | checkout root replaced by real directory  |
      | checkout ancestor replaced by symlink     |
      | checkout ancestor replaced by directory   |

  # Keep the native removal-only HTTP 503 fault active until observations end;
  # actual create/start/wait/inspection still use the daemon. After the probe's
  # live handshake, rename the original checkout aside and install a harmless
  # replacement, then let the probe write/exit. Observe the real workload result
  # and wait for the controller process to exit. The full worker ID must remain
  # present and the SAME labelled volume and protected ownership must remain,
  # despite the old path's replacement and closure of all controller descriptors.
  # Independently inspect the volume's original name/labels/options without
  # remounting it, starting another workload or invoking status/stop recovery.
  # Neither the expired descriptor path nor a stopped worker's mount is required
  # to remain usable. Never count a source string or the worker record alone as
  # retained volume evidence. Never recreate it from the current checkout path.
  # The healthy control has the same child exit and completes both removals.
  # Identity-checked harness release happens only after all observations. This
  # hands retained state to slice-18; it does not test that item's recovery yet.
  # Today's controller has no anchor to retain, so the first Then fails even
  # when its existing workload-exit/worker-removal failure mapping is correct.
  # Accepted q-33 red evidence, 2026-11-07 ~16:40 UTC: run 42390617135 at
  # 3aae532 failed this first Then in both child/result rows with "missing
  # original owned volume and protected recovery evidence after controller
  # exit". Implementation is authorized; native green remains required.
  @slice-17 @ID-OFFLINE-30 @engine
  Scenario Outline: Failed worker removal retains the owned volume after run exits
    Given a CI mount-anchor checkout with the cached image and a removal-only transient Engine API fault
    When the anchored workload is released after checkout replacement and exits <child> and the controller returns
    Then the original owned volume and its protected recovery evidence remain after controller exit
    And native Docker still observes the exact owned worker and no anchor release was attempted
    And the observed workload exit is <child> and run returns <result> with separate "run.cleanup-temporary" guidance and its registered session ID
    And no completed-session claim is made and checkout edits approval snapshots replacement targets and unrelated resources remain intact
    And the fault-free native control preserves the same workload exit and confirms worker and anchor removal

    Examples:
      | child | result |
      | 0     | 75     |
      | 7     | 7      |

  # Literal arguments and streams. The JSON DocString is fixture data decoded
  # directly into exec argv; never pass it through commandWords or a host shell.
  # The trusted probe emits a length-delimited argument report, compared byte for
  # byte; glob matches and shell marker filenames exist to expose interpretation.
  # Smoke: literal argv reaches one inspected owned worker and cleanup confirms its absence in the
  # guarded CI engine tier
  @smoke
  # Slice-14 carries ID-OFFLINE-08/09/10/11/12/14/16 from slice-10, as q-7 directs.
  # These IDs were allocated in 7920219 and retagged, still @wip, in dad6d1f.
  # Preserve their IDs, scenario text and examples; no new ID is needed here.
  # Reviewed main f13be16397aafad4e7d4fb18e52916fed3cc3239,
  # slice-10 d726afdd003d78559e4684f3ed15177be3aea9e1, and
  # slice-13 b9fa07d78e213d08f94bff3840e46e3c9536ac6b.
  # Slice-10 and slice-13 are now merged into main. This feature retains one
  # copy of each ID, each owner's handoff and the dependency's live/wip tags.
  # The following handoff applies only to slice-14 cases 08/09/10/11/12/14/16.
  # Isolation cases remain between argv/streams and the explicit-shell case;
  # teardown cases remain beside the exit/cleanup block.
  #
  # Authorities: docs/charter.md, docs/plans/offline-run-lifecycle.md (AC-07/08,
  # offline AC-10/11, AC-22/23/25/37), docs/architecture.md (Slices), arc42's
  # Foreground run and the person's A2/A3/A4, plus q-7's ownership split.
  # Consume slice-13's ordered launch/frozen settings/cleanup contract and
  # slice-10's decision 0008; this spec adds no new security mechanism.
  # Slice-10 owns OFFLINE-02/03/06/07/13 and its local foreground regressions;
  # slice-13 owns OFFLINE-01/04/05/15; slice-11 owns public status/stop and retry
  # guidance; slice-12 owns cancellation, controller loss and aggregate budgets.
  # Read recovery.feature at slice-11 9bb080f and lifecycle.feature at slice-12
  # d8e5823 when integrating. Their commands are not prerequisites to these
  # seven cases. LIFECYCLE-15 later reuses these independent boundary controls.
  # A3 leaves a surviving worker isolated until explicit stop, not a watchdog.
  # Calls/startup/teardown retain 10/120/30 s limits, never a workload time limit.
  #
  # Settled runtime boundary, required from the first executable instruction:
  # - Linux amd64/native Docker only; immutable approved cached image config ID;
  #   effective non-root host UID:GID, no forwarded supplementary groups or chown.
  #   Override image user, entrypoint, command and working directory. Disable
  #   image healthchecks and daemon init, so no helper precedes the explicit argv.
  # - Read-only image root; sole host source is the revalidated checkout mounted
  #   read/write at /workspace, private/nonrecursive, without nested host mounts.
  #   workspaceFolder is an existing directory beneath that mount, not a source.
  # - One requested tmpfs at /tmp, rw,exec,nosuid,nodev,mode=1777; HOME and TMPDIR are
  #   /tmp. A2 excludes persistent worker volumes/caches/profiles. Engine-managed
  #   proc/sys/dev, /dev/shm and generated hosts/hostname/resolver files are runtime
  #   facilities, not extra configurable host-source grants. No tmpfs quota claim.
  # - CapDrop ALL, no-new-privileges, private PID/IPC/UTS/mount/network namespaces,
  #   pids 4096, no privilege/device/capability additions or disabled confinement.
  #   No memory/CPU quota or user-namespace support claim.
  # - NetworkMode none, inspected before start; no extra network attachment,
  #   published port, proxy, guard or product-created network/service container.
  # - Preserve approved image environment defaults with literal containerEnv
  #   overlays, then controller-owned HOME/TMPDIR. Forward no host environment,
  #   credentials, home, engine socket or SSH agent. No implicit shell or hooks.
  # - Attach separate non-TTY streams before start; no daemon workload logging,
  #   auto-remove, restart, detached mode or exec command. No image acquisition.
  #
  # Extend internal/slices/run/{command,domain,port,<named adapters>} and shared
  # internal/engine/session/{domain,port,<named adapters>} only as the evidence
  # requires. Only cmd assembles. Reuse approval/readiness/frozen storage and
  # slice-9's durable ownership, keeping its unstarted-only capability intact.
  # Domains and port/porttest fakes do no I/O; shared contracts run unchanged
  # against fakes and adapters. Native probes cannot replace local contract,
  # adapter, changed-line coverage or CI mutation evidence for any product fix.
  # Reuse pinned Moby client v0.6.2/api v1.56.1 for engine operations and stream
  # framing, Go 1.27.3 standard-library probe/transport helpers and x/sys v0.48.0
  # for native adapter calls. No new library/service, handwritten engine client,
  # shell engine invocation or allowlist change. Preserve notices and OS-as-value
  # logic. Test support and trusted probes never enter the production binary.
  #
  # Fixture and step handoff: all slice-14 phrases need new step definitions.
  # Reuse slice-10's offline_runtime_steps_test.go,
  # offline_runtime_fixture_test.go, offline_runtime_engine_test.go,
  # offline_runtime_probe_test.go and offline_runtime_assertions_test.go mechanisms,
  # plus session_fixture_test.go's independent records and approval seeds.
  # Those steps currently bind OFFLINE-06/07/13, not these seven IDs. Extend their
  # observations; do not call their product assertions from a Given. Feature
  # steps invoke the real binary and read effects, never import product packages.
  #
  # Every Given prepares only disposable checkout/state, independently encoded
  # approval data, trusted probe files, controls, sentinels and fault settings.
  # No approve command, product run or production canonicalizer manufactures
  # setup or expected data. No operator state or real credentials. Record files,
  # owners/modes, resources and image references after fixture preparation; keep
  # subsequent harness writes separate from product effects. Compile reviewed
  # probe source into the disposable checkout; execute it only in the subject
  # worker or the expressly described trusted control container, never on host.
  # Use synthetic markers and report their presence/result, not arbitrary host
  # file contents, environments or engine response bodies.
  #
  # All setup, action and cleanup needing an engine stays in features/README.md's
  # guarded CI-only Linux amd64 tier. Independently inspect T-20's supplied cached
  # digest/config ID/UID/GID; refuse absent or incompatible inputs, never acquire
  # or substitute an image. This is not permission for agents to access a socket.
  # Extend the existing test-only native request recorder, including attach/wait,
  # without weakening doctor's or slice-9's restricted recorders. Record refused
  # requests as failures; a recorder refusal cannot count as product isolation.
  # Read native observations independently of product responses and fixture
  # expectations. The product still takes its normal validation/approval path.
  #
  # Whens retain early refusals, missing reports and unreached barriers as data
  # for Then. Race every barrier against subprocess exit and a finite fixture
  # deadline. A never-started probe must reach the named behaviour assertion;
  # undefined steps, broken controls and setup errors are not red evidence.
  # Each denial needs a complete, nonempty attempted-operation report AND its
  # working positive control. Use unique per-attempt nonces, exact route/phase
  # inventories and listener receipts. Exit status, silence, ENOENT, timeout or
  # an empty receipt list alone cannot establish the requested isolation.
  # Controls run before and after the corresponding attempt with the same
  # executable/client and target operation. Never loosen the subject's settings.
  # The control checks IPv6 availability in its own network namespace, enables
  # its namespace's IPv6 interfaces and waits for tentative addresses to settle.
  # It never changes the runner or worker network. Missing kernel IPv6, setuid,
  # nested-mount, resolver or process controls fails with the actual setup error;
  # no skipped route, weaker fallback or manufactured denial result.
  #
  # Observe primary exit, full-ID absence, protected completion record and
  # unrelated resources before harness teardown. The absence record has the
  # original project, fingerprint, image and concrete ID, not just an empty list.
  # Slice-9/13 local contracts prove write/fsync/rename/parent-fsync ordering;
  # runtime re-reading a complete record does not independently prove fsync.
  # Never infer removal from DELETE success, a name lookup or a transport error.
  # Bounded identity-checked harness cleanup runs even after failed assertions,
  # but only AFTER product observations and never supplies product evidence.
  # No prune, shared-image removal, foreign-resource deletion or host-file cleanup
  # by the product. Preserve existing approval/snapshot bytes and checkout edits.
  #
  # Evidence handoff: the initial specification supplied no executed red/green.
  # Before slice-10 merged, startup-unavailable was the expected failure at
  # 08's process/child identity, 09's two root/write reports, 10's local controls
  # plus denied host access, 11's worker route reports, 12's worker resolver
  # reports, 14's observed primary exit plus cleanup, and 16's observed child
  # exit plus separate cleanup failure. Even 14's status-3 row requires an
  # observed workload exit; wrapper 3 cannot pass. Slice-10 already implements
  # much of this boundary and exit precedence; slice-13 completes the local
  # launch/cleanup contract. Run complete steps before classifying any result.
  # Commit complete steps first, retaining @wip @engine, then hand them to the
  # coordinator for guarded CI red_scenarios dispatch of all seven IDs/rows.
  # Failures must reach the behaviour assertion; undefined steps are not evidence.
  # Standing coordinator decision (q-6, extended to slice-14): an already-passing
  # case against an earlier slice is accepted regression coverage. Confirm it
  # checks product behaviour rather than its fixture, comment above its tag which
  # earlier slice it exercises, turn it live and continue without a new decision.
  # Stop only if setup fails and no step can fix it, or if the scenario cannot
  # fail against a wrong build. Never weaken a case or manufacture a red result.
  # Activation needs assertion-level red/green evidence or that verified
  # regression basis, then green CI at the actual pushed head without red input.
  # Coordinator run 42195113834 at 744f548 (2026-11-06 09:45) passed 08/09/10/11/
  # 14/16 against earlier slices. Their positive controls are required below and
  # these cases are live under q-6. Scenario 12 initially failed in its control,
  # not at a behavior assertion; those failures supply no red evidence.
  # Coordinator run 42203397615 at d76bf2f (2026-11-06 11:05) passed 12 with its
  # working resolver control. It too is accepted as regression coverage of
  # earlier slices, so all seven cases are live. Windows/macOS tests also passed;
  # that is fixture portability evidence, not container-host support there.
  # The final pushed head still needs green CI and the required code proof.

  # Inject each cause at the cleanup boundary AFTER known workload exit. A fake
  # engine refusal must not mutate a foreign resource; transport errors exercise
  # the real SDK against HTTP. Store/configuration faults exercise real adapters.
  # Record the actual child status separately from wrapper classification, even
  # when numbers coincide. Seed only synthetic sensitive markers in all inputs.
  # Given configures a future wait result and cleanup fault; it does not run the
  # workload or assert its exit. When obtains the actual observed result first,
  # then activates the fault before the cleanup operation and retains its outcome.
  # The fault-free control must produce the same child exit and confirmed cleanup.
  #
  # Concrete fault meanings (held active until after product observations):
  # ownership: a full-ID observation has a foreign ownership tuple; do not remove.
  # configuration: invalid protected recovery bytes at reopen; do not overwrite.
  # environment: the previously valid required local socket is now absent; no
  # fallback endpoint. This is missing environment (3), not transient HTTP (75).
  # internal: an unclassified controller/adapter failure at the cleanup port;
  # use a test-only failing port decorator, not a panic or fabricated CLI result.
  # temporary: the owned DELETE returns 503 with a synthetic body marker while
  # independent inspection still observes the stopped full ID. Do not infer
  # absence from an error or from a resource name. No unrelated resource changes.
  # In-memory equivalents expose the same underlying failure, not the expected
  # public code. The real command classifier must decide cause, rule and result.
  #
  # Every failure retains the protected intent reference and observed child exit;
  # none may publish cleanup completion or return zero. For the invalid-record
  # case retain those invalid bytes for diagnosis, never silently replace them.
  # Diagnostics use stderr and distinguish incomplete cleanup from stopped
  # workload. Slice-11 supplies an independent registered session ID and exact
  # same-project executable stop retry; the intent reference is not a public ID
  # or restart grant. Raw argv/environment,
  # response bodies and copied output stay out of ownership records/diagnostics;
  # deliberate workload streams and approved frozen snapshots are separate data.
  # Ownership/configuration/temporary rows regress slice-10 result precedence
  # and passed before this item (q-9). Environment/internal rows with child 0/7
  # failed the first Then on both backends: temporary/75 instead of 3 or 70.
  # Slice-13's complete cause/exit matrix remains regression coverage alongside
  # slice-11's registered retry assertions. Both backends and their fault-free
  # controls now traverse the registered runner, with no precomputed results.
  @slice-13 @ID-OFFLINE-15 @linux
  Scenario Outline: Cleanup failure preserves a nonzero workload exit and classifies successful-work failures
    Given an offline run contract fixture with observed workload exit <child> and cleanup cause "<cause>"
    When the offline contract finishes through both fake and disk SDK adapters
    Then each offline result returns <result> and separately reports "run.cleanup-<cause>" with cleanup classification <cleanup>
    And each offline result preserves the observed workload exit and reports incomplete cleanup with its registered session ID and exact executable stop retry
    And no offline result claims stopped resources before confirmed durable cleanup
    And retained offline ownership and diagnostics contain no raw argv environment response body or copied workload output

    Examples:
      | child | cause         | result | cleanup |
      | 0     | ownership     | 1      | 1       |
      | 0     | configuration | 2      | 2       |
      | 0     | environment   | 3      | 3       |
      | 0     | internal      | 70     | 70      |
      | 0     | temporary     | 75     | 75      |
      | 7     | ownership     | 7      | 1       |
      | 7     | configuration | 7      | 2       |
      | 7     | environment   | 7      | 3       |
      | 7     | internal      | 7      | 70      |
      | 7     | temporary     | 7      | 75      |
      | 75    | temporary     | 75     | 75      |

  # Slice-98: the real pinned devcontainer CLI and the host's Docker. See run.feature's slice-98
  # block for the flow. These are the only rows that run the real CLI; the local rows use the fake
  # (slice-97 learned that a fake hides a flag the real CLI refuses, a name@sha256 image the CLI
  # tries to pull, and a CI with no CLI on PATH). The image is a local one named by tag (bug-23: the
  # approval pins its ID), the CLI is the one mise pins (T-120), run from the engine jobs. The
  # fixture is slice-97's devcontainerEngineCheckout, with a plain "image" configuration, no
  # features. Each row ends with: no container carries the run's label, and the run directory
  # is gone. The workload's own report is the oracle for what it saw, as ID-OFFLINE-08..12 do.
  # The /etc/environment bind must make the CLI's own write there succeed (spike, b).

  @slice-98 @ID-OFFLINE-39 @engine @linux
  Scenario: The real CLI starts a hardened offline container and the product removes it
    Given an engine approval checkout on the native engine
    When the product runs the offline isolation probe through the devcontainer CLI
    Then the probe reports a read-only root, a writable "/tmp", "/var/devcontainer" and home, an empty effective capability set and no_new_privs set
    And the probe reports no network interface but loopback and no name resolution
    And the engine inspects the container with ReadonlyRootfs, CapDrop ALL, no-new-privileges, NetworkMode none and a PidsLimit of 4096
    And the product returns zero and no container carries the run's label

  @slice-98 @ID-OFFLINE-40 @engine @linux
  Scenario Outline: The real CLI delivers every argument literally and the command's exit code is the run's
    Given an engine approval checkout on the native engine
    And the offline argument fixture contains these exact JSON arguments
      """
      ["", "two words", "tab\tvalue", "line\nvalue", "雪", "'quoted'", "\"double\"", "*?[ab]", "$HOME", "$(touch shell-marker)", "`touch backtick-marker`", "; touch semicolon-marker", "> redirect-marker", "--help", "--json", "--no-json", "--", "--dangerously-skip-permissions"]
      """
    When the product runs the offline argument probe through the devcontainer CLI and it exits with <code>
    Then the worker report contains exactly those argument bytes in that order with no inserted or missing argument
    And no offline shell marker exists in the checkout or host fixture
    And the product exits with <code> and no container carries the run's label

    Examples:
      | code |
      | 0    |
      | 42   |

  @slice-98 @ID-OFFLINE-41 @engine @linux
  Scenario Outline: A lifecycle command runs in the hardened container, and one that cannot fails the run
    Given an engine approval checkout on the native engine
    And its configuration sets "postCreateCommand" to "<command>"
    When the product runs "true" through the devcontainer CLI
    Then the product exits with <code>
    And <report>
    And no container carries the run's label

    Examples:
      | command                          | code | report                                                           |
      | touch ~/pc-ok && test -w /tmp    | 0    | the post-create command succeeded in the hardened container     |
      | touch /usr/local/bin/pc-fail     | 1    | its error output says "run.up-failed"                           |
