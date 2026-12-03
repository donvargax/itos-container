# Repository map

- Real-Claude CI: `.github/workflows/e2e-claude.yml`; the proxy image pin comes from
  `internal/engine/approval/canonical/json.go`, and refusal logs live below the selected
  state root at `itos-container/sessions/<lookup>/<session>/egress-refusals.jsonl`.
