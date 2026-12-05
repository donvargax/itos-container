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
  #   status and stop, as main.go reports them today. Warnings (credential.filesystem)
  #   are not problems and never log. Exit 0 never logs. A run that returns the
  #   workload's own nonzero status with no problem logs nothing. Egress refusals stay in
  #   the session's egress-refusals.jsonl and are not copied here. (drafter)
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
  #   (readinesssource.SelectedState, docs/CONFIG.md). Never the fixed account anchor:
  #   the product binary reads that home from /etc/passwd, so writing there from a test
  #   would reach the real account, the bug-18 problem. When the selection is not an
  #   absolute path (a relative XDG_STATE_HOME or HOME, or none at all), no log is
  #   written anywhere, and in particular never relative to the working directory or
  #   inside the checkout. (drafter)
  # - Writing. Missing directories up to and including itos-container are created with
  #   mode 0700. The file is created with mode 0600, matching the state tree's
  #   convention for records (docs/CONFIG.md); its contents are not secret. Each
  #   invocation opens it for appending and writes all its lines with one write call, so
  #   concurrent commands never interleave inside a line. The control lock is not
  #   taken. The append happens after the command has written its output and before
  #   it exits. No size limit, rotation or pruning: how long host state is kept belongs
  #   to p3-session-state-retention. The person may delete the file at any time; the
  #   next refusal creates it again. (drafter)
  # - Failure to log. If the directory or the file cannot be created, opened or
  #   written, the command's exit code, stdout and stderr are exactly what they would
  #   have been without the log. No problem, warning or line is added. The log is for
  #   review, and it never blocks or changes work. No scenario can be red for this,
  #   because today's product also leaves output untouched, so it is pinned by the
  #   adapter's unit tests and the port contract instead. (drafter)
  # - A state directory that holds only refusals.jsonl reads as absent approval state:
  #   doctor reports approval "missing", approve enrolls it as it would a fresh
  #   directory, and run refuses with run.approval-missing. refusals.jsonl is not an
  #   admission, sessions or intents entry, so the uncataloged-records refusal
  #   (docs/CONFIG.md) does not apply. Writing a file in the directory leaves its inode,
  #   which the catalog binds, unchanged.
  #
  # Layout. Code differs by command only in where its problems come from, so the
  # shared part is an engine: internal/engine/refusals/{domain,port,disk}. The domain
  # turns (time, command, rules) into the bytes to append: distinct rules, bytewise order,
  # the exact JSON line. A port takes the state selection and those bytes. A porttest
  # contract runs against an I/O-free fake and the disk adapter, covering create,
  # append, the 0700 and 0600 modes, a selection that is not absolute, and an unwritable
  # directory that reports failure without panicking. cmd/itos-container assembles it
  # and gives each command's presentation, or the shared cli.UI and session
  # presentation.UI, a place to hand over the rules it printed. internal/cli imports no
  # project package, so it takes a plain func field, not the port. No slice imports
  # another. The probe assembly the approval fixtures run (features/session_probe_test.go)
  # builds from cmd/itos-container too, so wire the log where both assemblies pass. Use
  # encoding/json and time from the standard library; no dependency is needed.
  #
  # Docs the fix commit updates: docs/CONFIG.md gains a short "Refusal log" section,
  # beside the state location, stating the rule above. Its line that doctor never
  # creates the account anchor stays true, since the log is in the selected state, but
  # say that a refusing doctor may create the selected state directory. docs/CLI.md's
  # "Output and the contract with scripts" says the log is for people and is not part
  # of the scripted contract. If arc42 describes doctor or the usage refusals as
  # writing nothing, record a decision in docs/decisions naming that section
  # (STANDING.md:145).
  #
  # The devcontainer CLI move (slice-97 to slice-100, T-121) replaces run's engine
  # path. The log hangs off each command's reported problems, so the new path's rules
  # are logged the same way without changing these scenarios.
  #
  # Harness changes the implementer makes in the test commit with the step definitions.
  # These are required by the new behavior, not a weakening of the existing checks:
  # - The base environment (world.env in features/steps_test.go) sets XDG_STATE_HOME to
  #   a directory of the scenario's own, outside its scratch folder and removed with it,
  #   unless a fixture's environment sets XDG_STATE_HOME itself. Without this, a cli.feature
  #   usage refusal would append to the developer's real ~/.local/state. Add a harness
  #   regression that a refusing container command run with the base environment
  #   leaves no refusals.jsonl under the caller's own XDG_STATE_HOME or HOME.
  # - Every existing step that asserts a command left the checkout or host state
  #   unchanged, or touched no state, ignores exactly
  #   <selected state>/itos-container/refusals.jsonl. It also ignores the itos-container
  #   directory entry itself, but only when the snapshot lacked that directory and the log
  #   is its only entry; that directory's other children stay audited. The known steps
  #   are doctorUnchanged (features/doctor_assertions_test.go:395), "the policy
  #   inspection files are unchanged" (features/policy_steps_test.go:134), approval's
  #   same-tree check behind "no approval record or frozen input is produced" and "the
  #   approval checkout and host state are unchanged", "run preflight has changed no
  #   checkout or host state", and recovery's "before state or engine access" and
  #   "performs no state access" (ID-RECOVERY-10, -28, and the harness-home usage rows).
  #   Find any others by running the whole non-engine suite. A live scenario that
  #   fails for any other reason is reported to the coordinator, never bent.
  #
  # Steps. Existing, reused unchanged: "policy inspection has isolated host state and a
  # recording engine endpoint", "the policy file contains:", "an approval checkout and
  # isolated host state", "\"<field>\" requests a positive UID different from the process
  # effective UID", "approval state is \"<state>\"", "itos-container runs with \"...\"",
  # "it exits with code <n>", "it reports approval problem ... with exit ... and field ...",
  # "run refuses approval \"missing\" with exit 1 and names \"itos container approve\"".
  #
  # New, for the implementer to define:
  # - "the refusal log holds exactly these lines:" with a | command | rule | table. It
  #   reads refusals.jsonl under the selected state of the environment the last command
  #   ran with: XDG_STATE_HOME, or HOME/.local/state when that is empty or unset, plus
  #   /itos-container. runWith records that environment. A missing file fails with "no
  #   refusal log". It requires exactly the table's rows, in order, comparing each
  #   line's command and rule fields.
  # - "each refusal log line holds only its time, command and rule, timed within the
  #   scenario's commands". runWith records the wall-clock instant before the first
  #   command starts and after the last one ends. For every line, the raw bytes must be
  #   {"time":"<t>","command":"<c>","rule":"<r>"} followed by "\n", with exactly those
  #   keys in that order. t must match ^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$ and lie
  #   between the first start, truncated to the second, and the last end. Times never
  #   decrease from one line to the next.
  # - "the refusal log is a file of mode 0600 in a directory of mode 0700" checks the
  #   permission bits of refusals.jsonl and of its itos-container directory, read with
  #   lstat. Both must be owned by the effective UID, and the file must have one link.
  # All three are Thens: they read and never write.
  #
  # Red first. Commit the step definitions in a test commit while the scenarios stay
  # @wip, and run each scenario locally with @wip temporarily removed. None is @engine.
  # On today's tree every scenario's command already exits as written. Each fails at
  # "the refusal log holds exactly these lines", because no command writes refusals.jsonl,
  # and that step reports "no refusal log". After the fix each passes. The implementer
  # may commit freely in its workspace; the host makes the landing commits. The fix
  # commit removes @wip, and picks one live scenario of this file as @smoke under a
  # "# Smoke:" comment (features/README.md, "The smoke set"); ID-REFUSALS-01 fits.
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

  # The policy fixture gives XDG_STATE_HOME its own directory with no itos-container
  # child, so this also shows the log creating the state directory. Both output modes
  # log the same line.
  @wip @slice-90 @ID-REFUSALS-01
  Scenario Outline: A refusing doctor appends one line with its rule, command and time
    Given policy inspection has isolated host state and a recording engine endpoint
    When itos-container runs with "doctor --policy-only <format>"
    Then it exits with code 2
    And the refusal log holds exactly these lines:
      | command | rule           |
      | doctor  | policy.missing |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands
    And the refusal log is a file of mode 0600 in a directory of mode 0700

    Examples:
      | format    |
      | --json    |
      | --no-json |

  # ID-POLICY-19's document reports five problems: policy.anchor twice, policy.merge_key
  # twice and policy.alias once. Each rule is logged once, in bytewise rule order.
  @wip @slice-90 @ID-REFUSALS-02
  Scenario: Several problems of one rule give one line for that rule, rules in order
    Given policy inspection has isolated host state and a recording engine endpoint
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
  @wip @slice-90 @ID-REFUSALS-03 @local-engine-fixture
  Scenario Outline: Doctor and approve name themselves in the line for an approval refusal
    Given an approval checkout and isolated host state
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

  # The same refusal as ID-APPROVAL-25's "missing" row. Run's plain stderr names the rule.
  @wip @slice-90 @ID-REFUSALS-04 @local-engine-fixture
  Scenario: A run refused for a missing approval logs run's rule
    Given an approval checkout and isolated host state
    And approval state is "missing"
    When itos-container runs with "run -- fixture-workload"
    Then run refuses approval "missing" with exit 1 and names "itos container approve"
    And the refusal log holds exactly these lines:
      | command | rule                 |
      | run     | run.approval-missing |
    And each refusal log line holds only its time, command and rule, timed within the scenario's commands

  # Usage refusals are found before any state or engine access, through two different
  # paths: cli.UI's "usage" for doctor, and the recovery presentation's recovery.usage for
  # status and stop. Each is still logged after it is reported.
  @wip @slice-90 @ID-REFUSALS-05
  Scenario Outline: A usage refusal of a container command is logged under that command
    Given policy inspection has isolated host state and a recording engine endpoint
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
