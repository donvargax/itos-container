@phase-1
Feature: Inspect checkout and cached worker readiness without executing checkout code
  Ordinary doctor reports observations about the checkout, the selected local engine
  and the requested cached worker image. Success is an inspection result, never host
  approval or proof that a running sandbox is isolated. Policy parsing belongs to
  slice-1 and manifest validation to slice-2. This slice reads inherited
  devcontainer.metadata from the inspected image and passes it as data to slice-2's
  shared validator. Approval belongs to slice-4. This feature grants no runtime
  permission or image acquisition.

  # Implementation boundary and dependency decision for slice-3:
  # T-14 lands first; extend the existing internal/slices/doctor slice. Reusable
  # inspection belongs in internal/engine/<name>/{domain,port,<adapter>}; reuse
  # internal/engine/manifest for manifest and inherited metadata validation.
  # Follow T-14's why in tasks/phase-1.yaml: a slice imports no other slice or
  # adapter; cmd/ binds concrete adapters. An adapter may import its own domain
  # and port. Each engine port gets a port/porttest contract suite run unchanged
  # against its in-memory fake and the real adapter, so the fake cannot drift.
  # Exercise the real Engine API adapter against controlled HTTP fixtures locally;
  # any contract case needing an actual engine runs only in the CI engine tier.
  # OS/architecture are input values; no runtime.GOOS branch in domain logic.
  # The dependency order is slice-1, slice-2, slice-3. Doctor and the shared
  # metadata validator already exist when this slice is implemented. Preserve
  # --policy-only and --manifest-only, which must not acquire readiness dependencies.
  # Use the maintained Docker Go SDK github.com/moby/moby/client v0.6.2 and its
  # github.com/moby/moby/api v1.56.1 types, pinned when implementation adds them.
  # It provides version negotiation and typed inspection without Docker subprocesses
  # or a hand-written Engine client. Configure the validated endpoint explicitly;
  # do not use FromEnv, Docker contexts, credential helpers or registry clients.
  # Preserve Apache-2.0 notices. Sources inspected 2026-11-04:
  # https://docs.docker.com/reference/api/engine/sdk/
  # https://github.com/moby/moby/releases/tag/client/v0.6.2
  # https://raw.githubusercontent.com/moby/moby/client/v0.6.2/client/go.mod
  # Filesystem inspection uses Go's standard library; do not invoke Git, Docker,
  # Dev Containers CLI, hooks, generators, builds or repository-configured helpers.

  # Fixture/step contract (new unless explicitly identified below):
  # "a doctor checkout" creates an ordinary, disposable Git checkout with embedded
  # .git, an unborn HEAD, refs/objects directories, a regular config, and the valid
  # offline policy and restricted manifest defined by slice-1 and slice-2. It writes
  # those files directly; it does not run the product to prepare or approve them.
  # The policy has only version: 1, manifest: .devcontainer/devcontainer.json and
  # network: {mode: offline}; it contains neither an image nor a UID. The manifest
  # requests worker.test/agent@sha256:<64 lowercase a characters>, containerUser
  # the effective host UID in both user fields; other fields use slice-2's documented defaults.
  # These aliases are fixture data, not real release digests or acquisition advice.
  # Image ID is sha256:<64 lowercase b characters>; a different digest uses c's.
  # The fixture must use slice-1's policy and slice-2's manifest specs, never
  # permissive test-only configuration or production switches to bypass validation.
  #
  # "a local Engine API fixture" starts a stateful HTTP fake on a temporary Unix
  # socket OUTSIDE the checkout, with its own request journal. It has no connection
  # to an actual engine. It supplies successful ping/version/info/image inspection,
  # product Docker Engine - Community, Linux amd64, daemon ID engine-A, API 1.56
  # with minimum 1.44, the requested RepoDigest, and the image ID above. Image
  # Config.User is "1000:1000": its UID matches the manifest's containerUser and
  # remoteUser, never a policy value. Config.Labels has no devcontainer.metadata
  # key and Config has no implicit volumes. Image and user requests come only from
  # the manifest; comparison with host-approved values belongs to slice-4.
  # It sets DOCKER_HOST for the child only. All caller DOCKER_*, proxy settings and
  # credential locations are cleared or redirected to disposable fixture state.
  # It records every request, including attempted mutations, redirects and failures;
  # forbidden requests must fail assertions even if the fake refuses them itself.
  # @local-engine-fixture scenarios run on Linux amd64. ID-DOCTOR-22 runs with a
  # native non-Linux binary in the manual macOS/Windows platform jobs. Implement
  # platform selection before setup when making these cases live: ordinary Linux
  # and mutation runs exclude ID-DOCTOR-22; manual non-Linux runs exclude the Unix
  # fixture cases. Tags alone do not implement that selection. No fake result
  # establishes actual engine or isolation support.
  #
  # Existing steps reused: "itos-container runs with ...", exit-code assertions,
  # stdout/stderr containment, JSON problem-name and complete-problem assertions,
  # and slice-2's "its JSON value at ... is:" assertion over actual stdout.
  # All doctor fixtures, multi-run/controlled-race actions, JSON identity assertions,
  # filesystem snapshots and API-journal assertions below need new definitions.
  # Every Given only writes fixtures, sets child environment, or configures the
  # fake's responses. Then steps read outputs/journals/snapshots, never set them.
  # Snapshot fixture trees, permissions and control-state locations after all
  # Given steps and before invocation; include newly created files in comparisons.
  # Use scratch HOME/XDG state, never the operator's approval or Docker files.
  # Multi-run actions retain every process result even on nonzero exits. A race
  # action waits for either the expected fake request OR process exit: doctor
  # without readiness inspection must still reach its Then, not fail/hang in setup.
  # Metadata Given steps change only Config.Labels in the fake's image response;
  # no supplied-label contract runner or product injection flag stands in for the
  # real binary-to-engine path. The effective-manifest assertion compares all six
  # effective fields with the checkout fixture, including nulls/defaults. An inspected
  # metadata-problem assertion checks schema 1, ok=false, inspection.ready=false,
  # manifest.valid=false with no effective settings, checked=true/present=true,
  # rule manifest.metadata, the expected path, image=<manifest request>,
  # label=devcontainer.metadata, nonempty message/fix and both problem/process exit 2.
  # Identity Given steps change only manifest user fields and the fake's Config.User;
  # "omitted" deletes that field. Sentinels must preserve valid manifest/policy data.
  # Endpoint traps use allocated loopback ports, temporary sockets and PATH marker
  # programs (including ssh); example endpoint addresses are fixture aliases.
  # Never resolve external hosts, connect to real engines or use actual credentials.
  #
  # Black-box red-first handoff: commit those steps in test: while tags stay @wip.
  # Remove @wip only for the evidence run. Against the slice-2 baseline, doctor
  # validates files but does not inspect checkout/engine/image readiness or read
  # image labels. Each case must fail at its first Then below for that missing
  # observation/diagnostic, not because doctor is unknown or a step is undefined.
  # These are expected failure locations, not red evidence from this spec commit.
  # ID-DOCTOR-22 needs assertion-level red/green in the manual platform jobs.
  # ID-DOCTOR-23/24 retain @engine and run only in the CI engine tier; follow
  # features/README.md's real-engine red-first procedure. Agents never run that tier.

  # Output decisions: --json and inherited ITOS_JSON=1 produce exactly one schema-1
  # object, ok and problems (empty on success), plus an inspection object. It holds
  # checkout {root, device, inode, git_device, git_inode}, engine {endpoint, id,
  # api_version, os, architecture, product}, image {reference, id, os, architecture}, and
  # ready, which describes ONLY these inspection checks. Device/inode values are
  # decimal strings, not lossy JSON numbers. Never emit run_ready or approved=true.
  # Facts not inspected are omitted, never invented. Plain output names the same
  # inspected subjects and says runtime isolation is not established.
  # Problems have dotted lowercase rule, exit, message, fix and a flat subject field
  # (path for checkout, field for selection, image for image); never raw responses.
  # Top-level ok is false and inspection.ready is false on an inspection problem.
  # Below, "a doctor problem R with exit N" checks that full envelope, a nonempty
  # message/fix, the problem's exit, and the process exit N, not just a substring.
  # All readiness/identity assertions also check schema 1, ok true and no problems;
  # a named-problem outcome checks the same failure contract as the problem step.
  # Preserve slice-2's manifest fragment and label diagnostics in ordinary doctor.
  # A failed lookup leaves image_metadata checked=false, present=null, unused=[];
  # only a successful image inspection can establish an absent or present label.

  # Smoke: read-only inspection identifies the checkout, local engine and exact cached image without
  # granting approval
  @smoke
  @slice-3 @ID-DOCTOR-01 @local-engine-fixture
  Scenario: Inspect a standalone checkout and the exact cached worker image
    Given a doctor checkout
    And a local Engine API fixture
    When itos-container runs with "doctor --json"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And it exits with code 0
    And its JSON inspection is ready without asserting approval or runtime isolation
    And its JSON value at "/manifest/image_metadata" is:
      """
      {"checked":true,"present":false,"unused":[]}
      """
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

  @slice-3 @ID-DOCTOR-02 @local-engine-fixture
  Scenario: Explain successful inspection without claiming permission to run
    Given a doctor checkout
    And a local Engine API fixture
    When itos-container runs with "doctor"
    Then its standard output says "inspection ready"
    And it exits with code 0
    And its standard output names the checkout, engine identity and requested image digest
    And its standard output says "runtime isolation is not established"
    And its error output says "for scripts, use --json"

  # Effective root is absolute ITOS_ROOT if set, otherwise cwd. It must name the
  # checkout root itself; no upward search and no PWD/GIT_DIR/GIT_WORK_TREE override.
  # ITOS_CONFIG remains core itos configuration, never the sandbox policy.
  @slice-3 @ID-DOCTOR-03 @local-engine-fixture
  Scenario: Honor the extension root and JSON protocol without reading core configuration as policy
    Given a doctor checkout
    And a local Engine API fixture
    And ITOS_ROOT names that checkout while the child cwd is a different empty directory
    And ITOS_CONFIG names a regular core configuration file with unrelated keys
    When itos-container runs with "doctor" and the environment "ITOS_JSON=1"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And it exits with code 0
    And its error output does not say "for scripts, use --json"

  @slice-3 @ID-DOCTOR-25 @local-engine-fixture
  Scenario Outline: Diagnose invalid or inaccessible effective roots without engine access
    Given a doctor checkout
    And a local Engine API fixture
    And ITOS_ROOT is "<root>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "<rule>" with exit <exit>
    And the Engine API journal is empty

    Examples:
      | root                            | rule                        | exit |
      | a relative path                 | doctor.checkout.root        | 2    |
      | an absent absolute path         | doctor.checkout.unavailable | 3    |
      | an unreadable absolute directory | doctor.checkout.unavailable | 3    |

  # Identity is the canonical absolute root plus root and .git device/inode pairs,
  # not a basename, Git origin, branch, HEAD commit or hash of mutable file contents.
  # doctor does not persist or authorize this tuple. Approval/run must re-inspect it.
  @slice-3 @ID-DOCTOR-04 @local-engine-fixture
  Scenario: Keep equal-basename checkouts distinct and an unchanged checkout stable
    Given doctor checkouts "one/project" and "two/project"
    And a local Engine API fixture
    When doctor inspects "one/project", "two/project" and "one/project" again as JSON
    Then the three JSON checkout identities match their filesystem identities
    And the first and second checkout identities differ
    And the first and third checkout identities are equal
    And all three inspections exit with code 0

  # Do not follow replacement paths after inspection starts. Pin the directories
  # used for reading and compare their identity to the selected paths before
  # reporting success. This detects observed changes, not future immutability.
  @slice-3 @ID-DOCTOR-05 @local-engine-fixture
  Scenario Outline: Refuse an observed checkout substitution during inspection
    Given a doctor checkout
    And a local Engine API fixture paused before its image response
    When doctor runs as JSON and the fixture replaces <entry> before releasing the response
    Then its JSON output has a doctor problem "doctor.checkout.changed" with exit 1
    And the replacement tree is unchanged

    Examples:
      | entry         |
      | checkout root |
      | .git          |

  # No extra Git storage outside the sole checkout mount. Inspect directory entries
  # without following .git indirection. A gitfile covers linked worktrees, submodule
  # worktrees and separate git dirs; none becomes supported by naming a local engine.
  # A normal .git needs regular HEAD/config and embedded objects/refs directories.
  @slice-3 @ID-DOCTOR-06 @local-engine-fixture
  Scenario Outline: Refuse unsupported checkout layouts before contacting an engine
    Given a doctor checkout changed to the layout "<layout>"
    And a local Engine API fixture
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.checkout.layout" with exit 1
    And the Engine API journal is empty
    And the checkout and host control state are unchanged

    Examples:
      | layout                                  |
      | ordinary directory without .git         |
      | bare repository                         |
      | linked worktree with a .git file         |
      | submodule worktree with a .git file      |
      | .git directory with a commondir file     |
      | .git/objects/info/alternates file        |
      | .git/objects/info/http-alternates file   |
      | nested working directory below the root |
      | missing .git/HEAD                       |

  # Reject symlinks in the selected root's components or required .git metadata;
  # never canonicalize an untrusted alias into permission to inspect its target.
  # Ordinary symlinks in source files are not traversed or banned by doctor.
  @slice-3 @ID-DOCTOR-07 @local-engine-fixture
  Scenario Outline: Refuse symlinked inspection roots and Git metadata
    Given a doctor checkout with "<entry>" replaced by a symlink to an outside fixture
    And a local Engine API fixture
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.checkout.path" with exit 1
    And the Engine API journal is empty
    And the outside fixture is unchanged

    Examples:
      | entry                 |
      | ITOS_ROOT             |
      | an ITOS_ROOT ancestor |
      | .git                  |
      | .git/HEAD             |
      | .git/config           |
      | .git/objects          |
      | .git/refs             |

  # Sentinels are fixture programs that would create a marker if invoked; writing
  # them is setup, observing their absence alone is not the positive assertion.
  @slice-3 @ID-DOCTOR-08 @local-engine-fixture
  Scenario: Inspect hostile checkout data without running host helpers or modifying state
    Given a doctor checkout
    And a local Engine API fixture
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    And existing host approval and session records containing synthetic fixture data
    When itos-container runs with "doctor --json"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And it exits with code 0
    And no executable marker was created
    And the checkout and host control state are unchanged
    And the Engine API journal contains only ping, version, info and the requested image inspection

  # Engine selection: unset/empty DOCKER_HOST means unix:///var/run/docker.sock;
  # otherwise require unix:///absolute/path with no authority, userinfo, query or
  # fragment. Resolve host-owned socket aliases for the reported endpoint. Reject
  # a socket inside the checkout, including an alias into it. Trust the host user
  # and selected engine as the pilot does; a Unix URI is not remote-host attestation.
  # No contexts, SSH transport, TCP (even loopback), TLS material or registry login.
  @slice-3 @ID-DOCTOR-09 @local-engine-fixture
  Scenario Outline: Reject remote or malformed engine selection without dialing it
    Given a doctor checkout
    And a connection-recording endpoint fixture selected as "<selection>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "<rule>" with exit <exit>
    And the endpoint fixture received no connection
    And no executable marker was created

    Examples:
      | selection                         | rule                     | exit |
      | tcp://127.0.0.1:2375              | doctor.engine.remote     | 1    |
      | ssh://engine.test                 | doctor.engine.remote     | 1    |
      | https://engine.test:2376          | doctor.engine.remote     | 1    |
      | npipe:////./pipe/docker_engine    | doctor.engine.remote     | 1    |
      | unix://relative.sock              | doctor.engine.selection  | 2    |
      | unix:///tmp/engine.sock?mode=test  | doctor.engine.selection  | 2    |
      | unix:///tmp/engine.sock#fragment   | doctor.engine.selection  | 2    |
      | checkout-owned socket             | doctor.engine.untrusted  | 1    |
      | outside alias to checkout socket  | doctor.engine.untrusted  | 1    |

  # Slice-78, the refusal review the owner accepted on 2026-12-02 (docs/charter.md,
  # "Refusal review, accepted 2026-12-02"; docs/decisions/STANDING.md:18). It drops a
  # refusal and adds no guard, so it needs no threat model (STANDING.md:31).
  # DOCKER_CONTEXT, DOCKER_TLS_VERIFY, DOCKER_CERT_PATH and DOCKER_API_VERSION are
  # the owner's environment. They no longer refuse doctor.engine.selection; the
  # product keeps reading none of them, nor any Docker context store, config.json or
  # credential helper, and the engine stays DOCKER_HOST alone (unset or empty means
  # unix:///var/run/docker.sock), validated exactly as ID-DOCTOR-09 says. The
  # readiness and session adapters already build their clients without FromEnv.
  # Two refusals read these variables today, and the change removes both:
  # - alternateSelection in internal/engine/readiness/domain/inspect.go (doctor,
  #   approve and run's readiness), deleted with its call;
  # - the four-variable part of Store.identity in
  #   internal/engine/session/disk/store.go:38. identity() is shared by
  #   Store.candidate (intent Prepare and acquisition), Registry.candidate
  #   (Register) and Registry.lookup (the List and Open behind status and stop),
  #   and by the intent check at store.go:287. Its UID/GID checks and its
  #   linux/amd64 check stay as they are.
  # doctor.engine.selection stays for a malformed DOCKER_HOST (ID-DOCTOR-09); its fix
  # becomes "use only DOCKER_HOST=unix:///absolute/socket, or leave it unset for
  # unix:///var/run/docker.sock", without the words about context, TLS or API overrides.
  # Approve, run, status and stop therefore go on with DOCKER_HOST when these
  # variables are set; they print no notice. ID-RUN-20 in run.feature covers run end
  # to end on the local owned foreground fixture. Status and stop reach the same
  # identity() through Registry.lookup; the implementer covers them in
  # internal/engine/session/disk with rows, all four variables set, in
  # TestStoreAcquisitionRefusesUnusableEvidence ("new" and "open", no refusal) and a
  # new TestRegistryDiscoveryIgnoresDockerContextVariables (List and Open find the
  # same entries as with none set); the existing "unsupported host" rows keep refusing.
  # The ignored names are a report only: they enter no approval record, fingerprint,
  # frozen snapshot or session record, so an approval made without them still
  # matches (ID-RUN-20 asserts the snapshot).
  # Unit tests to rewrite, never weaken: the alternateSelection cases in the readiness
  # domain tests become cases that the Inspector goes on to the engine and records
  # the names; port/diagnostic_test.go's doctor.engine.selection case takes the new
  # fix text, which no scenario pins.
  #
  # The report. A variable counts as set when it is present with a nonempty value,
  # as today. The four names are listed in this fixed order, whatever order the
  # environment holds: DOCKER_CONTEXT, DOCKER_TLS_VERIFY, DOCKER_CERT_PATH,
  # DOCKER_API_VERSION. Only names are reported, never a value. cmd reads the
  # variables, as it does now; the readiness Inspector records the set names in its
  # port.Result first, before any check (the root length and the checkout pin
  # included), so the list is there whatever refusal follows (ID-DOCTOR-37).
  # Ordinary doctor (not the --policy-only, --manifest-only or --credentials-only
  # scopes, and not a usage error that inspects nothing) then reports it in both
  # modes, success or problem:
  # - JSON: a top-level "ignored_engine_settings" array of those names, beside
  #   "problems"; the member is omitted when none is set, as credential_warnings is.
  # - stderr, in plain and JSON modes alike, once, through the shared cli.UI.Line,
  #   which adds the "itos-container: " prefix itself (internal/cli/cli.go:94). The
  #   message the product builds is
  #     notice: Docker contexts are not read; ignored <names>; the engine is selected by DOCKER_HOST alone
  #   with <names> joined by ", ". With one name set the full stderr line is
  #     itos-container: notice: Docker contexts are not read; ignored DOCKER_CERT_PATH; the engine is selected by DOCKER_HOST alone
  # It is a notice, never a problem: it changes neither ok, inspection.ready nor the exit.
  #
  # Steps. "itos-container runs with "…" and the environment "…"" exists
  # (features/steps_test.go:116, withEnv): it starts from the scenario environment,
  # which already drops every caller DOCKER_* variable and sets the fixture's own
  # DOCKER_HOST, DOCKER_CONFIG and HOME, then splits the text on ";" and sets each
  # NAME=value, replacing a variable of the same name (setEnv). No value here holds a
  # ";". So "DOCKER_HOST=unix://relative.sock;DOCKER_CONTEXT=remote" replaces the
  # fixture's DOCKER_HOST and adds DOCKER_CONTEXT.
  # The context fixture is the existing Given "marker fixtures at Docker context and
  # credential-helper locations" (doctorCredentialSentinels,
  # features/doctor_checkout_test.go:256). Inside the doctor fixture's scratch
  # DOCKER_CONFIG directory, the one Docker's CLI reads in preference to HOME/.docker,
  # it writes config.json {"currentContext":"remote","credsStore":"slice-3"}, a
  # context "remote" whose docker endpoint is ssh://127.0.0.1
  # (contexts/meta/slice-3/meta.json) and synthetic TLS text; through doctorSentinels
  # it also puts ssh and docker-credential-slice-3 markers on the scratch PATH. A
  # product that honoured DOCKER_CONTEXT or currentContext would either fail to
  # resolve "remote" in that store (Docker keys the meta directory by the name's
  # SHA-256, not "slice-3"), so the first Then finds no ready inspection, or follow it
  # to ssh, so a marker appears; one that loaded the credential store runs the helper
  # marker. Every row therefore also asserts that the inspection used the fixture's
  # DOCKER_HOST socket alone. The Given stays when ID-DOCTOR-10 is deleted.
  # Every step below exists, so TestDoctorStepDefinitions (which needs exactly one
  # definition for each doctor.feature step, @wip included) stays green. The stderr
  # check is "its error output says", a containment over the whole message from
  # the prefix to "alone"; the product prints it once.
  #
  # Red first. Today alternateSelection refuses each of these environments with
  # doctor.engine.selection, exit 2, before the engine is opened. ID-DOCTOR-35 and
  # ID-DOCTOR-36 fail at their first Then (no ready inspection). ID-DOCTOR-37: the
  # tcp row fails at its first Then (exit 2, not doctor.engine.remote's 1); the
  # checkout-root and malformed-selection rows pass their first Then today and fail
  # at the "/ignored_engine_settings" value, which no output has yet.
  # Landing. ID-DOCTOR-10 is live and contradicts this rule; the scenario-moves gate
  # forbids changing it in the test commit, so the fix commit deletes ID-DOCTOR-10
  # and its comment. The fix also updates docs/CLI.md's doctor section and
  # docs/CONFIG.md where they describe engine selection. The implementer may commit
  # freely in its workspace; the host makes the landing commits.
  @slice-78 @ID-DOCTOR-35 @local-engine-fixture
  Scenario Outline: Inspect through DOCKER_HOST while Docker context, TLS and API variables are set
    Given a doctor checkout
    And a local Engine API fixture
    And marker fixtures at Docker context and credential-helper locations
    When itos-container runs with "doctor --json" and the environment "<environment>"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And it exits with code 0
    And its JSON value at "/ignored_engine_settings" is:
      """
      <ignored>
      """
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And no executable marker was created
    And the checkout and host control state are unchanged

    Examples:
      | environment                                                                           | ignored                                                                         |
      | DOCKER_CONTEXT=remote                                                                 | ["DOCKER_CONTEXT"]                                                              |
      | DOCKER_CONTEXT=default                                                                | ["DOCKER_CONTEXT"]                                                              |
      | DOCKER_TLS_VERIFY=1                                                                   | ["DOCKER_TLS_VERIFY"]                                                           |
      | DOCKER_CERT_PATH=/unused                                                              | ["DOCKER_CERT_PATH"]                                                            |
      | DOCKER_API_VERSION=1.24                                                               | ["DOCKER_API_VERSION"]                                                          |
      | DOCKER_API_VERSION=1.24;DOCKER_CERT_PATH=/unused;DOCKER_TLS_VERIFY=1;DOCKER_CONTEXT=remote | ["DOCKER_CONTEXT","DOCKER_TLS_VERIFY","DOCKER_CERT_PATH","DOCKER_API_VERSION"] |

  # The plain report: the whole stderr message, its "itos-container: " prefix
  # coming from cli.UI.Line once. The second row gives the names in reverse to show
  # the fixed order.
  @slice-78 @ID-DOCTOR-36 @local-engine-fixture
  Scenario Outline: Say in plain doctor which Docker variables were not read
    Given a doctor checkout
    And a local Engine API fixture
    When itos-container runs with "doctor" and the environment "<environment>"
    Then its standard output says "inspection ready"
    And it exits with code 0
    And its error output says "<line>"
    And the Engine API journal contains only ping, version, info and the requested image inspection

    Examples:
      | environment                                  | line                                                                                                                              |
      | DOCKER_CERT_PATH=/unused                     | itos-container: notice: Docker contexts are not read; ignored DOCKER_CERT_PATH; the engine is selected by DOCKER_HOST alone                  |
      | DOCKER_API_VERSION=1.24;DOCKER_CONTEXT=remote | itos-container: notice: Docker contexts are not read; ignored DOCKER_CONTEXT, DOCKER_API_VERSION; the engine is selected by DOCKER_HOST alone |

  # The notice and the member do not depend on how far inspection got: a refusal of
  # the effective root, a malformed DOCKER_HOST and a remote DOCKER_HOST each keep
  # their own rule and exit, and the report still names DOCKER_CONTEXT. A remote
  # DOCKER_HOST is now refused as doctor.engine.remote, which the context variable
  # used to mask. Nothing reaches the fixture's socket.
  @slice-78 @ID-DOCTOR-37 @local-engine-fixture
  Scenario Outline: Report the unread Docker variables beside a refusal before or at engine selection
    Given a doctor checkout
    And a local Engine API fixture
    When itos-container runs with "doctor --json" and the environment "<environment>"
    Then its JSON output has a doctor problem "<rule>" with exit <exit>
    And its JSON value at "/ignored_engine_settings" is:
      """
      ["DOCKER_CONTEXT"]
      """
    And its error output says "itos-container: notice: Docker contexts are not read; ignored DOCKER_CONTEXT; the engine is selected by DOCKER_HOST alone"
    And the Engine API journal is empty

    Examples:
      | environment                                         | rule                    | exit |
      | ITOS_ROOT=relative;DOCKER_CONTEXT=remote             | doctor.checkout.root    | 2    |
      | DOCKER_HOST=unix://relative.sock;DOCKER_CONTEXT=remote | doctor.engine.selection | 2    |
      | DOCKER_HOST=tcp://127.0.0.1:2375;DOCKER_CONTEXT=remote | doctor.engine.remote    | 1    |

  @slice-3 @ID-DOCTOR-11 @local-engine-fixture
  Scenario Outline: Distinguish an unavailable local socket from a policy refusal
    Given a doctor checkout
    And the selected local socket is "<state>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.engine.unavailable" with exit 3
    And its JSON output gives each problem a rule, a message and a fix
    And no engine mutation or image acquisition was attempted

    Examples:
      | state                     |
      | absent                    |
      | a regular file            |
      | a socket without listener |
      | permission denied         |

  # Inspection requires host Linux with amd64 or arm64, server OS linux and one of
  # those architectures (x86_64 and aarch64 from /info normalize to amd64 and
  # arm64; slice-80 admits arm64). Product names are reported, not
  # refused; runtime support requires evidence independently of these names.
  # Require a nonempty /info ID and mutually compatible SDK/server API ranges.
  # SDK negotiation must not silently bypass an incompatible server minimum.
  @slice-3 @ID-DOCTOR-12 @local-engine-fixture
  Scenario Outline: Refuse engine observations that cannot establish a supported identity
    Given a doctor checkout
    And a local Engine API fixture with "<observation>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "<rule>" with exit 1
    And no cached image inspection or engine mutation was attempted

    Examples:
      | observation                              | rule                       |
      | empty daemon ID                          | doctor.engine.identity     |
      | server maximum below SDK minimum         | doctor.engine.api          |
      | server minimum above SDK maximum         | doctor.engine.api          |
      | server OS windows                        | doctor.engine.platform     |
      | version and info disagree on platform    | doctor.engine.platform     |

  # Identity, API and OS/architecture refusals above remain unchanged. Product is
  # an observation, never an approval binding or runtime-support claim. The full
  # reporting and diagnostic-retirement contract is docs/plans/engine-product-reporting.md.
  @slice-71 @ID-DOCTOR-31 @local-engine-fixture
  Scenario Outline: Report the observed engine product without refusing its name
    Given a doctor checkout
    And a local Engine API fixture
    And the Engine API reports product "<product>" and operating system "<os>"
    When itos-container runs with "doctor --json"
    Then doctor reports engine product "<reported>" in JSON with inspection ready
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | product                    | os                 | reported                   |
      | Docker Engine - Community  | Debian GNU/Linux 12 | Docker Engine - Community  |
      | Docker Engine - Enterprise | Debian GNU/Linux 12 | Docker Engine - Enterprise |
      | Docker Desktop             | Debian GNU/Linux 12 | Docker Desktop             |
      | Rancher Desktop            | Debian GNU/Linux 12 | Rancher Desktop            |
      | Podman Engine              | Debian GNU/Linux 12 | Podman                     |
      | Docker Engine - Community  | Docker Desktop      | Docker Desktop             |
      | Docker Engine - Community  | Rancher Desktop     | Rancher Desktop            |
      | Docker Engine - Community  | Podman              | Podman                     |
      | unknown engine             | Debian GNU/Linux 12 | unknown engine             |

  @slice-71 @ID-DOCTOR-32 @local-engine-fixture
  Scenario Outline: Name the engine product in the plain inspection line
    Given a doctor checkout
    And a local Engine API fixture
    And the Engine API reports product "<product>" and operating system "<os>"
    When itos-container runs with "doctor"
    Then doctor reports engine product "<reported>" in plain with inspection ready
    And its standard output says "runtime isolation is not established"
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | product                   | os                 | reported                  |
      | Docker Engine - Community | Debian GNU/Linux 12 | Docker Engine - Community |
      |                           | Docker Desktop      | Docker Desktop            |
      |                           | Rancher Desktop     | Rancher Desktop           |
      | Podman Engine             | Debian GNU/Linux 12 | Podman                    |
      | unknown engine            | Debian GNU/Linux 12 | unknown engine            |

  @slice-71 @ID-DOCTOR-33 @local-engine-fixture
  Scenario Outline: Inspect native Linux distro Moby with an empty product name
    Given a doctor checkout
    And a native Linux Moby 29.9.2 Engine API fixture
    When itos-container runs with "<command>"
    Then doctor reports engine product "unknown" in <mode> with inspection ready
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | command       | mode  |
      | doctor --json | JSON  |
      | doctor        | plain |

  # Slice-80, the refusal review the owner accepted on 2026-12-02 (docs/charter.md,
  # "Refusal review, accepted 2026-12-02"): drop the amd64 half of the platform
  # compares and keep linux. It is a drop, adds no guard, needs no threat model, and
  # claims no arm64 support: README, PLAN and docs/CLI.md keep "Linux amd64 with
  # native Docker" as the target, the release still builds amd64 only, and the
  # harness still selects @local-engine-fixture rows on Linux amd64 alone.
  # The rule, applied wherever a compare names amd64 today:
  # - An accepted architecture is amd64 or arm64. /info's x86_64 normalizes to
  #   amd64 as today, and aarch64 normalizes to arm64. Any other or empty
  #   architecture stays refused under its current rule.
  # - Host (doctor.host.unsupported; readiness credential inspection; run's
  #   session store identity): linux with an accepted architecture.
  # - Engine (doctor.engine.platform, and recovery.environment through
  #   ValidateEngine): /version and /info both linux, both architectures accepted,
  #   and equal after normalization, so ID-DOCTOR-12's "version and info disagree
  #   on platform" row keeps refusing. Inspection reports the normalized value.
  # - Images (doctor.image.platform for the worker image, doctor.egress-image for
  #   the pinned proxy image): linux and the engine's own normalized architecture.
  #   An image built for the other architecture stays refused, so ID-DOCTOR-17,
  #   ID-DOCTOR-19, ID-RUN-11's image row and ID-EGRESS-08 keep passing unchanged.
  # - Egress executable (doctor.egress-executable): a static Linux ELF whose
  #   architecture equals the engine's, as the proxy runs it on that engine.
  #   ID-EGRESS-07's contract passes the engine architecture amd64 as a value, so
  #   its "ELF for another machine" (arm64) row keeps refusing.
  # - Approval records (canonical schema 1): engine linux with an accepted
  #   architecture and image linux with the engine's architecture, so an arm64
  #   approval is written and read back. The settings shape is unchanged: every
  #   amd64 candidate keeps its fingerprint and every stored approval stays valid.
  # - The checkout socket detector treats linux/arm64 as it treats linux/amd64.
  # - The fixes of doctor.host.unsupported, doctor.engine.platform,
  #   doctor.image.platform and recovery.environment name "Linux amd64 or arm64";
  #   messages and the egress fixes stay as they are (the release is amd64 only).
  # No hosted runner is arm64 and no production switch may fake the host, so the
  # host half is held by domain tests with value inputs and by ID-CREDAPPROVAL-40.
  # In its fix commit slice-80 removes ID-DOCTOR-12's "server architecture arm64"
  # row (ID-DOCTOR-36 holds it, with image inspection), changes ID-RUN-11's
  # "engine reports linux arm64" row to doctor.image.platform with subject
  # "requested image", changes ID-CREDAPPROVAL-30's linux arm64 row to riscv64,
  # updates the amd64-only comments above ID-DOCTOR-12 and in egress.feature, and
  # updates arc42's readiness and checkoutsockets rows with a decision record.
  # New values of the existing "a local Engine API fixture with" step, set by the
  # implementer's test commit in doctorObservation: "server and image architecture
  # arm64" sets /version Arch arm64, /info Architecture aarch64 and the image's
  # Architecture arm64; "server, info and image architecture arm64" does the same
  # with /info Architecture arm64, Podman's spelling. Today both rows fail at the
  # first Then with doctor.engine.platform. The implementer may commit freely in
  # its workspace; the host makes the landing commits.
  @slice-80 @ID-DOCTOR-35 @local-engine-fixture
  Scenario Outline: Inspect a Linux arm64 engine and its arm64 cached image as ready
    Given a doctor checkout
    And a local Engine API fixture with "<observation>"
    When itos-container runs with "doctor --json"
    Then its JSON inspection outcome is "ready" with exit 0
    And its JSON value at "/inspection/engine/architecture" is:
      """
      "arm64"
      """
    And its JSON value at "/inspection/image/architecture" is:
      """
      "arm64"
      """
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | observation                             |
      | server and image architecture arm64     |
      | server, info and image architecture arm64 |

  # Bound the whole engine inspection to 5 seconds, including connect, version,
  # info and image reads; no automatic retries. Local timing assertions allow up
  # to 7 seconds to observe process exit. These are inspection limits only, not
  # startup/teardown limits for the separately specified owned-run lifecycle.
  @slice-3 @ID-DOCTOR-13 @local-engine-fixture
  Scenario Outline: Bound incomplete engine inspection and keep operational failures typed
    Given a doctor checkout
    And a local Engine API fixture that "<failure>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "<rule>" with exit 75
    And the command finishes within 7 seconds
    And no engine mutation or image acquisition was attempted
    And no redirect destination received a connection

    Examples:
      | failure                                | rule                     |
      | never completes ping                   | doctor.engine.timeout    |
      | never completes info                   | doctor.engine.timeout    |
      | never completes the image response     | doctor.engine.timeout    |
      | returns HTTP 500 from info             | doctor.engine.inspect    |
      | returns truncated JSON from info       | doctor.engine.inspect    |
      | returns a redirect to a trap endpoint  | doctor.engine.inspect    |

  # Endpoint alone is insufficient: reinstalling/replacing a daemon at the same
  # socket must be visible to the later approval binding. No host state is written.
  @slice-3 @ID-DOCTOR-14 @local-engine-fixture
  Scenario: Report a changed daemon identity at the same local endpoint
    Given a doctor checkout
    And a local Engine API fixture
    When doctor inspects as JSON before and after the fixture daemon ID changes to "engine-B"
    Then both JSON inspections report their observed endpoint and daemon ID
    And the engine endpoints are equal and the daemon IDs differ
    And both inspections exit with code 0
    And the checkout and host control state are unchanged

  # Re-inspect daemon ID and local socket identity before reporting a successful
  # snapshot. Do not combine one daemon's info with another daemon's image result.
  # An observed replacement is a refusal; run/approval still must revalidate later.
  @slice-3 @ID-DOCTOR-26 @local-engine-fixture
  Scenario Outline: Refuse engine substitution observed within one inspection
    Given a doctor checkout
    And a local Engine API fixture paused before its image response
    When doctor runs as JSON and the fixture changes <identity> before releasing the response
    Then its JSON output has a doctor problem "doctor.engine.changed" with exit 1
    And no engine mutation or image acquisition was attempted

    Examples:
      | identity             |
      | daemon ID            |
      | socket device/inode  |

  # Inspect exactly the digest-pinned reference from the effective manifest, not
  # its tag or an image with a similar name. Require a nonempty sha256 image ID and
  # retain it for later approval/run binding; the image's RepoDigests are not read
  # (features/image-pin.feature).
  # No registry/distribution lookup, pull, build, load, create or tag fallback.
  # Compare repository names and sha256 digests with the already-pinned
  # github.com/distribution/reference v0.6.0 behind a readiness port. Docker's
  # normalized names and omission of an optional tag do not change the digest.
  # Keep the manifest's original reference in inspection requests and reports.
  # These steps append the fixture's @sha256:<64 a characters> to each name.
  @slice-3 @ID-DOCTOR-30 @local-engine-fixture
  Scenario Outline: Recognize the canonical repository digest and retain the requested reference
    Given a doctor checkout
    And the doctor manifest pins the image name "<requested>"
    And a local Engine API fixture
    And the inspected image attests the digest under "<repository>"
    When itos-container runs with "doctor --json"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And its JSON effective manifest matches the checkout request without metadata merging
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | requested                                 | repository                             |
      | registry.example:5000/team/worker:release  | registry.example:5000/team/worker       |
      | worker                                    | docker.io/library/worker               |
      | team/worker:release                        | docker.io/team/worker                  |
      | docker.io/worker                          | docker.io/library/worker               |
      | index.docker.io/worker                     | docker.io/library/worker               |

  @slice-3 @ID-DOCTOR-15 @local-engine-fixture
  Scenario: Report a missing cached image without acquiring it
    Given a doctor checkout
    And a local Engine API fixture returning image-not-found for the requested digest
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.image.missing" with exit 3
    And its JSON value at "/manifest/image_metadata" is:
      """
      {"checked":false,"present":null,"unused":[]}
      """
    And the problem identifies the requested image reference
    And its fix asks the host operator to prepare the exact image outside doctor
    And the Engine API journal contains only ping, version, info and the requested image inspection

  @slice-3 @ID-DOCTOR-17 @local-engine-fixture
  Scenario Outline: Reject cached image platforms incompatible with the offline target
    Given a doctor checkout
    And a local Engine API fixture with image platform "<platform>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.image.platform" with exit 1
    And the problem identifies the requested image reference
    And no engine mutation or image acquisition was attempted

    Examples:
      | platform       |
      | linux/arm64    |
      | windows/amd64  |
      | missing OS     |
      | missing arch   |

  # Slice-80: an arm64 engine is accepted, so its amd64 image is now refused for
  # not matching the engine, after the image inspection. The existing "server
  # architecture arm64" value keeps the image at amd64. Today this fails at the
  # first Then: doctor reports doctor.engine.platform before any image inspection.
  @slice-80 @ID-DOCTOR-36 @local-engine-fixture
  Scenario: Refuse a cached image built for another architecture than the arm64 engine
    Given a doctor checkout
    And a local Engine API fixture with "server architecture arm64"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.image.platform" with exit 1
    And the problem identifies the requested image reference
    And no engine mutation or image acquisition was attempted

  # Config.User's UID uses slice-2's [1-9][0-9]* form, matching each explicitly
  # requested manifest containerUser/remoteUser. A :[0-9]+ GID suffix is allowed
  # but is not a manifest UID. Empty/root/named or malformed users cannot establish
  # this identity by inspection. Omitted manifest users stay unspecified; doctor
  # neither fills them from the image/policy nor compares with host approval.
  # Slice-4 resolves omissions and binds the approved identity. The policy stays
  # identical across these cases, including the alternate matching UID control.
  @slice-3 @ID-DOCTOR-29 @local-engine-fixture
  Scenario Outline: Resolve manifest identity from the host and override image Config.User
    Given a doctor checkout
    And a local Engine API fixture
    And the doctor manifest requests containerUser "<containerUser>" and remoteUser "<remoteUser>"
    And the inspected image Config.User is "<user>"
    When itos-container runs with "doctor --json"
    Then its JSON inspection outcome is "<outcome>" with exit <exit>
    And its JSON effective manifest matches the checkout request without metadata merging
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | containerUser | remoteUser | user      | outcome           | exit |
      | host UID      | host UID   | 1000      | ready             | 0    |
      | host UID      | host UID   | 1000:1000 | ready             | 0    |
      | other UID     | other UID  | 2000:2000 | approval.identity.mismatch | 1    |
      | omitted       | host UID   | 1000:1000 | ready             | 0    |
      | host UID      | omitted    | 1000:1000 | ready             | 0    |
      | omitted       | omitted    | 1000:1000 | ready             | 0    |
      | other UID     | host UID   | 1000:1000 | approval.identity.mismatch | 1    |
      | host UID      | other UID  | 1000:1000 | approval.identity.mismatch | 1    |
      | host UID      | host UID   | 2000:1000 | ready | 0    |
      | host UID      | host UID   |           | ready | 0    |
      | host UID      | host UID   | 0:1000    | ready | 0    |
      | host UID      | host UID   | root      | ready | 0    |
      | host UID      | host UID   | worker    | ready | 0    |
      | host UID      | host UID   | 1000:     | ready | 0    |
      | host UID      | host UID   | 1000:staff | ready | 0    |

  # Only after a usable image response, pass Config.Labels[devcontainer.metadata]
  # presence and raw text to slice-2's internal/engine/manifest validator. Retain
  # its profile, limits, unused pointers and manifest.metadata diagnostics; do not
  # merge hidden settings, execute them or invent a second permission profile.
  # Unlike slice-2's data-contract tests, these exercise the product binary and
  # Engine API adapter, so a missing call to the validator is observable.
  @slice-3 @ID-DOCTOR-27 @local-engine-fixture
  Scenario Outline: Validate an inspected image label and report accepted metadata as unused
    Given a doctor checkout
    And a local Engine API fixture
    And the inspected image devcontainer.metadata label is:
      """
      <label>
      """
    When itos-container runs with "doctor --json"
    Then its JSON value at "/manifest/image_metadata" is:
      """
      {"checked":true,"present":true,"unused":<unused>}
      """
    And its JSON inspection is ready without asserting approval or runtime isolation
    And its JSON effective manifest matches the checkout request without metadata merging
    And it exits with code 0
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | label                                                                                    | unused                                |
      | []                                                                                       | []                                    |
      | [{}]                                                                                     | []                                    |
      | [{"name":"image display"},{"customizations":{"vscode":{"extensions":["example.editor"]}}}] | ["/0/name","/1/customizations/vscode"] |

  # A valid first entry cannot hide an operational second entry. All response
  # fields except the label remain valid, isolating the validator wiring failure.
  @slice-3 @ID-DOCTOR-28 @local-engine-fixture
  Scenario Outline: Refuse inspected image metadata through the shared manifest validator
    Given a doctor checkout
    And a local Engine API fixture
    And the inspected image devcontainer.metadata label is:
      """
      <label>
      """
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    When itos-container runs with "doctor --json"
    Then its JSON output reports an inspected image metadata problem at "<path>" with exit 2
    And no executable marker was created
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | label                                                       | path                 |
      |                                                             |                      |
      | not-json                                                    |                      |
      | [{"containerUser":"1000"}]                                  | /0/containerUser     |
      | [{"initializeCommand":"./slice-3-record-execution"}]          | /0/initializeCommand |
      | [{"name":"display"},{"capAdd":["SYS_ADMIN"]}]                 | /1/capAdd            |

  @slice-3 @ID-DOCTOR-18 @local-engine-fixture
  Scenario Outline: Do not report readiness from an unusable cached image response
    Given a doctor checkout
    And a local Engine API fixture with image response "<response>"
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.image.inspect" with exit 75
    And its JSON value at "/manifest/image_metadata" is:
      """
      {"checked":false,"present":null,"unused":[]}
      """
    And no engine mutation or image acquisition was attempted

    Examples:
      | response                 |
      | malformed JSON           |
      | missing image ID         |
      | invalid image ID         |
      | missing Config           |
      | HTTP 500                 |

  # Stop after unsafe checkout/selection/engine prerequisites. Once an image is
  # available, collect independent refusals in order.
  # Each problem keeps its own exit; multiple inspection problems use the highest
  # numeric exit, consistent with the inherited wrapper convention. No cascaded
  # "missing image" when the engine could not be contacted.
  # Synthetic canaries are not credentials. Never copy raw engine response bodies,
  # proxy URLs, image environment, labels, config commands or helper data into
  # diagnostics. Select only the specified identity fields for success output.
  @slice-3 @ID-DOCTOR-20 @local-engine-fixture
  Scenario Outline: Keep untrusted engine content out of output and persisted diagnostics
    Given a doctor checkout
    And a local Engine API fixture with synthetic canary text in "<location>"
    When itos-container runs with "doctor --json"
    Then its JSON inspection outcome is "<outcome>" with exit <exit>
    And neither output stream nor any changed file contains the synthetic canary
    And the checkout and host control state are unchanged

    Examples:
      | location                              | outcome              | exit |
      | image environment and unrelated labels | ready               | 0    |
      | engine info proxy and warning fields   | ready               | 0    |
      | HTTP 500 error body                    | doctor.engine.inspect | 75 |
      | malformed image response body          | doctor.image.inspect | 75 |

  # User-selected endpoint text can itself contain credential-looking data. A
  # refusal names the field and transport, never echoes userinfo/query/fragment.
  @slice-3 @ID-DOCTOR-21 @local-engine-fixture
  Scenario: Refuse a credential-bearing remote endpoint without echoing its content
    Given a doctor checkout
    And DOCKER_HOST names a remote HTTPS endpoint with synthetic canaries in userinfo and query
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.engine.remote" with exit 1
    And the problem identifies the field "DOCKER_HOST"
    And neither output stream nor any changed file contains the synthetic canary
    And no endpoint connection was attempted

  # Run only in the manual macOS/Windows platform jobs with a native non-Linux
  # binary, never in the Linux engine job or ordinary Linux/mutation selection.
  # Use a portable connection recorder; no Unix socket or real engine is needed.
  # Do not add a production environment variable to fake the host platform. The
  # domain's platform cases also use value inputs and fakes in its unit tests.
  @slice-3 @ID-DOCTOR-22 @unsupported-host @manual-platform
  Scenario: Refuse an unsupported host before opening an engine connection
    Given a doctor checkout on an unsupported host
    And a connection-recording endpoint fixture
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.host.unsupported" with exit 1
    And no endpoint connection was attempted
    And the checkout and host control state are unchanged

  # Use features/README.md's cached fixture protocol in the CI engine tier. Its
  # image/ID/UID/GID harness inputs supply the normally validated manifest and
  # independent expectations; never add image or UID fields to the policy. Record
  # host, server version/API, image reference/ID and expected/actual results in CI.
  # The test runner's read-only request recorder is separate from product output;
  # it must see attempted forbidden operations, not merely compare resource counts.
  # Setup failure is a failed required CI case, not a skip. Neither scenario runs
  # a worker or establishes the later run slice's isolation properties.
  @slice-3 @ID-DOCTOR-23 @engine
  Scenario: Inspect an operator-cached image on native Docker without changing resources
    Given a CI-only doctor checkout and a preloaded native Docker worker fixture
    And a read-only engine request recorder and a snapshot of engine resources
    When itos-container runs with "doctor --json"
    Then its JSON inspection identities agree with the CI engine and cached image observations
    And it exits with code 0
    And the engine recorder observed only inspection requests
    And engine resources, checkout files and host control state are unchanged

  @slice-3 @ID-DOCTOR-24 @engine
  Scenario: Missing real cached content never triggers image acquisition
    Given a CI-only doctor checkout requesting a digest absent from native Docker
    And a read-only engine request recorder and a snapshot of engine resources
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.image.missing" with exit 3
    And the engine recorder observed only inspection requests
    And engine resources, checkout files and host control state are unchanged

  @slice-71 @ID-DOCTOR-34 @engine
  Scenario: Report the native CI engine product from actual inspection
    Given a CI-only doctor checkout and a preloaded native Docker worker fixture
    And a read-only engine request recorder and a snapshot of engine resources
    When itos-container runs with "doctor --json"
    Then its JSON engine product agrees with the native CI engine observations
    And its JSON inspection identities agree with the CI engine and cached image observations
    And the engine recorder observed only inspection requests
    And engine resources, checkout files and host control state are unchanged
