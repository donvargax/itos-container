package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// proxyPort is where the product's proxy listens, on every interface of its container.
const proxyPort = "3128"

// Egress makes an open run's own networks and proxy through the engine's API. Executable is the
// product's own program, bound read-only into the proxy container, which runs it as
// "__egress-proxy -- open". Coverage is the folder a coverage-built product's scenarios collect
// counters in, empty in every other run: the proxy container then gets that folder, writable,
// and GOCOVERDIR naming it, so the proxy's counters leave the container (T-131).
type Egress struct{ Executable, Coverage string }

var _ port.Egress = Egress{}

// isolatedGateway is the bridge option that gives the internal network no address on the host. Without
// it Docker gives every bridge, an internal one too, the first address of its subnet on the host, and a
// workload that connects there reaches any service the host listens on, which an open run's port 443
// and nothing else forbids. The proxy and the workload still reach each other on the network.
const isolatedGateway = "com.docker.network.bridge.gateway_mode_ipv4"

// Start creates the internal network, the outside network and the proxy container on both, starts
// the proxy and waits until it writes its ready record. Both networks carry the run's token under
// port.LabelKey, which Remove finds them by. The proxy container carries it under port.ProxyLabelKey
// instead, which the container cleanup finds it by: the devcontainer CLI takes any container with
// the run's own label for the workload.
func (e Egress) Start(ctx context.Context, endpoint string, open port.Open) (port.Route, error) {
	api, err := client.New(client.WithHost(endpoint))
	if err != nil {
		return port.Route{}, err
	}
	defer func() { _ = api.Close() }()
	labels := map[string]string{port.LabelKey: open.Token}
	internal, outside, name := "itos-container-"+open.Token+"-internal", "itos-container-"+open.Token+"-outside", "itos-container-"+open.Token+"-proxy"
	ipv6 := false
	internalID, err := api.NetworkCreate(ctx, internal, client.NetworkCreateOptions{Driver: "bridge", Internal: true, EnableIPv6: &ipv6, Labels: labels, Options: map[string]string{isolatedGateway: "isolated"}})
	if err != nil {
		return port.Route{}, fmt.Errorf("creating the run's internal network: %w", err)
	}
	outsideID, err := api.NetworkCreate(ctx, outside, client.NetworkCreateOptions{Driver: "bridge", EnableIPv6: &ipv6, Labels: labels})
	if err != nil {
		return port.Route{}, fmt.Errorf("creating the run's outside network: %w", err)
	}
	pids, init := int64(4096), false
	config := &container.Config{Image: open.ProxyImageID, User: open.UID + ":" + open.GID, Entrypoint: []string{}, Cmd: []string{"/itos-container", "__egress-proxy", "--", "open"}, WorkingDir: "/", Healthcheck: &container.HealthConfig{Test: []string{"NONE"}}, Labels: map[string]string{port.ProxyLabelKey: open.Token}}
	mounts := []mount.Mount{{Type: mount.TypeBind, Source: e.Executable, Target: "/itos-container", ReadOnly: true}}
	if e.Coverage != "" {
		config.Env = []string{"GOCOVERDIR=" + e.Coverage}
		mounts = append(mounts, mount.Mount{Type: mount.TypeBind, Source: e.Coverage, Target: e.Coverage})
	}
	host := &container.HostConfig{NetworkMode: container.NetworkMode(outside), ReadonlyRootfs: true, CapDrop: []string{"ALL"}, SecurityOpt: []string{"no-new-privileges"}, Resources: container.Resources{PidsLimit: &pids}, RestartPolicy: container.RestartPolicy{Name: "no"}, IpcMode: "private", CgroupnsMode: "private", Init: &init, Sysctls: map[string]string{"net.ipv4.ip_forward": "0"}, LogConfig: container.LogConfig{Type: "json-file", Config: map[string]string{"max-size": "64m", "max-file": "1", "mode": "blocking"}}, Mounts: mounts}
	networking := &network.NetworkingConfig{EndpointsConfig: map[string]*network.EndpointSettings{internal: {NetworkID: internalID.ID}, outside: {NetworkID: outsideID.ID}}}
	created, err := api.ContainerCreate(ctx, client.ContainerCreateOptions{Name: name, Config: config, HostConfig: host, NetworkingConfig: networking})
	if err != nil {
		return port.Route{}, fmt.Errorf("creating the run's proxy container: %w", err)
	}
	if _, err := api.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
		return port.Route{}, fmt.Errorf("starting the run's proxy container: %w", err)
	}
	for ready := false; !ready; {
		if ready, err = e.ready(ctx, api, created.ID); err != nil {
			return port.Route{}, err
		}
		if !ready {
			select {
			case <-time.After(200 * time.Millisecond):
			case <-ctx.Done():
				return port.Route{}, errors.New("the run's proxy was not ready in time")
			}
		}
	}
	inspected, err := api.ContainerInspect(ctx, created.ID, client.ContainerInspectOptions{})
	if err != nil || inspected.Container.NetworkSettings == nil || inspected.Container.NetworkSettings.Networks[internal] == nil || !inspected.Container.NetworkSettings.Networks[internal].IPAddress.IsValid() {
		return port.Route{}, errors.New("the engine reported no address for the run's proxy on its internal network")
	}
	return port.Route{Network: internal, Proxy: "http://" + inspected.Container.NetworkSettings.Networks[internal].IPAddress.String() + ":" + proxyPort}, nil
}

// ready is whether the proxy has written its ready record to its log. A proxy that has stopped is an error.
func (Egress) ready(ctx context.Context, api *client.Client, id string) (bool, error) {
	state, err := api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return false, fmt.Errorf("inspecting the run's proxy container: %w", err)
	}
	if state.Container.State == nil || !state.Container.State.Running {
		return false, errors.New("the run's proxy container is not running")
	}
	stream, err := api.ContainerLogs(ctx, id, client.ContainerLogsOptions{ShowStdout: true})
	if err != nil {
		return false, fmt.Errorf("reading the run's proxy log: %w", err)
	}
	defer func() { _ = stream.Close() }()
	var log bytes.Buffer
	if _, err := stdcopy.StdCopy(&log, io.Discard, io.LimitReader(stream, 1<<16)); err != nil {
		return false, nil
	}
	return bytes.Contains(log.Bytes(), []byte(`"event":"ready"`)), nil
}

// Remove deletes every network carrying the run's label.
func (Egress) Remove(ctx context.Context, endpoint, label string) error {
	api, err := client.New(client.WithHost(endpoint))
	if err != nil {
		return err
	}
	defer func() { _ = api.Close() }()
	listed, err := api.NetworkList(ctx, client.NetworkListOptions{Filters: make(client.Filters).Add("label", label)})
	if err != nil {
		return err
	}
	var failed error
	for _, found := range listed.Items {
		if _, err := api.NetworkRemove(ctx, found.ID, client.NetworkRemoveOptions{}); err != nil {
			failed = err
		}
	}
	return failed
}
