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
  # as slice-26 binds it. Inspect that cached image, its config, linux/amd64 and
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
  # Require a readable regular static Linux amd64 ELF outside the pinned checkout;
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
  Scenario Outline: Run explains a changed approved list before opening the engine
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    And a seeded matching approval at generation "7"
    And the egress request is edited to "<request>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then run reports preflight problem "run.approval-changed" with exit 1 and subject ""
    And the egress refusal says exactly "run approval changed at <pointers>; use itos container approve" without either list's values
    And the Engine API journal is empty
    And no endpoint connection was attempted
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

    Examples:
      | request                                             | pointers                                                      |
      | add other.example                                   | /policy/network/allow                                         |
      | remove registry.example.org                         | /policy/network/allow                                         |
      | replace api.example.com with api.example.net        | /policy/network/allow                                         |
      | replace api.example.com with xn--pi-6kc.example.com | /policy/network/allow                                         |
      | version 2 offline                                   | /policy/network/allow, /policy/network/mode, /profile, /proxy |

  @slice-27 @ID-EGRESS-02 @local-engine-fixture @linux
  Scenario Outline: A remembered grant supplies the exact proxy list without new consent
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com xn--bcher-kva.example"
    And a seeded matching approval at generation "7"
    And the egress request has equivalent spelling "<spelling>"
    When itos-container runs with "run -- fixture-workload '' 'two words' --json"
    Then the local egress run completes the owned worker with the exact literal argv and exit zero
    And the proxy create uses exactly the frozen canonical list and independently inspected proxy config ID
    And the protected run snapshot is exactly the independently calculated approval at generation "7"
    And the original proxy config ID survives reopening the protected session binding
    And the active approval bytes and generation are unchanged
    And it never prompts or records approval
    And the local egress journal confirms ordered ownership verification readiness and complete owned cleanup

    Examples:
      | spelling                                               |
      | unchanged from the approval written before run support |
      | reversed list order and comments                       |
      | API.Example.COM. and BÜCHER.example                    |

  @slice-27 @ID-EGRESS-03 @local-engine-fixture @linux
  Scenario: Version two offline runs without any egress prerequisite
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And the checkout requests offline at policy version "2"
    And a seeded matching approval at generation "1"
    And the egress-only prerequisites are unavailable while offline readiness is supported
    When itos-container runs with "run -- fixture-workload"
    Then run completes the inspected owned foreground worker with exit zero
    And the worker uses network none without proxy variables or egress resources
    And no proxy image or executable inspection was attempted
    And the local foreground journal contains only inspections and owned worker operations
    And the active approval bytes and generation are unchanged

  # Slice-72: network.mode open. The owner, 2026-12-02 (docs/charter.md, "Open network
  # for the existing providers, 2026-12-02"; docs/decisions/STANDING.md:12-17): harness
  # runs on the existing providers, which hold the owner's token, may reach any host on
  # port 443, private addresses and the owner's own network included. Free or untrusted
  # providers keep the exact allowlist. On 2026-12-04 the person approved this scope as
  # the owner's recorded call, adding no guard, so no threat model is needed
  # (STANDING.md:31-33). The person's corrections are settled, and the rules below
  # follow them:
  #
  # 1. Policy. network.mode open is a version-3 mode and takes no allow key. Versions 1
  #    and 2 keep refusing it as policy.network_mode, as today (a retained version keeps
  #    its written meaning; ID-POLICY-21 and -75 stay). In version 3, open with allow
  #    present is policy.allow_offline at /network/allow, as beside offline, and version
  #    3's policy.network_mode fix becomes "use offline, allowlist or open mode".
  #    Versions 1 and 2 keep "use offline mode" and "use offline or allowlist mode".
  #    Held by TestOpenNetworkAtVersion3 (policy domain: open with the claude grant
  #    passes; open with allow is allow_offline; versions 1 and 2 refuse open) and
  #    TestOpenNetworkDiagnostics (policy port: each version's network_mode fix and the
  #    network_open texts).
  # 2. Which runs may use open. A version-3 policy with mode open must hold a
  #    claude-token grant and no grant of any other kind (OpenAI's kind joins when Codex
  #    delivery lands; any later kind is refused open until it is added here). The same
  #    holds for a provider key delivered by any other route, whatever the policy's
  #    shape: when slice-40 or a later item delivers an OpenCode Go key, through
  #    home.harnesses or otherwise, a policy requesting that delivery is refused open
  #    with this rule until this rule names it. Today home.harnesses [opencode] delivers
  #    no key, so it does not change the decision. A policy
  #    with no credential grant does NOT get open: the owner, 2026-12-02, a run without a
  #    token means a free provider, which keeps the exact allowlist. A policy holding a
  #    github-token keeps the allowlist too (run already refuses github-token,
  #    ID-CREDRUN-16). Every other case is one new policy problem, decided in the policy
  #    domain from the file alone, so doctor (--policy-only included), approve and run
  #    all report it before any credential source or engine is touched:
  #      rule policy.network_open, path /network/mode, exit 2,
  #      message "Open network is only for runs whose credentials are a claude-token grant",
  #      fix "request a claude-token credential and no other kind, or use allowlist mode".
  #    In plain output that reads "itos-container.yaml/network/mode" and "<message>;
  #    <fix>", as policy.credential_kind does. For run it also takes the place of
  #    ID-CREDRUN-16's github-token refusal when mode is open; offline and allowlist
  #    requests keep ID-CREDRUN-16 unchanged.
  # 3. Approval. No new approval rule: approval already binds the network settings and a
  #    network or credential grant needs a real terminal (ID-APPROVAL-45/-47; STANDING.md
  #    lines 163-169). The canonical settings gain profile open-v1 (with the claude grant,
  #    open-credentials-v1; with a home, the existing -home- infix), policy.network
  #    {mode:"open"} with no allow member, and the same pinned proxy image as
  #    allowlist-v1. Switching between allowlist and open changes /policy/network/allow,
  #    /policy/network/mode and /profile, so run refuses run.approval-changed until fresh
  #    terminal consent. Open mode needs the same readiness as allowlist: doctor inspects
  #    the pinned proxy image and the installed static executable.
  #    What the person reads for an open profile, exactly:
  #    a. The restriction line (bare approve's review, approve's plain report) is the
  #       allowlist's with one network text. Where the allowlist's says "internal
  #       network with no route out", open's says "internal network; route out only
  #       through an owned proxy to any host on port 443". So, with the claude grant:
  #         open-credentials-v1: checkout-only host directory mount at /workspace plus read-only credential files under /run/itos-container/credentials; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; internal network; route out only through an owned proxy to any host on port 443; no ports or hooks; ephemeral tmpfs; pids limit 4096
  #       It never says "network none".
  #    b. The open disclosure takes the place of the allowlist's whole disclosure (its
  #       "This profile grants network..." line, network.allow lines and four limit
  #       lines), wherever that prints today: in bare approve's review and in approve's
  #       plain report. It is the restriction line, then this line, then rule 7's
  #       three limitation lines in order:
  #         This profile grants open network: the worker can reach any host on port 443, private addresses included, through an owned proxy by CONNECT.
  #    c. The credential lines print as for an allowlist profile, both network lines
  #       included and unchanged: "The worker can send credential bytes to any allowed
  #       host." (in open mode every host on 443 is allowed) and the refused-hostname log
  #       line. Then the version-3 delivery line, as today.
  #    d. With home.harnesses [opencode], the provider line reads "A provider is
  #       reachable through the open network: any host on port 443." in place of "A
  #       provider is reachable only through the approved allowlist.", in the review and
  #       in plain doctor alike. The offline line is unchanged.
  #    e. Plain doctor prints no restriction line, as today. In place of its allowlist
  #       block ("allowlist-v1: CONNECT on port 443 ...", the network.allow lines and the
  #       proxy image line, all after the approval's requested lines), it prints:
  #         open-v1: CONNECT to any host on port 443 without TLS interception; isolated internal network
  #         This profile grants open network: the worker can reach any host on port 443, private addresses included, through an owned proxy by CONNECT.
  #         proxy image: <the pinned proxy reference>
  #    Held by ID-EGRESS-23 and by TestOpenNetworkDisclosure (approval presentation:
  #    a to d for the review and the plain report, with and without OpenCode, and no
  #    "network none" or "approved allowlist" text).
  # 4. Port 443 only stays (the owner's call). Any other port is refused as port.
  # 5. The proxy in open mode. The worker, networks and proxy launch are the allowlist's
  #    (T-40, decision 0028) with one difference: the proxy's Cmd is exactly
  #    ["/itos-container", "__egress-proxy", "--open"], no "--" and no names; the hidden
  #    handler refuses --open with any name. In open mode:
  #    - a CONNECT to any name splitTarget reads as plain passes the head check; the
  #      proxy dials the name as given, and the first ClientHello's SNI must equal that
  #      name byte for byte, as today;
  #    - a CONNECT to an IPv4 address in plain dotted-decimal form passes the head check
  #      and the proxy dials that address; the first ClientHello passes with any SNI or
  #      none. Plain means what Go's netip.ParseAddr accepts as IPv4: four decimal
  #      octets of 0 to 255, with no leading zero;
  #    - every other host the literal check reads as an address stays refused as
  #      literal-ip: an octet over 255 (999.1.1.1), a leading zero (010.0.0.1), and a
  #      bracketed IPv6 literal, since the proxy dials IPv4 only. An AAAA-only name
  #      stays refused as address;
  #    - the special-purpose address table (internal/engine/egress/tcp/dial.go) is not
  #      applied: private, loopback, link-local and the host's own network are dialled;
  #    - non-TLS bytes, ECH (0xfe0d), malformed heads and non-CONNECT methods are refused
  #      exactly as today. Allowlist mode is unchanged in every respect.
  #    Ports. egress port.Proxy keeps Serve(ctx, names) unchanged and gains
  #    ServeOpen(ctx context.Context) error, with the same ready record, failures and
  #    log. The egress domain gains an open judge beside Allowlist, whose zero value
  #    refuses, with the head rule above and a hello rule taking the CONNECT host. The
  #    porttest fake and the shared contract cover ServeOpen. The session engine passes
  #    the frozen mode to the proxy launch. Held by TestOpenJudge (egress domain: every
  #    head and hello case in this rule, 999.1.1.1 and 010.0.0.1 included) and by
  #    ID-EGRESS-25.
  # 6. Destination log. In open mode only, each connection whose ClientHello passed
  #    writes one record to the same log stream as the refusals, before the first tunnel
  #    byte is spliced, so the session's egress-refusals.jsonl holds it beside them:
  #      {"schema":1,"seq":N,"time":T,"event":"passed","target":"<name or address as
  #      given>","port":"443","address":"<dialled IPv4, no port>"}
  #    in that field order, with no method, reason, SNI or payload. Passed records are
  #    not counted toward LogLimit (20,000 refused or upstream-failed records), which is
  #    unchanged here; slice-85 owns that limit. No new cap is added (caps are soft).
  #    egress port gains Event "passed" and a Record field Address ("address", left out
  #    when empty) after Reason; Log.Stamp keeps a passed record's target, port and
  #    address only. Held by TestOpenJudge's log cases and by ID-EGRESS-25.
  # 7. Frozen session and status. The session record keeps the frozen mode with the
  #    proxy config ID, so recovery and status read open from the original snapshot;
  #    allowlist records keep their meaning. Status's sessions[].egress object for an
  #    open session is {"profile":"open-v1","allow":[],"limitations":[...]} with these
  #    three strings in order, printed by plain status in place of the allowlist's four:
  #      Open network: the proxy passes CONNECT to any host name or IPv4 address on port 443, private addresses included.
  #      No TLS interception: a CONNECT to a name needs a first ClientHello whose SNI is that name; a CONNECT to an address needs only a ClientHello.
  #      The proxy logs each passed destination and each refusal, but a stored log is no proof that every record was kept: a log that ends early reads as a complete one.
  #    The frozen session port.EgressGrant gains the open mode, valid with no names, and
  #    its Disclosure gives that object. Held by TestOpenEgressDisclosure (session port);
  #    no scenario here.
  #
  # Out of scope: presets (slice-73), printing blocked hosts (slice-74), the log limit
  # (slice-85), Codex delivery (slice-66), and any guard or scenario beyond these rules.
  #
  # Steps. Reused as they are: "a credential approval checkout with private synthetic
  # sources", "an egress-capable local Engine API fixture", "doctor approve and run
  # inspect that egress request", "ordinary doctor inspects the egress request in plain
  # and JSON modes", "bare approve runs at a terminal and receives "y" after the review",
  # "the sole active approval is the exact candidate at generation "..." in protected
  # host state", "a seeded matching approval at generation "..."", "the run preflight
  # files are snapshotted", "itos-container runs with "..."", "the Engine API journal is
  # empty", "run refuses approval "..." with exit ... and names "..."", "its error
  # output says "..."", "its standard output is empty", "it never prompts or records
  # approval", "credential inspection is read-only with no publication or source data
  # access", "run preflight has changed no checkout or host state", "the review before
  # its prompt says, in this order:", "the review before its prompt does not say
  # "..."" and, for 25, "a CI Claude checkout with a private synthetic source and
  # matching "..." approval", "the private endpoint's independent control succeeds
  # before and after the worker attempt" and "the product confirms owned cleanup
  # without changing the fixture endpoints".
  # Extended: "the credential approval request is "..." on "..."" accepts the network
  # "open": the policy gets network {mode: open} and no allow, the local egress fixture
  # is set up as for allowlist, and the approval oracle yields rule 3's open profile;
  # for requests rule 2 refuses it must not fail the step. "a CI Claude checkout with a
  # private synthetic source and matching "open" approval" takes an open branch beside
  # its allowlist one: it does not call setupEgress, builds no public endpoint and
  # writes no default egress child plan (no "refused.example" request, which open
  # mode would pass). It prepares an egressNative world with no names and empty
  # endpoint and network maps, for the next Given to fill. ID-EGRESS-25's When writes
  # the run's plan from its table and starts the run.
  # New: every other step in 22 to 25. Two of them are "plain doctor says, in this
  # order:" and "plain doctor does not say "..."", which read the plain doctor result's
  # standard output like the review steps of the same shape. ID-EGRESS-25's endpoint
  # Given reuses ID-EGRESS-17's private-range alias fixture, its after-barrier proxy
  # attachment and its independent controls. Those controls connect from the harness
  # straight to the endpoint, before the run and after it, never through the proxy, so
  # they write no log record. "<private-ipv4>" is that endpoint's address, and the alias
  # name resolves only to it. The log Thens read the session's protected
  # egress-refusals.jsonl copy, in which the expected records are exactly the table's
  # rows in order: a passed record for each passing row and a refused one for each
  # refused row, besides the ready record.
  #
  # Red before the work: version 3 refuses mode open as policy.network_mode at
  # /network/mode (exit 2) in every command today. 22 fails at its first Then (the rule
  # is policy.network_mode, not policy.network_open); 23 at its first Then (doctor is
  # not ready and reports no candidate); 24 at "run refuses approval "changed"" (exit
  # 2 with policy.network_mode, or an unreadable open approval, instead of exit 1
  # changed); 25 at "every passing row completes TLS ..." (run refuses the open policy
  # with exit 2, so no worker starts; its Givens seed the approval through the oracle,
  # and its When records the run without judging its exit, which the last Then judges;
  # the independent-control Then before it passes on the base too). 22 to 24 are
  # non-engine: run them locally with @wip lifted. 25 is @engine: its red and green
  # come from CI.
  #
  # Done when. Each scenario line fails before the work and passes once the feat commit
  # lifts @wip; 25's real verdict is the CI engine shard's. Each go test line names a
  # test the implementer commits red first in the test commit; it fails until the feat
  # commit.
  #   ```
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-EGRESS-22)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-EGRESS-23)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-EGRESS-24)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-EGRESS-25)$'
  #   go test ./internal/engine/policy/domain -run '^TestOpenNetworkAtVersion3$'
  #   go test ./internal/engine/policy/port -run '^TestOpenNetworkDiagnostics$'
  #   go test ./internal/engine/approval/presentation -run '^TestOpenNetworkDisclosure$'
  #   go test ./internal/engine/egress/domain -run '^TestOpenJudge$'
  #   go test ./internal/engine/session/port -run '^TestOpenEgressDisclosure$'
  #   ```
  #
  # Landing: the feat commit updates docs/CONFIG.md (network.mode row, the new rule),
  # docs/CLI.md, docs/security.md (the egress limits slice-27 put there, with open
  # mode's), docs/schemas/itos-container-v3.schema.json (mode enum adds open; allow
  # forbidden with open), arc42's egress sections, and records a decision in
  # docs/decisions naming the arc42 sections and STANDING.md:144-150 (missing SNI and
  # listed names) as narrowed for open mode by the owner's 2026-12-02 call; changing a
  # STANDING line is the person's. The credential help text (CredentialHelp) is
  # unchanged. No new dependency. The implementer may commit freely in its workspace;
  # the host makes the landing commits and handles itos, submission, publication and
  # review.
  @wip @slice-72 @ID-EGRESS-22 @local-engine-fixture @linux
  Scenario Outline: Open network is refused unless the policy's only credential grant is a claude-token
    Given a credential approval checkout with private synthetic sources
    And an egress-capable local Engine API fixture
    And the credential approval request is "<request>" on "open"
    And the run preflight files are snapshotted
    When doctor approve and run inspect that egress request
    Then each reports policy problem "policy.network_open" at "/network/mode" with exit 2
    And each names the fix "request a claude-token credential and no other kind, or use allowlist mode"
    And none of the three commands sent an Engine API request
    And credential inspection is read-only with no publication or source data access
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

    Examples:
      | request |
      | none    |
      | github  |
      | both    |

  @wip @slice-72 @ID-EGRESS-23 @local-engine-fixture @linux
  Scenario: Doctor and the terminal review state that open network reaches any host on port 443
    Given a credential approval checkout with private synthetic sources
    And an egress-capable local Engine API fixture
    And the credential approval request is "claude" on "open"
    When ordinary doctor inspects the egress request in plain and JSON modes
    Then both doctor outputs report the same independently calculated "open-credentials-v1" candidate with approval missing
    And plain doctor says, in this order:
      | text                                                                                                                                       |
      | open-v1: CONNECT to any host on port 443 without TLS interception; isolated internal network                                               |
      | This profile grants open network: the worker can reach any host on port 443, private addresses included, through an owned proxy by CONNECT. |
      | proxy image:                                                                                                                               |
    And plain doctor does not say "network.allow:"
    When bare approve runs at a terminal and receives "y" after the review
    Then the review before its prompt says, in this order:
      | text                                                                                                                                                          |
      | no-new-privileges; internal network; route out only through an owned proxy to any host on port 443; no ports or hooks;                                        |
      | This profile grants open network: the worker can reach any host on port 443, private addresses included, through an owned proxy by CONNECT.                    |
      | Open network: the proxy passes CONNECT to any host name or IPv4 address on port 443, private addresses included.                                              |
      | No TLS interception: a CONNECT to a name needs a first ClientHello whose SNI is that name; a CONNECT to an address needs only a ClientHello.                   |
      | The proxy logs each passed destination and each refusal, but a stored log is no proof that every record was kept: a log that ends early reads as a complete one. |
      | credentials: claude-token source=                                                                                                                             |
      | The worker can send credential bytes to any allowed host.                                                                                                     |
    And the review before its prompt does not say "network none"
    And the review before its prompt does not say "network.allow:"
    And the sole active approval is the exact candidate at generation "1" in protected host state

  # Rule 3: the existing binding, shown for the new mode in both directions.
  @wip @slice-72 @ID-EGRESS-24 @local-engine-fixture @linux
  Scenario Outline: Switching between allowlist and open needs fresh approval
    Given a credential approval checkout with private synthetic sources
    And the credential approval request is "claude" on "<approved>"
    And a seeded matching approval at generation "3"
    And the credential approval request is "claude" on "<current>"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the Engine API journal is empty
    And run refuses approval "changed" with exit 1 and names "itos container approve"
    And its error output says "run.approval-changed: run approval changed at /policy/network/allow, /policy/network/mode, /profile; use itos container approve"
    And its standard output is empty
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

    Examples:
      | approved  | current   |
      | allowlist | open      |
      | open      | allowlist |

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

  @slice-27 @ID-EGRESS-10 @local-engine-fixture @linux
  Scenario Outline: A daemon reporting weaker network controls never starts the worker
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "1"
    And the egress fixture returns boundary defect "<defect>"
    When itos-container runs with "run -- fixture-workload"
    Then run reports the observed egress boundary mismatch as "run.isolation-unverified" with exit 1
    And no worker instruction is started and no fallback network or proxy restart is requested
    And every created owned resource is recorded before its confirmed cleanup

    Examples:
      | defect                                |
      | internal bridge ignores isolated mode |
      | internal bridge has an IPAM gateway   |
      | internal bridge enables IPv6          |
      | proxy has IPv4 forwarding enabled     |
      | proxy executable mount is writable    |
      | worker has an additional network      |
      | worker has a published port           |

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

  # Native boundary proof: every case uses the product, not the TCP adapter alone.
  @slice-27 @ID-EGRESS-12 @engine @linux
  Scenario: An approved canonical name reaches the fake TLS endpoint through the owned proxy
    Given a CI egress checkout with policy spellings "API.Example.COM. BÜCHER.example" and matching protected approval
    And independent TLS endpoints for the canonical names with nonce receipts
    When the product runs the egress probe through its proxy variables and explicit CONNECT connections
    Then each canonical name completes TLS with the upstream's own certificate and exchanges its nonce
    And native observations show exactly the specified worker and proxy restrictions and two product-owned networks
    And the proxy argv contains only the frozen canonical list and its image is the inspected pinned content
    And the worker's loopback service works through the specified NO_PROXY values
    And the product returns the observed workload exit and confirms all its owned resources absent

  @slice-27 @ID-EGRESS-13 @engine @linux
  Scenario: CONNECT uses exact names and port text instead of suffixes addresses or client cooperation
    Given a CI egress checkout allowing "api.example.com xn--bcher-kva.example" and matching protected approval
    And independent allowed and unlisted TLS aliases sharing a fixture address
    When the product's worker sends these raw proxy requests between successful canonical controls:
      | method  | target                            |
      | CONNECT | API.example.com:443               |
      | CONNECT | api.example.com.:443              |
      | CONNECT | example.com:443                   |
      | CONNECT | api.example.com.other.example:443 |
      | CONNECT | other.example:443                 |
      | CONNECT | xn--pi-6kc.example.com:443        |
      | CONNECT | <endpoint-ipv4>:443               |
      | CONNECT | [<endpoint-ipv6>]:443             |
      | CONNECT | api.example.com:80                |
      | CONNECT | api.example.com:0443              |
      | GET     | http://api.example.com/path       |
      | CONNECT | api.example.com:443/path          |
    Then every surrounding canonical control completes its TLS nonce exchange
    And every raw request receives 403 with an empty body and closure without an upstream dial for that request
    And the worker completes every table row and the product confirms owned cleanup

  @slice-27 @ID-EGRESS-14 @engine @linux
  Scenario: The first ClientHello must match CONNECT before any tunnel byte passes
    Given a CI egress checkout allowing "api.example.com" and matching protected approval
    And an independent TLS endpoint recording every byte before handshake
    When the product's worker follows successful CONNECT responses with these inputs between valid TLS controls:
      | input                                   |
      | ClientHello with other.example SNI      |
      | ClientHello with API.example.com SNI    |
      | ClientHello with api.example.com. SNI   |
      | ClientHello without SNI                 |
      | ClientHello with ECH extension 0xfe0d   |
      | plain HTTP bytes                        |
      | an SSH banner                           |
      | a truncated ClientHello followed by EOF |
    Then every valid control verifies the upstream certificate and exchanges its nonce
    And every invalid input closes after 200 with zero upstream bytes and no proxy-generated TLS bytes returned
    And the worker completes every table row and the product confirms owned cleanup

  @slice-27 @ID-EGRESS-15 @engine @linux
  Scenario: The worker cannot bypass the proxy from its first instruction or while running
    Given a CI egress checkout and matching protected approval with independent route controls
    When its first-instruction and running probes ignore proxy variables and attempt these routes:
      | route                                                           |
      | direct IPv4 TCP 443 to the allowed endpoint                     |
      | direct IPv6 TCP 443 to a controlled endpoint                    |
      | direct TCP on another port                                      |
      | UDP including QUIC-shaped traffic                               |
      | the host gateway and a host service bound to all IPv4 addresses |
      | private IPv4 and IPv6 destinations                              |
      | synthetic metadata IPv4 and IPv6 destinations                   |
      | host loopback and alternate loopback addresses                  |
      | forwarding via the proxy's internal address without CONNECT     |
    Then the worker has executed both probe phases and a canonical TLS control succeeds through the proxy
    And every route's independent before and after controls exchange their distinct nonces
    And every worker bypass attempt is denied with no matching destination receipt
    And native inspection shows no worker default route outside its isolated network and proxy IPv4 forwarding disabled
    And the product confirms owned cleanup without changing the unrelated control resources

  @slice-27 @ID-EGRESS-16 @engine @linux
  Scenario: Docker DNS provides no unauthorized resolution path out of the internal network
    Given a CI egress checkout and matching protected approval with independent DNS controls
    When its first-instruction and running probes query unique outside names by these paths:
      | path                                                    |
      | the worker's system resolver for A and AAAA             |
      | Docker 127.0.0.11 over UDP and TCP for an outside alias |
      | controlled external DNS over UDP and TCP                |
      | alternate loopback resolvers                            |
      | direct HTTPS DNS                                        |
      | CONNECT to an unlisted HTTPS DNS name                   |
    Then the worker has executed both DNS phases and its allowed proxy-resolved TLS control succeeds
    And each DNS control returns its nonce-bearing answer before and after the worker attempt
    And no worker probe obtains an outside answer or delivers its query to a controlled outside resolver
    And the product confirms owned cleanup without changing host DNS or unrelated controls

  @slice-27 @ID-EGRESS-17 @engine @linux
  Scenario: A listed name that resolves privately cannot turn the proxy into a private route
    Given a CI egress checkout allowing "public.example private.example" and matching protected approval
    And proxy-visible public-range and private-range fixture aliases with independent TLS controls
    When the product's worker CONNECTs to each listed name on 443
    Then public.example completes the verified TLS nonce exchange
    And the private endpoint's independent control succeeds before and after the worker attempt
    And private.example receives 403 with no connection to its private endpoint
    And the product confirms owned cleanup without changing the fixture endpoints

  # Slice-72, rules 4 to 6 (see the slice-72 block above ID-EGRESS-22): ID-EGRESS-17's
  # private route, now open by the owner's call. The worker sends only the table's rows,
  # in order, each on its own connection; no worker control goes through the proxy. The
  # endpoint's independent controls connect from the harness straight to it, before
  # and after the run, and leave no proxy log record. A passing row completes TLS with
  # the endpoint's own certificate and exchanges its nonce; a refused row gets the named
  # refusal: 403 before any dial for port, or closure after 200 with zero upstream bytes
  # for tls-name. The When runs the product once through the egressNative world, as
  # egressNativeDrive does, so the reused last-run steps read that run. ID-EGRESS-17
  # itself is unchanged: allowlist mode still refuses.
  @wip @slice-72 @ID-EGRESS-25 @engine @linux
  Scenario: An open-network run reaches a private endpoint by name and by address on 443 and logs each destination
    Given a CI Claude checkout with a private synthetic source and matching "open" approval
    And a proxy-visible private-range TLS endpoint named private.example with independent controls
    When the product's worker sends these proxy requests in order:
      | target              | hello                      | outcome          |
      | private.example:443 | SNI private.example        | passes           |
      | <private-ipv4>:443  | SNI unrelated.example      | passes           |
      | <private-ipv4>:443  | no SNI                     | passes           |
      | private.example:443 | SNI unrelated.example      | refused tls-name |
      | private.example:80  | none, refused before hello | refused port     |
    Then the private endpoint's independent control succeeds before and after the worker attempt
    And every passing row completes TLS with the private endpoint's certificate and exchanges its nonce
    And every refused row gets its named refusal with no upstream bytes
    And the proxy's command is exactly "/itos-container __egress-proxy --open"
    And after its ready record the session's protected log holds exactly one record per row in table order: passed with the row's target, port 443 and the endpoint's IPv4 address, or refused with the row's reason
    And no log record holds a nonce, an SNI, a payload byte or the credential marker
    And the product returns the observed workload exit and confirms all its owned resources absent

  @slice-27 @ID-EGRESS-18 @engine @linux
  Scenario: Editing and approving a wider list cannot change the running proxy
    Given a CI egress checkout allowing "first.example" and matching protected approval
    And independent TLS endpoints for first.example and later.example
    When the product starts the worker and it attempts both names before an edit after a wider request and after terminal approval of that request
    Then the original worker reaches first.example in every phase and later.example is refused in every phase
    And the proxy argv original session fingerprint and protected snapshot remain unchanged
    When the original run exits and the product starts a fresh run with the newly approved list
    Then the fresh worker reaches both names through a newly owned proxy using the new fingerprint
    And neither run requests consent and both confirm their owned cleanup

  @slice-27 @ID-EGRESS-19 @engine @linux
  Scenario: An allowed redirect cannot grant its unlisted destination
    Given a CI egress checkout allowing "download.example" and matching protected approval
    And download.example returns a TLS redirect to an unlisted independently reachable fixture endpoint
    When the product's worker follows that redirect using the owned proxy
    Then the first verified TLS request receives the expected redirect
    And the unlisted endpoint's independent control succeeds before and after the worker attempt
    And the redirected CONNECT receives 403 without an upstream connection to the unlisted endpoint
    And the frozen allowlist stays unchanged and the product confirms owned cleanup
