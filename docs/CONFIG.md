# Configuration format guidelines

These are format and validation requirements for the planned `itos-container.yaml`
sandbox policy. The [charter](charter.md) selects the milestone from the binding
[pilot contract](plans/container-pilot.md); they take precedence over upstream
examples. Strict policy validation is implemented through `doctor --policy-only`, and
policy plus manifest validation through `doctor --manifest-only`. A policy can request an
exact host-name egress allowlist (version 2 below); terminal approval binds it and run
uses that frozen list through the owned proxy. The inherited count, version and
completion commands remain. Ordinary doctor inspects host readiness and approval.
Explicit approval is implemented;
runtime support requires the corresponding CI engine evidence.

The milestone is an offline owned run with no network, an approved hardened container,
the checkout as its only host mount, a non-root identity and owned cleanup. Linux amd64
with native Docker is a target requiring passing runtime evidence, not a supported-host
claim. A version-2 allowlist run starts an owned proxy and isolated internal network.
Ordinary doctor, approve and run share readiness checks and effective settings. Version 3 adds
named credential requests and metadata-only inspection, without approval or delivery.
Credential delivery/accounts, network Git, LAN ingress, Compose and other platforms
remain deferred. Describing the wider pilot does not authorize its later slices or settle an open security decision.
Real-engine scenarios run only in CI.

Files owned by other tools retain their formats: `itos.yaml` configures core itos's
workflow, and the restricted `devcontainer.json` is JSON-with-comments, not YAML.
Container policy keys do not belong in `itos.yaml`. The host's `ITOS_CONFIG` names core
configuration, never the sandbox policy; [CLI.md](CLI.md) describes the extension seam
and the limits on flags and environment settings.

## Sources and comparison

Compared on **2026-11-04**, using each inspected main revision and the last commit
that changed each guideline, not the arrival date of a local copy:

