@phase-1
Feature: An explicitly selected terminal for an owned foreground run
  Run can attach a terminal to the literal foreground command without changing
  its approved isolation or ownership. Terminal input belongs to that command.
  Leaving or losing the client restores the host terminal when possible and
  finishes bounded owned cleanup, preserving the observed workload result.

  # Authorities: docs/charter.md's interactive milestone, the pilot's foreground
  # command contract, docs/architecture.md (Slices), T-56's terminal contract,
  # and docs/decisions/0016-cancellation-and-output-drain.md (slice-12).
  # Slice-37 implements these cases. Local red evidence rejects --tty before
  # implementation. The coordinator accepted the fourteen engine rows' launch
  # assertions at 23270b6 (dispatch 43837837169, job 133198815706): exit 2,
  # unknown flag --tty. Their later steps first execute in implementation CI;
  # inspect that green run's complete step list for skipped assertions.
  #
  # Interface decisions:
  # - Only run --tty -- <argv> requests terminal mode. Without --tty, preserve
  #   noninteractive behavior even when stdin/stdout are terminals. No automatic
  #   selection, short alias, detach escape sequence or implicit shell is added.
  #   After --, every word, including --tty, belongs to the workload unchanged.
  # - Terminal mode requires terminal stdin AND stdout; stderr may be redirected.
  #   Stdin is the sole initial-size and resize authority, even if stdout names
  #   a different terminal. Acquire stdin's T-56 lease, then manage distinct
  #   stdout's state through the shared terminal port before preflight. If both
  #   descriptors name the SAME terminal, save/acquire/restore it once; separate
  #   file descriptors do not imply separate terminals. Do not discover /dev/tty,
  #   use the parent's terminal or manufacture a terminal for a pipe.
  #   Supplied /dev/tty aliases share the underlying terminal's state even when
  #   their filesystem identities differ from the supplied /dev/pts descriptor.
  # - Invocation order is existing JSON refusal, explicit nonempty argv, terminal
  #   eligibility/acquisition, then existing approved preflight/startup. JSON
  #   retains run.json-unsupported, exit 2 and one schema-1 refusal on stdout.
  #   ITOS_JSON=1 still refuses, including with --no-json as run does today;
  #   this item does not change that inherited-request rule. JSON, argv and
  #   eligibility refusals acquire no raw lease and make no engine connection,
  #   consent or state write. Failed acquisition must roll back every terminal
  #   already changed, including stdin when acquiring distinct stdout fails.
  # - Missing terminal descriptors use run.terminal-required, exit 2, with guidance
  #   to use terminal stdin/stdout or omit --tty. Acquisition failures, including
  #   unsupported host terminal capability and zero/invalid initial dimensions,
  #   use run.terminal-unavailable, exit 3, with terminal-repair/retry guidance.
  #   Neither may silently fall back to noninteractive mode or an invented size.
  #   All preflight/startup work, including terminal acquisition, shares the
  #   existing startup deadline; terminal mode adds no separate startup budget.
  # - Terminal mode is a per-invocation attachment choice, not a permission grant
  #   or persisted transcript. Reuse the selected approval unchanged: no new
  #   policy setting, approval fingerprint input, mount, device grant, host
  #   environment passthrough or recovery schema. TERM may be set by the existing
  #   approved manifest; do not inherit TERM, COLUMNS or LINES from the controller.
  #
  # Transport decisions:
  # Save/restore each host terminal's own exact state, including nondefault flags.
  # While attached, stdin's canonical input, echo and signal generation are off.
  # Before forwarding any attachment bytes, disable stdout's output processing
  # (OPOST, including ONLCR's LF-to-CRLF conversion), even on a distinct terminal.
  # The fixture must not pre-disable it on behalf of the controller. Stdout's
  # dimensions, including zero, neither refuse acquisition nor resize the worker;
  # only stdin's dimensions are measured and validated for the session.
  # Forward bytes without line buffering, filtering, echoing or interpreting
  # Ctrl-C (03), Ctrl-D (04) or an escape sequence as a controller command.
  # The daemon applies escape-sequence handling to every TTY attach and cannot
  # disable it: with no detachKeys request it swallows Docker's default ctrl-p,
  # ctrl-q as a detach and drops the attach while the worker keeps running. Run
  # therefore pins one long per-run escape value on the attach request; that
  # exact byte sequence alone detaches, the recorded limitation, and every other
  # input, bytes 10 11 included, reaches the workload unchanged. The local
  # recorder models the daemon's escape handling with moby/term (test-only pin
  # v0.5.2), the library the daemon itself runs, so RUNTTY-20 proves the pinned
  # value locally and RUNTTY-21 against the real engine.
  # The worker's own terminal line discipline may turn a byte into its own signal
  # or EOF; this is distinct from a host signal or local terminal hangup.
  # Worker stdout/stderr share its PTY and reach controller stdout as ONE raw
  # stream, without Docker multiplex headers/demultiplexing. Controller diagnostics
  # remain on stderr. Noninteractive streams keep their existing separation.
  # Initial columns/rows come from stdin before creation and must be visible at
  # the workload's first instruction. Changed sizes reach only this owned worker;
  # resize bursts may coalesce, but the last valid size must reach it. Never swap
  # columns/rows or use COLUMNS/LINES, 80x24 or a terminal from another invocation.
  # Both terminals' state ownership and resize/input observers outlive startup;
  # an expired startup context must not end a healthy, quiet running command.
  #
  # Lifecycle decisions:
  # Restore every acquired terminal on every return, including partial acquisition,
  # preflight/start/stream failure and external cancellation. Never apply stdin's
  # saved settings to distinct stdout, or skip one restoration because the other
  # failed. Finish all terminal-state ownership and its owned observation;
  # close only adapter-owned handles, not caller-owned files. A restoration
  # failure is separately reported as run.terminal-restore (75), never hidden
  # by the original failure or called a successful restoration. When a terminal
  # has vanished, restoration may succeed or fail: require the attempt and an
  # honest result, not a platform-specific errno. A usable terminal must regain
  # its exact saved state. No terminal payload is logged to protected records.
  # On exit or host cancellation, retain raw output until the final bounded drain
  # ends, including buffered output and shutdown diagnostics. Restore as soon as
  # drain finishes or its original bound expires, independently of owned cleanup.
  # Report restoration failures within the original teardown deadline and the
  # existing finite diagnostic-call bound, even when stderr is an unread pipe.
  #
  # Passive local hangup of either terminal, including while input/output are idle
  # or input is unread, is run.terminal-disconnected (75). Restore the other
  # terminal if still usable. A controlling-terminal SIGHUP must not terminate
  # the controller before it can handle that disconnect. That protection lasts
  # the whole --tty run through diagnostic delivery: the terminal lease ends its
  # hangup subscription with the disconnect report, so the command's own signal
  # capture consumes any later hangup signal instead of dying to it while owned
  # teardown is still running. RUNTTY-22 delivers that late signal explicitly.
  # A failed live terminal observation is run.terminal-unavailable (75), and a
  # failed engine resize is run.terminal-resize (75). These are controller
  # failures, not synthetic child exits or host SIGINT/SIGTERM cancellations.
  # A finite resize timeout retains run.call-timeout and its operation name.
  # Begin teardown on the first such failure; finish terminal observation and
  # attempt restoration promptly, without waiting for an input byte or blocked
  # output. Unread resize notifications must not hold teardown open. An engine
  # EOF/resize failure racing an authoritative exit is reconciled before claiming
  # failure; an already observed normal exit and deliberate lease close are not
  # new terminal disconnects. No resize is issued after teardown has begun.
  #
  # Use slice-12's shared termination path, not a second cleanup algorithm.
  # During launch, loss of the terminal cancels pending engine requests. If
  # start was dispatched but not acknowledged with a usable terminal, the
  # daemon may already have started the worker. Reconcile the recorded ID
  # immediately and remove the freshly verified owned worker without grace.
  # Once start is acknowledged, the ordinary foreground grace applies.
  # Attach before start to retain the first output. Hold terminal output
  # until launch has settled, so this grace also applies to a client that
  # disconnects as soon as it sees the worker's ready frame.
  # On terminal loss/failure send SIGTERM once to the freshly revalidated owned
  # live primary, allow the original 10 s grace INCLUDING delivery time, then
  # SIGKILL once only if fresh ownership and running state still permit it.
  # Keep the original 30 s total teardown and 10 s finite-call/final-drain bounds.
  # Drain and owned stopping/removal proceed concurrently; blocked terminal
  # output cannot prevent signal delivery, restoration or cleanup. Host-delivered
  # SIGINT/SIGTERM retain their existing first-signal forwarding, repeat handling,
  # run.cancelled diagnostic and unknown-exit wrapper 130/143 rules. A later
  # resize, signal, hangup or cleanup error cannot replace the first cause,
  # restart a deadline or trigger a duplicate signal/removal.
  #
  # Every observed nonzero workload exit wins, even over terminal/cleanup errors.
  # Observed zero with successful streams/cleanup/restoration returns zero after
  # ordinary exit or host cancellation. A genuine terminal/controller failure
  # still returns 75 with observed zero or unknown exit; a SIGTERM request or
  # successful removal is never proof of child exit 143, 137 or zero. Preserve
  # the separate typed failures and usable recovery identity when cleanup fails.
  # Unverifiable ownership or engine loss cannot authorize speculative cleanup;
  # retain the same protected records and allow later status/stop under the
  # existing rules. Controller SIGKILL/engine unavailability retains slice-12's
  # isolation-and-explicit-recovery limit; no watchdog or new guarantee is added.
  #
  # Implementation handoff:
  # Extend internal/slices/run and internal/engine/session under the Slices rules;
  # reuse and extend internal/engine/terminal's T-56 contract for stdout state
  # ownership, rollback and hangup without making stdout a dimensions source.
  # The current Provider couples raw mode to size validation/observation: do not
  # bind it unchanged to stdout or bind two providers to one underlying terminal.
  # Extend the shared fake/native contract for both descriptor layouts and failed
  # acquisition/restoration; reuse the pinned raw-state primitives. Domain
  # decisions and terminal/session values stay behind ports; only cmd binds adapters.
  # Extend shared session fake/adapter contracts for TTY create/verification,
  # raw attachment, bounded resize and terminal completion. Keep porttest fakes
  # I/O-free; native terminal/session adapters own file, signal and SDK work.
  # Reuse existing pins: term v0.46.0, sys v0.48.0, Moby client v0.6.2/API
  # v1.56.1, and test-only creack/pty v1.1.24. The pinned SDK has ConsoleSize
  # (height,width) and ContainerResize; no dependency or termios/client rewrite.
  # Preserve all worker boundary checks, including TTY verification before start.
  # Record the terminal integration and merged-TTY-stream exception in arc42's
  # building-block/foreground views in implementation, with a decision naming
  # the affected sections; no architecture-policy exception is needed.
  #
  # Fixture/step handoff (ALL step phrases below are NEW):
  # A local terminal-run fixture writes an isolated approval checkout, manifest,
  # independent matching approval seed, outside sentinels and a before snapshot.
  # It installs the Unix HTTP Engine API recorder and disposable PTY pairs with
  # initial size 113 columns by 37 rows and saved nondefault terminal settings.
  # Where both descriptors are terminals, bind them to the same PTY slave by
  # default; keep an open harness handle for the final exact-state comparison.
  # "Distinct" explicitly allocates two PTY pairs, binds stdin to one slave and
  # stdout to the other, and retains BOTH handles for separate state comparisons.
  # Seed different nondefault termios states, with stdout OPOST and ONLCR enabled
  # and no other output transformations. Do not set either terminal raw in setup.
  # Stdin starts at 113 by 37; distinct stdout starts at 79 by 23 unless the
  # scenario supplies another size.
  # RUNTTY-15's When first writes a fixed LF to the stdout slave and captures the
  # translated control at its master before launching the controller. Capture
  # the later attachment payload there without CR/LF normalization or trimming.
  # The recorder's raw payload includes lone LF, CRLF, lone CR and header-like
  # binary bytes. It sends them only after attachment/start, withholds exit until
  # the resize/input barriers finish, and retains the independently supplied bytes.
  # Change stdout to 151 by 49 and notify only the child controller of SIGWINCH;
  # collect a later input/progress exchange before changing stdin to 167 by 53
  # and notifying it again. Missing progress/early exit is a Then failure, not
  # a setup failure. No stdout-originated size may appear in the engine journal.
  # A pipe endpoint is a disposable pipe, never the operator's terminal. Stderr
  # is captured separately. Misleading COLUMNS=7, LINES=9 and TERM values live
  # only in the child controller environment; expected worker environment stays
  # the independently seeded approved one. No Given invokes any product command,
  # approves real state, executes a workload or asserts product behavior.
  # Reuse features/run_steps_test.go's PTY mechanisms, run_preflight_steps_test.go
  # and offline_local_engine_test.go's seeds/journals, not their non-TTY framing.
  # The recorder models both raw TTY and multiplexed non-TTY attachments according
  # to actual create requests, retaining all requests and raw synthetic frames.
  # Do not teach it to accept missing TTY as a successful terminal run.
  #
  # A terminal-run contract fixture is a test-only cmd assembly of the real run
  # entry, registered session lifecycle and terminal ports. Run each local fault
  # through I/O-free fakes and a disposable PTY plus disk/SDK backend where the
  # real fault is controllable. Inject only observations/operations at port or
  # adapter test seams, never the expected result, a production flag or a new
  # environment bypass. Restore-error determinism may use the terminal fake;
  # native disappearance is also exercised by the engine disconnect case. Use
  # controlled clocks for exact 10/30 s fault budgets, retaining socket adapter
  # deadline checks. A fake clock cannot advance a real HTTP server's timer.
  #
  # CI fixtures extend lifecycle_native_* and offline_runtime_* infrastructure:
  # prepare a trusted Go terminal probe in the disposable checkout, to execute
  # ONLY in the CI worker using the independently inspected cached image. Use
  # synthetic bytes, a harmless persistent checkout marker, an independent engine
  # observer, and a separately owned foreign resource control. The probe reports
  # terminal descriptors, initial/current sizes, literal argv, bytes and signal
  # receipts; it can be quiet, raw, canonical, signal-handling or signal-ignoring.
  # Receipts after hangup use the checkout, not a vanished output channel. The
  # host controller runs in its own disposable controlling-terminal session so
  # master closure exercises SIGHUP as well as passive hangup without signalling
  # the harness or another worker. No host Docker socket enters the worker.
  #
  # All When steps collect early exits, missing ready frames and deadline expiry
  # as observations for Then. Race readiness barriers with child exit; never
  # fail setup or hang because the current binary refuses --tty. Harness-forced
  # kill/cleanup is not product teardown evidence. Take evidence before bounded,
  # identity-checked fixture cleanup; keep caller handles available for state
  # comparisons. Require stated healthy controls and real ready/progress evidence
  # for every successful launch, never vacuous absence. Invocation refusals do
  # not require a ready worker. Export coverage through the existing harness.
  # @local-engine-fixture means no daemon; @engine means guarded Linux amd64 CI
  # only. No agent runs a real engine scenario. Use the existing q-40 compiled
  # CI timing fixture for call/startup/grace (1/3/1 s); ordinary/release builds
  # keep 10/120/10 s. Never add a runtime timing override, shorten assertions or
  # repeat long real-time waits locally. PTY allocation failures fail, not skip.
  #
  # Neighbours to preserve: RUN-01..07 (argv/JSON), RUN-08..19 (preflight),
  # OFFLINE-02/03/06/07/13/15 and foreground_recovery.feature (streams, exit and
  # cleanup), lifecycle.feature and decision 0016 (budgets/signals/uncertainty),
  # recovery.feature (owned status/stop), and T-56's shared terminal contracts.
  # Existing noninteractive/JSON scenarios are unchanged. The implementer commits
  # defined steps red first with @wip retained; local assertion runs temporarily
  # remove @wip, while real-engine red/green comes only from coordinated CI.

  # Invocation selection. Baseline rejects the new wrapper flag; the first
  # positive TTY assertion distinguishes that from the unchanged plain control.
  # Smoke: explicit terminal selection, literal argv, raw output and restoration through the local
  # engine recorder
  @smoke
  # Required argv still precedes terminal eligibility. The old unknown --tty
  # usage failure is not the specific existing command-required behavior.
  @slice-37 @ID-RUNTTY-03 @linux @local-engine-fixture
  Scenario Outline: Terminal mode still requires an explicit nonempty executable
    Given a local terminal-run fixture with pipe stdin and pipe stdout
    When the terminal fixture invokes "<arguments>"
    Then terminal run reports "run.command-required" with exit 2 and explicit-command guidance
    And terminal run emits no stdout and changes no terminal settings checkout or host state
    And terminal run makes no engine connection or helper execution

    Examples:
      | arguments                         |
      | run --tty                         |
      | run --tty --                      |
      | run --tty -- '' 'later executable' |
      | run --tty fixture-workload        |

  # Keep RUN-03..05's full-document JSON oracle, including missing argv and
  # nonterminal combinations. A generic parser usage object must fail this Then.
  @slice-37 @ID-RUNTTY-04 @linux @local-engine-fixture
  Scenario Outline: JSON refusal precedes terminal selection and command validation
    Given a local terminal-run fixture with <input> stdin and <output> stdout
    When the terminal fixture invokes "<arguments>" with inherited ITOS_JSON "<inherited>"
    Then terminal run emits exactly one schema-1 JSON refusal for "run.json-unsupported" and exits 2
    And terminal run explains removal of wrapper JSON and ITOS_JSON on its separate diagnostic channel
    And terminal run changes no terminal settings checkout or host state
    And terminal run makes no engine connection or helper execution

    Examples:
      | input    | output   | arguments                                  | inherited |
      | terminal | terminal | run --tty --json -- fixture-workload        | 0         |
      | terminal | terminal | --json run --tty -- fixture-workload        | 0         |
      | terminal | terminal | run --tty -- fixture-workload --no-json     | 1         |
      | terminal | terminal | run --tty --no-json -- fixture-workload     | 1         |
      | pipe     | pipe     | run --tty --json --                         | 0         |
      | pipe     | terminal | run --tty -- ''                            | 1         |
