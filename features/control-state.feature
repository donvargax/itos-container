@phase-1
Feature: Doctor and approve keep control state outside another worker's checkout
  A private directory is still worker-writable when it is inside that worker's
  checkout. Inspection must refuse that location, and consent must establish
  separation atomically before publishing approval there.

  # Authorities: docs/charter.md, container-pilot.md AC-02/04/06/08/23/28,
  # docs/architecture.md (Slices), arc42 Building-block view and Recovery,
  # approval.feature, and slice-21's dependency on slice-16.
  # Draft baseline: main 88da3e19a01a26fa7171bd2bae2950d9cedb492c and
  # slice-16 21b35193274064b26f0277d0f73c2eb42a0fa992. Read that branch's
  # checkout-overlap.feature and docs/decisions/0014-checkout-admission.md before
  # implementing. Its admission lock is per selected state root; approval's
  # Store.Read/Commit currently check only the candidate checkout, never another
  # project's reservation. Its preparing, pending and completion rules still hold.
  # Coordinator q-31 accepts the executed red evidence recorded at 4d64985:
  # all 45 examples failed at behavior assertions against local recording engines.
  # No @engine scenarios or CI red run are required for this item.
  #
  # Scope and shared contract:
  # Extend shared admission to track protected control-state locations across
  # XDG_STATE_HOME selections for the effective host UID. Preserve slice-4's
  # XDG_STATE_HOME / HOME fallback for approval, snapshot and recovery storage.
  # State location remains excluded from the canonical approval fingerprint.
  # A tracked location covers the entire selected itos-container managed tree,
  # including approvals, snapshots, intents, public sessions and coordination.
  # Keep registrations after command/controller exit and after worker cleanup:
  # persistent records still need protection. No automatic relocation, deletion,
  # ownership repair, reapproval or cleanup of another project is authorized.
  #
  # Use one durable coordination anchor per effective UID, independent of project,
  # daemon, XDG_STATE_HOME and process HOME. Select
  # <host-account-home>/.local/state/itos-container/coordination through a host
  # port resolving the effective UID's account home, not USER, LOGNAME or HOME.
  # It is protected control state too. No environment/checkout override, service,
  # privileged helper or worker-visible coordination path is introduced. An
  # unavailable account home refuses with approval.state.unavailable (exit 3).
  # The Linux host adapter requires a local /etc/passwd record for the effective
  # UID, with valid numeric IDs and an absolute home. Missing/unreadable evidence
  # refuses even when os/user could synthesize an account from USER and HOME.
  # Read the seven colon-separated fields with pinned Go 1.27.3 bufio/strings;
  # os/user.LookupId cannot prove provenance, and Moby sys/user v0.4.0's parser
  # ignores numeric conversion errors. Neither meets this fail-closed boundary.
  # Reuse the existing
  # protected disk primitives, and golang.org/x/sys v0.48.0 descriptor locks.
  # Reuse Moby client v0.6.2/api v1.56.1 for existing engine inspection only.
  # Add no dependency, custom lock protocol based on PID/time, or domain import.
  #
  # Bootstrap and the shared lock:
  # The account home must already exist. Pin and validate it and its ancestors
  # without following links, using the existing protected-ancestor rules; the
  # home itself must belong to the effective UID and forbid other-user writes.
  # Never flock the home inode: other UIDs may open a 0755 or 0750 home.
  # After the read-only safety checks, a consenting writer bootstraps the fixed
  # chain with mkdir(0700), accepting EEXIST, then opens coordination with
  # O_DIRECTORY|O_NOFOLLOW and validates its descriptor's UID and exact 0700 mode.
  # Create control.lock exclusively inside it, accepting EEXIST only after opening
  # without following links and validating an owned 0600 regular single-link inode.
  # Same-user racing creators converge on that private inode; unsafe entries refuse.
  # If a peer creates the lock during unlocked writer inspection, retain pinned
  # directory checks, validate/acquire that inode and repeat inspection under it.
  # Take that file's shared/exclusive flock before catalog or selected-root locks.
  # Every wait has the 10 s call deadline, including approval reads and commits;
  # timeout is retryable approval.state.busy (75), or run.call-timeout (75) under
  # run's existing call budget. No wait uses an unbounded background context.
  # Revalidate home, coordination and lock identities after locking and publication.
  # Read-only inspection never creates a lock: an absent lock permits only safe
  # bootstrap-only or legacy-approval inspection, rechecking absence before return;
  # completed catalog/session evidence without a lock is unavailable, never repaired.
  # No common lock spans consent, engine I/O or acquiring a session operation lock.
  #
  # The fixed bootstrap footprint is the account home's .local/state/itos-container
  # tree, including coordination. Treat it as a prospective protected location
  # even with no catalog; absence is not permission to bypass initialization.
  # Before bootstrap creation, recheck the candidate, selected legacy
  # state, any existing catalog and every discoverable outstanding reservation
  # against both this footprint and the selected location BEFORE any mkdir.
  # After acquiring the private lock, repeat discovery and checks under exclusion.
  # The own-checkout, exposure and missing-evidence refusals still apply. Neither
  # an empty catalog nor a bootstrap retry can erase legacy session evidence.
  #
  # Only after consent (or validated existing approval for matching reuse/run),
  # bootstrap may create missing .local, state, itos-container and coordination
  # directories along that fixed chain, plus the private lock and self-binding publication
  # files inside coordination. This is the sole exception to claim-before-create:
  # it permits no approvals, snapshots, intents, sessions or other selected-root
  # entries yet. It applies even when HOME equals the account home and unset
  # XDG_STATE_HOME selects the bootstrap tree itself. New directories are owned
  # 0700 and records 0600 regardless of umask; existing unsafe entries refuse.
  # Pin/revalidate each created component and fsync it and its parent. Then
  # atomically publish and fsync a catalog self-binding for the WHOLE fixed tree,
  # its actual root identity, pinned ancestors and effective UID, including the
  # coordination directory identity. File fsync, rename and parent fsync must
  # finish before any ordinary selected-tree write or worker registration.
  # When selected and fixed trees coincide this one binding serves both roles;
  # do not require a second claim before creating the catalog that stores it.
  # Keep the same exclusion through subsequent enrollment/publication as below.
  #
  # Failure or controller death during bootstrap grants no approval or worker
  # launch authority. Retain surviving bootstrap entries; never delete/reset the
  # tree or change the private lock inode to retry. Admission cannot pass an initializing
  # publisher; after interruption it must complete this same protocol under the
  # private lock using validated existing approval, or refuse before registration.
  # A fresh consenting approve revalidates surviving safe directories and bindings
  # and redoes every required directory/file/parent fsync before proceeding.
  # A safe directory-only prefix or unpublished private self-binding temp file
  # is incomplete bootstrap, not a completed catalog or a worker reservation.
  # Such temp files grant no authority and are retained as non-authoritative
  # evidence. Malformed final bindings, unsafe entries or session evidence without
  # a catalog still refuse with the classifications below; retry is not repair.
  # A visible complete self-binding after uncertain parent fsync must be resynced,
  # preserving its binding and inode. Doctor may report missing approval for an
  # otherwise safe bootstrap-only tree, but never completes or fsyncs it.
  #
  # The coordination directory is reserved for catalog metadata. Reject a selected
  # managed root equal to or below that directory with approval.state.path (1)
  # before bootstrap, binding publication or selected-tree creation, even if the
  # catalog is absent. The fixed default tree and whole-component sibling paths
  # remain valid selections. Refusal must leave other checkouts usable.
  # Session and admission collection namespaces are reserved in the fixed tree
  # and every enrolled location, including pending claims. Reject a selected
  # managed root equal to or beneath either collection with approval.state.path
  # before bootstrap, binding publication or selected-tree creation. Recheck
  # discovered locations under the common lock. Whole-component siblings such
  # as sessions-more and admission-more remain valid and independently usable.
  #
  # The shared catalog binds each absolute managed location to its validated
  # filesystem identity and host UID. For an absent tree, a pending claim binds
  # the intended path and pinned existing ancestors; complete its root identity
  # before reporting publication success. Pending claims remain protective and
  # are never treated as absent. A retry may finish the same validated claim
  # under exclusion, redoing durability without changing its bound location.
  # Read the selected root as well as cataloged roots; no project/daemon filter
  # may hide another outstanding reservation.
  # A missing selected managed tree is a prospective location, not proof of safety.
  # Compare whole canonical path components: a worker root equal to or an ancestor
  # of a managed location exposes it, even before the location exists. Ordinary
  # string prefixes and equal basenames do not. Revalidate pinned ancestors and
  # existing identities through publication; a replaced path cannot redirect a
  # registration or a write. Check the coordination anchor by the same rule.
  # Preserve the own-checkout exclusion for both the selected tree and anchor.
  #
  # Treat all reservations that can still authorize a worker as blockers, from
  # preparing through uncertain cleanup, including controller loss. Reuse
  # slice-16's legacy public-record/intent/snapshot validation and proven
  # pre-create cancellation, rather than interpreting liveness or DELETE as
  # completion. Never contact another project's daemon to prove separation.
  # Selected legacy roots are inspected before enrollment, without rewriting
  # their approval or recovery records. Discovery covers roots enrolled by this
  # protocol and the explicitly selected root; it cannot discover arbitrary old
  # XDG roots never presented to it. Mixed old/new controllers and migration of
  # unseen pre-upgrade roots need a separate upgrade contract before claiming
  # host-wide protection for existing installations. Do not silently claim it here.
  #
  # Doctor is read-only, even with no catalog or selected state directories.
  # It must not create a catalog, location claim, directory or lock file, enroll
  # legacy state, repair anything, or turn missing evidence into matching approval.
  # A missing catalog and empty selected state permit read-only missing approval;
  # a root containing only valid legacy approvals can be inspected read-only and
  # enrolled by approve without rewriting those approvals. In either case,
  # a missing catalog beside existing session/admission evidence is unverifiable,
  # not evidence that no worker exists. A completed catalog entry whose target is
  # missing, replaced, unsafe or unreadable also refuses; do not forget the entry.
  # Policy-only and manifest-only doctor retain their file-only scope and never
  # resolve the account home or read this catalog.
  #
  # Approve checks separation on inspection, including an otherwise matching
  # approval, then again inside publication's shared transaction after consent.
  # A matching, safely separated legacy approval may enroll its location without
  # another prompt or approval rewrite; generation, bytes, inode and mtime stay
  # unchanged. No consent or a declined review creates no coordination state.
  # Do not hold the shared lock while awaiting consent or inspecting an engine.
  #
  # Location enrollment, conflict checking and approval publication serialize
  # with slice-16's worker registration across state roots and processes. Except
  # for the fixed bootstrap entries above, before creating any selected managed
  # entry or approval temp file, durably claim its intended location under that
  # shared exclusion. Keep the claim and exclusion through approval file fsync,
  # rename and parent fsync. A failed or interrupted
  # publication must not expose an untracked approval or report success; retain
  # conservative location evidence on uncertain writes. Reuse existing compare-
  # generation and complete-old-or-new approval publication semantics. Retrying
  # must re-establish durability, never delete evidence to get a fresh attempt.
  # Newly enrolled roots participate in the common worker-admission transaction;
  # a per-root lock or process mutex alone cannot implement this contract.
  #
  # This item supplies the catalog and atomic publication/registration exclusion.
  # Reject a candidate checkout equal to or containing any cataloged location,
  # including pending claims, before read or write authority. This extends the
  # own-checkout state.path exclusion to every retained location, even with no
  # outstanding worker or a different selected state root. Recheck under the
  # common lock when publication follows run preflight. Preserve path-component
  # boundaries: textual prefixes and equal basenames alone do not expose state.
  # Run preserves the shared approval.state.path diagnostic at preflight; a
  # refusal after preflight uses its existing run.ownership-unsafe classification.
  # Slice-22 supplies broader mount enforcement and real mount evidence. Slice-23
  # checks separation before trusting recovery records. CONTROL-06 cancels its
  # waiting contender before releasing publication: it tests the transaction,
  # not that later mount decision. No runtime-isolation claim is added here.
  #
  # Known exposure uses approval.state.exposed, exit 1, approval.status invalid,
  # with a safe field/path subject and guidance to choose a location outside
  # worker checkouts or finish recovery from the blocking worker's original
  # checkout. Reapproval alone cannot fix exposure. No force/auto-stop suggestion,
  # raw record, environment value, argv or engine body belongs in the diagnostic.
  # JSON retains schema 1, ok=false and complete rule/exit/message/fix problems;
  # plain output uses the same rule and meaning. Preserve the independently
  # validated candidate when available, never report matching or success.
  # Catalog symlinks/substitution use approval.state.path (1); unsafe owner,
  # mode, file type or hard links use approval.state.unsafe (1); malformed or
  # inconsistent bindings use approval.state.invalid (1); missing required or
  # unreadable evidence uses approval.state.unavailable (3); failed durable
  # publication uses approval.state.write (75). Existing prerequisite/usage
  # precedence remains. Failure never authorizes a catalog repair or engine action.
  #
  # Keep doctor and approve vertical slices thin. Shared decisions, ports,
  # I/O-free porttest fakes and disk adapters belong in engine packages. Factor
  # reusable admission below approval/session if needed to avoid a dependency
  # cycle; neither engine nor a slice may import a sibling slice. Only cmd binds
  # adapters. Run the same separation/publication contracts against memory and
  # disk, including interleavings, bootstrap interruption and write faults.
  # Record the coordination change
  # and affected arc42 sections in a decision with the implementation, as required
  # by the charter; this draft changes only this feature file.
  #
  # Fixture and red-first handoff (ALL step sentences in this file are NEW):
  # Reuse approval_fixture_test.go's independent canonical oracle and seed data,
  # approval_steps_test.go / approval_assertions_test.go's command/result handling,
  # and slice-16's overlap_fixture_test.go / overlap_steps_test.go plus recovery
  # syscall observers. Do not reuse overlapSetup's single shared state root.
  # Givens create ordinary disjoint Git checkouts P (inspected) and W (worker),
  # policies/manifests, private temporary state roots and recording Unix HTTP
  # Engine API fixtures. Seed W's matching approval independently. P's selected
  # itos-container path is equal to or beneath W's checkout as the row says;
  # W's state and the account coordination anchor are outside both checkouts.
  # Seed any prior P record directly, without enrolling its exposed location.
  # This exercises inspection of preexisting exposed state, not its authorization.
  # No Given invokes the product or checks an outcome. Fault Givens only install
  # fixture records, fault plans, descriptors and barriers; actions occur in When.
  # CONTROL-10/11 instead create only P, its ordinary inputs and API fixture,
  # and a private existing account home outside P. Set child HOME to exactly
  # that home, REMOVE XDG_STATE_HOME, and leave .local and all managed state
  # absent. Do not seed a catalog, approval or worker, nor precreate directories
  # to make a lock available. Fault plans affect only bootstrap operations;
  # ordinary approval storage and candidate inspection remain healthy.
  #
  # Use a test-only cmd assembly that substitutes the account-home lookup with
  # a temporary host-account-home. Apart from that input and specified faults/
  # barriers, use real command composition, protected disk adapters and SDK
  # against local HTTP fixtures. No production testing flag.
  # All child HOME/XDG selections, catalog roots and sockets stay under the
  # scenario's private parent; none may consult/write the person's actual state.
  # Test the production account-home adapter/wiring separately with read-only
  # lookup/port contracts. Existing approval/run harnesses need the same isolation
  # when the common anchor is wired; setting child HOME alone no longer isolates it.
  # Exact fingerprints come from fixture values, never a successful doctor call.
  # No real daemon, credentials, privileged process or host checkout helper runs.
  # These Linux amd64 local Engine API cases are not @engine scenarios.
  #
  # When starts W through the product and retains every output, exit, journal
  # and publication observation. Unexpected refusal, early exit or missing
  # barrier is data for Then, not an assertion in setup/action. Bounded barriers
  # observe actual inspection/publication syscalls or test-only storage seams;
  # no sleeps and no fake verdicts. Competing commands are separate processes.
  # Stop-only faults must leave candidate prerequisite inspection usable.
  # Prove each W reservation/activity and full-ID binding in Then, so a failed
  # worker launch cannot count as separation evidence. For CONTROL-03's preparing
  # row, prove durable registration/intent and zero creates instead of activity.
  # Preserve snapshot/intent/public ownership and approvals, with only legitimate
  # progress/completion changes allowed. Attribute engine operations by command.
  # Doctor/approve send inspections only: no worker mutation, acquisition or probe.
  #
  # Capture checkout/state inventories immediately before the inspected command,
  # excluding only fixture journals and independently verified worker progress.
  # Check bytes, modes, owners, link targets, record inode/mtime and new entries;
  # do not whitelist arbitrary changes under a coordination directory. Positive
  # publication assertions independently decode the location bindings and approval,
  # and observe successful file/parent fsync before approval becomes visible.
  # For bootstrap, observe private-file exclusion after safe mkdir bootstrap, each
  # new directory/parent fsync, the complete self-binding's file/parent fsync,
  # and only then the first approvals-directory or approval-temp creation. Record
  # actual syscall/storage events; a missing event fails Then, never the action.
  # Bootstrap fault retries keep every surviving directory and completed binding
  # inode. Fresh-process doctor/retry checks run after the first process exits;
  # invent neither power-loss evidence nor success from mere file visibility.
  # Refusal needs the exact classified problem and no unauthorized state effects,
  # never just a nonzero exit. Safe controls use the same path and remain separate
  # from W by whole components (work-more versus work, and equal basenames).
  #
  # Commit definitions red first while these tags remain @wip. Temporarily remove
  # @wip for local assertion-level red, then implement and obtain green. Each
  # scenario's expected first failing Then is documented beside it. An undefined
  # step, setup failure or an already-passing control is not red evidence.

  # PRRT_kwDOVkB0ws61IKmj: a checkout below a protected tree can expose its
  # approvals collection. Each first Then fails on the old successful inspection
  # or publication, or on worker authority granted before/after preflight.
  @slice-21 @ID-CONTROL-19 @local-engine-fixture
  Scenario Outline: A checkout inside protected state cannot be inspected or approved
    Given a control-state fixture with P checkout at the approvals collection of the "<location>" managed tree
    When P inspects that selection with "<command>" using valid approval inputs
    Then P reports approval.state.path with exit 1 and invalid approval
    And the namespace refusal creates no bootstrap binding or selected-tree entry and preserves existing state

    Examples:
      | location | command |
      | selected | doctor  |
      | selected | approve |
      | fixed    | doctor  |
      | fixed    | approve |
      | enrolled | doctor  |
      | enrolled | approve |

  @slice-21 @ID-CONTROL-20 @local-engine-fixture
  Scenario Outline: Retained control state blocks a checkout nested inside it at admission
    Given a control-state fixture with P approval "absent" and managed location "above W root" relative to W on "distinct daemons"
    When P publishes approval before W admission using the "<schedule>" schedule
    Then P approval succeeds and W reports "<rule>" with exit 1 before registration or engine mutation
    And W preserves the enrolled catalog approvals and both projects without creating launch authority

    Examples:
      | schedule        | rule                 |
      | fresh run       | approval.state.path  |
      | after preflight | run.ownership-unsafe |

  # PRRT_kwDOVkB0ws61F-IT: ordinary state entries inside sessions or admission
  # poison subsequent reservation scans. Each first Then must fail on the old
  # implementation's successful doctor inspection or approval publication.
  @slice-21 @ID-CONTROL-18 @local-engine-fixture
  Scenario Outline: Selected state cannot occupy session or admission collection namespaces
    Given a control-state fixture selecting "<collection>" at "<depth>" depth in the "<location>" managed tree
    When P inspects that selection with "<command>" using valid approval inputs
    Then P reports approval.state.path with exit 1 and invalid approval
    And the namespace refusal creates no bootstrap binding or selected-tree entry and preserves existing state
    When fresh commands select collection-prefix siblings of the "<location>" managed tree
    And fresh commands select the default tree a catalog-prefix sibling and another checkout's safe state
    Then all safe selections remain usable without engine mutation or checkout execution

    Examples:
      | location          | collection | depth  | command |
      | absent fixed      | sessions   | direct | doctor  |
      | absent fixed      | sessions   | direct | approve |
      | absent fixed      | sessions   | nested | doctor  |
      | absent fixed      | sessions   | nested | approve |
      | absent fixed      | admission  | direct | doctor  |
      | absent fixed      | admission  | direct | approve |
      | absent fixed      | admission  | nested | doctor  |
      | absent fixed      | admission  | nested | approve |
      | initialized fixed | sessions   | direct | doctor  |
      | initialized fixed | sessions   | direct | approve |
      | initialized fixed | sessions   | nested | doctor  |
      | initialized fixed | sessions   | nested | approve |
      | initialized fixed | admission  | direct | doctor  |
      | initialized fixed | admission  | direct | approve |
      | initialized fixed | admission  | nested | doctor  |
      | initialized fixed | admission  | nested | approve |
      | enrolled          | sessions   | direct | doctor  |
      | enrolled          | sessions   | direct | approve |
      | enrolled          | sessions   | nested | doctor  |
      | enrolled          | sessions   | nested | approve |
      | enrolled          | admission  | direct | doctor  |
      | enrolled          | admission  | direct | approve |
      | enrolled          | admission  | nested | doctor  |
      | enrolled          | admission  | nested | approve |

  # PRRT_kwDOVkB0ws61FzgB: selecting catalog metadata as the state parent can
  # poison every later account-wide transaction. The first Then fails because
  # doctor reports missing approval or approve publishes into the catalog.
  @slice-21 @ID-CONTROL-17 @local-engine-fixture
  Scenario Outline: Selected state cannot occupy the coordination catalog namespace
    Given a control-state fixture with an "<catalog>" catalog and XDG_STATE_HOME "<selection>" inside its metadata namespace
    When P inspects that selection with "<command>" using valid approval inputs
    Then P reports approval.state.path with exit 1 and invalid approval
    And the namespace refusal creates no bootstrap binding or selected-tree entry and preserves existing state
    When fresh commands select the default tree a catalog-prefix sibling and another checkout's safe state
    Then all safe selections remain usable without engine mutation or checkout execution

    Examples:
      | catalog     | selection     | command |
      | absent      | catalog       | doctor  |
      | absent      | catalog       | approve |
      | absent      | catalog child | doctor  |
      | absent      | catalog child | approve |
      | initialized | catalog       | doctor  |
      | initialized | catalog       | approve |
      | initialized | catalog child | doctor  |
      | initialized | catalog child | approve |

  # PRRT_kwDOVkB0ws61FpuQ: publication can precede an exposing worker. The second
  # schedule holds W after preflight so admission must rediscover P's binding.
  # Both schedules currently grant worker authority instead of the refusal Then.
  @slice-21 @ID-CONTROL-16 @local-engine-fixture
  Scenario Outline: Retained control state blocks a later exposing checkout
    Given a control-state fixture with P approval "absent" and managed location "<location>" relative to W on "distinct daemons"
    When P publishes approval before W admission using the "<schedule>" schedule
    Then P approval succeeds and W reports "<rule>" with exit 1 before registration or engine mutation
    And W preserves the enrolled catalog approvals and both projects without creating launch authority

    Examples:
      | location        | schedule        | rule                  |
      | equal to W root | fresh run       | approval.state.path   |
      | below W root    | fresh run       | approval.state.path   |
      | equal to W root | after preflight | run.ownership-unsafe  |
      | below W root    | after preflight | run.ownership-unsafe  |

  # The production host observation is tested read-only, without the fixture's
  # substituted account port. Child-only syscall faults hide account evidence;
  # no host account file or real control-state folder is changed.
  @slice-21 @ID-CONTROL-15 @local-engine-fixture
  Scenario Outline: Environment values cannot replace missing account database evidence
    Given a read-only production account lookup fixture whose account database is "<database>"
    When two fresh CGO-disabled account lookups use different HOME USER and LOGNAME values
    Then both lookups report state.unavailable without selecting a home or creating control state

    Examples:
      | database   |
      | empty      |
      | unreadable |

  # Read-only location inspection. Today doctor reports missing/matching and
  # exit 0 because it compares the managed path only with P's disjoint checkout.
  @slice-21 @ID-CONTROL-01 @local-engine-fixture
  Scenario Outline: Doctor refuses prospective and existing state inside another worker checkout
    Given a control-state fixture with P approval "<approval>" and managed location "<location>" relative to W on "<engines>"
    When W starts and a fresh P doctor inspects that location in "<format>"
    Then W has an outstanding owned worker and P reports approval.state.exposed with exit 1 instead of usable approval
    And the doctor invocation leaves all checkout control-state and outside-target entries unchanged
    When a fresh P doctor selects a missing safe textual-prefix state root while W remains active
    Then doctor reports missing approval with exit 0 without enrolling or creating that safe location
    And neither doctor invocation mutates an engine or executes checkout code

    Examples:
      | approval | location        | engines          | format |
      | absent   | equal to W root | shared daemon    | plain  |
      | absent   | below W root    | distinct daemons | JSON   |
      | matching | below W root    | shared daemon    | plain  |
      | matching | equal to W root | distinct daemons | JSON   |

  # Publication and the matching fast path both need inspection. Today approve
  # either writes into W's checkout or returns matching without checking W.
  @slice-21 @ID-CONTROL-02 @local-engine-fixture
  Scenario Outline: Consent cannot publish or reuse worker-exposed approval
    Given a control-state fixture with P approval "<approval>" and managed location "<location>" relative to W on "<engines>"
    When W starts and P approve receives its independently calculated exact fingerprint in "<format>"
    Then W has an outstanding owned worker and P reports approval.state.exposed with exit 1 instead of usable approval
    And P creates no managed directory location claim lock file or approval temp file and preserves any prior approval exactly
    And W retains its full ID activity and original protected ownership without an approve-triggered engine mutation

    Examples:
      | approval | location        | engines          | format |
      | absent   | below W root    | shared daemon    | JSON   |
      | absent   | equal to W root | distinct daemons | plain  |
      | changed  | below W root    | distinct daemons | JSON   |
      | matching | below W root    | shared daemon    | JSON   |
      | matching | equal to W root | distinct daemons | plain  |

  # PRRT_kwDOVkB0ws61Iu4r: a worker admitted before the selection compared the
  # selected tree with its root one way, so state whose approvals collection IS
  # the worker checkout passed. Enrolling it then writes every project's approvals
  # into that read/write workspace. Each first Then fails on the old successful
  # inspection or publication; W is active and P's selection is above W's root.
  @slice-21 @ID-CONTROL-21 @local-engine-fixture
  Scenario Outline: Doctor refuses state above an active worker checkout
    Given a control-state fixture with P approval "<approval>" and managed location "above W root" relative to W on "<engines>"
    When W starts and a fresh P doctor inspects that location in "<format>"
    Then W has an outstanding owned worker and P reports approval.state.exposed with exit 1 instead of usable approval
    And the doctor invocation leaves all checkout control-state and outside-target entries unchanged
    When a fresh P doctor selects a missing safe textual-prefix state root while W remains active
    Then doctor reports missing approval with exit 0 without enrolling or creating that safe location
    And neither doctor invocation mutates an engine or executes checkout code

    Examples:
      | approval | engines          | format |
      | absent   | shared daemon    | plain  |
      | absent   | distinct daemons | JSON   |
      | matching | shared daemon    | JSON   |

  @slice-21 @ID-CONTROL-22 @local-engine-fixture
  Scenario Outline: Consent cannot publish into state above an active worker checkout
    Given a control-state fixture with P approval "<approval>" and managed location "above W root" relative to W on "<engines>"
    When W starts and P approve receives its independently calculated exact fingerprint in "<format>"
    Then W has an outstanding owned worker and P reports approval.state.exposed with exit 1 instead of usable approval
    And P creates no managed directory location claim lock file or approval temp file and preserves any prior approval exactly
    And W retains its full ID activity and original protected ownership without an approve-triggered engine mutation

    Examples:
      | approval | engines          | format |
      | absent   | shared daemon    | JSON   |
      | absent   | distinct daemons | plain  |
      | changed  | distinct daemons | JSON   |
      | matching | shared daemon    | plain  |

  # Reuse slice-16's completion semantics, including retained controller-loss
  # evidence. Today none of these reservations is consulted by doctor/approve.
  # The post-recovery success is a control, not a second red requirement.
  @slice-21 @ID-CONTROL-03 @local-engine-fixture
  Scenario Outline: Separation remains unproven until every exposing reservation is completed
    Given a control-state fixture whose W reservation will be "<condition>" and whose P managed location is below W
    When W reaches that condition and P invokes "<command>" with valid approval inputs from a different state root
    Then the exposing reservation is evidenced and P reports approval.state.exposed with exit 1 without trusting or publishing approval
    And P leaves W ownership evidence and all existing approval bytes unchanged
    When the fixture clears its fault and product recovery completes every W reservation before fresh P approval
    Then P publishes matching approval only after durable completion and retains W approvals snapshots and completed recovery records

    Examples:
      | condition                                               | command |
      | preparing after registration before create              | doctor  |
      | preparing after registration before create              | approve |
      | controller absent with worker running                   | doctor  |
      | controller absent with resource observation unavailable | approve |
      | DELETE acknowledged but full worker ID still present    | doctor  |
      | resource absent but completion publication failed       | approve |
      | one of two same-root sessions completed                 | approve |

  # No catalog lock may span the terminal wait. Today W can start while the
  # review is open and the resumed approval still writes into its checkout.
  @slice-21 @ID-CONTROL-04 @local-engine-fixture
  Scenario: A worker admitted during terminal review invalidates the proposed state location
    Given a control-state review fixture with an absent P approval and a prospective location below W
    When P shows its terminal review and W starts from another state root before the fixture answers yes
    Then W is independently active before consent and P reports approval.state.exposed with exit 1 after consent
    And the unanswered review created no coordination or approval state
    And the refused approval adds no state beneath W and neither changes nor stops W

  # Pause AFTER final input reinspection, BEFORE entering the shared publication
  # transaction. This defeats a check added only to Service.Inspect. Today
  # Store.Commit publishes without consulting W even after W has registered.
  @slice-21 @ID-CONTROL-05 @local-engine-fixture
  Scenario Outline: Publication rechecks separation after another process wins worker admission
    Given a control-state fixture configured to pause P publication after final reinspection with "<engines>"
    When P pauses at that barrier and W becomes durably admitted from another state root before P resumes
    Then the admitted W reservation is evidenced and resumed P reports approval.state.exposed with exit 1 before any selected-state write
    And the race leaves no P approval or location enrollment beneath W and preserves W original ownership

    Examples:
      | engines          |
      | shared daemon    |
      | distinct daemons |

  # Pause immediately before the first selected-tree mutation, AFTER P has
  # acquired its publication transaction. The red baseline's beforePublish seam
  # is usable with a precreated empty project directory. W must reach its
  # admission attempt, not be blocked by a readiness fault. Complete W preflight
  # before P acquires publication exclusion, holding W just before admission.
  # Observe the actual cross-process lock attempt; cancel W while P is still
  # held, then release P.
  # Today W registers/creates while P is paused under only its project lock.
  @slice-21 @ID-CONTROL-06 @local-engine-fixture
  Scenario: A publishing approval excludes concurrent worker registration across state roots
    Given a control-state fixture configured to pause P inside publication before its first selected-tree mutation
    When an independent W run finishes preflight before P holds publication and then attempts admission from another state root
    Then W reaches admission but obtains no registration or create authority while P holds publication exclusion
    When the waiting W invocation is cancelled before the fixture releases P publication
    Then P publishes one complete matching approval after a durable protected location claim and W has no worker or launch continuation
    And P publication changes only its recorded location and approval while unrelated state remains intact

  # Defects affect shared discovery, not P's current approval record or normal
  # input/engine prerequisites. Other-root defects use a cataloged OTHER root;
  # the missing-catalog row instead seeds valid legacy sessions in P's selected
  # tree. Today's commands ignore each defect and succeed. The final file-only
  # calls are unchanged-scope controls. Inject the unreadable-reservation error
  # after successful metadata checks; unsafe permissions are a different case.
  @slice-21 @ID-CONTROL-07 @local-engine-fixture
  Scenario Outline: Unverifiable shared location tracking refuses inspection and publication
    Given a control-state fixture with shared tracking defect "<defect>" outside P active approval record
    When fresh P doctor and exact-fingerprint approve inspect the defect as JSON
    Then both commands report "<rule>" with exit <exit> and invalid approval without a successful publication
    And both commands preserve all state defects targets and prior records without repair or engine mutation
    When P invokes policy-only and manifest-only doctor against the same fixture
    Then both file-only inspections succeed without account-home lookup or shared-state access

    Examples:
      | defect                                                 | rule                       | exit |
      | coordination ancestor is a symlink                     | approval.state.path        | 1    |
      | coordination anchor is below P checkout                | approval.state.path        | 1    |
      | cataloged root was replaced at the same path           | approval.state.path        | 1    |
      | location record has a second hard link                 | approval.state.unsafe      | 1    |
      | coordination directory permits another user to write   | approval.state.unsafe      | 1    |
      | location record binds another effective UID            | approval.state.invalid     | 1    |
      | location record is truncated                           | approval.state.invalid     | 1    |
      | previously cataloged root is absent                    | approval.state.unavailable | 3    |
      | cataloged reservation cannot be read                   | approval.state.unavailable | 3    |
      | catalog is absent beside selected legacy session state | approval.state.unavailable | 3    |
      | host account home lookup is unavailable                | approval.state.unavailable | 3    |

  # bug-19. A catalog binding whose recorded inode no longer matches the
  # directory at its path (validateLocation in internal/engine/approval/disk/
  # control.go) refuses with approval.state.path, exit 1. Today the problem says
  # only "Approval state path is unsafe or was substituted" and advises a stable
  # tree without symbolic links: it names neither the changed directory nor
  # what to move, so the person cannot repair it without reading the code.
  # Rule and exit are unchanged; only what the problem says changes.
  #
  # Decided for this item:
  # - Scope is the identity mismatch alone: a bound ancestor, or the bound
  #   location itself, whose inode differs from the directory now at that path.
  #   Every other state.path cause (symbolic links, state inside a checkout,
  #   reserved namespaces, a change during the transaction) keeps today's
  #   message and fix and gets no path; this item specifies nothing for them.
  # - The changed path is the first recorded ancestor, from / downwards, whose
  #   inode differs: the directory that was replaced, not the location below
  #   it. When several bindings mismatch, the problem names one of them; each
  #   rerun after a repair names the next.
  # - The repair entry depends on which binding failed. For a binding of an
  #   enrolled location, it is that location's record file in the account's
  #   coordination directory (<sha256 of the JSON path>.json), which the person
  #   moves out of the coordination directory; unknown names there are refused,
  #   so moving it within the directory does not repair anything. For the fixed
  #   tree's self-binding, which binds the coordination directory itself, it is
  #   the whole fixed tree, <account home>/.local/state/itos-container, which the
  #   person moves aside, for example by renaming it.
  # - The problem names the paths as text and in JSON. JSON keeps rule, exit
  #   and field "approval", and adds "path": the changed absolute host path,
  #   unquoted. The message names the changed path; the fix names the repair
  #   entry. In both, a path is written as Go's strconv.Quote gives it, so a
  #   control character in a path cannot start a new output line, and the
  #   fixture's ASCII paths appear as "<path>" with double quotes.
  #   Message: Approval state path "<changed>" no longer has the identity the
  #   control-state catalog recorded. Fix for a location: restore the original
  #   directory at "<changed>", or, after confirming no worker uses state
  #   recorded under "<location>", move its catalog record "<record>" out of the
  #   coordination directory; then inspect again with itos container doctor.
  #   Fix for the fixed tree: restore the original directory at "<changed>", or,
  #   after confirming no worker runs on this account, move "<fixed tree>"
  #   aside; then inspect again with itos container doctor. Assertions check
  #   the quoted paths, the JSON path and "itos container doctor", not whole
  #   sentences. The fix does not ask for itos container approve: run's help
  #   already says approve cannot fix approval.state.path, and the doctor run it
  #   asks for reports a missing approval when the person must approve again.
  # - Plain doctor and approve keep their "<rule>: <message>; <fix>" line, so
  #   the message must contain no "; ". Run keeps its own line through its shared
  #   prerequisite presenter, with the changed path as its quoted subject:
  #   approval.state.path "<changed>": <message>; <fix>. It does not
  #   concatenate the field and the path.
  # - The detail travels with the failure through the approval Control port.
  #   The I/O-free porttest fake and the disk adapter both supply it, and the
  #   shared control contract checks it against each. No slice imports another,
  #   and nothing reads the detail from a global or the environment.
  # - The product repairs nothing. Moving the record or the tree aside is the
  #   person's act, and the fixture plays the person in the final When.
  # - Update docs/CONFIG.md's catalog paragraph (the one about a directory
  #   recreated at the same path) to say the diagnostic names the changed
  #   directory and the entry to move aside.
  #
  # Fixture: reuse CONTROL-07's controlTrackingDefect, its OTHER location (W's
  # selected itos-container tree, cataloged with the fixed tree), its doctor and
  # approve steps and its inventory. The first row is CONTROL-07's existing
  # defect. The step commit adds the other two defects to the same Given:
  # - "parent of a cataloged root was replaced at the same path" renames OTHER's
  #   parent to <parent>-original and creates a new 0700 parent and a 0700 OTHER
  #   inside it, so the first mismatch is the parent;
  # - "coordination directory was replaced with copies of its records" renames
  #   coordination to <account home>/coordination-original, which is outside the
  #   state tree, then creates a new 0700 coordination and copies self.json, the
  #   OTHER record and control.lock into it as 0600 single-link files. The self-
  #   binding then mismatches at coordination, and the OTHER record still matches.
  # The table names resolve to fixture paths. "cataloged root" is OTHER,
  # "cataloged root's parent" is filepath.Dir(OTHER), "coordination directory"
  # is f.coordination(), "cataloged root's location record" is
  # f.coordination()/approvalHash(OTHER).json, and "fixed state tree" is
  # f.fixedRoot(). Run uses CONTROL-24's runEnv invocation with W absent. Plain
  # approve passes --fingerprint without --json. The final When moves a record to
  # <account home>/moved-record.json, and the fixed tree to
  # <account home>/.local/state/itos-container.moved. P's approval lives in its
  # own selected tree, which is never cataloged here, so after either move fresh
  # doctor sees matching legacy approval and approve enrolls it without
  # rewriting it. The last Then compares against an inventory taken right after
  # the move. The moved entry, at its new path, and the changed directory, which
  # in the last row moved with the tree, keep their identities and contents.
  #
  # Red: the "<defect>" setups and the first Then already pass today, the second
  # row through the same inode check. The first failing step is "both problems
  # name ...": the JSON problem has no path, and its message and fix name no
  # path. The later Thens are not red evidence.
  # The implementer may commit freely in its workspace; the host makes the
  # landing commits.
  @bug-19 @ID-CONTROL-27 @local-engine-fixture
  Scenario Outline: A catalog identity mismatch names the changed directory and the entry to move aside
    Given a control-state fixture with shared tracking defect "<defect>" outside P active approval record
    When fresh P doctor and exact-fingerprint approve inspect the defect as JSON
    Then both commands report "approval.state.path" with exit 1 and invalid approval without a successful publication
    And both problems name the "<changed>" as the changed path and the "<repair>" as the entry to move aside
    And both commands preserve all state defects targets and prior records without repair or engine mutation
    When P invokes plain doctor, plain exact-fingerprint approve and run against the same defect
    Then each reports approval.state.path with exit 1 naming the "<changed>" and the "<repair>" without repair or engine mutation
    When the fixture moves the "<repair>" aside and fresh P doctor as JSON and terminal approve inspect again
    Then both report matching approval with exit 0 and P approval keeps its generation and bytes
    And neither command changed the "<changed>" or the moved "<repair>"

    Examples:
      | defect                                                         | changed                 | repair                           |
      | cataloged root was replaced at the same path                   | cataloged root          | cataloged root's location record |
      | parent of a cataloged root was replaced at the same path       | cataloged root's parent | cataloged root's location record |
      | coordination directory was replaced with copies of its records | coordination directory  | fixed state tree                 |

  # q-35 supersedes CONTROL-10's original home-lock ordering. The fixed private
  # bootstrap chain precedes exclusion; self-binding and approval remain inside
  # it. The later doctor and matching-reuse checks retain no-write guarantees.
  # Smoke: first approval durably bootstraps the default control tree under account-home exclusion
  # and fresh inspection and reuse preserve its bindings
  @smoke
  @slice-21 @ID-CONTROL-10 @local-engine-fixture
  Scenario: First approval bootstraps private coordination before publishing its default-tree catalog
    Given a first-approval control-state fixture with HOME equal to the account home and XDG_STATE_HOME unset and no state directories
    When P consents at a terminal in a fresh process
    Then P validates private bootstrap entries before taking private coordination exclusion through approval publication and completes durable self-binding before any ordinary state write
    And P reports matching approval with exit 0 and exactly generation 1 beneath the default tree bound in its own catalog
    And only the fixed bootstrap chain self-binding and P approval were created with private ownership and no engine mutation or checkout execution
    When the approval process has exited and fresh P doctor and matching approve use the same default layout
    Then both report matching approval with exit 0 while the completed self-binding and approval keep their bytes identities and generation
    And the fresh doctor writes nothing and the matching approve uses the same private coordination lock without creating a duplicate location binding

  @slice-21 @ID-CONTROL-14 @local-engine-fixture
  Scenario: A first writer joins a private lock created by a peer during unlocked inspection
    Given a first-approval control-state fixture with HOME equal to the account home and XDG_STATE_HOME unset and no state directories
    When P consents and a peer creates and holds the private lock after P completes unlocked bootstrap inspection
    Then P joins the peer's exclusion and publishes generation 1 after release without replacing the private lock

  # Faults never target ordinary approval writes. Today's untracked approval
  # succeeds, so the exact state.write refusal is the first failing Then in
  # every row. The binding-parent-fsync row leaves a visible complete binding;
  # retries must resync it without replacement, not treat visibility as durability.
  @slice-21 @ID-CONTROL-11 @local-engine-fixture
  Scenario Outline: Failed default-tree bootstrap retains evidence for a safe fresh retry
    Given a first-approval control-state fixture with HOME equal to the account home and XDG_STATE_HOME unset and no state directories
    And default-tree bootstrap has fault "<fault>" while ordinary approval writes remain healthy
    When P consents at a terminal in a fresh process
    Then P reports approval.state.write with exit 75 and no approval directory record or temp file was created
    And only safe bootstrap entries may remain with no engine mutation or checkout change
    When the failed process has exited and the fixture clears only the fault before fresh P doctor and terminal approval
    Then doctor reports missing approval with exit 0 and writes nothing before approval completes durable bootstrap and publishes generation 1
    And the retry preserves surviving bootstrap identities and completed binding bytes while redoing required fsyncs before any ordinary state write

    Examples:
      | fault                         |
      | coordination directory create |
      | coordination directory fsync  |
      | coordination parent fsync     |
      | self-binding record write     |
      | self-binding file fsync       |
      | self-binding rename           |
      | self-binding parent fsync     |

  # Faults target ONLY the location transaction. P's old approval and its normal
  # store operations remain healthy. Today no location publication occurs, so
  # these injected failures cannot prevent a successful untracked approval.
  @slice-21 @ID-CONTROL-08 @local-engine-fixture
  Scenario Outline: Approval cannot precede durable protection of its state location
    Given a safe control-state publication fixture with prior P approval and location fault "<fault>"
    When P consents to changed settings while the location fault is active
    Then P reports approval.state.write with exit 75 before creating or replacing an approval record
    And the prior approval bytes generation inode and mtime remain unchanged and no untracked approval is visible
    When the fixture clears only the fault and a fresh P process repeats the same consent
    Then P durably enrolls the selected location before publishing the complete next approval generation without discarding earlier location evidence

    Examples:
      | fault                       |
      | location record write       |
      | location record file fsync  |
      | location publication rename |
      | location parent fsync       |

  # The new positive behavior is persistent, shared enrollment, not merely
  # successful approval (which already works). Today no shared location record
  # is published. Child HOME is deliberately distinct from the fixture's fixed
  # account home, and both roots must remain discoverable after process exit.
  @slice-21 @ID-CONTROL-09 @local-engine-fixture
  Scenario Outline: Safe independent state roots stay tracked across environment selections
    Given safe independent control-state projects with "<layout>" and one preexisting matching approval
    When an unrelated W worker stays active while fresh approval processes use distinct XDG state homes and different child HOME values
    Then both selected locations have durable bindings in the same effective-user catalog before successful approval results
    And both approvals match their independent candidates while the preexisting approval keeps its generation bytes inode and mtime
    And W retains its original full ID activity and ownership through both publications
    When all approval processes exit and a fresh doctor selects an empty third state root using the HOME fallback
    Then doctor reports missing approval with exit 0 and writes nothing while both earlier location bindings and approvals remain intact
    And selecting a state root changes neither the independently calculated candidate fingerprint nor the authority of approvals in other roots

    Examples:
      | layout                                         |
      | state path shares only a textual prefix with W |
      | disjoint project paths have equal basenames    |

  # A read-only home descriptor models the locking capability of another UID on
  # a 0755 home. flock conflicts depend on the inode, not the holder's UID.
  @slice-21 @ID-CONTROL-12 @local-engine-fixture
  Scenario Outline: Another UID's home-directory lock cannot delay control commands
    Given a first-approval control-state fixture with HOME equal to the account home and XDG_STATE_HOME unset and no state directories
    And a readable account home and valid inputs for locked-home "<command>"
    When P invokes "<command>" while an independent read-only descriptor holds the home lock
    Then the command makes its expected progress before the home lock is released

    Examples:
      | command |
      | doctor  |
      | approve |
      | run     |

  @slice-21 @ID-CONTROL-13 @local-engine-fixture
  Scenario Outline: Contended private coordination locks have a retryable call deadline
    Given a first-approval control-state fixture with HOME equal to the account home and XDG_STATE_HOME unset and no state directories
    And valid "<command>" inputs and a private coordination lock held by another process
    When P invokes "<command>" while that private lock remains held
    Then P reports "<rule>" with exit 75 within the ten-second call budget without writes or worker creation

    Examples:
      | command | rule                |
      | doctor  | approval.state.busy |
      | approve | approval.state.busy |
      | run     | run.call-timeout    |

  # PRRT_kwDOVkB0ws61JLQ0: st_dev is not stable across boots (btrfs subvolumes get
  # anonymous numbers; device-mapper and NVMe minors follow activation or
  # enumeration order). Comparing a persisted device refused every doctor, approve
  # and run on the account after a renumbering, and nothing repaired the binding.
  # A binding is trusted by path and inode; the replaced-root row of CONTROL-07
  # still refuses a changed inode. The first Then fails on the old refusal with
  # approval.state.path instead of matching approval. The fixture changes only the
  # recorded device of each ancestor, in place, so inode, owner and mode are kept.
  @slice-21 @ID-CONTROL-23 @local-engine-fixture
  Scenario Outline: Renumbered filesystem devices do not invalidate enrolled control state
    Given a control-state fixture whose "<bindings>" record device numbers the live filesystem no longer uses
    When fresh P doctor as JSON and terminal approve inspect the renumbered catalog
    Then both commands report matching approval with exit 0 and no prompt
    And the renumbered bindings keep their bytes and the prior approval is unchanged without engine mutation

    Examples:
      | bindings                    |
      | fixed tree self-binding     |
      | enrolled location binding   |
      | fixed and enrolled bindings |

  # PRRT_kwDOVkB0ws61JLZm: run presented exposure as invalid approval, so a person
  # blocked by another worker was told to reapprove and approve then refused with
  # approval.state.exposed. Run must report the shared exposure diagnostic, which
  # says reapproval alone cannot resolve it. P's approval matches and W is active, so
  # nothing but the exposure can refuse P. The first Then fails on the old
  # run.approval-invalid rule and its approve guidance.
  @slice-21 @ID-CONTROL-24 @local-engine-fixture
  Scenario Outline: Run reports state exposed to an active worker without requesting reapproval
    Given a control-state fixture with P approval "matching" and managed location "<location>" relative to W on "distinct daemons"
    When W starts and a fresh P run inspects that location
    Then W has an outstanding owned worker and P run reports approval.state.exposed with exit 1 without requesting reapproval
    And P run created no engine resource and changed no control-state entry

    Examples:
      | location        |
      | below W root    |
      | equal to W root |
      | above W root    |

  # PRRT_kwDOVkB0ws61J5AN: the catalog stores each path as JSON, and encoding/json
  # replaces an invalid UTF-8 byte with U+FFFD. The binding then names a directory
  # that does not exist, the next transaction finds an enrolled location that is
  # absent, and every doctor, approve and run on the account refuses with
  # approval.state.unavailable, with nothing to repair it. A selected state tree
  # whose path is not valid UTF-8 refuses with approval.state.location (exit 2)
  # before bootstrap or any binding. The first Then fails on the old success: doctor
  # reports missing approval and approve publishes one, and the final Then fails
  # because the published binding poisons the fresh selections.
  @slice-21 @ID-CONTROL-25 @local-engine-fixture
  Scenario Outline: A state selection that is not valid UTF-8 is refused before it can poison the catalog
    Given a control-state fixture selecting state through "<source>" with a path that is not valid UTF-8
    When P inspects that selection with "<command>" using valid approval inputs
    Then P reports approval.state.location with exit 2 and invalid approval
    And the refusal creates no bootstrap binding or selected-tree entry and preserves existing state
    When fresh commands select the default tree and another checkout's safe state
    Then all safe selections remain usable without engine mutation or checkout execution

    Examples:
      | source         | command |
      | XDG_STATE_HOME | doctor  |
      | XDG_STATE_HOME | approve |
      | HOME fallback  | doctor  |
      | HOME fallback  | approve |

  # The same encoding applies to the fixed anchor, whose account home comes from
  # the local account record. A home that is not valid UTF-8 refuses with
  # approval.state.unavailable (exit 3) before any directory exists.
  @slice-21 @ID-CONTROL-26 @local-engine-fixture
  Scenario Outline: An account home that is not valid UTF-8 refuses control state before it is created
    Given a control-state fixture whose account home path is not valid UTF-8
    When P inspects that selection with "<command>" using valid approval inputs
    Then P reports approval.state.unavailable with exit 3 and invalid approval
    And the refusal creates no bootstrap binding or selected-tree entry and preserves existing state

    Examples:
      | command |
      | doctor  |
      | approve |

  # Read-only location inspection. Today doctor reports missing/matching and
  # exit 0 because it compares the managed path only with P's disjoint checkout.
  @slice-21 @ID-CONTROL-28 @local-engine-fixture
  Scenario Outline: Doctor refuses state exposed to a recorded unfinished session
    Given a control-state fixture with P approval "<approval>" and managed location "<location>" relative to W on "<engines>"
    And an earlier version of the launcher recorded a session of W that never completed
    When a fresh P doctor inspects that location in "<format>"
    Then P reports approval.state.exposed with exit 1 instead of usable approval
    And the doctor invocation leaves all checkout control-state and outside-target entries unchanged
    When a fresh P doctor selects a missing safe textual-prefix state root while that session stays recorded
    Then doctor reports missing approval with exit 0 and leaves that safe location uncreated
    And neither doctor invocation mutates an engine or executes checkout code

    Examples:
      | approval | location        | engines          | format |
      | absent   | equal to W root | shared daemon    | plain  |
      | absent   | below W root    | distinct daemons | JSON   |
      | matching | below W root    | shared daemon    | plain  |
      | matching | equal to W root | distinct daemons | JSON   |
      | absent   | above W root    | shared daemon    | plain  |
      | absent   | above W root    | distinct daemons | JSON   |
      | matching | above W root    | shared daemon    | JSON   |

  # Publication and the matching fast path both need inspection. Today approve
  # either writes into W's checkout or returns matching without checking W.
  @slice-21 @ID-CONTROL-29 @local-engine-fixture
  Scenario Outline: Consent cannot publish into state exposed to a recorded session until it is completed
    Given a control-state fixture with P approval "<approval>" and managed location "<location>" relative to W on "<engines>"
    And an earlier version of the launcher recorded a session of W that never completed
    When P approve receives its independently calculated exact fingerprint in "<format>"
    Then P reports approval.state.exposed with exit 1 instead of usable approval
    And P creates no managed directory location claim lock file or approval temp file and preserves any prior approval exactly
    When the recorded session is completed and the person approves P at a terminal
    Then P publishes the approval

    Examples:
      | approval | location        | engines          | format |
      | absent   | below W root    | shared daemon    | JSON   |
      | absent   | equal to W root | distinct daemons | plain  |
      | changed  | below W root    | distinct daemons | JSON   |
      | matching | below W root    | shared daemon    | JSON   |
      | matching | equal to W root | distinct daemons | plain  |
      | absent   | above W root    | shared daemon    | JSON   |
      | changed  | above W root    | distinct daemons | JSON   |
      | matching | above W root    | shared daemon    | plain  |

  # The new positive behavior is persistent, shared enrollment, not merely
  # successful approval (which already works). Today no shared location record
  # is published. Child HOME is deliberately distinct from the fixture's fixed
  # account home, and both roots must remain discoverable after process exit.
  @slice-21 @ID-CONTROL-31 @local-engine-fixture
  Scenario Outline: Safe independent state roots stay tracked beside a recorded session
    Given safe independent control-state projects with "<layout>" and one preexisting matching approval
    And an earlier version of the launcher recorded a session of W that never completed
    When fresh approval processes use distinct XDG state homes and different child HOME values beside that recorded session
    Then both selected locations have durable bindings in the same effective-user catalog before successful approval results
    And both approvals match their independent candidates while the preexisting approval keeps its generation bytes inode and mtime
    When all approval processes exit and a fresh doctor selects an empty third state root using the HOME fallback
    Then doctor reports missing approval with exit 0 and writes nothing while both earlier location bindings and approvals remain intact
    And selecting a state root changes neither the independently calculated candidate fingerprint nor the authority of approvals in other roots

    Examples:
      | layout                                         |
      | state path shares only a textual prefix with W |
      | disjoint project paths have equal basenames    |

  # PRRT_kwDOVkB0ws61JLZm: run presented exposure as invalid approval, so a person
  # blocked by another worker was told to reapprove and approve then refused with
  # approval.state.exposed. Run must report the shared exposure diagnostic, which
  # says reapproval alone cannot resolve it. P's approval matches and W is active, so
  # nothing but the exposure can refuse P. The first Then fails on the old
  # run.approval-invalid rule and its approve guidance.
  @slice-21 @ID-CONTROL-30 @local-engine-fixture
  Scenario Outline: Run reports state exposed to a recorded session without requesting reapproval
    Given a control-state fixture with P approval "matching" and managed location "<location>" relative to W on "distinct daemons"
    And an earlier version of the launcher recorded a session of W that never completed
    When a fresh P run inspects that location
    Then P run reports approval.state.exposed with exit 1 without requesting reapproval
    And P run created no engine resource and changed no control-state entry

    Examples:
      | location        |
      | below W root    |
      | equal to W root |
      | above W root    |
