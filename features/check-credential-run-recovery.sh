#!/bin/sh
set -eu

if out=$(go test ./features -run '^(TestEngineShards|TestCredentialRunPolicyEditBracket|TestCredentialRunNativeStepsDefined|TestCredentialRunRecoveryRecorder)$' -v 2>&1); then
    printf '%s\n' "$out" | tail -n 40
else
    status=$?
    printf '%s\n' "$out" >&2
    exit "$status"
fi

# go test can succeed when a named test is missing.
for name in TestEngineShards/credentials-run_red_inventory TestCredentialRunPolicyEditBracket \
    TestCredentialRunNativeStepsDefined TestCredentialRunRecoveryRecorder; do
    if ! printf '%s\n' "$out" | grep -qF -- "--- PASS: $name ("; then
        printf 'Missing passing test %s\n' "$name" >&2
        exit 1
    fi
done

for id in 11 12; do
    tag="  @wip @slice-31 @ID-CREDRUN-$id @engine @linux"
    if ! count=$(grep -cxF "$tag" features/credentials-run.feature) || [ "$count" -ne 1 ]; then
        printf 'Expected exactly one tag line for CREDRUN-%s\n' "$id" >&2
        exit 1
    fi
done

grep -qF '"@ID-CREDRUN-10", "@ID-CREDRUN-11", "@ID-CREDRUN-12"}' features/credential_run_definitions_test.go
