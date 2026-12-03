---
status: accepted
date: 2026-12-03
---

# Name ecosystem presets in an allowlist without a new policy version

## Context and Problem Statement

Slice-73 lets `network.allow` name ecosystem presets. How are they added, given that [decision 0023](0023-policy-version-2-allowlist.md) defined the list as exact host names and CONFIG.md rule 7 gives a new key a new version?

The person's call of 2026-12-02 (charter, "Open network for the existing providers") is that an allowlist can name per-ecosystem presets: anthropic, openai, go, npm, pypi and github.

## Decision Outcome

An entry that equals one of six names byte for byte stands for a product-pinned list of canonical host names. It is never case folded, trimmed or mapped, so `Go`, `go.` and ` go` are not presets and are refused as `policy.host_name`.

| Preset | Host names |
| --- | --- |
| anthropic | api.anthropic.com |
| github | api.github.com, codeload.github.com, github.com, objects.githubusercontent.com, raw.githubusercontent.com, release-assets.githubusercontent.com |
| go | proxy.golang.org, sum.golang.org |
| npm | registry.npmjs.org |
| openai | api.openai.com, auth.openai.com, chatgpt.com |
| pypi | files.pythonhosted.org, pypi.org |

The effective list is the union of written and preset names, each once, in ascending byte order. Everything downstream (policy JSON, plain output, approval review, canonical settings, the proxy's list) carries expanded names only. A preset and a hand-written list with the same names have one fingerprint, so no new profile exists and `allowlist-v1` records keep their shape. A repeated preset is `policy.host_duplicate` at its later entry. A written name that a preset also stands for merges with it and is not a duplicate; two written names that repeat each other are refused as before.

No new version: no key is added, and every preset name is a single label, which every supported version already refused as `policy.host_name`, so no accepted file changes its meaning. Presets work wherever `network.allow` does (versions 2 and 3). Offline mode and version 1 still refuse any list.

The `policy.host_name` fix now names the presets.

A later release that changes a preset's list changes the expanded names. A matching approval then reads as changed at `/policy/network/allow` and run refuses with `run.approval-changed` until the person approves again.

A preset adds no guard, check or credential handling. The github preset delivers no token; GitHub credentials stay on the host.

## More Information

Amends decision 0023.
