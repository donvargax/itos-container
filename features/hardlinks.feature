@phase-1
Feature: Refuse checkout files that share writable host inodes
  A checkout-only mount can still expose an outside file through a hard link.
  Read-only file permissions do not protect an inode owned by the worker's UID:
  the worker can chmod it and write through either name. Inspection, approval
  and launch must refuse this layout without repairing the person's files.

  # Slice-104 turns the hard-link scan off by default. Authority: the person,
  # 2026-12-07, in the registry item slice-104: "I'm thinking even on doctor
  # the default should be no scan with also a warning ... how would doctor
  # know for which provider it's running?", then "yes let's do it, I want to
  # get runs on itos container happening sooner rather than later". Today
  # every pnpm-installed checkout is refused (HARDLINK-13's node_modules/.pnpm
  # row). This loosens a guard and adds none, so it needs no threat model
  # (docs/decisions/STANDING.md, "A threat model is needed only when a guard is
  # added"). Main already records the person's call at
  # docs/decisions/STANDING.md:62-69, which replaces the hard-link part of the
  # queue-audit line (:56-61), and makes the one-link line conditional, "When
  # the hard-link check is on" (:220-224). Those lines are this slice's
  # authority; this slice does not edit them. It answers the parked idea
  # p2-revisit-hard-link-rule.
  #
  # Rule. By default no command scans the checkout for shared inodes: not
  # doctor, not approve, not run. That means no recursive link scan in the
  # first inspection and none in any recheck (after engine inspection, after
  # consent, at registration, at intent publication, at create and at start).
  # With the check off, doctor.checkout.hardlink is never reported, an
  # unreadable subtree below the root is not refused by this scan, and
  # checkout.scan-cap is never printed, because nothing is scanned.
  # Everything else stays as it is: Pin, the root and .git identity checks in
  # the first inspection and in every recheck (a replaced root or .git is still
  # doctor.checkout.changed), the Git-layout refusals (.git symlink or file,
  # commondir, alternates), policy, manifest, credential inspection, and run's
  # separate startup socket walk (decision 0019). That socket walk reads the
  # whole checkout and still refuses what it cannot read, so the unreadable
  # rows below leave run out.
  #
  # The setting. One environment variable, ITOS_CONTAINER_HARDLINK_CHECK,
  # turns the check on when its value is exactly "on". Unset, empty or any
  # other value ("off", "ON", "1", "yes") leaves it off. No value is refused:
  # a misspelt value still prints the off line below, so it shows. Whoever
  # launches a run sets it for that run. A person sets it for a project by
  # setting it in the environment they launch that project's commands from.
  # itos-container knows nothing about providers: whoever launches a run on an
  # untrusted provider turns the check on. The variable follows docs/CLI.md's
  # ITOS_CONTAINER_ naming rule. Only cmd reads it, once per invocation, and
  # passes the value to the two checkout pins that scan: the readiness disk
  # Checkout that approvalServices builds for doctor, approve and run
  # (cmd/itos-container/main.go:325), and the session store's Checkout
  # (main.go:221), which serves run's later rechecks. The third pin,
  # credentialInspection's (main.go:371, doctor --credentials-only), only
  # calls Pin and PinnedIdentity and never scans, so it does not take the
  # value and stays as it is. The disk Checkout gains a field
  # HardLinkCheckOff bool: its zero value keeps today's scan, so existing
  # adapter tests stay as they are, and cmd sets it true unless the variable
  # is exactly "on". No domain or port reads the environment, and the
  # variable never reaches the worker.
  #
  # How the domain learns the check is off, as slice-76 did for ScanCaps: a
  # new optional port interface beside ScanCapReporter,
  #   type HardLinkCheckReporter interface{ HardLinkCheckOff() bool }
  # served by the disk Checkout (its field), the porttest fake (a field of its
  # own, default on) and budget.go's boundedCheckout, which reads it through
  # the same gate and call budget as ScanCaps and reports false once the
  # budget has ended the inspection. A Checkout that does not implement it is
  # treated as on. The readiness domain reads it in the same deferred block
  # that reads ScanCaps and sets the Result's off record and ScanRoot from it.
  # So an inspection the budget ended prints no off line, as it prints no
  # scan-cap line. It is not a policy key, because a
  # new key needs a new policy version (docs/CONFIG.md rule 7) and
  # itos-container.yaml sits in the checkout the workload writes. It is not a
  # flag, because doctor, approve and run must agree, and one variable reaches
  # all three. It does not enter the approval fingerprint, the approval record
  # or the session record. Turning it on or off needs no new approval, just
  # as link counts are not settings.
  #
  # With the check on, doctor, approve and run scan and refuse a shared inode
  # exactly as main does when this lands: the same budgets, warnings, rechecks,
  # problems, exit codes and text. T-122 (in progress) may remove the scan's
  # hard ceilings first; this slice neither depends on that nor changes it.
  #
  # Output. When the check is off, ordinary doctor and run each print exactly
  # one line on stderr, in plain and JSON modes, through the CLI's Line
  # (prefix "itos-container: "):
  #   itos-container: warning checkout.hardlink-check-off "<root>": the hard-link check is off, so a checkout file may share its inode with a file outside the checkout; set ITOS_CONTAINER_HARDLINK_CHECK=on to refuse such files
  # <root> is the selected checkout root as checkout.scan-cap shows it, quoted
  # as Go's %q quotes it. One formatter in the readiness port, beside the
  # scan-cap formatter, builds the line. The readiness Result records that the
  # check was off at the returns where it copies the scan-cap record: every
  # return after a successful Pin, whatever the outcome, unless the budget
  # ended the inspection (see above). A failed Pin prints none.
  # - doctor prints it for its one ordinary inspection. File-only modes
  #   (--policy-only, --manifest-only, --credentials-only) print none.
  # - run prints it at the point where it prints checkout.scan-cap: as soon as
  #   its preflight readiness inspection returns, before any other line run
  #   writes. If run ends before that inspection returns, it prints none. The
  #   session engine's later rechecks print nothing.
  # - approve prints none. The item names doctor and run, and the person
  #   already sees the line from doctor before approving.
  # With the check on, no command prints it. The line leaves JSON stdout, the
  # fingerprint, approvals and exit codes unchanged.
  #
  # Tests below the features. Shared Checkout contract cases run against the
  # porttest fake and the disk adapter. With the check off, Inspect and
  # Unchanged admit a checkout holding a multiply linked file and an
  # unreadable subdirectory, report no caps, and still refuse a replaced root
  # or .git and a .git layout refusal. With it on, the existing cases hold
  # unchanged. Disk adapter tests show that with the check off no directory
  # below the root is enumerated, for example with an injected readDir that
  # fails if called. Domain tests cover the off record on each return path.
  # Formatter tests cover the line's text and quoting. cmd tests cover the
  # variable's values: "on" turns it on, and unset, "", "off", "ON" and "1"
  # leave it off. No dependency, policy key, flag or production test switch.
  #
  # Steps reused unchanged (hardlink_steps_test.go, hardlink_fixture_test.go,
  # hardlink_scancap_test.go, approval_steps_test.go): "an approval checkout and
  # isolated host state", "a local owned foreground Engine API fixture", "a
  # seeded matching approval at generation", "the hard-link fixture links
  # ... to an ... name with mode ...", "an independent hard-link fixture file
  # at ... with mode ...", "the hard-link fixture puts ... at the bottom of a
  # directory chain past the depth budget", "the hard-link fixture files are
  # checkpointed", "the hard-link fixture invokes ... with valid arguments",
  # "... runs and the hard-link fixture performs ... before releasing its
  # image response" (it checkpoints again after its edit), "the hard-link
  # action reached the image barrier before installing the shared inode",
  # "the hard-link observations prove the two names shared an inode before
  # invocation", "the hard-link observations retain the original checkout and
  # Git directory identities" and "the hard-link checkout is unchanged".
  #
  # New steps:
  # - "the hard-link check environment setting is "<setting>"": stores the
  #   setting on the world. The literal "unset" stores nothing, so
  #   ITOS_CONTAINER_HARDLINK_CHECK stays absent, as w.env() leaves it today.
  #   Any other text, "" included, makes w.env(), the environment every
  #   command runs in, set ITOS_CONTAINER_HARDLINK_CHECK to exactly that text
  #   after it drops the caller's ITOS_CONTAINER_ variables. Every product
  #   invocation that builds its environment from w.env() carries it:
  #   runPreflightProcess, startRun, runWith, runDoctor, the terminal approve
  #   route and HARDLINK-09's native run. It asserts nothing.
  # - "the hard-link command is admitted apart from the hard-link-check-off
  #   warning, with the original matching approval": on a copy of the recorded
  #   result, drop every stderr line that begins with "itos-container: warning
  #   checkout.hardlink-check-off ", with its line ending. Then apply
  #   hardlinkAdmitted as hardlinkOtherwiseAdmitted does (doctor: doctorReady,
  #   approvalCandidate, approvalStatus("matching"); approve: approvalSuccess;
  #   run: localOfflineSuccess, whose stderr must then be empty), with
  #   approvalRecordUnchanged. It does not drop scan-cap lines. The recorded
  #   result is not changed.
  # - "the hard-link command printed (exactly one|no) hard-link-check-off
  #   warning": "exactly one" means stderr holds exactly one line containing
  #   "hardlink-check-off", equal to "itos-container: warning
  #   checkout.hardlink-check-off " + strconv.Quote(the checkout root) + ": the
  #   hard-link check is off, so a checkout file may share its inode with a
  #   file outside the checkout; set ITOS_CONTAINER_HARDLINK_CHECK=on to refuse
  #   such files". "no" means no stderr line contains "hardlink-check-off".
  # - "the hard-link command printed no scan-cap warning": no stderr line
  #   contains "scan-cap".
  #
  # The scenarios that keep the check on. Live scenarios change only in a feat
  # or fix commit (itos.yaml, scenario-moves), so this spec leaves them as they
  # are. The feat commit that makes HARDLINK-19 to 21 live also:
  # - adds "And the hard-link check environment setting is "on"" as the line
  #   right after the first Given of every other live scenario in this file:
  #   HARDLINK-01 to 09 and 12 to 18. Their steps and assertions stay as they
  #   are, so each proves that "on" keeps today's scan, refusals and warnings;
  # - adds "And the hard-link command printed no hard-link-check-off warning"
  #   as HARDLINK-16's last Then, so "on" also shows that doctor and run print
  #   no off line (run's row no longer shows it through localOfflineSuccess,
  #   which tolerates the line under the rule below);
  # - amends the feature description above and the slice-20, slice-67 and
  #   slice-76 comment blocks to say they describe the check when it is on;
  # - adds a section "Off by default since slice-104" to decision 0013, after
  #   "Caps warn since slice-76", with this rule, the setting and the line. It
  #   names arc42's checkout-port paragraph (Building-block view) and
  #   ordinary-doctor paragraph (Runtime view), which it amends to say the scan
  #   runs only when the check is on;
  # - amends docs/charter.md's queue-audit sentences on the hard-link refusal
  #   and its revisit, and the slice-67 threat model and accepted-risk lines,
  #   to say they apply when the check is on, off by default since slice-104
  #   (the person, 2026-12-07);
  # - amends docs/CLI.md's hard-link paragraph to say the scan runs only with
  #   ITOS_CONTAINER_HARDLINK_CHECK=on, and adds the off line and its meaning
  #   beside checkout.scan-cap, and the variable beside the ITOS_CONTAINER_
  #   naming rule;
  # - leaves docs/decisions/STANDING.md unchanged: main already records the
  #   call at :62-69 and the conditional one-link line at :220-224, and a
  #   standing line is the person's to change (:8). AGENTS.md has no hard-link
  #   line today; if one is there when the feat commit is made, keep it in line.
  #
  # Other files' stderr checks. With the check off by default, every ordinary
  # doctor and every run whose preflight readiness inspection returns prints
  # the off line, so a step that compares a whole stderr would turn red. The
  # same feat commit adds one shared helper in features/ and routes those
  # comparisons through it. The rule: before comparing, remove the off line
  # if it is present. A line counts as the off line only when it is matched in
  # full: "itos-container: warning checkout.hardlink-check-off ", then a Go
  # quoted root that strconv.Unquote accepts, then ": the hard-link check is
  # off, so a checkout file may share its inode with a file outside the
  # checkout; set ITOS_CONTAINER_HARDLINK_CHECK=on to refuse such files" and
  # its line ending. Two or more such lines fail the step. A line that differs
  # in any other way stays, so the comparison still fails on it. The helper
  # does not require the line, so these steps assert nothing new; HARDLINK-19
  # to 21 own its presence and exact root. The comparisons it applies to:
  # - localOfflineSuccess (offline_local_engine_test.go:344), behind "run
  #   completes the inspected owned foreground worker with exit zero"
  #   (APPROVAL-26, EGRESS-03, RUN-06, RUN-07, RUN-20 and the others that use
  #   it), and hardlinkAdmitted's run case through it;
  # - runThreeCompletions (offline_local_engine_test.go:448), per result;
  # - egressRunCompleted (egress_local_assertions_test.go:183);
  # - the three foreground recovery steps (foreground_recovery_test.go:73, 79
  #   and 86): the prefix check against recoveryTailErr and the exact and
  #   empty checks;
  # - the plain and TTY terminal steps (run_terminal_local_linux_test.go:120
  #   and 131) and the native raw-stream step
  #   (run_terminal_native_linux_test.go:115, engine tier, CI only);
  # - runProblem (run_preflight_process_test.go:176), behind "run reports
  #   preflight problem ..." and the hard-link and control-state steps that
  #   call it. It runs its Contains checks for "itos-container:", the rule,
  #   the subject and the cause words on the stderr with the off line
  #   removed. Otherwise the off line alone, which holds "itos-container:",
  #   the quoted checkout root, "checkout" and "use" (in "refuse"), would meet
  #   the subject check of RUN-08's ".git is a symlink" row and RUN-12's two
  #   checkout rows, and both cause words of doctor.checkout.path;
  # - the Codex run gate step (harness_home_codex_steps_test.go:522), whose
  #   gate refusal comes after Pin (readiness domain inspect.go), so its
  #   stderr must equal the gate line once the off line is removed;
  # - TestCredentialRunRefusalsWithoutEngine (credential_run_local_test.go:82),
  #   a Go test whose missing manifest is refused after a successful Pin, so
  #   its stderr must equal the diagnostic once the off line is removed.
  # The same applies to any other whole-stderr check on doctor or run output,
  # exact or strings.Contains, that the off line could satisfy or break: it
  # runs on the stderr with the off line removed, and still does not require
  # the line.
  # These stay as they are, because their command prints no off line:
  # recoveryHelp (recovery_local_steps_test.go:208) and recoveryJSONFormats
  # (recovery_json_steps_test.go:69) run status and stop, which never pin the
  # checkout through readiness; "its error output is exactly:"
  # (policy_steps_test.go:77) is used only with doctor --policy-only; the
  # run-exit and socket probes (run_exit_steps_test.go, sockets_harness_test.go)
  # assemble their own services in-process; HARDLINK-09's native check
  # (hardlink_native_test.go:259) runs with the setting "on". Doctor's
  # assertions read the JSON on stdout (doctorJSON, doctorReady,
  # doctorProblem) or look for one rule's line among stderr's lines
  # (approvalProblem, the control-state path check), so an extra stderr line
  # leaves them as they are, in plain mode too. If the feat commit finds any
  # other whole-stderr check that the off line turns red or lets pass on its
  # own, it routes that one through the same helper and names it in the
  # commit body. No assertion changes in any other way, and no other live
  # scenario changes.
  #
  # Red-first handoff. The implementer may commit freely in its own workspace;
  # the host makes the landing commits. All three new scenarios are
  # @local-engine-fixture and @linux, with no @engine, so their red and green
  # runs are local on Linux. Commit the new step definitions red in a test
  # commit while 19 to 21 stay @wip.
  #
  # How @wip is lifted. The harness has no flag or variable that runs a @wip
  # scenario locally: features_test.go excludes every @wip scenario from
  # ordinary and -scenarios runs, and a selection with nothing left skips
  # TestFeatures, which go test reports as ok. ITOS_CONTAINER_RED_SCENARIOS
  # is read only in a CI workflow_dispatch. So, as AGENTS.md says, remove the
  # "@wip " tag by hand, in the working tree only, from the tag lines of 19, 20
  # and 21. Run the Done when commands below, then put the tag back before
  # committing, so the test commit still carries @wip. The feat commit removes
  # @wip from 19, 20 and 21 for good: itos's Scenarios footer accepts only
  # live scenarios. In the landed state none of the three carries @wip.
  #
  # Done when. These are judged on the landed tree, where 19 to 21 are live:
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-HARDLINK-19)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-HARDLINK-20)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-HARDLINK-21)$'
  # On the base tree each fails because its ID matches no scenario (the
  # harness's no-match error). On the red test commit, with @wip removed by
  # hand as above, each fails at a behavior assertion, never in setup or at
  # an undefined step:
  # - 19 at "the hard-link command is admitted apart from ...": every row
  #   refuses with doctor.checkout.hardlink, exit 1, whatever the setting,
  #   because today the scan always runs;
  # - 20's linked-file rows at "the hard-link command is admitted apart from
  #   ...": refused with doctor.checkout.hardlink, exit 1, past the depth cap.
  #   Its unreadable rows fail at the same step, refused with
  #   doctor.checkout.unavailable, exit 3;
  # - 21 at "the hard-link command is admitted apart from ...": the recheck
  #   after engine inspection refuses with doctor.checkout.changed, exit 1.
  # On the feat commit all three pass, and against a tree that still carries
  # @wip they only skip, which is not evidence.

  # Rows vary the setting's value as well as the layout: only exactly "on"
  # turns the check on, so every row here is admitted. A pnpm store is the
  # layout that is refused today.
  @wip @slice-104 @ID-HARDLINK-19 @linux @local-engine-fixture
  Scenario Outline: By default no command refuses a shared checkout inode, and doctor and run say the check is off
    Given an approval checkout and isolated host state
    And the hard-link check environment setting is "<setting>"
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture links "<path>" to an "outside" name with mode "<mode>"
    And the hard-link fixture files are checkpointed
    When the hard-link fixture invokes "<command>" with valid arguments
    Then the hard-link command is admitted apart from the hard-link-check-off warning, with the original matching approval
    And the hard-link command printed <warning> hard-link-check-off warning
    And the hard-link observations prove the two names shared an inode before invocation
    And the hard-link checkout is unchanged

    Examples:
      | command | path                                                             | mode | setting | warning     |
      | doctor  | src/file.txt                                                     | 0600 | unset   | exactly one |
      | approve | src/file.txt                                                     | 0600 | unset   | no          |
      | run     | src/file.txt                                                     | 0600 | unset   | exactly one |
      | doctor  | node_modules/.pnpm/left-pad@1.3.0/node_modules/left-pad/index.js | 0444 | unset   | exactly one |
      | approve | node_modules/.pnpm/left-pad@1.3.0/node_modules/left-pad/index.js | 0444 | unset   | no          |
      | run     | node_modules/.pnpm/left-pad@1.3.0/node_modules/left-pad/index.js | 0444 | unset   | exactly one |
      | doctor  | src/file.txt                                                     | 0600 | off     | exactly one |
      | doctor  | src/file.txt                                                     | 0600 | ON      | exactly one |
      | run     | src/file.txt                                                     | 0600 | 1       | exactly one |
      | run     | src/file.txt                                                     | 0600 |         | exactly one |

  # Off means no scan at all, not a scan that ignores what it finds: a link
  # past the depth cap and an unreadable directory are neither refused nor
  # counted, so no scan-cap warning appears. Run is left out of the unreadable
  # row because its startup socket walk (decision 0019) still refuses what it
  # cannot read; this slice does not change that walk.
  @wip @slice-104 @ID-HARDLINK-20 @linux @local-engine-fixture
  Scenario Outline: With the check off the checkout is not scanned, so nothing past the caps or unreadable stops the command
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture puts "<entry>" at the bottom of a directory chain past the depth budget
    And the hard-link fixture files are checkpointed
    When the hard-link fixture invokes "<command>" with valid arguments
    Then the hard-link command is admitted apart from the hard-link-check-off warning, with the original matching approval
    And the hard-link command printed <warning> hard-link-check-off warning
    And the hard-link command printed no scan-cap warning
    And the hard-link checkout is unchanged

    Examples:
      | command | entry                   | warning     |
      | doctor  | a file linked outside   | exactly one |
      | approve | a file linked outside   | no          |
      | run     | a file linked outside   | exactly one |
      | doctor  | an unreadable directory | exactly one |
      | approve | an unreadable directory | no          |

  # The rechecks skip the scan too. The alias added at the image barrier
  # leaves the root and .git identities unchanged, so the recheck after engine
  # inspection admits it. Run's later rechecks (registration, intent
  # publication, create and start) see the same alias and admit it as well.
  @wip @slice-104 @ID-HARDLINK-21 @linux @local-engine-fixture
  Scenario Outline: With the check off a link added during the command does not refuse it at a recheck
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And an independent hard-link fixture file at "src/file.txt" with mode "0600"
    And the hard-link fixture files are checkpointed
    When "<command>" runs and the hard-link fixture performs "<edit>" before releasing its image response
    Then the hard-link command is admitted apart from the hard-link-check-off warning, with the original matching approval
    And the hard-link action reached the image barrier before installing the shared inode
    And the hard-link command printed exactly one hard-link-check-off warning
    And the hard-link observations retain the original checkout and Git directory identities
    And the hard-link checkout is unchanged

    Examples:
      | command | edit                      |
      | doctor  | add alias                 |
      | doctor  | replace with linked inode |
      | run     | add alias                 |
      | run     | replace with linked inode |

  # Authorities: slice-20's registry rationale, docs/charter.md, the pilot's
  # checkout-only mount boundary and AC-04/05/07/25, and architecture.md, Slices.
  # Extend shared readiness domain/port/disk contracts, consumed by the existing
  # doctor, approve and run slices and session launch validation. Recovery keeps
  # decision 0012's independence from mutable checkout contents. No slice imports
  # another; cmd assembles adapters. Domain tests use I/O-free porttest fakes and
  # the same contracts as adapters. Reuse Go's pinned standard-library filesystem
  # APIs and the already pinned golang.org/x/sys v0.48.0 for unavailable calls.
  # No new dependency, Git subprocess, custom parser, or production test switch.
  # OS is an input value; preserve the existing exact-package import allowlists.

  # Decision: refuse, never automatically copy, unlink, chmod or chown. Every
  # regular file below the selected checkout, including hidden, ignored and
  # untracked paths, must have exactly one filesystem link at admission, except
  # below its own top-level .git/objects (decision 0013, slice-67 section).
  # Conservatively refuse every other file even when all known names are inside
  # the checkout: a list of local aliases does not prove there is no outside
  # name. Directory link counts are not regular-file link counts. A read-only
  # regular file with one link is allowed; an independently copied/reflinked
  # inode is allowed. This spec requires no particular copy/reflink mechanism.
  # Inspect metadata through the pinned checkout without following symlinks or
  # reading linked file contents to decide sharing. Existing symlink, policy,
  # manifest and Git-layout rules remain in force. Never consult Git's tracked
  # files or ignore rules to prune the inspection. An unreadable subtree or
  # unavailable link-count observation cannot be treated as safe.
  #
  # A pre-existing multiple link reports doctor.checkout.hardlink, exit 1,
  # with the checkout root as its safe path subject. Explain hard links and
  # direct the person to prepare an independent checkout without shared file
  # inodes; do not suggest approval or chmod as a fix. Ordinary doctor/approve
  # preserve the schema-1 problem envelope; run preserves the same prerequisite
  # diagnostic on stderr and empty stdout. An unreadable subtree uses existing
  # doctor.checkout.unavailable, exit 3. Both refuse before engine connections
  # and before consent, snapshot publication, registration or worker creation.
  # File-only doctor modes retain their existing scope and make no layout claim.
  #
  # Approval never caches layout safety. Recheck on each invocation, after a
  # consent wait, after engine inspection and at the existing launch validation
  # boundaries before create/start. A link introduced while inspection is paused
  # is doctor.checkout.changed, exit 1; after review it is approve.changed, exit 1.
  # A late unsafe layout after durable ownership uses run.ownership-refused,
  # exit 1, never starts the worker, and still cleans only its owned resources.
  # Source bytes/link counts do not enter the approval fingerprint; replacing a
  # shared file with an independent copy does not by itself need new approval.
  #
  # This preserves independent host inodes for an admitted worker under the
  # pilot's trusted-host assumption and the sole checkout mount. Hard links the
  # worker creates wholly inside that mount cannot acquire an outside inode.
  # They do not block cleanup, even though a later run conservatively refuses
  # the resulting multiply linked layout. No continuous host-filesystem monitor
  # or protection from a trusted host deliberately adding outside aliases to a
  # running worker is claimed. Overlapping workers and binding the actual mount
  # to the validated root remain slice-16/slice-17's separate requirements.

  # Enumeration is bounded even when every inode is independent, but the bounds
  # only warn since slice-76 (see below). Each full scan, including Unchanged
  # rechecks, reads batches of at most 128 entries and shares a 100,000-entry
  # allowance and a 10-second monotonic deadline across the whole tree. Count
  # every returned entry, including symlinks and directories. The root is depth
  # zero; descendants beyond directory depth 64 pass the depth cap. Check time
  # between filesystem operations; this does not promise to interrupt a blocked
  # kernel filesystem call. No detached scanner may outlive a refusal.
  # Passing a cap prints a warning and the scan goes on to the end: initial
  # inspection and revalidation still refuse an unreadable directory
  # (doctor.checkout.unavailable, exit 3), a replaced one and a shared inode.
  # Never prune or accept a partial scan.
  # Reuse pinned Go standard-library directory batching and monotonic time;
  # no library, subprocess, user-configurable limit or production test switch.
  # Adapter tests exercise exact entry/depth boundaries, cumulative accounting,
  # bounded reads and deterministic elapsed-time exhaustion without sleeps.

  # Fixture and step handoff:
  # Reuse doctor/approval checkout creation, the independent approval oracle,
  # seeded approval state, local owned foreground API, helper sentinels, generic
  # CLI invocation, doctor/approval problem assertions and terminal refusal.
  # Those steps exist in doctor_steps_test.go, approval_steps_test.go,
  # run_preflight_steps_test.go and steps_test.go. All phrases containing
  # "hard-link" below are NEW, including actions/assertions, not undefined-step
  # evidence. The late-start and native assertions are new too.
  #
  # Every fixture lives below one disposable parent on one filesystem, with
  # private HOME/XDG state and a non-root effective UID. "outside" creates a
  # second name under a sibling source directory that is never mounted; "inside"
  # creates a second name elsewhere inside the checkout. Use real os.Link, not
  # synthetic stat results. Preserve existing policy/manifest/config bytes; create
  # other named files with synthetic data. The loose object and pack paths model
  # a local clone's shared storage directly, without running Git. An "ignored"
  # path also gets an ordinary .gitignore entry. Set the requested mode before
  # linking. Record device/inode/link counts for both names and root/.git identity
  # independently; Givens only prepare/capture, Thens check those observations.
  #
  # The hard-link checkpoint records bytes, modes, owners, device/inode/link
  # counts, mtime and all entries in checkout/outside/host state, excluding API
  # journals and atime. Record again after intentional fixture changes before
  # resuming a paused child. Assertions distinguish those changes from product
  # effects and catch new files, repairs or lost links. They never reset an
  # outside sentinel or discard an earlier process result. Never follow symlinks
  # or open special files to snapshot them. Helper markers stay absent.
  #
  # The unreadable-subtree Given writes .slice-20-closed/nested/file, links it
  # outside, captures its known entries, then makes .slice-20-closed mode 0000.
  # Its new action/checkpoint must not use doctorTree/runTree's recursive read of
  # that subtree, which would fail in setup. Observe the inaccessible directory's
  # metadata and the outside alias; restore access only after recording the
  # product result and directory mode, then inspect its known contents. Invoke
  # doctor --json, approve --json --fingerprint <independent exact fingerprint>,
  # or run -- /bin/true as named. Use the successful local foreground API for run.
  #
  # Local run actions use startRun/runPreflightProcess so the API knows the child
  # PID and literal argv, not runDoctor alone. A hard-link checkpoint initializes
  # that run fixture when needed. Barriers wait for the response/prompt OR process
  # exit with a finite deadline and always retain early exits for Then. No sleeps
  # as synchronization and no product injection flags. Local API fixtures have
  # no connection to Docker and never execute the supplied workload.

  @slice-20 @ID-HARDLINK-01 @linux @local-engine-fixture
  Scenario Outline: Doctor refuses multiply linked files anywhere under the checkout
    Given a doctor checkout
    And a local Engine API fixture
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And the hard-link fixture links "<path>" to an "<alias>" name with mode "<mode>"
    And the hard-link fixture files are checkpointed
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.checkout.hardlink" with exit 1
    And the hard-link diagnostic names the checkout and explains independent file inodes
    And the hard-link observations prove the two names shared an inode before invocation
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And no executable marker was created
    And the hard-link fixture trees and link relationships are unchanged

    Examples:
      | path                                                                 | alias   | mode |
      | src/file.txt                                                         | outside | 0600 |
      | untracked/deep/file.txt                                              | outside | 0600 |
      | ignored/deep/cache                                                   | outside | 0600 |
      | .hidden/deep/file                                                    | outside | 0600 |
      | .git/HEAD                                                            | outside | 0600 |
      | .git/config                                                          | outside | 0600 |
      | itos-container.yaml                                                  | outside | 0600 |
      | .devcontainer/devcontainer.json                                      | outside | 0600 |
      | src/file.txt                                                         | inside  | 0600 |

  # Slice-67 narrows the one-link rule above (decision 0013, slice-67 section).
  # Authorities: the person's "Slice-67 threat model, approved 2026-12-01" and
  # "Slice-67 accepted risks" in docs/charter.md (commit d92a93e), and the queue
  # audit line in docs/decisions/STANDING.md. The outsider is the hostile
  # workload; the person, their machine and their tools are trusted.
  #
  # Rule. A regular file skips the one-link check only when the scan reached it
  # by its own descent from the pinned checkout root: a directory entry named
  # exactly ".git" at depth 1, then a directory entry named exactly "objects" at
  # depth 2, then any directories below. Names compare as exact bytes, case
  # included. Never match a path string, a name at another depth, a symlink
  # target, Git configuration or environment (GIT_DIR, GIT_OBJECT_DIRECTORY), or
  # any other "objects" directory. So these still refuse: every other file in
  # .git (HEAD, config, packed-refs, refs, hooks, info, modules/*/objects), a
  # nested repository's .git/objects, an "objects" directory outside .git,
  # ".git/objects.old", and host tools' shared stores such as pnpm's
  # node_modules/.pnpm. Every other regular file keeps exactly one link. File
  # mode never changes the outcome; rows vary 0444, 0600, 0644 and 0700 only to
  # show that, and the fixture sets each mode before linking.
  #
  # Only the link-count decision is skipped. Inside .git/objects the scan still
  # pins and descends every directory with its identity check, counts every
  # entry against the 100,000-entry and depth-64 caps and the 10-second
  # deadline (passing one warns; see slice-76 below), never follows symlinks,
  # and refuses an unreadable subtree as doctor.checkout.unavailable, exit 3.
  # The order is unchanged: the Git-layout
  # check runs before any link scan, so a .git symlink (doctor.checkout.path),
  # a .git file (linked worktree or gitdir pointer), commondir,
  # objects/info/alternates and objects/info/http-alternates
  # (doctor.checkout.layout, exit 1) all refuse first. The exemption therefore
  # only ever applies below a real embedded .git directory. Run's separate
  # startup socket scan (decision 0019) is untouched. The same rule holds for
  # initial inspection and for every Unchanged recheck: after engine inspection,
  # after consent, and at create and start. Problem names, exit codes, subjects
  # and the text in internal/engine/readiness/port/diagnostic.go are unchanged.
  #
  # Accepted for now (the person, 2026-12-01): the workload can chmod and
  # rewrite a loose object or pack file (.pack, .idx, .rev, .bitmap, .keep,
  # info/packs) that another clone shares; two workers on clones sharing
  # objects are both admitted; links a worker makes inside .git/objects no
  # longer refuse the next run. Submodule stores under .git/modules/*/objects
  # still refuse; that is a limit, not a risk.
  #
  # Shape. Keep the rule in the shared readiness engine: a pure predicate over
  # the scan's descent, in the port (no I/O, existing import allowlist), used by
  # the disk adapter's fileScan and by the porttest Checkout fake, whose
  # LinkCounts keys are checkout-relative paths. Shared contract cases run
  # against both. Adapter tests with real os.Link cover each boundary: exempt at
  # .git/objects/<file> and deeper; refused at .git/<file>, .git/objects.old,
  # a root-level objects/, an "objects" directory at depth 2 under a parent
  # other than .git (vendor/objects), src/.git/objects and
  # .git/modules/x/objects. No new
  # dependency, Git subprocess, setting or production test switch.
  #
  # Steps reused unchanged (features/hardlink_steps_test.go,
  # hardlink_fixture_test.go, hardlink_budget_test.go, approval_steps_test.go):
  # "an approval checkout and isolated host state" starts the local Engine API
  # fixture that serves doctor's and approve's engine inspection, so no other
  # engine Given is needed; "a local owned foreground Engine API fixture" is
  # added only where a run row exists. "The hard-link fixture invokes ... with
  # valid arguments" is hardlinkInvoke's exact argv: doctor --json; approve
  # --json --fingerprint <the fingerprint the approval oracle calculated
  # independently in "an approval checkout">, without a terminal (offline
  # version-1 settings, so the fingerprint route applies); run -- /bin/true,
  # which the local fixtures never execute. The HARDLINK-03 and HARDLINK-07
  # When and Then steps are reused as they are.
  #
  # Checkpoint. "The hard-link fixture files are checkpointed" records every
  # entry under the disposable parent (checkout, outside names, host state),
  # except an unreadable fixture directory, with bytes, mode, UID, GID, device,
  # inode, link count and mtime; never atime, never through a symlink. An action
  # that changes the fixture on purpose while the product waits at a barrier
  # (HARDLINK-07 and 14) checkpoints again right after its edit and before
  # releasing the product, so "the hard-link fixture trees and link
  # relationships are unchanged" compares the whole parent with that post-edit
  # record: any product write, repair, new entry or lost link fails it. The
  # two-inspection actions (HARDLINK-03, 13 and 15) do not checkpoint again;
  # their Thens check only what the intended edit cannot touch: host state
  # ("the hard-link fixture host state is unchanged", the host subtree against
  # the checkpoint), the outside alias now at one link, and the listed pairs.
  #
  # New steps:
  # - "the hard-link fixture gives each of these checkout files a second name:"
  #   For each row in order: if <path> (checkout-relative) is absent, write
  #   "slice-67 synthetic <path>\n" through writeManifestFixture, which creates
  #   missing parent directories with mode 0700; chmod it to <mode> (octal);
  #   then os.Link it to its second name. "outside clone" means
  #   <disposable parent>/slice-67-clone/<path>, never mounted; any other value
  #   is a checkout-relative path. Missing parents of the second name are made
  #   0700; an existing second name is a setup error. Record both names with
  #   hardlinkObserve after linking, apart from the single h.path/h.alias pair
  #   so the existing single-link steps work beside it.
  # - "the hard-link command is admitted with the original matching approval":
  #   doctor: doctorReady (ok true, inspection.ready true, no problems, exit 0),
  #   approvalStatus("matching") and approvalCandidate(), as HARDLINK-03's
  #   second inspection checks; approve: approvalSuccess (exit 0, no "y/N" on
  #   stdout or stderr, status matching, candidate equal to the oracle's
  #   fingerprint); run: localOfflineSuccess (exit 0, empty stdout and stderr,
  #   the owned worker created, started and removed with its absence recorded,
  #   only its own anchor volume, no unowned engine effect, no helper marker).
  #   For all three, approvalRecordUnchanged: active approval bytes and
  #   generation are unchanged.
  # - "the hard-link observations prove every listed pair shared one inode
  #   before invocation": each row's two names had the same device and inode
  #   and a link count of 2 when recorded, and hardlinkIdentity still holds.
  # - "the hard-link checkout and outside clone are unchanged": hardlinkTree of
  #   the checkout and of <parent>/slice-67-clone equals the checkpoint's
  #   entries under those two roots, entry for entry, in every recorded field.
  #   Host state is left out on purpose: an admitted run adds protected
  #   records, which the admitted step judges.
  # - "the shared object-store names are unchanged": each listed name, both
  #   sides, has its recorded bytes, mode, UID, GID, device, inode and mtime,
  #   still a link count of 2, and the two names still share one inode.
  # - "the hard-link fixture adds the "<entry>" below the shared object store",
  #   before the checkpoint. "unreadable subtree": write
  #   .git/objects/slice-67-closed/nested/file (one link, synthetic bytes,
  #   0600, parents 0700), record its known entries, set it as the closed
  #   directory, register a cleanup that restores 0700, then chmod
  #   .git/objects/slice-67-closed to 0000, as hardlinkHidden does.
  #   "directory chain past the depth budget": make .git/objects/slice-67-budget
  #   (depth 3) and 62 nested "d" directories below it, each 0700 and empty, so
  #   the deepest is at depth 65 with the root at depth 0. "objects/info/
  #   alternates file": write .git/objects/info/alternates with
  #   "../../outside\n", mode 0600, DOCTOR-06's bytes.
  # - "doctor inspects the hard-link checkout, the fixture removes the
  #   "<entry>" it added below the shared object store, and doctor inspects
  #   again": two inspections, each "doctor --json" started through
  #   runPreflightProcess (startRun and finishRun), as hardlinkInvoke starts
  #   doctor for HARDLINK-02. Never call runDoctor here: its first call walks
  #   the whole fixture with doctorTree, which fails with EACCES on the 0000
  #   directory before the product runs. startRun reads only the approval
  #   directory. Around each call take the engine listener's connection count
  #   and journal length before and after, as hardlinkTwoDoctors does. Between
  #   the two inspections restore 0700 on the closed directory when there is
  #   one, then remove exactly the added entry (slice-67-closed or
  #   slice-67-budget with everything below it, or the alternates file) and
  #   clear the closed directory. Results, connections and journals go in the
  #   same fields (h.results, h.connections, h.journals), so the existing
  #   "first", "second" and "only the second" steps read them.
  #
  # Retiring the superseded rows. Live scenarios change only in a feat or fix
  # commit (itos.yaml, scenario-moves), so this spec leaves them as they are.
  # The feat commit that makes HARDLINK-12 to 15 live also:
  # - deletes HARDLINK-01's three .git/objects rows (loose 0444, loose 0600,
  #   pack 0444), which HARDLINK-12 now admits;
  # - changes HARDLINK-03's Given path to "src/file.txt" with mode "0444",
  #   keeping its read-only, two-inspection smoke check;
  # - deletes HARDLINK-06's .git/objects row;
  # - deletes HARDLINK-09's .git/objects row and keeps its src/file.txt row.
  #   No native admit row replaces it: admission is the same readiness scan the
  #   local rows run, and a native write through a shared object would only
  #   demonstrate accepted risk (a);
  # - amends the decision comment above HARDLINK-01 ("recursively including
  #   .git"), arc42's checkout-port paragraph in the Building-block view ("one
  #   filesystem link per regular file, including Git") and its ordinary-doctor
  #   paragraph (Runtime view) to name this exemption, citing decision 0013's
  #   slice-67 section;
  # - changes features/smoke.yaml's HARDLINK-03 reason, which says shared Git
  #   storage refuses inspection, to describe the moved row: a shared
  #   src/file.txt refuses and an independent copy restores readiness with the
  #   original approval.
  # No other live scenario, step or assertion changes.
  #
  # Red-first handoff. The implementer may commit freely in its own workspace;
  # the host makes the landing commits. Commit the new step definitions red in a
  # test commit while these stay @wip, run them locally with @wip lifted (all
  # are @local-engine-fixture; none needs a real engine), then implement and
  # show green. Before the work each fails at a behavior assertion, never in
  # setup or at an undefined step:
  # - 12 at "the hard-link command is admitted ...": every command refuses with
  #   doctor.checkout.hardlink, exit 1, because of the shared objects; run
  #   would also fail if its Unchanged rechecks lacked the exemption;
  # - 13 at "the second hard-link inspection is ready ...": the first refusal
  #   passes today, but the second still sees the shared objects;
  # - 14 at "the hard-link command reports "doctor.checkout.changed"": the
  #   first inspection refuses with doctor.checkout.hardlink before the barrier;
  # - 15's alternates row at "the second hard-link inspection is ready ..."
  #   (layout refuses before the scan); its unreadable and depth rows at the
  #   first Then when readdir reaches a shared object first (hardlink, not
  #   unavailable), otherwise at the second-inspection Then.
  @slice-67 @ID-HARDLINK-12 @linux @local-engine-fixture
  Scenario Outline: A checkout whose Git objects are shared with another clone is admitted
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture gives each of these checkout files a second name:
      | path                                                                   | second name                                            | mode |
      | .git/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa                 | outside clone                                          | 0444 |
      | .git/objects/bb/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb                 | outside clone                                          | 0600 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.pack   | outside clone                                          | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.idx    | outside clone                                          | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.rev    | outside clone                                          | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.bitmap | outside clone                                          | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.keep   | outside clone                                          | 0600 |
      | .git/objects/info/packs                                                | outside clone                                          | 0644 |
      | .git/objects/cc/cccccccccccccccccccccccccccccccccccccc                 | .git/objects/dd/dddddddddddddddddddddddddddddddddddddd | 0444 |
    And the hard-link fixture files are checkpointed
    When the hard-link fixture invokes "<command>" with valid arguments
    Then the hard-link command is admitted with the original matching approval
    And the hard-link observations prove every listed pair shared one inode before invocation
    And the hard-link checkout and outside clone are unchanged

    Examples:
      | command |
      | doctor  |
      | approve |
      | run     |

  # This must fail closed, not silently skip the part that hides a shared inode.
  @slice-20 @ID-HARDLINK-02 @linux @local-engine-fixture
  Scenario Outline: An unreadable subtree cannot establish checkout independence
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture hides a linked file below an unreadable subtree
    When the hard-link fixture invokes "<command>" with valid arguments
    Then the hard-link command reports "doctor.checkout.unavailable" with exit 3
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And the hard-link unreadable subtree and outside alias were not repaired or changed
    And the hard-link fixture host state is unchanged

    Examples:
      | command |
      | doctor  |
      | approve |
      | run     |

  # Slice-67 skips only the link count. Below the shared object store the scan
  # still refuses what it cannot inspect, and the Git-layout check still runs
  # before the scan. The second inspection, after the fixture removes only the
  # added entry, shows that entry caused the refusal while objects stay shared.
  @slice-67 @ID-HARDLINK-15 @linux @local-engine-fixture
  Scenario Outline: The shared object store still refuses what the scan cannot inspect and any external object storage
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    And the hard-link fixture gives each of these checkout files a second name:
      | path                                                                 | second name   | mode |
      | .git/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa               | outside clone | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.pack | outside clone | 0444 |
    And the hard-link fixture adds the "<entry>" below the shared object store
    And the hard-link fixture files are checkpointed
    When doctor inspects the hard-link checkout, the fixture removes the "<entry>" it added below the shared object store, and doctor inspects again
    Then the first hard-link inspection reports "<rule>" with exit <code>
    And the second hard-link inspection is ready with the original matching approval and fingerprint
    And only the second hard-link inspection contacted the engine and used inspection requests only
    And the shared object-store names are unchanged
    And the hard-link fixture host state is unchanged

    Examples:
      | entry                                 | rule                        | code |
      | unreadable subtree                    | doctor.checkout.unavailable | 3    |
      | objects/info/alternates file          | doctor.checkout.layout      | 1    |

  # The retry also catches overbroad refusal of directories (which normally have
  # several links), read-only regular files, or bytes identical to outside files.
  # Smoke: shared src/file.txt refuses inspection and an independent copy restores readiness with
  # the original approval
  @smoke
  @slice-20 @ID-HARDLINK-03 @linux @local-engine-fixture
  Scenario: An independent copy restores readiness without changing approved settings
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    And the hard-link fixture links "src/file.txt" to an "outside" name with mode "0444"
    And the hard-link fixture files are checkpointed
    When doctor inspects the hard-link checkout, the fixture replaces its linked entry with an independent copy, and doctor inspects again
    Then the first hard-link inspection reports "doctor.checkout.hardlink" with exit 1
    And the second hard-link inspection is ready with the original matching approval and fingerprint
    And only the second hard-link inspection contacted the engine and used inspection requests only
    And the hard-link copy has identical initial bytes and mode but a different inode and one link
    And the hard-link outside file and approval are unchanged apart from the fixture's removed alias

  # Shared objects hide no other multiply linked file, and the refusal comes
  # from that file: once it is an independent copy, the same checkout, objects
  # still shared, is ready. Rows cover the rest of .git, look-alike and nested
  # object stores, a submodule store (still refused, a stated limit), a host
  # tool's shared store and an ordinary source file.
  @slice-67 @ID-HARDLINK-13 @linux @local-engine-fixture
  Scenario Outline: Every file outside the checkout's own .git/objects keeps the one-link rule
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    And the hard-link fixture gives each of these checkout files a second name:
      | path                                                                 | second name   | mode |
      | .git/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa               | outside clone | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.pack | outside clone | 0444 |
    And the hard-link fixture links "<path>" to an "outside" name with mode "<mode>"
    And the hard-link fixture files are checkpointed
    When doctor inspects the hard-link checkout, the fixture replaces its linked entry with an independent copy, and doctor inspects again
    Then the first hard-link inspection reports "doctor.checkout.hardlink" with exit 1
    And the second hard-link inspection is ready with the original matching approval and fingerprint
    And only the second hard-link inspection contacted the engine and used inspection requests only
    And the hard-link copy has identical initial bytes and mode but a different inode and one link
    And the hard-link outside file and approval are unchanged apart from the fixture's removed alias
    And the shared object-store names are unchanged

    Examples:
      | path                                                              | mode |
      | .git/HEAD                                                         | 0600 |
      | .git/config                                                       | 0600 |
      | .git/packed-refs                                                  | 0600 |
      | .git/refs/heads/main                                              | 0600 |
      | .git/hooks/pre-commit                                             | 0700 |
      | .git/info/exclude                                                 | 0600 |
      | .git/modules/sub/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa | 0444 |
      | src/.git/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa        | 0444 |
      | objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa                 | 0444 |
      | vendor/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa          | 0444 |
      | .git/objects.old/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa        | 0444 |
      | node_modules/.pnpm/left-pad@1.3.0/node_modules/left-pad/index.js  | 0444 |
      | src/file.txt                                                      | 0600 |

  @slice-20 @ID-HARDLINK-04 @linux @local-engine-fixture
  Scenario Outline: Exact consent and a prior approval cannot authorize a shared checkout inode
    Given an approval checkout and isolated host state
    And approval state is "<state>"
    And the hard-link fixture links "src/file.txt" to an "outside" name with mode "0600"
    And the hard-link fixture files are checkpointed
    When approve runs without a terminal with the independently calculated exact fingerprint and "--json"
    Then it reports prerequisite problem "doctor.checkout.hardlink" with exit 1 before requesting consent
    And the hard-link diagnostic names the checkout and explains independent file inodes
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And the hard-link fixture trees and link relationships are unchanged

    Examples:
      | state    |
      | missing  |
      | matching |

  # No prior approval, so terminal approve must reach its real y/N prompt. The
  # action adds an outside alias without changing bytes, settings or root identity
  # after the review, captures that fixture edit, and answers yes through the PTY.
  @slice-20 @ID-HARDLINK-05 @linux @local-engine-fixture
  Scenario: A link added during terminal review invalidates that review
    Given an approval checkout and isolated host state
    And an independent hard-link fixture file at "src/file.txt" with mode "0600"
    And the hard-link fixture files are checkpointed
    When terminal approve shows its review, the hard-link fixture links "src/file.txt" outside, and then answers yes
    Then it reports terminal approval refusal "approve.changed" with exit 1 after showing the review
    And the hard-link action reached the review before adding the alias
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted
    And the hard-link fixture trees and link relationships are unchanged

  # Seed consent before adding the alias. File contents are not part of approval;
  # matching root/.git identities and fingerprints must not bypass fresh checks.
  @slice-20 @ID-HARDLINK-06 @linux @local-engine-fixture
  Scenario Outline: Run rechecks hard links added after approval before any startup effect
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture links "<path>" to an "outside" name with mode "<mode>"
    And the hard-link fixture files are checkpointed
    When itos-container runs with "run -- /bin/true"
    Then run reports preflight problem "doctor.checkout.hardlink" with exit 1 and subject "checkout path"
    And the hard-link diagnostic names the checkout and explains independent file inodes
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And the hard-link fixture trees and link relationships are unchanged

    Examples:
      | path                                                   | mode |
      | ignored/deep/cache                                     | 0600 |
      | .devcontainer/devcontainer.json                        | 0600 |

  # Both edits leave root/.git identities, bytes and approved settings unchanged.
  # "add alias" links the existing file outside; "replace with linked inode"
  # installs a different inode with the same bytes/mode and an outside alias.
  # Pause the first image response after local validation; do not re-seed approval.
  @slice-20 @ID-HARDLINK-07 @linux @local-engine-fixture
  Scenario Outline: Revalidate file independence after engine inspection
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And an independent hard-link fixture file at "src/file.txt" with mode "0600"
    And the hard-link fixture files are checkpointed
    When "<command>" runs and the hard-link fixture performs "<edit>" before releasing its image response
    Then the hard-link command reports "doctor.checkout.changed" with exit 1
    And the hard-link action reached the image barrier before installing the shared inode
    And the hard-link observations retain the original checkout and Git directory identities
    And no engine mutation or image acquisition was attempted
    And the hard-link fixture trees and link relationships are unchanged

    Examples:
      | command | edit                      |
      | doctor  | add alias                 |
      | doctor  | replace with linked inode |
      | run     | add alias                 |
      | run     | replace with linked inode |

  # Shared objects must not cut a recheck short: an outside alias added to
  # .git/config while the command waits on its image response is still caught.
  @slice-67 @ID-HARDLINK-14 @linux @local-engine-fixture
  Scenario Outline: Rechecks still refuse a link added outside .git/objects when the objects are shared
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture gives each of these checkout files a second name:
      | path                                                                 | second name   | mode |
      | .git/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa               | outside clone | 0444 |
      | .git/objects/pack/pack-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.pack | outside clone | 0444 |
    And an independent hard-link fixture file at ".git/config" with mode "0600"
    And the hard-link fixture files are checkpointed
    When "<command>" runs and the hard-link fixture performs "add alias" before releasing its image response
    Then the hard-link command reports "doctor.checkout.changed" with exit 1
    And the hard-link action reached the image barrier before installing the shared inode
    And no engine mutation or image acquisition was attempted
    And the hard-link fixture trees and link relationships are unchanged
    And the shared object-store names are unchanged

    Examples:
      | command |
      | doctor  |
      | run     |

  # Pause the successful local foreground API's attach response after it has
  # observed durable ownership of the full worker ID, before returning the 101
  # upgrade to run. Add the alias then resume. The API would accept Start; it
  # must record a forbidden attempt rather than enforce the product's decision.
  # Cleanup uses original protected ownership, not another checkout admission.
  @slice-20 @ID-HARDLINK-08 @linux @local-engine-fixture
  Scenario: A late hard link prevents start without stranding the owned worker
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And an independent hard-link fixture file at "src/file.txt" with mode "0600"
    And the hard-link fixture files are checkpointed
    When run reaches owned attachment and the hard-link fixture links "src/file.txt" outside before releasing attachment
    Then run refuses with "run.ownership-refused" and exit 1 without any worker start request
    And the hard-link action reached attachment after durable full-ID ownership
    And the unstarted full-ID worker is removed with confirmed absence and completed protected cleanup
    And the hard-link checkout and outside file are unchanged apart from the fixture's added alias
    And the original approval and unrelated resources are unchanged

  # Runtime evidence only in guarded CI, using README.md's cached native fixture
  # and request recorder. All native phrases here are NEW, reusing the existing
  # offline runtime fixture infrastructure. Seed consent independently before
  # adding the alias; never invoke approve to arrange a passing run. Setup,
  # observation and cleanup all retain @engine. No local engine invocation.
  #
  # The trusted test probe is copied as an independent executable into the temp
  # checkout. It chmods the selected 0444 file to 0600, opens that SAME inode and
  # overwrites a synthetic marker, never replaces the pathname with a new file.
  # It also creates a hard link wholly inside /workspace, writes through it and
  # leaves both names as checkout edits. Invoke it by explicit argv, never on the
  # host. The native recorder allows normal startup and records all attempts.
  # After writing, the probe emits a readiness frame and waits for stdin release
  # so the harness can independently inspect the live worker. Race that frame
  # against process exit and the fixture deadline; an early refusal is a result
  # for Then, never a missing-handshake setup failure.
  #
  # Retain the first result and outside-file observations before repair. The
  # fixture then unlinks only the checkout name and installs a byte-for-byte
  # independent copy with the original mode, retaining root/.git identities,
  # approval, endpoint and image. Retry the SAME probe without new consent.
  # Independently inspect each live control worker and its mount/UID boundaries,
  # both outside sentinel observations, the checkout edit and final full-ID
  # absence before harness cleanup. No broken probe/engine may count as denial.
  @slice-20 @ID-HARDLINK-09 @linux @engine
  Scenario Outline: A shared host file is protected while an independent writable copy remains useful
    Given a CI-only hard-link checkout with a cached native worker and isolated seeded approval
    And the hard-link fixture links "<path>" to an "outside" name with mode "0444"
    And the native hard-link write probe and independent file observations are prepared
    When run attempts the hard-link write probe, the fixture replaces the checkout link with an independent copy, and run retries the probe
    Then the first native hard-link run reports "doctor.checkout.hardlink" with exit 1 before any worker creation or start
    And the outside file's bytes mode owner and inode stayed unchanged after each run
    And the second native hard-link run executes the probe as the approved UID and GID with only the checkout host mount
    And the second probe writes through its in-checkout hard link and exits with code 0
    And the second run preserves those checkout edits and confirms full-ID worker absence despite the new in-checkout hard link
    And neither run changes approval or unrelated resources or acquires an image

    Examples:
      | path                                                   |
      | src/file.txt                                           |

  # Red-first handoff, not evidence from this spec-only commit:
  # Commit complete step definitions while these remain @wip. For 01-08 remove
  # @wip only for local assertion-level red runs, then implement and show green.
  # For 09 the coordinator dispatches its exact ID at the step commit in the
  # guarded engine tier; only CI supplies red/green, never the agent's host.
  # Today checkout.go only inspects embedded Git entries and directory identity;
  # it does not inspect regular-file link counts or enumerate ordinary subtrees.
  # Each case is expected to fail its FIRST Then: 01/02/03/04/06/07 get success
  # instead of the specified refusal; 05 records approval despite the added link;
  # 08 starts the fixture worker; 09 admits the native write to a shared inode.
  # Every outline row must fail at that assertion, not in setup or an undefined
  # step. Keep both phases of 03/09: their refusal fails before the fix and their
  # positive control rules out rejecting all checkouts or a nonworking probe.
  # Preserve adjacent doctor/approval/run and foreground recovery scenarios.

  # Slice-76 makes the scan's entry, depth and time caps soft: passing one
  # prints a warning, and the scan goes on to the end. It supersedes the
  # "Exhaustion cannot establish safety" paragraph above and HARDLINK-10 and 11
  # below. Authority: the person's "Refusal review, accepted 2026-12-02" in
  # docs/charter.md and the soft-caps line in docs/decisions/STANDING.md. It
  # drops a refusal and adds no guard, so it needs no threat model. A checkout
  # with node_modules can pass 100,000 entries.
  #
  # Rule. The link scan's three caps keep their values and their check points
  # (MetadataEntryLimit 100,000, MetadataDepthLimit 64, MetadataBudget 10 s),
  # but reaching one no longer refuses. A scan has "passed":
  # - the entry cap when it counts more than 100,000 entries. The scan refuses
  #   today where it would count entry 100,001;
  # - the depth cap when it descends into a directory at depth 65 or deeper
  #   (root depth 0);
  # - the time cap when one of its deadline checks, made at today's points
  #   between filesystem calls, finds 10 seconds gone since that scan began.
  # The scan then goes on with the same rules: it still reads at most 128
  # entries per batch, pins and identity-checks every directory, follows no
  # symlink and skips only .git/objects' link counts (slice-67). It refuses
  # doctor.checkout.hardlink for a multiply linked file anywhere, the part
  # past a cap included. An unreadable directory still refuses
  # doctor.checkout.unavailable (exit 3), and a replaced one doctor.checkout.changed.
  # A failure to open a directory past the depth cap, such as running out
  # of file descriptors, is that refusal, not a cap. No scan is pruned and no
  # partial scan is accepted. The credential scan's own use of these
  # constants (internal/engine/readiness/domain/credentials.go) is unchanged.
  #
  # Every full scan has its own count, depth and deadline, as today: each
  # Inspect and each Unchanged. Applies to every link scan, so the rechecks
  # after engine inspection, at registration, at intent publication and at
  # create and start never refuse for a cap either.
  #
  # The record of caps passed belongs to the pin. The Checkout port gains a
  # read of the caps passed by every full scan since the last Pin (a method on
  # port.Checkout or an optional interface the domain asserts; the implementer
  # picks the smaller change). Pin, successful or not, clears the record to
  # none. Inspect and Unchanged each add the caps their own scan passed, as a
  # set union, also when that scan then ends in any refusal. Unchanged never
  # re-pins: readiness's recheck after engine inspection is Unchanged on the
  # pin Inspect used, so the record then holds both scans' caps, each named
  # once. Close does not clear it. The disk adapter, the porttest Checkout
  # fake and readiness's bounded wrapper (budget.go) provide the read. The
  # wrapper reads through the same gate and call budget as its other
  # checkout calls. If run's budget has already ended the inspection, the
  # read reports none.
  #
  # The readiness domain copies that record into its Result at every return
  # after a successful Pin, whatever the outcome: ready, a policy, manifest,
  # credential, host, checkout, engine or image refusal, a false check, or the
  # recheck's doctor.checkout.changed. A failed Pin scanned nothing, so it
  # copies none. A passed cap never changes Ready, problems, exit codes, JSON
  # envelopes, the approval fingerprint or any record.
  #
  # Output. When the result's record is not empty, the command prints exactly
  # one line on stderr through the CLI's Line (prefix "itos-container: "):
  #   itos-container: warning checkout.scan-cap "<root>": the hard-link scan passed <caps> and went on to the end
  # <root> is the selected checkout root as the hard-link problem's subject
  # shows it, quoted as Go's %q quotes it. <caps> is the passed caps in
  # this order: "the 100000-entry cap", "the depth-64 cap",
  # "the 10-second cap". Two or three are joined by ", ".
  # One formatter in the readiness port (beside CredentialWarningLines) builds
  # the line and returns nothing for an empty record.
  # - doctor (ordinary mode only; file-only, credentials-only and sockets
  #   output make no scan) prints it for its one inspection. Its JSON stdout is
  #   unchanged: the warning goes to stderr only, in plain and JSON modes.
  # - approve prints it once for the union of the review inspection and the
  #   inspection after consent, at the point where it prints credential
  #   warnings, whatever the result: matching, declined, approve.changed
  #   or any refusal. Its JSON stdout is unchanged.
  # - run prints it once, as soon as its preflight readiness inspection
  #   returns, before any other line run writes and before any engine
  #   mutation. It therefore comes before every preflight or approval
  #   refusal, every later refusal (run.ownership-refused included), every
  #   cleanup diagnostic and all workload output. If the command ends before
  #   that inspection returns (run.call-timeout, run.startup-timeout or an
  #   interruption), it prints none. The session engine's later scans report
  #   nothing.
  # Doctor and approve print the line at any position among their stderr
  # lines; scenarios check its text and count, not its position.
  #
  # Limit. Run's ten-second limit on each finite call (decision 0017;
  # STANDING.md, "each finite call is capped at ten seconds") is unchanged.
  # A run scan slower than that still ends the run as it does today. So
  # run's time warning is reachable only in principle; doctor and approve
  # have no such limit and scan on.
  #
  # Tests below the features. Shared contract cases, run against the porttest
  # fake and the disk adapter: a fresh pin reports none; Inspect of a layout
  # past the depth cap is admitted and reports depth; Unchanged after an edit
  # that adds such a chain reports depth when Inspect reported none; a second
  # Pin reports none again; a scan that refuses doctor.checkout.hardlink past
  # the cap still reports depth. The fake gets settable caps for its Inspect
  # scans and, separately, for its Unchanged scans. Adapter tests with real
  # files, the existing injected clock and no sleeps cover the exact
  # boundaries: 100,000 entries none and 100,001 entries; deepest directory
  # 64 none and 65; a clock before the deadline none, and at and after it
  # time; a scan going on past each cap to a hard link or an unreadable
  # directory below it. Domain tests use the fake. They cover the copy on
  # each return path, the union of a cap only the recheck passed, and none
  # after a failed Pin. Formatter tests cover each cap alone, all seven
  # combinations, quoting and the empty record. Approve and run tests cover
  # one line from two inspections and run's line before a preflight refusal.
  # No dependency, setting, environment variable or production test switch.
  #
  # Existing scenarios. HARDLINK-12's run row already requires an empty stderr,
  # so it shows that no warning appears under the caps.
  #
  # Steps reused unchanged: "an approval checkout and isolated host state", "a
  # local owned foreground Engine API fixture", "a seeded matching approval at
  # generation", "the checkout enumeration fixture exceeds the ... budget",
  # "the hard-link fixture files are checkpointed", "the hard-link fixture
  # invokes ... with valid arguments", "the hard-link command reports ... with
  # exit ...", "the hard-link observations prove the two names shared an inode
  # before invocation", "the Engine API journal is empty", "no endpoint
  # connection was attempted", "the hard-link fixture trees and link
  # relationships are unchanged", "... runs and the checkout exceeds the depth
  # budget before its image response" (it checkpoints again after its edit)
  # and "the checkout budget action reached the image barrier".
  #
  # New steps:
  # - "the hard-link command is otherwise admitted with the original matching
  #   approval": on a copy of the recorded result, drop every stderr line that
  #   begins with "itos-container: warning checkout.scan-cap ", with its line
  #   ending. Then apply hardlinkAdmitted's checks for the command
  #   (doctor: doctorReady, approvalCandidate, approvalStatus("matching");
  #   approve: approvalSuccess; run: localOfflineSuccess, whose stderr must
  #   then be empty) and approvalRecordUnchanged. The recorded result is not
  #   changed.
  # - "the hard-link command printed exactly one scan-cap warning, naming the
  #   "<cap>" cap": stderr holds exactly one line containing "scan-cap". It
  #   equals "itos-container: warning checkout.scan-cap " + strconv.Quote(the
  #   checkout root) + ": the hard-link scan passed " + <text> + " and went on
  #   to the end", where "entries" gives "the 100000-entry cap" and "depth"
  #   gives "the depth-64 cap".
  # - "the hard-link checkout is unchanged": hardlinkTree of the checkout,
  #   skipping the closed directory when there is one, equals the latest
  #   checkpoint's entries under the checkout, in every recorded field. Host
  #   state is left out, because an admitted run or approve may add
  #   protected records.
  # - "the hard-link fixture puts "<entry>" at the bottom of a directory chain
  #   past the depth budget": make <checkout>/slice-76-deep (depth 1) and 64
  #   nested directories named "d" below it, each 0700, so the deepest is at
  #   depth 65. In that deepest directory, "a file linked outside" does what
  #   "the hard-link fixture links "<path>" to an "outside" name with mode
  #   "0600"" does, with <path> "slice-76-deep/<64 d>/file". "an unreadable
  #   directory" does what hardlinkHidden does, at
  #   "slice-76-deep/<64 d>/closed/nested/file": it links that file outside,
  #   sets the closed directory, records its known entries, registers a
  #   cleanup that restores 0700, then sets closed to 0000. It does not
  #   checkpoint; the next Given does.
  #
  # Retiring the superseded rows. Live scenarios change only in a feat or fix
  # commit, so this spec leaves them as they are. The feat commit that makes
  # HARDLINK-16 to 18 live also:
  # - deletes HARDLINK-10 (replaced by 16 and 17) and HARDLINK-11 (replaced by
  #   18), and the budget step definitions only they use;
  # - deletes HARDLINK-15's "directory chain past the depth budget" row, which
  #   is now admitted with a warning, and its fixture case; the unreadable and
  #   alternates rows stay;
  # - amends the "Enumeration is bounded" comment above HARDLINK-01. It also
  #   amends slice-67's "counts every entry against the 100,000-entry and
  #   depth-64 budgets and the 10-second deadline" to say the caps warn.
  #   It does the same for decision 0013's bounded-traversal and slice-67
  #   paragraphs, through a new "Caps warn since slice-76" section; for
  #   arc42's checkout-port paragraph ("Exhaustion refuses safety"); and for
  #   the comment above the limits in internal/engine/readiness/port/credentials.go,
  #   which now refuse only for the credential scan;
  # - adds the warning line and its meaning to docs/CLI.md beside the
  #   credential.filesystem warning.
  # No other live scenario, step or assertion changes. STANDING.md's line
  # "traversal is bounded to ... 100,000 entries, depth 64 and 10 seconds"
  # is the person's to reword; this spec does not edit it.
  #
  # Red-first handoff. The implementer may commit freely in its own workspace;
  # the host makes the landing commits. Commit the new step definitions red in
  # a test commit while these stay @wip. Run them locally with @wip lifted;
  # all are @local-engine-fixture and none needs a real engine. Then implement
  # and show green. Before the work each fails at a behavior assertion, never
  # in setup or at an undefined step:
  # - 16 at "the hard-link command is otherwise admitted ...": every row
  #   refuses with doctor.checkout.unavailable, exit 3, at the cap;
  # - 17's linked-file rows at "the hard-link command reports
  #   "doctor.checkout.hardlink" with exit 1": the depth cap refuses with
  #   doctor.checkout.unavailable, exit 3, before the scan reaches the file.
  #   Its unreadable rows pass that step today, also with unavailable at the
  #   cap, and fail at "the hard-link command printed exactly one scan-cap
  #   warning ...", since nothing prints a warning today;
  # - 18 at "the hard-link command is otherwise admitted ...": the recheck
  #   refuses with doctor.checkout.changed, exit 1.
  @slice-76 @ID-HARDLINK-16 @linux @local-engine-fixture
  Scenario Outline: A checkout past the scan's entry or depth cap is admitted with one warning naming the cap
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the checkout enumeration fixture exceeds the "<cap>" budget
    And the hard-link fixture files are checkpointed
    When the hard-link fixture invokes "<command>" with valid arguments
    Then the hard-link command is otherwise admitted with the original matching approval
    And the hard-link command printed exactly one scan-cap warning, naming the "<cap>" cap
    And the hard-link checkout is unchanged

    Examples:
      | command | cap     |
      | doctor  | entries |
      | doctor  | depth   |
      | approve | depth   |
      | run     | entries |
      | run     | depth   |

  # The scan goes on past the cap: a shared inode or an unreadable directory
  # below it still refuses, and the warning is printed with the refusal.
  @slice-76 @ID-HARDLINK-17 @linux @local-engine-fixture
  Scenario Outline: Past the depth cap the scan still refuses what it finds, and still warns
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture puts "<entry>" at the bottom of a directory chain past the depth budget
    And the hard-link fixture files are checkpointed
    When the hard-link fixture invokes "<command>" with valid arguments
    Then the hard-link command reports "<rule>" with exit <code>
    And the hard-link command printed exactly one scan-cap warning, naming the "depth" cap
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And the hard-link fixture trees and link relationships are unchanged

    Examples:
      | command | entry                   | rule                        | code |
      | doctor  | a file linked outside   | doctor.checkout.hardlink    | 1    |
      | approve | a file linked outside   | doctor.checkout.hardlink    | 1    |
      | run     | a file linked outside   | doctor.checkout.hardlink    | 1    |
      | doctor  | an unreadable directory | doctor.checkout.unavailable | 3    |
      | run     | an unreadable directory | doctor.checkout.unavailable | 3    |

  # The first scan passes no cap. The chain added at the image barrier is
  # passed only by the recheck, on the same pin, so the warning shows that
  # the recheck's caps reach the output. Run's later scans (registration,
  # intent publication, create and start) pass the same chain without refusing.
  @slice-76 @ID-HARDLINK-18 @linux @local-engine-fixture
  Scenario Outline: A recheck that passes the depth cap keeps the command admitted and warns
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the hard-link fixture files are checkpointed
    When "<command>" runs and the checkout exceeds the depth budget before its image response
    Then the hard-link command is otherwise admitted with the original matching approval
    And the checkout budget action reached the image barrier
    And the hard-link command printed exactly one scan-cap warning, naming the "depth" cap
    And the hard-link checkout is unchanged

    Examples:
      | command |
      | doctor  |
      | run     |
