@phase-1
Feature: A run prints the destinations its proxy blocked
  When an allowlist run ends, run lists on stderr each distinct destination
  the owned proxy refused, with the reason and how many times, after the
  workload's own output. A run whose proxy refused nothing prints no list.

  # Slice-74. Authority: the person's call of 2026-12-02, docs/charter.md "Open
  # network for the existing providers, 2026-12-02" and docs/decisions/STANDING.md
  # lines 12-17 ("a run prints the hosts it blocked"). Today the proxy's refusals
  # reach only sessions/<lookup>/<id>/egress-refusals.jsonl under the protected
  # state root (decision 0022, "Where the log lands"), and the person finds a
  # missing host only by reading that file after a failed run.
  #
  # No threat model: this slice reports records the product already stores. It
  # adds no guard, check, lock-down or credential handling (STANDING.md:31-33).
  # It also adds no escaping or validation of stored values. That would be a
  # guard, and display escaping of a hostile name stays with slice-28
  # (decision 0022, "Where the log lands"). The list prints the values the
  # product's own proxy wrote, which hold only the character set decision 0022,
  # "The refusal log", allows.
  #
  # The implementer may commit freely in its own workspace. The host makes the
  # landing commits and handles itos, submission, publication and review.
  #
  # Rule 1: what the list holds.
  # - The source is the set of records the teardown copy stored in this
  #   session's egress-refusals.jsonl: the same lines the copy wrote, never the
  #   proxy's live stream, another session's log or the json-file log. A run
  #   lists only its own session. A completed earlier session's log in the
  #   same state root is never read (ID-BLOCKED-02).
  # - A stored line counts only when it is one JSON object whose "event" is the
  #   string "refused". Records follow internal/engine/egress/port.Record:
  #   "schema" (number 1), "seq" (number), "time" (RFC 3339 string), "event",
  #   then optional "method", "target", "port" and "reason", all strings. "port"
  #   is a string of one to five digits, never a number. "target" and "port" are
  #   both present or both absent (decision 0022). An absent field is missing
  #   from the object, not null or "".
  # - Not counted: "upstream-failed" records (dns or connect: the proxy allowed
  #   these, and the upstream failed), "log-full", any other event, and any
  #   line that is not one JSON object, such as a truncated last line.
  # - Destination: target, ":" and port when both are non-empty strings, for
  #   example "registry.npmjs.org:443", "11.22.33.4:443" or, since the proxy
  #   stores an IPv6 target with its brackets, "[2001:db8::4]:443". Otherwise
  #   the destination is the literal "(unnamed)". That covers a record with no
  #   target, and also a record with only one of target or port, which the
  #   proxy never writes.
  # - Reason: the record's "reason" string as stored. A refused record with no
  #   reason, which the proxy never writes, counts under the reason "unknown".
  # - One line per distinct (destination, reason) pair, with its count of
  #   records. The same destination refused for two reasons gives two lines.
  # - Order: ascending byte order of the whole destination string ("target:port"
  #   joined, or "(unnamed)"), then ascending byte order of the reason. So
  #   "(unnamed)" (0x28) sorts before "11.22.33.4:443", and "api.example.com:443"
  #   sorts before "api.example.com:80". There is no cap on the number of lines.
  #   The proxy's own 20,000-record stop bounds the list (decision 0022;
  #   slice-85 may change that stop and does not change this rule).
  #
  # Rule 2: what a line looks like.
  # - Each line is written through the CLI's ordinary stderr line writer,
  #   cli.UI.Line, which prefixes "itos-container: " (one space after the
  #   colon). The text after that prefix is exactly
  #     egress blocked <destination> reason=<reason> count=<count>
  #   with single spaces, <count> in decimal without padding, and no header or
  #   trailing line. A destination or reason never holds a space, because the
  #   proxy writes neither with one, so the fields split on single spaces.
  # - A run whose stored log counts no line prints nothing at all for this
  #   rule: no header, no "0", no empty line. Offline runs have no proxy and
  #   print nothing.
  # - The expected stderr below is a Gherkin doc string. Its indentation is
  #   Gherkin's and is stripped. Each of its lines is compared byte for byte
  #   as that line plus "\n".
  #
  # Rule 3: when and where the lines are printed.
  # - Only on stderr, never on stdout and never in JSON (run refuses JSON).
  # - After the workload's own output. Run already drains the worker's stdout
  #   and stderr before teardown, and teardown copies the proxy log. The list
  #   is printed in reportRunError (internal/slices/run/command/command.go),
  #   inside the existing "diagnostic output" budget.Call. That call is limited
  #   to 10 seconds and to the teardown deadline (decision 0018). The list's
  #   lines come first in that call, before run's own diagnostics. Run's own
  #   diagnostics are the problem lines reportRunError already writes through
  #   ui.Fail: run.cancelled, run.<outcome>, the teardown, restore and
  #   run.cleanup-* lines, and run.workload-exit-unknown. Those keep their text
  #   and order.
  # - Whatever the workload's exit: zero, an observed nonzero exit (which still
  #   wins as run's exit code), a cancellation or an unknown exit. A nonzero exit
  #   does not change teardown: the proxy is stopped and its log copied as for
  #   exit zero, so the list is the same (ID-BLOCKED-01's exit 7 row).
  # - Only when the session's copy committed. If Begin, the copy or Commit
  #   fails, cleanup is already incomplete and keeps its existing run.cleanup-*
  #   diagnostic and recovery guidance. Run then prints no list, because no
  #   stored log exists to list from. A sequence gap that slice-28 may report
  #   does not suppress the list of the records that were stored.
  # - With --tty the list goes to stderr after the terminal is restored, as
  #   every reportRunError line already does. Stop and status print no list in
  #   this slice, and run's help text is unchanged.
  #
  # Settled architecture (docs/architecture.md "Slices"; AGENTS.md).
  # - session port: port.RefusalReport gains Blocked []BlockedDestination with
  #   Destination, Reason string and Count int. RefusalCopy.Commit returns it
  #   with the tally of the lines this copy stored, only when Commit's second
  #   return value, its port.Outcome, is empty. A report whose own Outcome
  #   field is refusal-log-gap still carries the tally (Rule 3).
  #   port.RecoveryResult gains Blocked []BlockedDestination, the run-only
  #   carrier. RecoveryEntry and RecoveryFailure do not change.
  # - session domain: one pure function turns decoded (event, target, port,
  #   reason) values into the sorted tally under Rule 1. The domain imports no
  #   encoding/json (.golangci.yml's domain allowlist). The shipped build sets
  #   Registry (cmd/itos-container/main.go), so run tears down through
  #   registeredRun and Recovery.stop, and the tally reaches run this way:
  #   1. stopAndCopyProxy (internal/engine/session/domain/egress_copy.go)
  #      copies the committed report's Blocked into the egressRecoveryState
  #      report after every successful Commit, not only on a gap. On this
  #      path that report is Recovery.stop's local report (recovery.go).
  #   2. Recovery.stop sets its returned RecoveryResult's Blocked from that
  #      local report, beside today's refusal-log-gap RecoveryFailure.
  #   3. recoveryCleanup (egress_recovery.go) sets report.Blocked from the
  #      result's Blocked when that is non-empty, and never clears it. Its gap
  #      branch sets Outcome and Gaps and keeps Blocked, instead of replacing
  #      the whole report as today.
  #   4. registeredRun passes both stop calls' results through recoveryCleanup
  #      into result.RefusalLog, as today. The stop that released the proxy
  #      supplies the tally: normally the second call (remove true), and the
  #      first only when it released an uncreated session's resources. The
  #      other call's empty Blocked leaves the tally as it is, so a later stop
  #      never overwrites a tally with an empty one. A tally from a committed
  #      copy stays when a later cleanup step fails, and run prints it before
  #      its run.cleanup-* line. RunResult embeds Result, so run receives
  #      RefusalLog.Blocked with no further change.
  #   5. Recovery.Stop fills the field too, and status leaves it empty. The
  #      stop and status commands and session presentation's Print read only
  #      Entries and Failures, so `stop --json`, `status --json` and their
  #      plain output do not change, and neither prints a list.
  #   The unregistered path (a Runner without Registry, whose run.go call to
  #   s.Cleanup keeps only .Outcome) is unchanged and carries no tally. No
  #   shipped assembly uses it.
  # - session disk: refusalCopy (internal/engine/session/disk/refusals.go)
  #   decodes each line it stores, ready excluded as today, with encoding/json
  #   into the record's fields, passes them to the domain function, and returns
  #   the tally from a successful Commit. The bytes it stores do not change.
  # - porttest: the RefusalLog fake keeps returning its scripted Report, and
  #   RefusalLogContract's expected report gains the tally of its input, so the
  #   shared contract holds the fake and the disk adapter to one tally.
  # - run command: formats Rule 2's lines from RunResult.RefusalLog.Blocked.
  #   No slice imports another, and no new dependency is needed.
  # - Docs, in the feat commit: one paragraph in docs/CLI.md "Implemented run"
  #   that states Rules 1 to 3 and the line format.
  # Fast tests beneath the scenarios: domain tally cases (grouping, both sort
  #   keys, "(unnamed)", target without port, missing reason, every non-refused
  #   event and non-JSON lines ignored, empty input gives no entries); disk
  #   copy cases (tally equals the stored lines, nothing from a failed Commit);
  #   run command cases (list before every diagnostic, nothing when empty,
  #   written inside the diagnostic-output call).
  #
  # Fixture, all local: the recorded HTTP Engine API fixture as extended by
  # localEgressFixture (features/egress_local_engine_test.go). No real engine,
  # proxy, network or workload runs, so no @engine row and no CI-only red. The
  # native egress rows already prove the copy these lines read.
  #
  # Step handoff. Existing steps: "an approval checkout and isolated host
  # state", "an egress-capable local Engine API fixture", "the checkout requests
  # the allowlist ...", "a seeded matching approval at generation ...",
  # "itos-container runs with ...", "it exits with code ..." and "the local
  # egress journal confirms ordered ownership verification readiness and
  # complete owned cleanup". These are NEW, to be added in the red test commit:
  # - "the fixture worker writes <out> to stdout and <err> to stderr and exits
  #   <code>". When the worker starts, before the fixture closes its attach
  #   connection, the fixture writes one stdout frame (egressFrame stream 1)
  #   holding <out> plus "\n", then one stderr frame (stream 2) holding <err>
  #   plus "\n". The worker's wait reply has StatusCode <code>, and its
  #   inspected State.ExitCode after it stops is <code>, so the two agree. It
  #   changes only the fixture's memory, never the checkout or state root.
  # - "the fixture proxy's stopped log holds these records after its ready
  #   record:" with columns event, method, target, port and reason. Each row
  #   becomes one JSON line in port.Record's field order: schema 1, then seq,
  #   counting from 2 in row order (ready is 1), then time
  #   "2026-11-09T12:00:01Z", then event, method, target, port and reason as
  #   strings. An empty cell omits that field. The fixture serves the ready
  #   line and then these lines, each ending in "\n", as stdout frames, only on
  #   the proxy log read that copied() recognises: a read after the proxy's
  #   SIGKILL without follow. Every other proxy log read serves only the ready
  #   record, as today, so readiness is unchanged. It changes only fixture
  #   memory.
  # - "the egress fixture is renewed for another run whose proxy log holds only
  #   its ready record". It first fails if the current fixture recorded a
  #   problem. It then attaches a fresh localEgressAPI to the same Engine API
  #   server, built as localEgressFixture builds one: no networks, containers,
  #   volumes, roles, bodies, IDs, starts, removals, attachments, events,
  #   problem or evidence, and no scripted proxy records. It keeps the approval
  #   checkout, the protected state root with the earlier session's records and
  #   egress-refusals.jsonl, the approval, the daemon version facts and the
  #   scripted worker output and exit. Its networks and containers take full
  #   IDs whose digits differ from the first fixture's (for example 5, 6, 7 and
  #   8 for internal, egress, proxy and worker), so no session can mistake one
  #   run's resource for the other's. Assertions after it read the renewed
  #   fixture only, and the next "itos-container runs with" captures its own
  #   stdout, stderr and exit.
  # - "its standard output is exactly the line <text>": stdout equals <text>
  #   plus "\n", byte for byte.
  # - "its standard error is exactly:" with a doc string: stderr equals the doc
  #   string's lines, each plus "\n", byte for byte, and nothing else.
  # - "the one stored egress-refusals.jsonl holds exactly those records without
  #   the ready record". It walks the fixture's protected state root,
  #   XDG_STATE_HOME/itos-container. It fails unless exactly one file named
  #   egress-refusals.jsonl exists there. Its bytes must equal the scripted
  #   record lines, ready excluded, each plus "\n", in row order. This is a
  #   control: T-51's copy already passes it, and it ties the list to the
  #   stored log.
  #
  # Red before the work: run prints nothing after the workload's output, so
  # each scenario fails at "its standard error is exactly:", the first one in
  # ID-BLOCKED-02. The steps before it pass today. The exit code is the
  # fixture's observed exit, and stdout is the relayed worker line. Run these
  # non-engine reds locally with @wip removed after the step commit.

  @wip @slice-74 @ID-BLOCKED-01 @local-engine-fixture @linux
  Scenario Outline: The run lists each blocked destination and reason with its count after the workload's output
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And the fixture worker writes "worker stdout marker" to stdout and "worker stderr marker" to stderr and exits <exit>
    And the fixture proxy's stopped log holds these records after its ready record:
      | event           | method  | target             | port | reason      |
      | refused         | CONNECT | registry.npmjs.org | 443  | not-listed  |
      | refused         | CONNECT | api.example.com    | 80   | port        |
      | refused         | CONNECT | registry.npmjs.org | 443  | not-listed  |
      | refused         | GET     |                    |      | not-connect |
      | upstream-failed | CONNECT | api.example.com    | 443  | dns         |
      | refused         | CONNECT | 11.22.33.4         | 443  | literal-ip  |
      | refused         |         |                    |      | malformed   |
      | refused         | CONNECT | [2001:db8::4]      | 443  | literal-ip  |
      | refused         | CONNECT | api.example.com    | 443  | tls-name    |
      | refused         | CONNECT | registry.npmjs.org | 443  | not-listed  |
      | refused         |         |                    |      | malformed   |
    When itos-container runs with "run -- fixture-workload"
    Then it exits with code <exit>
    And its standard output is exactly the line "worker stdout marker"
    And its standard error is exactly:
      """
      worker stderr marker
      itos-container: egress blocked (unnamed) reason=malformed count=2
      itos-container: egress blocked (unnamed) reason=not-connect count=1
      itos-container: egress blocked 11.22.33.4:443 reason=literal-ip count=1
      itos-container: egress blocked [2001:db8::4]:443 reason=literal-ip count=1
      itos-container: egress blocked api.example.com:443 reason=tls-name count=1
      itos-container: egress blocked api.example.com:80 reason=port count=1
      itos-container: egress blocked registry.npmjs.org:443 reason=not-listed count=3
      """
    And the local egress journal confirms ordered ownership verification readiness and complete owned cleanup
    And the one stored egress-refusals.jsonl holds exactly those records without the ready record

    # Exit 7 shows that an observed nonzero workload exit, which still wins as
    # run's exit code, neither hides the list nor changes the teardown copy.
    Examples:
      | exit |
      | 0    |
      | 7    |

  # A second run in the same state root, whose proxy refused nothing, prints no
  # list and nothing of the first session's. Its stderr is exactly the worker's
  # line, so a list read from every stored log, or a header or "0" line for an
  # empty list, fails here. The first run makes the scenario red today.
  @wip @slice-74 @ID-BLOCKED-02 @local-engine-fixture @linux
  Scenario: A run whose proxy refused nothing prints no list, even after an earlier session's refusals
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And the fixture worker writes "worker stdout marker" to stdout and "worker stderr marker" to stderr and exits 0
    And the fixture proxy's stopped log holds these records after its ready record:
      | event   | method  | target             | port | reason     |
      | refused | CONNECT | registry.npmjs.org | 443  | not-listed |
    When itos-container runs with "run -- fixture-workload"
    Then it exits with code 0
    And its standard error is exactly:
      """
      worker stderr marker
      itos-container: egress blocked registry.npmjs.org:443 reason=not-listed count=1
      """
    Given the egress fixture is renewed for another run whose proxy log holds only its ready record
    When itos-container runs with "run -- fixture-workload"
    Then it exits with code 0
    And its standard output is exactly the line "worker stdout marker"
    And its standard error is exactly:
      """
      worker stderr marker
      """
    And the local egress journal confirms ordered ownership verification readiness and complete owned cleanup
