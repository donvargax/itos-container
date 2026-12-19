package domain

import (
	"context"

	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func cleanupRun(ctx context.Context, intent port.Intent, connection port.RunConnection) port.Outcome {
	if failure := intent.Validate(); failure != "" {
		return failure
	}
	if failure := connection.Check(ctx); failure != "" {
		return failure
	}
	record := intent.Record()
	id := record.ContainerID
	if id == "" {
		observed, status := connection.Inspect(ctx, record.Name)
		// As in unstarted cleanup, a name-only 404 cannot fence a delayed create.
		// Preserve the intent until a concrete owned ID can establish absence.
		if status != port.Observed {
			return port.Uncertain
		}
		if !owns(record, observed) {
			return port.Refused
		}
		id = observed.ID
	}
	observed, status := connection.Inspect(ctx, id)
	if status == port.NotFound && record.ContainerID != "" {
		return completeRun(ctx, intent, connection, record, id)
	}
	if status == port.Changed {
		return port.Refused
	}
	if status != port.Observed || !observed.StatePresent {
		return port.Incomplete
	}
	if observed.ID != id || !owns(record, observed) || record.Stage == "absent" {
		return port.Refused
	}
	record.ContainerID, record.Stage = id, "owned"
	if failure := intent.Save(record); failure != "" {
		return port.OwnershipWrite
	}
	if failure := intent.Validate(); failure != "" {
		return failure
	}
	if failure := connection.Check(ctx); failure != "" {
		return failure
	}
	connection.RemoveRun(ctx, id)
	_, status = connection.Inspect(ctx, id)
	if status == port.Changed {
		return port.Refused
	}
	if status != port.NotFound {
		return port.Incomplete
	}
	return completeRun(ctx, intent, connection, record, id)
}

func owns(record port.Record, observed port.Observation) bool {
	return record.OwnsCredentialMounts(observed) && port.HexID(observed.ID) && observed.Name == record.Name && observed.ImageID == record.ImageID &&
		observed.Token == record.NameToken() && observed.Project == record.Project && observed.Fingerprint == record.Fingerprint
}
