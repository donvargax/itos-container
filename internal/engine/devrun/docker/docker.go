// Package docker removes what a run labeled, through the engine's own API: the
// devcontainer CLI has no down, so the product lists the containers carrying the
// run's exact label and force-removes each one.
package docker

import (
	"context"

	"github.com/moby/moby/client"

	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// Engine is the Docker engine at the endpoint the run inspected.
type Engine struct{}

var _ port.Engine = Engine{}

// Remove lists every container, running or not, whose labels hold label, and
// force-removes each; every call keeps the ten-second call limit. It stops at the
// first failure and reports it, so the run reports an incomplete cleanup.
func (Engine) Remove(ctx context.Context, endpoint, label string) error {
	api, err := client.New(client.WithHost(endpoint))
	if err != nil {
		return err
	}
	defer func() { _ = api.Close() }()
	call, end := context.WithTimeout(ctx, budget.CallDuration)
	listed, err := api.ContainerList(call, client.ContainerListOptions{All: true, Filters: make(client.Filters).Add("label", label)})
	end()
	if err != nil {
		return err
	}
	for _, found := range listed.Items {
		call, end := context.WithTimeout(ctx, budget.CallDuration)
		_, err := api.ContainerRemove(call, found.ID, client.ContainerRemoveOptions{Force: true})
		end()
		if err != nil {
			return err
		}
	}
	return nil
}
