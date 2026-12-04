@phase-1
Feature: Named credential requests and read-only source inspection
  A policy names host files; it contains no credential value and grants no access.
  A person can inspect the request and its source metadata without reading secrets,
  executing checkout code, contacting an engine or recording approval.

  # Authorities: docs/charter.md, docs/architecture.md (Slices), CONFIG.md,
  # CLI.md and T-47's docs/decisions/0025-credentials-passed-in.md, now landed.
  # Revised after the review of f2b0e58. Slice-25's version 2 and helpers remain
  # prerequisites; this spec does not copy their code.
  # Both T-47 and slice-25 have landed; no dependency change is needed.
  # docs/decisions/0027-credential-source-inspection.md amends T-47's source
  # location rule and increment table, with the corresponding arc42 changes.
  # This revision withdraws the shared-state traversal and supplies its bounded
  # mount-projection replacement and race argument in BOTH decisions and arc42.
  #
  # T-47 supplies version 3: version 2 plus optional credentials, a nonempty list
  # of closed objects containing exactly kind and source. Kinds are case-sensitive
  # claude-token and github-token, each at most once. There is no separate name,
  # target, environment, inline token, command or Codex kind. T-47 question 1 owns
  # the Codex/charter conflict; adding a Codex kind is not this item's decision.
  # Versions 1/2 still refuse credentials as unknown. Omitting credentials means
  # no grants and omits the member from effective policy, including version 3.
  # Display valid entries sorted by kind; diagnostic indices use written order.
  # Network defaults and version 2's allowlist rules carry into version 3 intact.
  #
  # A source is a literal absolute slash-separated path of at most 4095 UTF-8
  # bytes, the longest path Linux names: PATH_MAX counts the terminator. It has
  # at least one component after /. No empty, . or .. components,
  # trailing slash, backslash or ASCII control (U+0000..001F or U+007F). Never
  # trim, clean, expand ~ or variables, or evaluate text. Tilde/dollar characters
  # inside an already absolute path are literal filenames, not interpolation.
  # Slice-86 amends this: a source may also start with ~/, which commands that
  # observe sources replace with the account home (see the slice-86 blocks).
  # Policy parsing never opens or stats a named source. Existing YAML budgets,
  # structural refusals and no-partial-policy behavior apply before projection.
  #
  # New policy rules, exit 2, with file itos-container.yaml and RFC 6901 path:
  # policy.credentials_empty     /credentials, present but empty list
  # policy.credential_kind       /credentials/<i>/kind, unknown string kind
  # policy.credential_duplicate  /credentials/<i>/kind, repeated known kind
  # policy.credential_source     /credentials/<i>/source, invalid lexical path
  # Missing fields use policy.required, wrong types policy.type, and extra keys
  # policy.unknown_key. Do not cascade through a wrongly typed list or entry.
  # Check kind and source independently; unknown kinds never count as duplicates.
  # Collect independent problems without echoing rejected values or parser errors.
  # Schema-specific fixes name the declared version; unsupported-version fixes
  # name versions 1, 2 and 3. Plain paths use the existing Go-string escaping;
  # decoded JSON preserves the literal path. No contents or content hash is output.
  #
  # Decision 0027 resolves a scope omission in T-47's increment table:
  # introduce doctor --credentials-only, scope "credentials", for policy plus
  # source metadata only. --policy-only and --manifest-only keep their existing
  # scopes and never inspect host sources. The three flags are mutually exclusive.
  # This adds no approval or delivery. Slice-30 lifted doctor's and approve's
  # version-3 gate and slice-65 lifted run's (credentials-run.feature);
  # ID-CREDENTIALS-13, which proved the run gate, is retired and its ID stays
  # unused. Invalid version 3 reports its own policy problems first. Never accept version 3 as
  # an offline approval by dropping credentials. Preserve any sibling version-2 gate.
  #
  # The new mode parses policy first, then observes sources using the effective
  # host UID and pinned checkout/state roots, without creating either state or
  # approval. It reads that policy only through a pin of the effective root, the
  # checkout the sources are excluded from, never from another working directory
  # (ID-CREDENTIALS-56 to 58). It needs no manifest, Git helper, image or engine.
  # On Linux amd64,
  # reuse the readiness source observation T-47 requires; no separate validator.
  # Observe each source in written order, collect one first failure per source:
  # 1. O_PATH/O_NOFOLLOW at every component; refuse any symlink, dangling included.
  # 2. Every ancestor is root- or host-owned, with no group/other write bits unless
  #    root-owned and sticky, matching approval/disk.directory's ancestor rule.
  # 3. Compare the source and every source ancestor's device/inode with BOTH
  #    protected roots. A match is location refusal. The checkout is not
  #    compared and never enumerated (slice-68 block below). The shared
  #    10-second monotonic deadline spans ALL source observation. Reaching it
  #    refuses. Time checks between synchronous calls do not preempt blocked
  #    kernel calls. No background scan continues after refusal.
  #    This detects bind aliases of protected descendants and individual files
  #    even when source ancestry contains neither root and link count is one.
  #    It also detects an outside source bound INTO protected state. It does
  #    not reject an unrelated inode just for sharing a pathname prefix or device.
  #    For STATE, never enumerate or stat unrelated records. Decision 0027's
  #    mount projections reserve the state root's filesystem-coordinate subtree
  #    and the roots of all mounts at/below its path, including file mounts,
  #    different devices and covered backing subtrees. A descriptor's coordinate
  #    uses its statx STATX_MNT_ID, that row's decoded root and relative pathname.
  #    q-57 drops st_dev equality with the row's device. Capture descriptor mount
  #    IDs before mountinfo and re-read them afterwards; a change refuses.
  #    Device plus component ancestry determines membership, not path-prefix or
  #    device alone. This catches state descendants bound outside and outside
  #    sources bound into state, even with one link and neither root in ancestry.
  #    Rewalk descriptor paths with no-follow and compare device/inode/mount ID.
  #    Take complete mount tables before and after, recheck pins and mappings,
  #    and refuse unavailable/changed relevant evidence, never retry to obtain
  #    a pass. Unrelated mounts/record writes do not invalidate the observation.
  #    Non-path mount roots (nsfs net/mnt handles and //deleted bind roots)
  #    remain in the table as unprojectable, with no filesystem coordinate.
  #    Refuse unavailable when a held source/boundary descriptor uses one or
  #    its mountpoint is at, below or covering protected state; ignore unrelated
  #    unprojectable rows when judging an independent source.
  #    See the slice-61 block in credentials-approval.feature for the
  #    credential.filesystem warnings from relevant rows in both observations.
  #    Known identity/location matches keep precedence. q-57 still governs
  #    descriptor mount identity; no st_dev equality requirement is restored.
  #    Defer any initial table error to the location check, preserving earlier
  #    source symlink/ancestor refusal precedence.
  #    Either complete observation's source match is location; otherwise require
  #    two complete exclusions and unchanged source/boundary mappings/identities.
  #    Each table is at most 8 MiB, 16384 rows, 65535 bytes per line excluding LF;
  #    EOF and the final LF are required. A mount row's root and mountpoint are
  #    at most 4096 bytes each. A descriptor's pathname is at most 4095, the
  #    longest the kernel returns from /proc/self/fd, so a joined coordinate is
  #    at most 8191. fdinfo is 64 KiB with EOF. Bounds are inclusive, shared by
  #    both grants, and overflow/malformed/missing evidence is unavailable.
  #    The effective root and the selected state location share the 4095-byte
  #    bound and keep their own refusals, doctor.checkout.root (2) and
  #    approval.state.location (2), before any boundary or source is walked
  #    (ID-CREDENTIALS-62).
  #    These are topology limits; state history never consumes the checkout cap.
  #    An absent root reserves its projected coordinate under a pinned safe
  #    ancestor. Safe first creation is accepted after final validation at that
  #    same coordinate. A replaced existing root retains shared boundary refusal.
  #    The checkout remains the only authorized worker host directory mount.
  # 4. Require a regular host-UID-owned file, no group/other permission bit,
  #    one link, and size 1..65536 inclusive, in that order. Owner read permission
  #    is not required for this metadata-only mode; delivery checks are later work.
  #    Recheck held source metadata before success. An extra link in state or
  #    outside both trees is credential.links without any state enumeration.
  # 5. A source device/inode already used by another valid grant is refused.
  # An absent protected state root is not created. An inaccessible existing
  # boundary refuses; an unreadable unrelated STATE descendant is immaterial.
  # Existing state-location/identity failures retain their shared rules and exits.
  # That includes a selected state location that is not valid UTF-8, refused as
  # approval.state.location (2) with a relative one, before any path is opened.
  # Checkout/state overlap in either direction, including bind coordinates and
  # pinned identities, is state.path before any scan. Compare checkout and its
  # descendant mounts with every reserved state subtree; never enumerate an alias.
  # Unavailable boundary mapping evidence prevents inventory. Validate the checkout
  # descriptor before testing stacking rows, preserving mount_id/unavailable rules.
  # Absolute ITOS_ROOT paths are cleaned like the shared checkout pin; source
  # literals keep their stricter lexical rules and are never cleaned.
  # The mode does not establish approval readiness or inspect another project's
  # admission history or record contents. Normal publication/removal does not
  # change the reserved subtrees or an independent source's metadata; no record
  # disappearance can invalidate an inventory because none is made for state.
  # Slice-21's controls still govern later approval and run. With no grants there
  # is no source/exposure scan. Later consumers re-observe before use: this is an
  # observation, not an atomic snapshot or continuous protection against trusted
  # host mount/rename/link changes between or after the checks. Later delivery
  # reads the retained checked descriptor, never a fresh source pathname.
  #
  # Source rules are located at /credentials/<written-index>/source in the policy.
  # credential.missing (3): a source or ordinary ancestor is absent.
  # credential.unavailable (3): unavailable metadata, or state projection.
  # credential.mount_id (3): unavailable STATX_MNT_ID; name it and require kernel support.
  # credential.filesystem is a warning defined in credentials-approval.feature.
  # credential.symlink (1): a symbolic link at any component, even dangling.
  # credential.ancestor (1): unsafe ancestor ownership or write permissions.
  # credential.location (1): an identity exposed in protected state.
  # credential.regular (1): a non-regular source.
  # credential.owner (1): a regular source belongs to a different UID, including root.
  # credential.permissions (1): any group/other read, write or execute permission.
  # credential.links (1): link count is not exactly one.
  # credential.size (1): outside 1..65536 bytes.
  # credential.duplicate (1): a later grant names an already used source inode.
  # Each problem has nonempty message/fix, file, path and exit. Safe source paths
  # may be displayed, but never source contents or wrapped OS errors. Highest exit
  # wins. Only successful policy projection allows source observations.
  #
  # Metadata JSON is one schema:1 object, scope:"credentials", ok, problems and
  # credentials (always an array). Each credential has exactly kind, source and
  # target; targets are /run/itos-container/credentials/<kind>, fixed by T-47.
  # The list is sorted by kind and remains visible on source failure. With no
  # grants it is []. Policy failures use the existing policy refusal envelope,
  # without partial effective data. No approval fingerprint or readiness claim.
  # Plain output names "Credentials only", the same grants and locations, and
  # "Credential contents, manifest, engine and approval were not checked".
  # ITOS_JSON and explicit --no-json follow the existing doctor convention.
  #
  # Architecture/library handoff for the implementer:
  # Extend internal/engine/policy's domain/port for pure schema rules, and
  # internal/engine/readiness's domain/port/disk for shared source observation.
  # Doctor stays internal/slices/doctor/{command,domain,port,inspection}; only cmd
  # binds adapters. Use the already pinned YAML v4 and x/sys/unix, plus Go's
  # standard library. Select github.com/moby/sys/mountinfo v0.7.2 for its bounded-
  # reader-compatible kernel-format parser; preserve its Apache-2.0 notices.
  # Pin it during implementation, not this spec; no new service or custom parser.
  # Validate its numeric/identity output and supply no early-stopping filter.
  # I/O-free port/porttest fakes and a shared contract must cover foreign source
  # and ancestor owners, root-owned sticky ancestors, inaccessible components,
  # unavailable stat data, and stable checked descriptor identity during path
  # replacement. Run that contract against fake and disk adapter; use adapter-local
  # observation seams for privileged metadata, never a production env override.
  # For protected state the shared contract must include root-directory binds,
  # descendant-directory binds, and single-file binds exposed outside the tree,
  # plus outside directories/files bound into descendants of the tree. All use
  # one-link regular files and safe modes/owners. Descendant/file and inverse
  # aliases have outside source ancestry with neither protected root identity;
  # root-directory aliases exercise the inherited root check as well.
  # Also include a distinct-inode same-device control, metadata failure and
  # directory substitution, with a checkout alias, an unreadable checkout
  # descendant and checkout entry/depth limits accepted without enumeration.
  # State contracts instead cover mount projection, complete topology bounds,
  # concurrent publication and removal, unreadable unrelated records and
  # >100000 retained entries. All
  # exact topology bounds must succeed before their one-over-limit refusals.
  # Include escaped mount paths, nested mounts, covered backing subtrees, absent
  # state safely created during inspection, unrelated mount changes and a final
  # source stat observing a newly added state hard link (credential.links).
  # Alias results must be location; incomplete required observations unavailable,
  # with a known match taking precedence. Do not precompute decisions in fixtures.
  # Test directory and file mount crossings, including a device change below a
  # protected root; a scan stopping at a mount point must fail the contract.
  # The simulated alias cases prove the shared observation contract, not native
  # bind-mount or engine behavior. No privileged mount is needed by these tests.
  # Preserve first-failure order and all independent sources in those contracts.
  #
  # Publish docs/schemas/itos-container-v3.schema.json beside unchanged v1/v2,
  # matching this closed data shape and documenting byte limits and host checks
  # that JSON Schema's character-count constraints cannot fully express.
  # Implementation updates docs/CONFIG.md, docs/CLI.md and doctor help. Decision
  # 0027 and its arc42 amendment are part of this spec, not deferred to that PR.
  # ID-POLICY-15 on slice-25 currently refuses version 3: the feat commit must move
  # that unsupported-version example to 4 and explain why. Update the corresponding
  # policy unit/port-contract fixtures and version-list diagnostic assertions,
  # including ID-POLICY-77, without changing versions 1/2's existing meanings.
  # Neighbors: policy.feature (slice-1/25), parsing.feature, manifest.feature,
  # doctor.feature, approval.feature, run.feature and slice-21's control-state.feature.
  # Red/green here is local and non-engine; no Docker, real token, model or account.
  # The implementer commits steps red first with these @wip tags still present,
  # then removes @wip for assertion-failing runs before implementing. Undefined
  # steps are not red evidence. This drafting commit makes no executed-red claim.

  Background:
    Given policy inspection has isolated host state and a recording engine endpoint

  # Policy shape and presentation. No path below names a real credential.
  @slice-29 @ID-CREDENTIALS-01
  Scenario: version 3 displays both named requests as a set without executing helpers
    Given the policy file contains:
      """
      version: 3
      manifest: .devcontainer/devcontainer.json
      network: {mode: allowlist, allow: [API.Example.COM.]}
      credentials:
        - {kind: github-token, source: /synthetic-sources/github}
        - {kind: claude-token, source: /synthetic-sources/claude}
      """
    And inspection helper sentinels are installed
    And the policy inspection files are snapshotted
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    And its policy JSON contains this effective policy:
      """
      {"version":3,"manifest":".devcontainer/devcontainer.json","network":{"mode":"allowlist","allow":["api.example.com"]},"credentials":[{"kind":"claude-token","source":"/synthetic-sources/claude"},{"kind":"github-token","source":"/synthetic-sources/github"}]}
      """
    And the policy inspection files are unchanged
    And no inspection helper sentinel was executed
    And the engine recorder has no connections

  # A version-3 positive control makes the legacy-compatibility rows red today.
  @slice-29 @ID-CREDENTIALS-02
  Scenario Outline: omitting credentials keeps the offline defaults and creates no grant
    Given the policy file contains:
      """
      {version: 3, manifest: a.json}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    And its policy JSON contains this effective policy:
      """
      {"version":3,"manifest":"a.json","network":{"mode":"offline"}}
      """
    Given the policy file contains:
      """
      {version: <version>, manifest: a.json}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    And its policy JSON contains this effective policy:
      """
      {"version":<version>,"manifest":"a.json","network":{"mode":"offline"}}
      """
    And the engine recorder has no connections

    Examples:
      | version |
      | 1       |
      | 2       |

  @slice-29 @ID-CREDENTIALS-03
  Scenario: plain policy inspection shows literal sources without expanding or granting them
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials:
        - {kind: github-token, source: '/synthetic sources/ñ/~/$HOME/$(touch forbidden)'}
        - {kind: claude-token, source: /synthetic-sources/claude}
      """
    When itos-container runs with "doctor --policy-only"
    Then its standard output is exactly:
      """
      Policy only
      version: 3
      manifest: a.json
      network.mode: offline
      credentials.claude-token.source: /synthetic-sources/claude
      credentials.github-token.source: /synthetic sources/ñ/~/$HOME/$(touch forbidden)
      Host readiness and approval were not checked
      """
    And it exits with code 0
    And the engine recorder has no connections

  @slice-29 @ID-CREDENTIALS-04
  Scenario Outline: credential entries are typed closed objects with both fields required
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: <value>
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule   | path   | exit |
      | <rule> | <path> | 2    |
    And it exits with code 2
    And the engine recorder has no connections

    Examples:
      | value                                                            | rule                     | path                  |
      | []                                                               | policy.credentials_empty | /credentials          |
      | null                                                             | policy.type              | /credentials          |
      | {}                                                               | policy.type              | /credentials          |
      | false                                                            | policy.type              | /credentials          |
      | token                                                            | policy.type              | /credentials          |
      | [null]                                                           | policy.type              | /credentials/0        |
      | [claude-token]                                                   | policy.type              | /credentials/0        |
      | [{source: /synthetic-sources/a}]                                 | policy.required          | /credentials/0/kind   |
      | [{kind: claude-token}]                                           | policy.required          | /credentials/0/source |
      | [{kind: null, source: /synthetic-sources/a}]                     | policy.type              | /credentials/0/kind   |
      | [{kind: false, source: /synthetic-sources/a}]                    | policy.type              | /credentials/0/kind   |
      | [{kind: claude-token, source: null}]                             | policy.type              | /credentials/0/source |
      | [{kind: claude-token, source: 42}]                               | policy.type              | /credentials/0/source |
      | [{kind: claude-token, source: /synthetic-sources/a, token: x}]   | policy.unknown_key       | /credentials/0/token  |
      | [{kind: claude-token, source: /synthetic-sources/a, target: /a}] | policy.unknown_key       | /credentials/0/target |
      | [{kind: claude-token, source: /synthetic-sources/a, name: work}] | policy.unknown_key       | /credentials/0/name   |

  @slice-29 @ID-CREDENTIALS-05
  Scenario Outline: only the two decided token kinds are accepted
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: [{kind: '<kind>', source: /synthetic-sources/a}]
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule                   | path                | exit |
      | policy.credential_kind | /credentials/0/kind | 2    |
    And it exits with code 2

    Examples:
      | kind            |
      | codex-auth      |
      | codex-auth-file |
      | CLAUDE-TOKEN    |
      | github          |
      |                 |

  @slice-29 @ID-CREDENTIALS-06
  Scenario Outline: repeated kinds are located at the later written entry
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials:
        - {kind: <kind>, source: /synthetic-sources/first}
        - {kind: <kind>, source: /synthetic-sources/second}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule                        | path                | exit |
      | policy.credential_duplicate | /credentials/1/kind | 2    |
    And it exits with code 2

    Examples:
      | kind         |
      | claude-token |
      | github-token |

  @slice-29 @ID-CREDENTIALS-07
  Scenario Outline: a source must be an unambiguous literal absolute path
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: [{kind: claude-token, source: <source>}]
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule                     | path                  | exit |
      | policy.credential_source | /credentials/0/source | 2    |
    And it exits with code 2

    Examples:
      | source             |
      | ''                 |
      | token              |
      | ./token            |
      | ../token           |
      | '~/token'          |
      | '$HOME/token'      |
      | ' /vault/token'    |
      | /                  |
      | //vault/token      |
      | /vault//token      |
      | /vault/./token     |
      | /vault/../token    |
      | /vault/token/      |
      | 'C:/vault/token'   |
      | "/vault/\\\\token" |
      | "/vault/\\u0000"   |
      | "/vault/\\u0009"   |
      | "/vault/\\u000a"   |
      | "/vault/\\u001f"   |
      | "/vault/\\u007f"   |

  # New Given writes version 3, manifest a.json and one claude-token source:
  # / followed by repeated UTF-8 text and ASCII padding to exactly the given
  # decoded byte length, with no other slash. It creates no source on disk.
  # New Then compares the complete effective policy to that generated literal.
  # Local review of 1ee1e7a (the thread at disk/credentials.go:143): the limit
  # was 4096 bytes, one more than any path the kernel names, so the longest
  # source a policy accepted could never be inspected. It is 4095, and the fix
  # text names it. Before the fix both examples failed at the refusal of 4096
  # bytes, which exited 0.
  @slice-29 @ID-CREDENTIALS-08
  Scenario Outline: source length counts UTF-8 bytes and accepts the exact limit
    Given a credential policy source repeats "<text>" to exactly 4095 bytes
    When itos-container runs with "doctor --policy-only --json" and a 5 second deadline
    Then it exits with code 0
    And its policy JSON preserves the generated credential source exactly
    And it finishes before the deadline
    Given a credential policy source repeats "<text>" to exactly 4096 bytes
    When itos-container runs with "doctor --policy-only --json" and a 5 second deadline
    Then its policy JSON reports exactly these problems:
      | rule                     | path                  | exit |
      | policy.credential_source | /credentials/0/source | 2    |
    And it exits with code 2
    And its standard output says "at most 4095 UTF-8 bytes"
    And it finishes before the deadline
    And the engine recorder has no connections

    Examples:
      | text |
      | a    |
      | ñ    |

  # Slice-86, the written form. The refusal review the owner accepted on
  # 2026-12-02 (docs/charter.md, "Refusal review, accepted 2026-12-02"), a
  # show-in-review row: policy.credential_source refuses ~/, so a committed policy
  # must hold /home/<name>/. It drops a refusal and adds no guard, so it needs no
  # threat model (docs/decisions/STANDING.md:18-25, :31-33).
  # A written source is either the literal absolute path above or exactly the two
  # characters ~/ followed by a relative path whose components obey the same
  # literal rules: at least one component, no empty, . or .. component, no
  # trailing slash, backslash or ASCII control. ~ alone, ~/ alone, ~name/... and
  # any text before the ~ are policy.credential_source (2) as today; a ~ or $
  # anywhere after the leading ~/ is a literal filename character. The written
  # text keeps the 4095 UTF-8 byte limit, counting ~/. Nothing else is expanded.
  # The file-only scopes (--policy-only, --manifest-only) never look up the
  # account home (ID-CREDENTIALS-36 still holds), so --policy-only shows and
  # emits the source exactly as written, ~/ included. Expansion and everything
  # after it belong to the commands that observe sources: see the slice-86 block
  # before ID-CREDENTIALS-62.
  # At implementation, the feat commit removes the '~/token' row from
  # ID-CREDENTIALS-07, which this item reverses, and says why in its body. The
  # stored-grant grammar policydomain.ValidCredentialPath, which the approval codec
  # applies to recorded sources and targets, stays absolute-only: an approval
  # record or session snapshot holding ~/ remains approval.state.invalid. Split the
  # written-source check from it rather than widening it.
  # Steps: both scenarios use only existing definitions ("the policy file
  # contains:", "its policy JSON contains this effective policy:", "its policy
  # JSON reports exactly these problems:"). Before the work 69 fails at its first
  # "it exits with code 0" (policy.credential_source, exit 2); 70 fails at its
  # positive control's "it exits with code 0" for the same reason.
  @wip @slice-86 @ID-CREDENTIALS-69
  Scenario Outline: policy-only inspection accepts a source under ~/ and shows it as written
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: [{kind: claude-token, source: '<source>'}]
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    And its policy JSON contains this effective policy:
      """
      {"version":3,"manifest":"a.json","network":{"mode":"offline"},"credentials":[{"kind":"claude-token","source":"<source>"}]}
      """
    And the engine recorder has no connections

    Examples:
      | source                          |
      | ~/token                         |
      | ~/.config/itos-container/claude |
      | ~/ñ sources/~/$HOME/token       |

  @wip @slice-86 @ID-CREDENTIALS-70
  Scenario Outline: the path after ~/ keeps the literal source rules
    Given the policy file contains:
      """
      {version: 3, manifest: a.json, credentials: [{kind: claude-token, source: '~/token'}]}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials: [{kind: claude-token, source: '<source>'}]
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule                     | path                  | exit |
      | policy.credential_source | /credentials/0/source | 2    |
    And it exits with code 2
    And the engine recorder has no connections

    Examples:
      | source         |
      | ~              |
      | ~/             |
      | ~name/token    |
      | a~/token       |
      | ~//token       |
      | ~/./token      |
      | ~/../token     |
      | ~/.            |
      | ~/..           |
      | ~/vault//token |
      | ~/token/       |
      | ~/vault\\token |

  @slice-29 @ID-CREDENTIALS-09
  Scenario: independent credential problems retain written locations and reveal no rejected values
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials:
        - {kind: github-token, source: /synthetic-sources/github}
        - {kind: claude-token, source: /synthetic-sources/claude}
        - {kind: github-token, source: 'itos-synthetic-invalid-source'}
        - {kind: itos-synthetic-unknown-kind, source: false}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule                        | path                  | exit |
      | policy.credential_duplicate | /credentials/2/kind   | 2    |
      | policy.credential_source    | /credentials/2/source | 2    |
      | policy.credential_kind      | /credentials/3/kind   | 2    |
      | policy.type                 | /credentials/3/source | 2    |
    And it exits with code 2
    And its standard output does not say "itos-synthetic-invalid-source"
    And its error output does not say "itos-synthetic-invalid-source"
    And its standard output does not say "itos-synthetic-unknown-kind"
    And its error output does not say "itos-synthetic-unknown-kind"

  # Structural errors already fail before version dispatch. Start with a valid
  # v3 control so this scenario cannot be green on a binary that rejects all v3.
  @slice-29 @ID-CREDENTIALS-10
  Scenario: credential entries do not bypass YAML duplicate-key checks
    Given the policy file contains:
      """
      {version: 3, manifest: a.json, credentials: [{kind: claude-token, source: /synthetic-sources/a}]}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    Given the policy file contains:
      """
      version: 3
      manifest: a.json
      credentials:
        - kind: claude-token
          source: /synthetic-sources/a
          source: /synthetic-sources/b
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule                 | path                  | exit |
      | policy.duplicate_key | /credentials/0/source | 2    |
    And it exits with code 2

  @slice-29 @ID-CREDENTIALS-11
  Scenario Outline: older policy versions cannot acquire credential semantics
    Given the policy file contains:
      """
      {version: 3, manifest: a.json, credentials: [{kind: github-token, source: /synthetic-sources/a}]}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    Given the policy file contains:
      """
      {version: <version>, manifest: a.json, credentials: [{kind: github-token, source: /synthetic-sources/a}]}
      """
    When itos-container runs with "doctor --policy-only --json"
    Then its policy JSON reports exactly these problems:
      | rule               | path         | exit |
      | policy.unknown_key | /credentials | 2    |
    And it exits with code 2
    And the engine recorder has no connections

    Examples:
      | version |
      | 1       |
      | 2       |

  # These three fixture/endpoint steps already exist on slice-25. The manifest
  # fixture leaves a private checkout and valid pinned-image JSON, no real engine.
  @slice-29 @ID-CREDENTIALS-12
  Scenario: manifest-only validation accepts version 3 without checking a source
    Given a manifest inspection checkout
    And the manifest inspection policy contains:
      """
      version: 3
      manifest: .devcontainer/devcontainer.json
      credentials: [{kind: claude-token, source: /synthetic-missing-source/claude}]
      """
    And manifest inspection is given the recording engine endpoint
    And host execution sentinels are installed
    When itos-container runs with "doctor --manifest-only --json"
    Then its JSON output reports a valid manifest at ".devcontainer/devcontainer.json"
    And it exits with code 0
    And inspection has no host side effects
    And the engine recorder has no connections

  # Missing-source success in 12 cannot detect metadata calls whose errors are
  # discarded. Reuse 29/31's raw observation fixture and per-invocation call log
  # to prove both file-only scopes leave credential observation untouched.
  # The new manifest Given supplies .devcontainer/devcontainer.json with the
  # existing pinned fixture image and valid workspace observations, and updates
  # only the policy's manifest path. It preserves the v3 request, source, topology
  # and selected failure; it neither invokes validation nor supplies its result.
  # The new parameterized When passes the literal doctor argv through the real
  # scope dispatcher in the same cached test-only command assembly as 29/31.
  # All scopes receive the same ports; the runner must not omit the observer or
  # choose a validator/presenter instead of letting the command select its scope.
  # Reset call logs at command entry, never in Then. Counts cover failed calls too.
  # The new scope Then checks schema:1, ok:true, the named scope and problems:[].
  # For policy it compares the complete v3 effective policy, including the literal
  # requested source; for manifest it checks the selected path, valid:true and
  # the fixture's complete effective manifest, without inventing a grants field.
  # No-source-metadata excludes every source path stat/open and source ancestor
  # walk. No-checkout-traversal excludes the exposure inventory, not the policy
  # and selected manifest/workspace reads that file-only inspection requires.
  # No-state-mount-table means no topology read. The credentials-only invocation
  # then proves the unchanged fault and both observers are reachable; merely
  # discarding observation errors in a file-only mode cannot pass the zero counts.
  # Today each row fails at the first exit-0 assertion: version 3 is unsupported.
  # The implementer adds these steps in the red-first test commit, not this spec.
  @slice-29 @ID-CREDENTIALS-36 @linux
  Scenario Outline: file-only scopes never observe requested credential sources or exposure
    Given a credential observation fixture for "<boundary>" with "<layout>"
    And credential observation includes a valid selected manifest
    When the credential observation contract runs "doctor <flag> --json"
    Then it exits with code 0
    And its credential observation JSON reports a valid "<scope>" inspection
    And the credential observation recorded no source metadata checkout traversal or state mount-table calls
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.unavailable | /credentials/0/source | 3    |
    And it exits with code 3
    And the credential observation recorded "source metadata" calls
    And the credential observation recorded "<operation>" calls
    And the engine recorder has no connections

    Examples:
      | flag            | scope    | boundary        | layout                  | operation          |
      | --policy-only   | policy   | protected state | unavailable mount table | state mount-table  |
      | --manifest-only | manifest | protected state | unavailable mount table | state mount-table  |

  # New fixture steps for metadata and command gates below:
  # - "a private credential inspection fixture" creates a standalone scratch
  #   checkout with .git, a valid manifest and separate private HOME/state/source
  #   directories, and reuses the Background's loopback engine recorder. It selects only
  #   these paths for the child; no ambient credential/provider variables survive.
  #   Helpers and hooks are recording sentinels, never real Git/docker programs.
  # - "credential source ... has layout ..." creates only the specified fixture.
  #   A private regular file is host-owned 0600, one link, with a fresh synthetic
  #   marker as in T-47. Other layouts change exactly the named property. Missing
  #   means an absent leaf under an existing safe parent. No FIFO writer is started.
  # - "the credential fixture requests these sources" writes v3 policy, offline
  #   network and the selected manifest, substituting fixture absolute paths into
  #   {kind,source} entries in table order. The table's source name is a test alias,
  #   not a new policy key. No Given invokes doctor or judges product output.
  # - "keeps requested grants" leaves that list; "keeps none grants" removes the
  #   credentials key without changing the version. "manifest is absent" removes
  #   only the fixture manifest, leaving its policy path and checkout intact.
  # - Snapshot/observer setup records no-follow entries, metadata and known bytes
  #   before observation, never opening a FIFO or following a fixture symlink.
  #   Use Linux inotify on ordinary sources/targets to record data-open/access;
  #   O_PATH metadata handles are permitted. An independent file read proves the
  #   observer positive control. Close/drain it before harness verification reads.
  # - Grant assertions compare kind, exact resolved source and fixed target in
  #   sorted order. Failure assertions check scope/ok, complete located problem
  #   sets and retained grants, not merely an exit or a substring.
  # - Side-effect assertions compare checkout/state/source entries, modes, owners
  #   and bytes to setup, plus zero helper execution and zero engine connections.
  #   They do not open missing, inaccessible or special files to take snapshots.
  #   Sources are metadata-only where bytes cannot be read; setup retains the bytes.
  # - Marker absence scans raw marker, SHA-256 and base64 (all three offsets) in
  #   stdout/stderr and every checkout/state file, with a separate positive control
  #   seeded with the marker and every searched encoding outside both trees.
  #   Source files and observer controls are excluded.
  #   This proves controller inspection only, not arbitrary workload/log redaction.
  # All new native metadata scenarios are Linux-only, non-engine; no privileged
  # chown, host mount, real source or production test switch is needed for setup.
  # Native positive fixtures use /var/tmp on a filesystem named by q-64, retaining
  # the real root-owned sticky ancestor. Slice-65 retired
  # ID-CREDENTIALS-13's run gate rows.

  @slice-29 @ID-CREDENTIALS-14
  Scenario Outline: invalid version 3 reports its policy problem before any later inspection
    Given the policy file contains:
      """
      {version: 3, manifest: missing.json, credentials: []}
      """
    When itos-container runs with "<command>"
    Then its doctor JSON reports exactly these policy problems:
      | rule                     | path         | exit |
      | policy.credentials_empty | /credentials | 2    |
    And it exits with code 2
    And the engine recorder has no connections

    Examples:
      | command                          |
      | doctor --policy-only --json      |
      | doctor --manifest-only --json    |
      | doctor --credentials-only --json |
      | doctor --json                    |

  @slice-29 @ID-CREDENTIALS-15
  Scenario: doctor help distinguishes credential metadata from file-only and approval scopes
    When itos-container runs with "doctor --help"
    Then its standard output says "--credentials-only"
    And its standard output says "metadata"
    And its standard output says "without reading credential contents"
    And its standard output says "does not approve"
    And it exits with code 0
    And the engine recorder has no connections

  # Source metadata inspection. The observer is armed after fixture setup and
  # before either CLI invocation; its positive control is outside product trees.
  # The selected manifest is absent: successful source inspection must not
  # depend on manifest validation, even when both grants are requested.
  # Smoke: metadata inspection reports both requests without reading or retaining synthetic token
  # contents or contacting an engine
  @smoke
  @slice-29 @ID-CREDENTIALS-16 @linux
  Scenario: metadata inspection shows both grants without reading or retaining either token
    Given a private credential inspection fixture
    And credential source "github" has layout "private regular file"
    And credential source "claude" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | github-token | github |
      | claude-token | claude |
    And the credential fixture manifest is absent
    And credential inspection effects are snapshotted
    And credential source data access is observed with an independent read control
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | claude | /run/itos-container/credentials/claude-token |
      | github-token | github | /run/itos-container/credentials/github-token |
    And the source observer saw its control read and no credential data open or read
    And no credential marker or content hash appears in inspection output checkout or state
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  # New size/mode Given writes synthetic bytes of exactly this length, then
  # chmods only this fixture leaf. A one-byte boundary file cannot contain the
  # full marker; the marker absence probe belongs to 16, which uses full markers.
  @slice-29 @ID-CREDENTIALS-17 @linux
  Scenario Outline: private regular sources need metadata but not content readability
    Given a private credential inspection fixture
    And credential source "token" is a regular file of <bytes> bytes with mode "<mode>"
    And the credential fixture requests these sources:
      | kind   | source |
      | <kind> | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind   | source | target                                 |
      | <kind> | token  | /run/itos-container/credentials/<kind> |
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | kind         | bytes | mode |
      | claude-token | 1     | 0600 |
      | github-token | 65536 | 0400 |
      | claude-token | 64    | 0200 |
      | github-token | 64    | 0000 |

  # These failures must not open a special file or wait for a FIFO writer.
  # Source layouts remain lexically valid: --policy-only accepts all of them.
  @slice-29 @ID-CREDENTIALS-18 @linux
  Scenario Outline: unavailable linked and non-regular sources fail without reading them
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --policy-only --json"
    Then it exits with code 0
    When itos-container runs with "doctor --credentials-only --json" and a 5 second deadline
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule   | path                  | exit   |
      | <rule> | /credentials/0/source | <exit> |
    And it exits with code <exit>
    And it finishes before the deadline
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | layout                              | rule                   | exit |
      | absent leaf                         | credential.missing     | 3    |
      | absent ancestor                     | credential.missing     | 3    |
      | directory                           | credential.regular     | 1    |
      | FIFO with no writer                 | credential.regular     | 1    |
      | Unix socket with no listener        | credential.regular     | 1    |
      | leaf symlink to private source      | credential.symlink     | 1    |
      | dangling leaf symlink               | credential.symlink     | 1    |
      | parent symlink to private directory | credential.symlink     | 1    |
      | dangling parent symlink             | credential.symlink     | 1    |
      | regular file used as a parent       | credential.unavailable | 3    |

  # Each bit stands alone so a check for only readability cannot pass.
  @slice-29 @ID-CREDENTIALS-19 @linux
  Scenario Outline: any group or other source permission is refused
    Given a private credential inspection fixture
    And credential source "token" is a regular file of 64 bytes with mode "<mode>"
    And the credential fixture requests these sources:
      | kind         | source |
      | github-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.permissions | /credentials/0/source | 1    |
    And it exits with code 1
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | mode |
      | 0640 |
      | 0620 |
      | 0610 |
      | 0604 |
      | 0602 |
      | 0601 |

  # Layouts place sources in the managed itos-container state tree. The root
  # itself is included to pin location-before-regular-file precedence. No state
  # is approved.
  @slice-29 @ID-CREDENTIALS-20 @linux
  Scenario Outline: a credential source cannot reside in protected state
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | layout                                    |
      | protected state root                      |
      | private file below protected state        |

  # ======================================================================
  # Slice-68: credential inspection stops refusing a source that is in or
  # aliases the checkout. Every protected-state refusal stays.
  #
  # Authority. The person approved the slice-68 threat model on 2026-12-01
  # (docs/charter.md, "Slice-68 threat model, approved 2026-12-01" and
  # "Slice-68 accepted risks"; docs/decisions/STANDING.md:21-26). The
  # outsider is the hostile workload in the worker. It already has the
  # checkout read-write and already receives the token, so a source in or
  # aliasing the checkout gives it nothing new. Protected control state is
  # different. If a writable credential mount reached state, the workload
  # could forge approvals or hide its session. This file's header (rule 3
  # and the credential.location line) now describes state only.
  #
  # Rule 1, no checkout comparison. Source observation no longer compares
  # the source or any source ancestor with the checkout. That covers the
  # pinned checkout root's identity, the identities in an inventory of
  # checkout entries, and the validated checkout coordinate subtree. It also
  # covers the coordinates of mounts below the checkout, in either mount
  # observation. The checkout inventory goes too: credential observation
  # enumerates no checkout directory. Its 128-entry batches, 100000-entry
  # cap and depth-64 limit no longer apply to credential observation.
  # Neither does credential.unavailable for an incomplete or failed checkout
  # scan. The shared 10-second observation deadline stays.
  # Rule 2, location means protected state only. credential.location (1)
  # now means one thing. The source or a source ancestor is the selected or
  # fixed account state root, or lies under it, or its identity or mount
  # coordinate falls inside a reserved state subtree in either observation.
  # Every such rule, row and scenario stays unchanged: ID-CREDENTIALS-20's
  # two protected-state rows, 29's eight protected-state rows, and 32 to 35,
  # 37, 41 and 46.
  # Rule 3, the checkout boundary stays. These keep their outcomes:
  #  - the shared checkout pin and its doctor.checkout.* refusals (39, 40,
  #    48, 57, 58, 62);
  #  - the checkout-inside-state checks reported as approval.state.path (47
  #    and 52). They still take the checkout descriptor's mapping in both
  #    observations, so 53's unavailable checkout descriptor still refuses;
  #  - the rule that a source mapping must not change between observations
  #    (34);
  #  - the slice-61 filesystem warnings in credentials-approval.feature,
  #    including warnings for rows at, below or covering the checkout root.
  #    ID-CREDAPPROVAL-34 keeps its /checkout row.
  # Rule 4, the other rules still apply. A source in or aliasing the
  # checkout meets every other source rule, exactly as an outside source
  # does and in today's order: symlink, ancestor, regular, owner,
  # permissions, links, size and duplicate. Checkout directories on the
  # source's path are source ancestors like any others. So the checkout root
  # named as a source is credential.regular. An outside source with a second
  # hard link in the checkout is credential.links (ID-CREDENTIALS-66).
  #
  # Accepted risks, the person's, recorded in the charter. With a source in
  # or aliasing the checkout, the workload can read the token, which it
  # receives anyway. It can overwrite or delete the source, so that a later
  # run or a host tool reads content it chose. The source stays in the
  # checkout after the run. It can be committed and pushed: GitHub push
  # protection is on, and a leaked token is revoked and reissued. Overlay,
  # FUSE and similar filesystems still only warn (decision 0041).
  #
  # Scenarios. ID-CREDENTIALS-63 to 68 below replace the dropped checkout
  # refusals. Each one fails today at the step its comment names and passes
  # once the checkout comparison and inventory are gone. Every step they use
  # is already defined, so the implementer adds no step definition. Red and
  # green are local and non-engine: run them with @wip removed before
  # implementing, record each failing step, then remove @wip in the feat
  # commit. No Docker, real token, model or account is involved.
  #
  # The feat commit makes these supersessions. The scenario-moves gate
  # allows live scenarios to change only in a feat or fix commit.
  #  - ID-CREDENTIALS-20: drop its four checkout rows ("checkout root",
  #    "private file at checkout root", "private file below checkout .git",
  #    "private file below checkout hidden folder"). Keep the two
  #    protected-state rows, and change the comment above it to say only
  #    state. Replaced by 63 and 66.
  #  - ID-CREDENTIALS-23: drop the "private source with a hard link in
  #    checkout" row and the comment's first clause. Replaced by 66.
  #  - ID-CREDENTIALS-29: drop its five checkout rows and keep the eight
  #    protected-state rows. Replaced by 64.
  #  - ID-CREDENTIALS-30: remove. Replaced by 65.
  #  - ID-CREDENTIALS-55: remove. Its "both" rows are replaced by 67. Its
  #    first and final rows go without a replacement: they existed to keep
  #    location precedence across observations. Without a checkout match,
  #    their source mapping changes between observations. They then meet
  #    rule 3's retained mapping rule (credential.unavailable), which 34's
  #    "source mount mapping changed" row already proves.
  #  - ID-CREDENTIALS-56: remove. Replaced by 68.
  #  - ID-CREDENTIALS-31: drop its three checkout rows. The protected-state
  #    rows stay. 64 and 67 prove that no checkout traversal happens at all.
  #  - ID-CREDENTIALS-36: drop its two checkout rows. The protected-state
  #    rows stay.
  #  - ID-CREDENTIALS-27: unchanged, apart from its comment's reference to
  #    30, which becomes 65.
  #  - credentials-approval.feature, ID-CREDAPPROVAL-12: the "checkout alias"
  #    row hard-links claude-a into the checkout
  #    (credential_approval_native_helpers_test.go). Its rule becomes
  #    credential.links, still at /credentials/1/source with exit 1.
  #  - credentials-approval.feature, ID-CREDAPPROVAL-33: drop its two "an
  #    alias inside the checkout" rows. Also drop that layout's comment line
  #    and the sentence saying the location rows already report
  #    credential.location. The fixture's case in
  #    credential_warning_steps_test.go goes with them.
  #  - This file's header: rule 3's checkout-inventory and
  #    checkout-coordinate text, the credential.unavailable and
  #    credential.location lines, and the shared-contract paragraph's
  #    checkout alias, inventory-limit and unreadable-checkout cases now
  #    describe state only.
  #  - Unit and contract tests. In the readiness domain tests and in the
  #    porttest shared contract that runs against the fake and the disk
  #    adapter, checkout alias, covered-checkout and checkout-inventory cases
  #    become acceptance or are removed. Every state case stays.
  #  - Docs. Decision 0027 gains an amendment recording slice-68 against its
  #    "Checkout enumeration and state mount projections" section, naming the
  #    arc42 rows it changes: the readiness and credential-source-observation
  #    building blocks, the credentials-only doctor row and the
  #    credential-metadata evidence row. Update those arc42 rows and the
  #    credential text in docs/CONFIG.md and docs/CLI.md, which mention
  #    checkout inventory. docs/decisions/STANDING.md already holds the
  #    person's line and is not edited.
  # Code. The comparison lives in internal/engine/readiness/domain:
  # credentials.go (sourceMatches, the inventory call and scanOK) and
  # credential_projection.go (project's checkout-coordinate match).
  # projectBoundaries' checkout mapping and overlap test stay (rule 3). The
  # port's checkout fake is porttest.CredentialFiles. Test with
  # go test ./internal/engine/readiness/... ./cmd/itos-container/... and
  # go test ./features -scenarios='^@(?:ID-CREDENTIALS-6[3-8])$'.
  # The implementer may commit freely in its own workspace. The host makes
  # the landing commits.

  # ID-CREDENTIALS-20's three checkout file rows, now accepted. Each source is
  # a private 0600 one-link marker file at the named place in the fixture
  # checkout. The checkout root, .git and .hidden are host-owned with no
  # group or other write bit, so they pass the source-ancestor rule. Today
  # each row fails at "it exits with code 0", with credential.location and
  # exit 1.
  @slice-68 @ID-CREDENTIALS-63 @linux
  Scenario Outline: a private credential source inside the checkout is accepted
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | layout                                    |
      | private file at checkout root             |
      | private file below checkout .git          |
      | private file below checkout hidden folder |

  # New contract Given stores raw metadata/topology and a v3 claude-token request
  # for source alias "token"; it calls no product code. It supplies Linux amd64
  # and a non-root host UID as values. All files have one link, 0600 mode, host
  # ownership and nonempty synthetic data. "distinct outside file"
  # uses a different inode on the same device, with a shared pathname prefix.
  # Each bind layout supplies the identities a bind exposes, not a symlink or a
  # second hard link. The source spelling stays outside both protected trees.
  # Root binds alias the selected root outside; descendant binds alias its private
  # subdirectory outside; file binds alias its private/token outside. The inverse
  # layouts mount an outside directory/file below that root's hidden descendant.
  # State topology supplies actual mountinfo text, descriptor paths/mount IDs,
  # per-component metadata and before/after observations, never a computed set
  # of protected coordinates. The production adapter parser and projection code
  # must participate. A root's device can differ from a mounted descendant's.
  # New When extends the existing test-only cmd/itos-container assembly pattern:
  # real policy parser, readiness source validator, doctor handler and presenter,
  # with an I/O-free metadata/topology fake beneath validation. The runner sends
  # raw fixture input and observes output; it imports no product package. Fixtures
  # cannot inject a ready result or a preselected credential failure. Use the same
  # cases in the fake/disk shared contract via adapter-local observation seams.
  # Reuse the compiled contract binary and its per-scenario coverage handling.
  # The first invocation proves that the new mode accepts distinct identities;
  # the second must reject the alias with the exact located diagnostic.
  @slice-29 @ID-CREDENTIALS-29 @linux
  Scenario Outline: metadata inspection refuses bind aliases of protected descendants and files
    Given a credential observation fixture for "<boundary>" with "distinct outside file"
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    Given a credential observation fixture for "<boundary>" with "<layout>"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1
    And the engine recorder has no connections

    Examples:
      | boundary        | layout                                            |
      | protected state | root directory bound outside                      |
      | protected state | descendant directory bound outside                |
      | protected state | single descendant file bound outside              |
      | protected state | outside directory bound into a descendant         |
      | protected state | outside file bound into a descendant              |
      | protected state | descendant on another device bound outside        |
      | protected state | descendant with escaped mount paths bound outside |
      | protected state | covered state backing directory bound outside     |

  # ID-CREDENTIALS-29's five checkout rows, now accepted. Each sits beside the
  # same layout for protected state, which still refuses. The fixture is
  # credentialObservationFixture in credentials_observation_steps_test.go.
  # In every row of both halves the requested source is the same regular
  # file, /checkout-sources/token: one link, mode 0600, host UID, 32 bytes.
  # It is never the aliased directory, so credential.regular never applies.
  # Only the way that file, or an ancestor, also appears inside the
  # boundary B changes (B is /checkout in the first half, /state in the
  # second):
  #  - root directory bound outside: B itself is bound at /checkout-sources.
  #    The source's parent has B's identity, and the file is also B/token.
  #  - descendant directory bound outside: B/private is bound at
  #    /checkout-sources, so the file is also B/private/token.
  #  - single descendant file bound outside: only B/private/token is bound,
  #    at /checkout-sources/token, which is the source.
  #  - outside directory bound into a descendant: /checkout-sources is bound
  #    at B/private, so the file also appears as B/private/token.
  #  - outside file bound into a descendant: only /checkout-sources/token is
  #    bound, at B/private/token.
  # The checkout half must succeed, and no checkout traversal may be
  # recorded. The state half must still report credential.location, so a
  # product that dropped every alias check fails the second half. Today each
  # row fails at the first "it exits with code 0", with credential.location
  # and exit 1.
  @slice-68 @ID-CREDENTIALS-64 @linux
  Scenario Outline: a source aliasing the checkout is accepted while the same state alias still refuses
    Given a credential observation fixture for "checkout" with "<layout>"
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation recorded no checkout traversal
    Given a credential observation fixture for "protected state" with "<layout>"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1
    And the engine recorder has no connections

    Examples:
      | layout                                    |
      | root directory bound outside              |
      | descendant directory bound outside        |
      | single descendant file bound outside      |
      | outside directory bound into a descendant |
      | outside file bound into a descendant      |

  # New Given makes one empty private descendant, then removes all its permission
  # bits. The native non-root fixture retains its setup inventory; snapshots treat
  # that directory as metadata-only and cleanup restores access after assertions.
  # Credential observation enumerates no checkout directory, so an unreadable
  # one cannot make it incomplete. This is the disk adapter's native evidence
  # for rule 1.
  @slice-68 @ID-CREDENTIALS-65 @linux
  Scenario: an unreadable checkout descendant does not block a private source outside it
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And the credential fixture "checkout" has an unreadable descendant
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  @slice-29 @ID-CREDENTIALS-35 @linux
  Scenario: unreadable unrelated state records cannot block a distinct private source
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And the credential fixture "protected state" has an unreadable descendant
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  # New activity Given schedules another project's raw state operations after
  # acquiring the first mount table but before returning that observation to the
  # validator. Publication writes a temp
  # file then renames it over an approval, intent or snapshot; cleanup unlinks a
  # session record. A barrier holds that first observation until the writes finish,
  # so the writer runs inside inspection even if a known alias refuses early.
  # The combined activity also removes a temp file before a hypothetical stat.
  # The Then checks the operation log and that the barrier was reached inside the
  # command, not before it. No Given invokes a command or asserts its result.
  # Repeat each activity with a state alias so ignoring state cannot pass.
  # The fake schedules raw metadata changes; the shared disk contract performs
  # these same writes in isolated temporary state through adapter-local barriers.
  # Do not require unchanged unrelated records or modify the production binary.
  @slice-29 @ID-CREDENTIALS-32 @linux
  Scenario Outline: another project's state publications and cleanup do not block inspection or hide aliases
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And credential observation schedules unrelated state activity "<activity>"
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation completed the scheduled state activity during inspection
    And the credential observation recorded no state record enumeration or metadata visits
    Given a credential observation fixture for "protected state" with "<alias>"
    And credential observation schedules unrelated state activity "<activity>"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1
    And the credential observation completed the scheduled state activity during inspection
    And the credential observation recorded no state record enumeration or metadata visits
    And the engine recorder has no connections

    Examples:
      | activity                                  | alias                                     |
      | approval publication                      | descendant directory bound outside        |
      | intent publication                        | single descendant file bound outside      |
      | snapshot publication                      | outside directory bound into a descendant |
      | session record cleanup                    | outside file bound into a descendant      |
      | publication and disappearing temp entries | descendant directory bound outside        |

  # New retained-history Given supplies 100001 ordinary unrelated records under
  # other projects, without changing the mount table. Enumerations are available
  # as lazy batches, not a precomputed count returned to the validator; a caller
  # doing the withdrawn scan would visit them and exceed its budget. The Then
  # verifies the setup count and zero product visits. Run against fake and disk
  # observation seams; do not allocate a 100001-entry object graph or capture its
  # contents for each row. This is observation-contract, not native mount proof.
  @slice-29 @ID-CREDENTIALS-33 @linux
  Scenario Outline: retained unrelated state history does not consume inspection budgets or hide aliases
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the credential observation state retains 100001 unrelated entries
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation left all 100001 unrelated entries unvisited
    Given a credential observation fixture for "protected state" with "<alias>"
    And the credential observation state retains 100001 unrelated entries
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1
    And the credential observation left all 100001 unrelated entries unvisited
    And the engine recorder has no connections

    Examples:
      | alias                                     |
      | descendant directory bound outside        |
      | single descendant file bound outside      |
      | outside directory bound into a descendant |
      | outside file bound into a descendant      |

  # Raw evidence faults are inputs, not canned validator results. Table limits
  # use generated mount rows/bytes; the final-table fault is injected only on
  # the second read. Descriptor/path changes keep a safe file at the old path
  # so identity revalidation, not a missing-file diagnostic, must catch them.
  # "source mount mapping changed" changes its root without making a known
  # location match. Complete-data controls include exactly every topology bound,
  # safe first state creation and unrelated mount churn in the shared contract.
  @slice-29 @ID-CREDENTIALS-34 @linux
  Scenario Outline: incomplete or inconsistent namespace evidence cannot establish state exclusion
    Given a credential observation fixture for "protected state" with "distinct outside file"
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And credential observation has namespace evidence fault "<fault>"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.unavailable | /credentials/0/source | 3    |
    And it exits with code 3
    And the credential observation recorded no state record enumeration or metadata visits
    And the engine recorder has no connections

    Examples:
      | fault                                   |
      | mount table unreadable                  |
      | final mount table unreadable            |
      | truncated final mount row               |
      | malformed mount row                     |
      | duplicate mount ID                      |
      | descriptor mount row missing            |
      | source pathname now names another inode |
      | source mount mapping changed            |
      | 16385 mount rows                        |
      | mount table exceeds 8 MiB               |
      | mount row exceeds 65535 bytes           |
      | fdinfo mount ID unavailable             |
      | observation deadline reached            |

  # The root-owned sticky /var/tmp ancestor of every private fixture is a positive
  # control for the inherited directory rule. User-owned sticky is no exception.
  # Parent modes are 0720, 0702 and 01777 respectively; only fixture paths change.
  @slice-29 @ID-CREDENTIALS-21 @linux
  Scenario Outline: a private source also needs safe ancestors
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.ancestor | /credentials/0/source | 1    |
    And it exits with code 1
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | layout                                                       |
      | private source below group-writable parent                   |
      | private source below other-writable parent                   |
      | private source below user-owned world-writable sticky parent |

  # Same path means the same inode with one link: this reaches the cross-grant
  # check rather than the independent multiple-hard-link refusal in 23.
  @slice-29 @ID-CREDENTIALS-22 @linux
  Scenario: different kinds cannot share one source inode
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | github-token | token  |
      | claude-token | token  |
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                 | path                  | exit |
      | credential.duplicate | /credentials/1/source | 1    |
    And it exits with code 1
    And the engine recorder has no connections

  # An outside-only second link still reaches the independent links rule.
  @slice-29 @ID-CREDENTIALS-23 @linux
  Scenario Outline: source exposure, link count and size bound metadata acceptance
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule   | path                  | exit |
      | <rule> | /credentials/0/source | 1    |
    And it exits with code 1
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | layout                                             | rule                |
      | private source with a hard link in protected state | credential.links    |
      | private source with a hard link outside checkout   | credential.links    |
      | private regular file of zero bytes                 | credential.size     |
      | private regular file of 65537 bytes                | credential.size     |

  # ID-CREDENTIALS-20's checkout-root row and ID-CREDENTIALS-23's checkout
  # hard-link row. Without a checkout match they reach the independent file
  # rules (slice-68 block, rule 4). The checkout root is a directory, so it
  # is credential.regular. The outside source with a second link in the
  # checkout has two links, so it is credential.links. Today both rows fail
  # at the problems Then, which reports credential.location instead.
  @slice-68 @ID-CREDENTIALS-66 @linux
  Scenario Outline: a source in the checkout still meets the independent source file rules
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule   | path                  | exit |
      | <rule> | /credentials/0/source | 1    |
    And it exits with code 1
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | layout                                      | rule               |
      | checkout root                               | credential.regular |
      | private source with a hard link in checkout | credential.links   |

  @slice-29 @ID-CREDENTIALS-24 @linux
  Scenario: source failures are collected without hiding grants or disclosing contents
    Given a private credential inspection fixture
    And credential source "missing" has layout "absent leaf"
    And credential source "exposed" has layout "world-readable regular file"
    And the credential fixture requests these sources:
      | kind         | source  |
      | github-token | missing |
      | claude-token | exposed |
    And credential inspection effects are snapshotted
    And credential source data access is observed with an independent read control
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.missing     | /credentials/0/source | 3    |
      | credential.permissions | /credentials/1/source | 1    |
    And it exits with code 3
    And the source observer saw its control read and no credential data open or read
    And no credential marker or content hash appears in inspection output checkout or state
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  # The first successful invocation prevents a preexisting unknown-flag usage
  # refusal from satisfying the combination assertion. The second command must
  # identify a scope conflict, not reject credentials-only as an unknown option.
  @slice-29 @ID-CREDENTIALS-25 @linux
  Scenario Outline: explicit inspection scopes cannot be combined
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    Given credential inspection effects are snapshotted
    When itos-container runs with "doctor <flags> --json"
    Then its JSON output names the problem "usage"
    And it exits with code 2
    And its error output says "cannot be combined"
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | flags                                            |
      | --credentials-only --policy-only                 |
      | --credentials-only --manifest-only               |
      | --credentials-only --policy-only --manifest-only |

  # New plain assertion resolves fixture source paths, requires exactly one line
  # per kind in sorted order, and applies the same escaping as policy inspection.
  @slice-29 @ID-CREDENTIALS-26 @linux
  Scenario: credential metadata honors JSON selection and explains the plain inspection scope
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | github-token | token  |
    When itos-container runs with "doctor --credentials-only" and the environment "ITOS_JSON=1"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | github-token | token  | /run/itos-container/credentials/github-token |
    When itos-container runs with "doctor --credentials-only --no-json" and the environment "ITOS_JSON=1"
    Then it exits with code 0
    And its plain credential output lists exactly the requested grants
    And its standard output says "Credentials only"
    And its standard output says "Credential contents, manifest, engine and approval were not checked"
    And the engine recorder has no connections

  # New Givens change only the selected policy/version and remove the fixture's
  # otherwise empty managed state root, retaining private XDG_STATE_HOME. They
  # do not call a product command or open the person's real state directory.
  # Reuse 65's unreadable descendant and metadata-only snapshot setup. With no
  # grants, that unrelated checkout directory must not prevent success. The
  # observation contract in 31 also rejects a scan whose errors are discarded.
  @slice-29 @ID-CREDENTIALS-27 @linux
  Scenario Outline: metadata mode with no grants creates no state and inspects no sources
    Given a private credential inspection fixture
    And the credential fixture policy version is <version> with no credentials section
    And the credential fixture protected state root is absent
    And the credential fixture "checkout" has an unreadable descendant
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind | source | target |
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | version |
      | 1       |
      | 2       |
      | 3       |

  # Extend 29's raw observation fixture: checkout's "unreadable descendant"
  # supplies an entry-read error; state's "unavailable mount table" supplies a
  # procfs read error, never an unrelated record failure. Roots remain pinnable.
  # Supply raw observations/errors, never a credential decision.
  # The new policy-version Given changes only the version and removes credentials;
  # it preserves topology, source file and the selected observation failure.
  # The same real command assembly runs both invocations. Its test-only observer
  # records source metadata, checkout traversal and state mount-table calls below
  # validation, including failed calls, from command entry through return. Record
  # each operation separately and reset logs before each invocation, not in Then.
  # The positive control must record the selected operation; with no grants,
  # require zero calls in all three categories. Root identity pinning is allowed;
  # directory-entry reads, descendant walks and mount-table reads are not.
  # Export observations through test-only output separate from the
  # product JSON, and run the same cases against the fake/disk observation contract.
  @slice-29 @ID-CREDENTIALS-31 @linux
  Scenario Outline: no-grant inspection makes no source checkout scan or state projection calls
    Given a credential observation fixture for "<boundary>" with "<layout>"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.unavailable | /credentials/0/source | 3    |
    And it exits with code 3
    And the credential observation recorded "<operation>" calls
    Given the credential observation policy version is <version> with no credentials section
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind | source | target |
    And the credential observation recorded no source metadata checkout traversal or state mount-table calls
    And the engine recorder has no connections

    Examples:
      | boundary        | layout                  | operation          | version |
      | protected state | unavailable mount table | state mount-table  | 1       |
      | protected state | unavailable mount table | state mount-table  | 2       |
      | protected state | unavailable mount table | state mount-table  | 3       |

  # A string-prefix check would reject these safe siblings. The sibling sources
  # are distinct private directories/inodes, never symlinks or mount aliases.
  @slice-29 @ID-CREDENTIALS-28 @linux
  Scenario Outline: a sibling path sharing a protected name prefix is not inside that tree
    Given a private credential inspection fixture
    And credential source "token" has layout "<layout>"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the engine recorder has no connections

    Examples:
      | layout                                                   |
      | private source in checkout-name-suffix sibling directory |
      | private source in state-name-suffix sibling directory    |

  # Review regressions use only raw topology and metadata. The covered root is
  # a different filesystem; the alias still reaches its hidden backing tree.
  @slice-29 @ID-CREDENTIALS-37 @linux
  Scenario: an overmounted state root still reserves its backing subtree
    Given a credential observation fixture for "protected state" with "covered state root backing directory bound outside"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1

  @slice-29 @ID-CREDENTIALS-38 @linux
  Scenario Outline: the final source stat must complete before the observation deadline
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the final credential stat completes at <elapsed> nanoseconds
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.unavailable | /credentials/0/source | 3    |
    And it exits with code 3

    Examples:
      | elapsed     |
      | 10000000000 |
      | 10000000001 |

  @slice-29 @ID-CREDENTIALS-39 @linux
  Scenario Outline: credential inspection uses checkout ancestor permissions from the shared checkout pin
    Given a credential observation fixture for "checkout" with "distinct outside file"
    And the credential checkout parent is "<layout>"
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |

    Examples:
      | layout         |
      | group writable |
      | foreign owned  |

  @slice-29 @ID-CREDENTIALS-40 @linux
  Scenario Outline: credential checkout boundary refusals keep their shared diagnostic and subject
    Given a credential observation fixture for "checkout" with "distinct outside file"
    And the credential checkout parent is "<layout>"
    When the credential observation contract runs in JSON mode
    Then the credential boundary problem is "<rule>" at "/projects/checkout"
    And it exits with code <exit>

    Examples:
      | layout  | rule                        | exit |
      | symlink | doctor.checkout.path        | 1    |
      | missing | doctor.checkout.unavailable | 3    |

  @slice-29 @ID-CREDENTIALS-41 @linux
  Scenario: a separately selected state location cannot expose the fixed account control state
    Given a credential observation fixture for "protected state" with "fixed account state file"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.location | /credentials/0/source | 1    |
    And it exits with code 1

  @slice-29 @ID-CREDENTIALS-42
  Scenario: doctor help names the credential source refusal exit codes
    When itos-container runs with "doctor --help"
    Then it exits with code 0
    And its standard output says "unsafe credential source metadata or location"
    And its standard output says "missing credential source or unavailable credential evidence"

  # q-57 replaces the st_dev/mountinfo device equality with descriptor statx
  # mount IDs, sampled before and after mountinfo. Synthetic subvolume devices
  # differ at every pin, including checkout and state, not only at the source.
  @slice-29 @ID-CREDENTIALS-43 @linux
  Scenario: subvolume device numbers do not prevent credential mount mapping
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And credential descriptors report subvolume devices distinct from mountinfo
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation recorded no state record enumeration or metadata visits

  @slice-29 @ID-CREDENTIALS-44 @linux
  Scenario: a descriptor mount ID cannot change across the mount-table read
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the credential source mount ID changes during the first mount-table read
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.unavailable | /credentials/0/source | 3    |
    And it exits with code 3

  @slice-29 @ID-CREDENTIALS-45 @linux
  Scenario: missing statx mount identity has an actionable diagnostic
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the credential source has no STATX_MNT_ID evidence
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                | path                  | exit |
      | credential.mount_id | /credentials/0/source | 3    |
    And it exits with code 3
    And its error output says "STATX_MNT_ID"

  @slice-29 @ID-CREDENTIALS-46 @linux
  Scenario Outline: unrelated namespace and deleted mounts do not invalidate credential inspection
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And credential mount tables include root "<root>" at "/run/namespaces/unrelated"
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation recorded no state record enumeration or metadata visits
    Given credential mount tables include root "<root>" at "/state/private/namespace"
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule                   | path                  | exit |
      | credential.unavailable | /credentials/0/source | 3    |
    And it exits with code 3

    Examples:
      | root               |
      | net:[4026537384]   |
      | mnt:[4026537385]   |
      | /replaced//deleted |

  @slice-29 @ID-CREDENTIALS-47 @linux
  Scenario Outline: checkout inside either state boundary is refused before inventory
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the credential checkout is inside "<boundary>" state
    When the credential observation contract runs in JSON mode
    Then its JSON output names the problem "approval.state.path"
    And it exits with code 1
    And the credential observation recorded no source metadata checkout traversal or state mount-table calls
    And the credential observation recorded no state record enumeration or metadata visits

    Examples:
      | boundary |
      | selected |
      | account  |

  @slice-29 @ID-CREDENTIALS-48 @linux
  Scenario Outline: credential inspection cleans absolute checkout paths like the shared checkout pin
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And the credential checkout environment uses "<spelling>" spelling
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the engine recorder has no connections

    Examples:
      | spelling         |
      | trailing slash   |
      | repeated slash   |
      | dot component    |
      | parent component |

  # Rewalks only revalidate a mapping; their temporary handles must not pile
  # up across source ancestors or observations. Original pins remain held.
  @slice-29 @ID-CREDENTIALS-49 @linux
  Scenario: a deeply nested credential source fits the host descriptor limit
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the credential source has 30 additional ancestor directories
    And the credential filesystem permits at most 1024 open handles
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation recorded no state record enumeration or metadata visits

  # Linux permits an empty mount source: exactly that field, following the
  # separator and filesystem type, can be empty. Other empty fields still fail.
  @slice-29 @ID-CREDENTIALS-50 @linux
  Scenario: an unrelated mount with an empty source does not block credential inspection
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And credential mount tables include an unrelated mount with an empty source
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                     |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation recorded no state record enumeration or metadata visits

  # Bind coordinates and pinned identities must establish the boundary before
  # inventory. The checkout spelling must never enumerate protected records.
  @slice-29 @ID-CREDENTIALS-52 @linux
  Scenario Outline: aliased checkout and state overlap is refused before inventory
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And the credential checkout aliases "<boundary>" state through "<layout>"
    When the credential observation contract runs in JSON mode
    Then its JSON output names the problem "approval.state.path"
    And it exits with code 1
    And the credential observation recorded no checkout traversal
    And the credential observation recorded no state record enumeration or metadata visits

    Examples:
      | boundary | layout           |
      | selected | root bind        |
      | selected | descendant bind  |
      | selected | ancestor bind    |
      | selected | descendant mount |
      | selected | inverse bind     |
      | account  | root bind        |
      | account  | descendant bind  |
      | account  | ancestor bind    |
      | account  | descendant mount |
      | account  | inverse bind     |

  @slice-29 @ID-CREDENTIALS-53 @linux
  Scenario Outline: unrelated stacking mounts do not hide missing descriptor evidence
    Given a credential observation fixture for "protected state" with "distinct outside file"
    And credential descriptors have "<fault>" beside an unrelated "<filesystem>" mount
    When the credential observation contract runs in JSON mode
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule   | path                  | exit |
      | <rule> | /credentials/0/source | 3    |
    And it exits with code 3
    And the credential observation recorded no state record enumeration or metadata visits

    Examples:
      | fault                           | filesystem  | rule                   |
      | missing mount ID                | overlay     | credential.mount_id    |
      | missing mount ID                | fuse.portal | credential.mount_id    |
      | unavailable checkout descriptor | overlay     | credential.unavailable |
      | unavailable checkout descriptor | fuse.portal | credential.unavailable |

  # ID-CREDENTIALS-55's "both" rows, now accepted. The source is
  # /checkout-sources/token, outside both trees. In both mount observations
  # it reaches a checkout backing directory or file that a submount covers
  # on the host. Its coordinate falls in the checkout's subtree but in no
  # reserved state subtree, so nothing refuses it, and no checkout traversal
  # happens. The block above says why 55's first and final rows have no
  # replacement. Today both rows fail at "it exits with code 0", with
  # credential.location and exit 1.
  @slice-68 @ID-CREDENTIALS-67 @linux
  Scenario Outline: a source aliasing a covered checkout entry is accepted
    Given a credential observation fixture for "checkout" with "distinct outside file"
    And the credential source aliases a covered checkout "<kind>" in the "both" observation
    When the credential observation contract runs in JSON mode
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And the credential observation recorded no checkout traversal
    And the credential observation recorded no state record enumeration or metadata visits
    And the engine recorder has no connections

    Examples:
      | kind      |
      | directory |
      | file      |

  # Review of 027305f (the thread at cmd/itos-container/main.go:144): the policy
  # and the checkout boundary must name one tree. The effective root is absolute
  # ITOS_ROOT when set, otherwise the working directory, as ordinary doctor
  # resolves it. This mode pins that root with the shared checkout pin, reads
  # itos-container.yaml only through the pin, as ordinary doctor does, and holds
  # the pin until the source observation returns. It never opens the policy of a
  # different working directory, so one checkout's requests are never judged
  # against another tree. --policy-only and --manifest-only keep reading the
  # working directory: they observe no source and have no second root.
  # A root that cannot be pinned refuses before any policy is read with the
  # shared doctor.checkout.root (2), .unavailable (3), .path (1) or .changed (1)
  # diagnostic, its path the root as given, in the credentials envelope with
  # credentials [] because no request is known. This holds with and without
  # grants: pinning the root identity is not a source or exposure scan.
  # The new Given creates a sibling folder outside checkout, sources and state,
  # writes there a valid version 3 policy requesting a private 0600 one-link
  # file of that folder, and makes it the child's working directory only.
  # ITOS_ROOT and the checkout's own policy are untouched. Before the fix that
  # request was inspected against the checkout and accepted.
  # ID-CREDENTIALS-56, with its checkout-root source now accepted. The
  # exact-grant assertion still tells the two policies apart. The checkout's
  # policy names <checkout>/token. The other directory's policy names
  # <fixture>/elsewhere/token, a private file outside every tree. The grant
  # step compares the resolved source path, so a product that read the
  # working directory's policy reports the wrong source and fails there.
  # Today it fails at "it exits with code 0", with credential.location and
  # exit 1.
  @slice-68 @ID-CREDENTIALS-68 @linux
  Scenario: credential inspection judges the effective root's own request from another working directory
    Given a private credential inspection fixture
    And credential source "token" has layout "private file at checkout root"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And the credential command runs in another directory with its own policy and private source
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  # The review's reproduction: only the working directory holds a policy.
  @slice-29 @ID-CREDENTIALS-57 @linux
  Scenario: an effective root without a policy never borrows the working directory's
    Given a private credential inspection fixture
    And the credential fixture checkout has no policy file
    And the credential command runs in another directory with its own policy and private source
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then the credential fixture command reports exactly "policy.missing" at "" with exit 2
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  # The root Given sets only ITOS_ROOT. "relative" is the checkout's literal
  # relative name from the working directory, "absent" an unused absolute name
  # beside the checkout, and "symbolic link" an absolute link to the checkout.
  # Each already reported the same rule, beside the working directory's request;
  # that request must now be absent because its policy is never read.
  @slice-29 @ID-CREDENTIALS-58 @linux
  Scenario Outline: an effective root that cannot be pinned refuses before any policy is read
    Given a private credential inspection fixture
    And the credential command runs in another directory with its own policy and private source
    And the credential effective root is "<root>"
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then the credential boundary problem is "<rule>" with exit <exit> at the effective root and no grant is reported
    And it exits with code <exit>
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

    Examples:
      | root          | rule                        | exit |
      | relative      | doctor.checkout.root        | 2    |
      | absent        | doctor.checkout.unavailable | 3    |
      | symbolic link | doctor.checkout.path        | 1    |

  # Slice-86, the expanded form, for the commands that observe sources: doctor
  # --credentials-only, ordinary doctor, approve and run. The written form and the
  # kept absolute-only stored grammar are in the slice-86 block after
  # ID-CREDENTIALS-08.
  #
  # Rule 1, the lookup. ~/ is replaced by the account home: the home directory in
  # the effective UID's local account record, through the same lookup (the approval
  # port's Account, approvalhost.Process.AccountHome) that already supplies the
  # fixed account control state. HOME, XDG variables and shells are never read for
  # it. The replacement is text only: the account home, one /, then the written text
  # after ~/. Nothing is cleaned or resolved; a symbolic link in the account home's
  # own path is then judged by the source walk like one in any absolute source.
  #
  # Rule 2, the order. Each command keeps its order up to the shared credential
  # boundary checks, which run as today: host.unsupported, doctor.checkout.root,
  # approval.state.location, then the account-home lookup. If the lookup fails, the
  # command refuses as today with the boundary problem approval.state.unavailable
  # (3), whether or not any source uses ~/. Nothing is expanded, and no source,
  # checkout or state path is walked. Only after a successful lookup is each ~/
  # source expanded and its expanded length judged (rule 3), both before the
  # checkout/state overlap check and before any walk. A command expands once, at its
  # first source observation; its later observations (after engine inspection,
  # after consent) receive the expanded absolute grants and expand nothing.
  #
  # Rule 3, the expanded length. An expanded source longer than 4095 UTF-8 bytes is
  # that source's first failure, under the new per-source rule credential.path,
  # exit 2, file itos-container.yaml, path /credentials/<written index>/source,
  # message "Credential source is longer than 4095 UTF-8 bytes after ~/ is replaced
  # by the account home" and fix "write the source so that it has at most 4095
  # UTF-8 bytes after ~/ is replaced by the account home, or write it as an absolute
  # path". It travels the credential-issue channel credential.missing travels, so
  # each command reports it where and in the envelope it already reports credential.*
  # source problems: credentials-only among its credential JSON problems with the
  # grants retained; ordinary doctor, approve and run where ID-CREDAPPROVAL-12 and
  # run's source refusals put theirs. That source is not walked; the other sources
  # are still observed, first failures are collected in written order and the
  # highest exit wins. Over-long written text stays policy.credential_source.
  #
  # Rule 4, what is shown. After expansion the command replaces its effective
  # policy's credential sources with the expanded paths before anything else reads
  # them. Every grant it then shows, compares or records carries the expanded path
  # and never ~/: the credentials-only grant list, JSON and plain; all of ordinary
  # doctor's output, including any effective policy it prints, its effective
  # settings and its candidate; approve's review lines, effective-settings line,
  # differences and matching result; the approval record and fingerprint; run's
  # admission comparison; the frozen snapshot; staging; status. A grant refused by
  # rule 3 shows its expanded text too. Only the file-only --policy-only output shows
  # ~/, and a command refused before expansion (rule 2, or a policy problem) lists
  # any grants as written, as today.
  #
  # Rule 5, what approval binds: the expanded path. Rewriting an approved absolute
  # source as ~/ naming the same path is no change (76, 77). The same ~/ text under
  # another account home is another path, so a change, as any other path is today.
  #
  # Run, staging and status. 77 proves run's admission expands and matches the
  # approved absolute grant: with a config-digest change forced after inspection,
  # run's refusal names /image/id alone, never /credentials. Staging opens the
  # frozen grant's source and status prints the frozen snapshot; both come from the
  # approval record, which 75 proves holds the expanded path, and ID-CREDAPPROVAL-20
  # already proves the freeze copies the record unchanged. The absolute-only stored
  # grammar keeps ~/ out of every record. Staging and status need no new code or
  # scenario; a real engine run with a ~/ source is the person's smoke check.
  #
  # Architecture. internal/engine/policy/domain validates the written form only.
  # Expansion and rule 3 are pure functions in internal/engine/readiness/domain.
  # readiness/source's AccountInput, which already calls AccountHome, also passes
  # the account home in port.CredentialInput, and CredentialResult carries the
  # expanded grants. The readiness Inspector and doctor's credentials-only
  # inspection replace the effective policy's credentials with them. Add
  # credential.path to port.CredentialDiagnostic and doctor help's exit-2 list, and
  # cover expansion in the shared fake/disk contract and readiness domain tests
  # (an account home of "/" or invalid UTF-8 already refuses in AccountInput). No
  # slice imports another, only cmd assembles adapters, and no dependency is added.
  #
  # Docs at implementation: docs/CONFIG.md's credentials section, doctor and
  # approve help where they describe sources, arc42's credential-requests row, and a
  # new decision record (the next free number) amending decision 0025's "literal
  # absolute host path" line and naming that arc42 row (STANDING.md:133-134). In
  # docs/schemas/itos-container-v3.schema.json the source pattern is today's with its
  # leading ^/ replaced by ^(?:/|~/), JSON-escaped as today:
  #   ^(?:/|~/)(?!\.{1,2}(?:/|$))(?![\s\S]*/\.{1,2}(?:/|$))[^/\\\u0000-\u001f\u007f]+(?:/[^/\\\u0000-\u001f\u007f]+)*$(?![\s\S])
  # maxLength stays 4095 and bounds the written text. The description adds that ~/
  # is replaced by the effective user's account home, not HOME, and that the
  # expanded path's 4095-byte limit is a host check JSON Schema cannot express. No
  # check in this repository reads the schema (p2-schema-conforms-to-parser is
  # deferred), so the schema change is reviewed, not tested, and has no Done when line.
  #
  # New steps, added by the implementer in the red-first test commit with @wip kept:
  # - S1 'credential source "<name>" is a private regular file at "<relative>" under
  #   the credential fixture account home' makes the parents (mode 0700) and a
  #   host-owned 0600 one-link file holding a fresh synthetic marker under the
  #   account home slice-29's fixture already makes (<host>/account-home, given to
  #   the probe as SLICE_21_ACCOUNT_HOME), and records its absolute path as the
  #   expected source. The fixture's HOME must stay a different directory with
  #   nothing at that relative path, so expanding through HOME cannot pass.
  # - S2 'the credential fixture requests these sources written from the account
  #   home:' writes the policy as 'the credential fixture requests these sources:'
  #   does, but spells each source as ~/ plus its path relative to the account home;
  #   the expected grants keep the absolute paths, so the existing grant, problem and
  #   plain-output assertions compare against the expansion.
  # - S3 'the credential fixture account home cannot be looked up' sets
  #   SLICE_21_ACCOUNT_HOME to "unavailable", which the probe's AccountHome answers
  #   with state.unavailable.
  # - S4 'the credential fixture account home lies at a real path of exactly <n>
  #   bytes' builds real nested private directories, each name within NAME_MAX, as
  #   ID-CREDENTIALS-62's Given does, and points SLICE_21_ACCOUNT_HOME there. At 4000
  #   bytes the fixed account state path has 4028 bytes, inside its own bound.
  # - S5 'credential source "<name>" names a file under the account home whose
  #   expanded path has exactly <n> bytes' takes one filename of n minus the home's
  #   length minus 1 bytes, creates it as a private regular file when n is at most
  #   4095 and nothing otherwise (no kernel path is longer), and records the
  #   expanded text as the expected source.
  # - S6 'the credential approval sources lie under the account home' moves
  #   claude-a, claude-b and github-a of 'a credential approval checkout with private
  #   synthetic sources' into <its SLICE_21_ACCOUNT_HOME>/sources (mode 0700) and
  #   updates their recorded paths, keeping markers, modes and the rest of the
  #   fixture. HOME stays <host>/home.
  # - S7 'the credential approval request is "<request>" on "<network>" written from
  #   the account home' is the existing request step, except that the policy file
  #   spells each source as ~/ plus its path relative to the account home. Its oracle
  #   (settings, candidate, fingerprint) keeps the absolute paths. Without S6 first
  #   it fails setup.
  # Every other step exists in slice-29's credential, slice-30's approval and
  # slice-26's run-preflight definitions. 77 composes the credential approval
  # checkout with 'run preflight has engine observation ...'; both build on
  # approvalCheckout's recording engine, and the red test commit confirms that the
  # setup passes (a failing setup step or an undefined step is not red evidence).
  #
  # Red before the work: 71 and 73 at the first "it exits with code 0"
  # (policy.credential_source, exit 2); 72 at "its JSON output names the problem"
  # (policy.credential_source, not approval.state.unavailable); 74 at "doctor
  # reports the independently calculated credential fingerprint ..." (no
  # candidate); 75 at "the credential review lists exactly ..." (no review); 76 at
  # "it reports matching approval without prompting ..." (exit 2); 77 at "run
  # refuses approval "changed" ..." (exit 2). All are local and non-engine: no
  # Docker, real token, model or account. Each row also fails after a wrong fix that
  # expands through HOME (71, 74 to 77: missing source or another path) or compares
  # the written text (76, 77: /credentials changed).
  #
  # Done when, from the repository root, each failing before the work and passing
  # after it (itos.yaml's tests.scenario select command and ids_pattern):
  #   ```
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-69)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-70)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-71)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-72)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-73)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-74)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-75)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-76)$'
  #   go test ./features -count=1 -timeout=20m -scenarios='^@(?:ID-CREDENTIALS-77)$'
  #   ```
  # The implementer may commit freely in its own workspace; the host makes the
  # landing commits and handles itos, submission, publication and review.
  @wip @slice-86 @ID-CREDENTIALS-71 @linux
  Scenario: credential inspection replaces ~/ with the account home, not HOME
    Given a private credential inspection fixture
    And credential source "token" is a private regular file at "sources/claude" under the credential fixture account home
    And the credential fixture requests these sources written from the account home:
      | kind         | source |
      | claude-token | token  |
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    And its standard output does not say "~/"
    When itos-container runs with "doctor --credentials-only --no-json"
    Then it exits with code 0
    And its plain credential output lists exactly the requested grants
    And its standard output does not say "~/"
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  @wip @slice-86 @ID-CREDENTIALS-72 @linux
  Scenario: an account home that cannot be looked up is the shared boundary refusal, not a source problem
    Given a private credential inspection fixture
    And credential source "token" is a private regular file at "sources/claude" under the credential fixture account home
    And the credential fixture requests these sources written from the account home:
      | kind         | source |
      | claude-token | token  |
    And the credential fixture account home cannot be looked up
    And credential inspection effects are snapshotted
    When itos-container runs with "doctor --credentials-only --json"
    Then its JSON output names the problem "approval.state.unavailable"
    And it exits with code 3
    And credential inspection has no side effects or helper execution
    And the engine recorder has no connections

  @wip @slice-86 @ID-CREDENTIALS-73 @linux
  Scenario: the expanded source keeps the inclusive 4095-byte bound
    Given a private credential inspection fixture
    And the credential fixture account home lies at a real path of exactly 4000 bytes
    And credential source "token" names a file under the account home whose expanded path has exactly 4095 bytes
    And the credential fixture requests these sources written from the account home:
      | kind         | source |
      | claude-token | token  |
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    Given credential source "long" names a file under the account home whose expanded path has exactly 4096 bytes
    And the credential fixture requests these sources written from the account home:
      | kind         | source |
      | claude-token | long   |
    When itos-container runs with "doctor --credentials-only --json"
    Then its credential JSON reports exactly these source problems and retains the requested grants:
      | rule            | path                  | exit |
      | credential.path | /credentials/0/source | 2    |
    And it exits with code 2
    And its standard output says "4095 UTF-8 bytes after ~/ is replaced by the account home"
    And the engine recorder has no connections

  @wip @slice-86 @ID-CREDENTIALS-74 @local-engine-fixture @linux
  Scenario: ordinary doctor's credential candidate carries the expanded sources
    Given a credential approval checkout with private synthetic sources
    And the credential approval sources lie under the account home
    And the credential approval request is "both" on "offline" written from the account home
    When itos-container runs with "doctor --json"
    Then doctor reports the independently calculated credential fingerprint and complete effective settings
    And its credential profile is "offline-credentials-v1" with exactly the sorted grants and fixed targets
    And its standard output does not say "~/"
    And doctor reports approval "missing" and names "itos container approve"
    And it exits with code 0
    And credential inspection is read-only with no publication or source data access

  @wip @slice-86 @ID-CREDENTIALS-75 @local-engine-fixture @linux
  Scenario: the approve review shows and records the expanded source
    Given a credential approval checkout with private synthetic sources
    And the credential approval sources lie under the account home
    And the credential approval request is "claude" on "offline" written from the account home
    When bare approve runs at a terminal and receives "y" after the review
    Then the credential review lists exactly the sorted kinds sources and fixed targets before consent
    And it exits with code 0
    And the sole active approval is the exact candidate at generation "1" in protected host state
    And credential consent writes only approval state and reads no source data

  @wip @slice-86 @ID-CREDENTIALS-76 @local-engine-fixture @linux
  Scenario: rewriting approved absolute sources as ~/ to the same files keeps the approval
    Given a credential approval checkout with private synthetic sources
    And the credential approval sources lie under the account home
    And the credential approval request is "both" on "offline"
    And a seeded matching approval at generation "4"
    And the credential approval request is "both" on "offline" written from the account home
    When bare approve runs at a terminal with no answer available
    Then it reports matching approval without prompting and exits with code 0
    And the plain approval result lists exactly the current grants and complete credential disclosure
    And the active approval bytes and generation are unchanged
    And credential inspection is read-only with no publication or source data access

  # The forced digest change makes run refuse after its read-only inspection, so
  # the refusal's pointer list shows whether the grant matched; nothing is created.
  @wip @slice-86 @ID-CREDENTIALS-77 @local-engine-fixture @linux
  Scenario: run admits a ~/ source that expands to the approved path
    Given a credential approval checkout with private synthetic sources
    And the credential approval sources lie under the account home
    And the credential approval request is "claude" on "offline"
    And a seeded matching approval at generation "4"
    And the credential approval request is "claude" on "offline" written from the account home
    And run preflight has engine observation "cached image reports another config digest"
    And the run preflight files are snapshotted
    When itos-container runs with "run -- fixture-workload"
    Then run refuses approval "changed" with exit 1 and names "itos container approve"
    And its error output says "run approval changed at /image/id;"
    And the run Engine API journal contains inspection requests only
    And no engine mutation or image acquisition was attempted
    And it never prompts or records approval
    And run preflight has changed no checkout or host state

  # Local review of 1ee1e7a (the thread at disk/credentials.go:143): the
  # documented inclusive bound of 4096 bytes was never reachable. Linux counts
  # the terminator in PATH_MAX, so the kernel names an open descriptor in at
  # most 4095 bytes and readlink of /proc/self/fd/<fd> fails beyond that. A real
  # source, checkout or existing state root of exactly 4096 bytes was refused
  # as credential.unavailable (3), with a fix that could not help, although
  # --policy-only accepted that source. Only the observation contract's seam,
  # which replaces readlink, accepted 4096.
  # The bound is 4095 for every path this mode takes or reads back. One byte
  # more keeps each path's own lexical refusal, exit 2, before any boundary or
  # source is walked: policy.credential_source, doctor.checkout.root and
  # approval.state.location.
  # The new Given builds real nested private directories, each name within
  # NAME_MAX, so that the named path has exactly the given length: the token
  # file itself, a checkout holding the fixture's policy, or the selected
  # itos-container state root, mode 0700, under XDG_STATE_HOME. The child keeps
  # its short working directory; ITOS_ROOT or XDG_STATE_HOME names the long path.
  # Nothing is mounted and no seam is replaced: this is the built binary on the
  # host's kernel. Before the fix all three examples fail at the problem
  # assertion, with credential.unavailable and exit 3.
  @slice-29 @ID-CREDENTIALS-62 @linux
  Scenario Outline: the longest path the kernel names is the inclusive bound of each inspected path
    Given a private credential inspection fixture
    And credential source "token" has layout "private regular file"
    And the credential fixture requests these sources:
      | kind         | source |
      | claude-token | token  |
    And the credential fixture "<path>" lies at a real path of exactly 4095 bytes
    When itos-container runs with "doctor --credentials-only --json"
    Then it exits with code 0
    And its credential JSON reports exactly these grants and no problems:
      | kind         | source | target                                       |
      | claude-token | token  | /run/itos-container/credentials/claude-token |
    Given the credential fixture "<path>" lies at a real path of exactly 4096 bytes
    When itos-container runs with "doctor --credentials-only --json"
    Then its JSON output names the problem "<rule>"
    And it exits with code 2
    And the engine recorder has no connections

    Examples:
      | path           | rule                     |
      | source         | policy.credential_source |
      | checkout       | doctor.checkout.root     |
      | selected state | approval.state.location  |
