# Standing decisions

The settled calls in force in this repository, one line each, newest wins. Read this whole
page before drafting or deciding. A design, brief or proposal that contradicts a line goes
back unless it names a new fact; then it goes to the person as a reopening, with that fact.
Superseded calls are left out; the records keep that history. A line's source is its
`path:line`; read the record there for the detail. A call the person made outranks one a
coordinator made. A change to a line is the person's, and it replaces the line.

## The person's calls

- Open network for the existing providers: harness runs on Anthropic and OpenAI, which hold
  the person's token, may reach any host, private addresses and the person's own network
  included: "open network mode is fine for existing providers ... We lock down later". Free
  or untrusted providers keep the exact allowlist. Allowlists can name per-ecosystem presets,
  and a run prints the hosts it blocked. Port 443 only, for now. 2026-12-02. `docs/charter.md`,
  "Open network for the existing providers, 2026-12-02".
- Refusal review accepted: "Accept all but devcontainer support to begin with may not be that
  important IMO, it is needed but other features have higher priority". Its drops and
  show-in-review changes are items that need no threat model; kept refusals with no named
  attack stay for now, and every refusal logs one host-side line. The approval identity drops
  the device number; the product repairs its own state catalog when no session is unfinished.
  2026-12-02. `docs/charter.md`, "Refusal review, accepted 2026-12-02".
- Built on the devcontainer CLI: "Sure go for it". The CLI does the container work, and every
  devcontainer.json key and feature is supported, none refused. itos-container keeps only
  approval of exact settings, the egress allowlist and proxy, credential delivery per provider
  and the itos git shim. The merged configuration joins the approval fingerprint, the only new
  guard. Docker only for now. 2026-12-04. `docs/charter.md`, "Built on the devcontainer CLI,
  2026-12-04".
- The devcontainer CLI spike reported and steps 3 and 4 are approved: "Go". The freeze on new
  specs for what the CLI replaces is over. Step 3: the fingerprint takes the merged configuration
  (`${localEnv}` unresolved), the image ID, feature digests and local feature folders, with a
  terminal yes or a needs-approval exit. Step 4: `itos container run` on the CLI, and the engine
  code it replaces deleted with no flag. slice-36, 89, 91, 93, 94, 95, bug-20 and bug-21 are
  dropped; slice-92 folds into step 3; slice-70 and slice-88 move into step 4; the rest land.
  2026-12-04. `docs/charter.md`, "The devcontainer CLI spike reported; steps 3 and 4 approved,
  2026-12-04".
- A clone is approved through the project its caller names: "ok agreed on all 4". `run`,
  `approve` and `doctor` take `--project <main clone>`; the approval record stays keyed by the
  main clone, and the fingerprint holds nothing that is a clone's own location. One approval
  scenario runs the real devcontainer CLI, not the fake. slice-102 builds it. 2026-12-08.
  `docs/charter.md`, "A clone is approved through the project its caller names, 2026-12-08".
- A caller's session home, the run's checkout and its temporary directory are mounted with
  slice-108's `--mount`, and `CLAUDE_CONFIG_DIR` is passed with `--env`, so a session resumes in
  the container; nothing is kept after the run, and itos-container needs nothing new for it:
  "ok agreed on all 4". 2026-12-08. `docs/charter.md`, "A caller's session home is mounted for
  resume, 2026-12-08".
- Codex comes next after Claude Code: slice-97, then slice-98, then the rest of Claude Code in
  itos-container, then Codex in itos-container (slice-109), then the rest of the work. Codex's
  login is a private host login directory bound read-write, never `~/.codex`, with the
  container's own `CODEX_HOME` linking `auth.json`. 2026-12-08 and 2026-12-04.
  `docs/charter.md`, "Codex comes next after Claude Code, 2026-12-08".
- `devcontainer up` alone may take 600 seconds, then the run ends with exit 75
  `run.startup-timeout`; every other finite call keeps its ten-second cap. This replaces the
  startup line below for `up` only. 2026-12-08. `docs/charter.md`, "`devcontainer up` gets 600
  seconds, 2026-12-08".
- Proof of concept first: "every project starts without any security work in place, as a
  PoC, and once we have something working we start the lock down". Lock-down starts only once
  the product works end to end, for its real use, on the person's machine; until then no new
  guard, check, lock-down or sandbox is briefed or accepted. For itos-container, basic
  isolation is what has to work. 2026-12-02. `tasks/phase-1.yaml`, T-110.
