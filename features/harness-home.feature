@phase-1
Feature: An approved persistent home for one checkout's harness
  A run can keep its harness state in a private container-managed home.
  Repeated runs of that checkout reuse it; another checkout cannot read it.
  Session cleanup retains the home without retaining a worker or temporary files.

  # Authorities: charter milestone two step 3; container-pilot AC-02/03/06/07/23/25/28;
  # architecture.md Slices; arc42 Building-block view, Foreground run, Recovery,
  # Deployment and A2; approval.feature, offline.feature, anchors.feature and
  # recovery.feature. This is slice-34's spec, not implementation or runtime proof.
  #
  # Storage selected by coordinator q-73, 2026-11-16 01:50 UTC, for the person
  # to ratify on their standing instruction; no further answer blocks building:
  # opt-in named local volume, persistent per approved
  # checkout identity, host UID/GID and local daemon. This follows the registry's
  # recommendation so a later harness can resume across runs. A tmpfs home would
  # lose those sessions. No shared cache, host-home mount, checkout state directory,
  # automatic migration or prune is introduced. Ordinary session stop and launch
  # failure paths retain even an empty or partly initialized home.
  # The person remains able to remove engine resources outside this CLI; a missing
  # recorded volume is reported, never silently replaced with an empty home.
  # Explicit person-controlled reset/deletion below supplies recovery and reclaims
  # obsolete homes; disabling/re-enabling policy is never consent to discard data.
  #
  # Request and approval decisions:
  # - Add optional home: {storage: volume} to supported policy versions 1/2/3.
  #   This additive opt-in does not change any omitted-home policy or its canonical
  #   bytes. The home object is closed, storage is required and exactly "volume".
  #   Reject null, non-object, empty, unknown fields and every other storage value.
  #   Use policy.type/required/unknown_key and new policy.home_storage (exit 2),
  #   with exact /home or /home/storage subjects; existing duplicate/alias/depth
  #   and size rules still hold. No source, target, driver, options or name input.
  # - File-only doctor returns normalized home: {storage: volume} when requested;
  #   it performs no state/engine/home inspection. Recognizing home never lifts
  #   an existing version, egress or credential delivery gate. Version 1 offline
  #   fixtures establish this slice independently of those other implementations.
  # - Effective approval adds top-level home exactly
  #   {storage:"volume",target:"/home/itos",lifetime:"project",mode:"0700"}; its
  #   owner is already bound by host.uid/gid. No additional policy.home copy is
  #   needed in canonical settings. Use offline-home-v1 / allowlist-home-v1 and,
  #   when credential profiles are supported, offline-credentials-home-v1 /
  #   allowlist-credentials-home-v1. The corresponding no-home profiles and bytes
  #   stay unchanged. No engine volume name, contents or creation time is approved.
  # - Doctor and approve show storage, target, owner, persistence after exit/stop,
  #   per-checkout scope, no host-home access, and no implicit deletion. Changes
  #   include /home and /profile in the existing sorted differences. Adding or
  #   removing home needs fresh approval; old fingerprints cannot authorize it.
  #   Preserve existing terminal/fingerprint rules: home alone is not a network
  #   or credential grant. Inspecting or approving never allocates a volume.
  # - Selection freezes home like other settings. A later request/approval change
  #   cannot change an already selected run. Disabling home leaves its retained
  #   volume alone; re-enabling under the same identity reuses its original data.
  #   Image/environment/approval-generation changes do not reset that data.
  #
  # Runtime decisions:
  # - Mount the owned local volume read/write at /home/itos, with NoCopy true,
  #   no driver options, subpath or host bind source. Initialize its root once
  #   as the approved numeric UID:GID, mode 0700. HOME=/home/itos, TMPDIR=/tmp;
  #   XDG_CONFIG_HOME, XDG_DATA_HOME, XDG_STATE_HOME and XDG_CACHE_HOME are literal
  #   /home/itos/.config, /home/itos/.local/share, /home/itos/.local/state and
  #   /home/itos/.cache. The home profile binds these fixed mappings; the worker
  #   can create their directories as needed. These controller values override
  #   image defaults. Existing manifest reserved environment names stay reserved.
  #   The initial volume contains no image-home,
  #   host-home or checkout copy. Slice-35/36 own harness-specific seeding later.
  # - Initialize only the new owned volume through bounded Engine API operations
  #   on the unstarted, durably owned worker: controller-generated directory
  #   metadata via archive copy preserving numeric UID/GID, never an image
  #   entrypoint, root helper, shell,
  #   setup hook or host traversal of Docker's mountpoint. Reuse requires the
  #   root still to be a directory with the approved owner/mode; refuse a mismatch
  #   without recursive chmod/chown, following symlinks or overwriting contents,
  #   except a mode-only drift of the top directory, which run sets back to 0700
  #   (slice-82).
  #   Reconcile incomplete initialization only when no worker could have started.
  # - Inspect actual mounts, volume identity, root metadata and environment before
  #   start, not merely create arguments. Verify directory kind/mode through
  #   Engine path metadata and UID/GID through its archive's first root header,
  #   bounded to 64 KiB including extended headers, then close the stream. Use
  #   archive/tar, reject a non-directory root and never extract the archive,
  #   consume file bodies or require a full home inventory for admission.
  #   No new workload instruction executes before existing ownership and boundary
  #   checks plus this verification. No argv wrapper or injected harness flag.
  # - /tmp remains a separate rw,exec,nosuid,nodev,mode=1777 executable tmpfs: moby
  #   prepends noexec to every tmpfs list and only a later exec token clears it,
  #   so exec is named explicitly. No memory
  #   quota is claimed. Native proof copies an ELF probe there and execs that file
  #   directly (not `sh /tmp/script`), then observes a fresh /tmp on a later run.
  #   Executability already exists: ID-HOME-13 fails first on the new persistent
  #   home behavior; its /tmp assertion is deliberately a regression control.
  # - Preserve checkout anchoring, read-only image root, effective non-root UID/GID,
  #   dropped capabilities, no-new-privileges and all network/credential rules.
  #   The home is never mounted into a proxy or another project's worker. Persistent
  #   state is worker-controlled data, never host approval or recovery authority.
  #
  # Ownership and recovery decisions:
  # - Scope key is SHA-256 of existing canonical JSON for
  #   {schema:1,project,uid,gid,engine:{endpoint,id}}. project is approval's full
  #   checkout identity, not its basename or Git remote. Engine/GID/checkout
  #   identity changes select another home; image, generation and XDG state-root
  #   changes do not. Never transplant data or adopt a similarly labelled volume.
  #   The random token is also the public home ID for one storage generation;
  #   the scope key stays stable across an explicitly consented reset.
  # - Keep one protected current-generation binding, retained generation records
  #   and a persistent allocation lock per key under
  #   the existing fixed account-home coordination boundary, independent of chosen
  #   XDG_STATE_HOME. This is host control metadata, never the harness home itself.
  #   Apply existing no-follow, owner, mode, single-link, strict-codec and atomic
  #   durable-publication rules; run never scans other projects or trusts labels
  #   alone. Only explicit status --homes enumerates this UID's home catalog.
  # - Allocate a random 32-byte token and name itos-container-home-<64 lower hex>.
  #   Publish intent before VolumeCreate. Refuse an occupied random name, with no
  #   adoption, deletion or redraw. Inspect and durably record the concrete tuple
  #   before mounting: original daemon, name, CreatedAt, local driver/local scope,
  #   empty options and exact labels binding kind=harness-home, scope and token.
  #   Docker volumes have no container-style immutable ID: do not invent one.
  #   A reconstructed controller checks this complete tuple against protected
  #   ownership, then records initialization before worker start. Include the
  #   home reference and exact tuple in that session's protected ownership record.
  # - Serialize allocation/reconciliation across state roots. Existing checkout
  #   admission still forbids simultaneous workers for the same checkout. Do not
  #   hold a project-state transaction across engine calls or a foreground wait.
  #   Order is session operation, home allocation, then short state transaction;
  #   never acquire another session's operation lock. Home allocation completes
  #   before start and its lock is released before foreground waiting.
  # - No create retry after a lost reply. A name-only not-found cannot fence a late
  #   allocation: retain intent and the session's executable stop retry. A later
  #   stop may reconcile the exact matching volume and durably retain it, never
  #   start a worker, allocate another volume or erase initialization uncertainty.
  #   A known pre-create failure cancels the reservation without engine mutation.
  # - Normal exit, nonzero exit, cancellation, failed startup and stop remove only
  #   owned session resources, confirming worker and checkout-anchor absence as
  #   before. Never issue a home VolumeRemove or remove-volumes/prune operation.
  #   This prohibition is for session cleanup; only explicit home management below
  #   can remove a retained home. Presence after cleanup is not a cleanup leak.
  #   Missing or substituted retained storage is never automatically repaired.
  # - Status stays read-only and adds home:{storage:"volume",state,name} only for
  #   home-bearing sessions. state is present, absent or unknown from independently
  #   checked ownership/inspection; name is the validated recorded generated name.
  #   A pending allocation must be reconciled before cleanup is complete. Once
  #   allocation is durably accounted for, home absence does not prevent removal
  #   of an independently owned worker or make session-resource cleanup incomplete.
  #   An unavailable/mismatched home observation remains a typed problem, never a
  #   fabricated present value. Legacy sessions retain their existing response.
  # - Run uses run.home-refused (1) for changed/missing recorded ownership, unsafe
  #   metadata or an occupied name, run.home-unavailable (75) for unavailable or
  #   uncertain operations/publication, and existing run.isolation-unverified (1)
  #   for an observed wrong worker boundary. Recovery uses its existing not-owned,
  #   invalid-state, unsafe-state, temporary and environment rules. Preserve known
  #   workload exits and exact `itos container stop <id>` retries; null stays null.
  #   Do not expose home file contents or raw engine responses in records/logs.
  # - Existing 10 s call, 120 s aggregate startup, 30 s teardown/stop and 10 s
  #   status budgets include all home locks, calls and publications. Reconnects
  #   cannot reset them; expiry fences further start/mutation. No workload timeout.
  #
  # Person-controlled home management (selected, part of this slice):
  # - status --homes lists only this effective host UID's protected home catalog,
  #   across its checkouts and XDG state roots, including obsolete generations and
  #   deleted tombstones. This explicit mode is separate from project session
  #   status; no daemon-wide discovery or label adoption. It works outside the old
  #   checkout even after its Git identity/path or the person's GID changes. Read
  #   original protected bindings, not current YAML, manifest, approval or Git.
  #   Missing catalog is an empty read-only result, never bootstrap or repair.
  # - Its schema-1 JSON is {schema:1,ok,problems:[],homes:[]}, sorted by home ID.
  #   Each validated entry has id, scope, project, uid, gid, engine:{endpoint,id},
  #   name, state (present/absent/unknown), disposition
  #   (retained/reset-pending/delete-pending/reset/deleted/awaiting-allocation),
  #   successor (home ID or null), and references (sorted session IDs).
  #   Plain output gives the same safe metadata, never contents. Missing/unsafe
  #   records produce typed problems, not trusted entries or partial success.
  #   Inspect only the selected pinned local daemon when it matches the original;
  #   another daemon's entry stays unknown with recovery.environment (3) and
  #   guidance to select that original local engine, never an automatic reconnect.
  # - Add mutually exclusive stop --home <home-id> --reset and
  #   stop --home <home-id> --delete, without a session positional argument.
  #   A full 64-lower-hex ID selects exactly one protected generation; no name,
  #   prefix, --all, --force, --yes, fingerprint or policy-derived consent.
  #   Invalid combinations/IDs return recovery.usage (2) before state/engine I/O.
  #   Session stop retains its old interface and never offers home destruction.
  # - Review the action, exact ID, original checkout/UID/GID/daemon, volume name,
  #   observed presence, references and permanent loss of ALL harness contents.
  #   Require the person at a terminal to answer y/N after this review; no/empty/
  #   EOF/cancellation returns recovery.consent-required (1) without mutation.
  #   Redirected input cannot consent even if it contains y. JSON does not bypass
  #   consent: terminal review/prompt goes to stderr; stdout is one schema-1 home
  #   result. Terminal presence is not proof of humanity; unsandboxed agents can
  #   fake a terminal, as with approve. Agents must not manage real retained homes.
  # - Hold no lock across consent. Reacquire the scope lock and revalidate the
  #   reviewed generation/binding, selected socket/daemon and full volume tuple
  #   before persisting the action and again immediately before VolumeRemove.
  #   A changed review refuses, never retargets consent. Current UID must own the
  #   original protected record; old GID/checkout identity need not still be current.
  #   Their original values remain binding. Never trust labels/name alone, read
  #   home contents or follow its root symlinks. Owned bad root metadata may be
  #   discarded by consent; it may not be repaired for reuse without that consent,
  #   except a mode-only drift of the top directory, which run sets back to 0700
  #   (slice-82).
  # - Under that same scope lock, publish a durable per-generation session claim
  #   before any home allocation/mount can be issued. Claims include protected
  #   original state-root/session references across XDG selections. Release only
  #   after full worker absence or fenced proof no worker create was issued.
  #   Controller death, an exited worker, a missing volume or an unavailable state
  #   root never releases a claim. Incomplete, unsafe or uncertain references block
  #   management; return recovery.home-in-use (1) for known claims and the existing
  #   typed unsafe/invalid/temporary failure otherwise. Name the exact session stop
  #   retry and original state-root selection, without stopping it automatically.
  # - No home reset/delete signals/removes a worker. The person first uses ordinary
  #   session stop, then requests fresh home management consent. New run claims,
  #   generation checks before mount/start and management use the same scope lock;
  #   a durable pending action fences new claims through controller death.
  #   Lock contention or a pending action yields run.home-unavailable (75), never
  #   reuse. Order stays session operation, scope, short state transaction. Management
  #   takes no session operation lock and no transaction spans an Engine call.
  # - Persist consented action and original ownership durably before deletion.
  #   Remove only the freshly matching owned volume with force=false, never prune,
  #   remove-volumes, a backing host path, image, anchor or another generation.
  #   In-use responses remain temporary. Confirm absence independently, then
  #   publish completion durably; a DELETE reply or old tombstone alone is not proof.
  #   A fully recorded home already confirmed absent needs no delete call, but
  #   still needs consent, zero claims and durable retirement. A pending allocation
  #   with no concrete tuple cannot be retired from name-only absence: reconcile
  #   its original session first, never fence an uncertain late create by guessing.
  # - Reset retires this exact generation and publishes one fresh unallocated
  #   successor token under the same scope. It creates no volume or worker. Only
  #   a later run with matching current approval may allocate and initialize it;
  #   the old marker must be gone. Retain original records and session outcomes.
  #   Repeating reset on the retired ID reports that same successor with no new
  #   mutation, even after the successor acquired data. It never resets the latest
  #   generation by implication. A different action on that retired ID refuses.
  #   Reserve the successor token in the durable reset intent; recover publication
  #   of that same token/current binding after a crash, never draw another token.
  # - Delete retires the selected generation without a successor and disables that
  #   scope. Even reapproval or toggling home cannot recreate it: run.home-refused
  #   names the deleted home ID and consented reset route. A fresh consented reset
  #   of that deleted ID may publish its sole successor. Thus obsolete checkout,
  #   GID or daemon scopes can be reclaimed without affecting the current scope.
  #   Explicit deletion of a missing recorded home also disables its scope.
  # - Pending/failed deletion keeps the original tuple/action and launch fence.
  #   Fresh status reports uncertainty and exactly [itos,container,stop,--home,id,
  #   --reset|--delete] as retry for that action; each unfinished retry requires
  #   renewed terminal review/consent and original daemon/tuple revalidation.
  #   Lost removal reply may complete after confirmed absence; a same-named
  #   replacement is refused, never deleted. Completion fsync failure stays pending
  #   until durability is re-established. Completed retries make no engine mutation
  #   or new successor, and cannot touch a newer generation. Never erase tombstones.
  # - Management uses recovery.not-owned/unsafe-state/invalid-state/environment/
  #   temporary/internal as in recovery.feature. Successful results use the home
  #   envelope with exactly the selected entry, plus retry (argv or null) per entry;
  #   status --homes uses the same field. Exit 0 means durable requested retirement,
  #   not workload success. New consent/home-in-use failures are exit 1. Status has
  #   10 s total; review inspection has 10 s, and a fresh 30 s mutation total starts
  #   only after consent. Human input waiting holds no engine handle or state lock.
  #   Calls remain at most 10 s within totals; expiry forbids later mutation or
  #   completion publication. No reset/deletion changes sandbox approval or grants.
  #
  # Architecture decision accompanies this specification, not later implementation:
  # docs/decisions/0030-persistent-harness-home.md updates the named arc42 sections
  # now, with all home behavior explicitly proposed and unproven.
  # Extend shared internal/engine/session domain/port/disk/docker responsibilities
  # for home allocation, binding, claims and consented retirement; policy and
  # approval keep shared validation/canonicalization. Integrate through existing
  # run/doctor/approve/status/stop slices, never slice-to-slice imports. Only cmd
  # assembles. Use I/O-free porttest fakes and identical fake/adapter contracts.
  # Override arc42's Goals/Context A2 deferral only for this opt-in second-milestone
  # profile; amend Building-block view, Foreground run, Recovery, Deployment and
  # Decisions to distinguish retained home from ephemeral session resources.
  # Omitted-home offline.feature/lifecycle.feature/recovery.feature promises remain
  # true. Their exact-mount oracles must gain a separate home-profile branch, never
  # an arbitrary-extra-volume allowance. Keep ordinary engine cases credential-free.
  # Reuse pinned Moby client v0.6.2/api v1.56.1, Go 1.27.4 archive/tar and existing
  # x/sys v0.48.0 adapters; no new library/service, engine CLI or dependency pin.
  # This draft changes this feature and its architecture decision only; no bindings
  # or product implementation, and no runtime, red/green or mutation evidence.
  #
  # Step handoff: EVERY phrase below is NEW, deliberately home-specific. Read
  # offline_launch_steps_test.go, offline_local_steps_test.go and
  # offline_runtime_steps_test.go for subprocess, recorder and positive controls;
  # anchors.feature/recovery.feature define the recovery contract reused here.
  # Add steps alone in the red test commit with @wip retained. Feature steps only
  # run the CLI or test-only cmd assembly and inspect public output, protected
  # artifacts and independent engine observations; no product imports or source
  # inspection as an oracle. A new live feature needs a smoke-manifest selection.
  #
  # Givens create temporary Git checkouts, raw policies/manifests, synthetic image
  # metadata, independent canonical approval/snapshot/ownership records, sentinels,
  # faults and barriers. None calls product approve/run/status/stop. Test account
  # home AND HOME/XDG/engine selections are isolated, including the fixed catalog.
  # For runtime fixtures CI alone creates/seeds disposable engine resources and
  # runs marker probes: no real harness, account, credential or model endpoint.
  # Both local backends means memory ports and real disk/SDK against a recording
  # Unix HTTP fixture, through the existing command test assembly. Simulated
  # storage metadata proves decisions, not kernel isolation or executable mounts.
  # When steps collect early refusal, missing barrier and child exit as results,
  # then reach Then; they never require product success to construct later inputs.
  # Positive controls use independent sibling fixtures with the same requested
  # home profile, not a legacy no-home success that could conceal a home refusal.
  # Native probes report errors without hiding them in setup or skipping a row.
  # Harness teardown may delete only its independently tracked disposable test
  # volumes AFTER assertions; product cleanup is observed before harness teardown.
  # Non-engine red runs are local; every @engine red/green run is CI-only. Expected
  # baseline failures below are source-based predictions, not executed red evidence.

  # Policy and approval. All rows fail first because home is currently unknown.
  # Smoke: closed home policy validation and unchanged omitted-home defaults without state or engine
  # access
  @smoke
  @slice-34 @ID-HOME-01
  Scenario Outline: Policy accepts only the explicit volume home request
    Given a home policy fixture using version <version> and no credential grants
    When file-only doctor inspects an omitted home, a volume home and the malformed home requests
    Then the volume request succeeds with exactly the normalized home storage and the omitted request keeps its old output
    And malformed home requests have the specified rules and subjects without state or engine access

    Examples:
      | version |
      | 1       |
      | 2       |
      | 3       |

  # Malformed inputs above: null/[]/"volume" -> policy.type /home;
  # {} -> policy.required /home/storage; {storage: null} -> policy.type
  # /home/storage; {storage: tmpfs} and {storage: host} -> policy.home_storage
  # /home/storage; {storage: volume, source: /outside} -> policy.unknown_key
  # /home/source. Duplicate home/storage keys keep the parser's existing rule.

  # Expected red is the requested-home review assertion, not a missing prompt.
  @slice-34 @ID-HOME-02 @local-engine-fixture
  Scenario: Review binds home persistence without creating storage
    Given a home approval fixture with an independently seeded legacy approval and a requested volume home
    When ordinary doctor and terminal approve with consent inspect the requested home
    Then both show the exact home settings and changed fingerprint and approval records the independently expected home profile
    And review explains retention and project scope and sorted home differences before consent
    And no home volume or worker is created and checkout and host-home sentinels are unchanged

  # Expected red is changed-approval refusal and the matching home control:
  # the baseline rejects the new request/record before either behavior.
  @slice-34 @ID-HOME-03 @local-engine-fixture
  Scenario: Adding and removing a home both require approval
    Given home approval mismatch fixtures for adding and removing the home request
    When run attempts each changed request then each independently approved matching request and finally an independently approved re-enabled home
    Then each mismatch reports changed approval with exit 1 before resource mutation and each matching control reaches its requested runtime boundary
    And disabling home preserves its retained volume and re-enabling selects the original volume

  # Slice-41: OpenCode starts headless in its isolated home and configuration.
  # The OpenCode counterpart of slice-35 (Codex), built on slice-34 (done): the
  # home, its HOME/XDG mappings and boundary inspection above are prerequisites,
  # not repeated. Its rows are ID-HOME-25 to 31, beside their topics' blocks: the
  # policy and approval rows here, the local runtime rows after ID-HOME-08 and the
  # native rows after ID-HOME-14. They sit in this file because they are this
  # area's behaviour and the file is already in the offline engine shard.
  # Authorities: charter milestone two steps 1 and 3 ("harness state seeded where
  # its first run would otherwise stop or call home"; "no scenario uses a real
  # model, account or credential"); container-pilot "Goal and limits" (OpenCode
  # in the worker; model selection is not included), "Agreed scope" (Agents,
  # Mounts) and "Credentials and Git"; decisions 0022 and 0030; architecture.md
  # Slices; egress.feature and offline.feature. Slice-41's spec adds these rows
  # and comments only: no bindings, product code or evidence. Slice-34's rows and
  # decisions above are unchanged.
  #
  # Scope and limits:
  # - No scenario installs or runs OpenCode itself: the charter makes a real
  #   harness run the person's smoke check, and no scenario uses a real model,
  #   account or credential. Native rows run a synthetic stand-in executable,
  #   installed in the CI checkout as /workspace/opencode and named by that
  #   explicit path in the literal argv, that reports what the worker gave it.
  #   These rows prove what the product controls: request, approval, the
  #   worker's environment and argv, isolation, egress and cleanup. They claim no
  #   OpenCode compatibility.
  # - Target release: OpenCode v2.2.1, the version installed on the person's
  #   host, pinned by the person on 2026-11-20 in place of v1.19.0 (which has no
  #   --standalone option). The person's one host smoke check on that release,
  #   run on their OpenCode Go login with a real credential approved for that
  #   check only, is done. Its record, docs/proof/slice-41-opencode-smoke.md
  #   (c8fab73, linked from the item at 1b44058), is the sole authority for what
  #   OpenCode itself does, and the opencode-v1 table below is drawn from it:
  #   `opencode --standalone run --format json` is accepted as written (its
  #   finding 2); v2.2.1 loads, in order, managed policies, integrations, remote
  #   well-known configuration, the global file, OPENCODE_CONFIG, project files,
  #   .opencode directories, inline OPENCODE_CONFIG_CONTENT and then managed
  #   settings, which override everything (finding 3); and of the
  #   OPENCODE_DISABLE_* names an earlier draft used, v2.2.1 reads only
  #   AUTOUPDATE and MODELS_FETCH (finding 4). This spec claims no OpenCode
  #   behaviour beyond that record; its scenarios test only what the product
  #   controls.
  # - Before building the opencode-v1 table, the implementer reads that record.
  #   The table follows it as of 2026-11-21. If the implementer finds the two
  #   disagreeing, they stop and report to the coordinator; they do not adapt
  #   the table or the scenarios. Any later change to the table is a feat commit
  #   with a new profile ID and a new approval. The stand-in rows keep their
  #   shape. Another OpenCode release needs its own smoke check before a new
  #   profile.
  # - v2.2.1 has no separate account configuration layer (finding 3), and this
  #   slice delivers no OpenCode login (slice-40 owns it). Managed settings load
  #   after the inline content and override it; on Linux they live in
  #   /etc/opencode. OPEN, 2026-11-21: whether the person's approved image holds
  #   any managed configuration. The record could not establish it, since no
  #   image was used, and the person has not yet checked it. Until the person
  #   settles it, this spec treats whatever managed configuration the approved
  #   image holds as the person's approved, digest-pinned input: it sits in the
  #   image's read-only root filesystem, which the worker cannot write, and it
  #   may override the profile. No row depends on the answer. The profile
  #   prevents unintended startup calls as a convenience. It is not an
  #   isolation property: the approved egress proxy stays the only route out and
  #   the egress boundary.
  # - The OpenCode login (auth.json under ~/.local/share/opencode) belongs to
  #   slice-40. This slice delivers no credential and no row needs one: the fake
  #   provider accepts unauthenticated synthetic requests.
  # - Run never chooses the provider or model. The contract leaves model
  #   selection out. The literal argv (`--model`) and the checkout's own
  #   opencode.json choose them. A provider is "authorized" only in that its name
  #   is on the approved egress allowlist (and, later, its login is granted by
  #   slice-40). The isolation boundary is the proxy, never OpenCode's config.
  #
  # Request and approval decisions:
  # - Add optional home.harnesses to the home object, in policy versions 1, 2 and
  #   3: a non-empty list of unique harness names. This slice accepts only
  #   "opencode"; slice-35/36 may add their own names. Canonical order is sorted.
  #   Omitting harnesses keeps every slice-34 output and canonical byte unchanged.
  #   Home's storage stays required and exactly volume.
  # - Malformed requests, each exit 2 with file-only doctor and no state or
  #   engine access: harnesses null, "opencode" or {} -> policy.type
  #   /home/harnesses; [] -> policy.home_harness /home/harnesses; [codex] or
  #   [OpenCode] -> policy.home_harness /home/harnesses/0 (slice-35, adding
  #   codex, replaces the [codex] example); [opencode, opencode]
  #   -> policy.home_harness /home/harnesses/1; [7] -> policy.type
  #   /home/harnesses/0; {harnesses: [opencode]} without storage -> the existing
  #   policy.required /home/storage. policy.home_harness is new; its fix names
  #   home.harnesses [opencode]. Duplicate keys, depth and size keep their rules.
  # - File-only doctor returns home: {storage: volume, harnesses: [opencode]}.
  # - The effective approval's home object gains
  #   harnesses:[{"name":"opencode","profile":"opencode-v1"}]. Approval profile
  #   names (offline-home-v1 and the rest) stay as slice-34 named them; the home
  #   object distinguishes harness settings. opencode-v1 binds exactly the
  #   environment table below, so changing that table needs a new profile ID and
  #   a new approval. An older binary's strict codec refuses such a record; that
  #   downgrade lockout belongs to p2-control-state-upgrade-contract.
  # - What each output shows, split by doctor mode so no new JSON field and no
  #   new difference output is needed:
  #   - `doctor --json` (ordinary doctor, as ID-HOME-02 runs it) gains no field.
  #     Its existing approval.effective carries the home object above, with
  #     harnesses [{"name":"opencode","profile":"opencode-v1"}]. Its existing
  #     approval.differences carries {"path":"/home/harnesses","before":null,
  #     "after":[that harness]} in the existing sorted order (an added key under
  #     an existing home object is reported at its own path), and
  #     approval.fingerprint is the new digest. JSON names the profile only. It
  #     does not list the environment, which the profile ID binds.
  #   - Plain `doctor` and bare approve's review print the existing shared home
  #     disclosure (presentation homeDisclosure). When harnesses are requested,
  #     it adds these lines after its existing three, in this order: "OpenCode
  #     harness: profile opencode-v1.", then one line per environment entry in
  #     the sorted order below, written NAME=value with the value JSON-escaped
  #     for display as the settings line already is, then the disclosure
  #     sentences: OpenCode's global configuration, data and state live in
  #     /home/itos; the checkout's own opencode.json and .opencode configuration
  #     also apply (loaded before the profile, which overrides them where they
  #     conflict); any managed configuration in the approved image
  #     (/etc/opencode) loads after the profile and overrides it; the image's
  #     other OPENCODE_* defaults stay in effect and can redirect or turn off
  #     configuration layers (OPENCODE_CONFIG, OPENCODE_CONFIG_DIR, which
  #     replaces the global directory, OPENCODE_DISABLE_PROJECT_CONFIG); the
  #     argv and the checkout choose the provider and model; a provider is
  #     reachable only through the approved allowlist (for an offline policy:
  #     no provider is reachable); and this setting delivers no OpenCode login.
  #     The wording of each sentence is the implementer's; the step checks for
  #     the stated facts by their fixed words (/home/itos, opencode.json,
  #     /etc/opencode, OPENCODE_CONFIG_DIR, provider, model, login).
  #   - Plain doctor gains no difference lines. Only the review prints the
  #     existing "path: before -> after" lines, so it adds
  #     "/home/harnesses: null -> [...]" in the existing sorted order.
  #   docs/CLI.md's "Implemented approval" gains one paragraph saying this.
  # - The harness profile is not a network or credential grant. q-52's rules are
  #   unchanged: an offline harness request without credentials may still be
  #   approved by its matching --fingerprint; allowlist or credential settings
  #   still need the person at a terminal. The fingerprint route shows no
  #   review (approve's domain skips ui.Review there), so ID-HOME-26 proves the
  #   disclosure through plain doctor and bare terminal approve: the review
  #   prints the profile, its environment and the /home/harnesses difference
  #   before the single y/N prompt. Inspecting or approving allocates no volume and creates
  #   no worker.
  # - Adding or removing the harness changes the fingerprint and needs a fresh
  #   approval. Run reports the mismatch as egress.feature specifies, naming
  #   /home/harnesses, and since slice-97 stops with exit 77 and the review,
  #   after read-only inspection (approval.feature, slice-97). Selection
  #   freezes the profile with the other settings, as ID-HOME-04 does for home.
  #
  # Runtime decisions (profile opencode-v1):
  # - The controller sets exactly these worker environment values, sorted, beside
  #   the home mappings above, overriding any image default:
  #     OPENCODE_CONFIG_CONTENT={"share":"disabled"}
  #     OPENCODE_DISABLE_AUTOUPDATE=true
  #     OPENCODE_DISABLE_MODELS_FETCH=true
  #   The inline config value is those exact bytes, with no spaces or newline.
  #   What the smoke record supports for each value on v2.2.1:
  #   - OPENCODE_DISABLE_MODELS_FETCH turns off the models catalogue fetch. It
  #     is the one value with an off/on control seen on the wire: a headless
  #     run connected to models.opencode.ai:443 without it and made no such
  #     request with it (findings 4 and 5).
  #   - OPENCODE_DISABLE_AUTOUPDATE is read in the source and skips the update
  #     check before anything else (finding 4). No off/on control showed `run`
  #     checking for updates at all, so it is kept as a safeguard, not as an
  #     observed effect.
  #   - OPENCODE_CONFIG_CONTENT is read as the inline layer (findings 3 and 4).
  #     share "disabled" is a value v2.2.1's loader keeps (finding 3). No run
  #     showed a share request either way, so it too is a safeguard. The legacy
  #     autoupdate key is left out: v2.2.1 rewrites it to update, and the
  #     updater never reads the merged configuration (findings 3 and 4), so it
  #     would switch nothing off.
  #   - OPENCODE_DISABLE_DEFAULT_PLUGINS and OPENCODE_DISABLE_LSP_DOWNLOAD are
  #     left out: v2.2.1 reads neither (finding 4).
  #   - No value stops the bundled LM Studio, Ollama and vLLM providers'
  #     plain-HTTP probes of 127.0.0.1 ports 1234, 11434 and 8000 (finding 5).
  #     In the worker NO_PROXY names 127.0.0.1 (egress.feature), so a client
  #     that honours it probes the worker's own loopback; one that does not
  #     sends plain HTTP proxy requests, which the proxy refuses as it refuses
  #     ID-EGRESS-13's GET. Either way nothing leaves the worker. The profile
  #     claims nothing about these probes and no row tests them.
  #   In ID-HOME-31 the proxy refuses the startup-service name
  #   models.opencode.ai, which is a proxy property and never evidence of any
  #   setting's effect. The values are non-secret and appear in docker inspect.
  # - Seed by environment only: run writes no OpenCode file into the home, makes
  #   no archive copy beyond the root initialization above, and adds no mount.
  #   Every run reapplies the profile, so a repeat run needs no reseeding and
  #   never rewrites home contents. What the worker leaves under
  #   /home/itos/.config/opencode or .local/share/opencode is hostile worker
  #   data it starts with next time, as decision 0030 discloses.
  # - The argv stays literal: no wrapper, injected flag, model, prompt or
  #   format. Run does not check that argv[0] is opencode; the profile applies to
  #   whatever the workload runs. `opencode --standalone run --format json` is
  #   the person's argv, and its JSON event stream reaches run's stdout unchanged
  #   under offline.feature's stream rules: run adds no stdout bytes and writes
  #   its own diagnostics to stderr. The bare name resolves through the
  #   approved image's own PATH, which run does not change; manifest PATH stays
  #   reserved. The native rows therefore name the stand-in by its explicit
  #   checkout path, /workspace/opencode, as slice-34's probe does.
  # - The host's OPENCODE_*, XDG_* and HOME values never reach the worker. Run
  #   never reads or copies the host's ~/.config/opencode, ~/.local/share/opencode
  #   or ~/.local/state/opencode. Manifest containerEnv/remoteEnv already reserve
  #   the OPENCODE_ and XDG_ prefixes, which stays unchanged. Other OPENCODE_*
  #   defaults in the approved image are left alone: the image is the person's
  #   approved, digest-pinned input, and the review discloses that they stay
  #   in effect.
  # - Boundary inspection before start, beside the home inspection above, also
  #   verifies each opencode-v1 name has exactly its value in the created
  #   worker's environment. The check is the existing exact environment
  #   comparison in VerifyRun (internal/engine/session/docker/run.go,
  #   sameEnvironment), with the expected environment gaining the opencode-v1
  #   entries. Docker merges image defaults into the inspected Config.Env, so an
  #   inherited value is observable only when its bytes differ from the
  #   approved ones: each defect is an observed value that is missing or differs
  #   from the approved bytes, including the image's own conflicting value left
  #   in effect. Any such value is run.isolation-unverified, exit 1, with no
  #   start; the owned unstarted worker is removed and the home retained.
  #   Sessions without the harness keep their existing inspection.
  # - Startup stays bounded by the existing 10 s call and 120 s startup budgets.
  #   The profile adds no engine call. No workload, OpenCode-startup or output
  #   timeout is added: the contract sets no workload lifetime limit. Exit,
  #   failure, cancellation, cleanup and recovery stay as offline, lifecycle,
  #   egress and the home rows above specify them. The profile owns no resource,
  #   so status, stop and recovery records gain nothing for it.
  #
  # Architecture and libraries: policy and approval keep validation and
  # canonicalization (the home object and the opencode-v1 table); the shared
  # session engine applies the frozen environment in its docker adapter and
  # verifies it with the home boundary (home_boundary.go today). Doctor and
  # approve presentation go through the existing approval presentation package.
  # No slice imports another, only cmd assembles, porttest fakes do no I/O and
  # share contracts with adapters. No new package, dependency, library or
  # network service: reuse pinned moby client v0.6.2/api v1.56.1 and Go 1.27.4.
  # No arc42 departure is expected; if the code shows one, record a decision in
  # the same pull request. The implementation updates docs/CONFIG.md
  # (home.harnesses, opencode-v1) and docs/CLI.md, and adds home.harnesses to
  # the three published policy schemas, docs/schemas/itos-container-v1, -v2 and
  # -v3.schema.json. Each closes its home object with additionalProperties
  # false and would otherwise reject a request that file-only doctor accepts.
  #
  # Step handoff: every phrase in ID-HOME-25 to 31 is NEW except two existing
  # home steps: ID-HOME-05's "fresh run controllers execute both runs through
  # both local backends" and ID-HOME-08's "the owned unstarted worker is removed
  # and the retained home and unrelated resources remain intact". Their
  # definitions must also accept the OpenCode launch fixtures, without changing
  # what they assert for ID-HOME-05 and 08. Reuse the helpers
  # behind harness_home_policy_steps_test.go, harness_home_approval_steps_test.go,
  # harness_home_local_steps_test.go ("both local backends", as above) and the
  # harness_home_native_* and egress native fixtures. Add definitions alone in a
  # red test commit with @wip retained. Steps run the CLI or the test-only cmd
  # assembly and inspect public output, protected artifacts and independent
  # engine observations; never product imports or source as an oracle.
  # Givens create temporary Git checkouts, raw policies and manifests, synthetic
  # image metadata (with conflicting image OPENCODE_*/XDG defaults where named),
  # independently encoded approval, snapshot and ownership records, host-home
  # sentinel files and host environment sentinels. None calls product approve,
  # run, status or stop, and none asserts. A refused or failed product run is
  # captured in When and judged in Then. Positive controls use the same harness
  # request, never a no-harness success that could hide a harness refusal.
  # Native Givens provision only trusted controls, the stand-in, private state
  # and synthetic approval; no real model, account, credential, public endpoint
  # or resolver rewrite. Fake provider TLS uses in-memory ephemeral keys.
  # ID-HOME-31's startup-service name is refused by the proxy before any dial;
  # its independent control is a fixture alias, never a real host. This file
  # is already in the offline shard and the smoke set; ID-HOME-31 needs the
  # egress fixtures inside that shard, within its time limit. Non-engine red runs
  # are local; every @engine red and green run is CI-only, by dispatch.
  #
  # ID-HOME-28 and 29 need their own cases in TestHomeLocalContract, whose
  # dispatch fails any unbound ID. Their fixtures carry the harness in frozen
  # settings and snapshot bytes the step encodes itself. They never go through
  # canonical.JSON{}.Encode, which today silently drops the harnesses member.
  # ID-HOME-29's new When sets the same captured result that the reused
  # ID-HOME-08 Then reads.
  #
  # Expected red, from reading 16e5bdb, whose product code is main's at b880d99
  # (predictions, not executed evidence), always at the first Then, never in a
  # Given or When:
  # - ID-HOME-25, 26, 27, 30 and 31 parse the raw policy, which refuses
  #   /home/harnesses as policy.unknown_key with exit 2. The exception is
  #   ID-HOME-27's removing mismatch, whose policy has no harnesses: its
  #   approval record does carry them, and the strict record decode refuses
  #   it. Neither refusal names /home/harnesses as changed approval.
  # - ID-HOME-28 and 29 never parse policy: the local contract supplies the
  #   approval view in test code. On the disk backend the session codec's
  #   FrozenRecord re-encodes the frozen settings, drops the unknown harnesses
  #   member and refuses them as state.invalid before create. If a launch got
  #   past that, its created environment would lack the opencode-v1 values.
  #   Either way ID-HOME-28's environment Then fails, and ID-HOME-29's control
  #   half fails on every row.
  #
  # The implementer may commit freely in its own workspace; the host makes the
  # landing commits and handles itos, submission, publication and review.
  @slice-41 @ID-HOME-25
  Scenario Outline: Policy accepts only an explicit OpenCode harness on a volume home
    Given an OpenCode harness policy fixture using version <version> and no credential grants
    When file-only doctor inspects a volume home without harnesses, a volume home with the OpenCode harness and the malformed harness requests
    Then the OpenCode request succeeds with exactly the normalized home storage and harness and the request without harnesses keeps its slice-34 output
    And malformed harness requests have the specified rules and subjects without state or engine access

    Examples:
      | version |
      | 1       |
      | 2       |
      | 3       |

  # Approval status compares canonical settings, so a changed review and the
  # next generation alone do not show a changed digest. The fixture calculates
  # both fingerprints itself, as approval.feature's "independently calculated
  # fingerprint" does: the old one from the seeded no-harness settings and the
  # new one from the expected settings with the OpenCode harness. It requires
  # the two to differ, and requires doctor's reported fingerprint and the
  # persisted approval's to equal the new one.
  # Doctor runs twice, before approve: `doctor --json` is judged for the
  # effective home object, the /home/harnesses difference and the fingerprint;
  # plain `doctor` for the harness lines of the shared home disclosure. The
  # review transcript is judged for both. The decisions above ID-HOME-25 state
  # each output's lines.
  @slice-41 @ID-HOME-26 @local-engine-fixture
  Scenario: Review binds the OpenCode profile without creating storage
    Given an OpenCode approval fixture with an independently seeded approval of a volume home without harnesses and a requested OpenCode harness
    When JSON doctor and plain doctor inspect the requested harness and bare approve runs at a terminal and receives "y" after the review
    Then JSON doctor reports the independently expected home object and the /home/harnesses difference from null to the OpenCode harness
    And plain doctor and the transcript before exactly one y/N prompt both show the OpenCode harness profile and its exact environment lines, and the transcript shows the /home/harnesses difference with old and new values
    And plain doctor and the review before its prompt state where OpenCode's global configuration and state live, that the checkout's own OpenCode configuration applies, that managed configuration in the approved image overrides the profile, that the image's other OPENCODE defaults can redirect or turn off configuration layers, who chooses provider and model, that no provider is reachable offline and that no login is delivered
    And approval exits 0 and records the independently expected home object at the next generation
    And doctor and the persisted approval both carry the independently calculated new fingerprint, which differs from the seeded approval's fingerprint
    And no home volume or worker is created and checkout and host-home OpenCode sentinels are unchanged

  # Each mismatch must name /home/harnesses; each matching control must reach
  # its runtime boundary, so a generic policy refusal passes neither half.
  # Unlike ID-HOME-03's fixture, which sets the approval status in test code,
  # no status, view or difference is supplied by the test. As in ID-EGRESS-01,
  # each Given writes a temporary Git checkout with a raw itos-container.yaml
  # (adding or removing home.harnesses) and approval records whose JSON bytes
  # the step encodes itself, never through the product codec. The When runs the
  # itos-container binary's own `run`, so production approval preflight
  # (approval domain Preflight with the disk readiness, disk store and
  # canonical codec that cmd assembles) parses the policy, decodes the records
  # and computes the difference.
  # The engine endpoint is the plain doctor Engine API fixture that "an
  # approval checkout and isolated host state" starts (doctorLocalAPI,
  # features/doctor_engine_test.go) at each checkout's DOCKER_HOST. It counts
  # connections at its listener and journals every request, outside preflight.
  # It is never the offline or egress fixture, so the When runs the real binary
  # and not the session probe. Each mismatch leaves the listener with no
  # connection and the journal empty, as ID-EGRESS-01 judges. A matching
  # control's runtime boundary is run's read-only readiness inspection, which
  # run makes only after its local approval preflight has passed. The boundary
  # is reached when that control's journal holds GET /version, GET /info and
  # GET /images/<approved image>/json, and run reports no run.approval-changed.
  # The fixture answers every later request 403. Those requests and the run's
  # later outcome and exit are not judged here, and no worker environment is
  # judged: ID-HOME-28 proves the OpenCode environment.
  # Before the work the removing control (neither side has harnesses) is
  # slice-34's behaviour and already reaches the boundary, so it is a
  # regression control. The adding control fails at policy.unknown_key, exit 2,
  # with no connection.
  @slice-41 @ID-HOME-27 @local-engine-fixture
  Scenario: Adding and removing the OpenCode harness both require approval
    Given OpenCode harness approval mismatch checkouts with raw policies and independently encoded approval records for adding and removing the harness and matching controls
    When the itos-container binary runs each changed request and then each matching control through its production approval preflight
    Then each mismatch stops for approval at /home/harnesses with exit 77 and the printed review, and its Engine API fixture journal holds only reads
    And each matching control reports no approval change and its Engine API fixture journal holds the readiness inspection of version, info and the approved image

  # Slice-54: the person selects the Codex defaults explicitly and sees them
  # before approving. It is slice-35's first stage, built on slice-34 (done),
  # and its rows are ID-CODEXHOME-01 and 02. slice-55 seeds config.toml on each
  # run, slice-56 and 57 refuse unsafe or unverifiable seeding, slice-58 starts
  # pinned Codex, and slice-48 owns version 4's Codex credential entry. None of
  # that is specified here. This spec adds these rows and comments only: no
  # step definitions, product code or evidence. Slice-34's and slice-41's rows
  # and decisions above stay unchanged.
  # Authorities: charter milestone two step 3 ("harness state seeded where its
  # first run would otherwise stop or call home"); decision 0030; architecture.md
  # Slices; q-52 (decisions 0025:360 and 0029:25); the slice-54 registry entry.
  #
  # Request (policy versions 1, 2 and 3):
  # - home gains an optional member harness, whose only accepted value is the
  #   string codex. It is a separate member from slice-41's home.harnesses list.
  #   The list keeps its rules, and harnesses: [codex] is still policy.home_harness
  #   at /home/harnesses/0 with its existing fix. Slice-41's note that slice-35
  #   would replace that example no longer holds. A home may carry both members:
  #   {storage: volume, harness: codex, harnesses: [opencode]} is accepted, and
  #   each member is disclosed and bound on its own.
  # - harness is accepted only beside storage volume. The storage rules are
  #   slice-34's: a home with harness but no storage is policy.required
  #   /home/storage, and {storage: tmpfs, harness: codex} is policy.home_storage
  #   /home/storage. Each malformed input below gives exactly one problem: exit
  #   2, file itos-container.yaml, ok false, no policy member, and no state or
  #   engine access:
  #     harness: null, 7, true, [codex] or {kind: codex} -> policy.type /home/harness
  #     harness: "", Codex, CODEX, " codex", opencode or codex-v1
  #       -> policy.home_harness /home/harness
  #     {harness: codex} -> policy.required /home/storage
  #     {storage: tmpfs, harness: codex} -> policy.home_storage /home/storage
  #     {storage: volume, harness: codex, harness: codex} -> policy.duplicate_key
  #       /home/harness (the parser's existing rule)
  #   policy.type keeps its existing message and version-naming fix. At
  #   /home/harness, policy.home_harness has the message "Home harness is
  #   unsupported" and the fix "use home.harness codex, or omit harness". At
  #   /home/harnesses it keeps "use home.harnesses [opencode], or omit harnesses".
  #   An input with more than one defect is not judged here; the existing
  #   collection rules apply.
  # - The JSON of file-only doctor (doctor --policy-only --json) is
  #   {"schema":1,"ok":true,"scope":"policy","problems":[],"policy":P}, where P is
  #   {"version":N,"manifest":M,"network":{"mode":"offline"},"home":H}.
  #   H is {"storage":"volume","harness":"codex"}, plus "harnesses":["opencode"]
  #   when that list is requested. A version 3 file without credentials has no
  #   credentials member. Plain file-only doctor prints the line
  #   "home.harness: codex" right after "home.storage: volume" and before any
  #   "home.harnesses:" line.
  #
  # Manifest (doctor --manifest-only, ordinary doctor, approve and run share one
  # manifest inspection):
  # - Only when the same policy selects home.harness codex, a containerEnv key
  #   equal to CODEX_HOME under ASCII case folding (CODEX_HOME, codex_home,
  #   Codex_Home) is manifest.reserved at /containerEnv/<the key as written>.
  #   The problem has exit 2, the manifest's file and the existing message
  #   "Environment name is reserved" and fix. Run later sets CODEX_HOME itself
  #   (slice-55). Without that selection the key is ordinary, under no home, a
  #   plain volume home or the OpenCode list alike, and the effective
  #   containerEnv keeps it with its value.
  # - Only that exact name is reserved. CODEX_HOME_DIR, CODEX_SANDBOX, CODEXHOME
  #   and MY_CODEX_HOME stay ordinary under every selection, the Codex one
  #   included. The existing reserved names and prefixes are unchanged. Image
  #   metadata cannot carry containerEnv (it is descriptive only), so it gains
  #   no rule.
  #
  # Approval (doctor and approve):
  # - The effective approval's home object gains the member harness, exactly
  #   {"kind":"codex","seed":"codex-v1","target":"/home/itos/.codex"}. It is
  #   omitted when the harness is not selected, so every approval without it
  #   keeps its canonical bytes and fingerprint. The canonical encoding
  #   (internal/engine/approval/canonical/json.go) sorts keys recursively, so
  #   the home object's bytes with the harness are
  #   {"harness":{"kind":"codex","seed":"codex-v1","target":"/home/itos/.codex"},"lifetime":"project","mode":"0700","storage":"volume","target":"/home/itos"}.
  #   With the OpenCode list as well, "harnesses":[{"name":"opencode",
  #   "profile":"opencode-v1"}] sits between "harness" and "lifetime". The
  #   fingerprint is "sha256:" and the lower-hex SHA-256 of the whole canonical
  #   settings, as for every approval. Profile names stay as slice-34 named them
  #   (offline-home-v1 and the rest). The strict record codec accepts this exact
  #   object and refuses any other harness value as state.invalid. codex-v1
  #   names the seed that slice-55 specifies, so a different seed needs a new
  #   seed ID and a new approval. An older binary's codec refuses such a
  #   record; that downgrade lockout belongs to p2-control-state-upgrade-contract.
  # - doctor --json gains no field. approval.effective carries the home object
  #   above. approval.differences against an approval without the harness
  #   holds {"path":"/home/harness","before":null,"after":<that object>}. The
  #   existing differences are sorted by path in byte order, and when only the
  #   harness changes this is the only entry. approval.fingerprint is the new
  #   digest.
  # - Plain doctor and bare approve's review print the existing shared home
  #   disclosure (presentation homeDisclosure). When the Codex harness is
  #   selected, these six lines follow its existing three, each a whole line,
  #   case-sensitive, in this order, and before any OpenCode harness lines:
  #     Codex harness: seed codex-v1 at /home/itos/.codex.
  #     Each run sets CODEX_HOME=/home/itos/.codex and rewrites only config.toml there from the fixed codex-v1 seed.
  #     The seed turns off Codex update checks, analytics and plugins, and Codex's own sandbox; this container is the sandbox.
  #     Codex sessions, history and other files under /home/itos/.codex are hostile worker data kept for the next run; run does not read, reset or remove them.
  #     CODEX_HOME is reserved: the manifest's containerEnv cannot set it.
  #     No Codex login is delivered by this setting. The seed is no network or credential grant.
  #   Plain doctor prints no difference lines. Only the review prints the
  #   existing "path: before -> after" lines, so it adds
  #   /home/harness: null -> {"kind":"codex","seed":"codex-v1","target":"/home/itos/.codex"}
  #   in the sorted order above, before its single y/N prompt.
  # - The harness is not a network or credential grant, and q-52's rules are
  #   unchanged. An offline request with the harness and no credentials may
  #   still be approved by its matching --fingerprint, and allowlist or
  #   credential settings still need the person at a terminal. The fingerprint
  #   route shows no review, so ID-CODEXHOME-02 shows the disclosure through
  #   plain doctor and bare terminal approve.
  # - Adding or removing the harness changes the fingerprint. A fingerprint
  #   computed for the other side is stale: approve --fingerprint <stale> --json
  #   exits 1 with exactly one problem, approve.fingerprint, with no prompt, and
  #   leaves the approval record's bytes unchanged. The fresh fingerprint is the
  #   fixture's own digest of the expected settings with the harness.
  #   Inspecting or approving allocates no volume, creates no worker and reads
  #   no host Codex file.
  #
  # Run gate, until slice-55 lifts it: run cannot seed yet, so it never starts a
  # worker for a Codex selection.
  # - Readiness inspection (internal/engine/readiness/domain/inspect.go) refuses
  #   a valid policy that selects home.harness codex for run only; it is keyed
  #   on Inspector.Run, set for run only in cmd/itos-container/main.go. The
  #   problem is policy.home_harness, exit 2, file itos-container.yaml, path
  #   /home/harness, message "Home harness is not accepted by this command yet"
  #   and fix "omit home.harness to run, or review what it requests with doctor
  #   and approve". So run's stderr holds exactly
  #     itos-container: policy.home_harness "itos-container.yaml/home/harness": Home harness is not accepted by this command yet; omit home.harness to run, or review what it requests with doctor and approve
  #   and its stdout is empty.
  # - Run's order is unchanged around the gate: its argv and JSON refusals,
  #   the checkout pin, then the policy's own problems (a malformed policy
  #   reports those and never the gate), then run's github-token refusal
  #   (credentials-run.feature, rule 2), then the Codex gate, then the manifest (so a CODEX_HOME key is
  #   not reported under the gate), approval state and comparison, and the
  #   engine. The gate does not depend on approval: with no approval, a
  #   matching approval or an approval without the harness, run reports the
  #   gate, exit 2, and opens no engine connection.
  # - Removing: a request without the harness over an approval that carries it
  #   passes the gate. Run then reports the mismatch, since slice-97 exactly
  #   "itos-container: run.approval-changed: run approval changed at
  #   /home/harness; use itos container approve; needs approval (exit 77)",
  #   with the review on standard output, after read-only inspection. A request
  #   without the harness over no approval stops the same way as missing.
  #
  # Architecture and libraries: the policy engine validates home.harness
  # (port.Home gains Harness, JSON "harness" omitted when empty). The manifest
  # engine takes the selection's extra reserved name from its caller (readiness
  # and doctor's manifest-only inspection), so it imports no policy package.
  # Approval canonical and presentation bind and disclose the object, and the
  # readiness inspector gates run. No slice imports another, only cmd
  # assembles, and porttest fakes do no I/O. No new package, dependency or
  # service. The session codec and the run, status and stop slices are
  # untouched, because the gate stops every Codex selection before freezing.
  # The implementation updates docs/CONFIG.md (home.harness, codex-v1 as
  # disclosed, the run gate), docs/CLI.md's "Implemented approval", and the
  # home object of docs/schemas/itos-container-v1, -v2 and -v3.schema.json
  # (harness with const "codex"). Each schema closes home with
  # additionalProperties false. No arc42 departure is expected; if the code
  # shows one, record a decision in the same pull request.
  #
  # Step handoff: every phrase in ID-CODEXHOME-01 and 02 is NEW. Reuse the
  # helpers behind ID-HOME-25 to 27 (features/harness_home_opencode_steps_test.go):
  # isolatePolicy, homePolicyRun and homePolicyRefused's file-only checks
  # (that function judges w.home.policy[2:], so the new definitions keep their
  # own slice bounds); approvalCheckout, approvalSeed, approvalOracle with
  # approval.home set to the expected map, runDoctor, approvalTerminal,
  # seedControlLocations, runWith and the doctor Engine API fixture's
  # requests() and listener connection count (features/doctor_engine_test.go).
  # Givens write temporary Git checkouts, raw policies and manifests,
  # independently encoded approval records (never through the product codec)
  # and host-home Codex sentinels (~/.codex/config.toml, ~/.codex/auth.json and
  # ~/.codex/sessions/sentinel.jsonl under the isolated HOME). None calls
  # product doctor, approve or run, and none asserts. Every product run is
  # captured in When and judged in Then. The fixture computes both fingerprints
  # itself and treats a non-differing pair as a fixture error. Add the
  # definitions alone in a red test commit with @wip kept. Both rows are local:
  # neither needs a real engine, so their red and green runs are local, and
  # both stay out of TestHomeNativeStepDefinitions's selected IDs.
  #
  # Expected red, from reading main at 9743454 (predictions, not executed
  # evidence), always at the first Then, never in a Given or When:
  # - ID-CODEXHOME-01: file-only doctor refuses every harness input as
  #   policy.unknown_key /home/harness, exit 2, so the accepted Codex requests
  #   fail first. Later, CODEX_HOME is ordinary under every selection.
  # - ID-CODEXHOME-02: ordinary doctor --json refuses the requested policy as
  #   policy.unknown_key /home/harness, exit 2, with no approval.effective, so
  #   the first Then fails. Later, the removing checkout's record fails the
  #   strict decode (run.approval-invalid, not changed at /home/harness), and
  #   the adding and matching checkouts report policy.unknown_key, not the gate.
  #
  # The implementer may commit freely in its own workspace; the host makes the
  # landing commits and handles itos, submission, publication and review.
  @slice-54 @ID-CODEXHOME-01
  Scenario Outline: Policy selects the Codex harness only as an explicit volume home string and reserves CODEX_HOME only then
    Given a Codex harness policy fixture using version <version> and no credential grants
    When file-only doctor inspects the accepted Codex harness requests and the malformed Codex harness requests in JSON, and plain file-only doctor inspects the Codex request
    And manifest-only doctor inspects each CODEX_HOME spelling and the near names under the Codex, plain volume, OpenCode and omitted home selections
    Then each accepted Codex request succeeds with exactly its normalized home storage, harness and harnesses, and plain doctor prints home.harness codex after home.storage
    And each malformed Codex harness request has exactly its specified rule, subject and fix without state or engine access
    And under the Codex selection each CODEX_HOME spelling is manifest.reserved at its own containerEnv path with exit 2 and no effective manifest
    And under every other selection each CODEX_HOME spelling stays in the effective containerEnv with its value, and the near names stay under every selection, the Codex one included

    Examples:
      | version |
      | 1       |
      | 2       |
      | 3       |

  # ID-CODEXHOME-01's inputs. The accepted requests are
  # {storage: volume, harness: codex} and
  # {storage: volume, harness: codex, harnesses: [opencode]}; the malformed ones
  # are listed above. The manifests, each a valid pinned-image manifest whose
  # containerEnv holds only the entries named:
  #   {"CODEX_HOME":"/x"}, {"codex_home":"/x"}, {"Codex_Home":"/x"}, and the near
  #   names together {"CODEX_HOME_DIR":"/x","CODEX_SANDBOX":"seatbelt",
  #   "CODEXHOME":"/x","MY_CODEX_HOME":"/x"}.
  # The selections are home {storage: volume, harness: codex}, {storage:
  # volume}, {storage: volume, harnesses: [opencode]} and no home. Each of the
  # 16 pairs runs doctor --manifest-only --json. A reserved pair has exactly one
  # problem: manifest.reserved, exit 2, path /containerEnv/<key>, file the
  # manifest's path, manifest.valid false and no effective member. Every other
  # pair has ok true, no problems, and an effective containerEnv equal to the
  # manifest's entries.
  #
  # ID-CODEXHOME-02's fixture. Every checkout is version 1 offline, built by
  # "an approval checkout and isolated host state"'s helpers. The fixture
  # seeds an approval of a volume home without the
  # harness and requests {storage: volume, harness: codex}. Its other run
  # checkouts, each with its own Engine API fixture, are removing (the record
  # carries the harness, the request omits it), adding (the record omits it,
  # the request carries it), matching (both carry it) and the no-harness
  # control (neither does). The control must reach the readiness inspection
  # (GET /version, GET /info and GET /images/<approved image>/json journalled,
  # no run.approval-changed), so a gate that refuses every home cannot pass.
  # The fixture answers every later request 403, as ID-HOME-27's does, and the
  # control's later outcome is not judged.
  @slice-54 @ID-CODEXHOME-02 @local-engine-fixture
  Scenario: Doctor and approve disclose and bind the Codex harness, and run refuses it until seeding exists
    Given a Codex harness approval fixture whose checkout requests the Codex harness over an independently seeded approval of a volume home without it, with host-home Codex sentinels
    And Codex harness run checkouts with raw policies and independently encoded approval records for removing, adding and matching the harness and a no-harness control
    When JSON doctor and plain doctor inspect the requested Codex harness, approve runs without a terminal as JSON with the seeded approval's fingerprint, and then bare approve runs at a terminal and receives "y" after the review
    And the itos-container binary runs each Codex harness run checkout through its production approval preflight
    Then JSON doctor reports the independently expected home object with the Codex harness, the single /home/harness difference from null to it and the independently calculated new fingerprint
    And the stale fingerprint is refused with approve.terminal-required and exit 1 without a prompt and the seeded approval record is unchanged
    And plain doctor and the review before exactly one y/N prompt both show the six Codex harness disclosure lines in order after the home disclosure, and only the review shows the /home/harness difference line
    And terminal approval exits 0 and records the independently expected settings and new fingerprint at generation 2
    And no home volume or worker is created and checkout and host-home Codex sentinels are unchanged
    And the removing checkout stops for approval at /home/harness with exit 77 and the printed review after engine reads only, the adding and matching checkouts report the Codex harness run gate with exit 2, and neither gated Engine API fixture saw a connection
    And the no-harness control reports no approval change and its Engine API fixture journal holds the readiness inspection of version, info and the approved image

  # Frozen-input and local lifetime. Red at each first Then: no home profile,
  # no home mount or no home ownership operation exists in the baseline.
  @slice-34 @ID-HOME-04 @local-engine-fixture
  Scenario: A selected run keeps its home grant after requests change
    Given a home launch fixture with approved home settings A and independently approved omitted-home settings B
    When run selects A and the fixture publishes B before create and then invokes a fresh run through both local backends
    Then the first worker uses A's exact home volume and environment and the fresh worker uses B's legacy tmpfs home
    And A's frozen snapshot and retained home remain unchanged with no post-selection request reads

  @slice-34 @ID-HOME-05 @local-engine-fixture
  Scenario Outline: Fresh controllers reuse one durably owned initialized home
    Given a home launch fixture with synthetic approved UID <uid> GID <gid> and no home record or volume and two sequential runs
    When fresh run controllers execute both runs through both local backends
    Then one volume is allocated after durable intent and owned before mounting and initialized before the first worker starts
    And both workers use the same inspected volume and approved UID GID with HOME at /home/itos and TMPDIR at /tmp
    And all four XDG home directories resolve inside the private home despite conflicting image defaults
    And the second run never initializes or overwrites existing home contents and cleanup removes only session resources

    Examples:
      | uid  | gid  |
      | 1000 | 1000 |
      | 2001 | 3001 |

  @slice-34 @ID-HOME-06 @local-engine-fixture
  Scenario Outline: Home startup failure never launches or silently falls back
    Given a home launch fixture with fault "<fault>" and an independent successful home control
    When both home launches finish through both local backends and explicit recovery follows after the fault is cleared
    Then the faulted launch reports run.home-unavailable with exit 75 and no start while its home control succeeds
    And owned session resources are cleaned or retained with exact recovery guidance and no home is deleted or allocated twice

    Examples:
      | fault                              |
      | intent publication fails           |
      | volume create reply is lost        |
      | owned home publication fails       |
      | root initialization fails          |
      | initialized home publication fails |
      | home inspection is unavailable     |

  # Refusal rows include a positive home control, so an old generic refusal
  # cannot pass. Fixtures independently seed each described record/object defect.
  @slice-34 @ID-HOME-07 @local-engine-fixture
  Scenario Outline: A home name or label alone confers no reuse authority
    Given a retained home fixture with defect "<defect>" and an independent matching home control
    When fresh run controllers attempt home reuse through both local backends
    Then the defective home is refused before start with run.home-refused and exit 1 while the matching home control succeeds
    And no foreign or missing home is adopted repaired replaced removed or read for contents

    Examples:
      | defect                                    |
      | occupied freshly allocated random name    |
      | recorded volume is absent                 |
      | same name with different creation time    |
      | another checkout scope in labels          |
      | another daemon in protected ownership     |
      | nonlocal driver                           |
      | nonempty driver options                   |
      | root owner differs from approved UID GID  |
      | home reference belongs to another project |

  # ======================================================================
  # Slice-82: a retained home whose top directory mode drifted is set back
  # to 0700, not refused. Rows ID-HOME-32 to 34.
  #
  # Authority. The person's refusal review, accepted 2026-12-02
  # (docs/charter.md, "Refusal review, accepted 2026-12-02";
  # docs/decisions/STANDING.md:18-25). It drops run.home-refused for the
  # home's mode. The worker runs as the approved non-root UID and owns
  # /home/itos, so a workload that ran `chmod 755 ~` made every later run of
  # that checkout refuse, and the only way out (a consented reset) discarded
  # the home. The home is the workload's own data. The review classes this
  # as a drop that adds no guard, so it needs no threat model. Slice-34's
  # rows and decisions above stay, apart from the supersessions listed
  # below.
  #
  # Rule 1, what drift is. The run's first top-directory check (the one right
  # after the worker is created, today Homes.verify with initialize true in
  # internal/engine/session/domain/registered_run.go) reads the top directory
  # as today: the engine path stat and the archive's first header. Mode drift
  # is a top directory that passes every other check today: a directory with
  # no link target, header type directory named itos, and UID and GID equal
  # to the approved ones. Only its permission bits or its setuid, setgid or
  # sticky bits differ from exactly 0700, in either the path stat or the
  # header. Every other mismatch keeps its current outcome and gets no
  # repair: a wrong owner or group, a non-directory, a link target or a
  # wrong header name stay run.home-refused (1). Owner and group stay
  # refused because a worker without CAP_CHOWN cannot cause them, so they do
  # not come from the workload's own use of its home.
  # Rule 2, the repair. On drift, run sends exactly one archive copy to the
  # unstarted, durably owned worker. It is the initialization copy slice-34
  # already makes: PUT archive at path /home/itos, copyUIDGID true, one
  # directory header "/" with mode 0700 and the approved numeric UID and GID,
  # no body, no other entry. It never copies recursively, follows a link,
  # reads, writes or removes anything inside the home, or uses a root helper,
  # shell or image entrypoint. Run then reads the top directory again. If it
  # is now exactly 0700 with the approved owner, the run goes on as for an
  # undrifted home. If it is still not, the run reports run.home-refused (1)
  # with no second copy and no start. If the copy call fails, the run
  # reports run.home-unavailable (75) with no start, as a failed
  # initialization does (ID-HOME-06). Either failure leaves session
  # resources removed or retained with the exact stop retry, as for any
  # failed startup. The home is never removed, replaced or allocated again.
  # Rule 3, where. Only that first check repairs. The final check just before
  # start (Homes.verify with initialize false) repairs nothing and still
  # refuses any drift it sees: the worker has not run between the two
  # checks, so a change there is not the workload's. The domain test
  # TestHomeChangedRootBeforeFinalStartRefuses stays unchanged. Status, stop,
  # status --homes and home management never repair. A generation that is
  # not yet initialized keeps slice-34's initialization path.
  # Rule 4, records and output. The protected scope record is unchanged in
  # bytes: the generation stays retained and initialized, and the repair
  # publishes nothing. Run prints nothing about the repair. Its stdout stays
  # the workload's, and its stderr and exit equal an undrifted run's.
  # Decided here, 2026-12-03, not by the person: a notice line was left out
  # to add no new output format. slice-90's refusal log does not apply,
  # since this is no longer a refusal.
  # Rule 5, budgets. The extra archive read and copy count against the
  # existing 10 s call and 120 s startup budgets. No budget, retry or
  # dependency is added.
  #
  # Supersessions, in the feat commit (the scenario-moves gate lets live
  # scenarios change only in a feat or fix commit):
  #  - ID-HOME-07: drop the "root mode is not 0700" row. Drop its case in
  #    homeReuseDefect (cmd/itos-container/home_lifecycle_contract_test.go)
  #    and its homeLocalCases entry (home_cases_test.go). Replaced by
  #    ID-HOME-32. The "root owner differs from approved UID GID" row stays
  #    and still proves no copy, since noHomeMutation counts "initialize".
  #  - ID-HOME-18: drop the "owned with unsafe worker root mode" row, its
  #    case in homeResetContract (home_management_contract_test.go) and its
  #    homeLocalCases entry. Its run before consent now succeeds. Reset of a
  #    usable home stays covered by "present with a retained marker".
  #  - This file's header: the runtime decision "Reuse requires the root
  #    still to be a directory with the approved owner/mode; refuse a
  #    mismatch without recursive chmod/chown" and the management decision
  #    "Owned bad root metadata ... may not be repaired for reuse without
  #    that consent" each gain "except a mode-only drift of the top
  #    directory, which run sets back to 0700 (slice-82)".
  #  - Unit and contract tests that use mode 0777 as a refused retained
  #    root at the first check change to an owner mismatch, or become
  #    repair cases: internal/engine/session/domain/home_test.go's "mode"
  #    fault and terminal_launch_outcome_test.go's "home" case. The shared
  #    porttest home contract (home_contract.go) gains a drift case that runs
  #    against the memory fake and the docker adapter.
  #  - Docs. docs/CONFIG.md's "Harness home request" gains one sentence
  #    saying a drifted top-directory mode is set back to 0700 before start,
  #    and a wrong owner still refuses. Decision 0030 gains a short slice-82
  #    amendment. arc42's "0700" rows stay true.
  #
  # Code. internal/engine/session/domain/home.go (verify),
  # internal/engine/session/port/home.go (how VerifyHomeRoot reports drift
  # apart from other refusals is the implementer's choice),
  # internal/engine/session/docker/home.go (VerifyHomeRoot,
  # InitializeHome) and the memory fake porttest/home.go. No slice imports
  # another, and only cmd assembles. No new package, library or service:
  # reuse pinned moby client v0.6.2/api v1.56.1 and Go's archive/tar.
  #
  # Step handoff. ID-HOME-32 and 33 are local rows like ID-HOME-07. Their
  # Givens and the shared When are NEW phrases bound in
  # harness_home_local_steps_test.go: each Given records its text, and the
  # When runs TestHomeLocalContract with SLICE_34_HOME_CASE and
  # SLICE_34_HOME_GIVEN. Their Thens are NEW phrases bound to that file's
  # contract-passed check. Add HOME-32 and HOME-33 to runHomeLocalCase in
  # the red test commit; the assertions live there, through both backends.
  # Their homeLocalCases entries, one per example row, join in the feat
  # commit. TestHomeLocalContract run without SLICE_34_HOME_CASE iterates
  # homeLocalCases, so it stays green at the red commit. The memory fake's HomeRoot.Mode holds unix
  # bits, so 01700 and 02700 are literal. The SDK fixture
  # (home_sdk_fixture_test.go) must report special bits as a daemon does:
  # Go's os.ModeSticky or os.ModeSetgid in the path stat's FileMode, and
  # c_ISVTX (01000) or c_ISGID (02000) in the tar header. Today it passes
  # raw unix bits into os.FileMode. Its "." skip and an "ignore the copy"
  # fault model the copy that changes nothing. A copy fault uses the
  # existing "initialize" fault. The re-drift row changes the mode at the
  # final check, as TestHomeChangedRootBeforeFinalStartRefuses does through
  # the memory engine's HomeBefore hook; the SDK fixture needs the same
  # hook. Givens only seed fixtures and never assert. Every product run is
  # captured in When and judged in Then. Add the definitions and contract
  # cases alone in the red test commit with @wip kept. These rows are
  # non-engine, so their red and green runs are local with @wip lifted.
  # ID-HOME-34 is an @engine row; its red and green are CI-only, by
  # dispatch. Its notes sit above it.
  #
  # Expected red, from reading main at 89566775 (predictions, not executed
  # evidence), always at the first Then, never in a Given or When:
  #  - ID-HOME-32: Homes.verify gets HomeRefused from VerifyHomeRoot for the
  #    drifted root and run exits 1 with run.home-refused and no copy, so
  #    "the drifted run sets the home's top directory back ..." fails.
  #  - ID-HOME-33: the drifted control is refused the same way, so the first
  #    Then fails on every row. The "repair copy fails" row would also report
  #    run.home-refused with no copy, not run.home-unavailable.
  #  - ID-HOME-34: the second product run exits 1 with run.home-refused, so
  #    "the second run is not refused ..." fails.
  #
  # The implementer may commit freely in its own workspace; the host makes
  # the landing commits and handles itos, submission, publication and review.
  @slice-82 @ID-HOME-32 @local-engine-fixture
  Scenario Outline: A retained home whose top directory mode drifted is set back to 0700 before the worker starts
    Given a retained home fixture whose top directory has the approved owner and mode "<mode>" and an independent undrifted home control
    When fresh run controllers reuse both homes through both local backends
    Then the drifted run sets the home's top directory back to mode 0700 with exactly one archive copy before its worker starts and exits 0 like the undrifted control
    And the home keeps its volume, owner, protected scope record bytes and contents, the undrifted control sends no archive copy, and the drifted run's stdout, stderr and exit equal the control's

    Examples:
      | mode |
      | 0755 |
      | 0777 |
      | 0750 |
      | 0500 |
      | 0000 |
      | 1700 |
      | 2700 |

  # Each row runs beside a drifted control with the approved owner, which
  # must be set back and exit 0. A product that still refuses every drift
  # therefore fails every row. "copies" counts archive copies (PUT archive)
  # sent for the defective run's worker.
  @slice-82 @ID-HOME-33 @local-engine-fixture
  Scenario Outline: A home whose top directory cannot be set back is never started
    Given a retained home fixture whose top directory has condition "<condition>" and an independent drifted home control with the approved owner
    When fresh run controllers reuse both homes through both local backends
    Then the defective run reports <rule> with exit <exit> after <copies> archive copies and no start while the drifted control is set back to 0700 and exits 0
    And no home is allocated, removed or replaced, the retained home's volume, protected scope record and contents stay intact, and session resources are removed or retained with the exact stop retry

    Examples:
      | condition                                                    | rule                 | exit | copies |
      | owner differs from the approved UID with mode 0755           | run.home-refused     | 1    | 0      |
      | group differs from the approved GID with mode 0777           | run.home-refused     | 1    | 0      |
      | mode 0755 and the repair copy fails                          | run.home-unavailable | 75   | 1      |
      | mode 0755 and the repair copy changes nothing                | run.home-refused     | 1    | 1      |
      | mode 0755 set back and then 0777 again at the final check    | run.home-refused     | 1    | 1      |

  @slice-34 @ID-HOME-08 @local-engine-fixture
  Scenario Outline: Home boundary inspection precedes every worker start
    Given a home launch fixture whose worker inspection has "<defect>" and an independent correct home control
    When the home boundary launches are attempted through both local backends
    Then the defective launch reports run.isolation-unverified with exit 1 and no start while the correct home control succeeds
    And the owned unstarted worker is removed and the retained home and unrelated resources remain intact

    Examples:
      | defect                              |
      | wrong home volume                   |
      | host bind in place of home volume   |
      | read-only home mount                |
      | image copy enabled on home mount    |
      | home target inside checkout         |
      | HOME inherited from image           |
      | XDG_STATE_HOME inherited from image |
      | TMPDIR points into persistent home  |
      | another unapproved mount            |

  # Slice-41's local runtime rows; its decisions sit above ID-HOME-25.
  # Only the disk backend judges the worker environment. There cmd's production
  # docker adapter creates and inspects the worker at the SDK recording endpoint
  # (home_sdk_fixture_test.go), and the step reads each worker's environment
  # from both the journalled create body and the inspection reply. The memory
  # fake records argv and mounts but no environment (porttest/run.go), so the
  # memory half judges only the literal argv, the mounts and archive copies,
  # and home reuse; no environment clause, in either Then, is judged there.
  # @linux keeps the row from passing on a process whose disk subtest is
  # skipped (home_local_contract_test.go), as the macOS and Windows jobs do.
  @slice-41 @ID-HOME-28 @local-engine-fixture @linux
  Scenario: The worker gets the OpenCode profile and literal argv and nothing from the host
    Given an OpenCode launch fixture with conflicting image OPENCODE and XDG defaults, host OPENCODE XDG and HOME sentinels, host-home OpenCode configuration and login sentinels and two sequential runs of "opencode --standalone run --format json --model fake/fake-model say-ok"
    When fresh run controllers execute both runs through both local backends
    Then each worker's command is exactly the supplied argv and on the disk backend its created and inspected environment holds exactly the opencode-v1 values and the home mappings over the image defaults
    And no worker environment, mount or archive copy carries a host sentinel or any OpenCode file
    And the second run reuses the same home without writing into it and host-home sentinels are unchanged

  # The row runs only through the disk backend. There cmd's production docker
  # adapter creates the worker and inspects it at the SDK recording endpoint
  # (home_sdk_fixture_test.go), so VerifyRun's sameEnvironment judges a real
  # inspection reply. The memory fake observes no environment and refuses only
  # by its Boundary flag, so it cannot tell a missing profile from a defect. No
  # row sets that flag. @linux keeps the scenario from passing on a run whose
  # only disk subtest was skipped.
  # The recorder leaves every create body unchanged. It alters only the
  # inspection reply for the defective launch's worker: a "missing" row removes
  # the named entry, an image row puts back the synthetic image's own
  # conflicting default (OPENCODE_CONFIG_CONTENT={"share":"manual"} or
  # OPENCODE_DISABLE_MODELS_FETCH=false), and the two "set to" rows replace the
  # value with the stated bytes ({"share":"auto"}, no spaces or newline, and
  # false). The control has the same harness request and
  # an unaltered reply. Its create body and its inspection reply must each hold
  # exactly the three opencode-v1 entries with the approved bytes, so a run that
  # never applies the profile fails every row on the control. A value equal to
  # the approved bytes cannot be told from a controller-supplied one, so every
  # defect is missing or differs from those bytes. Every row names a kept
  # opencode-v1 value, and each name has a missing row and a differing row.
  @slice-41 @ID-HOME-29 @local-engine-fixture @linux
  Scenario Outline: Boundary inspection refuses a worker without the exact OpenCode profile
    Given an OpenCode launch fixture whose worker inspection has "<defect>" and an independent correct OpenCode control
    When the OpenCode boundary launches are attempted through the disk backend's recording engine endpoint
    Then the defective launch, whose inspected environment differs from the approved opencode-v1 bytes, reports run.isolation-unverified with exit 1 and no start while the correct OpenCode control's created and inspected environments each hold exactly the opencode-v1 bytes and it succeeds
    And the owned unstarted worker is removed and the retained home and unrelated resources remain intact

    Examples:
      | defect                                                        |
      | OPENCODE_CONFIG_CONTENT left at the image's conflicting value |
      | OPENCODE_CONFIG_CONTENT missing                               |
      | OPENCODE_CONFIG_CONTENT set to {"share":"auto"}               |
      | OPENCODE_DISABLE_MODELS_FETCH missing                         |
      | OPENCODE_DISABLE_MODELS_FETCH left at the image's false       |
      | OPENCODE_DISABLE_AUTOUPDATE set to false                      |
      | OPENCODE_DISABLE_AUTOUPDATE missing                           |

  # Recovery and bounded operations. Independently seeded home-aware records
  # are not accepted by the old codec: first Then is red, never a setup assertion.
  @slice-34 @ID-HOME-09 @local-engine-fixture
  Scenario Outline: Stop removes session resources and retains the recorded home
    Given an independently seeded home-bearing session with state "<state>" and changed current requests and a legacy session control
    When fresh status and stop processes inspect and clean that session twice through both local backends
    Then status reports the original retained home and stop confirms session cleanup while preserving the original workload outcome
    And the home bytes and ownership record remain intact with no home removal initialization or new worker
    And repeated stop makes no destructive engine call and legacy sessions keep their existing output

    Examples:
      | state                         |
      | unstarted after failed launch |
      | exited with observed code 7   |
      | running after controller loss |

  @slice-34 @ID-HOME-10 @local-engine-fixture
  Scenario: Recovery accounts for a delayed home allocation without deleting it
    Given a home-bearing session with a durable allocation intent and an independently delayed successful volume create and a separate replacement-volume control
    When stop observes name-only absence and later fresh stop observes the matching volume through both local backends
    Then the first stop reports temporary uncertainty with its exact retry and the later stop durably accounts for the retained home and completes session cleanup
    And neither stop allocates or starts anything or deletes the home and a same-named replacement is refused by a separate control

  @slice-34 @ID-HOME-11 @local-engine-fixture
  Scenario Outline: Home work shares the existing operation budgets
    Given a home lifecycle fixture delaying "<operation>" and an independent timely home control
    When the home operations exhaust their remaining aggregate budget through both local backends
    Then the delayed home operation reports temporary failure within its original budget and the timely home control completes
    And no late observation causes start mutation or completion publication after expiry and recovery retains the original home intent

    Examples:
      | operation                      |
      | allocation lock during startup |
      | volume create during startup   |
      | initialization during startup  |
      | home inspection during status  |
      | reconciliation during stop     |

  # Reuse the lifecycle assembly's caller deadlines and recorder barriers, never
  # long sleeps or production timeout switches. SDK contexts carry the lesser
  # call/phase deadline; adapters retain late handles under existing budget rules.
  @slice-34 @ID-HOME-12 @local-engine-fixture
  Scenario: Home allocation is shared across selected host state roots
    Given two home launch fixtures for the same checkout and daemon with different XDG state roots and an allocation barrier
    When concurrent run controllers contend and a later run follows after the first worker is gone through both local backends
    Then only one home is allocated and only one worker is admitted at a time and the later run reuses that home
    And no state-root change resets ownership or initializes existing home contents

  # Home management. Every binding is new. Givens independently encode retained
  # and retired generations, claims and engine objects, never run setup through
  # the product. When collects every early return; the first Then must assert the
  # specified home result, never merely a nonzero exit or absence of deletion.
  @slice-34 @ID-HOME-16 @local-engine-fixture
  Scenario: Retained and obsolete homes remain discoverable outside their checkouts
    Given a home catalog fixture with current obsolete deleted and other-user homes across state roots and an independent empty catalog
    When fresh plain and JSON status --homes inspect both catalogs outside the recorded checkouts through both local backends
    Then the owned catalog reports the exact sorted home metadata and the empty catalog succeeds without creating state
    And obsolete GID checkout and daemon bindings remain discoverable while other-user entries and all home contents stay private
    And another daemon is unknown with recovery.environment and neither catalog is changed or used to discover engine resources by labels

  @slice-34 @ID-HOME-17 @local-engine-fixture
  Scenario Outline: Discarding home state requires consent to one reviewed action
    Given independent owned home management fixtures with response "<response>" and a terminal consenting control for each action
    When reset and delete are requested in plain and JSON modes through both local backends
    Then each unconsented request reports recovery.consent-required with exit 1 and changes no home record claim or engine resource while its consenting control completes
    And each consenting review names the exact action home and original binding and warns of permanent loss before accepting consent
    And JSON stdout contains only the home result and no prompt and no approval record or checkout data changes

    Examples:
      | response           |
      | terminal no        |
      | terminal empty     |
      | terminal EOF       |
      | terminal cancelled |
      | redirected yes     |

  # A valid consenting control prevents generic legacy argument rejection from
  # satisfying these refusal rows. Publication faults precede any engine mutation.
  @slice-34 @ID-HOME-24 @local-engine-fixture
  Scenario Outline: Invalid or unproven home actions cannot discard storage
    Given an independently recorded home with management request condition "<condition>" and an independent valid consenting control
    When home management is attempted through both local backends
    Then the request reports <rule> with exit <exit> without volume removal or successor publication while the control completes
    And usage errors perform no state or engine access and failed publication or lock expiry preserves original ownership within the mutation budget

    Examples:
      | condition                             | rule                  | exit |
      | truncated home ID                     | recovery.usage        | 2    |
      | both reset and delete                 | recovery.usage        | 2    |
      | home ID and session ID                | recovery.usage        | 2    |
      | home ID without action                | recovery.usage        | 2    |
      | unattended yes override               | recovery.usage        | 2    |
      | action intent fsync fails             | recovery.temporary    | 75   |
      | scope lock exhausts the budget        | recovery.temporary    | 75   |
      | pending allocation with name-only 404 | recovery.temporary    | 75   |
      | delayed create landed at intent       | recovery.temporary    | 75   |
      | claim state root unavailable          | recovery.temporary    | 75   |
      | unsafe session claim                  | recovery.unsafe-state | 1    |

  @slice-34 @ID-HOME-18 @local-engine-fixture
  Scenario Outline: Consented reset recovers an unusable home without automatic replacement
    Given an independently recorded unreferenced home that is "<condition>" and an independently approved matching run
    When run is attempted before consent then terminal reset completes and fresh run and repeated reset of the old ID follow through both local backends
    Then the first run reports "<before>" without replacement and reset durably retires exactly that generation before any new allocation
    And only the later approved run initializes one fresh successor with no old marker and repeated reset leaves the successor marker unchanged
    And original records remain as tombstones and the reset command creates no volume worker or approval and changes no unrelated state

    Examples:
      | condition                          | before                       |
      | present with a retained marker     | retained marker with exit 0  |
      | missing after external removal     | run.home-refused with exit 1 |
      | deleted by prior consent           | run.home-refused with exit 1 |

  @slice-34 @ID-HOME-19 @local-engine-fixture
  Scenario Outline: Explicit deletion reclaims obsolete homes without disabling another scope
    Given independent old and current home generations differing by "<identity>" with no claims and missing-volume and current-scope deletion controls
    When the person selects each original daemon deletes only the chosen home with consent and retries through both local backends
    Then exactly the selected owned storage is absent and its scope is durably disabled while the other home retains its marker and remains reusable
    And repeated deletion and deletion of confirmed missing storage issue no volume removal and preserve the original ownership tombstone
    And an approved run for a deleted scope is refused despite policy toggling until a separate consented reset permits one fresh home

    Examples:
      | identity          |
      | host GID          |
      | checkout identity |
      | local daemon      |

  @slice-34 @ID-HOME-20 @local-engine-fixture
  Scenario Outline: Home destruction requires exact ownership at the mutation boundary
    Given a home management fixture with substitution "<defect>" and an independent valid owned control
    When reset and delete receive terminal consent and the substitution is exercised after review and immediately before removal through both local backends
    Then the defective request reports <rule> with exit <exit> before removal or retirement while the valid control completes
    And no substituted resource or protected binding is adopted repaired deleted or read for contents

    Examples:
      | defect                             | rule                   | exit |
      | another host UID in the record     | recovery.not-owned     | 1    |
      | replaced protected generation      | recovery.not-owned     | 1    |
      | symlinked home record              | recovery.unsafe-state  | 1    |
      | missing original ownership tuple   | recovery.invalid-state | 2    |
      | same name different creation time  | recovery.not-owned     | 1    |
      | wrong scope or token labels        | recovery.not-owned     | 1    |
      | changed driver or options          | recovery.not-owned     | 1    |
      | replaced selected socket or daemon | recovery.not-owned     | 1    |
      | unavailable original daemon        | recovery.temporary     | 75   |

  # Test both race orders with deterministic barriers: a launch claims while the
  # prompt waits, and a launch attempts a claim after pending deletion is durable.
  # Each invocation's own operation budget applies; never sleep to order events.
  # The uncertain-create row releases its delayed matching resource before session
  # stop; neither controller death nor name-only absence supplies that evidence.
  @slice-34 @ID-HOME-21 @local-engine-fixture
  Scenario Outline: Home management fences launches and protects every retained session claim
    Given a home shared across state roots with reference "<reference>" and barriers at consent and durable retirement intent
    When reset and delete contend with launch then ordinary stop recovers the referenced session and fresh consented management is retried through both local backends
    Then the referenced home is refused with recovery.home-in-use before any home mutation and no management attempt stops a worker
    And a launch claiming during consent prevents retirement while a durable pending action prevents a later mount or start
    And only confirmed session cleanup releases the claim so fresh consent can retire the exact home without changing workload knowledge

    Examples:
      | reference                                 |
      | running with live controller              |
      | running after controller death            |
      | exited worker not yet removed             |
      | unstarted owned worker                    |
      | uncertain worker create                   |
      | paused launch before worker create        |
      | running with a held session operation lock |

  # The replacement control substitutes a foreign same-named volume after the
  # first confirmed removal and before retry. Hold absence inspection after lost
  # replies so that the first attempt must actually retain uncertainty.
  @slice-34 @ID-HOME-22 @local-engine-fixture
  Scenario Outline: Interrupted home retirement remains bounded and recoverable by exact ID
    Given an unreferenced owned home with management fault "<fault>" and independent timely and replacement-volume controls
    When consented reset and delete encounter the fault and fresh status and consented retries follow through both local backends
    Then the first action reports recovery.temporary within its original budget or loses its controller without claiming completion and the timely control completes
    And fresh status retains the original action ownership and exact home retry and pending retirement refuses new run claims
    And after the fault clears retry confirms absence and durable completion without repeated successful removal or more than one successor
    And the replacement-volume control is refused before deletion and no expiry permits a late mutation or completion publication

    Examples:
      | fault                                                 |
      | removal reply lost and absence inspection unavailable |
      | completion publication fsync fails                    |
      | controller dies after durable action intent           |
      | controller dies after removal                         |
      | engine removal consumes remaining budget              |
      | engine reports volume in use                          |

  # ===== Slice-118: a pinned Antigravity CLI, run headless and over ACP =====
  #
  # Authorities: the item slice-118. The grant, the threat model, the documents and the step rules
  # are credentials-run.feature's slice-118 block.
  #
  # Rule 1, the pin. An agy-login grant adds the product's own install of agy 1.5.27, the unmodified
  # release archive
  #   https://github.com/google-antigravity/antigravity-cli/releases/download/1.5.27/agy_cli_linux_x64.tar.gz
  # whose SHA-256, checked before anything is installed, is
  #   7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2
  # The archive holds one file, "antigravity", installed as agy on the PATH. No library is needed.
  # The image also needs the system's CA certificates for Google's HTTPS: node:22-bookworm-slim has
  # none, so the install adds them when they are missing. It is added whenever the grant is held,
  # whatever the project's own image or features already install.
  #
  # Rule 2, how it reaches the CLI. A local feature of the product's own, below the .devcontainer of
  # the run's kept copy, given to `up` with --additional-features (the devcontainer CLI accepts a
  # local feature only there). No checkout file is written.
  #
  # Rule 3, approval. The approval records the version and the SHA-256, so another pin asks for
  # approval again. The review says so in exactly this line:
  #   Run adds Antigravity CLI 1.5.27 (release archive SHA-256 7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2) as agy.
  #
  # The real-engine rows use no model, account or outside network. The same command starts a
  # stand-in endpoint inside the container, over plain HTTP, and points agy at it: CLOUD_CODE_URL
  # for `agy -p`, --cloud_code_endpoint for `agy acp`. The synthetic login expires far in the
  # future, so no refresh is tried. Their Givens only write files; their When approves and runs and
  # keeps every outcome, a refusal included, for Then. They run the test assembly that takes a
  # private account home.
  #
  # Where each row fails today: agy-login is an unknown kind, so approve and run report
  # policy.credential_kind, exit 2, and each row fails at its first Then.

  @slice-118 @ID-HOME-42 @local-engine-fixture @linux
  Scenario: An agy-login run gives the up call the pinned Antigravity install
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings.json
    And the credential approval request is "agy" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the "up" call was given the product's install of Antigravity CLI "1.5.27" with that release archive's SHA-256, below its workspace folder's ".devcontainer"
    And the approve output has the whole line that names the added Antigravity install
    And the checkout holds no file of the install
    And it exits with code 0

  @slice-118 @ID-HOME-43 @engine @linux
  Scenario: With the real CLI and engine a headless agy -p replies using the shared login
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with an agy-login grant and a private account home
    When the product is asked to approve and then runs "agy --version" and "agy -p" against the stand-in endpoint through the devcontainer CLI
    Then the command printed the line "1.5.27"
    And the command printed the stand-in's reply
    And the stand-in endpoint received the synthetic login's access token
    And "~/.gemini/antigravity-cli" in the container led to the mounted directory, and the image had CA certificates
    And the account home's data directory holds the run's new conversation beside the earlier one and the same login
    And the product returns zero and no container, no network carries the run's label

  @slice-118 @ID-HOME-44 @engine @linux
  Scenario: With the real CLI and engine one agy acp session streams two replies
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with an agy-login grant and a private account home
    When the product is asked to approve and then runs an ACP client that sends "initialize", "session/new" and two prompts to "agy acp" against the stand-in endpoint through the devcontainer CLI
    Then both prompts went to the one session that "session/new" returned
    And each prompt got its own reply from the stand-in in "agent_message_chunk" updates before its result, which had stop reason "end_turn"
    And the stand-in endpoint received the synthetic login's access token
    And the product returns zero and no container, no network carries the run's label

  # Two repairs to Rule 1 of this block and Rule 2 of credentials-run.feature's.
  #
  # The install's download works on any apt-based image. It uses curl when the image has it, else a
  # Node that has a global fetch, else it adds curl with apt. A Node too old to have fetch, as
  # node:16-bookworm-slim's, does not end the install.
  #
  # The run deletes nothing that a lifecycle hook leaves at ~/.gemini/antigravity-cli in its home,
  # other than what it has always replaced, a link or an empty directory. A regular file there, or a
  # directory that holds anything, is kept and the run fails its check.
  #
  # ID-HOME-45 needs no engine: its fake CLI runs the product's check with a private directory as the
  # run's home. ID-HOME-46 is a real-engine row, red and green in CI.
  #
  # Where each row fails today: in ID-HOME-45 the check replaces the regular file with the link and
  # the run goes on, so it fails at the exit code. In ID-HOME-46 the install calls a fetch that does
  # not exist and "up" fails, so it fails at the printed version.

  @slice-118 @ID-HOME-45 @local-engine-fixture @linux
  Scenario: A regular file a lifecycle hook left at agy's data directory is kept and ends the run
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Antigravity data directory with a login file, a conversation and a settings.json
    And the credential approval request is "agy" on "offline"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And the run's home holds a regular file at ".gemini/antigravity-cli" when the run checks it
    And itos-container runs with "run -- git status"
    Then it exits with code 1
    And its error output says "run.check-failed"
    And the run's home still holds that regular file with the same bytes
    And the devcontainer CLI was never given the command

  @slice-118 @ID-HOME-46 @engine @linux
  Scenario: With the real CLI and engine the install fetches agy on an image with no fetch and no curl
    Given an engine approval checkout on a Node image with no global fetch and no curl requesting offline at policy version "3" with an agy-login grant and a private account home
    When the product is asked to approve and then runs "agy --version" through the devcontainer CLI
    Then the command printed the line "1.5.27"
    And the product returns zero and no container, no network carries the run's label

  # ===== Slice-100: Claude Code installed when the project lacks it =====
  #
  # Authorities: the item slice-100, docs/charter.md "Built on the devcontainer CLI, 2026-12-04".
  # The acceptance run uses network.mode open (slice-106) instead of the allowlist
  # api.anthropic.com the item names: the allowlist on the CLI path is slice-99's, deferred to
  # lock-down. The harness home stays as slice-106 left it.
  #
  # The run's harness is Claude Code when the approval holds a claude-token grant; no new
  # policy key. When the project's configuration does not install Claude Code, the product adds
  # Anthropic's feature "ghcr.io/anthropics/devcontainer-features/claude-code:1" with the
  # devcontainer CLI's --additional-features, on the approval's read-configuration call and on every
  # call of the run that reads the configuration. So it is part of the approved features list
  # with its digest and of the fingerprint; a run names it by that digest
  # (ghcr.io/anthropics/devcontainer-features/claude-code@sha256:...), and a changed digest at the
  # registry is run.approval-changed at /devcontainer/features, as for any feature. The run tells that the project
  # already installs it from the keys of the configuration's "features" (its own, not another
  # feature's dependencies): a key naming ghcr.io/anthropics/devcontainer-features/claude-code
  # with any tag, no tag or any digest. A project that installs Claude Code in its image or a
  # Dockerfile is not detected: it gets the feature too, which is harmless. A harness with no
  # official feature (Codex, OpenCode, the product's own local feature) is out of scope here: slice-109.

  @slice-100 @ID-HOME-35 @local-engine-fixture @linux
  Scenario: A claude-token run adds Anthropic's Claude Code feature, pinned and approved
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "claude" on "offline"
    And the checkout's devcontainer.json does not list the claude-code feature
    When itos-container approves at a terminal and answers yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the read-configuration call and the "up" call were each given --additional-features naming "ghcr.io/anthropics/devcontainer-features/claude-code:1" before approval and the approved digest after it
    And the approval record lists that feature with its digest
    And it exits with code 0

  @slice-100 @ID-HOME-38 @local-engine-fixture @linux
  Scenario: A changed digest of the added feature asks for approval again
    Given a credential approval checkout with private synthetic sources
    And a local Engine API fixture that lists and removes containers by label
    And the credential approval request is "claude" on "offline"
    And the checkout's devcontainer.json does not list the claude-code feature
    And a seeded matching approval at generation "1"
    And the registry answers another digest for the claude-code feature once the approval was made
    When itos-container runs with "run -- git status"
    Then the read-configuration call was given --additional-features
    And run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run approval changed at /devcontainer/features;"
    And the devcontainer CLI was never called as "up" or "exec"

  # The real CLI and engine: a project whose image has Node and no Claude Code ends with it
  # installed. The e2e-claude.yml workflow is the proof with the real token.
  @slice-100 @ID-HOME-39 @engine @linux
  Scenario: With the real CLI and engine a claude-token run finds claude on its PATH
    Given an engine approval checkout on a Node image requesting open at policy version "3" with a claude-token grant
    When the product runs the Claude Code version check through the devcontainer CLI
    Then the command printed a version of Claude Code
    And the product returns zero and no container, no network carries the run's label

  # ===== Slice-109: Codex installed when the project lacks it =====
  #
  # Authorities: the item slice-109, docs/charter.md "Built on the devcontainer CLI, 2026-12-04".
  # The login, the threat model, the documents and the step rules are credentials-run.feature's
  # slice-109 block.
  #
  # Rule 1, the pin. A codex-login grant makes the run's harness Codex. OpenAI publishes no dev
  # container feature, and a third-party one read (jsburckhardt's) always installs the latest
  # release, so its digest pins nothing. The product ships its own install, a local feature of its
  # own: Codex 0.177.3, the release asset
  #   https://github.com/openai/codex/releases/download/rust-v0.177.3/codex-package-x86_64-unknown-linux-musl.tar.gz
  # whose SHA-256, checked before anything is installed, is
  #   385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850
  # with the package kept whole and codex on the PATH. No library is needed.
  #
  # Rule 2, how it reaches the CLI. Tried 2026-12-18 with the devcontainer CLI 0.86.0 and Docker on
  # node:22-bookworm-slim: a local feature is accepted only below the workspace folder's own
  # .devcontainer ("Resolved path must be a child of the .devcontainer/ folder"). So `up` gets the
  # install with --additional-features naming it below the .devcontainer of the run's kept copy,
  # which is then the workspace folder, as for a project with local features; workspaceMount still
  # binds the checkout. That `up` built the image, and under the run's read-only, no-capability,
  # no-network layer `codex login status` and a `codex exec` that edited a file in the checkout both
  # succeeded against a stand-in model endpoint. The install downloads while the image is built, so
  # the image needs a way to fetch HTTPS (curl, or Node, or apt-get to add curl).
  #
  # Rule 3, approval. The install is the product's own bytes, not the checkout's, so
  # read-configuration is not given it. The approval records the version and the SHA-256, so a
  # product with another pin asks for approval again. The review says so in exactly this line:
  #   Run adds Codex 0.177.3 (release package SHA-256 385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850), with its own update check, analytics, plugins and sandbox off; the container is the sandbox.
  #
  # Rule 4, when. The grant is held and no key of the configuration's own "features" has "codex" as
  # its last path element, any publisher, tag or digest. A codex installed by the image or a
  # Dockerfile is not detected and the pinned one is added too. With both harness grants, both
  # installs are added.
  #
  # Where each row fails today: codex-login is an unknown kind, so approve and run report
  # policy.credential_kind, exit 2.

  @slice-109 @ID-HOME-40 @local-engine-fixture @linux
  Scenario Outline: A codex-login run adds the pinned Codex install only when the project lists no codex feature
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    And the checkout's devcontainer.json lists the features "<listed>"
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the "up" call was <given> the product's install of Codex "0.177.3" with that release package's SHA-256, below its workspace folder's ".devcontainer"
    And the approve output <says> the whole line that names the added Codex install
    And the checkout holds no file of the install
    And it exits with code 0

    Examples:
      | listed                                             | given     | says          |
      |                                                    | given     | has           |
      | ghcr.io/jsburckhardt/devcontainer-features/codex:1 | not given | does not have |

  # The person's command is `itos container run -- codex exec "<prompt>"`. This row runs that
  # `codex exec` and adds only -c settings that point the model provider at a stand-in Responses
  # endpoint the same command starts inside the container (requires_openai_auth, so the shared login
  # is what it sends). The stand-in asks for one shell command, which writes the file, then answers.
  # No model, account or outside network.
  @slice-109 @ID-HOME-41 @engine @linux
  Scenario: With the real CLI and engine a headless codex exec runs the pinned Codex and edits the checkout
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with a codex-login grant and a private account home
    When the product is asked to approve and then runs "codex --version" and a headless "codex exec" against the stand-in endpoint through the devcontainer CLI
    Then the command printed the line "codex-cli 0.177.3"
    And the stand-in endpoint received the synthetic login's access token
    And the checkout holds the file the stand-in asked Codex to write
    And the account home's login still holds the synthetic login
    And the product returns zero and no container, no network carries the run's label

  # Two repairs to Rules 1 to 4 of this block, both in the install any harness of the product's uses.
  #
  # Rule 5, the download. It works on any apt-based image: curl when the image has it, else a Node
  # that has a global fetch, else it adds curl with apt. A Node too old to have fetch, as
  # node:16-bookworm-slim's, does not end the install.
  #
  # Rule 6, the folder. The project's local features and the product's install are each kept, in
  # folders of their own. The install's folder below the kept copy is no local feature's folder of the
  # project, holds none and lies in none, whatever the project named its own, and the feature name
  # given with --additional-features is none of the project's. A project's folder called
  # itos-container-codex, or anything below that name, is as good as any other: nothing is refused.
  # Which other name the install then takes is the implementer's choice.
  #
  # Where each row fails today: in ID-HOME-47 the install is written into, over or around the
  # project's folder. ID-HOME-48 builds a real image whose project feature is overwritten, so the
  # command does not find what it installs. In ID-HOME-49 the install calls a fetch that does not
  # exist and "up" fails. ID-HOME-48 and 49 are real-engine rows, red and green in CI.

  @slice-109 @ID-HOME-47 @local-engine-fixture @linux
  Scenario Outline: A project's local feature keeps its folder and its bytes beside the product's install
    Given a credential approval checkout with private synthetic sources
    And the account home holds a synthetic Codex login in ".codex-login", linked from ".codex" beside a config.toml and an AGENTS.md
    And the credential approval request is "codex" on "offline"
    And the checkout's devcontainer.json lists the local features "<local>", each in its own folder
    When itos-container is asked to approve at a terminal and is answered yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the "up" call's workspace folder held each listed local feature with the checkout's bytes
    And the "up" call was given the product's install of Codex "0.177.3" in a folder that no listed local feature is, holds or lies in
    And it exits with code 0

    Examples:
      | local                                          |
      | ./itos-container-codex                         |
      | ./itos-container-codex/inner                   |
      | ./itos-container-codex, ./itos-container-codex-2 |

  @slice-109 @ID-HOME-48 @engine @linux
  Scenario: With the real CLI and engine a project's features named as the product's install run beside it
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with a codex-login grant and a private account home
    And its configuration has the local features "./itos-container-codex" and "./tools/itos-container-codex", each installing its own marker
    When the product is asked to approve and then runs "sh -c 'cat /usr/local/share/marker-1 /usr/local/share/marker-2; codex --version'" through the devcontainer CLI
    Then the command printed the line "marker-1"
    And the command printed the line "marker-2"
    And the command printed the line "codex-cli 0.177.3"
    And the product returns zero and no container, no network carries the run's label

  @slice-109 @ID-HOME-49 @engine @linux
  Scenario: With the real CLI and engine the install fetches Codex on an image with no fetch and no curl
    Given an engine approval checkout on a Node image with no global fetch and no curl requesting offline at policy version "3" with a codex-login grant and a private account home
    When the product is asked to approve and then runs "codex --version" through the devcontainer CLI
    Then the command printed the line "codex-cli 0.177.3"
    And the product returns zero and no container, no network carries the run's label

  # ===== Slice-117: pi installed by the product =====
  #
  # Authorities: the item slice-117, docs/charter.md "Built on the devcontainer CLI, 2026-12-04".
  # The login and the documents are credentials-run.feature's slice-117 block.
  #
  # A pi-login grant makes the run's harness pi. No published feature pins pi, so the product ships
  # its own install, a local feature kept outside the checkout: the npm package
  # @earendil-works/pi-coding-agent 1.4.0, whose tarball is checked before anything is installed
  # against the integrity
  #   sha512-Z41LpZ3yYHSC/UUps6Mr39UMFPwH8elhJBG9DY1P7kuzsE5qSK/6eMj2EHzO5evJRQWLbKSqUMw+4nCNtIyiQg==
  # with pi on the PATH. pi's package has no shrinkwrap, so its dependencies are not pinned. The
  # image must have Node 22.19 or later and npm; without them up fails as any feature's install does.
  # The approval binds the version and the integrity, which are part of the fingerprint, so a product
  # with another pin asks for approval again. read-configuration is not given the install: tried with
  # devcontainer CLI 0.86.0, a local feature outside the checkout is refused there, as an absolute
  # path ("An Absolute path to a local feature is not allowed.") and as a relative one ("Resolved
  # path must be a child of the .devcontainer/ folder."), and the checkout holds no file of the
  # install. up alone gets the pinned install, from the run's own copy outside the checkout, and only
  # when it is needed: the grant is held and no key of the configuration's own "features" has "pi" as its last path element,
  # any publisher, tag or digest. A pi installed by the image or a Dockerfile is not detected and the
  # pinned one is added too.
  #
  # Where each row fails today: pi-login is an unknown kind, so approve and run exit 2 with
  # policy.credential_kind. The steps about each call require that the call was made.

  @slice-117 @ID-PI-02 @local-engine-fixture @linux
  Scenario Outline: A pi-login run adds the pinned pi install only when the project lists no pi feature
    Given a credential approval checkout with private synthetic sources
    And a synthetic pi agent folder of mode 0755 holding a synthetic login beside settings and a session
    And the credential approval request is "pi" on "offline"
    And the checkout's devcontainer.json lists the features "<listed>"
    When itos-container approves at a terminal and answers yes
    And a local Engine API fixture that lists and removes containers by label
    And itos-container runs with "run -- git status"
    Then the read-configuration call was made and was given no product install of pi
    And the "up" call was <given> the product's install of pi "1.4.0" with that package's integrity
    And the stored approval <binds> the product's pi "1.4.0" with that package's integrity
    And the approve output <says> the whole line "Run adds pi 1.4.0 (npm package integrity sha512-Z41LpZ3yYHSC/UUps6Mr39UMFPwH8elhJBG9DY1P7kuzsE5qSK/6eMj2EHzO5evJRQWLbKSqUMw+4nCNtIyiQg==); its dependencies are not pinned."
    And the checkout holds no file of the install
    And it exits with code 0

    Examples:
      | listed                        | given     | binds         | says          |
      |                               | given     | binds         | has           |
      | ghcr.io/example/features/pi:1 | not given | does not bind | does not have |

  @slice-117 @ID-PI-05 @engine @linux
  Scenario: With the real CLI and engine a pi-login run finds the pinned pi on its PATH
    Given an engine approval checkout on a Node image requesting offline at policy version "3" with a pi-login grant
    When the product runs "pi --version" through the devcontainer CLI
    Then the command printed exactly "1.4.0"
    And the product returns zero and no container, no network carries the run's label

  # slice-108, the real CLI and engine: a caller resumes a session across two runs, as the unattended
  # driver does. Each run names three mounts, repeated: the session home, the checkout itself and the
  # temporary directory, each at its own absolute path, and passes the session home as
  # CLAUDE_CONFIG_DIR with --env. No harness and no account are involved: the command writes and reads
  # synthetic files. Red and green are CI-only, by dispatch; ci.yml shards this file under "other", so
  # no workflow entry is added.
  @slice-108 @ID-TURN-08 @engine @linux
  Scenario: With the real CLI and engine a second run finds the first run's files at the same absolute paths
    Given an engine approval checkout on the native engine requesting offline at policy version "3"
    And synthetic caller directories "home" and "tmp" exist beside the checkout
    And run's own environment holds "CLAUDE_CONFIG_DIR" as the path of "home"
    When the product runs "sh -c 'pwd > $CLAUDE_CONFIG_DIR/where; echo turn-one > $CLAUDE_CONFIG_DIR/session; echo scratch > <dir tmp>/x'" with "--mount <dir home> --mount <checkout> --mount <dir tmp> --env CLAUDE_CONFIG_DIR"
    And the product runs "sh -c 'cat $CLAUDE_CONFIG_DIR/session'" with "--mount <dir home> --mount <checkout> --mount <dir tmp> --env CLAUDE_CONFIG_DIR"
    Then the second run printed "turn-one"
    And "home" on the host holds "where" with the checkout's absolute path and "session" with "turn-one"
    And "tmp" on the host holds "x"
    And the second run asked for no approval
    And no container, no network carries either run's label

  @slice-34 @ID-HOME-50 @local-engine-fixture
  Scenario Outline: Status and stop of a recorded home session keep the home inspection within their budget
    Given a recorded home session whose home inspection is delayed during "<operation>" and an independent timely home control
    When status or stop exhausts its remaining budget on that inspection through both local backends
    Then the delayed command reports temporary failure within its original budget and the timely home control completes
    And no late observation starts a worker or publishes completion after expiry and the original home intent is retained

    Examples:
      | operation                      |
      | home inspection during status  |
      | reconciliation during stop     |

  @slice-34 @ID-HOME-51 @local-engine-fixture
  Scenario Outline: Consented reset retires a recorded unreferenced home without allocating a replacement
    Given an independently recorded unreferenced home that is "<condition>" and no run by this launcher
    When terminal reset retires the home and reset of the old ID is repeated through both local backends
    Then reset durably retires exactly that generation and records one successor without creating a volume or worker
    And repeated reset of the old ID leaves the recorded successor unchanged

    Examples:
      | condition                          | before                       |
      | present with a retained marker     | retained marker with exit 0  |
      | missing after external removal     | run.home-refused with exit 1 |
      | deleted by prior consent           | run.home-refused with exit 1 |

  @slice-34 @ID-HOME-52 @local-engine-fixture
  Scenario Outline: Consented deletion of a recorded home stays inside its own scope
    Given independent recorded old and current home generations differing by "<identity>" with no claims and a deletion control
    When the person deletes only the chosen recorded home with consent and repeats the deletion through both local backends
    Then exactly the selected owned storage is absent and its scope is durably disabled while the other home retains its marker
    And repeated deletion issues no volume removal and keeps the ownership tombstone until a consented reset records a successor without allocating

    Examples:
      | identity          |
      | host GID          |
      | checkout identity |
      | local daemon      |

  # Test both race orders with deterministic barriers: a launch claims while the
  # prompt waits, and a launch attempts a claim after pending deletion is durable.
  # Each invocation's own operation budget applies; never sleep to order events.
  # The uncertain-create row releases its delayed matching resource before session
  # stop; neither controller death nor name-only absence supplies that evidence.
  @slice-34 @ID-HOME-53 @local-engine-fixture
  Scenario Outline: Home management protects every recorded session claim
    Given a recorded home shared across state roots whose session record shows "<reference>"
    When reset and delete are requested, ordinary stop recovers the recorded session and fresh consented management is retried through both local backends
    Then the referenced home is refused with recovery.home-in-use before any home mutation and no management attempt stops a worker
    And a claim recorded during consent prevents retirement
    And only confirmed session cleanup releases the claim so fresh consent retires the exact home

    Examples:
      | reference                                 |
      | running with live controller              |
      | running after controller death            |
      | exited worker not yet removed             |
      | unstarted owned worker                    |
      | uncertain worker create                   |
      | paused launch before worker create        |
      | running with a held session operation lock |

  # The replacement control substitutes a foreign same-named volume after the
  # first confirmed removal and before retry. Hold absence inspection after lost
  # replies so that the first attempt must actually retain uncertainty.
  @slice-34 @ID-HOME-54 @local-engine-fixture
  Scenario Outline: Interrupted retirement of a recorded home stays bounded and recoverable by exact ID
    Given a recorded unreferenced owned home with retirement fault "<fault>" and independent timely and replacement-volume controls
    When consented reset and delete meet the fault and fresh status and consented retries follow through both local backends
    Then the first action reports recovery.temporary within its original budget or loses its controller without claiming completion
    And fresh status retains the pending action and exact home retry and the retry confirms absence without a second successful removal
    And the replacement-volume control is refused before deletion and no expiry permits a late mutation or completion publication

    Examples:
      | fault                                                 |
      | removal reply lost and absence inspection unavailable |
      | completion publication fsync fails                    |
      | controller dies after durable action intent           |
      | controller dies after removal                         |
      | engine removal consumes remaining budget              |
      | engine reports volume in use                          |

  # ===== Slice-118: a pinned Antigravity CLI, run headless and over ACP =====
  #
  # Authorities: the item slice-118. The grant, the threat model, the documents and the step rules
  # are credentials-run.feature's slice-118 block.
  #
  # Rule 1, the pin. An agy-login grant adds the product's own install of agy 1.5.27, the unmodified
  # release archive
  #   https://github.com/google-antigravity/antigravity-cli/releases/download/1.5.27/agy_cli_linux_x64.tar.gz
  # whose SHA-256, checked before anything is installed, is
  #   7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2
  # The archive holds one file, "antigravity", installed as agy on the PATH. No library is needed.
  # The image also needs the system's CA certificates for Google's HTTPS: node:22-bookworm-slim has
  # none, so the install adds them when they are missing. It is added whenever the grant is held,
  # whatever the project's own image or features already install.
  #
  # Rule 2, how it reaches the CLI. A local feature of the product's own, below the .devcontainer of
  # the run's kept copy, given to `up` with --additional-features (the devcontainer CLI accepts a
  # local feature only there). No checkout file is written.
  #
  # Rule 3, approval. The approval records the version and the SHA-256, so another pin asks for
  # approval again. The review says so in exactly this line:
  #   Run adds Antigravity CLI 1.5.27 (release archive SHA-256 7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2) as agy.
  #
  # The real-engine rows use no model, account or outside network. The same command starts a
  # stand-in endpoint inside the container, over plain HTTP, and points agy at it: CLOUD_CODE_URL
  # for `agy -p`, --cloud_code_endpoint for `agy acp`. The synthetic login expires far in the
  # future, so no refresh is tried. Their Givens only write files; their When approves and runs and
  # keeps every outcome, a refusal included, for Then. They run the test assembly that takes a
  # private account home.
  #
  # Where each row fails today: agy-login is an unknown kind, so approve and run report
  # policy.credential_kind, exit 2, and each row fails at its first Then.
