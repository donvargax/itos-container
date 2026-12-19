# Working rules

Read [docs/charter.md](docs/charter.md) first: it selects what may be built from the binding
[pilot contract](docs/plans/container-pilot.md). Then read [PLAN.md](PLAN.md), including its
[milestone limits](PLAN.md#milestone-limits). Those authorities bound this project's planned
`itos container` extension and offline owned-run milestone. The inherited counting CLI works;
container commands and isolation are not implemented yet.

[docs/decisions/STANDING.md](docs/decisions/STANDING.md) is the standing-decisions record: one
short page of this project's settled calls. Read it whole before drafting or deciding; a
proposal that contradicts a line goes back unless it names a new fact.

Order of the sandbox path (the person, 2026-12-08): slice-97, then slice-98, then the rest of
Claude Code running in itos-container; then Codex in it (slice-109); then the rest of the work.
A caller that runs each command in a fresh clone names the project with `--project`
(slice-102), and a caller's session home is mounted with slice-108's `--mount` for resume.
STANDING.md and the charter hold the detail.

The person's session coordinates with `itos go`. Follow the assigned brief and role; read
`itos guide work` and `itos guide commit` before working and committing. Implement directly,
without subagents. Read the registry with `itos work`; respect its ownership and never edit
owners or statuses by hand. Leave coordinator-owned lifecycle actions to the loop; a drafter
does not take an item. Report gaps and follow-up ideas with why they matter to the coordinator.

## Changes and commits

- Specify behavior before building it. Features and fixes follow black-box scenarios. Commit
  their step definitions red first in a test commit while scenarios remain `@wip`. Run
  non-engine scenarios locally with `@wip` temporarily removed. Record real-engine red in CI,
  either at a stop after the step commit or at landing on the published red commit before
  the fix commit is published. Each scenario must fail at its behavior assertion on the
  tree without the implementation and pass after implementation.
  Undefined steps are not evidence. Never add unspecified behavior or bend scenarios to code.
- Existing behavior only: a `test` commit may add live scenarios named in `Scenarios:`, with no
  product path; `refactor` retires with `Retires: <ID> <why>` (ADR-0048).
- Foundation and other non-behavior work name a ledger task and its checks. Decide each
  commit's type and paths before editing.
- Commit with `itos commit -F <file>`, never `git commit`. Bodies explain what changed and why;
  no body line starts with a word and a colon, or with `with #,`.
- Read `git status --short` before staging; stage only explicit file paths, never a whole folder,
  `.`, or with `git add -A` or `-u`.
- Never bypass hooks, force-push or rewrite published history. Never pipe a commit or push.
  Agents commit; only the coordinating loop pushes, marks pull requests ready and closes items.
- Gates run through their configured hooks and CI, not manually before committing. Fix a valid
  check's failure in the work, not by weakening the check; stop on a wrong gate.

## Code and isolation boundaries

- Each command is a vertical slice under `internal/slices/<command>/`, laid out as
  `internal/slices/count`: command, domain, port and named adapter siblings. Shared behaviour
  lives under `internal/engine/<name>/` with domain, port and adapter siblings, never a slice
  importing another. Read `docs/architecture.md`, "Slices", before adding a package.
- Keep handlers thin and I/O behind ports, including process/network/filesystem access. Domains
  and ports use the reviewed exact-package allowlist in `.golangci.yml` (time for contract types);
  additions need a reviewed rule and fixture. Porttest fakes do no I/O. Adapters may
  import their own domain and port. Only cmd assembles adapters. The generic UI imports no
  project package; cmd supplies each slice's classifier. Import arrows apply to tests too.
- Use port/porttest fakes, never mocks; run the shared contract against each fake and adapter.
  Test support never enters production. Static depguard and the go-list architecture checker
  hold new names by default deny. Never suppress depguard. Enforcement-input changes run the
  compile-first fixtures; ordinary code changes run only the cheap structural check.
  Import no testdata, underscore- or dot-prefixed package; domains/ports have no ignored Go files.
- Look for a maintained library before building what one likely solves; settle the choice and
  reason in the spec and pin its version. The count example uses Go's standard-library
  whitespace tokenization, not a custom word parser; preserve its Files port and in-memory fake.
- Code differing by OS takes the OS as a value. Build tags hold only a call unavailable on one
  OS, with no mutation site; never branch on runtime.GOOS inside logic.
- The additive counting property uses newline-terminated pieces. Arbitrary concatenation can
  join words and is not additive.
- The domain reaches the container engine through a port. Domain tests use an engine fake;
  real-engine scenarios run in CI. The sandboxed workload never receives the Docker socket.
  Agents on the host may drive the host's Docker, including real-engine scenarios scoped to
  the change.
- Assume hostile checkout code and tool execution. Hooks and these instructions are workflow
  safeguards, not isolation. Claim container-host support only with passing runtime evidence;
  inherited Go checks and releases do not supply it. Follow the charter's scope and stop for
  open security decisions rather than inventing protections.
- No credentials in answers, files, fixtures or logs. Go vulnerability checks are not credential
  scans. Never weaken gates or scenarios to obtain a pass.
- Preserve the counting example and existing checks. This project is AGPL-3.0 licensed with
  attribution to donvargax; see [LICENSE](LICENSE) and [CONTRIBUTORS.md](CONTRIBUTORS.md).
  The owner authorized copied infrastructure from [itos](https://github.com/donvargax/itos) and
  [itos-template](https://github.com/donvargax/itos-template) under AGPL-3.0 here. Preserve original
  projects' and dependencies' licenses and notices; that permission does not relicense them.

## Finishing

CI alone judges fresh changed-code proof with the pinned itos-cc: up to ten mutation sites
across changed functions, plus measured coverage of added or changed lines, including functions
without mutation sites. `proof.code` supplies the command; core itos supplies the judged range's
`{base}` for both `--since` and `--seed`. The same base and eligible sites give the same draw;
changing the candidate set can change it. This sampled proof is not a full foundation baseline.
Agents make no local mutation run and commit no generated mutation or coverage evidence;
`.metrics/mutate/` and `.metrics/coverage/` are ignored and must not be restored into CI.
Surviving mutants are reported, never failed
(decisions.md:275). Cover uncovered changed lines with tests; uncovered code needs tests, never
exceptions. Never redraw to escape a failure.
Never reshape code merely to remove mutation sites or
hand-edit evidence. Documentation-only work touches no `proof.code` path and fabricates no
mutation results.

Tests never ask the person for terminal approval, and no brief or completion criterion requires a
person-approved local smoke run. Live test evidence comes from CI: the Headless Claude Code E2E
workflow (`.github/workflows/e2e-claude.yml`) or another CI job that approves the test checkout in
CI. Terminal-only approval stays for real workloads.

Report commits, checks, behavior scenarios' failing-then-passing evidence when applicable, and
remaining gaps. Stop after committing: the loop owns push, CI watching and closure. It closes
an item only after the actual pushed head is green and required proof passes. Preserve the generated
rules block below unchanged.

<!-- itos:begin -->

## itos

Stage only your own files, by explicit path: untracked files you did not make are someone else's work in progress.

<!-- itos:end -->
