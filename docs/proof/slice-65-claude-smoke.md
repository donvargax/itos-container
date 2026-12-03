# Slice-65 Claude smoke check

Status: Not yet run; the person runs it and records the result here.

This records the person's real-harness check of headless Claude Code with an approved
setup-token. Never paste the token, or any command output that holds it, into this file,
an issue or a commit.

## CI tiers

The fast CI tiers prove delivery with a stand-in and a fake endpoint. The separate
[Headless Claude Code E2E workflow](../../.github/workflows/e2e-claude.yml), job
`Real headless Claude Code`, runs the documented command against `api.anthropic.com`
on pushes to `main`, nightly at 03:23 UTC and on manual dispatch, never on pull requests.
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
itos container run -- /bin/sh -c 'set -e; CLAUDE_CODE_OAUTH_TOKEN="$(cat /run/itos-container/credentials/claude-token)"; export CLAUDE_CODE_OAUTH_TOKEN; exec "$0" "$@"' claude -p "Reply with the single word OK."
echo "exit: $?"
itos container status
```

If `doctor` is not ready, stop and fix what it names. A failed run is a result: record
it, and do not retry with a changed policy until you have written it down.

## Record

| Item | Value |
| --- | --- |
| Date | |
| Image digest | |
| Claude Code version | |
| Run's exit | |
| Stdout said OK (yes/no) | |
| Status's grant line (kind and target only) | |
| Host names in the session's refusal log (names only) | |

Notes, with no token and no output that holds one:
