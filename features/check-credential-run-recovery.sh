#!/bin/sh
set -eu

fail() {
  printf '%s\n' "$1" >&2
  exit 1
}

out=$(go test ./features -run '^(TestEngineShards|TestCredentialRunPolicyEditBracket|TestCredentialRunNativeStepsDefined|TestCredentialRunRecoveryRecorder)$' -v 2>&1) || {
  status=$?
  printf '%s\n' "$out"
  exit "$status"
}
printf '%s\n' "$out" | tail -n 40

for name in 'TestEngineShards/credentials-run_red_inventory' TestCredentialRunPolicyEditBracket TestCredentialRunNativeStepsDefined TestCredentialRunRecoveryRecorder; do
  printf '%s\n' "$out" | grep -qF -- "--- PASS: $name (" ||
    fail "Missing passing test $name"
done

for id in 11 12; do
  count=$(grep -cxF "  @wip @slice-31 @ID-CREDRUN-$id @engine @linux" features/credentials-run.feature) || count=0
  [ "$count" -eq 1 ] || fail "Expected one @wip engine outline for CREDRUN-$id"
done
grep -qF '"@ID-CREDRUN-10", "@ID-CREDRUN-11", "@ID-CREDRUN-12"}' features/credential_run_definitions_test.go ||
  fail "CREDRUN-11 and -12 must follow CREDRUN-10 in the native step inventory"
