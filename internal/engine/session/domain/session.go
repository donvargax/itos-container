// Package domain owns recovery: it reads session records and removes what they own.
package domain

import (
	"github.com/donvargax/itos-container/internal/engine/session/port"
)

func complete(intent port.Intent, record port.Record, id string) port.Outcome {
	record.ContainerID, record.Stage = id, "absent"
	if failure := intent.Save(record); failure != "" {
		return port.CompletionWrite
	}
	return port.Complete
}
