@phase-1
Feature: A run's result file tells a refusal before the command started from the command's own exit
  Once the command starts, run exits with the command's exit code, and run's standard output and
  standard error belong to the command. Before it starts, run refuses with its own exits (1, 2, 3,
  75, and 77 for needs-approval), and a command can exit with the same numbers. A caller therefore
  cannot tell, from the exit code or the streams, whether its command ran. With
  `run --result <path> -- <command>` run writes one result object to <path> before it exits.

  # Authorities: docs/charter.md, docs/CLI.md "Implemented run" and the exit-code table, slice-97
  # (the 77 refusal), slice-98 (the devcontainer CLI path). Wrapper `--json` stays refused
  # (run.json-unsupported); this feature adds no JSON on standard output.
  #
  # WIRE FORMAT (schema 1), settled here for the caller. The file holds exactly one JSON object,
  # one line ending in a newline, and nothing else (ordinary file creation: no mode is enforced):
  #
  #   {"schema":1,"started":false,"exit":77,"command_exit":null,
  #    "problems":[{"rule":"run.approval-missing","exit":77,"message":"...","fix":"..."}]}
  #   {"schema":1,"started":true,"exit":42,"command_exit":42,"problems":[]}
  #
  #   schema        always 1.
  #   started       true once run has invoked the command (the devcontainer exec of the command,
  #                 after "up" and the check exec); false for every refusal before that point.
  #   exit          the exit code run itself returns; always equal to the process's exit code.
  #   command_exit  the command's own exit when run observed it, else null. Never set when
  #                 started is false.
  #   problems      run's own diagnostics, the same rule, exit, message and fix the standard error
  #                 lines carry (the shape of the schema-1 failure object's problems). Empty when
  #                 run has nothing to report. A refusal before start always has at least one.
  #
  # A caller reads `started`: false means the refusal in problems[0], whatever its exit number;
  # true means command_exit is the command's, and a nonempty problems list is run's own trouble
  # after it started (cleanup, a signal). Needs-approval is started false, exit 77, rule
  # run.approval-missing or run.approval-changed; a command exiting 77 is started true,
  # command_exit 77.
  #
  # Stream behavior: with --result, standard output and standard error are what they are without
  # it, byte for byte (the command's output, the review run prints for needs-approval, run's
  # diagnostics lines). The file is the only addition. Without --result nothing changes and no
  # file is written. --result only counts before the separator; after "--" it is the command's.
  #
  # File behavior: created the ordinary way (truncating what the path held, so a stale result
  # from an earlier run never survives a run that ends) and written whole before run exits, for
  # every ending run controls: refusals, the command's exit, a failed cleanup, a signal. There is
  # no separate path check. Run opens the destination first thing; a genuine failure to open it,
  # such as a missing directory, is an I/O error: exit 3, rule run.result-unwritable on standard
  # error, no file. Because the open is first, nothing has started when it fails.
  #
  # Stream wording: the exact rule IDs of an invocation refusal live in the result file. Standard
  # error keeps run's current human diagnostics (docs/CLI.md, ID-RUN-01/03), and standard output
  # keeps the schema-1 JSON refusal only where --json or ITOS_JSON=1 asks for it; neither stream
  # changes for --result.
  #
  # @smoke: the commit hook refuses @smoke beside @wip, so ID-RESULT-01 gets @smoke on the line above
  # its tags in the commit that removes its @wip (the new file's required smoke case).
  #
  # Step definitions (NEW): the placeholder <result> in a run's arguments is a path in a private
  # directory outside the checkout that the harness makes and removes; "the result file ..." steps
  # read it and parse the JSON strictly (unknown keys fail). Everything else reuses run.feature's
  # steps: the approval checkout, the local Engine API fixture, the fake devcontainer CLI.
  Background:
    Given policy inspection has isolated host state and a recording engine endpoint
    And inspection helper sentinels are installed

  # The caller's own case: needs-approval and a command that exits 77 look the same without the file.
  @wip @slice-107 @ID-RESULT-01 @local-engine-fixture @linux
  Scenario: A run that needs approval says it started nothing
    Given an approval checkout and isolated host state
    And run preflight has local approval condition "no host approval"
    When itos-container runs with "run --result <result> -- fixture-workload"
    Then it exits with code 77
    And the result file says started false, exit 77 and no command exit
    And the result file has exactly one problem, with rule "run.approval-missing" and exit 77, and a message and guidance
    And the devcontainer CLI was never called as "up" or "exec"
    And the run's standard output is "the review"
    And its error output says "run.approval-missing"

  @wip @slice-107 @ID-RESULT-02 @local-engine-fixture @linux
  Scenario: A command that exits 77 says it started and what it exited with
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec writes "out" to standard output, "err" to standard error and exits with 77
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --result <result> -- git status"
    Then it exits with code 77
    And the result file says started true, exit 77 and command exit 77
    And the result file has no problem
    And its standard output is exactly "out"
    And its error output says "err"
    And its error output does not say "run.approval"

  # Refusals before start, one per kind of exit run has of its own.
  @wip @slice-107 @ID-RESULT-03 @linux
  Scenario Outline: A refusal of the invocation says it started nothing, and keeps its streams
    When itos-container runs with "<arguments>" and the environment "ITOS_JSON=<inherited>"
    Then it exits with code 2
    And the result file says started false, exit 2 and no command exit
    And the result file has exactly one problem, with rule "<rule>" and exit 2, and a message and guidance
    And its error output says "<diagnostic>"
    And its standard output is <output>
    And the engine recorder has no connections

    Examples:
      | arguments                              | inherited | rule                 | diagnostic                              | output                       |
      | run --result <result> --                | 0         | run.command-required | requires a nonempty command after --    | empty                        |
      | run --result <result>                   | 0         | run.command-required | requires a nonempty command after --    | empty                        |
      | run --result <result> --json -- git     | 0         | run.json-unsupported | does not support wrapper JSON mode      | one run.json-unsupported JSON refusal |
      | run --result <result> -- git            | 1         | run.json-unsupported | does not support wrapper JSON mode      | one run.json-unsupported JSON refusal |
      | run --result <result> --tty -- git      | 0         | run.tty-unsupported  | run.tty-unsupported                     | empty                        |

  @wip @slice-107 @ID-RESULT-04 @local-engine-fixture @linux
  Scenario Outline: A run that refuses its approval says it started nothing
    Given an approval checkout and isolated host state
    And run preflight has local approval condition "<condition>"
    When itos-container runs with "run --result <result> -- fixture-workload"
    Then it exits with code <exit>
    And the result file says started false, exit <exit> and no command exit
    And the result file has exactly one problem, with rule "<rule>" and exit <exit>, and a message and guidance
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | condition                         | exit | rule                  |
      | truncated active approval         | 1    | run.approval-invalid  |
      | manifest image differs from A     | 77   | run.approval-changed  |
      | historical A with active B        | 77   | run.approval-changed  |

  # The CLI's own steps fail: nothing of the command ran, so started stays false.
  @wip @slice-107 @ID-RESULT-09 @local-engine-fixture @linux
  Scenario Outline: A failed up or check says it started nothing
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI <fault>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --result <result> -- git status"
    Then it exits with code 1
    And the result file says started false, exit 1 and no command exit
    And the result file has exactly one problem, with rule "<rule>" and exit 1, and a message and guidance
    And the command was never run

    Examples:
      | fault                                      | rule             |
      | fails its "up" with code 3 and says "boom" | run.up-failed    |
      | fails its check "exec" with code 1         | run.check-failed |

  # The command's own exit is passed through, and the file never changes what the streams hold.
  @wip @slice-107 @ID-RESULT-05 @local-engine-fixture @linux
  Scenario Outline: The command's exit is the file's command exit and the run's exit, and its output passes through
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI's command exec writes "out" to standard output, "err" to standard error and exits with <code>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --result <result> -- git status"
    Then it exits with code <code>
    And the result file says started true, exit <code> and command exit <code>
    And the result file has no problem
    And the result file is one line of JSON and its path held nothing else
    And its standard output is exactly "out"
    And its error output says "err"
    And the engine removed every container labeled with the run's label and no other

    Examples:
      | code |
      | 0    |
      | 1    |
      | 2    |
      | 75   |
      | 77   |
      | 126  |

  # After start a failed cleanup is run's own trouble, listed in problems; the command's exit is kept.
  @wip @slice-107 @ID-RESULT-06 @local-engine-fixture @linux
  Scenario Outline: A cleanup that fails after the command ran keeps the command's exit and reports its own
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists containers by label and fails to remove them
    And the devcontainer CLI's command exec exits with <command>
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --result <result> -- git status"
    Then it exits with code <exit>
    And the result file says started true, exit <exit> and command exit <command>
    And the result file has exactly one problem, with rule "run.cleanup-temporary" and exit 75, and a message and guidance

    Examples:
      | command | exit |
      | 0       | 75   |
      | 42      | 42   |

  # A signal: the command ran but its exit was not observed.
  @wip @slice-107 @ID-RESULT-07 @local-engine-fixture @linux
  Scenario: A run that is signalled says it started and no command exit
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And the devcontainer CLI succeeds
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --result <result> -- git status" and the command is signalled
    Then it exits with code 130
    And the result file says started true, exit 130 and no command exit
    And the result file has exactly one problem, with rule "run.cancelled" and exit 130, and a message and guidance

  # A stale file never survives: the run replaces it with its own result.
  @wip @slice-107 @ID-RESULT-08 @local-engine-fixture @linux
  Scenario: A result from an earlier run is replaced
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    And the result path holds an earlier run's result
    When itos-container runs with "run --result <result> -- git status"
    Then it exits with code 0
    And the result file says started true, exit 0 and command exit 0

  # A destination that cannot be opened is an I/O error, tied to that failure; the open is first,
  # so nothing has started.
  @wip @slice-107 @ID-RESULT-10 @local-engine-fixture @linux
  Scenario: A destination that cannot be opened is an I/O error and nothing starts
    Given an approval checkout and isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run --result <result>/missing/result.json -- git status"
    Then it exits with code 3
    And its error output says "run.result-unwritable"
    And no result file exists
    And the devcontainer CLI was never called as "up" or "exec"
    And the engine journal holds no list by label, no container creation and no removal
