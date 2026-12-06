---
status: accepted
date: 2026-12-06
---

# The hard-link checkout scan has no hard ceiling

## Context and Problem Statement

Should the hard-link checkout scan stop at a hard limit?

Asked after slice-76's review repair. Its repair added ceilings that no scenario specifies, in answer to a P3 automated review finding that a filesystem-sized checkout can keep ordinary doctor or approve scanning for as long as it likes. No threat model the person approved names that guard, and the person's 2026-12-02 call accepts no new guard before lock-down.

## Considered Options

- Keep refusing at 1,000,000 entries, depth 256 or 60 seconds, as doctor.checkout.unavailable (exit 3).
- No hard limit.

## Decision Outcome

No hard limit. The scan goes on until it ends, however many entries, however deep and however long. Only the soft caps' single warning, checkout.scan-cap, reports a large tree, as decision 0013 and docs/CLI.md specify. Everything else stays: batches of at most 128 entries, every directory pinned and identity-checked, no symlink followed, the .git/objects link-count skip, and refusals for a multiply linked file anywhere, an unreadable directory (doctor.checkout.unavailable) and a replaced one (doctor.checkout.changed). A failed recheck after engine inspection is doctor.checkout.changed again.

### Consequences

An ordinary doctor or approve on a very large checkout keeps scanning until it ends or the person interrupts it. That is the accepted limit. Run's ten-second limit on each finite call (decision 0017) is unchanged, so a run scan slower than that still ends the run. A hard scan limit is left as an open decision for the person at lock-down.

The same P3 finding was raised again on the pull request that lands this record, against ordinary doctor and approve. It is answered here and the decision stands. Restoring a refusal or adding a cancellable budget is a new guard, and the person's 2026-12-02 call (docs/decisions/STANDING.md) accepts none before lock-down.

The two paragraphs at the end of decision 0013, on hard ceilings and on a recheck that reaches one, are replaced by one sentence that links this record. The checkout port no longer reports whether a scan was stopped, and the readiness domain no longer turns a failed recheck into doctor.checkout.unavailable.

## More Information

Amends ADR-0013.
