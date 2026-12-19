# Charter

What this project builds, and the bounds an unattended agent loop works within here.
`docs/plans/container-pilot.md` is the binding contract; this page chooses what to build
from it first and what not to build yet. A change to this charter is the person's.

## Purpose

`itos-container` runs a coding agent and every tool it executes inside a local container
sandbox for one checkout, so the agent can work unattended without reaching the host: its
files, its credentials, its network. It is an itos extension, invoked as `itos container`;
core itos keeps work routing, commit rules and CI proof. Assume the workload is hostile:
arbitrary code, hostile dependency scripts, prompt-injected instructions (the contract's
"Goal and limits").

## The first milestone: an offline owned run

Done when `itos container run -- <argv>` runs a command in an approved, hardened container
with no network at all, the checkout as the only host mount, a non-root identity, and owned
resources torn down on exit, every one of those properties proven by a scenario that fails
without it. In the contract's terms: implementation slices 1 to 3.

1. **Foundation:** finish the move to itos 8 (`itos-8-upgrade`) and to the current itos-cc
   (`p1-itos-cc-upgrade`); replace the template claims
   inherited in `PLAN.md`, `README.md` and `AGENTS.md` with this project's; adapt
   `docs/CLI.md` and `docs/CONFIG.md` to `itos container`'s commands and
   `itos-container.yaml`, comparing with the current guidelines of itos and itos-cc, whichever
   is newer.
2. **Configuration, doctor and approval:** the strict policy file, the restricted
   single-worker devcontainer manifest, host-owned approval state, without executing
   checkout code.
3. **Offline owned run:** explicit argv, hardened mounts and identity, recorded ownership,
   bounded startup, foreground exit, safe cleanup.

Foundation leftovers (docs, tooling, CI polish) are taken only when they block the next
step above; otherwise the loop moves on to that step and they wait.

## Architecture is a hypothesis

`docs/architecture/arc42.md` (once it exists) is the current design, not a promise. Build from
its building-block view; when the code shows a section is wrong, do not diverge quietly: in the
same pull request, record a decision in `docs/decisions/` naming the section it overrides and
why, and update that section. A spec reviewer refuses a change that departs from the document
without one. Triage files a drift it sees elsewhere as its own idea, titled "Architecture
drift: …".

## The second milestone: a coding agent inside the sandbox

Current now: `v0.1.0` was published on 2026-11-08. Of milestone one's open items, slice-21
(control state) and T-33 (suite speed) finish first. slice-22 and slice-23 (more control-state
refusals) wait until steps 1 and 2 below have landed (the person, 2026-11-09). Specify and start
step 1 now, beside the items still finishing.

Done when a coding agent's harness runs inside an approved container for one checkout and
reaches only the hosts it needs. Headless Claude Code (`claude -p`) goes first, followed by
Codex and OpenCode on the same delivery path (decision of 2026-11-30). Each property is proven by a scenario that fails
without it. The container spike (outside this repository) tried every piece by hand; its
findings are inputs, not evidence.

1. **Egress through an allowlisting proxy:** an owned proxy beside the worker, on an
   internal network, so the worker has no direct route out. It allows CONNECT to listed
   host names on port 443 only, with no TLS interception, matching the name the client gave
   (never a reverse-DNS lookup of an IP), and logs every refusal. The allowlist is part of
   the approved settings. The proxy is our own, on Go's standard library with no dependencies
   (q-51): it also checks that the TLS ClientHello's SNI equals the CONNECT name, refusing a
   missing SNI, non-TLS bytes and ECH, without terminating TLS (q-49). This is a deliberate
   exception to preferring a library: no interception code exists in the tree. TLS interception
   may come later; if it does, the proxy first moves to a repository and project of its own.
   Harness runs on the existing providers may use the open network mode instead (settled
   2026-12-02, below).
2. **Credentials passed in, never injected, never in the checkout:** per command, so they
   never appear in the container's configuration or `docker inspect`. Each local harness gets one approved credential through its normal input.
   Claude Code reads its setup-token from a read-only staged file or a per-command environment
   input supported by the pinned headless image. Codex shares the host's writable `auth.json`
   at `CODEX_HOME` so refreshes reach the host. OpenCode receives the single approved
   OpenCode Go key under decision 0043. Each harness uses a pinned image and approved provider
   host allowlist. Credential values stay out of the checkout, records, status and logs.
   GitHub credentials stay on the host, which pushes and lands: the worker gets
   an empty `gh` configuration, no GitHub token and no SSH agent. If an agent must reach
   GitHub, it gets a one-hour token for one repository (the person, 2026-11-16 and
   2026-11-17).
