# Slice-109 Codex smoke check

Status: Not yet run.

This records the person's real-harness check of headless Codex with their own ChatGPT login,
shared with the host. Never paste the login file, a token, or any command output that holds
one, into this file, an issue or a commit.

## CI tiers

The CI tiers use a synthetic login and a stand-in model endpoint: no account, model or real
login.

## Prerequisites

- Linux on x86_64 with native Docker and the devcontainer CLI.
- The host preparation and the version-3 policy of [Headless Codex](../CLI.md#headless-codex).

## Command

```sh
itos container doctor
itos container approve
itos container run -- codex exec "<a small edit in the checkout>"
```

## Record

- Date:
- Product commit:
- Image and Codex version:
- The edit was made:
- The host's Codex still logs in afterwards:
