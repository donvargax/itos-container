---
status: accepted
date: 2026-12-04
---

# A credential source may start with ~/

## Context and Problem Statement

Decision 0025 made a credential `source` a "literal absolute host path", so a committed policy had to hold `/home/<name>/`. The owner's refusal review of 2026-12-02 (`docs/charter.md`, "Refusal review, accepted 2026-12-02") lists that refusal as a show-in-review change: it drops a refusal and adds no guard.

## Decision Outcome

A written source is the literal absolute path of decision 0025, or exactly the two characters `~/` followed by a relative path whose components obey the same literal rules. `~` alone, `~/` alone, `~name/` and text before the `~` stay `policy.credential_source`. A `~` or `$` after the leading `~/` is a filename character. The written text keeps the 4095 UTF-8 byte limit, `~/` included.

The commands that observe sources replace `~/` with the effective user's account home and one `/`, using the lookup that already supplies the fixed account control state. `HOME` and the XDG variables are never read for it. The replacement is text only; nothing is cleaned or resolved. It happens after the shared boundary checks and the account lookup, before the overlap check and any walk. A failed lookup is the boundary refusal `approval.state.unavailable` (3) whether or not a source uses `~/`.

The expanded path has the same inclusive bound of 4095 UTF-8 bytes. A longer one is that source's first failure, `credential.path` (exit 2) at `/credentials/<index>/source`, and it is not walked.

After expansion every grant a command shows, compares or records carries the expanded path: credentials-only output, ordinary doctor, approve's review and record, the fingerprint, run's admission and the frozen snapshot. Only the file-only `--policy-only` output shows `~/`. Approval therefore binds the expanded path, and rewriting an approved absolute source as `~/` naming the same file is no change. The same `~/` under another account home is another path.

The stored-grant grammar `policydomain.ValidCredentialPath` stays absolute-only, so an approval record or session snapshot holding `~/` remains `approval.state.invalid`.

### Consequences

This amends the "literal absolute host path" line of decision 0025 and the credential-requests row of `docs/architecture/arc42.md`. It adds no dependency and no guard. `docs/schemas/itos-container-v3.schema.json` allows the leading `~/`; no check reads the schema yet, so that change is reviewed, not tested.
