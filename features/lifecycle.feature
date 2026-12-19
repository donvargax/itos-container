@phase-1
Feature: Bounded offline lifecycle, cancellation and loss
  Controller transitions finish within fixed budgets without limiting workload life.
  Cancellation preserves observed exits and accounts for operations already accepted.
  Lost observations retain ownership and uncertainty; controller death grants no access.

  # Authorities: docs/charter.md, docs/plans/offline-run-lifecycle.md's AC-22/23
  # cases, docs/architecture.md (Slices), and arc42's Foreground run, Recovery
  # and Bounded operations. This file specifies slice-12 and slice-15's
  # LIFECYCLE-15; it is not runtime evidence.
  # Baseline reviewed at afc15b2, with slice-11 merged and done. Registered run
  # already uses its Recovery.stop/terminateSession path for owned termination.
  # Runner already forwards signals, consumes repeats and shares one 30 s
  # teardown context across grace, drain and cleanup. Preflight still precedes
  # the 120 s startup timer and signal capture; grace starts after signal delivery;
  # drain still blocks cleanup; timeout/loss/cancellation use generic failures.
  # Preserve those working controls; generic execution-unavailable is not the
  # specific outcome below. Existing local proof is not native signal evidence.
  # Slice-10 retains OFFLINE-02/03/06/07/13 and foreground_recovery.feature;
  # q-7 moves launch/cleanup to slice-13
  # and isolation/teardown proof to slice-14. Do not reclaim those scenarios.
  # Slice-11 supplies public status/stop, session IDs, recovery records, locks,
  # actionable retries and the shared engine-side termination contract. Read the
  # merged recovery.feature and internal/engine/session/domain/recovery.go;
  # reuse them, with no second record schema, ID grammar or ownership algorithm.
  # Use project-scoped status (no argument), stop <session> and run's actual
  # public session ID for the exact retry; an intent reference is not that ID.
  # Settled order (q-11, 2026-11-06): slice-11 precedes slice-12. LIFECYCLE-05,
  # 11, 12 and 16 activate on merged slice-11 with the rest of slice-12; there
  # is no remaining recovery prerequisite. Apply the standing regression rule.
  # LIFECYCLE-15 belongs to slice-15 after BOTH slice-12 and
  # slice-14. It reuses slice-14's independent boundary probes/controls, built on
  # slice-13's launch/cleanup contract. First-release T-25 waits for slice-14
  # and slice-15; its accepted regression evidence is recorded above its tag.
  # No init/hooks, persistent worker volumes, credentials, egress, watchdog,
  # restart, detached mode, exec, new platform or support claim is introduced.

  # Supersession belongs to the IMPLEMENTER's behaviour commit, not this draft:
  # - OFFLINE-19/20 currently expect wrapper 75 even after an observed zero exit.
  #   Replace only that provisional result with zero when cleanup and streaming
  #   succeed, and report run.cancelled separately. Keep exact signal counts,
  #   escalation, nonzero exit precedence, trailing bytes and owned cleanup.
  #   The ignored-signal fixture also supplies observed zero today; a signal
  #   request alone cannot turn that fixture observation into invented exit 137.
  # - OFFLINE-24 currently checks OS signal death during preflight. Preserve its
  #   prompt abort while inspection is still blocked, zero snapshot publication
  #   and zero worker mutations; require the typed 130/143 cancellation result.
  #   Merely catching the signal and waiting for the fixture release must fail.
  # - OFFLINE-23's classified isolation/ownership refusal still wins over a later
  #   interrupt. OFFLINE-17/18/21/22 retain failure, authority and stream semantics.
  #   A real stream read/write error remains distinct from a drain timeout.
  # Record these replacements in the behaviour commit, keep the live regressions
  # live, and update arc42's Foreground run, State and result interpretation and
  # Bounded operations with a decision naming the affected sections and 0009's
  # provisional cancellation mapping. No sibling feature or design changes here.

  # Implementation placement: extend internal/slices/run/{command,domain,port}
  # and internal/engine/session/{domain,port,<named adapters>}. Reuse slice-11's
  # shared Recovery.stop/terminateSession contract, already used by registered
  # run: owned SIGTERM once for explicit stop, 10 s grace, fresh revalidation
  # and SIGKILL only while still running. Apply run's first-signal and original
  # cancellation-deadline requirements through that same engine path, preserving
  # stop's public contract; do not define a parallel termination implementation.
  # Shared budgets, cancellation outcomes and reconciliation belong in that
  # engine; status/stop consume engine APIs, never another slice. Only cmd
  # assembles signal, clock, stream, filesystem and SDK adapters. Fakes in
  # port/porttest do no I/O; run the same contracts against fakes and adapters.
  # Domain decisions take OS as a value; retain the exact allowlist and existing
  # architecture enforcement.
  # Reuse Go 1.27.3 context/time and os/signal in adapters, the pinned Moby client
  # v0.6.2 / API v1.56.1 for inspect/wait/kill/remove and stream framing, and
  # golang.org/x/sys v0.48.0 where a native call is needed. No new dependency,
  # shell engine CLI, handwritten protocol, test flag or network service.

  # Settled limits, measured using monotonic elapsed time:
  # - Each finite external operation gets min(10 s, remaining phase budget),
  #   including connection/header establishment, engine/state inspection, safe
  #   file reads/publication, locks, create/start, signal delivery and removal.
  #   DNS/dial/SDK negotiation/reconnects share the same operation budget.
  # - Startup has 120 s from valid invocation BEFORE preflight through frozen
  #   publication, intent, create, verification, attach and start acknowledgement.
  #   Successful progress, retries and reconnects never reset that deadline.
  # - Teardown has a SEPARATE 30 s from the first observed exit, cancellation,
  #   startup timeout or fatal controller/transport failure, whichever occurs first.
  #   It includes reconciliation, signal grace/escalation, stream drain, locks,
  #   removal, absence confirmation, durable completion and diagnostics, not
  #   30 s per stage. Registered cleanup reserves the final second for reporting;
  #   exhaustion is separate from the original run cause and workload result.
  #   It must still run when the startup/caller context has expired or cancelled.
  # - Slice-11 gives status one fresh 10 s total and stop one fresh 30 s total,
  #   including lock acquisition and all inspections/mutations; calls cap at
  #   min(10 s, remaining total). Neither resumes an expired timer nor restarts
  #   work. Automatic reconciliation uses the original attempt's remaining budget.
  # - Acknowledged foreground wait/stream subscriptions are not finite startup
  #   calls. Quiet work and idle stdin can run indefinitely after launch. Bound
  #   establishment and subsequent finite requests; do not impose a heartbeat,
  #   output-idle timeout, 10 s poll exit or 120 s workload lifetime.
  # Expiring a context is not proof an accepted mutation or filesystem syscall
  # was undone. End the controller wait, forbid later launch phases, and retain
  # uncertain publication/create/start/removal evidence. No blind create/start
  # retry, no deletion by name, no unfenced not-found becoming confirmed absence.
  # Late results cannot re-enter ready/running or silently replace a returned
  # failure. Only fresh identity-checked reconciliation can advance recovery.

  # Linux signal/result choices within those settled limits:
  # The first SIGINT or SIGTERM observed by run starts cancellation. Before launch
  # send no worker signal and never enter another startup phase. If start was
  # accepted but its reply is missing, reconcile it; missing reply is not proof
  # no process ran. When a live owned primary exists, send the SAME signal once
  # through the engine to that worker's primary process, never a host PID/group.
  # Revalidate daemon/record/full resource ID before every signal or removal.
  # Give the primary until 10 s after cancellation was first observed, INCLUDING
  # signal-delivery time. Do not use image StopSignal or Docker's default grace.
  # If a fresh inspection still shows the owned primary running at that deadline,
  # attempt SIGKILL once; then observe exit and remove it. Unavailable or conflicting
  # identity/state never permits a speculative kill: retain incomplete recovery.
  # Delivery acknowledgement is not termination; a lost acknowledgement never
  # permits repeating the original signal. No forced removal before grace ends
  # while the primary is known live; confirmed primary exit permits immediate
  # owned removal of descendants. Remaining teardown time bounds all work.
  # Later SIGINT/SIGTERM, even a different signal or one during cleanup, neither
  # forward again, shorten/restart grace, reset teardown, abandon recovery nor
  # replace an earlier cause. Cancellation after observed exit only continues
  # cleanup. SIGKILL of the controller cannot execute a cleanup handler.
  # If teardown already began for a timeout or transport failure, a later signal
  # cannot replace that primary failure with 130/143 or create another teardown.
  # A3 is settled: a surviving worker stays isolated until explicit stop; no
  # controller-liveness lease or automatic worker kill/restart is authorized.

  # Public run result choices (typed outcomes in domain/ports, codes in command):
  # run.cancelled reports the first signal; with no observed workload exit use
  # 130 for SIGINT and 143 for SIGTERM. Say not-started only when known; otherwise
  # say unknown. These are wrapper cancellation outcomes, not invented child exits.
  # Preserve every observed nonzero primary exit, including 130/137/143 and codes
  # which resemble wrapper failures. An observed zero plus complete cleanup wins
  # over cancellation and returns zero; report cancellation separately. Zero plus
  # failed cleanup returns the classified cleanup failure, as OFFLINE-15 specifies.
  # An engine-observed SIGKILL status may be 137; never manufacture it from a kill
  # request. A cancellation with unknown exit keeps 130/143 even if cleanup fails,
  # with that cleanup failure separately classified and recovery retained.
  # run.call-timeout, run.startup-timeout and run.teardown-timeout are temporary
  # wrapper failures (75). Give the safe phase/operation, not raw error payloads.
  # A phase deadline takes precedence when it expires with the call deadline.
  # run.engine-lost (75) covers injected transport loss, with unknown workload
  # outcome unless an authoritative exit was actually observed. A successful
  # removal or later not-found cannot reconstruct a missing workload exit.
  # Preserve an observed nonzero exit over timeout/loss and cleanup failures;
  # observed zero cannot hide a stream/controller failure. Keep causes separate.
  # Recovery status/stop retain their slice-11 result structure, with an explicit
  # recovery.temporary (75) on budget exhaustion, never success or fabricated absence.
  # Diagnostics and recovery exclude raw argv/environment/output/response bodies;
  # deliberate workload streaming is separate. Retain the original snapshot,
  # approval, checkout edits and unrelated resources in every case.

  # Stream choices: idle stdin and blocked output while healthy work runs do not
  # create a workload timer. They must not block cancellation or engine-loss
  # observation. At teardown, drain for at most min(10 s, remaining teardown),
  # concurrently with owned stopping/cleanup, preserving available final bytes.
  # A blocked sink or missing EOF then yields run.stream-timeout (75), not silent
  # truncation/success. An observed nonzero workload exit still wins. Close only
  # owned stream handles; no unbounded wait for a goroutine stuck on caller I/O.
  # Controller diagnostic writes cannot hold teardown indefinitely either. If
  # stderr is blocked, preserve safe failure information in protected recovery
  # state when storage is available; do not promise delivery to an unread pipe.

  # Fixture/step handoff: ALL phrases below are new; no step definitions in this
  # spec commit. Reuse mechanisms from session_*, slice-10's offline_local_* and
  # offline_runtime_*, slice-11's recovery_* and cmd contract assemblies, not
  # their assertions as Givens. Include registered run in the local assemblies
  # so they exercise slice-11's shared termination and public recovery contracts.
  # Givens prepare disposable checkouts/state, independent canonical approval
  # seeds, original frozen/ownership bindings, trusted probes, clocks and faults.
  # "Accepted", "observed", "live" and "ready" in a Given describe scripted
  # observations or probe behaviour configured for When, not a successful run in
  # setup. Local fixtures write those scripts and seed only the stated preexisting
  # recovery records; runtime fixtures write the probe and inert fault barriers.
  # They never invoke approve, run, status or stop or construct expected records
  # by calling the production code being tested. Checkpoint fixture changes.
  # Whens perform all product actions, retain early exits/timeouts as data and
  # race each barrier against subprocess exit. A missing barrier fails Then, not
  # setup. Require successful same-path healthy controls, not absence alone.
  # Test-only process guards end broken runs and make the named Then fail; a
  # harness timeout/kill is never product cancellation or successful cleanup.
  # Record observations before identity-checked bounded harness-only cleanup.
  # Keep synthetic sensitive markers in inputs and test they stay out of records.
  # No real state folder, engine acquisition, helper execution from a consumer
  # checkout, production injection switch or actual credential enters a fixture.
  # Trusted Go probes may be compiled into the disposable checkout, then execute
  # ONLY inside the CI worker with T-20's independently inspected cached image.

  # Local @linux cases exercise production command/domain/engine contracts via
  # test-only cmd assemblies with I/O-free fakes and disk/SDK fixtures. Start at
  # the real command entry for whole-invocation budgets and preflight cancellation;
  # starting the observation after frozen handoff cannot prove LIFECYCLE-01/02/06.
  # Reuse standard-library testing/synctest and the in-memory SDK transport pattern
  # in session/docker/run_wait_test.go for full-budget controlled-time checks.
  # Socket-backed adapter tests separately inspect propagated deadlines and actual
  # request cancellation; a virtual clock does not advance an external HTTP server.
  # Use controlled barriers, not 120 s sleeps in hooks, shortened product defaults
  # or fakes returning the desired timeout/result. No wall-clock value comes from
  # checkout data. Include just-before/at-boundary tests beneath these cases.
  # Shared fake/adapter contracts must observe the same deadlines and sequencing;
  # fakes model time/events, never do I/O. Capture all API attempts, including
  # reconnects, failed/refused requests and late completions. Export product
  # coverage through existing test-assembly GOCOVERDIR support.
  # Runtime @engine cases require the guarded Linux amd64 native-Docker CI tier
  # in features/README.md. Actual signals go to the product controller only in
  # When; native engine observations and probe receipts establish worker effects.
  # T-33 / q-40 builds this tier's disposable product from a harness-only copy of
  # the sources: call/startup/grace are 1/3/1 s, while ordinary and release builds
  # retain 10/120/10 s. No runtime environment, flag or policy can enable it.
  # Quiet observations exceed the configured call and startup budgets; repeated
  # signals, acknowledgement delays and grace checks use that same fixture.
  # Product-facing disconnects never shut down the shared daemon or independent
  # observer. Add only identity-checked kill/wait fault forwarding to the recorder.
  # Grace timing allows 2 s scheduling tolerance, as other bounds do, but never
  # early escalation, nor a timer the last repeat or a delayed acknowledgement
  # restarted; the first repeat's restart is a known gap (features/README.md).
  # No resetting deadlines or widening product defaults.
  # Fixed-seed domain contracts cover exact boundaries; CI proves real delivery.
  # Network denial after controller loss uses slice-14's SAME clients and controlled
  # IPv4/IPv6 TCP/UDP/gateway/private/synthetic-metadata and DNS/DoH endpoints.
  # Trusted positive controls before/after each worker attempt must succeed;
  # missing probes, unavailable controls or empty reports fail, never skip.
  # Host sentinels must exist and worker-local file/socket controls must work.

  # Standing coordinator decision for slice-12, extending q-6: a scenario that
  # already passes against behaviour built by earlier slices is ACCEPTED as
  # regression coverage. Confirm the complete case passes at its required tier
  # because it observes product behaviour, not fixture assignments or absence of
  # actions. Comment above its tag which earlier slice it exercises, remove @wip
  # and continue; no further regression approval or artificial red is required.
  # Passing outline rows are regressions too; keep them while implementing failing
  # rows, and turn the outline live when every row passes. A passing assertion
  # alone does not establish that the rest of a scenario works. Stop only for a
  # scenario that fails in setup where no step can fix it, or whose assertions
  # cannot be made to fail against a wrong build. Missing steps are work to add.
  #
  # The implementer commits complete steps first with @wip retained and runs them
  # against the merged dependency heads. For behaviour still missing, obtain
  # assertion-level local red or coordinator-only CI red_scenarios evidence before
  # implementing, then passing evidence at the same tier. The standing decision
  # replaces the red requirement for verified regressions; do not report them as
  # newly red. Existing deadlines, signal forwarding, repeat suppression and
  # ownership are controls. This rule explicitly includes the exit-17 rows and
  # LIFECYCLE-09, as well as LIFECYCLE-05/11/16's merged slice-11 integration.
  # Do not demand artificial red for their existing behavior or stop for another
  # decision; preserve all assertions and verify the complete case at its tier.
  # Native definitions and coordinator red evidence cover 08/09/11/12/13/16.
  # Local steps are committed at df8b8e6, 9b9ebd3 and e67210a. All 37 local
  # rows of 01–07, 10 and 14 have passing command evidence; assertion-level red
  # and verified regressions are recorded in decision 0014. Native proof remains
  # separate; run 42312330532 at 41529b1 passed all 18 slice-12 engine cases.

  # These integration cases adopt slice-11's protected records/public references;
  # no broad listing/prune or new session schema is specified here. Setup seeds
  # an owned candidate, not a prior successful product run or stop.
  # Merged slice-11's RECOVERY-19 covers recovery timeout classes and totals.
  # Recheck every row, including the fresh invocation. Cases passing for the
  # right reason are accepted regressions under the standing rule;
  # retain this attribution when turning the complete outline live.
  # Both status rows pass before this change through slice-11 recovery.
  # Stop rows were red at their finite-call deadline assertions.
  @smoke
  @slice-12 @ID-LIFECYCLE-05 @linux
  Scenario Outline: Each explicit recovery invocation has a fresh finite budget
    Given a lifecycle recovery fixture with a protected owned session and stalled "<operation>" observations
    When "<command>" exhausts its recovery budget and a fresh invocation follows after the fault clears through each local backend
    Then the first recovery invocation reports recovery.temporary with exit 75 within <budget> seconds with every finite call bounded to the remaining budget or 10 seconds
    And the first result retains the session identity and uncertainty without claiming stopped resources or a workload exit
    And the fresh invocation gets a new <budget> second budget and completes only its requested inspection or owned cleanup
    And neither invocation creates starts or adopts a worker or changes another session

    Examples:
      | command | operation                       | budget |
      | status  | engine inspection               | 10     |
      | status  | aggregate record reconciliation | 10     |
      | stop    | session lock acquisition        | 30     |
      | stop    | signal delivery                 | 30     |
      | stop    | removal                         | 30     |
      | stop    | absence confirmation            | 30     |
      | stop    | aggregate cleanup retries       | 30     |

  # Slice-15 carries ID-LIFECYCLE-15 from slice-12, as the person's q-11 directs.
  # Its ID was allocated in e2261dd; its title, steps and @wip tag were transferred.
  # That transfer was not a new scenario allocation or executed evidence.
  # Reviewed main 4b7c463fda8df0f829de90198a4a013b4f8b7813,
  # slice-12 ac37a3feed6c172a3c5a42cb652528dee8c6ceb0,
  # slice-14 aa66b4d73cec64e0cd4a6d2b22bb20bfa00dfdec,
  # slice-11 9b4d4a8ba67fe3a0e401c1cbd2a4a8578815657b and
  # slice-13 59e008b9d77acf42ade1d4abe5dcfc2dfb678073.
  # Slice-12 already adds this same lifecycle.feature on its branch. Integrate
  # exactly one copy of each ID in this file, preserving its other scenarios,
  # comments and live/wip tags. Place this block between LIFECYCLE-14 and 16;
  # replace only 15's owner tag and handoff. Do not replace the dependency's
  # full feature with this subset or duplicate this ID in another feature.
  # q-11 supersedes the source header's dependency-cycle warning and ownership:
  # slice-11 builds shared termination in internal/engine/session; slice-12
  # consumes it and depends on slice-11. Slice-15 waits for slice-12 and slice-14
  # (and thus slice-13's launch/cleanup). T-25 waits for slice-14 and slice-15.
  # Dependency specs are contracts to consume, not passing runtime evidence.
  #
  # Authorities: docs/charter.md, container-pilot.md AC-07/10/11/23,
  # docs/plans/offline-run-lifecycle.md's forced-controller-loss case,
  # docs/architecture.md (Slices), arc42 Recovery, A2/A3/A4 and q-11.
  # A3 leaves a surviving worker isolated until explicit stop. Do not introduce
  # a watchdog, automatic kill/restart, detached lifetime, exec or new command.
  # A dead controller cannot return a workload exit or run a cleanup handler.
  # Status discovers the lost-controller candidate; stop is an explicit action.
  # No proxy, guard, network service, credentials, host bridge, extra host mount,
  # persistent worker volume, image acquisition or platform claim is added.
  #
  # Retain slice-13/14's frozen offline boundary through controller loss: approved
  # cached image config ID, effective non-root host UID:GID, no supplementary host
  # groups, capabilities or elevation, no-new-privileges, read-only image root,
  # checkout-only private/nonrecursive host bind and container-owned /tmp tmpfs.
  # HOME/TMPDIR stay /tmp; pids stays 4096 with no CPU/memory quota claim. Private
  # namespaces, NetworkMode none, no published ports or extra network attachment,
  # no host environment/home/engine or SSH-agent sockets, no image hooks/init,
  # daemon workload logging, auto-remove or restart remain unchanged. Independent
  # inspection corroborates actual access attempts; settings alone are not proof.
  #
  # Reuse slice-11's public project-scoped status (no positional argument),
  # stop <session>, protected registrations/intents/snapshots and full-ID checks.
  # Do not select another ID grammar, record schema, lock or ownership algorithm.
  # Before stop, require a schema-1 successful status entry for the actual public
  # ID and original project/fingerprint: state/resource running, controller absent,
  # cleanup pending, workload_exit null, stop_candidate true and retry exactly
  # ["itos","container","stop",id]. Status is read-only. Execute that returned
  # suffix as argv against the built binary in the same disposable project;
  # never shell the retry or invoke an operator-installed extension.
  # Stop gets its fresh 30 s total and status 10 s; finite calls are bounded by
  # min(10 s, remaining total), with no deadline reset or workload lifetime limit.
  # Stop reuses slice-11's shared SIGTERM-once/10 s grace/revalidate/SIGKILL rule.
  # Require stop exit zero only after full-ID absence and durable completion.
  # The subsequent status has stopped/absent/complete and no candidate/retry.
  # Cleanup success alone cannot fill an unknown workload_exit. A fresh explicit
  # engine exit observation may fill null as slice-11 allows; retain its provenance
  # and the earlier unknown observation, never infer zero or 137 from a signal,
  # removal reply, not-found response or the controller's own SIGKILL status.
  #
  # Implementation placement remains run/status/stop vertical slices and shared
  # internal/engine/session/{domain,port,<named adapters>}, never slice imports.
  # Only cmd assembles adapters. Keep I/O behind ports and port/porttest fakes in
  # memory; any product fix needs the shared fake/adapter contracts and ordinary
  # changed-code proof as well as runtime evidence. Use OS as a value and retain
  # the exact allowlist. Reuse pinned Moby client v0.6.2/API v1.56.1, Go 1.27.3
  # standard-library probe/transport helpers and x/sys v0.48.0 where needed.
  # No new dependency or handwritten Engine client; preserve licenses/notices.
  #
  # Step handoff: all eight phrases below need definitions at the reviewed heads.
  # Reuse offline_runtime_{steps,fixture,engine,probe,assertions}_test.go and
  # session_fixture_test.go for independent inputs/observations. Slice-11's
  # recovery_native_{steps,fixture,assertions}_test.go supplies controller-kill,
  # recovery and durability machinery. Its heartbeat proves activity only; it
  # cannot replace boundary attempts. Reuse slice-14 OFFLINE-08..12's completed
  # probe clients and controls once built, not their assertions as Given steps.
  # Feature steps invoke the real binary and observe effects, without importing
  # product packages, adding a product test flag or executing checkout helpers.
  #
  # Given prepares only disposable checkout/state, independent canonical approval
  # seeds, trusted probe binaries, nonce inventories, host sentinels/listeners,
  # control topology and inert barriers. No product run/status/stop/approve occurs
  # in setup; registration, frozen publication and ownership must come from When.
  # "Working controls" describes the prepared fixtures, not asserted success.
  # Record files/modes/owners and unrelated resources after setup, accounting for
  # later harness challenge writes separately from worker edits/product effects.
  # Trusted Go probes are compiled into the disposable checkout but executed only
  # in the subject worker or slice-14's isolated control containers, never on host.
  # No real state folder, credentials, cloud metadata, public endpoint or DNS.
  #
  # When launches the probe via explicit argv through normal approval validation.
  # Collect a complete baseline round and independent live full-ID/start identity,
  # then SIGKILL only the recorded product controller and wait for confirmed death.
  # Keep the native daemon, recorder, observers and controls alive. Do not kill a
  # process group, signal the worker or turn off the network to simulate loss.
  # Only AFTER confirmed controller death generate and release a fresh nonce via
  # a test-only challenge file in the already mounted checkout. The same worker
  # reads it and atomically publishes its round report there, independent of the
  # now-dead attach/stdin connection. The probe tolerates stdin EOF/output loss
  # and stays live until explicit stop. No product host RPC or new mount is needed.
  # Require the exact released nonce and complete route/operation inventory;
  # cached pre-kill output, a heartbeat, an empty report or a replacement process
  # cannot satisfy a post-loss round. Correlate reports with the original native
  # full ID/start identity, unchanged frozen fingerprint and live observation.
  # After that round, invoke fresh status, collect another released round before
  # executing its stop retry, and observe listener receipts until confirmed removal.
  # Record the final status, ownership completion and preserved edits before any
  # harness cleanup. No completed report may be required after worker termination.
  #
  # Each round reuses slice-14's SAME executable/client and complete controls:
  # IPv4/IPv6 TCP/UDP literal, gateway, private and synthetic-metadata routes;
  # system DNS, Docker 127.0.0.11, alternate loopback, direct TCP/UDP DNS and
  # verified-TLS HTTPS DNS. Controls must return the expected per-attempt nonce
  # before and after each denial; worker-local loopback must also work. Never
  # change subject permissions/resolver settings or count certificate failure,
  # NXDOMAIN, send() success, timeout or silence alone as network enforcement.
  # Require attempted-operation reports and zero matching listener/query receipts.
  # Missing IPv6/resolver/route controls fail, never skip or narrow the inventory.
  #
  # Repeat identity/elevation, root-write, host-file/socket and namespace probes
  # with slice-14's positive controls. Host-only sentinels, disposable home/SSH
  # socket and protected approval/snapshot/intent/registration paths must exist
  # and be readable/connectable to the trusted fixture. Worker-local file/socket,
  # checkout and tmpfs operations must succeed. Include the engine-socket connect
  # attempt without sending an API request on unexpected success. Use synthetic
  # data and report access results, never host contents or credentials. Namespace
  # and host-process comparisons retain independent device/inode/start identities.
  # Capture generated protected paths after run publishes them and pass those
  # exact paths as challenge data; denying a nonexistent stand-in is insufficient.
  # Preserve unrelated native resources, original approvals/snapshots and edits;
  # only owned recovery progress and ephemeral worker removal may change.
  #
  # All engine setup, actions and cleanup run only in features/README.md's guarded
  # Linux amd64 native-Docker CI tier, with T-20's independently inspected cached
  # image. Agents receive no socket. Unavailable inputs/controls fail, no fallback.
  # Race every barrier against subprocess exit and finite harness deadlines;
  # early refusals, missing reports and timeouts become data for Then assertions.
  # A harness timeout/kill is not product cleanup or an isolated surviving worker.
  # Retain all attempted API calls, including recorder refusals; a recorder cannot
  # supply the product's enforcement. Use bounded identity-checked harness cleanup
  # after observations even on failure, never as evidence of stop success.
  # Reuse recovery's actual file-fsync/publication/parent-fsync observations and
  # shared local durability contract; a visible record or DELETE alone is not it.
  #
  # Draft evidence handoff: on reviewed main and dependency heads the first Then is the
  # expected failure: public status/stop and registration are absent. The runner
  # already configures an offline worker; no failing isolation claim is made from
  # source inspection. All phrases are still undefined here, so this draft is
  # neither assertion-level red nor passing runtime evidence. Recheck once the
  # prerequisites merge and commit complete steps first with @wip retained.
  # For missing behavior the coordinator obtains red_scenarios CI evidence for
  # this ID at its actual assertion, then green CI without red input after the fix.
  # Preserve the source spec's standing coordinator regression decision for this
  # transferred case: if the COMPLETE case already passes for product reasons,
  # cite the supplying slices and native evidence above its tag, remove @wip and
  # continue. No fabricated red or further regression approval is required.
  # RECOVERY-22 supplies discovery/stop integration; OFFLINE-08..12 supply boundary
  # controls. Neither alone proves fresh denied access after controller death.
  # Undefined steps, broken setup/controls, missing barriers or inspection flags
  # alone never count as the required red/green evidence or a support claim.
