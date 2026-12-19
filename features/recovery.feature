@phase-1
Feature: Inspect and stop owned offline sessions
  A person can find a session whose controller is gone and finish its cleanup.
  Recovery uses protected ownership, never labels alone, and preserves uncertainty
  about work whose exit was not observed.

  # Authorities: docs/charter.md, docs/architecture.md (Slices), arc42 Recovery,
  # and offline-run-lifecycle.md Cleanup and recovery (AC-06/22/23/28/36 offline).
  # A2 means checkout plus tmpfs, no persistent worker volumes. A3 leaves a worker
  # isolated after controller death until stop; no watchdog or unattended restart.
  # A4 retains pids 4096, with no memory/CPU quota claim. Linux amd64/native Docker
  # is the only runtime target. No list/exec/init, proxy, credentials or acquisition.
  #
  # Dependency baseline inspected for this spec: main 9efa67c and slice-10 fe02965.
  # Slice-9's intents, original snapshots and full-ID reconciliation already exist.
  # Slice-10 adds Runner and foreground cleanup. The person's q-7 split assigns
  # OFFLINE-01/04/05/15 to slice-13 and OFFLINE-08..12/14/16 to slice-14; all are
  # live, and slice-14's seven engine rows are the native isolation proof (q-6).
  # offline.feature records the native CI results and positive controls.
  # Slice-12 owns budgets, cancellation and controller-loss handling.
  # ID-LIFECYCLE-15 in lifecycle.feature verifies isolation after controller loss.
  # Its owner, slice-15, depends on slice-12 and slice-14 (q-11).
  # This file owns discovery after loss and the public recovery action. Its totals
  # still apply: 10 s per call, 30 s per stop attempt, including locks and durability,
  # without resetting on retry/reconnect. Status has a 10 s whole-invocation budget.
  # No deadline is a workload lifetime limit. No local Docker or mutation run.
  #
  # Add vertical internal/slices/status and internal/slices/stop packages with
  # command, domain, port and named adapter siblings only where needed. Extend
  # internal/engine/session for shared registration, observation and cleanup; run
  # uses those engine contracts, never imports stop/status. Only cmd assembles.
  # Keep I/O in adapters, pure domain/port APIs and I/O-free port/porttest fakes.
  # Reuse approval's protected-storage primitives, strict frozen codec and host
  # identity, and readiness's checkout/socket/daemon identity checks. This adds
  # no second approval loader or current-policy prerequisite for removal.
  # Dependency choice: existing Go 1.27.3 crypto/rand, hex, JSON and filesystem
  # APIs, golang.org/x/sys v0.48.0 for Linux descriptor locks, and Moby client
  # v0.6.2/api v1.56.1 for inspect/stop/kill/remove. Reuse these pinned maintained
  # dependencies, not a custom Engine client or Docker subprocess. No new library,
  # service or domain allowlist entry. Preserve notices and value-driven OS logic.
  #
  # Public interface choices:
  # - status takes no positional argument; stop takes exactly one session ID.
  #   Both operate only on the safely resolved effective checkout and host user.
  #   Equal basenames are not equal projects. No global scan, prefix match, intent
  #   path, container name/ID alias, --all, force override or consent prompt.
  # - IDs are 32 cryptographically random bytes encoded as 64 lowercase hex digits,
  #   allocated independently of slice-9's operation token. Never derive from PID,
  #   time, argv, checkout text or approval generation. Validate before filesystem
  #   lookup. Entropy failure refuses; an existing ID refuses without overwriting
  #   or silently drawing again. A public ID is a lookup key, never authority.
  # - Retry text is exactly `itos container stop <actual-id>`, with the validated
  #   ID substituted, accompanied by guidance to use the same effective project.
  #   No shell quoting of untrusted paths, unresolved placeholder or prune advice.
  #   JSON exposes retry as ["itos","container","stop",id], or null when complete.
  #   The harness executes that exact suffix as argv in the original project;
  #   it never shells the diagnostic or reaches the operator's installed itos.
  # - --json and ITOS_JSON=1 produce exactly one schema-1 stdout object, including
  #   refusals. Explicit --no-json overrides the environment. Plain status/stop
  #   give the same facts to stdout; diagnostics go to stderr, no colour/prompts.
  #   Only the literal environment value 1 inherits JSON. Other values, including
  #   boolean aliases and unparseable text, keep plain output unless --json is set.
  #   Successful invocations and parser/argument refusals use this same rule.
  #   Help names project scope, JSON, unknown outcomes and stop's cleanup-only exit.
  #
  # JSON contract: {schema:1, ok:bool, problems:[], sessions:[]} for both commands.
  # Stop's successful sessions array contains its one session. Status sorts by ID.
  # Each validated entry has id, project, fingerprint, state, resource, controller,
  # cleanup, workload_exit, stop_candidate and retry, plus optional mount_detector
  # as specified by q-39 below. Project/fingerprint come from
  # the original binding, never current requests. workload_exit is an observed
  # integer or null; a resource's running=false/default ExitCode is not observation.
  # Resource is created/running/exited/absent/unknown; controller is present/absent/
  # unknown; cleanup is pending/complete/unknown. State uses arc42's preparing,
  # ready, running, stopping, stopped, failed, interpreting recorded progress with
  # fresh observations. For issued creates, run/stop report stopped/complete only
  # after concrete-ID absence AND durable completion. Read-only status requires
  # safely loaded stopped/absent records and fresh concrete-ID absence. A proven
  # pre-create cancellation instead has a cancelled intent with an empty ID and
  # stopped progress; status reports its completion without an engine lookup.
  # Status reports recorded progress, not proof that an earlier fsync succeeded.
  # Unreachable/contradictory observations are failed/unknown, never stopped.
  # An absent controller with pending or unknown cleanup makes stop_candidate
  # true even if the worker is exited or unstarted; otherwise it is false.
  # A present or unknown controller does not forbid an explicit stop. A failed
  # controller lease probe remains a status problem, not cleanup authority.
  # Completed sessions remain listed, not GC'd.
  #
  # Status is read-only, including controller discovery: no record rewrite, lock
  # creation, durability repair, ownership adoption, engine mutation or launch.
  # Absent state is an empty successful list, without creating directories or
  # opening the engine. A safely read pending record can be listed with unknown
  # resource/controller facts when inspection fails, plus its typed problem.
  # Invalid/unsafe records are not trusted entries; report a problem and continue
  # inspecting independent safe entries. Never present a partial list as complete
  # success. Problems have rule, exit, message and fix, plus session only when its
  # filename is a validated ID. Sort by session then rule; process exit is the
  # largest problem exit and ok is false when any problem exists.
  # Rules shared by status/stop are recovery.usage (2), recovery.not-owned (1),
  # recovery.unsafe-state (1), recovery.invalid-state (2), recovery.environment (3),
  # recovery.temporary (75), recovery.internal (70). A missing ID in this project's
  # state is not-owned, even if another project or the daemon has a matching name.
  # Unknown schema/data is invalid-state; ownership or identity mismatch is
  # not-owned; unsafe paths/owner/modes/links are unsafe-state. Missing supported
  # engine environment is environment; timeout/unavailable observation, lock
  # contention deadline, uncertain create or uncertain write is temporary. Raw
  # SDK/parser errors never determine presentation. An unclassified defect is internal.
  # Inspection exhausting stop's total remains temporary; do not attempt progress
  # writes after expiry or reinterpret expired storage checks as changed ownership.
  # This also holds after either termination wait exhausts the total: no further
  # reconciliation, signal, removal or progress write may use expired authority.
  # Successful status returns 0 even for a known failed session needing cleanup.
  # Successful stop returns 0 for confirmed cleanup, NOT successful workload;
  # preserve a known nonzero workload_exit or null. Run keeps its existing exit
  # precedence and run.cleanup-* classifications while gaining ID/retry guidance.
  # Registration failures use run.session-registration-<cause>, with ownership=1,
  # internal=70 and temporary=75; these occur before create and have no child exit.
  #
  # Protected record choice: sessions/<lookup>/<id>/record.json beside approvals,
  # snapshots and intents under the existing state root. A schema-1 record has
  # schema, id, project, intent, state, workload_exit and last_problem. Q-39 adds
  # optional mount_detector: verified, not observed: worker exited, or refused.
  # Once recorded it is immutable and appears in JSON/text status. Missing legacy
  # data never claims verification. No other fields or detector values are valid.
  # intent is the exact relative intents/<project>/<token>.json reference; state
  # is one of the six lifecycle values; workload_exit is null or integer 0..255;
  # last_problem is null or a typed failure identifier, never arbitrary text.
  # Bind record filename/ID/project/intent to the original strict intent/snapshot;
  # lookup is lowercase hex SHA-256 of UTF-8 "itos-container/session-index/v1",
  # NUL, canonical decimal host UID, NUL and the canonical absolute checkout path.
  # This host-owned index survives writable .git replacement/removal. Its key is
  # discovery only: the original snapshot must bind that same host user and root,
  # and the original daemon/full resource identity still authorize every mutation.
  # Do not recompute the approval project from current checkout contents. No global
  # scan or adoption of an entry indexed under a different checkout is permitted.
  # do not duplicate argv, environment, settings, stream bytes or engine bodies.
  # Read one object, max 65536 bytes/depth 16, with no missing/unknown/duplicate/
  # wrongly typed fields or trailing data. A malformed record grants no cleanup.
  # Apply existing no-follow, pinned safe ancestors, effective-owner, single-link
  # regular-file protections. Directories are 0700, records/lock files 0600 even
  # under restrictive/permissive umask. Never repair unsafe state with chmod/chown.
  # Updates compare the preceding complete bytes; full write, file fsync, atomic
  # publication and parent/new-ancestor fsync precede a successful handoff.
  #
  # Allocate the public ID and operation token before create. New runs durably
  # publish a reserved intent before registration and its lock objects. Registration
  # is initially preparing/null. Under the session operation lock, run rechecks
  # cancellation and durably advances reserved to intent before sending create.
  # Intent means create may have been issued; it never permits inferred absence.
  # Legacy registrations with missing intents still report invalid-state and are
  # preserved for inspection, without automatic garbage collection or repair.
  # The intent remains discoverable if create/start/response/controller is lost.
  # No failure returns an executable retry for an unpublished or invalid ID.
  # Keep old slice-9 intent-only records intact; no automatic migration/adoption of
  # pre-interface artifacts, and no requirement to turn them into public sessions.
  #
  # Each session directory contains two persistent, protected regular lock files:
  # controller.lock and operation.lock. They are never replaced/unlinked while
  # retained records exist. Use kernel descriptor locks through an engine port;
  # no stale lockfile timeout, PID-only liveness or host PID signalling. The run
  # controller acquires an exclusive lease before registration becomes visible
  # and holds it for its lifetime, released by
  # the kernel on death. Descriptors are close-on-exec and not inherited by workers
  # or helper processes. Status tries a nonblocking SHARED lease lock: contention
  # means present, acquisition means absent (release immediately), errors mean
  # unknown. Concurrent status readers cannot make one another look like a live
  # controller. This observes a lease, not workload health or a known reason for loss.
  #
  # A separate per-session operation lock serializes run transitions and stop,
  # including revalidation, engine mutations and durable completion. Never hold
  # it across foreground waiting/stream draining, or use the controller lease to
  # block stop. Short project storage transactions do not span engine calls or
  # one session's foreground lifetime. Status reads a consistent committed view
  # under that operation lock within its total budget; it never creates locks.
  # Lock order is session operation, then short storage transactions; no cross-
  # session acquisition. A waiting stop re-reads state after acquiring the lock.
  # Before starting or mutating, run rechecks that stop has not completed or begun;
  # cleanup is terminal, never followed by a late start/recreate. Persist stopping
  # before destructive operations. Preserve original ownership evidence on errors.
  # If stdin closes while run waits and stop has already completed this exact
  # worker, run adopts cleanup completion, drains remaining output and preserves
  # a null workload exit. Slice-24 requires wrapper exit 75 and
  # run.workload-exit-unknown for that unknown result; completed cleanup is not
  # evidence of exit zero. A recorded nonzero result retains run's exit precedence.
  # If stop still holds the lock when stdin reconciliation's 10 s expires, retry
  # that observation within run's existing 30 s teardown total. Only completed
  # cleanup of the same full worker ID can clear that provisional wait failure;
  # forwarding errors and unavailable or conflicting ownership remain failures.
  # Coordinator q-28 permits stop to cancel a reserved intent while holding the
  # operation lock: durably record cancelled with an empty ID, stopped progress
  # and completed admission. No engine lookup proves or is needed for this case.
  # Resumed run exits nonzero with unknown workload exit and cannot create/start
  # or overwrite cancellation. Keep registration and snapshot discoverable.
  # Once intent records that create may have been issued, an empty concrete ID
  # and missing name remain recovery.temporary with failed state, unknown resource/
  # cleanup and an exact retry. RECOVERY-14 retains this uncertain case.
  # No missing-name observation can establish cancellation or completed cleanup.
  #
  # For an issued create, stop validates the original snapshot, actual user/canonical
  # root, pinned local socket and daemon, then freshly inspects the full resource ID.
  # Revalidate immediately
  # before EACH stop/kill/remove, including after grace waits and storage updates.
  # Match name, token/project/fingerprint labels and image ID against trusted
  # ownership, not just an ID-shaped argument. No engine-wide list/prune/adoption.
  # An intent-only uncertain create uses exact random-name AND full-ID inspection
  # and durable owned-ID publication before mutation, as slice-9 requires. Missing
  # name is still uncertain, not absence proof or permission for replacement create.
  # Current YAML/manifest/approval may be changed, missing or invalid; original
  # protected snapshot and identity remain required. No approve, host helper,
  # cached-image acquisition or launch preflight is part of recovery.
  # Writable Git identity never vetoes cleanup; full fresh checkout identity is
  # still required immediately before registered create and start, including
  # after attachment. Short launch checks compare the current root/Git identity
  # to the original approved binding without retaining a project storage lock
  # across engine calls. Recovery opens remain checkout-independent.
  # This corrects the former RECOVERY-11 Git-veto row
  # for PRRT_kwDOVkB0ws60fqg0; foreign canonical roots still refuse, even with a
  # transplanted otherwise-valid registration in their own protected index.
  # Discovery derives the index from the absolute effective root path without
  # opening the worker-controlled checkout. Removing read/search permissions on
  # that root cannot hide protected records. Cleanup still requires the original
  # snapshot's matching root and host identity plus the full daemon/resource checks.
  #
  # For a running owned worker, request SIGTERM once, allowing up to 10 s grace
  # within the original stop total; revalidate and request SIGKILL only if it is
  # still observed running. Do not inherit an image's custom StopSignal. Slice-11
  # owns this shared termination contract in internal/engine/session; slice-12
  # depends on and reuses it (q-11). Never signal a controller PID.
  # Created/exited workers need removal only. Remove by verified full ID without
  # volume deletion; confirm that full ID absent, durably mark the intent absent,
  # then publish session stopped. A DELETE reply alone is not completion. Preserve
  # unknown workload outcome on cancellation/removal; a fresh explicit exit
  # observation may fill null, but never overwrite a previously known result.
  # Repeated stop revalidates and confirms the original ID absent without further
  # engine mutations or rewriting completion. It re-establishes record/directory
  # durability by syncing, including after a visible but uncertain prior update.
  # Same-named replacements, other sessions, images, networks, volumes, checkout
  # edits, approvals and frozen
  # settings survive. Retain tombstones; no retention/GC policy is added here.
  #
  # Integration handoff: public registration extends the inherited preflight
  # preservation assertions with exact protected records and persistent locks.
  # Keep their approval/snapshot/checkout invariants and reject any other paths.
  # On implementation, supersede OFFLINE-15's temporary
  # ban on executable retries and OFFLINE-16's intent-only diagnostic expectation;
  # retain their result precedence and marker exclusions. Their current owner is
  # slice-13/14, not this drafter. Preserve SESSION's unstarted-only API; no relaxed
  # ownership checks to accommodate workers that ran. If implementing these choices
  # departs from an arc42 section, update it with a decision naming that section in
  # the implementation PR. This spec changes neither architecture nor sibling files.
  #
  # EVERY step phrase below is NEW. Reuse fixture machinery from session/offline/
  # approval, not their unstarted-only assertions. Givens write disposable inputs,
  # independently encoded records/snapshots, synthetic resources and fault/barrier
  # configuration; they never invoke run/stop/approve or assert product behavior.
  # For local cases, use the real command assembly with I/O-free port fakes and
  # production disk/SDK adapters against a Unix HTTP fixture. No production test
  # switch, product imports in feature steps or agent socket. Shared contracts run
  # against each fake/adapter; actual locking uses competing subprocesses. Durability
  # evidence observes real operations, not file existence. Record all requests,
  # including refused calls, and separate fixture changes from product effects.
  # Actions capture early refusal, process exit and bounded barrier timeout as data
  # for Then; absence of a new command/registration must not hang or fail a Given.
  # Successful controls use the same command/adapter route as fault cases.
  # Deadline contracts use a controlled monotonic clock for fake operations and
  # measured real deadlines for adapters, with a fixed 2 s scheduling tolerance;
  # that test tolerance is not additional product budget. An unavailable command
  # must reach the positive result/rule assertion, never pass an absence-only test.
  #
  # @engine cases run only in README's guarded Linux amd64 CI tier with T-20's
  # independently inspected cached image. Launch actual product processes with
  # disposable seeded approval, never approve. Read-only independent full-ID and
  # heartbeat observations precede bounded identity-checked harness cleanup, which
  # cannot count as product success. Trusted probes run only inside the worker.
  # No new image, real credentials, runtime support claim or isolation substitute.
  # Commit complete steps red first while @wip remains. Local runs temporarily
  # remove @wip; the coordinator obtains engine red via red_scenarios. Every first
  # Then below checks behavior, not fixture setup. The coordinator's standing
  # q-6 decision accepts already-passing earlier-slice behavior as regression
  # coverage: verify its positive assertion and name that slice above its tag.
  # Stop only for unfixable setup or a case unable to reject a wrong build.
  # Missing steps/setup failures/unknown-command diagnostics alone are never proof.

  # Public help precedes inspection and never opens state or an engine.
  @slice-11 @ID-RECOVERY-24 @linux
  Scenario: Recovery help describes project scope cleanup results and controller uncertainty
    Given a recovery fixture with no engine access and checkout helper sentinels
    When product status help and stop help are requested
    Then both help requests return zero and describe their exact arguments JSON project scope and exit meanings
    And help explains that stop confirms cleanup rather than workload success and controller absence does not authorize restart
    And help performs no state access engine connection approval or checkout helper execution

  # Inspection and representation. No state is a useful successful observation.
  @slice-11 @ID-RECOVERY-01 @linux
  Scenario: Status of a project with no sessions is read-only and empty
    Given a recovery fixture with a safe checkout and no host state directory
    When recovery status is invoked in plain and JSON modes through each local backend
    Then every status succeeds with an empty owned-session list and no problems
    And no recovery invocation creates state, connects to an engine or executes a checkout helper

  # All records and explicit workload observations are independently seeded.
  # The completed row has a durable absent intent and independently absent ID.
  @slice-11 @ID-RECOVERY-02 @linux
  Scenario Outline: Status separates lifecycle resource and workload knowledge
    Given a recovery fixture with recorded phase "<phase>" resource "<resource>" and observed workload exit "<exit>"
    When recovery status is invoked with --json, inherited JSON and inherited JSON overridden by --no-json
    Then every status reports state "<state>" resource "<resource>" cleanup "<cleanup>" and workload exit "<exit>"
    And JSON status has the specified schema and original project and fingerprint while plain status reports the same facts
    And recovery inspection leaves every record and resource unchanged

    Examples:
      | phase     | resource | exit    | state     | cleanup  |
      | preparing | created  | unknown | preparing | pending  |
      | ready     | created  | unknown | ready     | pending  |
      | running   | running  | unknown | running   | pending  |
      | failed    | exited   | 7       | failed    | pending  |
      | failed    | exited   | unknown | failed    | pending  |
      | stopped   | absent   | 0       | stopped   | complete |
      | stopped   | absent   | 7       | stopped   | complete |
      | stopped   | absent   | unknown | stopped   | complete |

  # Controller loss can precede publication of the running phase even though
  # the engine started the worker. Fresh ownership and running observations
  # advance the reported launch phase without rewriting the protected record.
  @slice-11 @ID-RECOVERY-27 @linux
  Scenario Outline: Status finds a running worker after loss before its phase was recorded
    Given a recovery fixture with recorded phase "<phase>" resource "running" and observed workload exit "unknown"
    When recovery status is invoked with --json, inherited JSON and inherited JSON overridden by --no-json
    Then every status reports state "running" resource "running" cleanup "pending" and workload exit "unknown"
    And JSON status has the specified schema and original project and fingerprint while plain status reports the same facts
    And recovery inspection leaves every record and resource unchanged

    Examples:
      | phase     |
      | preparing |
      | ready     |

  # A harness process holds the lease; releasing it changes only observation.
  # A deliberately unrelated live PID cannot turn an absent lease into present.
  @slice-11 @ID-RECOVERY-03 @linux
  Scenario: Status identifies controller absence without treating a PID as ownership
    Given a recovery fixture with a running worker, a held controller lease and an unrelated live process
    When status is called before and after the fixture lease holder exits
    Then status changes controller from present to absent and stop candidate from false to true with the exact retry argv
    And the worker remains reported running with unknown workload exit
    And status neither signals the unrelated process nor changes resources or protected records

  @slice-11 @ID-RECOVERY-04 @linux
  Scenario: Status retains useful entries while reporting incomplete inspection
    Given a recovery fixture with safe sessions and separate invalid-state, unsafe-state and unavailable-engine entries
    When recovery status is invoked in JSON mode through each local backend
    Then status lists the independently safe sessions in ID order and reports recovery.invalid-state, recovery.unsafe-state and recovery.temporary with exit 75 and ok false
    And the unavailable session has unknown resource and cleanup without a fabricated exit or stopped claim
    And malformed entries confer no ownership and all recovery state remains unchanged

  # Public registration must be available after abrupt loss, not only at run exit.
  @slice-11 @ID-RECOVERY-05 @linux
  Scenario: Run registers a unique recoverable identity before creating a worker
    Given a recovery run fixture with one approved snapshot and two independent invocations
    When both runs reach the create barrier through each local backend and status observes them after release
    Then each create follows durable public registration and intent publication with distinct random session IDs and distinct operation tokens
    And each status entry resolves exactly its own original intent snapshot and full worker ID
    And registration and lock objects have the specified protected paths modes and strict schema without workload data

  @slice-11 @ID-RECOVERY-06 @linux
  Scenario Outline: Failed public registration cannot leave an undiscoverable worker
    Given a recovery run fixture with registration fault "<fault>"
    When run attempts public registration through each local backend
    Then run refuses registration with cause "<cause>" before any create or start and without an executable retry for an unpublished identity
    And existing registration intent and snapshot bytes remain intact with no replacement ID draw

    Examples:
      | fault                   | cause     |
      | entropy unavailable     | internal  |
      | occupied public ID      | ownership |
      | short record write      | temporary |
      | record file fsync       | temporary |
      | atomic publication      | temporary |
      | session directory fsync | temporary |
      | lock object durability  | temporary |

  # Stop is a cleanup result, not a replay of the original workload's exit code.
  @slice-11 @ID-RECOVERY-07 @linux
  Scenario Outline: Stop completes owned cleanup and is safe to repeat
    Given a recovery fixture with an owned "<resource>" worker and observed workload exit "<exit>"
    When stop is invoked twice and status follows through each local backend
    Then both stops return zero with cleanup complete and workload exit "<exit>" after confirmed full-ID absence and durable completion
    And running-worker stop attempts send SIGTERM once and escalate only after the bounded grace and fresh ownership inspection
    And the repeated stop performs no engine mutation or completed-record rewrite
    And only the originally owned worker is removed while checkout edits approvals snapshots and unrelated resources remain

    Examples:
      | resource                 | exit    |
      | created                  | unknown |
      | running                  | unknown |
      | running ignoring SIGTERM | unknown |
      | exited                   | 0       |
      | exited                   | 7       |
      | already absent           | unknown |
      | durable absent           | 7       |

  # The fault is cleared only after run's result and retained worker are captured.
  # Smoke: run preserves the observed exit and prints a registered stop retry that completes durable
  # cleanup through a fresh process without a Docker daemon
  @smoke
  @slice-11 @ID-RECOVERY-08 @linux
  Scenario Outline: The exact retry printed by run completes interrupted cleanup
    Given a recovery run fixture with observed workload exit <child> and transient removal failure
    When run finishes, the removal fault is cleared and a fresh process executes its printed stop argv in the same project
    Then run returns <result> with run.cleanup-temporary and a registered session ID whose printed retry succeeds with stop exit zero
    And later status reports that session stopped with workload exit <child> and no pending retry
    And recovery preserves run's original result and all unrelated state without creating or starting another worker

    Examples:
      | child | result |
      | 0     | 75     |
      | 7     | 7      |
      | 75    | 75     |

  # Change input bytes only; original checkout identity and protected binding stay.
  @slice-11 @ID-RECOVERY-09 @linux
  Scenario Outline: Recovery does not require current requests or current approval
    Given an independently owned recovery fixture whose current "<input>" is "<change>"
    When status and stop are invoked through each local backend
    Then status reports the original fingerprint and stop completes using the original protected snapshot
    And recovery neither parses the changed request nor prompts approves executes helpers or acquires images

    Examples:
      | input    | change     |
      | policy   | missing    |
      | policy   | invalid    |
      | manifest | changed    |
      | manifest | missing    |
      | approval | missing    |
      | approval | invalid    |
      | approval | superseded |

  # Invalid strings are data in argv, never evaluated by a shell or echoed raw.
  @slice-11 @ID-RECOVERY-10 @linux
  Scenario Outline: Recovery accepts only its complete project-scoped session ID
    Given a recovery fixture with usage variant "<variant>" and outside sentinels
    When the recovery command is invoked in JSON mode with that literal argv
    Then recovery returns one schema-1 failure with recovery.usage exit 2 before state or engine access
    And no raw invalid ID or synthetic marker appears in recovery output and no sentinel changes

    Examples:
      | variant                 |
      | stop missing ID         |
      | stop extra argument     |
      | stop empty ID           |
      | stop uppercase hex ID   |
      | stop abbreviated ID     |
      | stop intent path        |
      | stop path traversal     |
      | stop shell control text |
      | status positional ID    |

  # Equals values remain invalid switch syntax. The usage refusal still honors
  # the requested output mode, including an explicit override of ITOS_JSON.
  @slice-11 @ID-RECOVERY-28 @linux
  Scenario Outline: Recovery usage refusals honor equals-form JSON preferences
    Given a recovery fixture with no engine access and checkout helper sentinels
    When recovery "<command>" is invoked with "<flags>" <position> the command and ITOS_JSON "<inherited>"
    Then recovery reports recovery.usage with exit 2 in "<mode>" mode
    And the recovery refusal performs no state access engine connection approval or checkout helper execution

    Examples:
      | command | flags                   | position | inherited | mode  |
      | status  | --json=true             | after    | 0         | JSON  |
      | stop    | --json=true             | after    | 0         | JSON  |
      | status  | --json=false            | after    | 1         | plain |
      | stop    | --json=false            | after    | 1         | plain |
      | status  | --json=true             | before   | 0         | JSON  |
      | stop    | --json=true             | before   | 0         | JSON  |
      | status  | --json=false            | before   | 1         | plain |
      | stop    | --json=false            | before   | 1         | plain |
      | status  | --json=true --no-json    | before   | 1         | plain |
      | stop    | --json=true --no-json    | before   | 1         | plain |
      | status  | --no-json --json=true    | before   | 1         | JSON  |
      | stop    | --no-json --json=true    | before   | 1         | JSON  |

  @slice-11 @ID-RECOVERY-29 @linux
  Scenario Outline: Recovery uses one JSON environment contract on every invocation path
    Given a recovery fixture with recorded phase "stopped" resource "absent" and observed workload exit "7"
    When recovery "<command>" successes and usage refusals run with inherited and explicit JSON preferences
    Then recovery inherits JSON only for the literal value 1 and explicit switches select the same format on every path
    And recovery inspection leaves every record and resource unchanged

    Examples:
      | command |
      | status  |
      | stop    |

  @slice-11 @ID-RECOVERY-11 @linux
  Scenario Outline: Foreign or ambiguous ownership is never adopted by stop
    Given a recovery fixture with ownership defect "<defect>" and an independently observed candidate worker
    When recovery stop and status are invoked through each local backend
    Then stop reports recovery.not-owned with exit 1 and no stop kill remove or ownership adoption
    And every candidate worker and original record remains unchanged despite matching labels or names

    Examples:
      | defect                             |
      | no public registration             |
      | public ID belongs to other project |
      | mutually consistent other UID      |
      | different canonical checkout       |
      | selected daemon differs            |
      | full ID observation conflicts      |
      | resource name differs              |
      | resource intent label differs      |
      | resource project label differs     |
      | resource fingerprint differs       |
      | resource image ID differs          |
      | name and full ID disagree          |

  # Missing original snapshot cannot fall back to a matching active approval.
  # Include unsafe ancestor/lock paths; checkpoint fixture substitutions separately.
  @slice-11 @ID-RECOVERY-12 @linux
  Scenario Outline: Unsafe or corrupt recovery material cannot authorize mutation
    Given a recovery fixture with protected material defect "<defect>" and an intact matching current approval
    When recovery status and stop are invoked through each local backend
    Then each recovery command reports "<rule>" with exit <exit> and no engine mutation or unsafe target access
    And original ownership evidence and outside sentinels survive without chmod chown or state repair

    Examples:
      | defect                            | rule                   | exit |
      | session ancestor symlink          | recovery.unsafe-state  | 1    |
      | record symlink                    | recovery.unsafe-state  | 1    |
      | record hard link                  | recovery.unsafe-state  | 1    |
      | record wrong filesystem owner     | recovery.unsafe-state  | 1    |
      | group-writable directory          | recovery.unsafe-state  | 1    |
      | world-readable record             | recovery.unsafe-state  | 1    |
      | controller lock symlink           | recovery.unsafe-state  | 1    |
      | operation lock symlink            | recovery.unsafe-state  | 1    |
      | unknown schema                    | recovery.invalid-state | 2    |
      | duplicate field                   | recovery.invalid-state | 2    |
      | unknown field                     | recovery.invalid-state | 2    |
      | missing field                     | recovery.invalid-state | 2    |
      | wrong workload exit type          | recovery.invalid-state | 2    |
      | trailing JSON                     | recovery.invalid-state | 2    |
      | oversized JSON                    | recovery.invalid-state | 2    |
      | overdeep JSON                     | recovery.invalid-state | 2    |
      | mismatched record ID              | recovery.invalid-state | 2    |
      | mismatched record project         | recovery.invalid-state | 2    |
      | mismatched intent reference       | recovery.invalid-state | 2    |
      | missing intent after registration | recovery.invalid-state | 2    |
      | missing original snapshot         | recovery.invalid-state | 2    |
      | corrupt original snapshot         | recovery.invalid-state | 2    |

  # Place the barrier AFTER the successful earlier inspection. A refusal based
  # on the changed authority must occur before the specific subsequent mutation.
  # Record replacement supplies a different well-formed binding at the pinned
  # filename, not an ordinary update advancing this session's progress.
  # The intent replacement row exercises slice-9's protected-intent revalidation.
  # It replaces the former Git-veto row for PRRT_kwDOVkB0ws60fqg0: writable Git
  # identity is not authority; RECOVERY-33 requires recovery despite its changes.
  @slice-11 @ID-RECOVERY-13 @linux
  Scenario Outline: Stop revalidates authority at each destructive boundary
    Given a recovery fixture with a barrier before "<mutation>" and substitution "<change>"
    When stop reaches the barrier and the fixture substitutes that authority before releasing it
    Then stop returns recovery.not-owned with exit 1 before the barred mutation
    And the replacement resource or path is untouched and incomplete recovery remains discoverable

    Examples:
      | mutation | change                       |
      | SIGTERM  | socket inode replacement     |
      | SIGTERM  | daemon identity replacement  |
      | SIGKILL  | resource identity change     |
      | remove   | resource identity change     |
      | remove   | protected record replacement |
      | remove   | protected intent replacement |

  # The run barrier is outside the operation lock, after durable publication but
  # before any create request. Keep run paused until stop acquires that lock and
  # returns; allowing create to finish first would test a different ordering.
  # Coordinator q-28 (2026-11-07): durable pre-create evidence permits terminal
  # cancellation. Engine absence never proves this; RECOVERY-14 retains the
  # uncertain create-issued case even when its exact name returns 404.
  @slice-11 @slice-16 @ID-RECOVERY-25 @linux
  Scenario: Stop durably cancels a proven pre-create session and prevents a late launch
    Given a recovery run fixture with a barrier after durable registration and intent publication before any create request
    And the recovery engine fixture is configured with a missing intent name and no concrete resource ID
    When run reaches the barrier, an independent JSON stop finishes before run is released and fresh JSON status follows run's exit
    Then stop and the later status report exit zero state stopped resource absent cleanup complete workload exit null and no retry
    And stop durably records cancellation with an empty concrete ID and stopped progress before releasing the session operation lock
    And resumed run returns a nonzero exit with unknown workload exit without overwriting cancellation
    And no create start stop kill or remove request or engine absence lookup occurs after the pre-create barrier
    And the cancelled registration and original snapshot remain discoverable with complete cleanup

  # A create-issued intent cannot be cancelled from a missing-name observation.
  @slice-11 @ID-RECOVERY-14 @linux
  Scenario: A delayed uncertain create stays discoverable until its concrete identity can be recovered
    Given a recovery fixture with a registered intent-only operation and a delayed create invisible by name
    When status and stop run before visibility and a fresh stop retries after the fixture exposes the matching worker
    Then the first status and stop report recovery.temporary with unknown resource and no absent or stopped claim
    And the later stop reconciles matching name and full ID and durably records ownership before removal and confirmed completion
    And no recovery attempt creates starts duplicates or adopts an unmatched worker

  # The first stop really removes the old ID. Its response/completion can be lost;
  # a new same-named foreign resource must survive the reconstructed controller.
  @slice-11 @ID-RECOVERY-15 @linux
  Scenario Outline: Interrupted completion retains evidence for safe retry
    Given a recovery fixture with fault "<fault>" at the first stop's completion boundary
    When stop is attempted, the fault is cleared, a same-named foreign worker is seeded and a fresh process retries stop
    Then the first stop reaches recorded-ID removal before reporting recovery.temporary or losing its controller at that boundary without reporting successful durable completion
    And the later stop confirms the original full ID absent and publishes durable completion while preserving the replacement
    And the session remains discoverable throughout with its original observed or unknown workload exit

    Examples:
      | fault                                           |
      | lost remove response and inspection unavailable |
      | intent absent publication fsync                 |
      | session completion file fsync                   |
      | session completion parent fsync                 |
      | controller death after removal                  |

  # Assert real cross-process exclusion and reload, not just a fake call counter.
  @slice-11 @ID-RECOVERY-16 @linux
  Scenario: Concurrent stop attempts serialize one session and reload completion
    Given a recovery fixture with a running owned worker and a first-stop removal barrier
    When two independent stop processes overlap and the first barrier is released
    Then both stops complete with one serialized termination and removal sequence followed by confirmed absence
    And the waiting stop reloads durable completion without a second signal remove or completion rewrite
    And a concurrent status returns a consistent session or recovery.temporary within its budget without writing state

  # These boundaries already have a concrete owned ID. Park run outside the
  # operation lock and let stop finish first, then test run's stale continuation.
  @slice-11 @ID-RECOVERY-17 @linux
  Scenario Outline: Run and stop cannot race cleanup into a late launch or stale update
    Given a recovery run fixture with a transition barrier at "<boundary>"
    When run pauses outside the session operation lock at that barrier and an independent stop completes before run resumes
    Then stop returns zero with confirmed full-ID absence and durable cleanup and no run transition starts or recreates the session afterward
    And run preserves any observed workload exit without overwriting completion or inventing success
    And every engine mutation uses the same session lock and freshly validated ownership

    Examples:
      | boundary                     |
      | created before start         |
      | foreground wait              |
      | observed exit before cleanup |

  # A deadline while reopening after create is not evidence that stop won.
  # The test assembly expires only that Open context; teardown has its own budget.
  @slice-11 @ID-RECOVERY-26 @linux
  Scenario: Run cleans its created worker after a session reopen deadline
    Given a recovery run fixture whose session reopen deadline expires after create
    When run attempts the launch and fresh JSON status follows its exit
    Then run removes the created worker and durably completes cleanup despite the reopen failure
    And run returns temporary failure without starting the worker or inventing a workload exit
    And status reports the registered session stopped with unknown workload exit and no pending retry
    And only the originally owned worker is removed while checkout edits approvals snapshots and unrelated resources remain

  # A long-held A operation lock must not block B through a project-wide lock.
  @slice-11 @ID-RECOVERY-18 @linux
  Scenario: Equal project basenames and concurrent sessions have independent recovery
    Given a recovery fixture with equal-basename projects A and B, two sessions in A and one in B
    When A's first stop is paused holding its session lock while A's second session is inspected and stopped and B is inspected
    Then A's second stop completes before the first lock is released and B lists only its own still-running session
    And stopping B's ID from A reports recovery.not-owned with exit 1 and does not contact B's resource
    And releasing A's first stop preserves B's worker and both projects' checkout edits approvals and snapshots

  # Include a completed tombstone whose daemon cannot now be reached: old absent
  # evidence never substitutes for this invocation's required confirmation.
  @slice-11 @ID-RECOVERY-19 @linux
  Scenario Outline: Recovery bounds unavailable observations and classifies their cause
    Given a recovery fixture with observation failure "<failure>"
    When status and stop are invoked through each local backend with measured monotonic deadlines
    Then recovery reports "<rule>" with exit <exit> within 10 seconds for status and 30 seconds for stop without resetting totals
    And no unavailable observation becomes absence a known workload exit or successful cleanup
    And safe ownership remains available for a later retry without resource mutation on an unvalidated identity

    Examples:
      | failure                       | rule                 | exit |
      | required socket missing       | recovery.environment | 3    |
      | inspection transport lost     | recovery.temporary   | 75   |
      | completed session daemon down | recovery.temporary   | 75   |
      | stalled engine call           | recovery.temporary   | 75   |
      | held operation lock           | recovery.temporary   | 75   |
      | malformed engine observation  | recovery.temporary   | 75   |
      | unclassified adapter failure  | recovery.internal    | 70   |

  # Deliberate output is a positive control, captured separately from diagnostics.
  # The approved snapshot may contain its literal environment; metadata may not.
  # Status observes pending cleanup before the fault is cleared. Stop then
  # completes cleanup, so only the earlier status carries an executable retry.
  @slice-11 @ID-RECOVERY-20 @linux
  Scenario: Recovery reports useful facts without copying sensitive input or output
    Given a recovery run fixture with distinct synthetic argv environment stream and engine-body markers and a cleanup fault
    When run streams its probe output, JSON status inspects the retained session and JSON stop is retried after clearing the fault
    Then status reports the real session ID original fingerprint cleanup pending and exact retry argv without any synthetic marker
    And stop returns zero with that session ID original fingerprint cleanup complete and retry null without any synthetic marker
    And controller diagnostics public recovery records intents and lock files contain no raw argv environment response bodies or copied stream bytes
    And the foreground stream still contains its deliberate output marker and the original approved snapshot is preserved

  # Use the production command/record adapters with stateful port fakes. The
  # controlled clock spends 25 s acquiring the operation lock, then the remaining
  # 5 s in inspection. Expired progress writes cannot change a timeout's cause.
  @slice-11 @ID-RECOVERY-30 @linux
  Scenario: Stop preserves temporary uncertainty when inspection exhausts its remaining budget
    Given a recovery command fixture for "inspection deadline after lock"
    When the recovery command fixture exercises its configured interruption
    Then stop reports recovery.temporary with exit 75 within its original total and preserves ownership for a successful retry

  # A failed lease probe supplies unknown controller presence, not lost ownership.
  # Status still reports incomplete observation; explicit stop must attempt cleanup.
  @slice-11 @ID-RECOVERY-31 @linux
  Scenario: An unknown controller does not block explicit owned cleanup
    Given a recovery command fixture for "controller probe unavailable"
    When the recovery command fixture exercises its configured interruption
    Then stop completes owned termination and removal with controller unknown while status retains the probe problem and foreign resources survive

  # Stop finishes while run's pending wait loses stdin. Completion is independent
  # of observing a workload exit; reconciliation must preserve a nullable exit.
  @slice-11 @ID-RECOVERY-32 @linux
  Scenario: Run reconciles concurrent stop completion without inventing a workload exit
    Given a recovery command fixture for "completed stop during stdin closure"
    When the recovery command fixture exercises its configured interruption
    Then run reports wrapper exit 75 and run.workload-exit-unknown while status retains stopped cleanup with unknown workload exit and no repeated mutation

  # Both waits can consume the stop total after lock contention. The controlled
  # clock preserves the real command/record adapters and stateful port contracts.
  @slice-11 @ID-RECOVERY-34 @linux
  Scenario Outline: Stop preserves temporary uncertainty after a termination wait exhausts its total
    Given a recovery command fixture for "<wait> deadline after lock"
    When the recovery command fixture exercises its configured interruption
    Then stop reports recovery.temporary with exit 75 within its original total and preserves ownership for a successful retry

    Examples:
      | wait    |
      | SIGTERM |
      | SIGKILL |

  # The independent stop takes 11 s while run's stdin reconciliation has 10 s.
  # Its unknown-exit completion must still be adopted during bounded teardown.
  @slice-11 @ID-RECOVERY-35 @linux
  Scenario: Run reconciles a concurrent stop that outlasts its initial stdin probe
    Given a recovery command fixture for "pending stop during stdin closure"
    When the recovery command fixture exercises its configured interruption
    Then run reports wrapper exit 75 and run.workload-exit-unknown while status retains stopped cleanup with unknown workload exit and no repeated mutation

  # Launch from outside the chmodded checkout with its original effective root.
  # Only the disposable fixture restores permissions after both commands return.
  @slice-11 @ID-RECOVERY-36 @linux
  Scenario Outline: Fresh recovery remains available after the worker removes checkout access
    Given a recovery fixture with recorded phase "running" resource "running" and observed workload exit "unknown"
    When the worker makes the checkout root "<access>" and fresh status and stop run outside it
    Then status finds the original running session without a controller and stop completes its owned cleanup
    And only the originally owned worker is removed while checkout edits approvals snapshots and unrelated resources remain

    Examples:
      | access       |
      | unreadable   |
      | inaccessible |

  # Fresh recovery must survive worker edits to the writable Git directory.
  # The original protected binding remains authoritative after controller loss.
  @slice-11 @ID-RECOVERY-33 @linux
  Scenario Outline: Fresh recovery survives a changed writable Git identity
    Given a recovery fixture with recorded phase "running" resource "running" and observed workload exit "unknown"
    When the worker Git directory is "<change>" and fresh status and stop run
    Then status finds the original running session without a controller and stop completes its owned cleanup
    And only the originally owned worker is removed while checkout edits approvals snapshots and unrelated resources remain

    Examples:
      | change    |
      | replaced  |
      | missing   |
      | symlinked |
      | a file    |

  # Exercise the production registered Runner and disk registry over stateful
  # ports, with substitution after intent publication or during attachment.
  # Each case includes an unchanged-identity control exercising slice-10/11.
  @slice-11 @ID-RECOVERY-37 @linux
  Scenario Outline: Registered launch rechecks the approved checkout before create and start
    Given a recovery command fixture for "<change> before <boundary>"
    When the recovery command fixture exercises its configured interruption
    Then registered run refuses the substituted checkout before the barred launch operation while retaining checkout-independent recovery

    Examples:
      | change           | boundary |
      | root replacement | create   |
      | Git replacement  | create   |
      | root replacement | start    |
      | Git replacement  | start    |

  # T-131: a worker that outlives SIGTERM and SIGKILL is not removed while it runs. The first stop
  # sends each signal once, reports recovery.temporary (exit 75) and leaves the session failed with
  # cleanup unknown and the exact retry; once the worker has exited, the retry removes it once and
  # completes cleanup without inventing a workload exit.
  @T-131 @ID-RECOVERY-38 @linux
  Scenario: Stop leaves a worker that survives both signals retryable and removes it only once it has exited
    Given a recovery fixture with a running worker that survives SIGTERM and SIGKILL
    When stop is attempted, the worker then exits and a fresh process retries stop
    Then the first stop sent SIGTERM then SIGKILL, removed nothing and returned recovery.temporary with exit 75
    And the session stays discoverable as failed with pending cleanup and the exact stop retry
    And the retry completes cleanup, removing the exited worker once and keeping its unknown workload exit

  # T-131: stop persists "stopping" before any destructive operation (slice-11, above). When that
  # write fails, a validated running worker gets no signal and no removal: the stop reports
  # recovery.temporary (exit 75) and leaves the session failed with cleanup unknown and the exact
  # retry; a fresh stop after the fault clears signals once, removes once and completes cleanup.
  @T-131 @ID-RECOVERY-39 @linux
  Scenario: A failed write of the stopping state stops nothing and a fresh stop completes cleanup
    Given a recovery fixture with a validated running worker whose first write of the stopping state fails
    When stop is attempted, the write fault is cleared and a fresh process retries stop
    Then the first stop returned recovery.temporary with exit 75 and the engine saw no signal and no removal
    And the session stays failed with cleanup unknown and the exact stop retry
    And the fresh stop signals SIGTERM once, removes the worker once and completes cleanup with the exit still unknown

  # T-131: created and exited workers need removal only (above). A worker that stop first observes
  # running and that exits on its own before stop's fresh observation ahead of any signal gets no
  # signal: stop removes it once by its verified ID, completes cleanup durably and keeps the
  # workload exit unknown.
  @T-131 @ID-RECOVERY-40 @linux
  Scenario: Stop sends no signal to a worker that exits on its own before the fresh observation
    Given a recovery fixture with a running worker that exits on its own after stop first observes it running
    When stop is attempted once
    Then the engine saw no signal and exactly one removal of the worker's verified ID
    And stop completes cleanup durably with the workload exit unknown

  # The engine's error body holds a synthetic marker: no output of status or stop
  # may carry it, while removal fails or once it succeeds.
  @slice-11 @ID-RECOVERY-41 @linux
  Scenario: Status and stop never print an engine's error body
    Given a recovery fixture with an owned "exited" worker and observed workload exit "0"
    And the engine refuses its removal with an error body holding a synthetic marker
    When JSON status and JSON stop run while removal fails and a second stop follows once it succeeds
    Then the failed stop exits 75 and no output holds the marker
    And the retried stop reports the session stopped with cleanup complete