- A threat model is needed only when a guard is added: "why do we need a threat model for
  something that doesn't even apply…". Work that adds no guard needs none, and drafters do
  not ask for one. 2026-12-02. `tasks/phase-1.yaml`, T-110.
- Measure first, lock down later. Threat models start from a cheap baseline: one container
  per project, running as non-root with all capabilities dropped, no path back to the
  person's own network (except open-network runs on the existing providers, 2026-12-02),
  open outbound internet, and GitHub tokens scoped to one repository
  with an expiry. The baseline is an upper bound, not a floor: fewer guards are fine, and
  guards already built stay for now. A heavier guard, such as an approved-names egress list,
  a credential broker, gVisor or Landlock, comes only after measurements show the baseline
  falls short, and only with a threat model the person approved that names the attack it
  stops. No security work starts without that approval. 2026-12-01.
  `tasks/work-items.yaml:1602`
- Queue audit: unbuilt guards with no approved threat model are deferred (late host sockets,
  control state through a mount, Codex seeding refusals, extra egress hardening, lint-evasion
  gates); Landlock and gVisor wait for measurements. Built guards stay unless they block
  benign work, cost real time or are wrong: the checkout-alias credential refusals go, and
  the linked-worktree refusal stays. 2026-12-01. `docs/charter.md`, "Queue audit, approved
  2026-12-01". The hard-link rule's part of it is replaced by the hard-link call below.
- The checkout hard-link scan is off by default: no command scans the checkout for shared
  inodes, and doctor and run each print one line saying the check is off. One per-project
  or per-run setting turns it on; then doctor, approve and run scan and refuse a shared
  inode as before. The product knows nothing about providers for this: whoever launches a
  run on an untrusted provider turns it on. It replaces slice-67's refuse-by-default; every
  pnpm-installed checkout was refused. "yes let's do it, I want to get runs on itos
  container happening sooner rather than later, that's why copy mode should come after".
  2026-12-07. `tasks/work-items.yaml:3785`
- Workspace copy mode is the default for agent runs, right after slice-65: a git bundle in,
  new commits back as a bundle imported into a review ref, GitHub on the host. The live mount
  stays for interactive use. 2026-12-01. `docs/charter.md`, "Workspace copy mode threat model,
  approved 2026-12-01".
- Go build caches by provider: approved providers, listed in itos-container's configuration,
  share the host's GOCACHE and GOMODCACHE read-write; any other provider is risky and gets a
  per-project GOCACHE volume of its own and a go.sum-limited module cache, never the host's.
  It replaces copy mode's 2026-12-01 cache rules. 2026-12-09. `docs/charter.md`, "Go build
  caches by provider, approved 2026-12-09".
- Local sandboxes share the host's own harness login files, refreshed in place. Separate
  logins, API keys and credential brokering are for remote sandboxes only; invent no threat
  model for the local case. 2026-11-20. `docs/charter.md:143`
- Codex uses the ChatGPT subscription, not an API key. 2026-11-20. `docs/charter.md:148`
- OpenCode 2.2.1 receives the one approved OpenCode Go key through its provider-key input.
  The host retains its SQLite login store and sessions. The run record and status show the
  provider name only. 2026-11-26. `docs/decisions/0043-deliver-one-approved-opencode-go-key-to-opencode-2-2-1.md`
- Container runs may use real credentials, one form per provider: a long-lived subscription
  token where the provider issues one, else its auth file mounted, shared with the host and
  refreshed in place. Claude gets a `claude setup-token` token, read from
  `CLAUDE_CODE_OAUTH_TOKEN`, as slice-31's approved token. Codex, with no subscription token,
  gets the host's Codex home mounted read-write as a directory, with the worker's `auth.json`
  a symlink into it. itos-container is told which credential each harness gets. 2026-11-23.
  `docs/decisions/0035-real-credentials-for-container-runs-a-subscription-token-where-the-provider-issues-one-else-its-auth-file-shared.md:22`
- Credential sources are files, one secret per file, mode 0600, in a 0700 directory, until a
  credentials-manager integration exists; nothing waits on it. 2026-11-23.
  `docs/decisions/0035-real-credentials-for-container-runs-a-subscription-token-where-the-provider-issues-one-else-its-auth-file-shared.md:22`
