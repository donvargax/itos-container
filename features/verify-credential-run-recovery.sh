#!/bin/sh
set -eu

if out=$(go test ./features -run '^(TestEngineShards|TestCredentialRunPolicyEditBracket|TestCredentialRunNativeStepsDefined|TestCredentialRunRecoveryRecorder)$' -v 2>&1); then
  printf '%s\n' "$out" | tail -n 40
else
  status=$?
  printf '%s\n' "$out" >&2
  exit "$status"
fi

for name in TestEngineShards/credentials-run_red_inventory \
  TestCredentialRunPolicyEditBracket TestCredentialRunNativeStepsDefined TestCredentialRunRecoveryRecorder; do
  if ! printf '%s\n' "$out" | grep -F -- "--- PASS: $name (" >/dev/null; then
    printf 'Missing passing test %s\n' "$name" >&2
    exit 1
  fi
done

for id in 11 12; do
  count=$(grep -cxF "  @wip @slice-31 @ID-CREDRUN-$id @engine @linux" features/credentials-run.feature) || count=0
  if [ "$count" -ne 1 ]; then
    printf 'Expected one @wip engine outline for CREDRUN-%s\n' "$id" >&2
    exit 1
  fi
done

grep -qF '"@ID-CREDRUN-10", "@ID-CREDRUN-11", "@ID-CREDRUN-12"}' features/credential_run_definitions_test.go
