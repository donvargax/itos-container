# Slice-29: credential inspection scope and protected-tree aliases

Recorded on 2026-11-09 with the revised
[credential scenarios](../../features/credentials-policy.feature). This is a drafter's
design amendment under the charter's architecture hypothesis, not permission to use
real credentials. T-47 and slice-25 have landed; no dependency change is needed.

Amended by **q-57**, the coordinator's settled decision of 2026-11-10 02:12 UTC:
match descriptor `statx(STATX_MNT_ID)` to mountinfo's first field, re-read it after
mountinfo and refuse a change. Drop descriptor `st_dev` equality with the row's
device. A missing `STATX_MNT_ID` refuses with its own actionable diagnostic.
This supersedes the original device-equality requirement and its refusal fixture.

Confirmed by **q-58**, the coordinator's settled decision of 2026-11-10 03:01 UTC:
follow this decision's state-exclusion scope as written. Inspect the selected state
root and fixed account control-state root without reading the coordination catalog
or enumerating other enrolled locations. The triage request to include every enrolled
location is outside slice-29; a concrete leak path through another enrolled location
belongs in a separate idea.

This record was numbered 0026 when q-57 and q-58 were answered. Merging main
renumbered it to 0027 because main already used 0026 for egress approval; those
answers continue to refer to this credential-inspection decision.

Amended by the coordinator's **2026-11-10 04:42 UTC** decision: fail closed on
overlay and every FUSE filesystem (`fuse`, `fuse.*`, `fuseblk`, `fuseblk.*`) whose
backing paths mountinfo cannot map.
Different device numbers can hide a lower-layer credential in a merged checkout
or protected state. Refuse these observations with `credential.filesystem` (exit 3)
and the message "Overlay or FUSE backing paths cannot be excluded from credential
exposure". Advise using source, checkout and state paths on filesystems with
projectable backing paths. This preserves q-57 and q-58.

Amended after the review of `027305f`: the mode took its checkout boundary from
`ITOS_ROOT` but read the policy from the working directory, so one checkout's
requests were judged against another tree. The policy is now read only through a
pin of the effective root, as **A separate metadata scope** describes.

