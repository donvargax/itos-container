package docker

import (
	"context"
	"io"

	"github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

func (c *runConnection) CopyProxyLog(ctx context.Context, id string, w port.Writer) port.Outcome {
	if !c.pin.Unchanged() {
		return port.Refused
	}
	call, cancel := c.call(ctx)
	defer cancel()
	stream, err := c.api.ContainerLogs(call, id, client.ContainerLogsOptions{ShowStdout: true})
	if err != nil {
		if !c.pin.Unchanged() {
			return port.Refused
		}
		return port.ExecutionFailed
	}
	defer func() { _ = stream.Close() }()
	_, err = stdcopy.StdCopy(w, io.Discard, stream)
	if !c.pin.Unchanged() {
		return port.Refused
	}
	if err != nil {
		return port.ExecutionFailed
	}
	return ""
}