3. **A home for the harness:** a writable volume or tmpfs, never the host home; harness
   state seeded where its first run would otherwise stop or call home (Claude's onboarding
   flags; Codex with update checks, analytics and plugins off, and its own sandbox off because
   the container is the sandbox). Executable `/tmp`.
4. **Interactive use:** `run` and `exec` with a TTY (raw mode, resizes, Ctrl-C as input),
   built on slice-12's cancellation rules; a disconnected client never leaves the harness
   running inside.
5. **Late host sockets unreachable:** Landlock (ABI 9 or later) by default, applied by a
   small read-only init binary itos-container mounts as the worker's entrypoint before it
   runs the literal argv; gVisor (`runsc`) as the fallback; with neither, `run` only with an
   approval that records "late host sockets reachable", shown at approval and in `status`.
   Doctor names the backend a run will use, and the approval binds it. Prove the Landlock
   path on the person's machine until a CI runner with a new enough kernel exists (a
   weakened gate, recorded), and the gVisor path in hosted CI. Registry:
   `p1-checkout-socket-kernel-enforcement`.
   **Waits for measurements (the person, 2026-12-01):** Landlock and gVisor are heavier guards
   under "measure first, lock down later", so slice-43 to slice-47 are deferred. Run keeps
   refusing sockets present at start (decision 0019), and later sockets stay reachable and
   disclosed. This step resumes only when measurements show the person's tools create sockets
   in checkouts during runs, with a threat model the person approves.

No scenario uses a real model, account or credential: harness traffic goes to a fake
endpoint the proxy allows in tests. A real harness run is the person's smoke check.

## Not yet

LAN ingress, platforms other than Linux amd64 with native Docker, giving any worker the
Docker socket, and any support claim beyond what a scenario proves. Compose services come
with the devcontainer CLI (see "Built on the devcontainer CLI, 2026-12-04"). The
runtime directions in `PLAN.md` (isolates, WASM, a restricted shell, a capability broker)
are research: record findings as ideas, build none of them yet.

## How the work is done here

- Each behaviour is specified by black-box scenarios before it is built, committed red
  first; foundation work names a task with checks. The repository's rules (`AGENTS.md`,
  `itos guide work`, `itos guide commit`) hold for every agent.
- The domain talks to the container engine through a port. Agents test against its fake;
  a scenario that needs a real engine runs in CI. The sandboxed workload is never given the
  Docker socket. Agents on the host may drive the host's Docker, including real-engine
  scenarios scoped to the change (the person, 2026-12-04: "yes to both").
- Prefer an existing, maintained library to new code, chosen in the spec. Add a dependency
  only with its reason in the spec and a pinned version.
- Never weaken a gate, a check or a scenario to get green; never put a credential in a file.
- An idea goes in the registry (`itos work add`) with why it matters to this milestone, or
  it is dropped. An idea outside the milestone is recorded as such and not specified.

## Bounds for the loop

- Work only on items the current milestone needs. When nothing is ready, specify the next idea
  the milestone needs, in the order above.
- Agents commit; only the loop pushes, marks a pull request ready, and closes an item.
- Stop and ask the person on: an open question (`itos decision`), a change to this charter
  or to the contract, a new dependency with a network service, a security property the
  contract leaves open ("Decisions still open"), or two attempts on one item that move
  nothing.

## Settled by the person

The person's own calls that bind this project, each with its date. A design, brief or
proposal that contradicts one goes back, unless it names a new fact; then it goes to the
person as a reopening, with that fact. A later call replaces the line it names.

Credentials and sandboxes:

- Trust the person's host, accounts and credential sources. Specify one delivery slice per
  local harness, with about ten scenarios at most. A proposed guard or extra scenario must
  name what the hostile workload could do without it. Host-side inode rechecks after engine
  inspection, tmpfs-only staging, controller-loss staging recovery, directory and lock identity
  binding, alias and protected-tree inspections, and final host-source checks are outside
  these slices. Reuse T-48 staging and slice-61's filesystem warning. CI uses fake credentials
  and endpoints. The person records the real smoke run. 2026-11-30.
