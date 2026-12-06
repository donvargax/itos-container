# Refuse shared checkout file inodes

Slice-20 extends arc42's **Building-block view** readiness responsibility and
**Runtime view** launch prerequisites. Root and Git directory identity alone
cannot establish the checkout-only mount boundary: a regular file may share its
inode with an unmounted source repository. Read-only permissions do not prevent
the owning UID from changing the mode and overwriting that shared inode.

The shared readiness checkout port now requires exactly one filesystem link for
every regular file recursively below its pinned root, including Git objects,
hidden files, ignored files and untracked files. Directory link counts do not
participate. The disk adapter enumerates pinned directories and observes file
metadata without opening file contents or following symlinks. Unavailable
enumeration or link metadata refuses. Existing root, Git and selected-input
symlink rules remain in force. Go's existing filesystem APIs supply traversal
and native metadata; no new dependency or Git process is needed.

The review of slice-20 also bounds the traversal itself: a hostile checkout must
not force the trusted controller to materialize an arbitrarily large directory
or retain an arbitrarily deep stack of handles. Read at most 128 entries per
batch, count all entries against one 100,000-entry allowance per scan, and admit
directories only through depth 64 (checkout root is depth zero). A single
10-second monotonic deadline spans each scan, including all descendants. These
fixed ceilings bound admission work; they are not checkout-controlled settings.
Every recheck starts a fresh bounded scan and never reuses a partial result.

Exhaustion uses the existing unavailable observation: initial inspection reports
`doctor.checkout.unavailable`, exit 3, before engine access or state publication;
revalidation retains its changed/ownership refusal. Deadline checks occur between
synchronous filesystem operations and do not preempt a blocked kernel call.
No scanner goroutine survives refusal. The standard library supplies batching
and monotonic time, without another dependency. HARDLINK-10/11 cover public
refusal and rechecks; adapter tests exercise boundaries and simulated elapsed
time around real filesystem operations without scheduler sleeps.

Multiple links refuse conservatively even when both known names are inside the
checkout. The product never copies, unlinks, chmods or chowns to repair the layout.
The safe diagnostic subject is the checkout root, with guidance to prepare an
independent checkout. File-only doctor modes retain their narrower scope.

Admission is fresh for every invocation, after engine inspection, after consent
and at the existing create/start validation boundaries. An independent copy does
not change the approval fingerprint: file bytes and link counts are not settings.
Late refusal still cleans the owned worker using protected authority. Decision
0012 remains binding: mutable checkout contents and new worker-created internal
hard links cannot veto cleanup or recovery.

This relies on the pilot's trusted host and sole checkout mount. It adds no
continuous monitor for trusted host edits during execution. Overlapping workers
and binding the actual mount source to the validated inode remain slice-16 and
slice-17 responsibilities. The local fake/HTTP scenarios establish refusal and
cleanup behavior; HARDLINK-09's native write probe supplies runtime evidence only
in guarded CI, with failed red evidence at the test commit and ordinary green
evidence at the final pushed head.

## Narrowed by slice-67

Decided by the person on 2026-12-01 (the queue audit and the "Slice-67 threat
model" and "Slice-67 accepted risks" in [the charter](../charter.md)); specified
by HARDLINK-12 to 15 in [hardlinks.feature](../../features/hardlinks.feature),
implemented by slice-67. Git's object files are read-only, content-addressed and
hard-linked by local clones, so the one-link rule refused the person's main
checkout, with 19,206 multiply linked files under `.git/objects`.

A regular file now skips the one-link check only when the scan reaches it by its
own descent from the pinned root through a directory entry named exactly `.git`
at depth 1 and then one named exactly `objects` at depth 2. Every other regular
file keeps exactly one link: the rest of `.git` (HEAD, config, packed-refs, refs,
hooks, info, `modules/*/objects`), a nested repository's `.git/objects`, any other
`objects` directory, and host tools' shared stores such as pnpm's. A name match at
any depth would let a link a host tool made slip through.

Only the link-count decision is skipped. Inside `.git/objects` the scan still pins
and descends every directory, counts entries against the same budgets and
deadline, follows no symlink and refuses an unreadable subtree. The Git-layout
check still runs first, so `.git` symlinks and files, `commondir` and both
alternates files refuse before any scan. Initial inspection and every recheck
apply the same rule. Problem names, exit codes and text are unchanged.

Accepted for now: the workload can chmod and rewrite a loose object or pack file
another clone shares, corrupting it or changing what it reads, possibly unnoticed
until `git fsck` (`git clone --no-hardlinks` or `git repack -a -d` breaks the
sharing). Two workers on clones that share objects are both admitted. Hard links a
worker makes inside `.git/objects` no longer refuse the next run. Submodule stores
under `.git/modules/*/objects` still refuse. Whether the rule should stay at all
is parked as p2-revisit-hard-link-rule.

## Caps warn since slice-76

Decided by the person ("Refusal review, accepted 2026-12-02" in
[the charter](../charter.md) and the soft-caps line in
[STANDING.md](STANDING.md)); specified by HARDLINK-16 to 18 in
[hardlinks.feature](../../features/hardlinks.feature), implemented by slice-76.
A checkout with `node_modules` can pass 100,000 entries, and refusing it did not
make the person safer. The slice-20 paragraph on bounded traversal and slice-67's
"counts entries against the same budgets and deadline" therefore change as
follows; the rest of this decision stands.

The 100,000-entry, depth-64 and 10-second values and their check points are
unchanged, but passing one no longer refuses. The scan goes on to the end with the
same rules: batches of at most 128 entries, every directory pinned and
identity-checked, no symlink followed, and still a refusal for a multiply linked
file anywhere (the part past a cap included), an unreadable directory
(`doctor.checkout.unavailable`, exit 3) and a replaced one
(`doctor.checkout.changed`). No scan is pruned and no partial scan is accepted.
Initial inspection and every recheck (after engine inspection, at registration,
at intent publication and at create and start) never refuse for a cap. The
credential scan's own use of these limits is unchanged.

The checkout port keeps the caps its full scans passed since the last pin, as a
union, and clears them at each pin. The readiness result carries that record and
doctor, approve and run print one stderr warning for it
(`checkout.scan-cap`, in [CLI.md](../CLI.md)). Nothing else changes: the
fingerprint, approvals, JSON envelopes and exit codes are as before. Run's ten-second
limit on each finite call (decision 0017) is unchanged, so a run scan slower than
that still ends the run.

Hard ceilings. The caps warn, but the scan is not unbounded: it refuses as
`doctor.checkout.unavailable` (exit 3) at ten times the entry cap (1,000,000
entries), four times the depth cap (depth 256) or six times the time cap (60
seconds), so a filesystem-sized tree cannot hold the controller for ever. A scan
that reaches one is refused whole, never accepted partial.

A recheck that reaches a hard ceiling is refused the same way, as
`doctor.checkout.unavailable`, not `doctor.checkout.changed`: the checkout is
too large to confirm, not shown to have been replaced.
