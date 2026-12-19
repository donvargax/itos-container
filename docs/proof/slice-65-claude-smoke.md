# Slice-65 Claude smoke check

Status: Passed on 2026-12-02; the result is recorded below.

This records the person's real-harness check of headless Claude Code with an approved
setup-token. Never paste the token, or any command output that holds it, into this file,
an issue or a commit.

## CI tiers

The fast CI tiers prove delivery with a stand-in and a fake endpoint. The separate
[Headless Claude Code E2E workflow](../../.github/workflows/e2e-claude.yml), job
`Real headless Claude Code`, runs the documented command against `api.anthropic.com`
on pushes to `main`, nightly at 03:23 UTC and on manual dispatch, never on pull requests. It
runs `itos container run -- claude -p` on the devcontainer CLI path: the project's image is a
plain node image, the product adds the claude-code feature, and the run uses
`network.mode: open` (the allowlist on that path is deferred to lock-down).
It uses the `CLAUDE_CODE_OAUTH_TOKEN` Actions secret. When the secret is unset, the first
step prints a skip notice and the job passes without running the smoke check. The job
prints status and any session egress refusal log even after a failed run; a refusal
names the host that needs review. It does not retry with a wider allowlist.

## Prerequisites

- Linux amd64 with native Docker, and `itos container` built with slice-65 and slice-71.
  A distro Moby server with an empty product name reports `unknown`; the name is not a
  prerequisite. Identity, API, platform and egress requirements still apply.
- A worker image that holds Claude Code. Record its version below. Name the image by
  digest in the manifest's `image` field, for example `registry.example/claude@sha256:<digest>`.
- A checkout whose manifest (`.devcontainer/devcontainer.json`) names that image.

## Source

On the host, outside every checkout:

```sh
umask 077
mkdir -p -m 0700 "$HOME/.itos-smoke"
claude setup-token    # prints the token; save it yourself to the file below
install -m 0600 /dev/null "$HOME/.itos-smoke/claude-token"
$EDITOR "$HOME/.itos-smoke/claude-token"    # paste the token, save, no other text
ls -ld "$HOME/.itos-smoke" "$HOME/.itos-smoke/claude-token"    # drwx------ and -rw-------
```

## Policy

In the checkout, `itos-container.yaml`:

```yaml
version: 3
manifest: .devcontainer/devcontainer.json
network:
  mode: allowlist
  allow: [api.anthropic.com]
credentials:
  - kind: claude-token
    source: /home/<you>/.itos-smoke/claude-token
```

Use the absolute path of your own file. Add any further Anthropic host the first run
refuses; the refusal names it in the session's log.

## Run

```sh
itos container doctor
itos container approve          # bare, at a terminal; read the review, answer y
itos container run -- /bin/sh -c 'set -e; CLAUDE_CODE_OAUTH_TOKEN="$(cat /run/itos-container/credentials/claude-token)"; export CLAUDE_CODE_OAUTH_TOKEN; exec "$0" "$@"' claude -p "Reply with the single word OK." < /dev/null
echo "exit: $?"
itos container status
```

`< /dev/null` closes stdin, so `claude -p` does not wait 3 seconds for piped input.

If `doctor` is not ready, stop and fix what it names. A failed run is a result: record
it, and do not retry with a changed policy until you have written it down.

## Record

| Item | Value |
| --- | --- |
| Date | 2026-12-02, about 19:30 PST |
| Image digest | `127.0.0.1:5000/claude-smoke@sha256:61f0ef8644ece3448c59357aca3b9231d8e0e802023eca4347803fc0df757605` |
| Claude Code version | 2.1.334 |
| Run's exit | 0 |
| Stdout said OK (yes/no) | yes |
| Status's grant line (kind and target only) | `claude-token` at `/run/itos-container/credentials/claude-token` |
| Host names in the session's refusal log (names only) | none; `api.anthropic.com` alone was enough |

Notes, with no token and no output that holds one:

- Controller built from main at eddb558 (slice-65 and slice-71), static, outside every checkout.
- Engine: native Linux Moby 29.9.2, API 1.56, linux/amd64; doctor reported product `unknown`.
- Status after the run: session stopped, workload exit 0, cleanup complete.
- Stderr held only Claude Code's warning that no stdin data arrived in 3 seconds. The
  documented line now closes stdin. A scan of the output found no token-shaped strings.
