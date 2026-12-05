package main

import (
	"context"
	"os"
	"runtime"

	approvalport "github.com/donvargax/itos-container/internal/engine/approval/port"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
	readinessdisk "github.com/donvargax/itos-container/internal/engine/readiness/disk"
	readinessport "github.com/donvargax/itos-container/internal/engine/readiness/port"
	readinesssource "github.com/donvargax/itos-container/internal/engine/readiness/source"
	sessioncodec "github.com/donvargax/itos-container/internal/engine/session/codec"
	sessiondisk "github.com/donvargax/itos-container/internal/engine/session/disk"
	sessiondomain "github.com/donvargax/itos-container/internal/engine/session/domain"
	sessionport "github.com/donvargax/itos-container/internal/engine/session/port"
)

// credentialRunner gives each run the source observation of its own approved
// grants. The grants are known only once approval is frozen, so the checked
// sources are built here, per run, and never shared between runs.
type credentialRunner struct {
	sessiondomain.Runner
	state string
	codec sessioncodec.JSON
}

func (r credentialRunner) Run(ctx context.Context, durable approvalport.Durable, argv []string, streams sessionport.Streams) sessionport.RunResult {
	if binding, failure := r.codec.Frozen(durable.Frozen); failure == "" && binding.Credentials != ([2]approvalport.CredentialGrant{}) {
		var grants []policyport.Credential
		for _, grant := range binding.Credentials {
			if grant.Kind != "" {
				grants = append(grants, policyport.Credential{Kind: grant.Kind, Source: grant.Source})
			}
		}
		// The run's observed checkout identity is the policy pin the observation must see
		// again; the frozen approval holds no device.
		input := readinesssource.AccountInput(readinessport.CredentialInput{
			Root: binding.Checkout.Root, State: r.state, UID: int64(os.Geteuid()), OS: runtime.GOOS, Architecture: runtime.GOARCH,
			PolicyDevice: durable.Checkout.Device, PolicyInode: durable.Checkout.Inode,
		}, accountLookup)
		r.Sources = &sessiondisk.CheckedSources{FS: &readinessdisk.CredentialFiles{}, Input: input, Grants: grants}
	}
	return r.Runner.Run(ctx, durable, argv, streams)
}
