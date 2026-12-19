# Let a test commit bring live the scenarios of behaviour the tree already has

Accepted for task T-121, 2026-12-19.

## Problem

Outside `feat` and `fix`, the scenario-moves check refused every scenario going live. A
refactor that removes code often has to restate, for behaviour that stays, what the old
scenarios asserted. That is a new live scenario with no behaviour change to commit as a
`feat` or a `fix`.

## Decision

Set the moves check's `code` to the product paths. A commit of any other type may then bring
a scenario live when its `Scenarios:` footer names it and it changes none of those paths.
This supersedes, for such commits only, the statement in
[ADR-0002](0002-dispatch-scoped-red-evidence.md) that the moves check refuses the removal of
`@wip`.

The product paths, `commits.path_sets.product` in `itos.yaml`, are `go.mod`, `go.sum` and
every Go file under `cmd/` and `internal/` but the `_test.go` ones, test support packages
included. itos's globs have no negation or character class, so the exclusion is spelt out
letter by letter.

The route is for existing behaviour only. A change in behaviour, engine dispatch included,
stays red first: its steps in a `test` commit while the scenarios are `@wip`, the red run
recorded, then the `feat` or `fix`. A live scenario still may not change or be lost outside
`feat` and `fix`, unless the commit retires it with `Retires: <ID> <why>`.

## Limits

The check judges one commit's paths. It does not show that the behaviour existed before the
branch, so a reviewer checks that the named scenarios pass on the tree they are added to.
A non-Go file under `cmd/` or `internal/` is not in the path set; there is none today, and
adding an embedded one changes a Go file.