Amended after the review of `8e5088e`, on two points. First, a mount row's root
is this decision's backing path, and for NFS it is not one: the kernel prints
`/` for every `nfs` and `nfs4` row
([`nfs_show_path`](https://github.com/torvalds/linux/blob/master/fs/nfs/super.c)),
whatever export subdirectory the mount or bind is rooted at. A protected
subdirectory mounted a second time projected beside its tree, and no pinned
identity matched either, so its file was accepted. That is the fixture row
"Protected descendant directory bound outside" this decision requires refusing.
The 04:42 amendment's rule covers it: refuse `nfs` and `nfs4` with
`credential.filesystem` under the conditions of overlay and FUSE. A home, checkout
or state location on NFS is therefore refused outright; proving exclusion there
needs evidence the mount table does not hold, and is a decision of its own.
The message becomes "Overlay or FUSE backing paths cannot be excluded from
credential exposure, nor can paths on NFS". Second, the selected state location
was checked for being absolute but not for being valid UTF-8, so this mode
accepted a selection that ordinary doctor refuses. It now keeps the shared
`approval.state.location` refusal (exit 2) for both, before any boundary is walked.

Amended after the local review of `2ac05a4`: the filesystem refusal names types,
and `9p` was not among them. Every 9p mount gets a superblock and device of its own
([`v9fs_get_tree`](https://github.com/torvalds/linux/blob/master/fs/9p/vfs_super.c)
calls `sget_fc` with no test function), and its row prints `/` whatever directory
of the export it attaches. A protected subdirectory mounted a second time therefore
has another device and the root `/`. No coordinate places it in its tree and no
pinned identity matches, although the server's inode numbers do: not even the
checkout inventory, which meets the same file under the first device, sees the
alias. Refuse `9p`, matched exactly, with `credential.filesystem` under the
conditions of overlay, FUSE and NFS. A home, checkout or state location on 9p,
such as a virtual machine's shared host folder, is therefore refused outright, as
on NFS. The message becomes "Overlay or FUSE backing paths cannot be excluded
from credential exposure, nor can paths on NFS or 9p".

That amendment left the implementation as a list of named types. The loop's triage
of 2026-11-14 raised whether to accept only named filesystems instead, because types
such as `cifs`, `smb3`, `ceph`, `virtiofs` and `ecryptfs` had not been examined.

Settled by **q-64**, the person, **2026-11-15**, and confirmed by the coordinator
on **2026-11-16 00:10 UTC**: slice-30 replaces that refusal list with an allowlist.
Accept exactly **ext4, btrfs and xfs**; refuse every other filesystem type by its
absence from the list. The outright **NFS (`nfs`, `nfs4`) and 9p refusals remain**.
This answer supersedes the open-choice paragraph of this record and the corresponding
paragraph in arc42's **Credential source location** section. It is a settled
implementation requirement, not another question for the person.

Keep the existing scope and precedence: in both mount observations, apply the rule
to source and ancestor descriptors and rows at, below or covering checkout or either
protected state root, including hidden covering rows and absent state. Unrelated
rows do not refuse an independent source. Missing mapping evidence and known
location matches retain their precedence. Refuse with `credential.filesystem`,
exit 3, and a fix naming ext4, btrfs and xfs for source, checkout and state paths.
The shared observer supplies this rule to credentials-only and, when slice-30 lifts
their gate, ordinary doctor and approve. This amendment records the required change;
the exclusion-list implementation at slice-29 was not allowlist evidence. Slice-30
implements the allowlist with shared synthetic contracts and admission scenarios;
that evidence supplies no native bind-mount or credential-delivery support claim.

Amended by the person, **2026-11-26**, in [decision 0041](0041-record-credential-filesystem-type-as-a-warning-on-the-trusted-local-host.md)
and built by slice-61. The 2026-11-24 rule calls for a security refusal to stop a
real outsider. The local machine, its repositories and its accounts are trusted,
a filesystem type describes the person's own layout, and the approved workload
already receives the credential. A type outside ext4, btrfs and xfs now gives a
warning. This supersedes the refusal in the 2026-11-10 04:42 UTC amendment, the
amendments after reviews of `8e5088e` and `2ac05a4`, and q-64. The
[Credential source location](../architecture/arc42.md#credential-source-location)
section of arc42 now describes the warning.

In both mount observations the shared observer detects every other filesystem
type on source and ancestor descriptors and on rows at, below or covering the
checkout or either protected state root. Covered rows and absent state are
included. Each `credential.filesystem` warning names the mount point and type.
Inspection continues, so an alias hidden by the filesystem may be accepted with
its warning. Independent source and boundary refusals still apply. Doctor and
approve print the warnings, approval binds none, and run records them in the
session intent for status. The [slice-61 scenarios](../../features/credentials-approval.feature)
give the exact shape.

Amended after the local review of `1ee1e7a`: the path bound was 4096 bytes, and no
real path of that length can be inspected. Linux counts the terminator in
`PATH_MAX`, so the kernel names an open descriptor in at most 4095 bytes, and
`readlink` of `/proc/self/fd/<fd>` fails with `ENAMETOOLONG` beyond that. The
observation contract's 4096-byte row passed against the disk adapter only because
its fixture replaces `readlink`. On a real kernel a source, a checkout or an
existing state root of exactly 4096 bytes was refused as `credential.unavailable`
with a fix that could not help, while `--policy-only` accepted that source. The
inclusive bound is now **4095 bytes** for every path this mode takes or reads back,
and one byte more keeps that path's own lexical refusal:

| Path | Refusal at 4096 bytes |
| --- | --- |
| Policy source | `policy.credential_source`, exit 2, in every scope that parses version 3 |
| Effective root | `doctor.checkout.root`, exit 2 |
| Selected state location | `approval.state.location`, exit 2 |
| Fixed account state path | `approval.state.unavailable`, exit 3 |
| Descriptor pathname read back from `/proc/self/fd` | `credential.unavailable`, exit 3 |

The first four are judged from the path's text, before the observation walks any
boundary or source. The last cannot occur on a kernel that fails the read; the
adapter still refuses a longer result.
A mount row's decoded root and mountpoint keep their 4096-byte bound. That bound
limits what the parser accepts and is reachable: mountinfo is not held to
`PATH_MAX`, and a bind of a deeper directory, made in a private mount namespace,
printed a root of 4196 bytes. The longest joined coordinate is therefore 8191
bytes. This replaces decision 0025's 4096-byte source limit. Version 3 is not on
the main branch or in a release, so no accepted policy changes meaning.

## The sections this decision overrides

T-47's record is [decision 0025](0025-credentials-passed-in.md). The first version
of this amendment used its draft at `389f5585b64557f545ce05c88a914c9461c3f88f`.
The spec review correctly rejected this amendment's recursive shared-state scan:
unrelated record publication and cleanup could refuse a good source, and retained
history could exhaust its budget forever. This revision withdraws that scan and
settles T-47's state-exclusion specification prerequisite below. It supersedes:

- **Policy version 3 and read-only source observation**, step 3 and its unresolved
  state-side mechanism: use checkout enumeration and state mount projections, with
  the link-count check closing hard-link aliases. Root-only ancestry is insufficient.
- **Gates between the increments**, slice-29's newly permitted column: policy and
  manifest parsing alone cannot provide slice-29's promised source inspection.
- **Authority, sibling handoff and architecture changes**, slice-29's handoff:
  take the strengthened shared source check and the explicit metadata mode below.

In the same spec commit, [arc42](../architecture/arc42.md) changes **Constraints**,
**Building-block view** (doctor, policy, readiness and the increment table),
**Runtime view** (doctor scopes and version gates), **Cross-cutting concepts**
(source-location checks), **Decisions** and **Quality requirements**. These sections
now identify the third scope, the bounded state mechanism and its unproven source
contract. Decision 0025 is reconciled in this same commit; no conflicting scan
instruction is left for the implementer to choose between.

The covered-checkout review amendment also updates arc42's **Building-block view**
and **Credential source location** below: checkout inventory is supplemented by
the validated checkout coordinate subtree in both mount observations. This closes
the difference between the host's inventory and the worker's non-recursive bind.

The rest of T-47's proposal remains with that item, including its six questions for
the person. This decision selects no Codex kind, delivery mechanism, approval grant,
refresh policy, live-account permission or refusal-log change. It amends neither the
charter nor the pilot contract.

## A separate metadata scope

Slice-29 introduces `doctor --credentials-only`: parse the policy, resolve the effective
host UID and pin checkout/state boundaries, then inspect requested source metadata.
It does not read source contents or state-record contents, require a manifest, contact
an engine, execute helpers, create state or record approval. Its schema-1 JSON has
`scope: "credentials"`, the sorted grants and located problems; plain output explicitly
names what was not checked. A valid policy without grants yields an empty array without
a source/exposure scan. With grants, the selected state location must be absolute and
valid UTF-8, from `XDG_STATE_HOME` or its `HOME` fallback alike: otherwise the mode
refuses with the shared `approval.state.location` (exit 2) before it opens any path.
Policy problems retain the existing refusal envelope without partial effective data.

The policy and the checkout boundary name one tree. The effective root is absolute
`ITOS_ROOT` when set, otherwise the working directory, as ordinary doctor resolves
it. The mode pins that root with the shared checkout pin, reads `itos-container.yaml`
only through the pin and holds it until the source observation returns. It never
opens the policy of a different working directory. A root that cannot be pinned
refuses before any policy is read, with the shared `doctor.checkout.root`,
`.unavailable`, `.path` or `.changed` diagnostic, the root as its path and an empty
grant list because no request is known; this holds without grants too, since pinning
a root identity is not a source or exposure scan. `--policy-only` and
`--manifest-only` keep reading the working directory: they observe no source and
have no second root.

Checkout input follows the shared pin's absolute-then-clean rule, including trailing
or repeated separators and dot components. This normalization does not apply to
credential source literals. Before any inventory, refuse `state.path` when the
checkout and either protected state root overlap in either direction; a checkout
inside state must never turn state records into checkout inventory. This includes
bind aliases: compare pinned boundary identities and intersect the checkout's
filesystem coordinate and descendant-mount subtrees with all reserved state
subtrees before traversal. Missing boundary mapping evidence prevents inventory;
its credential diagnostic retains source symlink/ancestor precedence. Recheck
boundary overlap in the second observation. Unrelated stacking rows cannot hide
missing mount IDs or unavailable descriptors: validate the checkout mapping before
using its descriptor path for mountpoint comparisons.

The three explicit doctor scopes are mutually exclusive. `--policy-only` and
`--manifest-only` continue to inspect only their existing inputs. The staged gate is:

| Increment | Newly permitted | Still refused |
| --- | --- | --- |
| slice-29 | Policy-only and manifest-only parse version 3; credentials-only observes sources after policy validation. | Ordinary doctor, approve and run reject valid version 3 with `policy.version`, exit 2, before manifest, sources, engine or publication. Invalid version 3 reports its policy problems first. |
| slice-30 | Ordinary doctor and approve consume the same shared source observations and bind grants. | Run keeps T-47's delivery/egress gates until their owning increments supply proof. |

This preserves the separation between a request, a metadata observation and approval.
Silently dropping credentials to obtain an offline approval is forbidden. Version 2's
allowlist semantics and any sibling gate remain intact. The new mode resolves an
increment-scope omission; it does not bring slice-30's approval work forward.

## Checkout enumeration and state mount projections

> **Amended by slice-68.** The person approved dropping the checkout comparison: the
> hostile workload already holds the checkout read-write and receives the token, so a
> source in or aliasing the checkout exposes nothing new (docs/charter.md, "Slice-68
> threat model"; docs/decisions/STANDING.md). Source observation no longer compares a
> source or ancestor with the checkout root, its entries or its coordinate subtree, and
> enumerates no checkout directory, so the 128-entry batches, 100000-entry cap, depth 64
> and `credential.unavailable` for an incomplete checkout scan no longer apply to it.
> `credential.location` now means protected state only. The checkout boundary, the shared
> pin, `approval.state.path` for a checkout inside state and the mapping-must-not-change
> rule stay. Architecture arc42 rows changed: the readiness and credential-source
> observation building blocks, the credentials-only doctor row and the credential-metadata
> evidence row. The paragraphs below describe the checkout comparison as first designed;
> read them with this amendment.

If `/checkout/private` is bound at `/outside`, `/outside/token` need not have the
checkout root in its walked ancestry. A bind of `/checkout/private/token` as one file
also supplies a second path while the file still has one hard link. Root-only ancestor
comparisons, lexical prefixes and a link-count check cannot establish non-exposure.
The inverse also matters: a source under `/vault` can be bound into the checkout or
protected state while its original pathname and ancestors remain outside both.

After the no-symlink source walk and safe-ancestor checks, compare the source and
each source ancestor's `(device, inode)` with both protected roots and every entry
in the **checkout only**. A match is `credential.location` (exit 1), located at that
grant's written `/credentials/<index>/source`. Traverse pinned checkout directories,
including Git, hidden, ignored and untracked entries, crossing directory/file mounts
and device changes. Follow no symlinks, read no file data and do not prune repeated
directory identities. Compare each child pin to its preceding metadata observation.
Unavailable metadata, disappearance, substitution or incomplete enumeration refuses
with `credential.unavailable` (exit 3); a known match retains location precedence.

The host inventory crosses submounts, but the worker receives a non-recursive bind
of the checkout. That bind exposes the checkout filesystem's own directories and
files hidden beneath host submounts. In **both** mount observations, compare every
source and ancestor coordinate with the validated checkout coordinate subtree:
same mount-row device, and the same path or a component-descendant. A match is
`credential.location`, including a backing directory or individual file bound
outside before being covered in the checkout. Either complete observation's match
takes precedence over a changed mapping. Use the checkout descriptor's projected
coordinate, not its visible pathname. Other devices and component siblings remain
independent; a covered checkout root's underlying filesystem is not substituted
for the validated root. This supplements inventory without following backing paths
or adding a second scan, and preserves q-57's mount-ID mapping.

The checkout alone keeps readiness's batches of 128, 100,000 total entries and depth
64 (root depth zero), inclusive. All credential metadata work shares one 10-second
monotonic deadline. Reaching it refuses; synchronous kernel calls are not preempted.
No background scanner survives refusal and no inventory is cached between commands.
These limits never count state records. This mode does not impose unrelated checkout
link-count or readiness checks.

### State exclusion without enumerating records

The selected `itos-container` state root and the fixed
`<account home>/.local/state/itos-container` control-state root both reserve filesystem
subtrees. The latter uses the effective UID's account record, as the approval engine
does; neither `HOME` nor `XDG_STATE_HOME` moves it. Apply the following observation to
both roots with one checkout inventory and one shared deadline. This does not read
the coordination catalog or enumerate other enrolled locations. Observe their
mount mappings, not their contents. The following is an algorithm to implement and
prove, not a claim of an atomic kernel snapshot:

1. Pin the source, checkout and existing state root using the existing no-follow
   component walks. Read each relevant descriptor's device/inode with fstat and
   its mount ID using
   `statx(fd, "", AT_EMPTY_PATH | AT_SYMLINK_NOFOLLOW, STATX_MNT_ID)` before
   reading mountinfo, and its current absolute pathname from
   `/proc/self/fd/<fd>`. The mapping below rewalks that pathname without following
   symlinks and requires the same device, inode and mount ID. Do not strip a ` (deleted)` suffix and use
   what remains: an unlinked, unreachable or ambiguous descriptor path refuses.
   Close each temporary pathname rewalk's handles as soon as its mapping is
   validated or refused; retain the original source and boundary pins. Live
   rewalk handles grow with pathname depth, not the sum of all ancestor rewalks.
   Retain the source descriptor through observation and any later delivery read.
   Then acquire the first bounded mount table, retaining any error until the
   location check so source symlink/ancestor refusals keep their precedence.
   Re-read each held descriptor's mount ID after the table; refuse a change.
   Repeat the mount-ID recheck after the second table, including boundary pins.
2. The table is a complete `/proc/self/mountinfo` in a bounded buffer. For a descriptor
   with pathname `p`, select its row by **mount ID**, not longest pathname prefix.
   Require `p` to be the row's mountpoint or a component-descendant. Do not compare
   `st_dev` with mountinfo's device: subvolume/overlay getattr identities can differ
   from the superblock device. Continue comparing device/inode between held pins
   and no-follow pathname rewalks. Its filesystem coordinate is the row's decoded `root`
   followed by the relative components from `mountpoint` to `p`, keyed by device.
   A bind alias has the same coordinate even though its visible path differs.
   Apply this to source ancestors too. Mount sources such as `/dev/sda1`, filesystem
   type names alone and equal device numbers alone are not location evidence.
   Keep structurally valid rows with non-path roots, such as nsfs `net:[...]` or
   `mnt:[...]` and replaced bind sources ending in `//deleted`, as unprojectable.
   They supply no coordinate. An unrelated row does not invalidate inspection;
   a held source/ancestor or boundary mapped to it refuses as unavailable. A row
   at, below or covering either protected state path also refuses, including
   hidden covering mounts. Never discard the row or invent a coordinate for it.
   Retain each row's filesystem type for the warning described in the
   2026-11-26 amendment. Do not interpret mount options as
   backing-path evidence: neither overlay's lowerdir/upperdir strings nor a FUSE,
   NFS or 9p source supplies this contract's pinned coordinate proof. Known
   identity/location matches retain precedence. This extends checkout exclusion
   beyond identity comparisons without adding state enumeration or restoring
   descriptor/mount-row device equality.
3. The state exclusion set contains the state root's coordinate subtree, plus the
   coordinate subtree rooted at **every mountpoint at or below the pinned state's
   visible path**, using each such row's device and root. A file mount contributes
   its exact coordinate (treating it as a subtree is conservative: no real path can
   descend through a file). Include nested mounts, other devices and repeated bind
   roots; compare components, never string prefixes. Keep covered backing subtrees
   reserved too: an overmount does not make the underlying state a credential store.
   Project the state path through every covering mount row as well, including the
   parent of a mount covering the state root itself or an ancestor. This reserves
   hidden backing coordinates even when the held state descriptor sees another device.
   Thus outward state-descendant/file binds match the base subtree; an outside
   directory/file bound into state matches an added subtree. Nothing enumerates,
   stats or reads ordinary state descendants. An unreadable unrelated record
   directory has no bearing on this calculation. Before inventory, intersect this
   reservation with the validated checkout coordinate and every projectable mount
   subtree at or below checkout. Compare devices and component ancestry in both
   directions. A match, or a pinned root/ancestor identity match between the two
   boundaries, is `approval.state.path`; no checkout entries are visited. If the
   boundary evidence is incomplete, skip inventory and refuse the source under
   the existing diagnostic precedence. Check the shared deadline between subtree
   comparisons, and repeat the overlap check with the final table.
4. Take the second mount table after the checkout scan. Recheck source and boundary
   pins, pathname walks and mount
   IDs at the end. Build the coordinates/exclusion set independently from each
   table. Either observation locating a source/ancestor in the checkout or a
   reserved state subtree is a location refusal. Success requires both complete observations to exclude it
   and unchanged source/boundary mappings and identities. A changed relevant
   mapping, unavailable evidence or inconsistency is unavailable, with no retry
   loop or cached-safe fallback. Do not compare the whole tables byte for byte:
   unrelated mounts whose changes affect neither the source/boundary mappings nor
   either exclusion result do not refuse an otherwise valid source.
5. The observer never creates an initially absent managed root. Pin the
   nearest existing safe ancestor, reserve the missing path's projected subtree,
   and check the missing suffix again at the end. If another controller creates
   it, pin and validate it and compute its exclusion set in the final observation;
   accept only the same reserved coordinate, with no new source match. This normal
   first publication is not itself a failure. An existing root disappearing or
   changing identity, an unsafe newly created root or an unprojectable path refuses
   under the shared boundary diagnostics. No lock or state writer/index is added.

Read each mount table at most once per observation: at most 8 MiB, 16,384 rows and
65,535 bytes per line excluding the newline. Require EOF and a final complete line;
probe beyond inclusive bounds to distinguish a complete input from truncation.
Each decoded root/mountpoint is at most 4096 bytes and each descriptor pathname at
most 4095, the longest the kernel returns. A joined coordinate is at most 8191 by
construction: the decoded root is at most 4096, its separator is one byte, and the
relative visible suffix is at most 4094. The same bound holds for an absent root's
suffix, whose complete visible path is bounded to 4095, as is each boundary path
given to the mode. There is no independent coordinate-overflow input after those
path checks.
Cap each fdinfo at 64 KiB with EOF and require one valid mount ID. Reject malformed
rows, duplicate mount IDs, invalid/non-absolute mountpoints, missing descriptor rows
and missing observations. Non-path roots remain bounded, NUL-free and unprojectable
as described above. Keep the bounded fdinfo
mount ID as a consistency check against statx, never as its fallback. A missing
statx mask, unavailable statx call or unusable mount ID produces
`credential.mount_id` (exit 3), naming `STATX_MNT_ID` and advising a host kernel
that exposes it. Other inconsistent mapping evidence remains `credential.unavailable`. Oversize or
unavailable evidence yields `credential.unavailable`, never a shortened table.
Unknown optional mount fields and an empty mount-source field remain allowed.
Only the source field, after the separator and filesystem type, may be empty;
other empty fields and missing separators remain malformed. The limits are on topology, paths
and elapsed time, independent of the number of retained state entries. Work is
bounded by those limits and at most two grants, not another project's history.

The ordinary regular-file, owner, permissions, exactly-one-link, size and
duplicate-source checks still follow location. State aliases through a second hard
link need no namespace scan: the source's link count is not one, so they refuse as
`credential.links`. Recheck this metadata on the held descriptor before success.
A hard link found in the checkout scan keeps `credential.location` precedence;
state-only or outside-only additional links use `credential.links`. An alias that
passes all these checks has one filesystem name; bind mounts change its visible
route, not that name. Distinct sibling paths sharing a device remain admissible.

### Race argument and limits

Normal controllers publish new files by rename inside the reserved state subtrees
and remove old records. They do not change the state root, move an unrelated source
into state or mount a new filesystem over its ancestors. Such writes change neither
the subtree exclusion nor the outside source's identity/path/link count. No record
is enumerated, so a temporary entry disappearing cannot cause a false unavailable
result, and 100,001 or more retained entries cannot exhaust admission. Even a source
alias to a state file being renamed stays within the reserved subtree; if unlinked,
it fails the path/link checks. Bind exposure into a state descendant is in the
mount table even with one link and no shared root in the source's visible ancestry.
Cross-directory hard links fail the independent link-count check.

The two observations detect observed changes to the objects or mappings on which
success depends. They do **not** prove absence of a trusted host's transient
mount/rename/link operation between observations, or prevent changes after return.
The existing host-user/admin trust assumption remains; no global lock, privileged
namespace operation, mount helper, engine connection or continuous enforcement is
introduced. The controller uses its host mount namespace, as later native Docker
delivery requires. An inaccessible or incomplete view refuses, never falls back to
root-only comparison. The policy pin and the source observation each walk the
effective root's path without following links, and the pin stays held meanwhile;
their identities are not compared, so a trusted host renaming another directory
onto that path between the two walks is, like the changes above, not detected.
Slice-30 supersedes that accepted read-only gap: [decision 0029](0029-credential-approval.md)
requires the policy pin's device and inode to equal the observed checkout node at each
source observation, including credentials-only. Mismatch is `doctor.checkout.changed`
before consent and `approve.changed` after consent. Transient changes between observations
and later run-mount binding remain outside that comparison.

Approve/run must repeat this entire check at their specified
validation points and run must read the retained checked descriptor. Ordinary
credential admission and delivery remain gated until their own evidence exists.

### Kernel interface basis and library choice

The kernel documents mount IDs, filesystem roots and mountpoints in
[/proc mountinfo and fdinfo](https://www.kernel.org/doc/html/latest/filesystems/proc.html).
The coordinate and concurrency argument above is our design inferred from those
interfaces; those documents do not promise an atomic snapshot.

Select `github.com/moby/sys/mountinfo` **v0.7.2** for the implementing commit. Its
[reader API and escape handling](https://github.com/moby/sys/blob/mountinfo/v0.7.2/mountinfo/mountinfo_linux.go)
already parse the kernel format, avoiding a new mount-table parser. Pass the bounded
buffer to `GetMountsFromReader` without a filter that stops early, then validate
the required numeric/identity fields (the parser ignores some numeric errors).
Retain its [Apache-2.0 license](https://github.com/moby/sys/blob/mountinfo/v0.7.2/LICENSE)
and notices. This adds no service; the spec does not
edit go.mod. Use the existing pinned x/sys/unix and Go primitives for descriptors.
Linux-only calls live in call-only shims; OS remains a value in the decision logic.

## Shared implementation and evidence

The owning packages remain `internal/slices/doctor/{command,domain,port,inspection}`,
`internal/engine/policy` and `internal/engine/readiness`, with only `cmd` assembling
adapters. Policy validates the pure version-3 shape. Readiness owns source metadata,
checkout inventory, state projections and the shared validation contract; doctor renders
its results. Domain decisions receive raw metadata through ports. The disk adapter
owns procfs and filesystem I/O; no domain or port imports the mountinfo library.
Policy parsing continues to use the pinned YAML v4 parser.

The source-observation contract runs unchanged against its I/O-free fake and disk
adapter. Alias rows apply to **both** protected trees; other rows name their scope:

| Observation fixture | Required result |
| --- | --- |
| ext4, btrfs or xfs source/ancestor and relevant checkout/state rows | Accepted without a filesystem warning when all other source checks succeed. |
| Any other filesystem type on source/ancestor or at, below or covering checkout or either state root, in either observation | `credential.filesystem` warning with the mount point and type. Unrelated rows remain harmless. |
| Protected root bound outside | Location refusal by shared root identity. |
| Protected descendant directory bound outside | Location refusal although source ancestry contains neither protected root. |
| Single protected file bound outside | Location refusal with one link and no matching protected root ancestor. |
| Checkout backing directory or file covered by a host submount and bound outside | Location refusal by checkout coordinates in either observation, even when inventory sees no matching inode. |
| Outside directory or individual file bound into a protected descendant | Location refusal from checkout inventory or the state mount projection. |
| Distinct inode, same device and shared pathname prefix | Accepted when all other source checks succeed. |
| Subvolume-like st_dev differs from mountinfo at source and boundary pins | Accepted by stable statx mount IDs; descendant aliases still refuse. |
| Descriptor mount ID changes during the first mountinfo read | Unavailable even when both rows project to the same coordinate. |
| STATX_MNT_ID is unavailable | Dedicated mount-ID diagnostic, no fdinfo or device fallback. |
| Unreadable/disappearing checkout entry, unavailable identity or directory substitution | Unavailable refusal; never an incomplete-safe result. |
| Exact checkout entry/depth and state topology limits; limits exceeded or deadline reached | Accepted at inclusive limits when complete; unavailable on exhaustion. |
| Known alias plus unavailable checkout metadata | Location refusal for the alias; unavailable for an otherwise unmatched source. |
| Concurrent approval/intent/snapshot publication and session cleanup in another project | Distinct source accepted; state-descendant alias still refused; no state enumeration. |
| 100,001 retained state entries, including an unreadable unrelated directory | Distinct source accepted with zero state record visits; state-descendant alias still refused. |
| State-only hard link, including one created before the final source stat | Links refusal without scanning state. |
| Missing/malformed/truncated mount data, changed source mapping or boundary identity | Unavailable or existing boundary refusal; never root-only fallback. |
| Unrelated mount changes; absent state root created safely at its reserved coordinate | Accepted if both complete observations exclude the unchanged source. |
| Unrelated nsfs or deleted bind roots | Accepted; the rows remain unprojectable. |
| Unprojectable source/boundary row or row overlapping protected state | Unavailable; no coordinate is inferred. |
| Overlay/FUSE source or ancestor; row at, below or covering checkout or either state root | Dedicated filesystem refusal, even when the backing file and merged view have different device identities. |
| Unrelated overlay/FUSE row | Accepted when the source is otherwise independent. |
| NFS (`nfs`, `nfs4`) source or ancestor; row at, below or covering checkout or either state root | The same filesystem refusal, in either observation. |
| Protected subdirectory of an NFS export mounted a second time over the source's parent, both rows with root `/`; for checkout, its entry hidden under a host submount | Filesystem refusal; the same rows on ext4 name an independent file and are accepted. |
| Unrelated NFS or `nfsd` row | Accepted when the source is otherwise independent; relevant `nfsd` rows are refused by slice-30's allowlist. |
| 9p source or ancestor; row at, below or covering checkout or either state root | The same filesystem refusal, in either observation. |
| Protected subdirectory of a 9p export mounted a second time over the source's parent, the rows differing in device and both with root `/`; the checkout's own entry visible to inventory under the first device | Filesystem refusal; the same rows on ext4 are two devices, name an independent file and are accepted. |
| Unrelated 9p row | Accepted when the source is otherwise independent. |
| Selected state location that is absolute but not valid UTF-8 | `approval.state.location` before any filesystem call; valid multi-byte paths are accepted. |
| Descriptor pathname of exactly 4095 bytes under a 4096-byte mount root; one byte more | Accepted with its 8191-byte coordinate; unavailable at 4096. |
| Checkout, selected state or account state path of exactly 4095 bytes; one byte more | Accepted; at 4096 that boundary's own refusal before any filesystem call. |
| Real file whose path has exactly 4095 bytes, then 4096, with no seam replaced (disk adapter only) | The kernel's own bound: mapped at 4095, no descriptor evidence at 4096. |

Alias fixtures have safe owners/permissions, one-link nonempty regular files and no
symlink, so an unrelated refusal cannot satisfy them. Include file and directory mount
crossings and a descendant on a different device. Adapter-local observation seams supply
privileged metadata; no test mounts host paths or introduces a production environment
override. These are observation-contract tests, not native bind-mount evidence.

ID-CREDENTIALS-29 exercises the real validator and doctor presentation through a
test-only command assembly with raw in-memory topology, as the manifest contract
scenarios do. Its positive control accepts distinct identities before its alias refusal.
The fixtures cannot supply a precomputed credential decision. ID-CREDENTIALS-30 keeps
the product CLI's unreadable-checkout refusal; 35 accepts unreadable unrelated state.
31 observes source, checkout and mount-table calls separately, requiring none with no
grants. New 32/33 pair concurrent writes and retained history with state-alias refusals;
34 exercises complete topology and race evidence. Their fixture schedules and lazy
history live in the feature comments and shared fake/disk observation contract. No
test needs a host mount or engine. The data-access observer and synthetic-marker
cases still require inspection to read no source contents. Privileged native mount
evidence remains CI-only downstream work, not a claim of these simulated contracts.

ID-CREDENTIALS-51 supplies synthetic checkout, selected-state, fixed-account-state,
source and descendant overlay/FUSE rows through the command boundary. Its backing
file and merged view share an inode but have different devices. The shared fake/disk
contract also covers hidden covering rows, either observation alone, source ancestors,
absent state, unrelated siblings and known-match precedence. No local native mount
or engine is used. Credential admission stays gated until its required evidence passes.

The credential scenarios are implemented with synthetic fake/disk and CLI evidence.
The initial specification supplied no executed-red result; implementation and review
regressions supply assertion-failing then passing runs. Native bind-mount proof remains
downstream CI work. The neighboring policy,
parsing, manifest, doctor, approval, run and control-state scenarios remain relevant;
slice-25 supplies version 2 and the manifest-policy/recorder steps this spec consumes.

The q-57 regressions were committed pending in `e5eff2a` and run with `@wip`
removed before implementation. ID-CREDENTIALS-43 refused the subvolume-like source
with exit 3 instead of accepting it; 44 accepted a changed mount ID instead of
refusing; 45 returned the generic unavailable rule instead of `credential.mount_id`.
All three now pass their behavior assertions. The shared fake/disk contract also
covers subvolume-like protected aliases, missing mount IDs before the first table,
after the final table and during pathname rewalk, and changed source/checkout/state
mount IDs. Native
statx tests cover the field mask, syscall failure and disagreement with fdinfo.
ID-CREDENTIALS-34's device-mismatch refusal row is superseded by 43 under q-57;
its other incomplete-evidence refusals remain. These fixtures are not native btrfs
mount or real-engine evidence; those runtime claims still require CI evidence.

The follow-up review regressions were committed pending in `90b129d` and run
with `@wip` removed before the fix. All nine examples failed at behavior assertions:
ID-CREDENTIALS-46 returned unavailable for each unrelated namespace/deleted mount;
47 accepted a checkout nested in either state tree; 48 rejected four absolute
checkout spellings as non-absolute. All nine now pass. The shared fake/disk contract
also refuses unprojectable source/ancestor/checkout/state mappings and mountpoints
at, below or covering state, while accepting unrelated sibling mountpoints. No
native mount or engine is needed for these topology observations.

The final-round resource/parser regressions were committed pending in `2185886`.
With `@wip` removed, ID-CREDENTIALS-49 and 50 both failed at their exit-0 assertion
with `credential.unavailable` and exit 3. The fixes accept a source with 30 extra
ancestors under a 1,024-handle limit and an unrelated mount with an empty source.
The shared fake/disk contract additionally accepts two deep sources under 128
handles, verifies handle release after success and refusal, and retains malformed
field refusals. These observations need no privileged mount or real engine.

The stacking-filesystem regression was committed pending in `0ad35d5`. With
`@wip` removed before the fix, all 12 ID-CREDENTIALS-51 examples failed at the
source-problem assertion: inspection returned `ok: true`, no problems and exit 0.
After the fix, all 12 pass with `credential.filesystem` and exit 3. The shared
fake/disk contract also passes its covering/descendant, first/final observation,
absent-state, source-ancestor and unrelated-mount controls. The q-57 subvolume and
changed-mount-ID regressions remain required. No native stacking mount or engine
was run locally; changed-code proof and native scenarios remain CI-owned.

The boundary/FUSE review regressions were committed pending in `e2c5a98`. With
`@wip` removed, all 32 examples failed at behavior assertions: ID-CREDENTIALS-52's
10 alias layouts returned a source error after inventory instead of
`approval.state.path`; 53's four missing-evidence layouts returned
`credential.filesystem`; and 54's 18 bare/subtyped FUSE layouts succeeded instead
of refusing. All 32 now pass, together with the full 225-example credential
selection. ID-CREDENTIALS-51 retains its original overlay/fuse.* coverage; 54
extends that same contract to `fuse`, `fuseblk` and `fuseblk.ntfs`.
The shared fake/disk contract also covers absent and covered state, independent
sibling/device controls, and no traversal on boundary refusal. The fake now returns
empty failed descriptors like the disk adapter. These runs used synthetic
observations, no privileged mounts or native engine. Fresh code proof remains CI-owned.

The covered-checkout regression was committed pending in `033781a`. With `@wip`
removed before the fix, all six ID-CREDENTIALS-55 examples failed at the exact
source-problem assertion. Stable covered directory/file aliases were accepted;
first-only and final-only matches returned `credential.unavailable` instead of
`credential.location`. All six now pass. The shared fake/disk contract also passes
ancestor-only aliases, projected checkout roots, subvolume identities and safe
sibling/device controls. Targeted readiness packages pass under the race detector.
These fixtures supply raw observations without native mounts; native-engine
evidence and fresh changed-code proof remain CI-owned.

The NFS and state-encoding regressions were committed pending in `6957680`. With
`@wip` removed before the fix, all eight examples failed at their behavior
assertions. ID-CREDENTIALS-59's two selections exited 0 with `ok: true` instead of
`approval.state.location`. ID-CREDENTIALS-60's six export layouts returned
`ok: true`, no problems and exit 0 instead of `credential.filesystem`. All eight
now pass, with ID-CREDENTIALS-47 and 51 to 55 run beside them. In the shared
fake/disk contract, the 60 NFS mount-matrix rows and six export-subdirectory rows
failed against each implementation before the fix and pass after it; the `nfsd`
and ext4 controls passed throughout. No NFS export was mounted: these are
synthetic observations, and the kernel behavior rests on its source. The code
proof at `8e5088e` also left one change alive in the mount mapping, a failed stat
that still reported the pinned identity; `8930ebe` pins that refusal. Fresh code
proof remains CI-owned.

The 9p regression was committed pending in `5e6c32a`. With `@wip` removed before
the fix, all three ID-CREDENTIALS-61 examples failed at the source-problem
assertion: inspection returned `ok: true`, no problems and exit 0 instead of
`credential.filesystem`. All three now pass. In the shared fake/disk contract, the
30 9p mount-matrix rows and three second-mount rows failed against each
implementation before the fix and pass after it; the ext4 controls passed
throughout. The domain's own tests hold the same rows, and a control in which the
checkout's entry carries the source's device is refused as a known location, so
inventory does reach that entry. No 9p export was mounted: these are synthetic
observations, and the kernel behavior rests on its source. The code proof at
`2ac05a4` left one change alive in the disk adapter, a nonzero mount ID returned
beside a refused fdinfo parse; `5cdeabb` pins it. Fresh code proof remains CI-owned.

The path-bound regression was committed pending in `b6e365c`. With `@wip` removed
before the fix, each of ID-CREDENTIALS-62's three examples passed its 4095-byte
half and failed at the problem assertion for 4096 bytes, with
`credential.unavailable` and exit 3 instead of `policy.credential_source`,
`doctor.checkout.root` or `approval.state.location`. ID-CREDENTIALS-08, live at
4096 and 4097 bytes, was changed by the fix to 4095 and 4096; run that way before
the fix, both examples failed at the refusal of 4096 bytes, which exited 0. All
five examples pass now, and the fix text names 4095 bytes. In the shared fake/disk
contract the 4096-byte descriptor row and the three 4096-byte boundary rows failed
against each implementation before the fix and pass after it. These fixtures are
real files on the host's kernel, tmpfs here, with nothing mounted and no seam
replaced in the scenario or in the disk adapter's native test; that test passed
before the fix too, because the kernel refuses 4096 bytes itself. An overlong root
or state location kept its shared message, which named absoluteness and encoding
but not length. Slice-30 supersedes that diagnostic note: both message and fix now name
the boundary and 4095-byte limit, with ordinary doctor/approve lexical checks before
source observation, including no-grant policies (decision 0029). `4620db6` pins the survivor the code proof at `1ee1e7a` left in the
identity comparison of protected roots. Fresh code proof remains CI-owned.
