package domain

import (
	"github.com/donvargax/itos-container/internal/engine/approval/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// Preflight composes local refusal, fresh inspection and current approval without
// granting consent. Freeze still atomically checks the inspected generation.
type Preflight struct {
	Service
	Local     port.StagedReadiness
	Canonical port.PreflightCodec
}

func (s Preflight) Inspect() port.View {
	v := port.View{Status: "missing"}
	uid, gid := s.Host.Identity()
	if v.Failure = IdentityFailure(uid, gid); v.Failure != "" {
		return v
	}
	v.Inspection = s.Local.InspectBeforeEngine(func(r readiness.Result) bool {
		v.Field = Mismatch(r, uid)
		if v.Field != "" {
			v.Failure = "identity.mismatch"
			return false
		}
		v.Record, v.Failure = s.Store.Read(s.Canonical.LocalCandidate(r, uid, gid))
		if v.Failure != "" {
			v.Status = "invalid"
			return false
		}
		// A missing or changed approval goes on to the engine and the CLI too: what
		// a person reviews is the complete candidate.
		if v.Record.Generation != "" {
			v.Status = "changed"
		}
		return true
	})
	if v.Failure != "" || !v.Inspection.Ready {
		return v
	}
	v.Candidate, v.Failure = Resolve(v.Inspection, uid, gid, s.Codec)
	if v.Failure != "" {
		v.Field = Mismatch(v.Inspection, uid)
		return v
	}
	v.Socket = s.Host.Socket(v.Inspection.Engine.Endpoint)
	if v.Socket == "" {
		v.Failure = "identity.unavailable"
		return v
	}
	if v.Record.Generation == "" {
		return v
	}
	if v.Record.Canonical == v.Candidate.Canonical {
		v.Status = "matching"
	} else {
		v.ChangedPaths = s.Canonical.ChangedPaths(v.Candidate, v.Record, false)
	}
	return v
}
