---
status: accepted
date: 2026-12-03
---

# The proxy keeps running after its refusal log is full

## Context and Problem Statement

Should the egress proxy stop at its 20,000-record log limit?

Asked about slice-85, under the refusal review the person accepted on 2026-12-02. Caps are soft: a client retrying a blocked host once a second ended a run after 5.5 hours.

## Considered Options

- Keep stopping the proxy at the limit, which ends the run with run.proxy-exited.
- Stop recording at the limit and keep serving.

## Decision Outcome

The proxy keeps running. It writes the 20,000th refused or upstream-failed record, then one log-full record, then no record of any event. Every client is still answered, the one that filled the log and every later one included, and allowed tunnels still work. Serve returns nil when its context ends. A failed write, the log-full record's included, still ends Serve with port.LogFailed.

### Consequences

This amends the paragraph "The proxy stops after 20,000 refused or upstream-failed records" in decision 0022, "The refusal log", and arc42's runtime step 4 ("ends on ... the 20,000th refusal") and its cross-cutting "Refusal log" ("The proxy stops after 20,000 records"). The first is read as the log stops at 20,000 records, and the proxy does not. The log-full record is the note that the log was cut. port.LogExhausted has no producer and is removed. The session watcher is unchanged: any other proxy exit is still run.proxy-exited. No record follows log-full, so one session stays within the bound of about 40 MiB in decision 0022.

A review (PR 150) noted that hostile worker code can fill the log with 20,000 cheap refusals, after which later refused targets and upstream failures are not recorded, so the cut can hide refusals on purpose. The egress block is unaffected; the loss is audit coverage only. This decision accepts it: ending the run is the option rejected above, and the scenario fixes nothing after log-full. Recording past the limit by rotation or by an aggregate would need a new bound on the stored log and is left to the person as an open decision. docs/security.md states the limit.

## More Information

Amends ADR-0022.
