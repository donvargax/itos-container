@phase-1
Feature: Every refusal leaves one host-side log line with its rule, command and time
  When doctor, approve, run, status or stop refuses, it appends one JSON line per
  distinct rule it refused with to refusals.jsonl in the selected state directory,
  so the next refusal review reads records of what blocked real work instead of
  reading code. A line holds the time, the command and the rule ID, and nothing
  else. A command that succeeds writes nothing. The log adds no refusal, guard or
  check, and changes no exit code or output.

  # Authority: the refusal review, accepted by the owner 2026-12-02 (docs/charter.md,
  # "Refusal review, accepted 2026-12-02"; docs/decisions/STANDING.md:18-23): "every
  # refusal writes one host-side log line (rule ID, command, time)". The log adds no
  # guard, check, lock-down or credential handling, so it needs no threat model
  # (STANDING.md:20-21, :43-45). It holds no credential value, path, argument or
  # workload output.
  #
  # The rule, in full. Decisions the drafter made are marked (drafter).
  # - Commands. Only the five container commands log: doctor (every mode, including
  #   --policy-only and --manifest-only), approve, run, status and stop. count, version,
  #   completion, help, __complete and the hidden __egress-proxy never log. An
  #   unknown command never logs, because there is no container command to name. (drafter)
  # - What counts as a refusal. The command exits nonzero and reports typed problems,
  #   each with a rule ID, in its --json object or its plain stderr lines. Every such
  #   rule is logged, whatever its exit: usage (2), check refusals (1), missing
  #   requirements (3), temporary failures (75) and internal errors (70) all blocked
  #   the work. Kong parse failures count: their rule is "usage", or "recovery.usage" for
  #   status and stop, as main.go reports them today, whether kong or the command's own
  #   Run finds the usage error. Warnings (credential.filesystem) are not problems and
  #   never log. Exit 0 never logs. A run that returns the workload's own nonzero status
  #   with no problem logs nothing. Egress refusals stay in the session's
  #   egress-refusals.jsonl and are not copied here. (drafter)
  # - One line per distinct rule. An invocation that reports several problems with one
  #   rule writes that rule once. The lines of one invocation are in bytewise rule-ID order,
  #   so the order does not depend on how a presentation orders its problems, and they all
  #   carry one time. (drafter)
  # - The line. One JSON object, keys in exactly this order and no others:
  #   {"time":"2026-12-05T10:11:12Z","command":"doctor","rule":"policy.missing"}
  #   time is when the command recorded the refusal, in RFC 3339 UTC to the second with
  #   a literal Z. command is the subcommand's name as above. rule is the problem's rule
  #   ID verbatim. Every rule ID comes from product constants, never from input; the
  #   implementer confirms that while wiring each command. Each line ends in "\n". (drafter)
  # - Location. <selected state>/itos-container/refusals.jsonl, where the selected state
  #   is $XDG_STATE_HOME, or $HOME/.local/state when XDG_STATE_HOME is absent or empty
  #   (readinesssource.SelectedState, docs/CONFIG.md). The fixed account anchor is used
  #   only when it is also the selection; the log never reads /etc/passwd, so a test never
  #   reaches the real account through it (the bug-18 problem). When the selection is not
  #   an absolute path (a relative XDG_STATE_HOME or HOME, or none at all), no log is
  #   written anywhere, never relative to the working directory. (drafter)
  # - The log never creates a directory. It appends only when
  #   <selected state>/itos-container already exists as a directory, as approve or run
  #   leave it. When that directory is absent, nothing is written and nothing is created.
  #   So the log never recreates a cataloged location that has gone missing (that stays
  #   approval.state.unavailable and never becomes approval.state.path, docs/CONFIG.md),
  #   and doctor still never creates the anchor. A refusal made before the first approve
  #   or run at a selection is therefore not logged. (drafter)
  # - State refusals write nothing. When any rule the invocation reports starts with
  #   "approval.state.", or is run.approval-invalid, recovery.unsafe-state or
  #   recovery.invalid-state, no line is written, whatever the other rules: the state
  #   tree the log would go into is the thing refused. This keeps ID-APPROVAL-19 (state
  #   beneath the checkout, symlinked state, unsafe records) and the control-state
  #   namespace rows (ID-CONTROL-17 to -19: a selection inside another tree's approvals,
  #   sessions, admission or coordination namespace) exactly as they are: those commands
  #   report approval.state.path or approval.state.unsafe, so the log touches nothing.
  #   The log adds no state, namespace or checkout check of its own; it relies on the
  #   commands that inspect the state. (drafter)
  # - Writing. The adapter opens the selected state root as a directory, then opens
  #   itos-container relative to it with O_DIRECTORY|O_NOFOLLOW, then refusals.jsonl
  #   relative to that with O_WRONLY|O_APPEND|O_CREAT|O_NOFOLLOW|O_NONBLOCK and mode 0600,
  #   and fstats it. A symbolic link, an itos-container that is not a directory, or a
  #   refusals.jsonl that is not a regular file is skipped silently: nothing is written
  #   through a link, and a FIFO never blocks the command. Mode 0600 matches the state
  #   tree's convention for records (docs/CONFIG.md); the contents are not secret. Each
  #   invocation writes all its lines with one write call, so concurrent commands never
  #   interleave inside a line. The control lock is not taken. The append happens after
  #   the command has written its output and before it exits. No size limit, rotation or
  #   pruning: how long host state is kept belongs to p3-session-state-retention. The
  #   person may delete the file at any time; the next refusal creates it again in the
  #   existing directory. (drafter)
  # - Failure to log. If the file cannot be opened or written, the command's exit code,
  #   stdout and stderr are exactly what they would have been without the log. No
  #   problem, warning or line is added. The log is for review, and it never blocks or
  #   changes work. No scenario can be red for this, because today's product also leaves
  #   output untouched, so it is pinned by the port contract and by a cmd/itos-container
  #   assembly test that a failing log leaves exit code, stdout and stderr unchanged.
  # - The approval store treats refusals.jsonl as absent. It is not an approvals,
  #   admission, sessions, intents or coordination entry, so the uncataloged-records
  #   refusal (docs/CONFIG.md) does not apply, and a file written in itos-container leaves
  #   that directory's inode, which the catalog binds, unchanged. No scenario can be red
  #   for this, because no product writes the file today, so the fix commit adds
  #   TestStoreIgnoresRefusalLog in internal/engine/approval/disk, against the disk store.
  #   With refusals.jsonl in a selected itos-container holding no records, inspection reads
  #   approval as missing, and approve enrolls and publishes as it does without the file.
  #   With refusals.jsonl beside enrolled records, inspection and publication are
  #   unchanged. With refusals.jsonl in the fixed account tree, the anchor bootstrap
  #   creates coordination and the catalog as it does without it. In every case
  #   refusals.jsonl is byte-identical afterwards.
  #
  # Layout. Code differs by command only in where its problems come from, so the
  # shared part is an engine: internal/engine/refusals/{domain,port,disk}. The domain
  # stays inside the domain allowlist in .golangci.yml (bytes, context, errors, fmt,
  # maps, slices, sort, strconv, strings, time, unicode) and builds no JSON. It takes
  # (time, command, rules) and returns the records to append: one (time, command, rule)
  # value per distinct rule, in bytewise rule order, with the time already formatted as
  # RFC 3339 UTC to the second, and no records at all when a state rule above is present.
  # The port takes the state selection and those records. The disk adapter encodes each
  # record with encoding/json from a struct whose fields are time, command and rule, in
  # that order, ends each with "\n", and writes them as described above. No depguard rule
  # changes. A porttest contract runs against an I/O-free fake and the disk adapter,
  # covering: a create in an existing itos-container with mode 0600 under umask 0; a
  # second append after the first; an absent itos-container (nothing created);
  # itos-container as a symbolic link or a regular file (nothing written, link target
  # unchanged); refusals.jsonl as a symbolic link (target unchanged) or a FIFO (returns at
  # once, nothing written); a selection that is not absolute (nothing written); and an
  # unwritable itos-container, which reports failure without panicking. Domain tests cover
  # the state-rule skip, distinct rules, ordering and the time format. cmd/itos-container
  # assembles it and gives each command's presentation, or the shared cli.UI and session
  # presentation.UI, a place to hand over the rules it printed. internal/cli imports no
  # project package, so it takes a plain func field, not the port. No slice imports
  # another. The probe assembly the approval fixtures run (features/session_probe_test.go)
  # builds from cmd/itos-container too, so wire the log where both assemblies pass. Use
  # encoding/json, time and golang.org/x/sys/unix, already a dependency; no new
  # dependency is needed.
  #
  # Unit tests in cmd/itos-container never write the person's real log. run() reads
  # XDG_STATE_HOME and HOME from the process environment (main.go), and tests such as
  # TestOrdinaryDoctorRefusesMissingSelectedManifest refuse without setting either, as do
  # the cmd test binaries the features harness starts with os.Environ() and -test.run.
  # Unchanged, a local go test ./cmd/itos-container would append to
  # ~/.local/state/itos-container/refusals.jsonl, the record the next review reads.
  # - The assembly gets the log through one package-level variable in main.go, set by
  #   default to the disk adapter at the selected state of the process environment,
  #   the way accountLookup already supplies the account home. Every command run()
  #   assembles logs through it, and nothing else in the assembly opens the file.
  # - TestMain (cmd/itos-container/control_state_probe_test.go), on the m.Run() path
  #   only, creates a private temporary state root holding an itos-container directory of
  #   mode 0700, points that variable at the disk adapter for that root, and removes the
  #   root after m.Run returns. It changes no environment variable, because the features
  #   harness starts probes through m.Run (TestLocalRunCommand, TestPublicRecoveryCommand,
  #   TestCredentialContractProcess and others) that must keep the fixture's
  #   XDG_STATE_HOME and HOME for the state they inspect. The __egress-proxy and
  #   SLICE_21_ACCOUNT_HOME product paths return before that point. They keep the default
  #   variable and the fixture's environment, which is how this file's scenarios reach
  #   the log through the probe assembly.
  # - The fix commit adds TestRefusalLogLeavesCallerStateAlone in cmd/itos-container. It
  #   reruns its own test binary (os.Args[0]) with -test.run=^TestRefusalLogCallerHelper$
  #   and a helper variable set. TestRefusalLogCallerHelper skips when that variable is
  #   absent. The rerun happens twice: once with XDG_STATE_HOME at a temporary caller
  #   directory and HOME at another, and once with XDG_STATE_HOME empty and HOME at the
  #   caller home. Before each rerun, the caller's itos-container directories exist with
  #   mode 0700 (<XDG_STATE_HOME>/itos-container and <HOME>/.local/state/itos-container).
  #   The helper calls run([]string{"stop", "--json"}) without setting any variable and
  #   requires exit 2. As its positive control, it then requires that TestMain's temporary
  #   log holds exactly one line, with command stop and rule recovery.usage. The parent
  #   requires both reruns to pass, and requires that neither caller directory holds a
  #   refusals.jsonl afterwards. It never reads or writes the person's real home.
  #   Without the log, the positive control fails. If the log is wired without TestMain's
  #   variable, the caller's directory gets the line. Show both reds in the report. A go
  #   test line for a test that does not exist yet passes, so this test is not a Done-when
  #   line; it is required with the fix.
  #
  # Docs the fix commit updates: docs/CONFIG.md gains a short "Refusal log" section,
  # beside the state location, stating the rule above. Its line that doctor never
  # creates the account anchor stays true unchanged, since the log never creates a
  # directory. docs/CLI.md's "Output and the contract with scripts" says the log is for
  # people and is not part of the scripted contract. If arc42 describes doctor or the
  # usage refusals as writing nothing, record a decision in docs/decisions naming that
  # section (STANDING.md:145).
  #
  # The devcontainer CLI move (slice-97 to slice-100, T-121) replaces run's engine
  # path. The log hangs off each command's reported problems, so the new path's rules
  # are logged the same way without changing these scenarios.
  #
  # Harness changes the implementer makes in the test commit with the step definitions.
  # These are required by the new behavior, not a weakening of the existing checks:
  # - The base environment (world.env in features/steps_test.go) sets XDG_STATE_HOME to
  #   an empty directory of the scenario's own, outside its scratch folder and removed
  #   with it, unless a fixture's environment sets XDG_STATE_HOME itself. Without this, a
  #   cli.feature usage refusal would append to a developer's real
  #   ~/.local/state/itos-container. Add a harness regression that a refusing container
  #   command run with the base environment leaves no refusals.jsonl under the caller's
  #   own XDG_STATE_HOME or HOME.
  # - A step that asserts a command left the checkout or host state unchanged, or touched
  #   no state, ignores exactly one path, <selected state>/itos-container/refusals.jsonl,
  #   and only when that path lies outside the scenario's checkout and outside every
  #   outside target its fixture made. The log creates no directory, so nothing else is
  #   ignored; doctorTree's excluded map already omits one entry this way. The steps that
  #   can see a refusing command with an existing itos-container are doctorUnchanged
  #   (features/doctor_assertions_test.go:395), "the policy inspection files are
  #   unchanged" (features/policy_steps_test.go:134), approval's same-tree check behind
  #   "no approval record or frozen input is produced" and "the approval checkout and host
  #   state are unchanged", "run preflight has changed no checkout or host state",
  #   recovery's "before state or engine access" and "performs no state access"
  #   (ID-RECOVERY-10, -28 and the harness-home usage rows), and on the engine tier
  #   doctorRealUnchanged (features/doctor_runtime_test.go:34), approvalHostUnchanged
  #   (features/approval_network_steps_test.go:92), control.unchanged
  #   (features/control_state_steps_test.go:33), hardlinkHostUnchanged
  #   (features/hardlink_steps_test.go:28), credentialRunUnchanged
  #   (features/credential_run_steps_test.go:28), egressStatusReadOnly
  #   (features/egress_status_steps_test.go:39) and recoveryUnchanged
  #   (features/recovery_discovery_steps_test.go:131).
  # - The control-state step "the namespace refusal creates no bootstrap binding or
  #   selected-tree entry and preserves existing state" and ID-APPROVAL-19's "every
  #   existing state entry and outside target is unchanged" get no ignore at all. Their
  #   commands report approval.state.path or approval.state.unsafe, so the log writes
  #   nothing, and they must pass unchanged.
  # - Run the whole non-engine suite locally, and the engine-tier feature files those
  #   steps serve either as a real-engine run on the host scoped to them
  #   (STANDING.md:136-138) or in a CI engine run before landing. A live scenario that
  #   fails for any other reason is reported to the coordinator, never bent.
  #
  # Steps. Existing, reused unchanged: "policy inspection has isolated host state and a
  # recording engine endpoint", "the policy file contains:", "an approval checkout and
  # isolated host state", "\"<field>\" requests a positive UID different from the process
  # effective UID", "approval state is \"<state>\"", "itos-container runs with \"...\"",
  # "it exits with code <n>", "it reports approval problem ... with exit ... and field ...",
  # "run refuses approval \"changed\" with exit 1 and names \"itos container approve\"".
  #
  # New, for the implementer to define:
  # - "the selected state directory exists" (a Given). It computes the selected state
  #   from the environment the next command will run with (XDG_STATE_HOME, or
  #   HOME/.local/state when that is empty or unset), and creates <selected>/itos-container
  #   there, owned by the effective UID, mode 0700 set by chmod after mkdir, with no
  #   entry. It fails if the directory already exists. It stands for the directory
  #   approve leaves.
  # - "commands run under umask 0000" (a Given). It sets a world field that runEnv
  #   honors with the same trusted `umask 0000; exec "$@"` wrapper it already uses for
  #   approval locations (features/steps_test.go), so a file's mode depends only on what
  #   the product asks for, never on the caller's umask.
  # - "the refusal log holds exactly these lines:" with a | command | rule | table. It
  #   reads refusals.jsonl under the selected state of the environment the last command
  #   ran with, as above, plus /itos-container. runWith records that environment. A
  #   missing file fails with "no refusal log". It requires exactly the table's rows, in
  #   order, comparing each line's command and rule fields.
  # - "each refusal log line holds only its time, command and rule, timed within the
  #   scenario's commands". runWith records the wall-clock instant before the first
  #   command starts and after the last one ends. For every line, the raw bytes must be
  #   {"time":"<t>","command":"<c>","rule":"<r>"} followed by "\n", with exactly those
  #   keys in that order. t must match ^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$ and lie
  #   between the first start, truncated to the second, and the last end. Times never
  #   decrease from one line to the next.
  # - "the refusal log is a regular file of mode 0600 with one link, owned by the
  #   effective UID" reads refusals.jsonl with lstat. Under umask 0000, a product that
  #   creates it 0644 or 0666 fails here.
  # The last three are Thens: they read and never write.
  #
  # Red first. Commit the step definitions in a test commit while the scenarios stay
  # @wip, and run each scenario locally with @wip temporarily removed. None is @engine.
  # On today's tree every scenario's command already exits as written. Each fails at
  # "the refusal log holds exactly these lines", because no command writes refusals.jsonl,
  # and that step reports "no refusal log". After the fix each passes. The implementer
  # may commit freely in its workspace; the host makes the landing commits. The smoke
  # scenario is ID-REFUSALS-01 (features/README.md, "The smoke set"), and its "# Smoke:"
  # comment is already in this spec. A @wip scenario may not also carry @smoke, so the
  # fix commit removes @wip from each scenario and adds one line, "@smoke", on its own
  # line between that comment and ID-REFUSALS-01's tag line. It changes nothing else in
  # this file: no comment, step, body or example.
  #
  # Done when (each command fails before the change and passes after it):
  #   ```sh
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:(?:ID-REFUSALS-01))$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:(?:ID-REFUSALS-02))$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:(?:ID-REFUSALS-03))$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:(?:ID-REFUSALS-04))$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:(?:ID-REFUSALS-05))$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:(?:ID-REFUSALS-06))$'
  #   ```

  # The policy fixture gives XDG_STATE_HOME its own directory; the Given adds the
  # itos-container directory approve would leave. Under umask 0000 only an explicit 0600
  # passes the mode check. Both output modes log the same line.
  # Smoke: one doctor refusal appends one line, in its exact form and mode, with no engine
  # and no approval fixture
  @wip @slice-90 @ID-REFUSALS-01
  Scenario Outline: A refusing doctor appends one line with its rule, command and time
    Given policy inspection has isolated host state and a recording engine endpoint
    And the selected state directory exists
    And commands run under umask 0000
    When itos-container runs with "doctor --policy-only <format>"
    Then it exits with code 2
    And the refusal log holds exactly these lines:
      | command | rule           |
      | doctor  | policy.missing |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands
    And the refusal log is a regular file of mode 0600 with one link, owned by the effective UID

    Examples:
      | format    |
      | --json    |
      | --no-json |

  # ID-POLICY-19's document reports five problems: policy.anchor twice, policy.merge_key
  # twice and policy.alias once. Each rule is logged once, in bytewise rule order.
  @wip @slice-90 @ID-REFUSALS-02
  Scenario: Several problems of one rule give one line for that rule, rules in order
    Given policy inspection has isolated host state and a recording engine endpoint
    And the selected state directory exists
    And the policy file contains:
      """
      version: &format 1
      manifest: &unused .devcontainer/devcontainer.json
      '<<': {mode: offline}
      network:
        <<: {mode: offline}
        mode: *format
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 2
    And the refusal log holds exactly these lines:
      | command | rule             |
      | doctor  | policy.alias     |
      | doctor  | policy.anchor    |
      | doctor  | policy.merge_key |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands

  # The same readiness refusal as ID-APPROVAL-05, logged under the command that made it.
  # Identity is checked before state, so the empty state directory changes nothing else.
  @wip @slice-90 @ID-REFUSALS-03 @local-engine-fixture
  Scenario Outline: Doctor and approve name themselves in the line for an approval refusal
    Given an approval checkout and isolated host state
    And the selected state directory exists
    And "containerUser" requests a positive UID different from the process effective UID
    When itos-container runs with "<command> --json"
    Then it reports approval problem "approval.identity.mismatch" with exit 1 and field "containerUser"
    And the refusal log holds exactly these lines:
      | command   | rule                       |
      | <command> | approval.identity.mismatch |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands

    Examples:
      | command |
      | doctor  |
      | approve |

  # The same refusal as ID-APPROVAL-25's "changed" row. The seeded approval leaves the
  # state directory in place. Run's plain stderr names the rule.
  @wip @slice-90 @ID-REFUSALS-04 @local-engine-fixture
  Scenario: A run refused for a changed approval logs run's rule
    Given an approval checkout and isolated host state
    And approval state is "changed"
    When itos-container runs with "run -- fixture-workload"
    Then run refuses approval "changed" with exit 1 and names "itos container approve"
    And the refusal log holds exactly these lines:
      | command | rule                 |
      | run     | run.approval-changed |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands

  # Usage refusals are found before any state or engine access, through two different
  # paths: cli.UI's "usage" for doctor, and the recovery presentation's recovery.usage for
  # status and stop. Each is still logged after it is reported.
  @wip @slice-90 @ID-REFUSALS-05
  Scenario Outline: A usage refusal of a container command is logged under that command
    Given policy inspection has isolated host state and a recording engine endpoint
    And the selected state directory exists
    When itos-container runs with "<arguments>"
    Then it exits with code 2
    And the refusal log holds exactly these lines:
      | command   | rule   |
      | <command> | <rule> |

    Examples:
      | arguments                           | command | rule           |
      | doctor --policy-only --json --bogus | doctor  | usage          |
      | stop --json                         | stop    | recovery.usage |
      | status --json extra                 | status  | recovery.usage |

  # A successful doctor between the refusals writes nothing. Each refusal appends after
  # the earlier one, so the log keeps the order of the invocations.
  @wip @slice-90 @ID-REFUSALS-06
  Scenario: Successes write nothing and each refusal appends after the earlier ones
    Given policy inspection has isolated host state and a recording engine endpoint
    And the selected state directory exists
    And the policy file contains:
      """
      version: 1
      manifest: .devcontainer/devcontainer.json
      """
    When itos-container runs with "stop --json"
    Then it exits with code 2
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    When itos-container runs with "status --json extra"
    Then it exits with code 2
    And the refusal log holds exactly these lines:
      | command | rule           |
      | stop    | recovery.usage |
      | status  | recovery.usage |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands
