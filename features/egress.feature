@phase-1
Feature: Run through the approved egress proxy
  An allowlist run sends HTTPS only through its owned proxy to exactly the
  approved names. Ignoring proxy variables gives the worker no route out.
  Offline runs keep network none. Approval and a running session's frozen
  permissions are different things: changing one cannot widen the other.

  # Slice-27, specified against main and the slice-26 and T-40 branches.
  # Authorities: charter milestone two step 1; contract AC-02/04/09..14/16/18/38;
  # decisions 0022 (T-38), 0023 (policy), 0025 (q-52); architecture.md Slices;
  # arc42's Egress run; approval.feature's Slice-26 block; T-40's phase-1 entry.
  # This spec owns this file only. Implementation changes the neighbouring live
  # scenarios below in its feat commit, never in the red step commit.
  #
  # q-52, the person, 2026-11-09 18:15 UTC: ask for consent again only when the
  # settings fingerprint changes. An egress allowlist or credential grant needs
  # the person at a real terminal. --fingerprint is accepted only for offline
  # settings without credentials. For a ready grant candidate it always refuses
  # approve.terminal-required, exit 1, even if matching, malformed or supplied at
  # a terminal; its fix names bare "itos container approve" at a terminal. Bare
  # nonterminal/JSON grant approval keeps approve.confirmation-required with only
  # that interactive fix. No keys, signatures or human-authentication claim.
  # An unsandboxed host agent can fake a terminal; docs/security.md must say so.
  # Slice-26's current branch already changes ID-APPROVAL-45 to this refusal,
  # adds interactive consent in 42/43 and no second prompt in 46. Preserve those
  # changes on integration, including 47's precedence and the offline controls.
  # Credential syntax/delivery belongs to slice-29/30/31/33, not this feature.
  #
  # Carry forward matching allowlist-v1 approvals, including ones recorded before
  # run's gate lifts. Keep their canonical bytes, fingerprint and generation.
  # The gate lifting changes no approved setting and creates no new profile.
  # These records already bind the list, CONNECT/443/first-hello boundary and
  # proxy image; q-52 is enforced before they can be written. Reordering or IDNA,
  # case or trailing-dot respelling keeps consent; adding/removing/replacing a
  # name, changing mode/version or the pinned proxy reference changes it.
  # A local mismatch says exactly "run approval changed at <pointers>; use itos
  # container approve", with sorted comma-separated JSON pointers and no values.
  # Local mismatches precede even an engine connection. Keep slice-26's shorter
  # changed message when atomic selection has no comparison available.
  #
  # Required supersessions, stated in the implementing feat commit's body:
  # - Remove ID-POLICY-62 and ID-APPROVAL-51's temporary version-2 refusals.
  #   EGRESS-01/02/03 replace them with changed, allowlist and offline run cases.
  # - Remove the remaining version-2 gate in readiness/domain/inspect.go and
  #   cmd's opt-in distinction. ID-POLICY-60/61 and the three policy.feature
  #   comments about only file-only doctor reading version 2 are already removed
  #   or corrected by slice-26: ensure none survive integration. Replace the
  #   corresponding zero-value gate test, retaining malformed-policy precedence.
  # - Remove "Run cannot start this profile yet: it refuses every version 2
  #   policy for now." from presentation and its scenario rows, including
  #   ID-APPROVAL-42, 43 and 46. Retain every grant/handshake/log disclosure.
  # - Extend run.feature's inspection-only journal and the shared
  #   doctorAllowedJournal/doctorAllowedRequest assertion behind "no engine
  #   mutation or image acquisition was attempted". Allowlist fixtures may also
  #   permit GET /images/<pinned proxy reference>/json without a query, only when
  #   image inspection is permitted. Other image paths, queries, mutations and
  #   acquisition stay forbidden; allowImage=false still permits neither image.
  #   Preserve empty-journal approval refusals, offline worker-image-only journals,
  #   argv/JSON precedence and existing identity safeguards. This shared assertion
  #   is reused in EGRESS-04/05/06/08/20, not just run.feature.
  # Update CLI/CONFIG/run help for approved offline or allowlist runs; keep the
  # hidden proxy command out of help/completion. In the same implementation PR,
  # record the gate removal and runtime observation handoff in docs/decisions,
  # update arc42's building blocks/runtime/status, and restore Solution strategy's
  # doctor/approve/run agreement on accepted inputs and effective settings.
  # Ordinary doctor and approve now check egress prerequisites read-only too.
  # docs/security.md repeats the status limitations below, q-52 and the existing
  # late-checkout-socket gap. No claim that this closes that separate IPC route.
  #
  # All prerequisites are merged: slice-26, T-39, T-40, T-51 (real RefusalLog)
  # and T-52 (CGO_ENABLED=0 acceptance binaries). Bind the streaming writer to
  # Runner and Recovery; no nil/discard/fake in production. A copy failure retains
  # resources. Slice-28 adds native sequence/gap, proxy-failure and recovery proof;
  # existing failure closure and cleanup remain mandatory here.
  #
  # Architecture and libraries: extend run/doctor/approve/status via their own
  # domain/port/adapter siblings and shared readiness/approval/session APIs.
  # Add internal/slices/egressproxy/command only, a thin handler over egress's
  # Proxy port. Only cmd assembles it with egress/tcp and supplies stdout as its
  # Log. Cmd is the only place joining policy's concrete canonicalisation and
  # egress. Egress imports no policy or session engine; no slice imports another.
  # T-38/q-51 chooses our existing standard-library proxy, with no interception
  # code and no new library/service. Reuse pinned Go 1.27.4 (debug/elf in an
  # adapter), moby client v0.6.2/api v1.56.1, x/term v0.46.0 and creack/pty v1.1.24.
  # Preserve notices; do not widen domain/port imports for executable inspection.
  #
  # The product proxy reference is exactly
  # docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835
  # as slice-26 binds it. Inspect that cached image, its config, linux, the engine's architecture (amd64 or arm64) and
  # digest attestation; never pull/build or use the worker's image as a fallback.
  # Missing image uses doctor.image.missing (exit 3), with this exact fix:
  # docker pull docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835
  # Other unusable proxy observations use doctor.egress-image, exit 3, subject
  # that reference, with guidance to restore its verified cached linux/amd64 image.
  # No engine response body or substitute image value is printed.
  # Require native Docker >=28.0 and negotiated API >=1.48 for allowlist only:
  # doctor.egress-engine, exit 3, subject DOCKER_HOST, fix naming both minimums.
  # Unknown/malformed versions refuse too; actual post-create verification stays
  # mandatory because a version alone cannot prove isolated bridge support.
  #
  # Resolve the controller's own executable, not PATH or a checkout-supplied path.
  # Require a readable regular static Linux ELF of the engine's architecture (amd64 or arm64) outside the pinned checkout;
  # inspect ELF headers without executing helpers. Wrong class/machine, PT_INTERP
  # or a dynamic dependency, unreadable/uninspectable input and a resolved path
  # inside the checkout refuse doctor.egress-executable, exit 3, before create,
  # with guidance to use the installed static Linux amd64 release outside it.
  # The existing hard-link/socket/checkout scans remain. Offline needs none of
  # these proxy prerequisites. OS/architecture are values in domain tests.
  #
  # Snapshot-to-session handoff: Names is the frozen policy's canonical names,
  # one per line without final newline, not the raw YAML nor current approval.
  # Egress.ImageID is the freshly inspected proxy CONFIG ID, not the manifest
  # digest in proxy.image. Preserve that observation durably with the original
  # session binding before any create; recovery must recover the same ID without
  # consulting current policy, current approval or a replacement cached image.
  # It is runtime evidence, not a new permission or fingerprint input. Keep the
  # canonical approval snapshot unchanged; version any extended execution record
  # and retain old offline recovery. Never infer a config ID from a manifest hash.
  # The implementation's decision record must document that durable mapping.
  #
  # T-40's exact launch remains: pin/scan/anchor, owned isolated internal IPv4
  # bridge with no gateway, owned IPv4 egress bridge, owned proxy, verify/start/
  # ready, then verified worker. Proxy has both networks, ip_forward=0, no ports,
  # only the read-only /itos-container executable bind, fixed UID:GID and all
  # T-38 restrictions. Its Cmd is /itos-container __egress-proxy -- <each name>;
  # Env is only the inert image's defaults. Worker has only the internal network
  # and its existing checkout/tmpfs mounts and restrictions. HTTP_PROXY,
  # HTTPS_PROXY and lowercase forms name http://<proxy internal IPv4>:3128;
  # NO_PROXY/no_proxy are localhost,127.0.0.1,::1. No worker engine access, added
  # route, capability, published port, fallback, proxy restart or policy reload.
  # Preserve 10 s calls/120 s startup/30 s cleanup, no workload lifetime limit.
  # Bind T-40's watcher and cleanup even before slice-28's native failure proof.
  # run.proxy-failed and run.proxy-exited use exit 1 unless an observed nonzero
  # workload exit wins; unknown exits stay unknown and cleanup errors stay separate.
  #
  # Plain doctor names allowlist-v1, the exact canonical list and proxy reference,
  # CONNECT/443 without interception and the isolated internal network. Its JSON
  # keeps schema 1 and existing effective settings; inspection.ready requires the
  # new observations. File-only doctor remains file-only and makes no such claim.
  # For status, derive each grant from that session's validated original snapshot,
  # even if current requests/approval have changed or disappeared. Add an optional
  # sessions[].egress object {profile:"allowlist-v1",allow:[names],limitations:[text]}.
  # Offline entries omit it. The limitations are these four strings, in order;
  # plain status prints them beside the session's profile and network.allow lines:
  #   No TLS interception: the proxy verifies the CONNECT name and the first ClientHello's SNI.
  #   It cannot see the HTTP Host inside TLS or anything after that hello, a second hello after a HelloRetryRequest included, so fronting remains a limit, as does a hello the upstream reads differently, and it cannot stop data sent to an allowed service.
  #   Clients that omit SNI or send ECH, and SSH over 443, are refused.
  #   The proxy logs each refusal, but a stored log is no proof that every refusal was kept: a log that ends early reads as a complete one.
  # Report facts for both live and completed sessions, never re-open consent or
  # claim a stored count proves completeness. No new log count/path in this slice.
  #
  # Fast tests beneath these scenarios (no engine):
  # - In cmd, feed real policy.Inspect with its real IDNA adapter to
  #   egress/domain.NewAllowlist; do not copy either implementation into the test.
  #   Include every accepted policy hostname vector, mixed case, trailing ASCII
  #   and Unicode dots, IDNA A/U labels, hyphens/digits, 63-byte labels and total
  #   253-byte names, plus a fixed deterministic generated corpus. For every
  #   accepted policy result, egress accepts the WHOLE list and admits each exact
  #   name:443. Assert independent expected names for the named vectors so that
  #   skipping inputs or normalising twice cannot hide drift. Invalid raw variants
  #   stay refused by egress. This is the fast cross-engine drift check; no new
  #   domain-to-domain import, random per-push fuzz run or real-engine dependency.
  # - Cmd tests hold non-nil Names at every inspector, the hidden handler's real
  #   adapter, Engine.Executable and both real RefusalLog bindings. Handler tests
  #   use egress/port/porttest, preserve every argv name after --, log only records
  #   to stdout, put safe typed failures on stderr and return nonzero on Serve
  #   failure. An unknown command is not red evidence for a handler test.
  # - Shared executable-observation contracts run against an I/O-free fake and
  #   the real adapter over synthetic ELF files. Test runtime image handoff,
  #   persisted original config ID, restart/recovery and refusal of missing or
  #   conflicting observations; never extend an approval by writing observation
  #   data. Canonical snapshots and prior offline records remain byte-compatible.
  # - Run session/approval/readiness/egress contracts and cmd tests. Neighbours are
  #   policy, approval, run, offline, lifecycle, recovery, sockets, hardlinks and
  #   anchors, with native cases only in their CI tier. Extend the existing engine
  #   shard file selection/contract to include this whole file in the other shard;
  #   never let new @engine scenarios be silently unassigned. No gate weakening.
  #
  # Step handoff: generic runs/exit/output, approval checkout/seed/record checks,
  # run preflight checkpoint/journal assertions and terminal approval steps exist
  # in approval_steps_test.go and run_preflight_steps_test.go. Slice-26 supplies
  # request/edit/oracle and review-list steps. Every phrase specific to "egress"
  # below is NEW unless it is one of those generic assertions. Add definitions
  # in a red test commit, never implement production behaviour in that commit.
  # EGRESS-11 also needs the NEW step "the active approval record is snapshotted".
  # After the generation-1 assertion and before the second invocation, refresh
  # recordBefore and recordInfo from that stored record, as approvalCapture does:
  # bytes (including generation), inode and mtime. Never seed or rewrite approval
  # here, recapture during the second approvalTerminal, or relax any of
  # approvalRecordUnchanged's byte, os.SameFile or mtime comparisons.
  # The local egress fixture extends the recorded HTTP Engine API fixture with
  # T-40's networks, proxy stdout-ready/exit and two independent image responses.
  # Its default daemon is 28.0/API 1.48; the worker's image and the proxy's image
  # have DIFFERENT config IDs so swapping them cannot pass. Fault scripts change
  # only their named observation. Multi-command steps capture each invocation's
  # output/exit/journal independently (doctor --json, approve --json, then run);
  # all Then assertions apply to all three, not just the last response. The
  # exact changed-list assertion compares the message after the normal CLI prefix
  # and rule, and checks both output streams for either list's names.
  # Givens only write policy/independent canonical approval or original session
  # records, set response/fault scripts, copy fixture executables and snapshot
  # files. They never require a successful product approval or launch. An earlier
  # approval is seeded in slice-26's exact format, with no invented provenance.
  # The completed status fixture seeds original runtime evidence too. No fake
  # Docker client or source-text assertion stands in for the actual CLI/adapter.
  # EGRESS-03 supplies a native offline-compatible pre-28 daemon and no proxy
  # image; the binary is copied, not hard-linked, inside the temporary checkout.
  # EGRESS-20 uses the same copy with an allowlist and healthy engine/image facts.
  # It executes only that built test binary, never checkout hooks or workload
  # code on the host. This holds the real command-to-executable-check wiring;
  # EGRESS-07 covers ELF inputs that an OS loader could not execute as a CLI.
  #
  # All CI Givens provision ONLY trusted test controls, private temporary checkout
  # and state, a synthetic approval, and the worker probe. Product launch happens
  # in When, whose nonzero/timeout result is captured for Then, not a setup error.
  # Existing engineFixtureAllowed guards every native access, not just @engine.
  # Use the release-shaped static product and prepared pinned fixture images.
  # No real model, account, credential, public endpoint, host resolver/firewall
  # rewrite or product test bypass. TLS servers generate ephemeral test key
  # material in memory; only public trust/certificates reach the client fixture.
  # Endpoint networks use addresses outside T-39's refused table (11.22.33.0/24
  # is an example), not documentation addresses it rejects. After the worker
  # reaches its sentinel barrier, the harness attaches the proxy to the endpoint
  # fixture network as decision 0022 allows. Never alter the worker's network or
  # the product's two networks; record this extra harness attachment separately.
  #
  # First-instruction denial probes execute before that barrier, and running
  # probes after it. Every route/resolver has nonce-bearing successful independent
  # controls before and after, distinct from the worker nonce and its own loopback
  # controls. Keep controls in disposable namespaces as offline isolation does.
  # For Docker DNS use real embedded DNS and an alias on an OUTSIDE fixture network,
  # never an alias on the worker's internal network: resolving the owned proxy is
  # allowed and is not an escape. Check no unauthorized external query/answer,
  # not absence of 127.0.0.11. Exercise TCP and UDP; reopen topology if q-50's
  # no-forwarding premise fails. An unavailable control fails, never skips.
  # Request/hello tables run on one worker per scenario, with separate connections
  # and a known-good tunnel before and after each bad attempt. Send raw CONNECT
  # text so the client cannot canonicalise a spelling before the proxy sees it.
  # Observe peer certificate, upstream receipts/bytes, worker progress and native
  # configuration independently. Proxy denial happens before dial for bad heads;
  # a bad hello may open upstream TCP but sends zero upstream bytes and none back
  # after 200. No timeout/empty log alone proves a boundary or a completed probe.
  # Normal product cleanup must confirm owned resources absent; harness cleanup
  # is a safety net and cannot satisfy that assertion or erase failure evidence.
  #
  # These are expected reds, not measured evidence. On main the version-2 gate
  # precedes all run behaviour; on slice-26 it still does, while doctor/approve
  # omit runtime prerequisite checks and keep the temporary warning. T-39/T-40
  # are unbound. Each runtime scenario first requires an actual successful worker
  # or positive tunnel, so "refuse every run" cannot satisfy its negative probes.
  # Non-engine reds run with @wip removed after definitions exist; real-engine
  # reds use the guarded CI selector, then ordinary green after implementation.

  # Approval comparison and the gate's replacement.
  @slice-27 @ID-EGRESS-01 @local-engine-fixture @linux
  Scenario Outline: Run explains a changed approved list and stops for approval after read-only inspection
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    And an egress-capable local Engine API fixture
    And a seeded matching approval at generation "7"
    And the egress request is edited to "<request>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then run reports preflight problem "run.approval-changed" with exit 77 and subject ""
    And the egress refusal says exactly "run approval changed at <pointers>; use itos container approve; needs approval (exit 77)" without either list's values
    And the egress run Engine API journal contains inspection requests only
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

    Examples:
      | request                                             | pointers                                                      |
      | add other.example                                   | /policy/network/allow                                         |
      | remove registry.example.org                         | /policy/network/allow                                         |
      | replace api.example.com with api.example.net        | /policy/network/allow                                         |
      | replace api.example.com with xn--pi-6kc.example.com | /policy/network/allow                                         |
      | version 2 offline                                   | /policy/network/allow, /policy/network/mode, /profile, /proxy |

  # Read-only readiness and delivery. All fault cases have 02/04 as controls.
  @slice-27 @ID-EGRESS-04 @local-engine-fixture @linux
  Scenario: Doctor describes the executable allowlist profile without granting it
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com xn--bcher-kva.example"
    When ordinary doctor inspects the egress request in plain and JSON modes
    Then doctor reports ready only after inspecting both pinned images and the installed static executable
    And plain doctor names the exact list and proxy image with CONNECT on 443 and an isolated internal network
    And both doctor outputs report the same independently calculated allowlist candidate with approval missing
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

  @slice-27 @ID-EGRESS-05 @local-engine-fixture @linux
  Scenario Outline: An absent cached proxy image names its exact pull without acquiring it
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And only the pinned proxy image is absent from the egress fixture
    When itos-container runs with "<command>"
    Then the egress prerequisite reports "doctor.image.missing" with exit 3 and the pinned proxy reference as subject
    And its fix names exactly "docker pull docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835"
    And no engine mutation or image acquisition was attempted
    And it never prompts or records approval
    And the approval checkout and host state are unchanged

    Examples:
      | command                 |
      | doctor                  |
      | doctor --json           |
      | approve --json          |
      | run -- fixture-workload |

  @slice-27 @ID-EGRESS-06 @local-engine-fixture @linux
  Scenario Outline: Egress refuses a daemon that cannot supply the isolated bridge
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And the egress fixture advertises Docker "<version>" with negotiated API "<api>"
    When doctor approve and run inspect that egress request
    Then each reports "doctor.egress-engine" with exit 3 and guidance naming Docker 28.0 and API 1.48
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | version | api  |
      | 27.5.1  | 1.47 |
      | 28.0.0  | 1.47 |

  # Slice-78, the refusal review the owner accepted on 2026-12-02 (docs/charter.md,
  # "Refusal review, accepted 2026-12-02"; docs/decisions/STANDING.md:18). It drops a
  # refusal and adds no guard, so it needs no threat model (STANDING.md:31).
  # doctor.egress-engine no longer reads the daemon's release string: Docker's
  # Version field takes suffixes (28.3.3-ce, -rc.N, +dfsg1) and may be absent. The
  # only engine prerequisite for an allowlist is the negotiated API, 1.48 or newer,
  # parsed as today by apiNumber; an unknown or malformed API still refuses. The
  # rows 27.5.1/1.47 and 28.0.0/1.47 of ID-EGRESS-06 keep that floor. The real check
  # stays the post-create verification of the internal, gateway-less network, which
  # this slice does not touch. egressVersion in
  # internal/engine/readiness/domain/egress.go becomes the API test alone, and
  # port.Version.Release, which then has no reader, is dropped with the docker
  # adapter's assignment (readiness/docker/engine.go:154); TestEgressVersionMinimum
  # (egress_test.go:80-96) is rewritten to the API cases alone (1.48 and newer pass;
  # "", "1.47" and "bad" refuse), and fixtures stop setting VersionData.Release. The
  # problem's rule, exit 3, subject DOCKER_HOST and fix text stay as they are ("use
  # native Docker 28.0 or newer with negotiated API 1.48 or newer": 28.0 is the
  # release that brings API 1.48), so ID-EGRESS-06's guidance step is unchanged.
  # Approve and run share the same inspection and stop refusing these releases too;
  # only ordinary doctor is exercised here.
  #
  # Steps all exist: "the egress fixture advertises Docker "…" with negotiated API
  # "…"" (egressDaemon) sets /version's Version, its Engine component and /info's
  # ServerVersion to the text, or removes them for "unknown", and the ping and
  # /version ApiVersion to the API; the rest are ID-EGRESS-04's.
  # Red first: today each row is refused as doctor.egress-engine, exit 3, so it fails
  # at its first Then, "doctor reports ready only after inspecting both pinned images
  # and the installed static executable" (the JSON result is not ready).
  # Landing: ID-EGRESS-06's "unknown | 1.48" row is live and contradicts this rule;
  # the scenario-moves gate forbids changing it in the test commit, so the fix
  # commit deletes that row. The fix also updates the "Docker 28.0 or newer" wording
  # in docs/CLI.md, docs/CONFIG.md and docs/architecture/arc42.md's readiness row to
  # say the release string is not read and API 1.48 is the floor. The implementer
  # may commit freely in its workspace; the host makes the landing commits.
  @slice-78 @ID-EGRESS-21 @local-engine-fixture @linux
  Scenario Outline: Egress readiness accepts any Docker release string once the negotiated API is 1.48 or newer
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And the egress fixture advertises Docker "<version>" with negotiated API "<api>"
    When ordinary doctor inspects the egress request in plain and JSON modes
    Then doctor reports ready only after inspecting both pinned images and the installed static executable
    And both doctor outputs report the same independently calculated allowlist candidate with approval missing
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | version      | api  |
      | 28.3.3-ce    | 1.48 |
      | 29.1.0-rc.1  | 1.52 |
      | 28.5.1+dfsg1 | 1.51 |
      | unknown      | 1.48 |

  # A wrong-architecture executable cannot itself run the CLI. Reach the actual
  # observation adapter with ELF fixture bytes and the same readiness contract,
  # not a flag to make the product pretend its own executable has another shape.
  # Smoke: the file's only live scenario until the allowlist run is built, and fast with no engine;
  # the proxy executable rule and its ELF adapter admit the static control and refuse each unsafe
  # delivery. Choose the run through the proxy in its place once that is live
  @smoke
  @slice-27 @ID-EGRESS-07 @linux
  Scenario Outline: Proxy executable observations refuse unsafe delivery
    Given an egress executable contract with a static Linux amd64 control and defect "<defect>"
    When the shared egress readiness contract inspects both inputs through the fake and real observation adapter
    Then each backend admits the outside static control and refuses the defect as "doctor.egress-executable" with exit 3
    And the defect fix names the installed static Linux amd64 release outside the checkout
    And neither inspection executes a helper or changes a file

    Examples:
      | defect                                |
      | a resolved executable in the checkout |
      | a symlink resolving into the checkout |
      | ELF with PT_INTERP                    |
      | ELF with a dynamic dependency         |
      | ELF for another machine               |
      | ELF with the wrong class              |
      | truncated ELF                         |
      | unavailable executable observation    |

  @slice-27 @ID-EGRESS-20 @local-engine-fixture @linux
  Scenario Outline: A checkout-writable controller cannot supply the trusted proxy executable
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And a copy of the built product executable inside that temporary checkout
    When that copied executable runs with "<command>"
    Then the egress prerequisite reports "doctor.egress-executable" with exit 3 and guidance to use the installed release outside the checkout
    And no engine mutation or image acquisition was attempted
    And the copied executable checkout and original protected records are unchanged

    Examples:
      | command                 |
      | doctor --json           |
      | approve --json          |
      | run -- fixture-workload |

  @slice-27 @ID-EGRESS-08 @local-engine-fixture @linux
  Scenario Outline: Unusable cached proxy content cannot substitute for the approved pin
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And only the proxy image observation has defect "<defect>"
    When doctor approve and run inspect that egress request
    Then each reports "doctor.egress-image" with exit 3 and the pinned proxy reference as subject
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | defect                           |
      | another attested manifest digest |
      | missing image config             |
      | invalid image config ID          |
      | linux arm64                      |
      | a declared image volume          |

  # Slice-80 (rule in doctor.feature above ID-DOCTOR-35): with the engine, the
  # worker image and the proxy image all Linux arm64, the proxy image matches the
  # engine, but the controller built for this amd64 runner cannot run in the proxy
  # on that engine. The arm64 Given is approval.feature's ID-APPROVAL-71 Given,
  # placed before the seed. Today this fails at the first Then: each command
  # reports doctor.engine.platform with exit 1.
  @slice-80 @ID-EGRESS-21 @local-engine-fixture @linux
  Scenario: An arm64 engine refuses an amd64 controller as its egress proxy executable
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And the selected Engine API fixture reports Linux arm64 for the engine and every cached image
    And a seeded matching approval at generation "1"
    When doctor approve and run inspect that egress request
    Then the egress prerequisite reports "doctor.egress-executable" with exit 3 and guidance to use the installed release outside the checkout
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

  # Report the grant of this session even after the current request changes.
  @slice-27 @ID-EGRESS-09 @local-engine-fixture @linux
  Scenario Outline: Status discloses the frozen grant and its handshake and log limits
    Given original protected egress and offline sessions with phase "<phase>"
    And the current policy and approval no longer describe either original session
    When status inspects those sessions in plain and JSON modes
    Then the egress entry names only its original profile and allowlist with all four specified limitations in order
    And JSON carries the same facts in that entry's egress object while the offline entry omits it
    And status neither claims TLS interception nor that all refusals were stored
    And status writes no state requests no consent and changes no engine resource

    Examples:
      | phase                          |
      | running with controller absent |
      | stopped with cleanup complete  |

  # q-52's refusal scenarios stay in approval.feature; this holds the presentation
  # change that becomes truthful only when slice-27 implements the runnable grant.
  @slice-27 @ID-EGRESS-11 @local-engine-fixture @linux
  Scenario: Terminal consent describes a runnable grant and matching settings do not ask again
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com registry.example.org"
    When bare approve runs at a terminal and receives "y" after the review
    Then the terminal review describes allowlist-v1 without a temporary run refusal before exactly one y/N prompt
    And the review before its prompt lists exactly the requested host names
    And the sole active approval is the exact candidate at generation "1" in protected host state
    Given the active approval record is snapshotted
    When bare approve runs at a terminal with no answer available
    Then it reports matching approval without prompting and exits with code 0
    And its standard output does not say "Run cannot start this profile yet"
    And the active approval bytes and generation are unchanged

  # Slice-106: network.mode open on the devcontainer CLI path (STANDING.md, "Open network for the
  # existing providers", 2026-12-02: any host, private addresses and the person's own network
  # included, port 443 only for now). No provider check, no allowlist and no new guard here:
  # slice-99 keeps the allowlist for lock-down and slice-72 keeps open mode on the old engine
  # path. The proxy and its judge stay the product's (internal/slices/egressproxy,
  # internal/engine/egress): an open run reuses the old path's network and proxy creation through
  # a port, and only the container's join moves onto the CLI's runArgs (run.feature's slice-106
  # block). Reusing the proxy means its CONNECT judge gets an "any host" mode: it forwards a
  # CONNECT to any host name or address on port 443 and answers every other port with a refusal.
  #
  # The flow of an open run, after the approval matches (changing network.mode changes the
  # fingerprint, so the person is asked again; ID-EGRESS-27):
  # 1. Run creates one network, --internal, labelled itos-container.run=<run ID> as the container
  #    will be, and starts one proxy container on it and on a second, outside network (the
  #    engine's default bridge is not used for the proxy: the second network is created for the
  #    run and labelled the same). The proxy container carries itos-container.run-proxy=<run ID>
  #    instead: the devcontainer CLI is given itos-container.run=<run ID> as its id label and
  #    takes any container with that label for the workload, so the proxy must not have it
  #    (measured on the real CLI, 2026-12-11: it ran its os-release probe in the proxy). Run waits for the proxy to accept a connection, within the
  #    ten-second call limit, then calls `devcontainer up` as slice-98 does.
  # 2. Every ending (exit, failure, SIGINT, SIGTERM) removes, by those two labels: the labelled
  #    containers (the workload's and the proxy), then both networks. A removal that fails is
  #    exit 75, run.cleanup-temporary, as slice-98's, and an observed nonzero workload exit wins.
  # 3. A failure to create either network or to start the proxy is exit 1, run.up-failed, before
  #    `devcontainer up`, with what was created removed.
  # Offline runs create none of this (ID-RUN-55).
  #
  # The engine rows run the real pinned devcontainer CLI and the host's Docker. A throwaway HTTPS
  # server container, with a self-signed certificate the workload is told to trust, is the
  # "allowed host". Measured on Docker 29.9.2 (2026-12-11): a client on a user-defined bridge
  # timed out reaching a default-bridge container by its IP (Docker isolates the two), and
  # reached a port published on the host at its own network's gateway address. So the server is
  # published on port 443 of the default bridge's gateway address, a private address that is
  # not the host's loopback, and the probe names that address: the proxy on the run's outside
  # network reaches it as it would reach any host. The workload's own report is the oracle, as
  # ID-OFFLINE-39's is.

  @slice-106 @ID-EGRESS-22 @local-engine-fixture @linux
  Scenario: An open run creates its own internal network and proxy before the container comes up
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then the engine fixture was asked, in this order, to create an internal network, create an outside network, create and start the proxy container, and then the devcontainer CLI was called with "up"
    And both networks carried the label "itos-container.run=<32 lowercase hex digits>" of the run
    And the proxy container carried the label "itos-container.run-proxy=<32 lowercase hex digits>" of the run and not the label "itos-container.run"
    And the proxy container was attached to the internal network and to the outside network
    And only the proxy container was attached to the outside network
    And it exits with code 0

  @slice-106 @ID-EGRESS-23 @local-engine-fixture @linux
  Scenario Outline: An open run removes its container, proxy and both networks on every ending
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    And <ending>
    When itos-container runs with "run -- git status"
    Then the engine fixture removed what the run created, containers before networks
    And no network and no container carries the run's label
    And <exit>

    Examples:
      | ending                                                  | exit                                                              |
      | the command exits with code 0                           | it exits with code 0                                              |
      | the command exits with code 42                          | it exits with code 42                                             |
      | the devcontainer CLI's up fails                         | it exits with code 1 and its error output says "run.up-failed"    |
      | the engine refuses to create the outside network        | it exits with code 1 and its error output says "run.up-failed"    |
      | the engine refuses to start the proxy container         | it exits with code 1 and its error output says "run.up-failed"    |
      | the run is sent SIGTERM while the command runs          | it exits with code 143                                            |

  # A host signal while the networks are made or the proxy is awaited ends the run as the signal does,
  # exit 130 or 143, and still removes what the run created.
  @slice-106 @ID-EGRESS-35 @local-engine-fixture @linux
  Scenario Outline: An open run sent a signal while its proxy is not yet ready exits with the signal's code and cleans
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    And the run is sent <signal> while the proxy is not yet ready
    When itos-container runs with "run -- git status"
    Then the engine fixture removed what the run created, containers before networks
    And no network and no container carries the run's label
    And it exits with code <code>

    Examples:
      | signal  | code |
      | SIGINT  | 130  |
      | SIGTERM | 143  |

  # A removal that fails cannot leave the network gone, so it has its own row: exit 75 names the
  # label's cleanup, as slice-98's does, and the containers were removed first.
  @slice-106 @ID-EGRESS-31 @local-engine-fixture @linux
  Scenario: An open run whose internal network cannot be removed exits 75
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    And the engine refuses to remove the internal network
    When itos-container runs with "run -- git status"
    Then it exits with code 75 and its error output says "run.cleanup-temporary"

  # The proxy's judge in open mode (any host or address on 443, every other port refused) is read
  # through the real proxy in ID-EGRESS-28 and 29, and by its own package's tests; the allowlist
  # judge keeps the tests it has.

  @slice-106 @ID-EGRESS-26 @local-engine-fixture @linux
  Scenario: Two open runs at once have a network and proxy each
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs two commands "run -- sleep-briefly" at once
    Then each run created its own pair of networks and its own proxy container under its own label
    And no network or container of one run carried the other's label
    And no network and no container carries either run's label

  @slice-106 @ID-EGRESS-27 @local-engine-fixture @linux
  Scenario Outline: Changing the network mode between offline and open asks for approval again
    Given an approval checkout and isolated host state
    And the checkout requests <approved> at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    And the checkout then requests <requested> at policy version "3"
    When itos-container runs with "run -- git status"
    Then it exits with code 77
    And its error output says "run.approval-changed"
    And its error output says "run approval changed at /policy/network/mode"
    And the engine fixture was asked to create no network and no container
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | approved | requested |
      | offline  | open      |
      | open     | offline   |

  @slice-106 @ID-EGRESS-28 @engine @linux
  Scenario: The real CLI starts an open container whose HTTPS to a host on 443 goes through the proxy
    Given an engine approval checkout on the native engine requesting open at policy version "3"
    And an HTTPS server container publishing port 443 on the default bridge's gateway address
    When the product runs the open egress probe through the devcontainer CLI for that server's address and port 443
    Then the probe's HTTPS request through the proxy answers with the server's body
    And the engine inspects the container as joined to one internal network of the run and no other
    And the product returns zero and no container, no network carries the run's label

  # Port 8443 stands for "any other port" beside 80: sshd holds 22 on most hosts and runners, and a
  # published port that cannot be bound fails the step in its setup, naming the port.
  @slice-106 @ID-EGRESS-29 @engine @linux
  Scenario Outline: The real proxy refuses a CONNECT to any other port, and a direct connection has no route
    Given an engine approval checkout on the native engine requesting open at policy version "3"
    And an HTTPS server container publishing ports 443, 80 and 8443 on the default bridge's gateway address
    When the product runs the open egress probe through the devcontainer CLI for <attempt>
    Then the probe reports <result>
    And the product returns zero and no container, no network carries the run's label

    Examples:
      | attempt                                           | result                                              |
      | the server's address and port 80 through the proxy | the proxy's refusal and no connection to the server |
      | the server's address and port 8443 through the proxy | the proxy's refusal and no connection to the server |
      | the server's address and port 443 without the proxy | a failed connection and no connection to the server |
      | a host name no resolver answers, through the proxy | a failed connection                                 |

  @slice-106 @ID-EGRESS-30 @engine @linux
  Scenario: An open run keeps the rest of the hardened layer
    Given an engine approval checkout on the native engine requesting open at policy version "3"
    When the product runs the open isolation probe through the devcontainer CLI
    Then the probe reports a read-only root, a writable "/tmp", "/var/devcontainer" and home, an empty effective capability set and no_new_privs set
    And the engine inspects the workload's container with ReadonlyRootfs, CapDrop ALL, no-new-privileges and a PidsLimit of 4096
    And the product returns zero and no container, no network carries the run's label

  # The devcontainer CLI is given the run's label as its id label and takes any container carrying
  # it for the workload. The proxy container therefore carries its own label, and the two networks
  # keep the run's (measured on the real CLI, 2026-12-11: with the run's label on the proxy it ran its
  # os-release probe there and never created the workload).
  @slice-106 @ID-EGRESS-32 @local-engine-fixture @linux
  Scenario: An open run's proxy container carries its own label and not the one the devcontainer CLI looks for
    Given an approval checkout and isolated host state
    And the checkout requests open at policy version "3"
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And a seeded matching approval at generation "1"
    When itos-container runs with "run -- git status"
    Then both networks carried the label "itos-container.run=<32 lowercase hex digits>" of the run
    And the proxy container carried the label "itos-container.run-proxy=<32 lowercase hex digits>" of the run and not the label "itos-container.run"
    And no network and no container carries the run's label
    And it exits with code 0

  @slice-106 @ID-EGRESS-33 @engine @linux
  Scenario: The container the real CLI starts is the workload, not the proxy
    Given an engine approval checkout on the native engine requesting open at policy version "3"
    When the product runs the open isolation probe through the devcontainer CLI
    Then the one container carrying the run's label is the workload, and the proxy carries only the proxy label
    And the product returns zero and no container, no network carries the run's label

  # Docker gives a bridge, an internal one too, an address on the host: the first of its subnet. A
  # workload that connects there reaches any service the host listens on, which an open run's
  # "port 443 and nothing else" forbids. Measured on Docker 29.9.2 (2026-12-11): a workload on a plain
  # internal network connected to a host service listening on every address, through the network's
  # gateway address; on the same network with the bridge option com.docker.network.bridge.gateway_mode_ipv4
  # set to isolated the network has no host address, the host service saw nothing, and a container
  # on the network still reached another one on it.
  @slice-106 @ID-EGRESS-34 @engine @linux
  Scenario: An open run's workload cannot reach the host through its own network
    Given an engine approval checkout on the native engine requesting open at policy version "3"
    And a service on the host listening on every address
    When the product runs the open egress probe through the devcontainer CLI for the workload's network gateway and that service's port
    Then the probe reports a failed connection to the network's host address and no connection to the service
    And the product returns zero and no container, no network carries the run's label

  # The open judge refuses what is not "CONNECT host:443" over HTTP/1.1 or HTTP/1.0 with a bare 403, and the
  # allowed-but-failed answer is the proxy's 502. Heads are real connections to the real proxy, one
  # run for all rows; the server publishes 443 and must see none of them: the refused ones never
  # dial, and a bracketed IPv6 literal passes the judge and fails its IPv4 dial inside the proxy.
  @T-131 @ID-EGRESS-36 @engine @linux
  Scenario: The real open proxy answers 403 to every malformed head and non-CONNECT method, and 502 to a bracketed address it cannot dial
    Given an engine approval checkout on the native engine requesting open at policy version "3"
    And an HTTPS server container publishing port 443 on the default bridge's gateway address
    When the product runs the open egress probe through the devcontainer CLI with these request heads:
      | name       | head                                | answer |
      | incomplete | CONNECT {server}:443 HTTP/1.1<eof>  | 403    |
      | twoparts   | CONNECT {server}:443                | 403    |
      | version    | CONNECT {server}:443 HTTP/2         | 403    |
      | get        | GET {server}:443 HTTP/1.1           | 403    |
      | noport     | CONNECT {server} HTTP/1.1           | 403    |
      | badport    | CONNECT {server}:44x3 HTTP/1.1      | 403    |
      | nohost     | CONNECT :443 HTTP/1.1               | 403    |
      | badhost    | CONNECT bad!host:443 HTTP/1.1       | 403    |
      | unclosed   | CONNECT [::1:443 HTTP/1.1           | 403    |
      | emptyv6    | CONNECT []:443 HTTP/1.1             | 403    |
      | badv6      | CONNECT [zz]:443 HTTP/1.1           | 403    |
      | v6literal  | CONNECT [::1]:443 HTTP/1.1          | 502    |
    Then the proxy answers each head as its row says and the server saw no connection
    And the product returns zero and no container, no network carries the run's label

  # T-121, ADR-0048: what the devcontainer CLI path gives an allowlist or version-2 approval today.
  # It does not apply the allowlist (docs/CLI.md): the worker gets no network and the product makes
  # no network and no proxy.
  @T-121 @ID-EGRESS-37 @local-engine-fixture @linux
  Scenario Outline: A remembered allowlist grant runs the exact command with no network and no new consent
    Given an approval checkout and isolated host state
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And the checkout requests the allowlist "api.example.com xn--bcher-kva.example"
    And a seeded matching approval at generation "7"
    And the egress request has equivalent spelling "<spelling>"
    When itos-container runs with "run -- fixture-workload '' 'two words' --json"
    Then it exits with code 0
    And the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "fixture-workload '' 'two words' --json" after "--", each with the project's file as --config and the generated file as --override-config
    And the protected run snapshot is exactly the independently calculated approval at generation "7"
    And the generated configuration the devcontainer CLI was given had runArgs with "--network=none" and no other "--network" argument
    And its remoteEnv held no "HTTPS_PROXY" or "https_proxy" the project did not write
    And the whole Engine API journal holds no request to create, start or connect anything
    And the active approval bytes and generation are unchanged
    And it never prompts or records approval

    Examples:
      | spelling                                               |
      | unchanged from the approval written before run support |
      | reversed list order and comments                       |
      | API.Example.COM. and BÜCHER.example                    |

  @T-121 @ID-EGRESS-38 @local-engine-fixture @linux
  Scenario: A version two offline run needs no egress prerequisite on the devcontainer CLI path
    Given an approval checkout and isolated host state
    And a local Engine API fixture that creates and removes networks and containers by label, and lists containers by label
    And the checkout requests offline at policy version "2"
    And a seeded matching approval at generation "1"
    And the egress-only prerequisites are unavailable while offline readiness is supported
    When itos-container runs with "run -- fixture-workload"
    Then it exits with code 0
    And the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "fixture-workload" after "--", each with the project's file as --config and the generated file as --override-config
    And the generated configuration the devcontainer CLI was given had runArgs with "--network=none" and no other "--network" argument
    And its remoteEnv held no "HTTPS_PROXY" or "https_proxy" the project did not write
    And the whole Engine API journal holds no request to create, start or connect anything
    And no proxy image or executable inspection was attempted
    And the active approval bytes and generation are unchanged

  # Stop releases a recorded allowlist session through the engine and the
  # protected records alone: no controller and no launch is involved.
  @T-121 @ID-EGRESS-39 @local-engine-fixture @linux
  Scenario: Stop releases an allowlist session's proxy and networks
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the absent controller had recorded every egress resource as its own
    When stop is invoked twice for the egress session and status follows
    Then both stops succeed and the second changes no engine resource
    And the proxy was killed, its stopped log read and only then removed before both networks and the anchor
    And status reports the egress session stopped with cleanup complete and the offline session untouched

  @T-121 @ID-EGRESS-40 @local-engine-fixture @linux
  Scenario: A failed proxy removal stays retryable
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the absent controller had recorded every egress resource as its own
    And the engine refuses to remove the proxy once
    When stop is invoked twice for the egress session and status follows
    Then the first stop fails, the second completes the release and status says so
    And the proxy was killed, its stopped log read and only then removed before both networks and the anchor

  @T-121 @ID-EGRESS-41 @local-engine-fixture @linux
  Scenario: Stop removes no egress resource it cannot prove it owns
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the absent controller had recorded every egress resource as its own
    And the proxy was replaced by another owner's container
    When stop is invoked twice for the egress session and status follows
    Then both stops fail, status leaves the cleanup unknown and no egress resource is removed

  @T-121 @ID-EGRESS-42 @local-engine-fixture @linux
  Scenario Outline: Stop finds by name a resource its controller never recorded
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the controller died with the <last> created but only intended, before any worker
    When stop is invoked twice for the egress session and status follows
    Then both stops succeed and the second changes no engine resource
    And the never-started resources are adopted and removed: "<removed>"
    And status reports the egress session stopped with cleanup complete and the offline session untouched

    Examples:
      | last           | removed                         |
      | egress network | egress, internal, anchor        |
      | proxy          | proxy, egress, internal, anchor |

  @T-121 @ID-EGRESS-43 @local-engine-fixture @linux
  Scenario Outline: An altered egress record is refused before its names are used
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the egress session's protected record was altered so that "<alteration>"
    When status is inspected and stop is invoked for the egress session
    Then status and stop refuse the altered session as invalid and change nothing

    Examples:
      | alteration                                             |
      | the proxy is named for another session                 |
      | an intended proxy already has an ID                    |
      | an owned network has no ID                             |
      | the proxy has an unknown stage                         |
      | the internal network is absent before the rest         |
      | a later resource outruns an intended one               |
      | a worker exists before its proxy                       |
      | the anchor source is not a descriptor                  |
      | the record is not named as this product names sessions |
      | the home reference is half written                     |

  @T-121 @ID-EGRESS-44 @local-engine-fixture @linux
  Scenario: A proxy image the engine cannot inspect is an unusable egress image
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And the proxy image inspection fails in the engine
    When doctor approve and run inspect that egress request
    Then each reports "doctor.egress-image" with exit 3 and the pinned proxy reference as subject
    And no engine mutation or image acquisition was attempted

  @T-121 @ID-EGRESS-45 @local-engine-fixture @linux
  Scenario: Recovery refuses an engine whose API it can no longer use
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the engine behind those sessions now speaks only an unusable API
    When status is inspected and stop is invoked for the egress session
    Then status and stop refuse that engine and change nothing

  @T-121 @ID-EGRESS-46 @local-engine-fixture @linux
  Scenario: A record with a credential staging it could not have made is refused
    Given original protected egress and offline sessions with phase "running with controller absent"
    And the current policy and approval no longer describe either original session
    And the egress session's protected record was altered so that "a staged credential names no file identity"
    When status is inspected and stop is invoked for the egress session
    Then status and stop refuse the altered session as invalid and change nothing
