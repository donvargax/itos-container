---
status: accepted
date: 2026-12-03
---

# Accept Linux arm64 for controllers, engines, images and approvals

## Context and Problem Statement

The platform compares in readiness, approval records, the session store and the checkout socket detector named Linux amd64. Should a Linux arm64 controller, engine, image or approval still be refused for its architecture?

Asked of slice-80, which applies the refusal review the person accepted on 2026-12-02.

## Considered Options

- Keep refusing every architecture but amd64.
- Drop the amd64 half of each compare and keep linux, with no new guard.

## Decision Outcome

Drop the amd64 half of each compare. An accepted architecture is amd64 or arm64; `/info`'s `x86_64` normalizes to amd64 and `aarch64` to arm64, and any other or empty value stays refused under its current rule.

- Host (doctor.host.unsupported, readiness credential inspection, the session store identity): Linux with an accepted architecture.
- Engine (doctor.engine.platform, and recovery.environment through ValidateEngine): `/version` and `/info` both Linux, both architectures accepted and equal after normalization.
- Images (the worker image and the pinned proxy image): Linux and the engine's own architecture, so an image built for the other architecture is still refused.
- Egress executable: a static Linux ELF whose architecture equals the engine's, passed to the rule as a value. The controller built for an amd64 runner is therefore refused on an arm64 engine.
- Approval records (schema 1): engine Linux with an accepted architecture and an image of the engine's architecture. The settings shape is unchanged, so every amd64 fingerprint and stored approval stays valid.
- The checkout socket detector treats Linux arm64 as it treats Linux amd64.

### Consequences

No support claim follows. README, PLAN and docs/CLI.md keep Linux amd64 with native Docker as the target, the release still builds amd64 only, and the harness still selects engine-fixture scenarios on Linux amd64 alone. No hosted runner is arm64 and no production switch fakes the host, so domain tests with value inputs and the credential observation scenario hold the host half. The fixes of the host, engine and image platform rules and of recovery.environment name Linux amd64 or arm64; the egress fixes stay amd64.
