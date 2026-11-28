#!/bin/sh
set -eu

out=$(go test ./features -run '^(TestEngineShards|TestCredentialRunPolicyEditBracket|TestCredentialRunNativeStepsDefined|TestCredentialRunRecoveryRecorder)$' -v 2>&1) || {
  status=$?
  printf '%s\n' "$out"
  exit "$status"
}
printf '%s\n' "$out" | tail -n 40

for name in 'TestEngineShards/credentials-run_red_inventory' TestCredentialRunPolicyEditBracket TestCredentialRunNativeStepsDefined TestCredentialRunRecoveryRecorder; do
  printf '%s\n' "$out" | grep -qF -- "--- PASS: $name ("
done

for id in 11 12; do
  [ "$(grep -cxF "  @wip @slice-31 @ID-CREDRUN-$id @engine @linux" features/credentials-run.feature)" -eq 1 ]
done
grep -qF '"@ID-CREDRUN-10", "@ID-CREDRUN-11", "@ID-CREDRUN-12"}' features/credential_run_definitions_test.go
