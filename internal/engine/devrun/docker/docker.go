// Package docker removes what a run labeled, through the engine's own API: the
// devcontainer CLI has no down, so the product lists the containers carrying the
// run's exact label and force-removes each one.
package docker

import (
	"context"

	"github.com/moby/moby/client"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// Engine is the Docker engine at the endpoint the run inspected. Coverage is set only in a
// coverage-built product's scenario runs: a proxy container is then stopped, with a short wait,
// before it is removed, because a process the engine kills writes no coverage counters.
type Engine struct{ Coverage bool }

// stopWait is how long a covered proxy has to exit after its stop signal.
const stopWait = 5

var _ port.Engine = Engine{}

// List is the ID of every container, running or not, whose labels hold label.
func (Engine) List(ctx context.Context, endpoint, label string) ([]string, error) {
	api, err := client.New(client.WithHost(endpoint))
	if err != nil {
		return nil, err
	}
	defer func() { _ = api.Close() }()
	listed, err := api.ContainerList(ctx, client.ContainerListOptions{All: true, Filters: make(client.Filters).Add("label", label)})
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, found := range listed.Items {
		ids = append(ids, found.ID)
	}
	return ids, nil
}

// Remove force-removes one container. A covered run's proxy container is stopped first.
func (e Engine) Remove(ctx context.Context, endpoint, id string) error {
	api, err := client.New(client.WithHost(endpoint))
	if err != nil {
		return err
	}
	defer func() { _ = api.Close() }()
	if e.Coverage {
		if inspected, err := api.ContainerInspect(ctx, id, client.ContainerInspectOptions{}); err == nil && inspected.Container.Config != nil {
			if _, proxy := inspected.Container.Config.Labels[port.ProxyLabelKey]; proxy {
				// A failed stop leaves the force-remove below to end it.
				timeout := stopWait
				_, _ = api.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: &timeout})
			}
		}
	}
	_, err = api.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true})
	return err
}
