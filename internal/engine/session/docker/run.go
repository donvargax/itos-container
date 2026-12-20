package docker

import (
	"context"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"

	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	"github.com/donvargax/itos-container/internal/engine/session/port"
)

type runConnection struct {
	*connection
}

func (e Engine) OpenRun(ctx context.Context, b port.Binding) (port.RunConnection, port.Outcome) {
	c, failure := e.open(ctx, b, port.EnvironmentMissing)
	if failure != "" {
		return nil, failure
	}
	return &runConnection{connection: c.(*connection)}, ""
}

func safeVolumeMount(m mount.Mount, source, target string) bool {
	return source != "" && m.Type == mount.TypeVolume && m.Source == source && m.Target == target && !m.ReadOnly &&
		m.BindOptions == nil && m.VolumeOptions != nil && m.VolumeOptions.NoCopy && m.VolumeOptions.Subpath == "" &&
		m.VolumeOptions.DriverConfig == nil && len(m.VolumeOptions.Labels) == 0
}

func safeMounts(mounts []container.MountPoint, root, homeName string, credentials ...port.CredentialMount) bool {
	seen := map[string]bool{}
	bind, tmp, home := false, false, false
	for _, m := range mounts {
		switch {
		case m.Type == mount.TypeVolume && m.Name == root && m.Driver == "local" && m.Destination == "/workspace" && m.RW && (m.Propagation == "" || m.Propagation == mount.PropagationRPrivate) && !bind:
			bind = true
		case homeName != "" && !home && m.Destination == "/home/itos" && m.Type == mount.TypeVolume && m.Name == homeName && m.Driver == "local" && m.RW && (m.Propagation == "" || m.Propagation == mount.PropagationRPrivate):
			home = true
		case m.Type == mount.TypeTmpfs && m.Destination == "/tmp" && !tmp:
			tmp = true
		default:
			matched := false
			for _, credential := range credentials {
				if !seen[credential.Kind] && m.Type == mount.TypeBind && m.Source == credential.Source && m.Destination == credential.Target && !m.RW && m.Name == "" && m.Driver == "" && (m.Propagation == "" || m.Propagation == mount.PropagationRPrivate) {
					seen[credential.Kind] = true
					matched = true
					break
				}
			}
			if !matched {
				return false
			}
		}
	}
	// Docker represents HostConfig.Tmpfs separately on some API versions. The
	// exact tmpfs options are always verified in HostConfig before start.
	return bind && home == (homeName != "") && len(seen) == len(credentials)
}

func (c *runConnection) Wait(ctx context.Context, id string) (int, port.Outcome) {
	if !c.pin.Unchanged() {
		return 0, port.Refused
	}
	// Bound the HTTP handshake, while the acknowledged wait stream can live for
	// the whole foreground workload. This is not a ten-second workload timeout.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	timer := time.AfterFunc(budget.CallDuration, cancel)
	result := c.api.ContainerWait(ctx, id, client.ContainerWaitOptions{Condition: container.WaitConditionNotRunning})
	timer.Stop()
	select {
	case status := <-result.Result:
		if status.Error != nil || status.StatusCode < 0 || status.StatusCode > 255 || !c.pin.Unchanged() {
			return 0, port.ExecutionFailed
		}
		return int(status.StatusCode), ""
	case <-result.Error:
		if ctx.Err() != nil {
			return 0, port.ExecutionFailed
		}
		return 0, port.EngineLost
	case <-ctx.Done():
		return 0, port.ExecutionFailed
	}
}
func (c *runConnection) RemoveRun(ctx context.Context, id string) {
	if !c.pin.Unchanged() {
		return
	}
	call, cancel := c.call(ctx)
	defer cancel()
	_, _ = c.api.ContainerRemove(call, id, client.ContainerRemoveOptions{Force: true})
}

func (c *runConnection) Signal(ctx context.Context, id, signal string) port.Outcome {
	if !c.pin.Unchanged() {
		return port.Refused
	}
	call, cancel := c.call(ctx)
	defer cancel()
	_, err := c.api.ContainerKill(call, id, client.ContainerKillOptions{Signal: signal})
	if err != nil {
		return port.ExecutionFailed
	}
	return ""
}