| Project and inspected revision | Pinned sources | Last guideline changes (UTC) |
| --- | --- | --- |
| itos, `772cef549d90b9cca7170a2252ad85fc09bd880a` | [CLI](https://github.com/donvargax/itos/blob/772cef549d90b9cca7170a2252ad85fc09bd880a/docs/CLI.md), [extension protocol](https://github.com/donvargax/itos/blob/772cef549d90b9cca7170a2252ad85fc09bd880a/docs/extensions.md) | CLI: `50dfa0bcc8c0632aaa0d0041206e2c97cf9ae24f`, 2026-10-27 03:01:23. No CONFIG.md at this revision. |
| itos-cc, `9361616f7204a236e809417726ad107ca4f9b805` | [CLI](https://github.com/donvargax/itos-cc/blob/9361616f7204a236e809417726ad107ca4f9b805/docs/CLI.md), [CONFIG](https://github.com/donvargax/itos-cc/blob/9361616f7204a236e809417726ad107ca4f9b805/docs/CONFIG.md) | CLI: `8a3f31cd899be858fa7eaea02ce9f05572d54346`, 2026-10-27 10:10:36. CONFIG: `405b36205f8a38a27260f69afe554412015077ec`, 2026-10-27 06:39:05. |
| itos-template, `1533aee2ea3331816e793faaeaabd3f55f83bcaa` | [CLI](https://github.com/donvargax/itos-template/blob/1533aee2ea3331816e793faaeaabd3f55f83bcaa/docs/CLI.md), [CONFIG](https://github.com/donvargax/itos-template/blob/1533aee2ea3331816e793faaeaabd3f55f83bcaa/docs/CONFIG.md) | CLI: `79301eba51b9768a27906c720e39c49b08491e67`, 2026-10-12. CONFIG: `2d8bc3da85fd0aa8b6cc86f2b40b526c9726ffd3`, 2026-10-07. |

itos-cc has the newest edits. Adopt its separation of format policy from implemented
loader behaviour and retain strict JSON-data validation. Its loader's compatibility
exceptions are project-specific, not sandbox permissions. The inherited CONFIG.md
matched the template copy; CLI.md retained older render/merge guidance and lacked the
template's later pre-v1 compatibility rule. Upstream decision numbers and implementation
gaps are not local specifications or evidence.

These rules retain donvargax's attribution and the owner's configuration principles,
carried through itos-template and itos-cc. The owner permitted reuse of itos and
itos-template infrastructure here under AGPL-3.0; preserve original and dependency licenses
and notices. See [LICENSE](../LICENSE) and [CONTRIBUTORS.md](../CONTRIBUTORS.md).

| Key | External guideline source |
| --- | --- |
| K8S | [Kubernetes API Conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md), including lists of named objects and primitive types. |
| AIP | [Google API Improvement Proposals](https://google.aip.dev), especially 126 (enums), 140 (names), 180 (compatibility) and 193 (errors). |
| CLIG | [Command Line Interface Guidelines: configuration](https://clig.dev/#configuration). |
| JSON | [RFC 8259](https://www.rfc-editor.org/rfc/rfc8259), the JSON data model. |
| YAML | [YAML 1.2.2](https://yaml.org/spec/1.2.2/), data syntax subject to the restrictions below. |
| SCHEMA | [JSON Schema](https://json-schema.org), for a versioned editor and producer contract. |
| OWNER | The owner's visible-defaults, explicit-values and no-embedded-language principles, attributed in the pinned upstream guides above. |

## Requests, approval and frozen sessions

Treat the checkout policy and restricted manifest as **untrusted requests**. Neither
authorizes itself. Keep these project requests under version control; approval and
session records belong outside the checkout. `doctor`, `approve` and `run` must share
strict parsing, validation and effective-value resolution without executing checkout
code or repository helpers.
Host-user approval is explicit, held in host-owned state outside the writable checkout,
and covers the reviewed effective policy and supported manifest settings. Include
effective defaults and applicable differences from prior approval in that review.
Bare terminal approve reviews settings and changes, asks y/N, and remembers approval
until settings change. Every approval holds a devcontainer configuration, so approval needs
the person at a real terminal: any `--fingerprint` refuses with `approve.terminal-required`
and guidance to use bare `itos container approve`. The flag is kept and approves nothing. An unchanged matching terminal approval needs no new prompt.
State uses canonical JSON SHA-256 under absolute
`$XDG_STATE_HOME/itos-container`, falling back to `$HOME/.local/state/itos-container`
when XDG_STATE_HOME is absent or empty. A relative nonempty XDG_STATE_HOME refuses, and so
does a relative HOME when XDG_STATE_HOME is absent or empty, and a selection whose path is
not valid UTF-8. Doctor and approve report `approval.state.location` (exit 2); run refuses
as `run.approval-invalid` (exit 1) before starting resources.
Managed directories are owned mode 0700 and records mode 0600. A record with a second
link is `approval.state.unsafe`, except when the other link is the `.intent-<hex>.tmp`
file that a controller killed while publishing the record left beside it: that record is
read as usual and the leftover is ignored. One active generation
supersedes the previous approval; an old historical record cannot authorize a run.
Independently of that selection, the first approve or run also creates one fixed account
anchor, `<account home>/.local/state/itos-container`, even when XDG_STATE_HOME is set. Its
`coordination` directory (mode 0700) holds the private `control.lock` (mode 0600) and a
catalog of every state location selected on the account, so commands keep one common
exclusion across HOME and XDG_STATE_HOME choices. The account home is the home field of
the effective UID's local `/etc/passwd` record, never HOME, USER or LOGNAME. The field is
normalized by path cleaning (`/account/./home/` reads as `/account/home`). The home must
exist, must not be `/`, must be an absolute path of valid UTF-8 with no symbolic link in it
(a home reached through `/home -> /var/home` refuses as `approval.state.path`), must be
owned by that user and must not be writable by group or others (`approval.state.unsafe`
otherwise); it may be mode 0755 or 0750. XDG_STATE_HOME does not bypass any of this,
because the anchor is independent of it. An account with no local `/etc/passwd` record,
such as one served only by LDAP or SSSD, or whose home is missing, relative, `/` or not
valid UTF-8, cannot use doctor, approve or run. Doctor and approve refuse with
`approval.state.unavailable` (exit 3); run refuses as `run.approval-invalid` (exit 1),
whose advice to approve cannot help. Doctor never creates the anchor; its policy-only and
manifest-only modes never read it.

The catalog keeps every location until the host user removes its record. Once a location
is cataloged, losing it affects the whole account, not only commands that select it. A
directory that is gone or unreadable is `approval.state.unavailable`, and one recreated at
the same path is `approval.state.path` (exit 1), because the catalog binds the original
directory's inode. Doctor and approve report those rules, exit 3 and exit 1. Run reports a
recreated directory as `approval.state.path` and a missing one as `run.approval-invalid`
(both exit 1; the second one's advice to approve cannot help). The `approval.state.path`
diagnostic for a recreated directory names the changed directory, the first recorded
ancestor from `/` whose identity differs, and the entry to move aside: the location's
record under the coordination directory, or the whole fixed tree when the coordination
directory itself was replaced. JSON adds the changed path as `path`. The product moves
nothing; the host user does, after confirming that no worker uses that state, and then
inspects again with `itos container doctor`. `status` takes no control
lock and keeps working. `stop` still removes the worker of a session in a surviving
location, then cannot record its completion and exits 75 (`recovery.temporary`). For
example, after `XDG_STATE_HOME=/tmp/x itos container approve` and a reboot that clears
`/tmp`, doctor and approve exit 3 and run exits 1, whatever state location they select.
The product never forgets, relocates or repairs a
location, and approving again cannot help. If the directory cannot return under its
original identity, the host user, after confirming that no worker uses that location,
removes its record from `<account home>/.local/state/itos-container/coordination`. Each
record is a small JSON file whose `path` field names its location; keep `control.lock`
and `self.json`. The next approve at that path enrolls it afresh.

Records with no catalog beside them, such as state from v0.1.0, refuse with
`approval.state.unavailable` (exit 3): an `admission`, `sessions` or `intents` directory
with entries in a tree while `self.json` is absent. The check covers two trees, the
selected one and the fixed account tree. Entries in the selected tree refuse that
selection only, so another XDG_STATE_HOME works. Entries in the fixed tree, which is also
the default selection when HOME is the account home, refuse every selection, so choosing
another XDG_STATE_HOME does not help. The product never adopts or repairs them. The host
user, after confirming that no worker uses them, moves those directories out of the
tree; the next approve then creates the catalog.

The effective UID supplies host identity, independently of HOME or user environment.


`run` must refuse missing or malformed policy, unsupported options, invalid values and
absent, mismatched or superseded approval before starting resources. Missing policy or
manifest must never fall back to unrestricted startup. A valid file alone is not an
approval. Use a frozen effective session configuration in trusted material the worker
cannot alter; do not re-read newly edited values as authorization during startup.
Editing checkout files or recording another approval cannot widen a live session.
New permissions require a new approved run after stopping the old session.

The restricted manifest describes one image-based worker under the same boundary.
It cannot authorize host commands, builds, Features, Compose services, extra mounts,
runtime security flags, host environment interpolation or credential sourcing. It
cannot configure or replace the trusted guard/proxy or independently publish ports.
Image metadata must not introduce unreviewed commands, identity or permissions.
The inspection profile below specifies supported fields, JSON-with-comments syntax
and metadata treatment. No lifecycle hook is accepted while its runtime semantics
remain open. No Dev Containers CLI fallback is authorized.

## Format policy

The requirements below guide behaviour specifications. Slice-5 selects the maintained
`go.yaml.in/yaml/v4 v4.0.0` node parser, pinned in go.mod/go.sum, for its scanner depth
hook. This supersedes slice-1's runtime v3 selection; tooling retains its independent
v3 pin. The adapter still constrains scalar meanings to YAML 1.2 core and validates
structure before projection. Upstream MIT/Apache notices are preserved in
THIRD_PARTY_NOTICES.md and releases. Manifest parsing uses the separately pinned HuJSON parser described below.

### Implemented version 1

`doctor --policy-only` reads exactly `itos-container.yaml` in the effective working
directory, without searching parents or using `ITOS_CONFIG`. The policy must be a
regular file of at most 65536 bytes (64 KiB). The reader opens without following
the final symbolic link, checks the opened file, and bounds the actual read even
if it grows. Symbolic links (including dangling links), non-regular files and
oversized input report `policy.unreadable` with exit 3 before parsing. This does
not establish checkout identity or approval-time substitution protection.

Before YAML decoding, source lines beginning with `%`, optionally after a
byte-order mark, are refused with one root `policy.syntax` problem and exit 2.
This reserves directive lines, including `%TAG` and `%YAML`, so a tag prefix
cannot be expanded into every node before the representation limits run. The
check covers the entire input, including later documents and all YAML line
breaks (LF, CR, CRLF, NEL, LS and PS). The restriction also applies to multiline
quoted scalars: indent a continuation line containing literal percent text.
Inline and indented percent text and permitted built-in tags remain supported.

During scanning, at most 32 flow collections may be open and at most 32 block
collection indentation levels may be active. Both limits apply independently,
including collections used as keys; literal punctuation in quoted text, block
scalars and comments consumes neither. The parser stops on the first excess,
even in an unfinished document, with one root `policy.complexity` problem and
exit 2. Syntax encountered first remains `policy.syntax`; the whole-source UTF-8
and directive checks precede parsing. These are structural bounds, not RSS/CPU
quotas or worker timeouts.

After the first document completes, before requesting a second document, a
preflight limits its representation to 32 levels and 2048 nodes. The root is depth 1;
mapping keys, mapping values and sequence elements each count as nodes one level below their
parent. Alias references count once without following their targets; the document
wrapper does not count. The sum of representation path lengths is also limited
to 65536 bytes after JSON Pointer escaping. The root path is empty; scalar mapping
keys extend both their key and value paths with their decoded spelling regardless
of type, while complex keys add no component. Sequence elements append their
decimal index. Count each full path, including ancestors and slash separators;
scalar values do not extend paths. This conservative budget bounds repeated
diagnostic locations, including shallow aliases below long keys, without
constructing path strings. Any excess reports one `policy.complexity` problem at
the root with exit 2, before diagnostic collection or value conversion.

Only a first document within budget permits checking for another document, using
the same bounded parser. A complete second document reports
`policy.multiple_documents`; a stack excess while reading it reports
`policy.complexity`. No policy values are constructed from the second document.

Successful human output escapes manifest controls, quotes and Unicode line
separators using Go string escapes without outer quotes. Printable Unicode stays
readable; JSON retains the original decoded manifest value. The
[versioned schema](schemas/itos-container-v1.schema.json) describes the closed data
contract; the YAML restrictions below also apply. The complete behaviour is specified
in [policy.feature](../features/policy.feature) and [parsing.feature](../features/parsing.feature).

| Key | Type and requirement | Default |
| --- | --- | --- |
| version | Required integer, exactly 1; integral numeric spellings are equivalent | None |
| manifest | Required nonempty literal relative path, such as .devcontainer/devcontainer.json | None |
| network | Optional closed object containing only mode | {mode: offline} |
| network.mode | Optional string, exactly offline | offline |

Null never means omission. Paths use slash separators and preserve spaces and Unicode.
Absolute or drive-qualified paths, backslashes, empty/dot/dot-dot components and ASCII
controls are refused. There is no trimming, expansion or referenced-file read in policy
inspection. Structural errors prevent schema projection; an invalid version prevents
interpreting other fields. Independent version 1 errors are collected. No partial
effective policy is returned. Safe filesystem identity belongs to the later host slice.

### Implemented version 2

Version 2 is version 1's closed object with a wider `network`, so a policy can request
egress to named hosts. A new key needs a new version (rule 7), and version 1 keeps its
written meaning in every command: its `network` still accepts only `offline`, and a
version 1 file naming `allowlist` or `allow` is refused. The
[versioned schema](schemas/itos-container-v2.schema.json) sits beside version 1's. The
policy only requests: it does not approve a route, start a proxy or open a network.

| Key | Type and requirement | Default |
| --- | --- | --- |
| version | Required integer, exactly 2; integral numeric spellings are equivalent | None |
| manifest | As version 1 | None |
| network | Optional closed object containing only mode and allow | {mode: offline} |
| network.mode | Optional string, exactly `offline` or `allowlist`; never case folded | offline |
| network.allow | List of strings. Required and nonempty when mode is `allowlist`; refused, even when empty, in offline mode | None |

```yaml
version: 2
manifest: .devcontainer/devcontainer.json
network:
  mode: allowlist
  allow:
    - api.example.com
    - registry.example.org
```

Offline stays the default, so `{version: 2, manifest: a.json}` is the same offline
request as version 1's, and its effective network is `{mode: offline}` with no list. A
list in offline mode is refused so that a forgotten mode cannot look like a granted
list; its entries are not interpreted. An absent list in allowlist mode is
`policy.required`, a list of the wrong type is `policy.type` and an empty one is
`policy.allow_empty`. A wrong mode, or a mode of the wrong type, reports only the mode,
whatever the list beside it holds: allow means nothing without a mode. Entries are
strings, not objects, because per-destination settings would need a new version.

Each entry is checked in this order. The check is lexical: there is no DNS lookup, no
public-suffix list and no list of special names. What a listed name may resolve to
belongs to whatever enforces the list, so a name such as `host.internal` is not refused
here.

1. At most 1024 bytes of decoded UTF-8, before any mapping, because punycode encoding is
   quadratic in the name. Only ignored code points can reach the limit with a valid name.
2. `golang.org/x/net/idna` Lookup: lower case, UTS 46 non-transitional mapping
   (full-width forms, ideographic dots, ignored code points such as the soft hyphen),
   STD3 host-name characters, hyphen and Bidi rules and valid A-labels. A refusal refuses
   the entry; its error text quotes the label and is never shown. A final `xn--` is
   refused too: Lookup reads it as an empty label and returns what a written trailing dot
   gives, so `a.example.xn--` would otherwise be listed as `a.example`.
3. One trailing dot is removed, after mapping, so an ideographic final dot counts as well.
4. At least two labels, each of 1 to 63 bytes, and at most 253 bytes in all. Lookup checks
   none of this: it accepts `.example.com`, `example.com..` and a 64-byte label.
5. The final label is not all digits, nor `0x` followed only by hexadecimal digits.
   Address parsers read those as IPv4 (`127.1`, `0x7f.0.0.1`, `1.2.3.0X4`) and Lookup
   passes them. IPv6 already fails step 2 on its colons.

A look-alike keeps its own A-label, so it stays visibly different from what it imitates,
and nothing is trimmed: surrounding space is refused like any other character outside a
name. A name appears once, in ascending byte order of its canonical spelling, so
reordering or respelling a list changes nothing. Plain output gives one `network.allow`
line per name in that order, and JSON gives `network.allow` as a sorted array.

| Rule | Location | Meaning |
| --- | --- | --- |
| `policy.host_name` | `/network/allow/<index>` | Entry is not a full DNS host name |
| `policy.host_duplicate` | `/network/allow/<index>` | Entry's canonical name repeats an earlier entry's |
| `policy.allow_empty` | `/network/allow` | Empty list in allowlist mode |
| `policy.allow_offline` | `/network/allow` | List present in offline mode (version 3: or open mode) |

All exit 2. A refused entry has no canonical name to repeat, so it is never a duplicate,
and a diagnostic never echoes the rejected value. Independent problems are collected as
in version 1, and the existing depth, node and path budgets bound the list: it has no
limit of its own.

A fix names the schema the file was read against. For a version 2 file read by
`doctor --policy-only`, no fix names version 1, and `policy.network_mode` says to use
offline or allowlist mode. The one exception is the refusal below, which run gives a
valid version 2 file: its fix says `use policy version 1, or read
what a version 2 file requests with doctor --policy-only`. Where no supported version was
read, the fix names all supported versions: `use policy version 1, 2 or 3` for an
unsupported number, and
`use the field type defined by policy version 1, 2 or 3` for a wrongly typed version or a
root that is not an object.

Doctor and approve accept a valid version 2 policy. Canonical schema 1 uses
`allowlist-v1` for an allowlist, binding `policy.version: 2`, the sorted names and
`proxy.image`, a product-pinned digest that checkout files cannot select. Offline
keeps `offline-v1`, with no `allow` or `proxy` member. It preserves the declared
policy version, so changing 1 to 2 offline still needs one new approval. Reordering
or equivalently respelling names keeps the same fingerprint; adding, removing or
changing a name does not. Stored records must satisfy their profile's exact shape.

Canonical settings are schema 2 and say nothing about where the checkout lies: no checkout
member, no `mergedConfiguration.configFilePath`, and the checkout root and the container
workspace folder are replaced at path boundaries by two fixed tokens, `<checkout root>` and
`<workspace folder>`. A path that only continues the root's name or leaves it through a
parent component, such as `<root>+secrets` or `<root>/../sibling`, stays as written. A local feature is bound by its path relative to the checkout root
and its content digest. Two clones of one commit therefore share a fingerprint, so one
terminal approval of the main clone covers each fresh clone until a setting changes. A
record written as schema 1 reads as changed and needs one new terminal yes per project.
A literal `<` in a file's text is written twice where a token's name follows it, either the name
of a text that only looks like a token (`<checkout root>`, `<workspace folder>`) or a place that
becomes a token. The one `<` of a real token then makes the run of brackets before a name odd, and a
literal run before a literal name is even, so a text that looks like a token, a literal bracket
before the checkout path and the location itself never share settings. A run of brackets that no
name follows is written as it is. A run is read once, left to right, and what it gives is never read
again, so the run restores the mounts that only the metadata holds with the same rule. A source in `runArgs` (`--mount`, `--volume` or `-v`, joined by `=`
or as the next argument) is read as the whole of its field exactly as a mount's is, the text before
the first colon for a volume, so one that leaves the checkout through `..` stays as written even with
spaces or parentheses in it.
`${localWorkspaceFolderBasename}` cannot be made location-free: a configuration that uses it
gets one fingerprint per workspace base name.

A bind source below the checkout root (in `mounts`, `workspaceMount`, or a `--mount` or
`--volume` of `runArgs`) is bound by where it resolves with every link followed, so a link
cannot redirect an approved source to other host files. Every such source is represented in
the settings, in one of two ways. A source that resolves to the place it is written at needs no
entry: the path the configuration already holds, `<checkout root>/<source>`, is its binding.
A source that leads elsewhere, through a link at the source or at any parent (a link to a place that
does not exist leads to that place, the missing part included), has one entry in
`devcontainer.mountSources` holding the source relative to the root and its resolved place,
relative to the root when that is below it and a whole path otherwise. Clones with the same links
share an approval; a clone whose source leads somewhere else, including another folder of the
checkout, reads as changed and needs a terminal yes, and `run` mounts the approved place. A source
outside the root is an explicit host mount: it is bound as written, with no entry. File content
below a source is not bound. The run changes only the source field of a bind mount, however its `./` and `..` components
are spelled; a target, an environment value or an option that holds the same text is left as
written. Two forms cannot name the approved place and are written as the equivalent one: an
object mount whose place needs CSV quoting (the CLI builds an object's text without quotes)
becomes a string, and a `--volume` or `-v` whose place holds a colon becomes a `--mount` with
the same target and the options a mount has (`ro` as `readonly`, a propagation as
`bind-propagation`, `cached`, `consistent` and `delegated` as `consistency`). A bind source that
only the image's metadata or a feature contributes is not in the file. The CLI keeps the last
mount of each target and the generated configuration is its last entry, so the run adds a string
mount of that target with the approved source and the merged mount's other fields as they are.
Measured with CLI 0.86.0 by `read-configuration --include-merged-configuration` on an image whose
`devcontainer.metadata` label held two mounts, with and without `--override-config`: a mount of
the configuration at a metadata mount's target replaced it, including with a quoted source that
holds a comma, and a metadata mount of another target stayed. That measures the merge only; the
`up` call, which passes a string mount to the engine as written, was read in the CLI's code and
not run here.

A `--volume` or `-v` whose approved place holds a colon cannot name it, since a volume names its
source before the first colon and has no way to escape one, so it is written as the equivalent
`--mount`. `--mount` has no relabel option, so such a volume that carries the SELinux label `z` or
`Z` is refused before the engine is called (`itos-container run` exits 2 and says to rename the
folder or drop the option). Any other option a `--mount` cannot spell leaves the volume as written.

The file of an `--env-file` in `runArgs`, joined by `=` or as the next argument, is bound the same
way, by where the engine really reads it, and its value is one whole path to the end of its field,
spaces, parentheses and `..` included, so a path that leaves the checkout is kept as written. The
engine opens it as the kernel does, so `..` after a link leaves the folder the link leads to, where
a mount's source is cleaned first: each spelling therefore has its own entry in
`devcontainer.envFiles`, held by the spelling after the root (`shared/../config` and `config` are
two entries), or by the whole path for a file outside the root, and an entry exists only where the
file does not lie where the spelling names it. A relative spelling is read from `/`, where the CLI
runs. The run gives the engine the resolved place. Clones with the same links share an approval; a
link that leads somewhere else, outside the root or not, reads as changed and needs a terminal yes.
The content of the file is not bound: an edit of a file at the approved place asks nothing.

The same binding holds for the other host places that a `runArgs` value hands the docker client or the
engine to read, each by where it really leads, in `devcontainer.envFiles`, with the run giving the
resolved place: `--label-file`; the profile file of `--security-opt seccomp=PATH` or `seccomp:PATH`
(`seccomp=unconfined`, `seccomp=builtin` and the other security options name no file); `--device`;
the five device limits `--blkio-weight-device`, `--device-read-bps`, `--device-read-iops`,
`--device-write-bps` and `--device-write-iops`; the log options `syslog-tls-ca-cert`,
`syslog-tls-cert`, `syslog-tls-key` and `splunk-capath`, and the path of a Unix socket in
`syslog-address` (`unix` or `unixgram`) and `fluentd-address` (`unix`); and the device option of a
`--mount` of the local volume driver (`volume-opt=device=` with a path from `/`; remote file systems
such as nfs and cifs, other volume drivers and values that are no path are left as written). `--cidfile`
is an output and is not bound. Only `runArgs` is read, not the `mounts` property. Notes on each:

- The client cleans a `--device` that holds only a place, or a place and permissions, before the engine
  reads it, so those are bound by the cleaned place, and a place beside a place in the container by the
  place as written. The run writes a device it redirects in the full form `host:container:permissions`,
  with the place in the container the client would have taken (the cleaned written place, or the one
  written) and the permissions it would have taken (`rwm` when none), so the container side does not
  change. A resolved place that holds a colon makes a value with extra parts, which the docker client
  refuses itself; nothing here refuses it first. A device named as `vendor/class=name` (CDI) is no place.
- The docker client accepts a device limit only for a place below `/dev/` and splits at its first colon.
  A place that is not below `/dev/` after resolving, or one holding a colon, is refused by the docker
  client itself at its own check; the run only passes the resolved place and the limit as written.
  The approval can be reached below `/dev/` without writing there, as in `/dev/../path`.
- A socket address is read as a URL: the scheme in any case (kept as written), `unix:/path` as well as
  `unix:///path` for syslog, the path decoded from `%XX`, and anything from `?` or `#` not read. The run
  writes the resolved place back as an escaped path, every byte but letters, digits and `-._~/` as `%XX`,
  and drops what followed `?` or `#`.
- The docker client splits a `--security-opt` at the first `=`, and at the first `:` only when it holds
  no `=`, so a `seccomp:` profile whose resolved place holds an `=` is written with `seccomp=`.
- The keys of a `--mount` are read in any case by the docker client; the run keeps the spelling.
- As for `--env-file`, a relative spelling is read from `/`, and the content of a file is not bound.

Known limit, timing-dependent: the places above are resolved when the approval is inspected and read
again when `run` compares, and the engine resolves them when the container starts. A hostile workload
that already runs with write access to a parent folder of a shared path can swap that folder in
between, for example while another container of the same project is starting and shares that folder.
The window between the readiness compare and the engine's mount is not closed here; the deferred work
is tracked in [#182](https://github.com/donvargax/itos-container/issues/182).

Doctor reports the engine product without refusing its name, including an empty name
from distro Moby. Native Linux Docker is the runtime evidence target, not a product-name
requirement. Product is absent from approval settings and fingerprints; the identity,
API and OS/architecture requirements stay in force.

Run accepts valid version 2 policies, including offline requests. Allowlist readiness
requires native Docker with negotiated API >=1.48 (the release string is not read), the installed regular static
Linux amd64 controller outside the checkout, and this cached proxy image:

`docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835`

A missing image reports `doctor.image.missing` (exit 3) and this exact operator fix:

```sh
docker pull docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835
```

An unusable cached proxy reports `doctor.egress-image`, an inadequate or unknown daemon
`doctor.egress-engine`, and an unsafe executable `doctor.egress-executable`, all exit 3.
No command pulls, builds or substitutes an image. Offline requires none of these egress
prerequisites. A changed list refuses before opening the engine, naming sorted JSON
pointers without values. Existing matching allowlist-v1 records remain valid.

`intents/<project>/<token>.egress.json` stores schema-1 execution evidence containing
only the observed `proxy_image_id`. It is published durably before the intent and
before any resource creation, under the same protected collection. Recovery requires
it for an allowlist session; old offline records need no sidecar. It neither changes
canonical approval nor participates in the fingerprint. See the
[runtime decision](decisions/0028-egress-run-wiring.md).

The canonicalising library is `golang.org/x/net v0.60.0` (BSD-3-Clause, maintained by the
Go team; `net/http` uses the same Lookup profile for host names) with
`golang.org/x/text v0.42.0` as its indirect dependency. It sits behind a policy port with
an adapter in `internal/engine/policy/idna`; the notices are in THIRD_PARTY_NOTICES.md.
The record is [decision 0023](decisions/0023-policy-version-2-allowlist.md).

### Implemented restricted manifest

The policy has no image or UID. Its `manifest` selects exactly one relative file;
other conventional files and parent directories are irrelevant. Every component
below the checkout root must be a real directory and the candidate a readable
regular file. Symlinks, including in-tree and dangling ones, and special files fail.

Manifest and supplied metadata inputs are each limited to 65536 bytes. The file
reader limits bytes from the opened descriptor, so growth after its identity check
cannot bypass the bound. Both JSON modes use a nonrecursive token preflight before
HuJSON constructs a tree, limiting depth to 32 and nodes to 2048. The root is depth 1;
object keys, values and array elements count as nodes below their container. Strings
and comments hide structural punctuation without being stripped or rewritten. The
reviewed HuJSON parser still decides syntax; byte/token budget excess takes precedence,
including on unfinished input.

Before conversion or duplicate diagnostics, the sum of full JSON-pointer path lengths
is limited to 65536 bytes. Count escaped decoded keys for both key and value nodes,
decimal indices for array elements, and all ancestors; the root path is empty.
These limits cover opaque editor settings too. Excess produces one root
`manifest.complexity` problem with exit 2 and no partial settings; supplied labels
retain `manifest.metadata` with image/label attribution. Oversized labels are refused
before copying their raw text into parser bytes. These are inspection limits, not
worker resource quotas or host-support evidence.

Ordinary doctor, approve and run need the devcontainer CLI (`@devcontainers/cli`, the
version `mise.toml` pins) on `PATH`. They run `devcontainer read-configuration` from `/`
with only `PATH`, `HOME` and `DOCKER_HOST`, so `${localEnv:NAME}` references stay
unresolved, and give it ten seconds. A version manager's shim that picks its version from
the working directory finds none there: put the CLI's own directory on `PATH`. Without a
usable CLI they refuse with `devcontainer.unavailable` (exit 3). `--policy-only` and
`--manifest-only` do not run it.

`github.com/tailscale/hujson v0.0.0-20260727124030-b80ff77dac4f` parses JSON with
line/block comments and trailing commas. Duplicate decoded keys fail at every depth,
including unused editor settings. Syntax and duplicates precede semantic checks.
`github.com/distribution/reference v0.6.0` with `go-digest v1.0.0` validates literal
named image references carrying a tag, a lowercase 64-digit sha256 digest, or both, without lookup
or normalization. The dependencies' licenses are in THIRD_PARTY_NOTICES.md.

| Field | Request and default |
| --- | --- |
| `image` | Required string: a tag, a digest or both; a name with neither is refused. The approval binds the image ID the reference resolves to (shown on the review's `Image:` line) as well as the reference, so a moved tag needs a new approval. Name a locally built image by its tag. The engine lookup still accepts its ID written as a digest (`worker@sha256:<image ID>`), trying the ID only when the engine does not know the reference and never reading RepoDigests, but the devcontainer CLI cannot read that form: it tries to pull it, so doctor, approve and run refuse it as `devcontainer.unavailable`. |
| `name` | Nonempty display string without ASCII controls; omitted means null. |
| `workspaceFolder` | `/workspace`, or an existing real checkout subdirectory below it; default `/workspace`. |
| `containerEnv` | Literal string values under valid, nonreserved names; default `{}`. |
| `containerUser`, `remoteUser` | Independent positive decimal UID strings without leading zeros or group suffixes; each defaults to null. |
| `customizations.vscode` | Optional editor extensions and opaque settings, explicitly unused. |
| `features` | An object of any options, accepted by doctor and approve only: the pinned devcontainer CLI parses what each feature contributes and the approval binds the merged configuration, each feature's resolved digest or local folder digest, and the lock file. run refuses any `features` member, an empty object included, as `manifest.unsupported` until slice-98. |

Effective strings containing `${` fail without expansion. Other shell-looking text
stays literal. Reserved environment names and prefixes are matched with ASCII case
folding; the exhaustive list and field constraints are in
[manifest.feature](../features/manifest.feature). Unknown fields, permissions, hooks
and editor namespaces fail even when their values are empty or false.

The shared engine accepts a separately supplied `devcontainer.metadata` label. An
explicitly absent label differs from an image never inspected. Present labels must
be strict JSON arrays of objects with unique decoded keys; only valid display names
and editor customizations are allowed and reported as unused. Operational settings
are refused and nothing is merged into effective settings. Slice-3 owns obtaining
that label; lookup failure cannot be represented as absence. Slice-4 owns resolving
omitted identities to the effective host UID, refusing root and explicit UID mismatches,
and binding effective host UID/GID in approval. Image Config.User is overridden.

### Data and validation

1. Use JSON's data model: objects, arrays, strings, numbers, booleans and null, with
   YAML as the policy file's syntax (JSON, YAML). Quotes, comments and block/flow styles
   are data spellings. The non-specific `!` tag is allowed as a data spelling, read as
   if absent; it builds no object and expands nothing.
2. Reject duplicate keys, unknown keys, non-string keys, multiple documents, anchors,
   aliases, merge keys and non-JSON/custom tags before using configuration or starting
   resources. Apply these checks throughout nested mappings and lists as well as at
   the root. JSON-type tags may only express JSON values; no tag can construct an
   arbitrary object. A permissive decoder that silently drops keys is insufficient.
3. Validate every value before using any: types, accepted values, references, patterns
   and defaults must all satisfy the specified schema. Refuse unsupported options
   rather than ignore them or substitute a weaker runtime (K8S, OWNER).
4. Report actionable problems with the key's path from the top, including list indices
   where relevant. Collect validation problems where possible so authors can correct
   them together; an unreadable or malformed document may prevent further validation
   (AIP 193). Exact rule IDs and diagnostics belong to later behaviour specifications;
   their JSON/exit mapping stays in the UI as [CLI.md](CLI.md) requires.
5. Make every default explicit and visible in documentation and the reviewed effective
   configuration. Values come from written data or documented defaults, not guesses
   about the host. No default can approve a permission (OWNER, CLIG).
6. Embed no language, interpolation engine, shell evaluation or host-side setup in the
   policy reader. Authors may generate plain JSON data themselves; the controller
   reads that output, never executes a checkout generator. A data spelling is not
   permission to run a command (OWNER).

The newer itos-cc loader accepts ignored `x-` keys, treats absent/empty files as empty
configuration, reads a missing `version` as version 1 and adds keys within version 1
before its 1.0 release. **None of those exceptions is adopted here.** Unknown sandbox
keys remain errors; an absent or empty policy cannot start a session, and the version
must be explicit. Its shell-string test commands and environment inheritance likewise
do not establish sandbox argv or credential rules.

### Versions and shape

7. Begin the policy with an integer `version` and reject unsupported versions instead
   of guessing their meaning. A new key needs a format version that defines it;
   retained earlier versions must keep their written meaning. Removing or renaming a
   key, or changing a value's meaning, is a breaking change requiring migration
   guidance and the release treatment in [CLI.md](CLI.md) (K8S, AIP 180). The initial
   policy/schema version is assigned by slice-1 above.
8. Use `snake_case` keys consistently. Represent ordered named collections as lists
   of objects with names rather than maps keyed by name, so order and object shape
   remain explicit (AIP 140, K8S).
9. Prefer an enum string over a boolean when another state may be needed, and a list
   over a scalar when multiple values may be needed (K8S, AIP 126).
10. Keep values whole: commands use argv lists, never strings to split or implicitly
    evaluate with a shell. This principle does not select lifecycle hooks or authorize
    host command execution.
11. Express paths relative to the configuration file with `/` separators. This is
    representation guidance, not a decision about safe checkout identity, symlinks,
    manifest discovery, output locations or host-state storage. Those require the
    pilot's security specifications before implementation.
12. Keep secrets out of repository configuration, examples, generated files and
    diagnostics. General advice about environment variables or secret stores does
    not authorize host credential sourcing or forwarding. Credentials/accounts are
    outside the offline milestone; later work needs its own reviewed contract.

### Documentation, defaults and writing

13. Document every supported key's type, requirements, default and example before
    implementing it. Examples must reflect specified behaviour; this page provides
    the settled version 1 and 2 catalogs above (OWNER).
14. Make the effective configuration, including all defaults, reviewable without
    executing checkout code or revealing secrets. This is a required capability for
    doctor/approval design; policy-only inspection shows effective defaults (OWNER, CLIG).
15. Publish a JSON Schema versioned with the settled format so editors and producers
    can validate it (SCHEMA). Versions 1 and 2 are linked above.
    Schema validation alone cannot establish host approval or runtime isolation.
16. Make generated writes stable and deterministic, in the format's defined key
    order, one key per line, using only the permitted JSON-compatible data. Preserve
    meaning on read-back and avoid unrelated diff churn. `init` must not overwrite
    existing files; its non-runnable examples and paths still need specifications.

## Policy version 3: credential requests

[Version 3's schema](schemas/itos-container-v3.schema.json) extends version 2 with
optional `credentials`. Omission means no grants. A present list is nonempty. The
case-sensitive kinds are `claude-token`, `agy-login`, `codex-login`, `github-token` and
`pi-login`, each at most once. An `agy-login` or `codex-login` entry has `kind` alone; every other
entry has exactly `kind` and `source`. `pi-login`'s source is pi's own login file,
`~/.pi/agent/auth.json`. There is no inline value, target override, command or environment key.
Versions 1 and 2 continue to reject `credentials`.

A `codex-login` grant's source is always `~/.codex-login/auth.json` under the account
home, so no policy chooses which directory is mounted; a `source` key on it is
`policy.unknown_key`. From there it is an ordinary `~/` source: the same source checks
apply, and the approval binds its expanded path, not its bytes. A run mounts its directory
read-write; see [Headless Codex](CLI.md#headless-codex).

```yaml
version: 3
manifest: .devcontainer/devcontainer.json
credentials:
  - kind: claude-token
    source: /private-host-sources/claude-token
```

Sources are literal absolute slash-separated paths of at most 4095 UTF-8 bytes, with
at least one component after `/`, or exactly `~/` followed by a relative path whose
components obey the same rules. 4095 is the longest path Linux names, since `PATH_MAX`
counts the terminator; the written text keeps that limit, `~/` included. Empty, dot and
dot-dot components, trailing slash, backslash and ASCII controls are refused, as are `~`
alone, `~/` alone, `~name/...` and any text before the `~`. Nothing is trimmed or
executed; `~` and `$` after the leading `~/`, or inside an absolute path, are ordinary
filename characters. The commands that observe sources replace `~/` with the effective
user's account home (the local account record, never `HOME`) and one `/`, and show,
compare and record the expanded path; an expanded path longer than 4095 UTF-8 bytes is
`credential.path` (exit 2). `doctor --policy-only` and `--manifest-only` never look up the
account home and show the source as written. Approval binds the expanded path, so writing
an approved absolute source as `~/` to the same file keeps the approval. JSON Schema's
character limit cannot express the UTF-8 byte limit. Network defaults and allowlist
validation retain version 2's meaning. Effective output sorts requests by kind while
problem indices retain their written order. Parsing never stats or opens sources.

`agy-login` is the Antigravity CLI's login. Its source is always
`~/.gemini/antigravity-cli/antigravity-oauth-token` under the account home, so a `source` key is
`policy.unknown_key` at `/credentials/<i>/source`. The run shares the whole
`~/.gemini/antigravity-cli` directory read-write; see
[Headless Antigravity](CLI.md#headless-antigravity) for what that exposes.

### Open mode (version 3)

`network.mode: open` is a version 3 value. Versions 1 and 2 keep their written meaning and
refuse it as `policy.network_mode`, with their fix texts unchanged ("use offline mode" for
version 1, "use offline or allowlist mode" for version 2). Version 3's fix says "use offline,
allowlist or open mode". A list beside `open` is `policy.allow_offline` at `/network/allow`,
as in offline mode, so a forgotten mode cannot look like a granted list; `open` needs no
credential request. The mode asks for outbound HTTPS to any host on port 443 and nothing else.
It is for runs on the owner's existing providers; it lists no host and grants no credential.
A run in this mode gets its own internal Docker network and its own egress proxy, both removed
with the container on every ending. The container joins only the internal network
(`--network=<its name>` in the generated `runArgs`, in place of offline's `--network=none`,
and replacing any `--network` the project's own `runArgs` carry, since docker refuses a
second one) and `HTTPS_PROXY` and `https_proxy` in `remoteEnv` name the proxy. The proxy
forwards a CONNECT to any host on port 443, private addresses included, and refuses every
other port. A direct connection that skips the proxy has no route. The mode is part of the
approval fingerprint: changing it asks again. Allowlist mode is not run on this path yet.

New exit-2 policy rules are `policy.credentials_empty` at `/credentials`,
`policy.credential_kind` and `policy.credential_duplicate` at the entry's `/kind`, and
`policy.credential_source` at its `/source`. Missing fields, wrong types and extra keys
use the existing required/type/unknown-key rules. Independent problems are collected
without partial effective data or rejected values in diagnostics. Fixes name the declared
schema; unsupported-version fixes name versions 1, 2 and 3.

`doctor --credentials-only` reads the policy of the effective root (absolute `ITOS_ROOT`,
otherwise the working directory) through a pin of that root, never from a different working
directory, and judges its sources against that same checkout.
It observes metadata on Linux amd64. Each source needs safe
root- or host-owned ancestors, no symlink, a host-owned regular file with no group/other
permission bits, exactly one link, and 1..65536 bytes. Owner read permission is not
required. Two grants cannot name one inode. Sources and their ancestors must be outside
protected state by identity and filesystem coordinates, not pathname prefix. A source in
or aliasing the checkout is accepted and meets every other source rule; slice-68 removed
the checkout comparison, which gave the workload nothing it did not already hold.
Protected roots include both the selected state location and the fixed
`<account home>/.local/state/itos-container` control tree. Account home comes from the
effective UID's local account record; `HOME` and `XDG_STATE_HOME` cannot move that anchor.
The mode never reads, hashes or logs contents and creates no state or approval.

The shared readiness observer enumerates no checkout directory and compares no source
or ancestor with the checkout, by identity or by coordinate. A match with a protected
state root or reserved state subtree in either mount observation is `credential.location`;
distinct devices and component siblings remain independent.
It never enumerates unrelated state records. Instead, two complete mount tables
reserve each protected root's filesystem subtree and every mount rooted below it, including
covered backing trees. Each table is bounded to 8 MiB, 16384 rows and 65535 bytes per line;
a row's root and mountpoint to 4096 bytes each, descriptor paths to 4095, coordinates to
8191, and fdinfo to 64 KiB. The effective root and the selected state location share the
4095-byte bound: one byte more is refused as `doctor.checkout.root` or
`approval.state.location`, exit 2. All observations
share a ten-second monotonic deadline, which cannot preempt a blocked kernel call.
A final source stat returning at or after that deadline is refused. Descriptor
`statx(STATX_MNT_ID)` selects the mount row and must remain unchanged across the
mount-table reads. Its `st_dev` need not equal the row's superblock device, as on
btrfs subvolumes. Missing statx mount identity reports `credential.mount_id`,
exit 3, and names the required kernel support; there is no device/fdinfo fallback.
Incomplete or changed required evidence refuses. An absent state root is not created;
safe concurrent creation at its reserved coordinate is accepted after revalidation.
Namespace handles and deleted bind roots remain unprojectable mount rows. They do
not block independent sources unless a required descriptor uses the row or its
mountpoint is at, below or covering protected state.

The shared observer reports `credential.filesystem` for any relevant filesystem
type other than exactly `ext4`, `btrfs` or `xfs`. Both observations include the
source and its ancestors, plus mount rows at, below or covering the checkout or
either protected state root. Covered mounts and absent state roots count. Unrelated
rows produce no warning. Overlay, FUSE, NFS and 9p can hide a backing alias from
mountinfo and descriptor identities. On the trusted local host, this uncertainty
allows inspection to continue. Independent location and metadata refusals still apply.

Warnings name the decoded mount point and filesystem type. Unprintable mount points
and types use `(unprintable)`. Printable mount points longer than 512 bytes use
`(too long)`. A printable mount point is valid UTF-8 without ASCII control
characters. A printable type has 1 to 64 bytes from ASCII 0x21 through 0x7e. Equal
path/type pairs are deduplicated across both observations. Output lists the first
eight by path and type in byte order and counts any omitted entries.

Source problems are located at `/credentials/<written-index>/source`. Missing or
unavailable metadata uses exit 3; symlink, ancestor, location, regular, owner, permissions,
links, size and duplicate refusals use exit 1, under the `credential.` prefix. Only the
first failure per source is reported, in that order; the highest exit wins. Requested
grants remain visible. Existing boundary refusals retain their shared rules: checkout
ancestors have no credential-source owner or permission requirement, symlinks report
`doctor.checkout.path`, and checkout problems retain the requested root as their path.
Absolute checkout inputs are cleaned before walking, as in the shared checkout pin;
credential source paths remain literal. Checkout/state overlap in either direction
reports `approval.state.path` before any source is observed, including aliases established by
pinned identities and mount coordinates. A selected state location that is relative
or not valid UTF-8 reports `approval.state.location` (exit 2), as ordinary doctor
does, before any source, checkout or state path is opened. Unavailable boundary
evidence refuses the observation. An unrelated stacking mount cannot override a missing
mount ID or an unavailable checkout descriptor diagnostic.

These observations neither grant access nor establish continuous protection from trusted
host changes. [Decision 0027](decisions/0027-credential-source-inspection.md) defines the
race argument and limits. The disk adapter uses `github.com/moby/sys/mountinfo` v0.7.2
under Apache-2.0, with its upstream license retained in the module distribution.
Ordinary doctor and approve now consume this same observer before and after engine
inspection and after consent, including remembered approvals. Each observation compares
the policy pin's root device and inode with the independent walk's checkout node. Both
must match; descriptor devices are compared, not mountinfo devices. A mismatch is
`doctor.checkout.changed` (1) before consent and `approve.changed` (1) after it.

The effective root and selected state root have an inclusive 4095-byte UTF-8 bound in
ordinary doctor/approve even without grants. The root is checked before policy pin/open;
state after valid policy, before source or boundary observation. A 4096-byte root reports
`doctor.checkout.root`, state reports `approval.state.location`, both exit 2 with message
and fix naming the boundary and the 4095-byte limit. State length includes the appended
`/itos-container`. Credentials-only retains its no-grant no-scan result. Short relative or invalid UTF-8
state selections without grants retain the existing store/control refusal order.

### Approved credential settings

Schema 1 gains an optional top-level `credentials` array of closed `{kind,source,target}`
objects, sorted by kind. Its targets are exactly
`/run/itos-container/credentials/agy-login`,
`/run/itos-container/credentials/claude-token`,
`/run/itos-container/credentials/codex-login`,
`/run/itos-container/credentials/github-token` and
`/run/itos-container/credentials/pi-login`. A nonempty set selects
`offline-credentials-v1` or `allowlist-credentials-v1`, with policy version 3. Canonical
settings bind paths and kinds, never source bytes, hashes, inode, size, permissions or
timestamps. Reordering grants or rotating a still-valid source at the same path leaves
the fingerprint unchanged; metadata is still revalidated.

Adding, removing or repointing a grant changes approval. Differences treat the whole
array as `/credentials`, with absence represented by null; first/last grant changes
also affect `/profile`. Removing the last grant is approved by a terminal yes like any
other change. No grants omits the member entirely,
retaining `offline-v1`/`allowlist-v1` and existing version-1/2 bytes. A no-grant version-3
policy uses those profiles but retains declared version 3, so a version-only edit changes
exactly `/policy/version`.

Stored records remain closed, canonical and independently hash-verified. Invalid grant
kinds, paths, targets, ordering, duplicates and extra fields are `approval.state.invalid`.
A valid historical target with one filename under `/run/itos-container/credentials/` is
readable history but differs from the current target and requires fresh approval.
Status projects grants only from the validated protected snapshot, never current policy
or approval. No-grant session JSON omits `credentials`.

Any current credential grant requires terminal stdin and stdout and plain output, and
refuses every `--fingerprint` option. The review explains provider permissions, prospective
environment delivery, lack of workload redaction, allowed-host exfiltration and possible
credential bytes in hostname refusal logs. An unsandboxed host agent can fake a terminal;
approval records what, not who. See [CLI](CLI.md) and [security](security.md).

Run accepts version 3. With no grants it runs as the same version-2 file would. With a
`claude-token` grant and a matching approval the run reads the source's current bytes when it
starts and gives them only to the environment of the devcontainer `exec` calls, as
`CLAUDE_CODE_OAUTH_TOKEN`, which the generated `remoteEnv` names by reference; no file is made
and `devcontainer up`, with its lifecycle hooks, gets no token. A `github-token` request refuses with
`policy.credential_kind` at `/credentials/<index>/kind`, exit 2, before any engine
contact, because GitHub credentials stay on the host. A grant added, removed or repointed
since approval refuses with `run.approval-changed` naming `/credentials` (and `/profile`
when the first grant is added or the last removed), exit 1, before any engine contact. See
[CLI](CLI.md#headless-claude-code).

With a `codex-login` grant the run mounts the login's directory read-write at
`/run/itos-container/credentials/codex-login` and sets `CODEX_HOME` to `.codex` in the
run's own home; see [Headless Codex](CLI.md#headless-codex).

With a `pi-login` grant the run mounts the source file itself read-write and, unless the project
lists a pi feature, adds the pinned pi. The approval then also holds an `installs` entry with the
package, version and integrity. See [CLI](CLI.md#headless-pi).

## Remaining specification work

[Approval canonicalization, state and identity](../features/approval.feature) are now
specified and implemented. Generated output paths, lifecycle hooks and remaining
resource/time-limit and cancellation details belong to their later slices. Resolve them through the assigned specifications and the
person's security decisions, not an illustrative configuration here.

Format policy is not loader compliance. Implement each required behaviour with
black-box scenarios and red-first step definitions; use domain-owned ports and fakes,
and run real-engine scenarios only in CI. The policy slice
supplies no runtime isolation evidence.

## Harness home request

Policy versions 1, 2 and 3 accept optional `home: {storage: volume}`. The object
is closed and `storage` is required; null, tmpfs, host paths, names and driver
options are refused. Omitting `home` preserves the earlier policy and approval
bytes. File-only doctor reports only the normalized request, without inspecting
host state or contacting an engine.

Doctor and approve bind a private volume at `/home/itos`, mode `0700`, owned by
the approved host UID/GID, with project lifetime. The effective profile gains
`-home` before `-v1`, including credential profiles. Adding or removing this
request changes the fingerprint and requires a new approval. Review explains
retention after exit/stop, checkout scope and terminal-consented reset/deletion;
it never allocates storage. This request grants neither networking nor credentials
and does not lift version-3 run restrictions. The worker receives `HOME=/home/itos`,
`TMPDIR=/tmp` and fixed XDG config, data, state and cache paths beneath that home.
Image defaults cannot redirect them. `/tmp` remains a separate executable tmpfs.

A retained home whose top directory mode drifted, for example after the workload
ran `chmod 755 ~`, is set back to `0700` before the worker starts. Only the mode
bits are repaired; a wrong owner or group still refuses the run.

The protected catalog is fixed at
`<account home>/.local/state/itos-container/homes`, independent of `HOME` and
`XDG_STATE_HOME`. Its scope binds checkout identity, UID/GID and the local daemon.
Changing an image or approval generation preserves data; another scope cannot
reuse it. Disabling the request retains the home, and re-enabling reuses it.
Missing or changed recorded storage refuses reuse instead of silently replacing it.
Use `status --homes` to discover retained and obsolete generations and the
terminal-consented `stop --home <id> --reset|--delete` operations to retire one.
Native CI evidence is required before claiming filesystem isolation; see
[decision 0030](decisions/0030-persistent-harness-home.md).

### Codex harness defaults

`home` also accepts the optional string `harness`, whose only value is `codex`, so
`home: {storage: volume, harness: codex}` selects the Codex defaults explicitly. It is
separate from the `harnesses` list and may sit beside it. It is accepted only beside
`storage: volume`: without storage it is `policy.required` at `/home/storage`, and with
`tmpfs` it is `policy.home_storage` there. Null, a number, a boolean, a list or an object is
`policy.type` at `/home/harness`; any other string (`""`, `Codex`, `CODEX`, ` codex`,
`opencode`, `codex-v1`) is `policy.home_harness` there. `harnesses: [codex]` stays
`policy.home_harness` at `/home/harnesses/0`. File-only doctor reports
`home: {storage: volume, harness: codex}` and prints `home.harness: codex` after
`home.storage`.

The effective approval's `home` object then holds
`harness: {"kind": "codex", "seed": "codex-v1", "target": "/home/itos/.codex"}`, and the
fingerprint changes; profile names such as `offline-home-v1` stay as they were. `codex-v1`
names the seed a later run will write, so a different seed needs a new seed ID and a new
approval. Plain doctor and bare `approve`'s review disclose the seed, where it lands, what it
turns off (Codex update checks, analytics, plugins and Codex's own sandbox, because the
container is the sandbox), that Codex's own files in the home are hostile worker data run never
reads or removes, that `CODEX_HOME` is reserved and that no login is delivered. The setting is no
network or credential grant.

With this selection a manifest `containerEnv` key equal to `CODEX_HOME` under ASCII case folding
is `manifest.reserved` at `/containerEnv/<key>`. Without it the key is ordinary, and `CODEX_HOME_DIR`,
`CODEX_SANDBOX`, `CODEXHOME` and `MY_CODEX_HOME` stay ordinary under every selection.

Run cannot seed a Codex home yet, so `run` refuses the selection as `policy.home_harness` at
`/home/harness` ("Home harness is not accepted by this command yet"), exit 2, before the manifest,
approval or any engine connection; doctor and approve inspect and approve it. A request without
the harness over an approval that carries it reports `run.approval-changed` at `/home/harness`.

### OpenCode harness profile

`home` also accepts optional `harnesses`, a non-empty list of unique harness names.
This version accepts only `opencode`, so `home: {storage: volume, harnesses: [opencode]}`
is the one request; `home.storage` stays required. Null, a string or an object is
`policy.type` at `/home/harnesses`, an empty list is `policy.home_harness` at
`/home/harnesses`, and an unknown, differently spelled or repeated name is
`policy.home_harness` at that item (`/home/harnesses/0`, `/home/harnesses/1`). Omitting
`harnesses` keeps every earlier output and approval byte. File-only doctor reports
`home: {storage: volume, harnesses: [opencode]}`.

The effective approval's `home` object then holds
`harnesses: [{"name": "opencode", "profile": "opencode-v1"}]`; profile names such as
`offline-home-v1` stay as they were. Adding or removing the harness changes the
fingerprint and needs a new approval, and run refuses a mismatch as
`run.approval-changed` at `/home/harnesses` before any engine connection. An older
binary's strict record decoder refuses a record that carries harnesses.

The `opencode-v1` profile binds exactly this worker environment, set over any image
default and verified in the created worker before it starts. A defect is
`run.isolation-unverified`, exit 1, with no start; the unstarted worker is removed and
the home retained.

| Name | Value |
| --- | --- |
| `OPENCODE_CONFIG_CONTENT` | `{"share":"disabled"}` |
| `OPENCODE_DISABLE_AUTOUPDATE` | `true` |
| `OPENCODE_DISABLE_MODELS_FETCH` | `true` |

The table follows the host smoke check of OpenCode v2.2.1
([record](proof/slice-41-opencode-smoke.md)); another release needs its own check and a
new profile ID. `OPENCODE_DISABLE_MODELS_FETCH` is the one value with an observed
off/on effect; the other two are safeguards. The profile is a convenience, not an
isolation property: the approved egress proxy stays the only route out, and the
bundled local-provider probes of `127.0.0.1` are neither stopped nor claimed. Run never
writes an OpenCode file into the home or adds a mount. OpenCode's global configuration, data
and state live in `/home/itos`. The checkout's own `opencode.json` and `.opencode` configuration also apply (loaded before the profile, which overrides them where they conflict), and managed configuration in the approved image (`/etc/opencode`) loads after the profile and overrides it. The literal argv and the checkout's own
`opencode.json` choose the provider and model. Host `OPENCODE_*`, `XDG_*` and `HOME`
values never reach the worker, and no OpenCode login is delivered by this setting; the
profile is no network or credential grant. Other `OPENCODE_*` defaults in the approved
image are left alone, and any managed configuration the image holds is the person's
approved, digest-pinned input.