- **Slice-65 threat model, approved 2026-11-30.** Hostile checkout code or tools executing
  inside the harness can read the setup-token supplied to that process. Scope delivery to
  the approved command and keep the value out of the controller's checkout writes, container
  configuration, records, status and logs. Pin the harness image to prevent substitution and
  restrict egress to approved Anthropic hosts. The host and its credential sources are trusted.
- **Slice-65 accepted risks.** The workload can use the token at the approved service. It can
  also copy the token into the writable checkout, where it could be committed and pushed to
  this public repository. GitHub secret scanning and push protection are enabled on
  `donvargax/itos-container`. If the token leaks, revoke it and issue a new setup-token.
- **T-105 threat model, approved 2026-12-01.** Protected: approval, session and recovery
  records under the state roots, and the boundary between them, the read-write checkout and
  an approved credential source. The outsider is the hostile workload in the worker; the
  person, their machine and their bind layout are trusted. If a layout puts protected state
  at or under a credential source path, as a bind alias or a crossed mount, the read-write
  Codex home mount would let the workload forge approvals or hide its session. T-105 tests the
  existing refusals on a real kernel: a bind alias of protected state at a source, and a file
  bind or crossed directory mount reaching protected state or the checkout. If the kernel
  disagrees with a simulated row, the guard is fixed in its own commit and no assertion is
  weakened. Checkout-alias rows are left out: they name no attack, since the workload already
  has the checkout read-write.
- **T-105 accepted risks.** Overlay, FUSE and similar filesystems get a warning, not a refusal
  (decision 0041). A workload holding a credential can send it out over open egress. The
  evidence is Linux-only and relies on T-107's CI step. Other enrolled state locations get no
  guard (q-58).
- **Queue audit, approved 2026-12-01.** Unbuilt guards with no approved threat model are not
  needed now and are deferred: late host sockets (slice-43 to 47), control state reachable
  through a mount (slice-22, slice-23, nested checkouts across state roots), Codex home
  seeding refusals (slice-56 to 58), egress hardening beyond the approved allowlist, and
  import gates against agents evading lint. Built guards stay unless they block benign work,
  cost real time or are wrong. The hard-link refusal is narrowed to skip `.git/objects`
  (slice-67). The checkout-alias credential refusals are dropped (slice-68); protected-state
  alias refusals stay under T-105. The linked-worktree refusal stays; agent runs need no
  linked-worktree mount under workspace copy mode, so slice-69 is deferred. The
  overlapping-checkout refusal stays and its flaky rows get fixed. slice-65 stays first in the
  queue. Whether the hard-link rule should stay at all is revisited later (parked idea).
- **Slice-67 threat model, approved 2026-12-01.** The outsider is the hostile workload; the
  person and their tools are trusted. The one-link check is skipped only for regular files
  under the checkout's own top-level `.git/objects`, matched by exact path below the pinned
  root. A nested repository's objects, any other `objects` directory, and host tools' shared
  stores (such as a pnpm store) still refuse. Every other regular file keeps the rule, the rest
  of `.git` included (HEAD, config, hooks, refs). The unreadable-subtree, budget, symlink,
  socket and layout refusals still apply inside `.git/objects`.
- **Slice-67 accepted risks.** The workload can rewrite a loose object or pack file shared with
  another clone, corrupting it or changing what it reads, possibly unnoticed until `git fsck`;
  `git clone --no-hardlinks` or `git repack -a -d` breaks the sharing. Two workers on clones
  that share objects are both admitted. Hard links a worker makes inside `.git/objects` no
  longer refuse the next run. Submodule stores under `.git/modules/*/objects` still refuse.
- **Slice-68 threat model, approved 2026-12-01.** The outsider is the hostile workload.
  Credential inspection keeps refusing a source that is, sits under, aliases or crosses a mount
  into protected control state, and keeps the checkout-inside-state checks: these stop the
  workload forging approvals or hiding its session through a writable credential mount. It
  stops refusing a source that is in or aliases the checkout, and drops the checkout-alias scan
  with its incomplete-scan refusal, since the workload already has the checkout read-write.