- The Codex grant binds the mounted directory's and its lock's device and inode; a changed
  identity at the same path needs the person's consent again. This reopens 0029's rotation
  and no-inode lines for the Codex home only. 2026-11-21.
  `docs/decisions/0033-codex-home-identity-and-masks.md:15`
- Inside the read-write Codex home mount, `config.toml` and `AGENTS.md` are read-only binds,
  `sessions/` and the history files sit behind empty tmpfs, and `auth.json` and its lock stay
  writable. A run notes an unknown file there as a finding, not a stop. A CI scenario proves
  the refresh through the symlink with those masks. 2026-11-21.
  `docs/decisions/0033-codex-home-identity-and-masks.md:35`,
  `docs/decisions/0033-codex-home-identity-and-masks.md:51`
- GitHub credentials stay on the host, and the host pushes and lands. A worker holds no
  GitHub token and no SSH key: an empty `gh` configuration and no SSH agent. If an agent must
  reach GitHub, it gets a one-hour token for one repository. 2026-11-17.
  `docs/charter.md:149`
- Runs use the person's own user and existing logins: no service accounts, no logins made for
  agents. 2026-11-17. `docs/charter.md:153`
- Network and filesystem isolation, egress proxying, and credential injection or brokering
  for agent runs are this project's job. 2026-11-18. `docs/charter.md:155`
- MicroVMs come later, on several cloud providers. No Docker Sandboxes trial. 2026-11-20.
  `docs/charter.md:157`
- One clean review at the current head suffices. Request Cursor Bugbot alone during the Codex
  pause. After the December 4 reset and confirmation, ask Codex once per PR at ready, best
  effort. 2026-11-30. `docs/charter.md:167`
- Caps on cost, turns, minutes, attempts and cycles are soft: passing one logs a warning and
  work never stops or holds. Only the no-progress guard, bounded retries and a hang guard
  stop. 2026-11-17. `docs/charter.md:168`, `docs/decisions/0024-engine-tier-shards.md:92`
- No exact-match allowlists of commands, questions or tool calls for agent runs: record what
  agents do and judge it against the item's scope; only an escalation reaches the person.
  2026-11-18. `docs/charter.md:165`
- Edits to `.github/workflows` go through a normal pull request and this repository's own
  gates, made by a worker in this repository. 2026-11-20. `docs/charter.md:163`
- CPU is precious and tokens matter less: the shared Go build cache, no `-count=1` by
  default, never rerun a suite on a commit that already ran. 2026-11-17.
  `docs/charter.md:171`
- Briefs name the start files, the fake and the test command; the repository keeps a short
  `MAP.md`. 2026-11-20. `docs/charter.md:173`
- The person hands over a goal and wants it driven to done: bring only large gaps, each with
  one recommendation, never start sheets or command lists. 2026-11-17. `docs/charter.md:178`
- Record design points as decided, proposed or open, each with its date. 2026-11-16.
  `docs/charter.md:180`
- Reports are in plain English. 2026-11-17. `docs/charter.md:181`
- The person is not against dependencies; judge each on its merits, with its reason in the
  spec and a pinned version. 2026-11-20. `docs/charter.md:182`, `docs/charter.md:119`
- The record of work is this repository's itos registry. 2026-11-15. `docs/charter.md:183`

## Scope

- Milestone one is an offline owned run, implementation slices 1 to 3; milestone two is a
  coding agent inside the sandbox, steps 1 to 5. 2026-11-09. `docs/charter.md:16`,
  `docs/charter.md:47`
- Not yet: LAN ingress, platforms other than Linux amd64 with native Docker, the Docker
  socket for any worker, and any support claim beyond what a scenario proves. The runtime directions in `PLAN.md` are research only. `docs/charter.md:104`
- The sandboxed workload never receives the Docker socket. Agents on the host may drive the
  host's Docker, including real-engine scenarios scoped to the change; engine scenarios still
  run in CI. 2026-12-04. `docs/charter.md`, "How the work is done here".
- No scenario uses a real model, account or credential; harness traffic goes to a fake
  endpoint, and a real harness run is the person's smoke check. `docs/charter.md:101`
