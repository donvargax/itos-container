# CLI design guidelines

These rules describe the planned `itos container` extension. The [charter](charter.md)
selects the milestone from the binding [pilot contract](plans/container-pilot.md); both
take precedence over upstream examples. The current [entry point](../cmd/itos-container/main.go)
exposes policy, manifest, host readiness and approval inspection through doctor,
explicit approval through approve, and approved offline or allowlist runs, alongside
the inherited count, version and completion commands. Runtime support claims require
the corresponding CI engine scenarios at the pushed head.

The first milestone is an offline owned run: explicit argv in an approved, hardened
container with no network, the checkout as its only host mount, a non-root identity
and owned resources cleaned up on exit. Linux amd64 with native Docker is the target,
requiring passing runtime evidence before any support claim. A policy can request an
exact host-name egress allowlist and named credential grants. Doctor and approve inspect
their prerequisites; run uses the matching approved list through an owned CONNECT proxy
on port 443. Named credential requests, metadata inspection and approval are implemented;
run delivers an approved `claude-token` as the `CLAUDE_CODE_OAUTH_TOKEN` environment variable of the devcontainer `exec` calls, never as a file, mounts an approved `codex-login` directory read-write, mounts the Antigravity data directory for an
`agy-login` grant ([Headless Antigravity](#headless-antigravity)), mounts pi's login file read-write for a
`pi-login` grant ([Headless pi](#headless-pi)), and refuses `github-token`. GitHub token
delivery, network Git, LAN ingress, Compose and other
platforms are deferred. Describing later pilot commands here does not authorize their
implementation or settle an open security decision. Real-engine scenarios run only in CI;
agents never receive the Docker socket.

## Sources and comparison

Compared on **2026-11-04**, using each inspected main revision and the last commit
that changed each guideline, not the date a copy arrived here:

| Project and inspected revision | Pinned sources | Last guideline changes (UTC) |
| --- | --- | --- |
| itos, `772cef549d90b9cca7170a2252ad85fc09bd880a` | [CLI](https://github.com/donvargax/itos/blob/772cef549d90b9cca7170a2252ad85fc09bd880a/docs/CLI.md), [extension protocol](https://github.com/donvargax/itos/blob/772cef549d90b9cca7170a2252ad85fc09bd880a/docs/extensions.md) | CLI: `50dfa0bcc8c0632aaa0d0041206e2c97cf9ae24f`, 2026-10-27 03:01:23. No CONFIG.md at this revision. |
| itos-cc, `9361616f7204a236e809417726ad107ca4f9b805` | [CLI](https://github.com/donvargax/itos-cc/blob/9361616f7204a236e809417726ad107ca4f9b805/docs/CLI.md), [CONFIG](https://github.com/donvargax/itos-cc/blob/9361616f7204a236e809417726ad107ca4f9b805/docs/CONFIG.md) | CLI: `8a3f31cd899be858fa7eaea02ce9f05572d54346`, 2026-10-27 10:10:36. CONFIG: `405b36205f8a38a27260f69afe554412015077ec`, 2026-10-27 06:39:05. |
| itos-template, `1533aee2ea3331816e793faaeaabd3f55f83bcaa` | [CLI](https://github.com/donvargax/itos-template/blob/1533aee2ea3331816e793faaeaabd3f55f83bcaa/docs/CLI.md), [CONFIG](https://github.com/donvargax/itos-template/blob/1533aee2ea3331816e793faaeaabd3f55f83bcaa/docs/CONFIG.md) | CLI: `79301eba51b9768a27906c720e39c49b08491e67`, 2026-10-12. CONFIG: `2d8bc3da85fd0aa8b6cc86f2b40b526c9726ffd3`, 2026-10-07. |

itos-cc has the newest guideline edits. Adopt its clearer distinction between design
policy and implemented behaviour, and its typed problems with stable rule IDs, per-problem
exit codes and flat subject fields. Its exit-code choices and command-specific exceptions
remain its own. The inherited CONFIG.md matched the template copy; the inherited CLI.md
still used render/merge examples and lacked that copy's later pre-v1 compatibility rule.
Neither upstream's implementation gaps nor its numbered decisions become local facts.

These guidelines retain attribution to donvargax and the owner's permitted reuse of
itos and itos-template infrastructure. Preserve the original projects' and dependencies'
licenses and notices; see [LICENSE](../LICENSE) and [CONTRIBUTORS.md](../CONTRIBUTORS.md).

| Key | External guideline source |
| --- | --- |
| CLIG | [Command Line Interface Guidelines](https://clig.dev), especially help, naming, arguments and flags, output, errors, configuration and future-proofing. |
| GNU-CLI | [Standards for Command Line Interfaces](https://www.gnu.org/prep/standards/html_node/Command_002dLine-Interfaces.html). |
| GNU-VER | [Version output](https://www.gnu.org/prep/standards/html_node/_002d_002dversion.html). |
| GNU-HELP | [Help output](https://www.gnu.org/prep/standards/html_node/_002d_002dhelp.html). |
| GNU-ERR | [Formatting Error Messages](https://www.gnu.org/prep/standards/html_node/Errors.html). |
| POSIX | [POSIX.1-2024 Utility Syntax Guidelines](https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap12.html#tag_12_02). |
| COBRA | [Cobra command concepts](https://github.com/spf13/cobra/blob/main/README.md#concepts), as naming guidance, not a parser selection. |
| PROBLEMS | [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457), the model for per-problem status and extension members used by itos-cc. This is a CLI object, not an HTTP response. |

## Extension dispatch and environment

Core itos's existing extension seam finds `itos-container` on `PATH` for
`itos container`, passes the remaining arguments unread and returns the extension's
exit status. A built-in command wins over an extension; dispatch alone supplies no
isolation. `itos help container` dispatches `itos-container --help`.

Flags before `container` belong to itos. Arguments after it belong to the extension.
After the `--` of `run` or `exec`, every word belongs to the workload: no further wrapper
flag parsing, expansion, joining into a shell string or injected agent permission flags.

The host protocol supplies the following to the extension/controller, not to the worker:

| Variable | Host protocol meaning |
| --- | --- |
| `ITOS_ROOT` | Absolute effective working directory after an itos `--root` before `container`; the extension runs in that directory. This alone does not establish safe checkout identity. |
| `ITOS_CONFIG` | Absolute core itos configuration path, which may not exist. It never names `itos-container.yaml`. Container keys do not belong in `itos.yaml`. |
| `ITOS_JSON` | `1` when itos received `--json` before `container`, otherwise unset by the host protocol. Planned control commands honor it as a JSON request. |
| `ITOS_BIN` | The invoking itos executable for callbacks. |
| `ITOS_VERSION` | That executable's version; the itos launcher uses it to keep callbacks on the same version. |

Core dispatch inherits the host environment. That is not permission to import it into
the worker. Proposed product-specific settings use the `ITOS_CONTAINER_` prefix, in
uppercase with underscores. This naming rule defines no new variable or flag. Where a
future specification allows a setting through several interfaces, its precedence is
flag, environment, then file (CLIG). No override can grant permissions, bypass host-user
approval or widen a running session. See [configuration boundaries](CONFIG.md).

## Planned command contract

The full commands in this table remain planned. Doctor currently validates policy and
the selected manifest; its output names that limited scope. `--policy-only` stops at policy.
Run currently validates the invocation and refuses startup as described below.
The charter determines which slices may be built next.

| Command after `itos container` | Required behaviour |
| --- | --- |
| `init` | Prepare non-runnable policy and single-worker manifest examples without overwriting existing files. Output paths remain unspecified. |
| `doctor` | Inspect the policy file, the restricted manifest, selected local engine, cached images/metadata, checkout layout, identity, preparation and approval. Inspect only; do not execute checkout code or change resources. |
| `approve` | Show effective permissions, differences from prior approval and applicable weaker-mode warnings; record explicit host-user consent in host-owned state outside the writable checkout. Approval cannot start a session. |
| `run -- <argv...>` | Require an explicit command, validate matching approval, then bring the project's container up through the pinned devcontainer CLI with a generated configuration outside the checkout (`up` bounded at 600 seconds, exit 75 `run.startup-timeout`), check it with `exec true`, run the command and return its exit code (when the run's standard input is a pipe, a socket (as a Node caller's stdio pipe is on Linux) or a regular file the command reads it, and its standard output and error pass through as they are written; a terminal, a closed descriptor or /dev/null leave standard input as /dev/null, and `up` and the check always read /dev/null); remove the run's labeled container on every ending. A failed `up` or check exits 1 (`run.up-failed`, `run.check-failed`) with the CLI's error output. `--tty` is refused (`run.tty-unsupported`, exit 2). `--result <path>` writes a schema-1 result file (see Implemented run). Preserve every argument boundary; use no implicit shell. |
| `exec <session> -- <argv...>` | Run an explicit command only in a live owned session, under its frozen policy, identity, mounts and restrictions. Never extend its foreground lifetime. |
| `status` | Report owned sessions, state, effective policy identity and recovery information without secrets. |
| `stop <session>` | Stop and remove only the named session's owned resources, preserving checkout edits and project state. Finish interrupted cleanup without pruning foreign resources. |

`init`, ordinary `doctor` and `approve` never execute checkout code, install hooks, log
in, pull/build images or start a session. Host inspection must not invoke
repository-configured helpers. `run` must refuse missing, incompatible or unapproved
cached image content; it cannot pull/build an image as a fallback.

The pilot separately proposes `doctor --probe`: an explicit request for bounded,
disposable runtime probes using trusted test material, with no agent or real credentials
and no checkout-supplied scripts. It is not part of ordinary inspection, and its
real-engine scenarios run only in CI.

There is no detached or keep-alive mode. Primary workload exit refuses new `exec`
requests and tears down active commands and session resources. Owned recovery records
support inspection and cleanup, never an unattended agent restart. Record ownership
before workload execution; ambiguous or foreign resources cannot be removed merely
because their labels resemble an owned session. Cleanup preserves checkout edits and
project state; exact recovery storage and retry details still need specifications.

## Implemented policy inspection

`itos container doctor --policy-only` validates `itos-container.yaml` in the effective
working directory without executing helpers, contacting an engine, reading the manifest
or changing checkout/host state. Ordinary doctor applies the same policy validation
before inspecting the selected manifest, checkout, local engine, image and approval.

`--json` or `ITOS_JSON=1` prints exactly one object; `--no-json` overrides that environment.
The object contains `schema: 1`, `ok`, `scope: "policy"` and `problems`. Success includes
`policy` with all effective defaults; failure omits it. Every problem has `rule`, `exit`,
`message`, `fix`, `file: "itos-container.yaml"` and an RFC 6901 `path` (empty at the root).
Rule IDs are specified in [policy.feature](../features/policy.feature). Exit 0 means valid
policy, 2 means invalid policy/usage, and 3 means unreadable policy. Multiple problems
use the highest exit. Diagnostics never include source lines, raw parser errors or
rejected values. Valid policy is neither host readiness nor approval.

A version 2 policy can request `network.mode: allowlist` with `network.allow`, a list of
host names (see [CONFIG.md](CONFIG.md)). Policy-only output then shows the effective
list: plain output has one `network.allow: <name>` line per canonical name in ascending
byte order after `network.mode`, and JSON has `policy.network.allow` as the same sorted
array. Offline has no list. Inspection reads and validates only: it runs no engine, proxy
or helper. Ordinary doctor and approve bind a valid version 2 policy in the
canonical approval. Run accepts the same valid version-2 settings. An offline request
keeps network none; an allowlist request requires native Docker with negotiated API 1.48 or newer (Docker 28.0 brings it; the release string is not read) and
the exact cached proxy image and the installed static
Linux amd64 controller outside the checkout. The proxy is owned beside the worker;
there is no TLS interception or fallback route. Missing proxy images name the exact
`docker pull` command; doctor, approve and run never acquire an image. The private
proxy entry point is hidden from help and completion.

## Engine selection

`DOCKER_HOST` alone selects the engine: `unix:///absolute/socket`, or unset or empty for
`unix:///var/run/docker.sock`. A malformed value is refused as `doctor.engine.selection`
(exit 2) and a remote one as `doctor.engine.remote`. Docker contexts, `config.json` and
credential helpers are never read, and `DOCKER_CONTEXT`, `DOCKER_TLS_VERIFY`,
`DOCKER_CERT_PATH` and `DOCKER_API_VERSION` refuse nothing. When any is set (nonempty),
ordinary doctor lists the names, never the values, in the fixed order above: JSON gets a
top-level `ignored_engine_settings` array, and stderr gets one notice line
(`notice: Docker contexts are not read; ignored <names>; the engine is selected by
DOCKER_HOST alone`) in plain and JSON modes. It is a notice, not a problem: `ok` and the
exit code do not change. The names enter no approval, fingerprint or session record, and
approve, run, status and stop print no notice.

## Engine product reporting

Ordinary doctor reports `inspection.engine.product` in JSON and
`engine: <endpoint> (<id>; product: <product>)` in plain output. It names Docker
Desktop, Rancher Desktop and Podman when the product or operating-system observation
names them. Otherwise it reports the trimmed product name, or `unknown` for an empty
name, including distro Moby. A product name never refuses doctor, run or recovery;
daemon identity, API and OS/architecture requirements still apply.
The product enters no approval fingerprint. Reporting it establishes no runtime support.

## Implemented run

Ordinary doctor, approve and run need the pinned devcontainer CLI on `PATH`; see
[CONFIG.md](CONFIG.md) for how they call it and for the image forms it can read.

`itos container run -- <command> [arguments...]` requires a nonempty executable after
the first separator. Missing or empty commands and commands supplied without `--`
exit 2 with invocation guidance on stderr and no stdout. Words after the separator
belong only to the workload, including `--json`, `--help`, empty strings and further
separators; they cannot enable or cancel wrapper JSON.

`itos container run [--mount <absolute host directory>]... [--env NAME]... -- <command>` lets a
caller that resumes a session across runs name its per-turn directories and variables. Each
`--mount` binds that directory read-write at the same absolute path in the container, after the
product's own settings. When the checkout is the directory or lies below it, the checkout is bound
and the command works at its own path instead of `/workspace`, so paths the caller writes in its
prompts resolve inside the container; below the checkout, the approved folder keeps its place. Each
`--env NAME` sets NAME in the container to `${localEnv:NAME}`, the value in run's own environment, and
overrides a `remoteEnv` entry of the same name in the project's configuration. The generated
configuration holds only the reference. For a name the product does not own, the value goes to the
`exec` calls' environment alone, never to `up`, a command line or a file, and a name that is not set
passes nothing. These names stay the product's: `HOME` becomes the container's home, the proxy names and
the approved token variable keep the product's values, so does `PI_CODING_AGENT_DIR` while a
`pi-login` grant is held, `BUILDX_NO_DEFAULT_ATTESTATIONS` is always `1`,
`DOCKER_HOST` is the inspected local endpoint, and `PATH` replaces the container's search path with the
host `PATH`. A caller's own value for one of those names is dropped, and the product's values for
`BUILDX_NO_DEFAULT_ATTESTATIONS`, `DOCKER_HOST` and `PATH` also reach `up`, as they do without the
flag. Neither flag enters the approval, so a new directory or variable never asks for approval again. After `--` every word still
belongs to the command.

The names and values a caller gives these flags are the caller's own and are trusted: the host's
devcontainer CLI also sees every `--env` value in its `exec` environment, and a value may refer to
more than itself, so a caller must trust each name, each value and what it refers to. Nothing here
makes an input safe that the checkout controls; the approval and the isolation in
[the charter](charter.md) are unchanged. A directory name that holds a comma or a quote reaches Docker
as one quoted CSV field, exactly as written. Docker refuses two mounts with one destination, so a
`--mount` that names a destination the product already mounts (`/tmp`, the home, `/var/devcontainer`,
`/etc/environment`) or one that another `--mount` names fails the run at startup; a mount equal to the
checkout is the exception, bound once for you. Use separate
directories for the session home, the checkout and the stage's temporary files, as the caller of the
charter's "A caller's session home is mounted for resume" entry does.

A wrapper `--json` before or after `run`, or inherited `ITOS_JSON=1`, takes precedence
over missing-command errors. Run emits exactly one schema-1 object with `ok: false`
and one `run.json-unsupported` problem containing `exit: 2`, a message and guidance
to remove both requests. The diagnostic also goes to stderr. Terminal and redirected
streams receive the same refusal.

`itos container run --tty -- <command> [arguments...]` explicitly attaches a
terminal. Stdin and stdout must both be terminals; otherwise run exits 2 with
`run.terminal-required`. Acquisition or invalid initial dimensions exits 3 with
`run.terminal-unavailable`. These checks follow JSON and argv validation and
precede preflight. Stdin supplies the initial size and later resizes. Distinct
stdout gets its own saved-state lease without supplying dimensions. Control keys,
including Ctrl-C and Ctrl-D, go to the workload as bytes; Docker's own default
Ctrl-P Ctrl-Q detach sequence does too, because run pins one long escape
sequence the daemon cannot refuse (ctrl-^,ctrl-_,ctrl-^,ctrl-_,ctrl-^,ctrl-_,
ctrl-^,ctrl-_) and that exact sequence alone detaches. Both worker output
streams share one raw stream on stdout; controller diagnostics stay on stderr.

A missing or changed approval no longer ends run with exit 1. After its read-only
inspection, which includes the devcontainer CLI's read of the merged configuration,
run knows the complete candidate. With stdin and stdout both terminals, and not
`--tty`, it shows bare approve's review, asks one y/N and, on a yes, publishes exactly
that candidate as approve does (re-inspection, generation compare, durable write) and
goes on as if the approval had matched; any other answer, end of input included, is
`run.approval-declined` (exit 1) and starts nothing. Otherwise, and always under `--tty`,
run prints the review without a prompt on standard output followed by `Approve it at a
terminal: itos container approve`, writes the `run.approval-missing` or
`run.approval-changed` line on standard error ending `needs approval (exit 77)`, records
nothing and starts no workload. A workload can exit 77 itself; the standard error line
tells the two apart. An invalid or unsafe record keeps its exit 1 refusal.

`itos container run --result <path> -- <command> [arguments...]` writes one schema-1 object
to `<path>` before run exits, so a caller can tell a refusal before the command from the
command's own exit: both can be 77, and the command owns standard output and standard error.
The file holds one line, `{"schema":1,"started":false,"exit":77,"command_exit":null,"problems":[{"rule":"run.approval-missing","exit":77,"message":"...","fix":"..."}]}`
for a run that needed approval, or `{"schema":1,"started":true,"exit":77,"command_exit":77,"problems":[]}`
for a command that exited 77. `started` is true once run invoked the command's own `exec`
(after `up` and the check): it says the command may have run, not that its exit was seen.
`command_exit` is the command's exit when run observed it (`RunResult.Exited`) and `null`
otherwise, such as after a signal; it is never set when `started` is false. `exit` is run's own
exit code. `problems` lists run's diagnostics with the rule, exit, message and guidance of the
lines on standard error, and a refusal before start always has one; after the command started it
holds run's own trouble, such as `run.cleanup-temporary` (exit 75 beside the command's exit 42
kept as `exit` 42) or `run.cancelled`. The destination opens first, with ordinary file creation
that replaces what was there, so a usage refusal (`run.command-required`, `run.json-unsupported`,
`run.tty-unsupported`) also leaves its result; a destination that cannot be opened is exit 3
`run.result-unwritable` and nothing starts. Streams are byte for byte what they are without the
flag, `--result` counts only before the separator, and without it nothing is written.

Pass a fresh path in a caller-private directory for every run, outside the checkout and outside
every mount the workload can write. run does not enforce this: it follows a symbolic link at the
path and can truncate the link's target, and a workload that can write the path can replace the
result.

Terminal state is restored on every return. Losing either terminal stops the owned
workload through the existing bounded cleanup path. Terminal disconnect,
observation, resize and restoration failures have separate `run.terminal-*`
diagnostics and return 75 unless an observed nonzero workload exit takes priority.
Terminal mode changes no approved settings and inherits no host terminal environment.

Usage and JSON refusals above precede policy, engine and approval inspection.
A valid invocation checks local policy, manifest, host identity and approval before
contacting the engine. Locally decidable refusals make no engine connection; daemon
and cached-image checks use read-only inspection, never pull/build or mutation.
Shared prerequisite diagnostics retain their rule, subject, exit and guidance.
Run atomically selects the current approval generation after fresh inspection.
Missing, changed, invalid or superseded approval exits 1 and names
`itos container approve`, without prompting or recording consent. Matching approval
publishes immutable `snapshots/<project>/<generation>.json` under the same protected
host-state root as approval. An identical snapshot is reused without rewriting it;
unsafe or conflicting state refuses, and an uncertain write yields no startup input.
Every invocation revalidates prerequisites and approval, even if the snapshot exists.
Successful publication now creates one owned unstarted worker from the frozen
image config ID. Run durably records its inspected full ID, verifies the approved
offline or allowlist boundary, attaches streams (merged output for `--tty`), then starts
the literal argv.
Starting the workload involves no implicit shell, image acquisition, helper execution or approval
prompt. This does not cover the earlier devcontainer image build.
An explicit shell executes inside the worker. HOME and TMPDIR use `/tmp` tmpfs;
the checkout is mounted at `/workspace` with the approved working subdirectory.

Run observes the workload exit, drains output and removes only the revalidated
owned worker and any owned proxy and networks. Zero requires confirmed removal and
durable completion. An observed nonzero workload exit wins over a separate cleanup
error. Failure retains a safe protected intent reference and a session ID for
status/stop recovery using the original grant.
The implementation targets Linux amd64/native Docker. Runtime support and the
remaining isolation properties require their CI engine scenarios; local fixtures
are not isolation evidence.

### Network during image builds

Offline mode applies to the running workload. Approved image builds have network access, including
when they install harness features automatically. Trust the approved configuration, images and build
tools before you run them. Build isolation is deferred.

Adding a local feature makes the CLI use a kept copy of the configuration as its workspace folder.
This includes an automatic harness installation. An `initializeCommand` that names a checkout
script by a relative path can fail there, even when the project has no local features of its own.
slice-112 tracks this.

## Implemented approval

Ordinary `doctor` prints the canonical SHA-256 fingerprint and complete effective
settings. Its schema-1 JSON adds `approval` with `status` (`missing`, `matching`,
`changed` or `invalid`), `fingerprint`, `effective`, `generation` and sorted
`differences`. Valid unapproved settings remain exit 0 and inspection-ready; unsafe
or invalid state is a typed refusal. File-only modes do not inspect identity/state
or emit a fingerprint.

`doctor`, `approve` and `run` take `--project <absolute path of the main clone>`, for a caller
that runs each command in a fresh clone of one project. The path must pass the same pin and
inspection as the command's own checkout, or the command exits 2 with
"--project must be the absolute path of a checkout". On `run` it goes before the separator;
after it, it belongs to the workload. The approval record stays under the named clone, and
a clone whose settings equal it, apart from where the clone lies, uses that approval with no
prompt. Without `--project` a checkout uses only its own approval. `approve` also refuses
(`approve.changed`) when the checkout or project key differs from the one it reviewed.

Bare `itos container approve` requires terminal stdin and stdout and plain output.
It shows all settings, the profile restrictions and changes since the last approval,
then asks y/N. Only a complete y/yes line consents; other input or EOF declines.
Matching settings need no further prompt. Without both terminals, bare approve
refuses and names terminal approval only. A person using the terminal flow never types a hash.

`approve --json` or `ITOS_JSON=1` never prompts. `--no-json` overrides inherited JSON.
JSON approval emits one schema-1 object with `ok`, complete `problems` and `approval`.
Every approval holds a devcontainer configuration, which can hold `initializeCommand`,
`privileged`, `capAdd` or host mounts, so approval needs the person at a real terminal: any
`--fingerprint` refuses with `approve.terminal-required` (exit 1), regardless of its value
(malformed and stale values included) or an existing approval. The flag is kept; it approves
nothing. An egress allowlist or credential grant needs the terminal for the same reason.
Bare nonterminal or JSON requests use `approve.confirmation-required` and name
`itos container approve` at a terminal. Prerequisite failures take precedence.
Changes during review and concurrent replacement refuse a fresh
publication. Identity/state refusals exit 1, unavailable observations exit 3, and
uncertain durable publication exits 75. Exit 75 also reports lock contention:
`doctor`, `approve` and `run` share one private account lock, and a wait longer than
the 10-second call budget ends as `approval.state.busy` (`run.call-timeout` for `run`)
so the same command can be retried unchanged. The budget also covers the discovery scan
that follows the lock: a scan it interrupts is reported the same way, not as a refusal. Exit 3 `approval.state.unavailable` also
means the effective user has no local `/etc/passwd` record with an existing absolute home,
which the fixed account anchor requires; LDAP or SSSD-only accounts are refused rather than
guessed from HOME. It also reports a state location the account catalog retains that is gone,
and session, admission or intent records with no catalog beside them. A lost location refuses
doctor and approve on the account, whatever state location they select, until the host user
restores it or removes its record. `run` shows these as exit 1 `run.approval-invalid`,
`status` keeps working and `stop` exits 75. Reapproval cannot clear any of them;
[CONFIG.md](CONFIG.md) states each outcome and the recovery. Detailed rules are in
[approval.feature](../features/approval.feature).

The `allowlist-v1` review and plain status list every canonical host name and disclose
the proxy's handshake and logging limits. They also say that run cannot start this
profile yet. The profile binds the sorted allowlist and pinned proxy image; changing
any name or the proxy digest needs new consent. Offline retains `offline-v1`; changing
policy version also needs consent. Run's changed-approval diagnostic lists sorted
JSON-pointer paths, never their values.

When a home requests the OpenCode harness, each output shows it differently. `doctor --json`
gains no field: `approval.effective` carries the home object with
`harnesses: [{"name":"opencode","profile":"opencode-v1"}]`, `approval.differences` lists
`/home/harnesses` in the sorted order, and `approval.fingerprint` is the new digest. JSON
names the profile only; the environment is bound by the profile ID. Plain `doctor` and
bare `approve`'s review print the shared home disclosure, which then adds the line
`OpenCode harness: profile opencode-v1.`, one `NAME=value` line per profile environment
entry in sorted order and the disclosure sentences (where OpenCode keeps its state, which
configuration layers apply and which override the profile, that the image's other
`OPENCODE_*` defaults stay in effect and can redirect or turn off configuration layers,
who chooses the provider and model, which providers are reachable, and that no login is
delivered). Plain `doctor` prints no difference lines; only the review adds
`/home/harnesses: null -> [...]`.

When a home selects the Codex harness (`home: {storage: volume, harness: codex}`), `doctor --json`
again gains no field: `approval.effective` carries the home object with
`harness: {"kind":"codex","seed":"codex-v1","target":"/home/itos/.codex"}`, `approval.differences`
lists `/home/harness` and `approval.fingerprint` is the new digest. Plain `doctor` and bare
`approve`'s review print six lines after the home disclosure and before any OpenCode lines: the
seed and its target, that each run sets `CODEX_HOME` and rewrites only `config.toml`, what the seed
turns off, that other files under the target are hostile worker data kept for the next run, that
`CODEX_HOME` is reserved and that no login, network or credential grant is delivered. Only the
review adds `/home/harness: null -> {...}`. Until a run
can seed the home, `run` refuses the selection as `policy.home_harness` (exit 2) before any engine
connection; see [CONFIG](CONFIG.md#codex-harness-defaults).

An unsandboxed agent on the host can fake a terminal, which `--fingerprint` no longer
permits. Approval records what was approved, not who. See
[security.md](security.md).

## Implemented manifest inspection

`doctor --manifest-only` validates policy, the selected manifest and its requested
workspace directory. Ordinary doctor currently performs these same file checks.
Both refuse missing manifests rather than searching conventional locations or
choosing a worker. `--policy-only`, `--manifest-only` and `--credentials-only` are mutually exclusive.

## Checkout socket backend

Ordinary doctor (not `--policy-only`, `--manifest-only` or `--credentials-only`, which make no
Landlock query and no runtime lookup) names the checkout socket backend the host offers, so
the person sees it before approving. It runs once the checkout and engine inspections have
succeeded, whatever the image outcome, within the five-second engine inspection bound, and
observes afresh on every invocation; a checkout, host or engine refusal leaves no query and no
member. Landlock ABI 9 or later is chosen without consulting the engine; below that, or where
Landlock is absent (ENOSYS, EOPNOTSUPP), a path-based `runsc` runtime with the default host
socket policy selects gVisor. Doctor persists nothing about the selection.

JSON success adds `/inspection/checkout_sockets`, exactly
`{"backend":"landlock"}`, `{"backend":"gvisor"}`, `{"backend":"neither"}`
or `{"backend":"unknown"}`. None of them is a problem: backend detection
never sets `ok` or `inspection.ready` false and adds no exit. Plain
output adds one line after the image line, `checkout socket backend:
landlock`, `checkout socket backend: gvisor`, `checkout socket backend:
neither; late host sockets reachable` or `checkout socket backend:
unknown`, and still says "runtime isolation is not established".

Unknown means detection did not finish: the kernel's Landlock answer
could not be read or was not a usable ABI, the engine's runtime
inventory could not be read, a `runsc` runtime is registered that cannot
be identified as gVisor keeping host sockets unreachable, or the
five-second engine inspection bound ran out during detection. Doctor
reports no problem for any of these, because no run uses the backend
yet. Naming a backend is not enforcement: approve, run and status do not
use it yet, and it enters no fingerprint or approval record.

JSON success has `schema: 1`, `scope: "manifest"`, `ok: true`, `problems: []` and
`manifest` containing `valid`, `path`, all six `effective` fields, sorted `unused`
JSON pointers and `image_metadata`. File-only inspection reports metadata as
`{checked: false, present: null, unused: []}`. It does not contact an engine.
Manifest refusal returns 2, sets `manifest.valid: false`, omits `effective` and
reports typed problems with `file` and a decoded-key JSON pointer. Policy failures
short-circuit these checks and retain the policy rules and exits above.

The shared validator separately accepts inspected `devcontainer.metadata` as data;
there is no CLI or environment channel for injecting it. Label problems identify
`image` and `label` instead of `file`. Slice-3 will supply actual inspection data.
Accepted editor settings and metadata are unused, never executed or merged. See
[manifest.feature](../features/manifest.feature) for the complete profile and rules.
Configuration validity supplies neither host readiness nor approval.

### Credential metadata inspection

`doctor --credentials-only` parses policy and observes requested host source metadata
without reading credential contents, requiring a manifest, executing helpers, contacting
an engine or recording approval. It accepts policy versions 1, 2 and 3; no credentials
means an empty result with no source or mount-table calls. The
three explicit inspection scopes cannot be combined. JSON selection follows `ITOS_JSON`
and explicit `--no-json`, as with the other doctor modes.

The policy is the effective root's: absolute `ITOS_ROOT` when set, otherwise the working
directory, as ordinary doctor resolves it. This mode pins that root, reads
`itos-container.yaml` only through the pin and holds it until the sources are observed, so
the requests and the checkout boundary belong to one tree. A working directory
that differs from `ITOS_ROOT` is never read. A root that cannot be pinned refuses before any
policy is read with `doctor.checkout.root` (2), `doctor.checkout.unavailable` (3),
`doctor.checkout.path` (1) or `doctor.checkout.changed` (1), its `path` the root as given and
`credentials: []`, with or without grants. `--policy-only` and `--manifest-only` keep reading
the working directory.

Successful policy projection produces one `schema:1` JSON object with `scope:"credentials"`,
`ok`, `problems` and `credentials` (always an array). Each sorted grant has exactly `kind`,
its literal `source`, and the fixed target `/run/itos-container/credentials/<kind>`.
Source failures retain this list and located diagnostics; policy failures use the existing
policy envelope without partial data. There is no approval fingerprint or readiness claim.
Plain output names “Credentials only”, the same grants, and “Credential contents, manifest,
engine and approval were not checked”. Paths use the existing terminal escaping.

The [configuration contract](CONFIG.md#policy-version-3-credential-requests) defines the
metadata rules, bounds and refusal precedence. Ordinary doctor and approve accept version 3,
including a no-grant policy. They reuse the metadata observer before engine inspection,
after inspection and after terminal consent. Its root device and inode must equal the
retained policy pin, including in credentials-only mode. An observed mismatch refuses
with `doctor.checkout.changed` (exit 1), or `approve.changed` after consent.

Doctor help states “Filesystems other than ext4, btrfs and xfs give
credential.filesystem warnings, not refusals.” Ordinary and credentials-only doctor
add a top-level JSON array `credential_warnings` when warnings exist. Each entry
has `rule` (always `credential.filesystem`), `path` (the reported mount point)
and `filesystem`. After eight entries, `credential_warnings_omitted` gives the
number omitted. Both doctor modes and approve write the following lines to stderr
in plain and JSON modes. Quoted values use Go string quoting.

```text
itos-container: warning credential.filesystem "<path>" on "<filesystem>": credential exposure through filesystems other than ext4, btrfs and xfs is not checked
itos-container: warning credential.filesystem: <n> more filesystem warnings omitted
```

The second line appears only when entries are omitted. Doctor prints warnings after
credential problems and before approval problems. Approve prints them after its
result. Warnings leave the fingerprint, approval and exit code unchanged.

The hard-link scan of the checkout reads at most 128 entries per batch and has an
entry cap of 100,000, a depth cap of 64 (the checkout root is depth 0) and a time cap
of 10 seconds per scan. Passing a cap is a warning, not a refusal: the scan goes on
to the end and still refuses a multiply linked file or an unreadable directory
anywhere in the checkout. Ordinary doctor, approve and run write one line to stderr,
in plain and JSON modes, when any scan since the pin passed a cap. Quoted values
use Go string quoting; `<root>` is the selected checkout root.

```text
itos-container: warning checkout.scan-cap "<root>": the hard-link scan passed <caps> and went on to the end
```

`<caps>` lists the passed caps in this order, joined by `, `: `the 100000-entry cap`,
`the depth-64 cap`, `the 10-second cap`. The warning leaves the fingerprint, approval,
JSON stdout and exit code unchanged. Doctor prints it for its one inspection; approve
once for the review inspection and the inspection after consent together; run as soon
as its preflight inspection returns, before any other line it writes. Run's own
ten-second limit on each finite call still ends a slower run scan.

Ordinary doctor/approve reject an effective root or selected state root above 4095 UTF-8
bytes with `doctor.checkout.root` or `approval.state.location` (exit 2). Both message and
fix name the limit. Root text is checked before policy pinning; state text after valid
policy and before boundary/source observation. The selected state's length includes
`/itos-container`. These checks also apply without grants.

Any credential grant requires plain output and terminal stdin and stdout. Every supplied
`--fingerprint`, including empty, malformed or already matching, refuses after readiness
with `approve.terminal-required`; bare redirected or JSON approval reports
`approve.confirmation-required`. Both fixes name bare `itos container approve` at a
terminal. An unchanged terminal approval shows its grants and disclosures without another
prompt or record rewrite. An unsandboxed host agent can fake a terminal: approval records
what was approved, not who.

Review lists sorted kinds and JSON-escaped literal source paths, with the variable name for a
`claude-token`, the shared directory and its mount target for an `agy-login`, the mounted directory
for a `codex-login`, the mount target for a `pi-login`, and a refusal for any other kind. For a `codex-login` it says the login is
shared, not copied, and names the Codex install the product adds with its version and SHA-256. It
explains that the workload will be able to
read the token's value as that environment variable, that approval does not limit token
provider permissions, and that each run reads the current source bytes when it starts and gives
them only to the environment of the devcontainer `exec` calls, so lifecycle hooks that run
during `up` see no token. The token's original source is never written. Workload output and traffic are not redacted. With an allowlist, credential
bytes can reach any allowed host; even a refused hostname can contain credential bytes
and is kept in proxy and host refusal logs. Credential absence from those logs is not
established. Help previews these prospective limits.

`status` shows the protected session snapshot's exact frozen grants, even when current
requests, approval or source files disappear. It reads none of those mutable inputs and
never supplies grants missing from an invalid snapshot. No-grant JSON entries keep their
previous shape. Plain status labels disclosures with the session ID and omits approval's
temporary run warning.

When a session recorded filesystem warnings, its status JSON entry includes
`credential_warnings` and, when positive, `credential_warnings_omitted` with the
same shapes as doctor. Plain status follows the credential grant lines with
the recorded warnings. Status reads them from the protected intent record.

```text
session <id> warning credential.filesystem "<path>" on "<filesystem>": credential exposure through filesystems other than ext4, btrfs and xfs was not checked
session <id> warning credential.filesystem: <n> more filesystem warnings omitted
```

Run delivers an approved `claude-token`, `agy-login`, `codex-login` and `pi-login`, and refuses
`github-token`; see [Headless Claude Code](#headless-claude-code),
[Headless Antigravity](#headless-antigravity), [Headless Codex](#headless-codex) and
[Headless pi](#headless-pi). File-only scopes accept its requests
without inspecting the named host files.

### Headless Claude Code

Run Claude Code headless with the approved setup-token, from a checkout whose version-3
policy lists one `claude-token` grant and an allowlist naming the Anthropic hosts:

```sh
itos container run -- /bin/sh -c 'set -e; CLAUDE_CODE_OAUTH_TOKEN="$(cat /run/itos-container/credentials/claude-token)"; export CLAUDE_CODE_OAUTH_TOKEN; exec "$0" "$@"' claude -p "<prompt>"
```

The workload, not the controller, reads the file and exports the variable Claude Code
reads headless. `$(...)` strips every trailing newline, and `set -e` stops before the
harness starts if the read fails. The token never appears in the container's
configuration, records, status or logs. The image is the manifest's digest-pinned image,
and the allowlist must name the Anthropic hosts. The person's smoke record is
[slice-65-claude-smoke.md](proof/slice-65-claude-smoke.md).

### Headless Codex

**Use this grant only for your own repositories and workloads that you trust.** The workload can
change the directory that holds your login, so it can replace `auth.json` there with a symbolic
link to another path. Codex on the host follows `~/.codex/auth.json` through that chain when it
saves a login, so a later refresh can overwrite a different file on the host, any that your user
can write, with the login. This can happen after the run has ended. The next run refuses the
link (`credential.symlink`), but nothing stops the host's Codex from following it, or restores
the overwritten file. This consequence is accepted; the product has no guard against it.

A run with a `codex-login` grant runs Codex with the person's own ChatGPT login, shared with
the host. The product adds Codex 0.177.3 to the image from its release package
(`codex-package-x86_64-unknown-linux-musl.tar.gz`, SHA-256
`385ad23ba6e5c83fecd3dba8e01f03b1aa3f86d183e0828a0e7af8699f0db850`, checked before anything is
installed), kept whole with its helpers under `/usr/local/lib/itos-container-codex`. It adds
nothing when a key of the project's `features` has `codex` as its last path element. The image
needs a way to fetch HTTPS while it is built (`curl`, a Node that has `fetch`, or `apt-get`), and the package is
for x86_64 only.

The Codex install downloads with network access while the image is built, even in offline mode.
Offline mode applies to the running workload, so Codex cannot reach OpenAI there. See
[Network during image builds](#network-during-image-builds) for what you need to trust.

Prepare the login once on the host, with no Codex running:

```sh
mkdir -m 0700 ~/.codex-login
mv -T --update=none-fail ~/.codex/auth.json ~/.codex-login/auth.json
chmod 600 ~/.codex-login/auth.json
ln -sT ~/.codex-login/auth.json ~/.codex/auth.json
```

The `mv` is for an absent destination only: with a login already at
`~/.codex-login/auth.json` it fails and changes nothing. The host's Codex follows the link when
it saves. `codex logout` removes the link only, and a later login writes a plain file in
`~/.codex`; decide which login to keep, move the other away, and run the `mv`, `chmod` and `ln`
again. Keep nothing else in `~/.codex-login`: the workload can read and change every file
there, and `doctor` warns (`credential.extra-files`) when there is more than the login.

The policy:

```yaml
version: 3
manifest: .devcontainer/devcontainer.json
network:
  mode: open
credentials:
  - kind: codex-login
```

Then `itos container approve` at a terminal, and:

```sh
itos container run -- codex exec "<prompt>"
```

The command's `CODEX_HOME` is `.codex` in the run's private home, over any value the project
or `--env` sets. Its `auth.json` links to the mounted login, so a refreshed login is saved on
the host, and its `config.toml` turns off Codex's own sandbox (the container is the sandbox),
update check, analytics and plugins. Codex's default approval policy stands. Sessions end with
the run. The person's smoke record is
[slice-109-codex-smoke.md](proof/slice-109-codex-smoke.md).

### Headless pi

Run pi headlessly on your own pi login, from a checkout whose version-3 policy is:

```yaml
version: 3
manifest: .devcontainer/devcontainer.json
network:
  mode: open
credentials:
  - kind: pi-login
    source: ~/.pi/agent/auth.json
```

After `itos container approve`:

```sh
itos container run -- pi -p --model <provider/model> "<prompt>"
```

The result is on stdout. Open mode is for logins of the existing providers (Anthropic, OpenAI) only:
another provider needs the allowlist, which this run path does not apply yet.

**Install.** When no key of the configuration's own `features` has `pi` as its last path element, the
product adds pi 1.4.0 at `up` with a local feature of its own, kept outside the checkout: the npm
package `@earendil-works/pi-coding-agent`, whose tarball is checked against
`sha512-Z41LpZ3yYHSC/UUps6Mr39UMFPwH8elhJBG9DY1P7kuzsE5qSK/6eMj2EHzO5evJRQWLbKSqUMw+4nCNtIyiQg==`.
The package has no shrinkwrap, so its dependencies are not pinned. The image needs Node 22.19 or
later and npm. The approval records the version and the integrity. A pi that the image or a Dockerfile
installs is not detected. With the install, the run's configuration is a copy kept in the product's
own state, and that copy is the CLI's workspace folder, so an `initializeCommand` runs there; the
checkout is still what the container mounts.

**Login.** The login file alone is mounted read-write at `/run/itos-container/credentials/pi-login`.
`PI_CODING_AGENT_DIR` is `.pi/agent` in the run's temporary home, where `auth.json` links to that
file; the product's value replaces the project's and a `--env` value. pi writes the host's file in
place. Settings and sessions of the host's pi folder are not shared, and a run's sessions end with it
unless you keep them with `--mount <directory> --env PI_CODING_AGENT_SESSION_DIR`.

**Trust.** Use this grant only with repositories and workloads you trust. The workload can change
`auth.json`, and pi can run an entry there as a command, so a later `pi` on your host would run it as
you. Every run that uses the grant says so on standard error before the container starts anything:

```text
warning: Use pi only with repositories and workloads you trust. The workload can edit your shared auth.json so that pi later runs a command as you on the host.
```

Standard output stays the command's own, and the run asks and refuses nothing more.

**What you accept.** The file holds every provider pi is signed in to, so the workload gets all of
them. pi locks the login beside the path it was given, so the host's pi and the container's do not
lock each other out: both refreshing at once can lose a new token, and you then sign in again. A login
entry whose key is a command or an environment reference is resolved inside the container.

pi 1.4.0 has no native ACP mode (`--mode` takes `text`, `json` or `rpc`), and no adapter is provided.

The person's smoke record is [slice-117-pi-smoke.md](proof/slice-117-pi-smoke.md).

### Headless Antigravity

Run the unmodified Antigravity CLI (`agy`) headless or over ACP on the login your host's `agy`
keeps, from a checkout whose version-3 policy lists an `agy-login` grant. The entry takes no
`source`: it always names `~/.gemini/antigravity-cli/antigravity-oauth-token` under your account
home, and the file must exist and pass the source checks. For your own repositories on open
egress, which reaches any host on port 443, your own network included:

```yaml
version: 3
manifest: .devcontainer/devcontainer.json
network:
  mode: open
credentials:
  - kind: agy-login
```

```sh
itos container approve
itos container run -- agy -p "<prompt>"
itos container run -- agy acp
```

**Use this only for your own repositories, never for untrusted code, until a narrower mount
exists.** The run binds the whole `~/.gemini/antigravity-cli` directory read-write at
`/run/itos-container/credentials/agy-login`, and `~/.gemini/antigravity-cli` in the run's home is
a link to it. The workload can read or change your past conversations, logs, login and the
settings your host's `agy` reads later.

A login refreshed in the container is saved to the login file only. A host `agy` that uses the
system keyring keeps reading the keyring's copy, and whether Google rotates the refresh token, which
would leave that copy unusable, is not known. No keyring reaches the container.

The run adds `agy` 1.5.27 to the image from
`https://github.com/google-antigravity/antigravity-cli/releases/download/1.5.27/agy_cli_linux_x64.tar.gz`
and checks the archive's SHA-256,
`7265b9b1ce68fce4e5b29e12bcfbb2c67a04c675d5b1f7698ed6d693e93422d2`, before installing it, adding
CA certificates when the image has none. The install needs an apt-based image when it has to add
them. Approval records the version and the SHA-256, so a release of the product with another pin
asks again. The install is a local feature of the product's own in a kept copy of the
configuration; nothing is written to the checkout. If a lifecycle hook leaves a file, or a
directory that holds anything, at the run home's `~/.gemini/antigravity-cli`, the run fails its check
and does not delete it. The person's smoke
record is [slice-118-agy-smoke.md](proof/slice-118-agy-smoke.md).

The `agy` download is the Linux x64 archive and supports Linux amd64 only. ARM support is out of
scope.

The `agy` install downloads with network access while the image is built, even in offline mode.
Offline mode applies to the running workload, so `agy` cannot reach Google there. See
[Network during image builds](#network-during-image-builds) for what you need to trust.

## Names, help and arguments

These are design requirements, not assertions that the container commands exist:

- Use a short lowercase executable name, lowercase dash-separated subcommands, singular
  noun groups and imperative actions. Avoid overlapping or ambiguous names. Do not add
  an implicit action or accept subcommand abbreviations; an alias requires an explicit
  specification (POSIX, CLIG, COBRA).
- Show help for the bare executable, `--help`, `help <command>`, `<command> --help` and
  `-h` within the extension's arguments. Help goes to stdout with exit 0; groups name
  their subcommands. Include safe examples, the
  [issue-report address](https://github.com/donvargax/itos-container/issues), JSON shape
  or its documented exception, and exit codes (CLIG, GNU-HELP).
- `--version` and `version` print the same first line, `itos-container <version>`, and
  `commit <full commit id>` when known (GNU-CLI, GNU-VER). An unknown command exits 2;
  suggest the intended command when possible.
- Give flags long names and reserve short names for common options. Use standard names
  when applicable, consistently across commands. Flags modify an action rather than
  select another one; mentioning a conventional flag does not add it to the interface.
- Accept `--flag=value` and `--flag value`. Refuse unknown flags, missing values,
  switch values and repeated once-only flags with exit 2. Bind a value only to its
  option and never give an option an optional value. Validate every argument before
  using it. Keep declarations in a shared command model (CLIG, POSIX).
- Accept wrapper flags in any position within the extension's arguments before its
  workload separator. `--` ends wrapper options; the workload may itself contain
  `--help`, `--json`, `-` or more separators. Where a control command specifies stream
  input/output, `-` means stdin/stdout; it does not bypass required policy validation.
- Prompt only when stdin and stdout are terminals. Specify explicit noninteractive
  inputs before introducing a prompt; never treat a missing terminal as consent.
  Approval must remain a deliberate host-user action, not a general force override.
- Do not make CI depend on a network update check. An eventual check needs an opt-out;
  this rule creates no update-check feature (CLIG).

## Output and the contract with scripts

Scripts rely on exit codes, structured output excluding `message` and `fix`, and the
data of written files. Plain output, messages, fixes and file comments are for people
and may change. Stable rule IDs and their meanings are part of the structured contract
(itos and itos-cc). Do not turn prose into a second machine interface.

For planned noninteractive control commands, `--json` or inherited `ITOS_JSON=1`
requests exactly one stdout object with `schema: 1`, `ok` and typed problems on failure,
including usage/configuration failures. JSON schema 1 evolves by adding compatible
keys. Each problem carries a stable dotted lowercase `rule`, its own `exit`, and
human-readable `message` and `fix`. Subject fields sit beside these as flat members;
`rule`, `exit`, `message` and `fix` are reserved. Behaviour specifications must define
the exact problem IDs and multiple-problem exit mapping; none are invented here.

Main control output goes to stdout; diagnostics, logs and progress go to stderr. If
plain output resembles data, direct scripts to JSON with a stderr hint. Error lines
start with `itos-container:` and explain the problem and next action, without dumping
raw commands or secrets (GNU-ERR, CLIG). Use no colour. `NO_COLOR` is a presentation
convention, not authority to forward host variables to a worker.

The pilot's proposed exception is to **refuse JSON mode for interactive `run` and
`exec`**, including inherited `ITOS_JSON=1`, before workload startup. Never mix workload
terminal output with a JSON object. Specify that refusal's diagnostic in its behaviour
scenarios; this document does not assign it a new rule ID.

### Wrapper and workload exit codes

The sources disagree. itos and its extension conventions retain the following
wrapper codes, which the pilot binds this project to:

| Code | Wrapper meaning |
| --- | --- |
| 0 | Success. |
| 1 | Policy or check refusal. |
| 2 | Usage, configuration or unknown-command error. |
| 3 | Missing environment requirement. |
| 70 | Unclassified internal error. |
| 75 | Temporary failure that may succeed when repeated unchanged. |
| 77 | `run` found its approval missing or changed with no review terminal; it printed the review and started nothing. |

itos-cc's newer [Square-style codes](https://github.com/square/exit) use 80 for
usage/configuration, 81 for unknown commands, 82 for missing requirements and 100 for
internal errors, with interrupt 130 as its own additional decision. Those numbers and
its precedence/signal rules are not adopted here merely because its guideline is newer.

Once a workload starts, preserve its exit status. Report cleanup errors separately;
if the workload succeeds but required cleanup fails, return nonzero and retain owned
recovery information. The inherited rule against passing through helper-tool codes
does not override workload exit preservation. A workload's numeric status need not
mean the same thing as a wrapper code. Exact cleanup, timeout, signal forwarding and
cancellation outcomes require scenarios; no new code is chosen here.

Classify controller/helper failures deliberately. Keep exit codes, JSON, problem IDs
and their mapping in the UI, never the domain. Help and tested behaviour must agree on
the codes they promise. Existing counting behaviour is unchanged.

## Compatibility and completion

### Retained harness homes

An approved `home: {storage: volume}` gives repeated runs of one checkout a
private persistent home. Ordinary session cleanup and `stop <session-id>` retain
it. `status --homes [--json]` reads the current user's protected catalog, including
obsolete bindings and tombstones, even outside the original checkout. It neither
scans the daemon for unrecorded volumes nor reads home contents. Select the
original local daemon to inspect an entry from another engine.

`stop --home <full-home-id> --reset` retires that generation and reserves one
empty successor for the next approved run. `--delete` retires the generation and
disables its scope until a separate consented reset. Both review permanent data
loss and require terminal y/N consent; there is no `--yes`, force or bulk route.
JSON results stay on stdout and terminal review goes to stderr. Agents must not
use these operations on real retained homes.

A session claim blocks home retirement until ordinary session stop confirms
cleanup. Its diagnostic names the exact session and original state-root selection.
An interrupted action retains its exact home ID and action as a retry, requiring
fresh consent. Repeating a completed action cannot affect its successor. Missing
storage is never recreated implicitly, and toggling policy does not undo deletion.

### OpenCode harness request

`home: {storage: volume, harnesses: [opencode]}` also binds the `opencode-v1` worker
environment (see [CONFIG](CONFIG.md#opencode-harness-profile)). Ordinary `doctor` and bare
`approve` show, before any consent, the harness, its profile, every environment name and
value, that OpenCode's global configuration, data and state live in `/home/itos`, that the checkout's own OpenCode configuration applies, that managed configuration in the approved image overrides the profile, that the image's
other `OPENCODE_*` defaults stay in effect and can redirect or turn off configuration
layers, that the argv and the checkout choose the provider and model, that a provider is reachable only
through the approved allowlist (for an offline policy, that none is) and that no OpenCode
login is delivered. The sorted differences list `/home/harnesses`. Adding or removing the
harness needs a fresh approval, and `run` reports the mismatch as `run.approval-changed`
at `/home/harnesses` before any engine connection. Run adds no flag, model, prompt or
wrapper: `opencode --standalone run --format json` is the person's own argv, and its JSON
event lines reach stdout unchanged while run's diagnostics go to stderr. Run starts no
OpenCode, claims no OpenCode compatibility and delivers no login.

Local contracts cover these decisions. Native isolation and initialization remain
subject to the CI engine scenarios at the pushed head.

### Compatibility rules

Renamed commands/flags, changed exit codes and incompatible structured/file data are
breaking changes. Group ready breaking changes and document migration; use a major
release from 1.0 and a minor release before 1.0, as the newer upstream guidance does.
Avoid compatibility shims: before v1 drop a retired name; from v1 a retired name can
refuse with exit 2 and identify its replacement rather than execute an old interface.
No upstream previous-release checker or other compliance machinery is claimed to run
here. New behaviour needs this repository's scenario-first work and existing gates.

Preserve the inherited completion design: `completion <shell>` emits a short stub for
bash, zsh, fish or PowerShell that calls the same executable's hidden `__complete`.
Use the command model rather than a second command list. Completion receives words
after the executable, with an empty final word indicating a new word; it emits one
candidate per line and one final `:files` or `:none` instruction. Document installation
in the stub. Suggest declared commands, flags and values only; do not inspect or execute
checkout policy to generate candidates. This does not claim completion of future
container commands before their implementation.

Update these rules with a specified interface change. The version 1 policy schema is
specified. Approval identities and canonical state are specified and implemented by
slice-4; lifecycle and runtime enforcement remain with the later milestone slices.
[CONFIG.md](CONFIG.md) records the configuration boundary.