- **Slice-68 accepted risks.** With a source in or aliasing the checkout, the workload can read
  the token (it receives it anyway), overwrite the source so a later run or host tool reads
  content it chose, leave it in the checkout, or commit it; push protection is on, and a leaked
  token is revoked and reissued. Overlay, FUSE and similar filesystems still only warn
  (decision 0041).
- **Workspace copy mode threat model, approved 2026-12-01 (slice-70).** Copy mode is the
  default for agent runs; the live mount stays for interactive use. The host writes a git
  bundle of the starting commit into the run's own volume, the run returns new commits as a
  bundle, and the host imports them only into a per-run review ref with a size cap, running no
  hooks; GitHub stays on the host. With no host checkout mount, a workload cannot plant hooks or
  config in the host `.git`, write through hard links, reach checkout sockets or swap the
  checkout, so those scans are not needed for a copy. Go caches follow the 2026-12-09 entry
  below, which replaced this model's cache rules.
- **Workspace copy mode accepted risks.** Returned commits can be hostile; the person reviews
  them before anything lands. Uncommitted host edits go into the copy only when the person asks
  for that on a run.
- **Go build caches by provider, approved 2026-12-09.** Approved providers (Claude, Codex,
  OpenCode and any provider the person approves, listed in itos-container's configuration)
  share the host's GOCACHE and GOMODCACHE read-write. Any provider not on that list is risky.
  A risky run never mounts the host caches; it gets a GOCACHE volume of its project's own,
  used only by that project's risky runs, and a writable GOMODCACHE fed read-only through a
  `file://` GOPROXY holding only the modules its go.sum names, with go.sum and the checksum
  database verifying each. The attacker is a risky provider's workload; the way in is a cache
  the host also reads, where Go trusts an entry under a valid key; the gain is code running in
  the person's host builds, or other projects' compiled code and module source. It replaces
  the copy-mode cache rules of 2026-12-01.
- **Go build cache accepted risks.** An approved provider can write the host caches. A risky
  workload can poison its own project's risky-run volume, which later risky runs of that
  project use, cached `go test` passes included; sandbox test output is not a gate, CI is.
- **Per-run GitHub tokens from the person's GitHub App, approved for later (2026-12-02).**
  itos-container would mint a one-hour token for the run's repository only, with no Workflows
  permission for untrusted or free providers, and put it into the run for whatever pushes. It
  waits until before the first run on an untrusted provider; until then, runs on trusted
  providers keep the existing token, and slice-65 and copy mode go ahead as approved.
  `p2-per-run-github-app-tokens`.
- **Open network for the existing providers, 2026-12-02.** Harness runs on the existing
  providers, Anthropic and OpenAI, which hold the person's token, may use an open network mode:
  any host, with no block on private addresses, the person's own network included. The person:
  "open network mode is fine for existing providers ... We lock down later". Agents on the host
  already reach that network. For those runs this replaces the slice-65 threat model's
  "restrict egress to approved Anthropic hosts" and the baseline's "no path back to the
  person's own network". Runs on free or untrusted providers keep the exact allowlist. An
  allowlist can name per-ecosystem presets (anthropic, openai, go, npm, pypi, github), and a
  run prints the hosts it blocked when it ends. The proxy keeps port 443 only for now.
- **Refusal review, accepted 2026-12-02.** A read-only review classed every refusal the product
  makes as drop, show in the approve review, or keep. The person accepted every
  recommendation: "Accept all but devcontainer support to begin with may not be that important
  IMO, it is needed but other features have higher priority". Each drop or loosening is its own
  item; none adds a guard, so none needs a threat model. Kept refusals that name no attack stay
  for now, and every refusal writes one host-side log line (rule ID, command, time), so the
  next review reads records instead of code. The approval identity drops the device number
  now; under copy mode, one approval covers the project (its main clone) and its settings. The
  product repairs its own state catalog when no session is unfinished: it enrolls a recreated
  state directory again and skips a missing one, each with a notice. Dev Container support
  comes after other features, in this order: report unknown keys instead of refusing them and
  accept an image tag; build with the pinned `@devcontainers/cli`; run in-container hooks with
  slice-38. Host-side keys are shown in the review as requested, not applied, and the build
  context gets no guard. The contract's Dev Container exclusions change when the build work
  starts.
- **Built on the devcontainer CLI, 2026-12-04.** The person approved building itos-container
  on the devcontainer CLI, with its threat model: "Sure go for it". The CLI does the container
  work: image build, devcontainer features, lifecycle hooks, mounts, `runArgs`, up, exec and
  reuse of a running container, Compose and dotfiles. Every devcontainer.json key and feature
  is supported; none is allowlisted or refused. itos-container keeps only what the CLI lacks:
  approval of exact settings, the egress allowlist and proxy, credential delivery per provider,
  and the itos git shim. The merged devcontainer configuration becomes one more input to the
  approval fingerprint, so a new or changed configuration runs only after a terminal yes. That
  is the only new guard. It stops a hostile workload that edits the checkout's `.devcontainer`
  so its next run gets `privileged`, added capabilities or a host mount; anything in a
  configuration the person approved, `privileged` included, is accepted with Docker's own
  isolation. Docker only for now. A short spike measures the move first; until it reports, no
  new spec is drafted for what the CLI would replace (session lifecycle, harness home, image
  pin, manifest, recovery), and items already being implemented continue. This replaces the
  refusal review's Dev Container order and its host-side keys shown but not applied, and the
  contract's Dev Container exclusions change when the CLI work starts.
- **The devcontainer CLI spike reported; steps 3 and 4 approved, 2026-12-04.** The spike ran
  Claude Code headless through `devcontainer up` and `exec` with every capability dropped,
  no-new-privileges, a pids limit, a read-only root (three tmpfs mounts and a writable
  `/etc/environment` file) and egress only through the product's own proxy. The person approved
  the next steps: "Go". Step 3: the approval fingerprint takes the merged configuration from
  `devcontainer read-configuration --include-merged-configuration` with `${localEnv}` values
  unresolved, the resolved image ID, the feature digests and a hash of each local feature folder;
  a new or changed configuration is shown and runs after a terminal yes, and with no terminal the
  run exits with a distinct needs-approval code and the configuration to review. Step 4:
  `itos container run` runs on the CLI (approve, the run's own internal network and egress proxy,
  a generated configuration outside the checkout of the project's devcontainer.json plus the
  product's layer, `up` with a check `exec`, then `exec`, and cleanup by label), and the engine
  code and scenarios the CLI replaces are deleted in the same step, with no feature flag. The
  freeze on new specs for what the CLI replaces is over. Items already in progress land, except
  that slice-36, slice-89, slice-91, slice-93, slice-94, slice-95, bug-20 and bug-21 are dropped,
  slice-92 folds into step 3, and slice-70 (copy mode, now through the CLI's workspace mount) and
  slice-88 are re-scoped into step 4. Local Docker comes first; remote targets wait until needed.
- **Slice-111 approval review, approved 2026-12-09.** The person approved two calls as a threat
  model. (A) `approve --fingerprint` refuses with `approve.terminal-required` whenever the approval
  holds a devcontainer configuration, as it already does for a network allowlist or credentials.
  Protected: the host and the person's accounts. The attacker is a hostile workload that edits
  `.devcontainer` between runs. The way in is automation approving whatever fingerprint `doctor`
  reports with `--fingerprint`. The gain is `initializeCommand` on the host, `privileged`, `capAdd`
  or host mounts. The guard is the refusal: with no terminal, automation gets the needs-approval
  exit, and the person approves each new or changed configuration at a terminal. (B) A
  `direct-tarball` or `github-repo` feature stays approvable unpinned, with the existing "not
  pinned" line in the review. The attacker is the feature's publisher, or whoever controls its URL
  or repository. The gain is settings the person never saw, not `initializeCommand`. Accepted for
  now; slice-115 binds the bytes of these features: fetch at approval, hash, and serve the approved
  copy at `up`. Out of scope here: a relative `initializeCommand` beside a local feature
  (slice-112) and any other approval key.
- **A clone is approved through the project its caller names, 2026-12-08.** The person: "ok
  agreed on all 4". A caller that runs each command in a fresh clone of a project names the
  project: `run`, `approve` and `doctor` take `--project <main clone>`, and the approval record
  stays keyed by that main clone. The fingerprint holds nothing that is a clone's own location
  (the checkout's root, device and inodes, the configuration file's path, a local feature's
  resolved path, and the checkout root and container workspace folder inside configuration
  strings), so two clones of one commit share it and a changed setting still needs a new
  terminal yes. One scenario in `features/approval.feature` runs the real devcontainer CLI, not
  the fake, because a flag the real CLI refuses passed every scenario that used the fake.
  itos-container does not try to recognise a clone by itself: the caller says which project it
  is. slice-102 builds it.
- **A caller's session home is mounted for resume, 2026-12-08.** The person: "ok agreed on all
  4". A caller that resumes a harness session from one run to the next mounts the session's home,
  the run's checkout and its temporary directory into the container with slice-108's `--mount`,
  and passes the harness's configuration directory (`CLAUDE_CONFIG_DIR`) with `--env`. Nothing is
  kept after the run. itos-container needs nothing new for it.
- **Codex comes next after Claude Code, 2026-12-08.** The person: "once claude is running in
  itos container I think one of the next steps should be to get codex running in itos container,
  and then we continue with the rest of the work". The order: slice-97, then slice-98, then the
  rest of what Claude Code needs to run in itos-container (its egress, credentials and the caller's
  slices); then Codex in itos-container (slice-109); then the rest of the work. Codex's design
  starts by reading how Codex writes its login and its sessions. Its login follows the threat
  model the person approved on 2026-12-04 ("Approve, but this has come up many times now iirc"):
  the host's `auth.json` lives in a private login directory with `~/.codex/auth.json` linked to
  it, the run binds only that directory read-write and never `~/.codex`, and the container gets
  its own `CODEX_HOME` with `auth.json` linked into it, because Codex saves the file by a
  temporary file and a rename that a single-file bind refuses. This replaces the single writable
  `auth.json` of the second milestone's steps.
- **`devcontainer up` gets 600 seconds, 2026-12-08.** The person agreed that `devcontainer up`
  alone may take up to 600 seconds, because a cold `up` builds or pulls the image and installs
  features (203 to 235 seconds in the spike); past that the run ends with exit 75,
  `run.startup-timeout`. Every other finite call keeps its ten-second cap, and the rest of the
  startup scope stays as it is. This changes the startup line of 2026-11-07 for `up` only.
- Codex uses the ChatGPT subscription, not an API key. 2026-11-20.
- GitHub credentials stay on the host, and the host pushes and lands. A worker holds no GitHub
  token and no SSH key: an empty `gh` configuration and no SSH agent. If an agent must reach
  GitHub, it gets a one-hour token for one repository. Model logins are the exception,
  shared as above. 2026-11-16 and 2026-11-17.
- Runs use the person's own user and existing logins: no service accounts and no logins made
  for agents. 2026-11-17.
- Network and filesystem isolation, egress proxying, and credential injection or brokering
  for agent runs are this project's job. 2026-11-18.
- MicroVMs come later, on several cloud providers. No Docker Sandboxes trial. 2026-11-20.

Review, cost and CPU:

- One clean review on the current pull request head satisfies the review gate. Request Cursor
  Bugbot. Codex requests are paused to conserve the weekly allowance. After the December 4
  reset and confirmation to resume, request Codex once per PR at ready, best effort. 2026-11-30.
- Edits to `.github/workflows` go through a normal pull request and this repository's own
  gates, made by a worker in this repository. 2026-11-20.
- No exact-match allowlists of commands, questions or tool calls for agent runs: record
  what agents do and judge it against the item's scope; only an escalation reaches the
  person. 2026-11-18.
- Caps on cost, turns, minutes, attempts and cycles are soft: passing one logs a warning,
  and work never stops or holds. Only the no-progress guard and bounded retries stop.
  2026-11-16 and 2026-11-17.
- CPU is precious and tokens matter less. Use the shared Go build cache, add no `-count=1`
  by default, and never rerun a suite that already ran on the same commit. 2026-11-17.
- Cut re-learning cost: briefs name the start files, the fake and the test command, and the
  repository keeps a short `MAP.md`. 2026-11-20.

Process:

- The person hands over a goal and wants it driven to done. Bring them only large gaps,
  each with one recommendation, never start sheets or command lists. 2026-11-17.
- Record design points as decided, proposed or open, each with its date. 2026-11-16.
- Reports are in plain English. 2026-11-17.
- The person is not against dependencies; judge each one on its merits. 2026-11-20.
- The record of work is this repository's itos registry. 2026-11-15.
