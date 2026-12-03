@phase-1
Feature: Feature runs leave the real account's coordination catalog alone
  The product anchors its coordination catalog at the effective user's account home,
  read from /etc/passwd, which neither HOME nor XDG_STATE_HOME can move. A feature world
  that hands the release product a temporary XDG_STATE_HOME therefore enrolls that
  temporary tree in the real account's catalog. On a developer machine, or from an
  agent's different mount view, the next real doctor or approve then refuses with
  approval.state.path. Every world gives its product an account home of its own, and
  the suite fails the scenario whose world did not.

  # bug-18. Authorities: AGENTS.md (black-box scenarios, red first; test support never
  # enters production), docs/decisions/0021-control-state-publication.md (the fixed
  # anchor comes from /etc/passwd only, with no environment override), features/README.md
  # and features/control-state.feature (the catalog layout). No product code changes:
  # the anchor rule stays as decision 0021 set it, and the fix is the harness's alone.
  # Not security work: it adds no guard against an outsider; it stops the suite writing
  # into the person's own state. bug-19 (the approval.state.path wording) is separate.
  #
  # Workflow. The implementer may commit freely in its workspace; the host makes the
  # landing commits, and the loop pushes and watches CI. Commit 1 (test) adds the step
  # definitions and the check, the verdict and the account lookup as stubs that return
  # errors.New("account catalog check not implemented"), so every row below reaches its
  # Then and fails there; scenarios stay @wip. Record local red with @wip lifted in the
  # working tree only. Commit 2 (fix, Upgrading none) makes the stubs real, wires the
  # scenario-end hook, adds the root registrations, removes @wip and adds
  # "@ID-HARNESS-01" as this file's entry in features/smoke.yaml. Locally, run only the
  # @bug-18 scenarios: they use stand-in account homes and never the real one. The whole
  # non-engine suite's verdict with the hook comes from CI, because a world that still
  # leaks writes the real account's catalog before any check can see it.
  #
  # The check (new features/account_catalog_check_test.go, no new dependency, standard
  # library only, imports no internal package):
  #   type catalogLeak struct{ File, Path, Root string }
  #   func accountCatalogLeaks(home string, roots []string) ([]catalogLeak, error)
  # It reads <home>/.local/state/itos-container/coordination (C). Lstat C: absent (or
  # any ancestor absent or not a directory) returns no findings and no error; a symbolic
  # link or any other non-directory also returns none, because the product refuses such
  # a catalog and cannot have enrolled through it. A directory is listed with
  # os.ReadDir; a listing error is returned. Only entries named ^[0-9a-f]{64}\.json$
  # are bindings: self.json, control.lock, .location-*.tmp and every other name are
  # ignored unopened. The check never verifies that a name equals the hash of its path.
  # Each binding is Lstat-ed: vanished (ENOENT) is skipped; a symbolic link or any
  # non-regular file is skipped unopened. It is read with a 1 MiB + 1 limit, as the
  # product reads bindings (control.go readBinding); over 1 MiB is skipped, as the
  # product refuses it. ENOENT on open is skipped; every other open or read error is
  # returned, wrapped so the text names the file. Content that is not one JSON object
  # with a string "path" is skipped; other fields are ignored. A relative path is
  # skipped. A binding is a finding when filepath.Clean(path) equals a root or lies
  # below it (prefix root + "/"); a root that is only a string prefix, such as
  # <root>-more, is not. Roots are taken as filepath.Clean of each absolute input and
  # compared lexically only: neither roots nor binding paths are resolved or required
  # to exist, since the harness hands the product the same lexical paths the product
  # records. A binding inside two roots is one finding, with the first matching root
  # in the order given. Findings are sorted by File, which is the binding's absolute
  # path.
  #
  # The verdict (same file):
  #   func (w *world) accountCatalogVerdict(home string) error
  # Roots are w.ownedRoots followed by the current w.dir, without duplicates. It returns
  # nil when the check finds nothing. A check error returns exactly
  #   account catalog check: unverified: <error text>
  # Findings return one line per finding, joined by "\n", each exactly
  #   account catalog check: <File> enrolls <Path> inside this scenario's root <Root>; give the world an account home of its own
  #
  # Roots. world gains ownedRoots []string and func (w *world) ownRoot(path string),
  # which appends filepath.Clean(path). setUp registers the w.dir it creates, so a
  # fixture that later reassigns w.dir keeps the first one checked, and the verdict
  # adds the current w.dir. A fixture that creates a directory outside w.dir and hands
  # it, or anything below it, to a product as XDG_STATE_HOME, HOME or
  # SLICE_21_ACCOUNT_HOME registers it. On this tree: isolatePolicy's p.host
  # (policy_steps_test.go), anchorRecoveryControlSeed's slice-17-anchor-control
  # directory (anchors_local_faults_test.go) and openCredentialRun's /var/tmp root
  # (credential_run_fixture_test.go). Fixtures that reassign w.dir (sockets, the
  # credentials native root) need nothing more. A root left unregistered can only hide
  # a leak, never fail a clean world.
  #
  # The real account home. One lookup per test process, cached with its outcome (a
  # package-level sync.Once): run w.sessionProbeBinary(), the CGO-disabled
  # cmd/itos-container test assembly most scenarios already build, with the
  # environment sessionChildEnvironment(os.Environ()) less GOCOVERDIR and
  # ITOS_CC_TEST_COVERDIR, plus SLICE_21_ACCOUNT_PROBE=1, under a 10 s deadline. Its
  # existing contract (cmd/itos-container/control_state_probe_test.go:41) writes one
  # JSON object {"Home": string, "Failure": string} on stdout and exits 0; it exits 96
  # if it cannot write it. This is the product's own lookup (approval/host AccountHome),
  # so the anchor the check reads is the one the product writes. Exit 0 with Failure
  # empty and an absolute Home gives the home. Exit 0 with Failure set means the
  # product cannot resolve an anchor and so cannot enroll: nothing is checked and the
  # scenario passes silently. Anything else (build failure, other exit, timeout,
  # undecodable stdout, empty or relative Home) fails each checked scenario with
  #   account catalog check: unverified: account lookup: <detail>
  #
  # The hook. TestFeatures, and only it, sets w.accountCheck = !selection.engine in its
  # scenario initializer, beside w.duringQuiet. The existing scenario After hook in
  # initializeScenario (steps_test.go) then, after the fixture close calls and before
  # os.RemoveAll(w.dir), resolves the real account home and joins the verdict's error
  # into the error it returns. So the check runs for every scenario a non-engine
  # TestFeatures run executes, CI's manual red dispatch of non-engine @wip IDs
  # included. It does not run in the engine tier (ITOS_CONTAINER_ENGINE_TESTS=1, CI
  # runners only) or in the nested suites other harness tests build, whose worlds
  # leave accountCheck false. The hook reads only; it never deletes or repairs a
  # binding.
  #
  # Routing. A scenario the wired hook fails is fixed in its fixture, the way
  # doctorCheckout already does (doctor_checkout_test.go:30-48): run the probe
  # assembly (w.productProbeBinary()) with SLICE_21_ACCOUNT_HOME naming a 0700
  # directory inside a registered root. Never weaken the check, unregister a root or
  # change another scenario or assertion. The item is done when the hook is wired and
  # CI's non-engine run passes with it. If that first run is green, no routing commit
  # is needed, and the report says so with the run. If it is red, the scenarios it
  # names are routed in this item until it is green.
  #
  # Out of scope: the harness-homes catalog under the fixed tree's homes/ (routed worlds
  # stop writing it too), cleaning bindings already in anyone's real catalog, and the
  # engine tier.
  #
  # Stand-in fixtures for HARNESS-01 and -03. Every file the steps create is owned by
  # the test user. As root, mode 0000 still reads, so the unreadable rows assume a
  # non-root run, like doctor's unreadable-directory rows.
  #   S = <w.dir>/stand-in-account (0700). C = S/.local/state/itos-container/coordination,
  #   with its chain created 0700, unless a row says otherwise.
  #   T, the world's state tree, = <w.dir>/host/state/itos-container. It is not created.
  #   A binding for path P is C/<hex(sha256(json.Marshal(P)))>.json, mode 0600, holding
  #   the product's shape (control.go locationBinding):
  #   {"schema":1,"uid":"<effective UID>","path":P,"complete":true,
  #    "ancestors":[{"path":"/","device":"1","inode":"2"}]}
  #   "that binding" means exactly one finding with File equal to that file's absolute
  #   path, Path equal to P and Root equal to the root containing P.
  # The When step calls accountCatalogLeaks(S, w.ownedRoots + w.dir) or
  # accountCatalogVerdict(S) directly; neither runs a product.

  # Rows, by entry (each is the only entry in C):
  #   world's state tree: P = T. world directory itself: P = w.dir.
  #   sibling: P = w.dir + "-more/state/itos-container".
  #   outside: P = filepath.Join(filepath.Dir(w.dir), "bug-18-outside", "state", "itos-container").
  #   parent: P = filepath.Dir(w.dir), an ancestor of the root, not inside it.
  #   self.json: C/self.json holding the binding for T.
  #   control.lock: an empty 0600 C/control.lock.
  #   location temporary: C/.location-0123456789abcdef0123456789abcdef.tmp holding the binding for T.
  #   not JSON: C/<hex(sha256("garbage"))>.json holding the bytes "not json".
  #   symbolic link: the binding for T written to <w.dir>/elsewhere.json, and
  #     C/<hex(sha256(json.Marshal(T)))>.json a symbolic link to it.
  #   over 1 MiB: the binding for T plus a string field "padding" that brings the file
  #     past 1048577 bytes.
  #   relative: P = "host/state/itos-container".
  @bug-18 @ID-HARNESS-01 @unix @wip
  Scenario Outline: The account catalog check reports only bindings that name the scenario's own roots
    Given a stand-in account home whose catalog holds "<entry>"
    When the account catalog check reads the stand-in account home for this world's roots
    Then the account catalog check reports "<result>"

    Examples:
      | entry                                                                  | result       |
      | a binding naming the world's state tree                                | that binding |
      | a binding naming the world directory itself                            | that binding |
      | a binding naming a sibling whose name extends the world directory      | nothing      |
      | a binding naming a directory outside the world                         | nothing      |
      | a binding naming the world's parent directory                          | nothing      |
      | self.json naming the world's state tree                                | nothing      |
      | a control.lock file                                                    | nothing      |
      | a location temporary naming the world's state tree                     | nothing      |
      | a hex-named file that is not JSON                                      | nothing      |
      | a hex-named symbolic link to a binding naming the world's state tree   | nothing      |
      | a hex-named binding over 1 MiB naming the world's state tree           | nothing      |
      | a binding whose path is relative                                       | nothing      |

  # The check must read what the product itself writes. The existing approval fixture
  # already runs the probe assembly with SLICE_21_ACCOUNT_HOME = <w.dir>/host/account-home
  # (doctor_checkout_test.go:42), so approve enrolls the fixed tree as self.json and the
  # selected tree <XDG_STATE_HOME>/itos-container as one hex-named binding. The new Then
  # runs accountCatalogLeaks(w.doctor.env["SLICE_21_ACCOUNT_HOME"], [w.dir]) and expects
  # exactly one finding, with Path equal to filepath.Clean(w.doctor.env["XDG_STATE_HOME"])
  # + "/itos-container" and File equal to C/<hex(sha256(json.Marshal(Path)))>.json under
  # that account home. self.json names a path inside w.dir too, and is not reported. The
  # first three steps are ID-APPROVAL-12's, unchanged.
  @bug-18 @ID-HARNESS-02 @local-engine-fixture @wip
  Scenario: The check names the binding the product writes when approve enrolls a state tree
    Given an approval checkout and isolated host state
    When approve runs without a terminal with the independently calculated exact fingerprint and "--json"
    Then it reports matching approval for that fingerprint without a prompt and exits with code 0
    And the account catalog check of the fixture's account home reports exactly one binding, naming the fixture's selected state tree

  # The scenario-end verdict, as the hook calls it, against a stand-in home. Rows:
  #   registered root: R = w.dir + "-registered", created 0700, registered with
  #     w.ownRoot(R) and removed when the scenario ends; P = R + "/state/itos-container".
  #   unregistered: P = w.dir + "-unregistered/state/itos-container"; nothing is created
  #     or registered.
  #   absent: S exists and holds nothing.
  #   symbolic link: S/.local/state/itos-container exists, and C is a symbolic link to
  #     <w.dir>/real-coordination, which holds the binding for T.
  #   unreadable directory: C is created empty, then set to mode 0000, and set back to
  #     0700 when the scenario ends.
  #   unreadable binding: the binding for T, at mode 0000.
  # "a leak naming that binding": the error is exactly the one finding line, with that
  # binding's File, P and the containing root. "a pass": nil. "unverified, naming X":
  # the error starts "account catalog check: unverified: " and contains X's absolute
  # path.
  @bug-18 @ID-HARNESS-03 @unix @wip
  Scenario Outline: The scenario-end verdict fails a world that enrolled one of its roots
    Given a stand-in account home with "<catalog>"
    When the scenario-end account catalog verdict runs against the stand-in account home
    Then the account catalog verdict is "<verdict>"

    Examples:
      | catalog                                                                       | verdict                                       |
      | a binding naming the world's state tree                                       | a leak naming that binding                    |
      | a binding naming a state tree inside a root the world registered              | a leak naming that binding                    |
      | a binding naming a state tree inside an unregistered directory beside the world | a pass                                      |
      | no coordination directory                                                     | a pass                                        |
      | a coordination symbolic link to a directory holding a binding naming the world's state tree | a pass                          |
      | an unreadable coordination directory                                          | unverified, naming the coordination directory |
      | a binding naming the world's state tree that cannot be read                   | unverified, naming that binding file          |