- The loop stops for the person on an open question, a change to the charter or contract, a
  new dependency with a network service, an open security property, or two attempts on one
  item that move nothing. `docs/charter.md:130`
- Only the loop pushes, marks a pull request ready and closes an item. `docs/charter.md:129`
- When the code shows an architecture section is wrong, record a decision in
  `docs/decisions/` naming the section in the same pull request. `docs/charter.md:40`

## Egress and credentials

- One local delivery slice per harness. Claude Code gets one approved setup-token first,
  Codex shares the host's writable login file, and OpenCode gets one approved key under
  decision 0043. Pin the harness image and allow only approved provider hosts. Extra guards
  and scenarios must identify a capability of the hostile workload. The person trusts local
  credential sources. 2026-11-30. `docs/charter.md`, milestone two.

- The proxy is our own, on Go's standard library with no dependencies, no `net/http` and no
  TLS interception; it checks that the ClientHello's SNI equals the CONNECT name and refuses
  missing SNI, non-TLS bytes and ECH. If interception ever comes, the proxy first moves to a
  project of its own. 2026-11-09. `docs/charter.md:60`,
  `docs/decisions/0022-egress-proxy.md:31`, `docs/decisions/0022-egress-proxy.md:111`
- CONNECT to listed host names on port 443 only, matched on the name the client gave, never
  a reverse lookup; every refusal is logged. `docs/charter.md:60`
- The worker sits on an internal network with an isolated bridge and no address on it; the
  proxy has its own egress network. There is no fallback network: nothing reconnects the
  worker or restarts the proxy. 2026-11-09. `docs/decisions/0022-egress-proxy.md:281`,
  `docs/decisions/0022-egress-proxy.md:377`
- Embedded Docker DNS cannot be removed; the rule is the result, no unauthorized resolution
  path. Provisional for the person's review. 2026-11-09.
  `docs/decisions/0022-egress-proxy.md:316`
- Policy version 1 is offline; version 2 adds an exact host-name allowlist, canonicalised and
  checked as full DNS names with no literal addresses, wildcards, suffix shortcuts or ports.
  A retained version keeps its written meaning. 2026-11-09.
  `docs/decisions/0023-policy-version-2-allowlist.md:15`,
  `docs/decisions/0023-policy-version-2-allowlist.md:33`
- Approval binds the allowlist and the pinned proxy image; any change needs new consent.
  2026-11-09. `docs/decisions/0026-egress-allowlist-approval.md:8`
- A network or credential grant is approved only at a real terminal with review and yes: every
  `--fingerprint` refuses with `approve.terminal-required`; bare non-terminal or JSON approval
  refuses with `approve.confirmation-required`. A terminal is not authentication. 2026-11-09.
  `docs/decisions/0025-credentials-passed-in.md:360`,
  `docs/decisions/0029-credential-approval.md:25`
- Every approval holds a devcontainer configuration, so every approval is approved only at a real
  terminal: every `--fingerprint` refuses with `approve.terminal-required`, and the flag stays.
  2026-12-09. `docs/charter.md` ("Slice-111 approval review")
- Doctor, approve and run accept the same version-1 and version-2 settings; version 3 stays
  gated until credential delivery lands. 2026-11-15.
  `docs/decisions/0028-egress-run-wiring.md:8`
- Credentials are passed in per command, never injected, never in the checkout or in
  `docker inspect`; approval binds kinds and paths, never contents. `docs/charter.md:69`,
  `docs/decisions/0029-credential-approval.md:11`
- On the trusted local host, a filesystem type that prevents excluding a backing alias raises
  a warning with the path and type in doctor and run status. Independent refusals still apply.
  2026-11-26. `docs/decisions/0041-record-credential-filesystem-type-as-a-warning-on-the-trusted-local-host.md:20`
- The harness home is a writable volume or tmpfs, never the host home; `/tmp` is executable.
  `docs/charter.md:85`. The opt-in per-checkout named volume was selected by the coordinator
  and waits for the person to ratify. 2026-11-16.
  `docs/decisions/0030-persistent-harness-home.md:7`
- Late host sockets: Landlock ABI 9 or later by default, gVisor as the fallback; with
  neither, run only on an approval that records "late host sockets reachable". `docs/charter.md:92`
