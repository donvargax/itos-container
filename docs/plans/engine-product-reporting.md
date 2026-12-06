# Slice-71: report the engine product

Decided by the person, 2026-12-02. Engine product names do not authorize or refuse
inspection, startup or recovery. A native Linux distro Moby 29.9.2 server reports
an empty `/version` `Platform.Name`; that is not a missing engine capability.

## Report

Ordinary doctor adds a string `product` to `inspection.engine` in schema-1 JSON.
Plain output uses `engine: <endpoint> (<id>; product: <product>)`.

If either `/version` `Platform.Name` or `/info` `OperatingSystem` names Docker
Desktop, Rancher Desktop or Podman, report `Docker Desktop`, `Rancher Desktop` or
`Podman`, respectively. Match case-insensitive substrings `docker desktop`,
`rancher` and `podman`, in that order. Otherwise report the nonempty trimmed
`Platform.Name`, or `unknown` when it is empty. An empty name with an `Engine`
server component still reports `unknown`: the component does not identify a
distribution. Retain the existing escaping of engine text in plain output.

Reporting a product establishes neither runtime support nor isolation. Linux
amd64 remains the runtime evidence target. Keep daemon identity, OS/architecture,
API negotiation and egress release requirements unchanged. No new probe, guard,
dependency or capability check belongs to this slice.

## Replace the product refusals

Remove the four product examples and their refusal comment from ID-DOCTOR-12;
its identity, API and platform examples stay unchanged. Remove only the
`unsupported engine product` example from ID-RUN-11. The new ID-DOCTOR-31/32
examples require named products and unknown products to reach ready inspection.
ID-DOCTOR-33 uses an Engine API fixture with empty `Platform.Name`, an `Engine`
component, release 29.9.2, API 1.56 and linux/amd64, in both output modes.
ID-DOCTOR-34 checks the actual native CI engine's reported product against
independent read-only observations, without replacing any engine response.

Remove the product-only `EngineUnsupported` failure and
`doctor.engine.unsupported` diagnostic, including its native Community/Enterprise
fix text, when the implementation removes their last producer. Shared
`ValidateEngine` must then admit these product observations in recovery and
runtime lookup as well as readiness. The approval canonical record and fingerprint
stay unchanged; product is an observation, not an approval binding.

Update CLI/CONFIG guidance and the Claude smoke prerequisites with the implementation:
native Linux Docker is the evidence target, not a product-name prerequisite.

## Red-first sequence

New scenarios and their steps land in a test commit with `@wip`. The live
ID-DOCTOR-12 and ID-RUN-11 removals wait for the implementation fix commit:
the configured scenario-moves rule forbids changing live examples in a test commit.
The output contract comment changes with that fix too.

Temporarily remove `@wip` only from ID-DOCTOR-31/32/33 and run:

```sh
go test ./features -run '^TestFeatures$' -scenarios='^@ID-DOCTOR-(31|32|33)$'
```

Every new local row must fail at its product-reporting/readiness assertion against
the unchanged implementation, not at an undefined step. Restore `@wip` before
committing. The coordinator publishes the red commit and dispatches
`red_scenarios=ID-DOCTOR-34` for native CI red before implementation starts.
No local engine or mutation run supplies that evidence.

Local red recorded on 2026-12-02 against unchanged production code: `16 scenarios
(16 failed)`, `115 steps (62 passed, 16 failed, 37 skipped)`. All failures were at
the reporting/readiness Then: Community and Enterprise lacked the JSON product;
Community plain output lacked the product suffix; the other names and both Moby
rows were refused as `doctor.engine.unsupported`. There were no undefined steps.
The focused existing readiness checks reported `Go test: 30 passed in 8 packages`.
The coordinator confirmed native-engine red in
[CI run 47010074328](https://github.com/donvargax/itos-container/actions/runs/47010074328),
dispatched with `red_scenarios=@ID-DOCTOR-34`. The other engine shard failed at its
first Then, `its JSON engine product agrees with the native CI engine observations`,
with `expected inspection.engine.product "Docker Engine - Community", got <nil>`.

The implementation retires the product-only failure and diagnostic, keeps the
approval canonical record unchanged, and makes ID-DOCTOR-31/32/33/34 live. The
local doctor/run selection (ID-DOCTOR-01/02/12/31/32/33 and ID-RUN-11) passed;
the scoped readiness, presentation, recovery and runtime-lookup checks reported
`Go test: 76 passed in 11 packages`. Two existing canonical-record checks passed.
Native-engine green and changed-code proof remain CI's responsibility.