- Milestone one refuses any Unix socket in the checkout at startup, `.git` included, and
  states that sockets created later stay reachable. 2026-11-07.
  `docs/decisions/0019-checkout-socket-milestone-limit.md:7`

## Run, recovery and approval

- Approval refuses root, uses the effective host UID/GID over the image user, and records
  what was approved, not who. 2026-11-04.
  `docs/decisions/0003-approval-identity-and-frozen-input.md:12`
- The worker's identity, entrypoint, command and working directory are overridden; image
  health checks and the daemon init wrapper are off; HOME and TMPDIR use the worker tmpfs.
  2026-11-05. `docs/decisions/0008-foreground-run-integration.md:15`
- The checkout is bound through a descriptor-backed anchor held until start, and the
  worker's view is compared with the validated identity. 2026-11-07.
  `docs/decisions/0020-descriptor-backed-checkout-anchor.md:25`
- When the hard-link check is on, every regular file under the checkout has exactly one
  link; traversal is bounded to 128 entries per batch, 100,000 entries, depth 64 and 10
  seconds. 2026-11-06; off by default since 2026-12-07 (above).
  `docs/decisions/0013-refuse-shared-checkout-inodes.md:9`,
  `docs/decisions/0013-refuse-shared-checkout-inodes.md:20`
- Strict ancestor or descendant checkouts are refused as `run.checkout-overlap`, across
  projects. 2026-11-06. `docs/decisions/0014-checkout-admission.md:69`
- Signal policy: forward the first SIGINT or SIGTERM once, 10 seconds of grace, then SIGKILL,
  inside a shared 30-second teardown budget. An observed nonzero workload exit wins.
  2026-11-05. `docs/decisions/0009-foreground-failure-cleanup.md:9`
- Cleanup completion proves removal, not command success: with no observed workload exit,
  run returns 75 with `run.workload-exit-unknown`. 2026-11-06.
  `docs/decisions/0015-unknown-workload-exit.md:13`
- Run ends cleanup at 29 seconds and reserves the last second for reporting; startup has a
  120-second scope; each finite call is capped at ten seconds; no timed-out mutation is
  retried; status keeps ten seconds and stop thirty. 2026-11-07.
  `docs/decisions/0018-teardown-diagnostics.md:9`,
  `docs/decisions/0017-controller-operation-budgets.md:9`
- Recovery locates a session by a hash of the host UID and the lexically cleaned checkout
  path, without opening the checkout; the index only locates, and every destructive request
  revalidates the original protected evidence. 2026-11-06.
  `docs/decisions/0012-recovery-without-checkout-access.md:8`
- `run --tty` selects terminal attachment; stdin alone supplies dimensions; the terminal is
  restored only after the final bounded drain. 2026-11-18.
  `docs/decisions/0031-foreground-terminal.md:10`
- The person: itos-container stays on v0 until the design is final, with no
  backwards-compatibility promise. A breaking change to state or schema ships with a
  documented manual cleanup, never a migration, so old v0.1.0 state gets a documented
  manual cleanup. The persisted binding device field is dropped with a schema bump, with no
  filesystem-ID replacement. 2026-11-24.
  `docs/decisions/0037-control-state-stays-on-v0-with-no-compatibility-promise-old-state-gets-a-documented-manual-cleanup-and-the-persisted-device-field-is-dropped.md:23`

## Code and CI

- Slices live under `internal/slices/<command>`, shared engines under
  `internal/engine/<name>`; a slice never imports another; slices share diagnostic
  contracts through engine ports. 2026-11-04.
  `docs/decisions/0001-enforce-slice-and-engine-boundaries.md:12`,
  `docs/decisions/0004-share-inspection-diagnostic-contracts.md:5`
- Red-first scenario evidence for engine rows comes from a manual CI dispatch with the
  `red_scenarios` input, not tag removal. 2026-11-04.
  `docs/decisions/0002-dispatch-scoped-red-evidence.md:12`
- The engine tier runs in shards of whole features; 180 seconds is a target that
  warns, 600 seconds a hang guard. 2026-11-20.
  `docs/decisions/0024-engine-tier-shards.md:92`
- Agents commit with `itos commit`, never bypass hooks, and never run gates by hand before
  committing. `AGENTS.md:29`, `AGENTS.md:33`, `AGENTS.md:35`
