package docker

import (
	"testing"

	"github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
)

const codexDirectory = "/home/person/.codex-login"

func codexHost() *container.HostConfig {
	pids, init := int64(4096), false
	return &container.HostConfig{
		NetworkMode: "none", ReadonlyRootfs: true, CapDrop: []string{"ALL"}, SecurityOpt: []string{"no-new-privileges"},
		Resources: container.Resources{PidsLimit: &pids}, RestartPolicy: container.RestartPolicy{Name: "no"},
		IpcMode: "private", CgroupnsMode: "private", Init: &init, LogConfig: container.LogConfig{Type: "none"},
		Tmpfs: map[string]string{"/tmp": "rw,exec,nosuid,nodev,mode=1777"},
		Mounts: []mount.Mount{
			{Type: mount.TypeVolume, Source: "anchor", Target: "/workspace", VolumeOptions: &mount.VolumeOptions{NoCopy: true}},
			{Type: mount.TypeBind, Source: codexDirectory, Target: "/run/itos-container/codex-login"},
		},
	}
}

func codexPoints() []container.MountPoint {
	return []container.MountPoint{
		{Type: mount.TypeVolume, Name: "anchor", Driver: "local", Destination: "/workspace", RW: true},
		{Type: mount.TypeBind, Source: codexDirectory, Destination: "/run/itos-container/codex-login", RW: true, Propagation: mount.PropagationRPrivate},
		{Type: mount.TypeTmpfs, Destination: "/tmp", RW: true},
	}
}

func TestWorkerHostAcceptsExactlyTheApprovedLoginBind(t *testing.T) {
	if !safeHost(codexHost(), "anchor", codexDirectory) {
		t.Fatal("the approved login bind was refused")
	}
	for name, change := range map[string]func(*container.HostConfig){
		"read-only":       func(h *container.HostConfig) { h.Mounts[1].ReadOnly = true },
		"other source":    func(h *container.HostConfig) { h.Mounts[1].Source = "/home/person/.codex" },
		"other target":    func(h *container.HostConfig) { h.Mounts[1].Target = "/run/itos-container/codex" },
		"bind options":    func(h *container.HostConfig) { h.Mounts[1].BindOptions = &mount.BindOptions{} },
		"volume options":  func(h *container.HostConfig) { h.Mounts[1].VolumeOptions = &mount.VolumeOptions{} },
		"tmpfs options":   func(h *container.HostConfig) { h.Mounts[1].TmpfsOptions = &mount.TmpfsOptions{} },
		"image options":   func(h *container.HostConfig) { h.Mounts[1].ImageOptions = &mount.ImageOptions{} },
		"consistency":     func(h *container.HostConfig) { h.Mounts[1].Consistency = mount.ConsistencyFull },
		"volume not bind": func(h *container.HostConfig) { h.Mounts[1].Type = mount.TypeVolume },
		"missing":         func(h *container.HostConfig) { h.Mounts = h.Mounts[:1] },
		"duplicate":       func(h *container.HostConfig) { h.Mounts = append(h.Mounts, h.Mounts[1]) },
		"extra credential": func(h *container.HostConfig) {
			h.Mounts = append(h.Mounts, mount.Mount{Type: mount.TypeBind, Source: "/x", Target: "/y"})
		},
	} {
		h := codexHost()
		change(h)
		if safeHost(h, "anchor", codexDirectory) {
			t.Errorf("%s: accepted", name)
		}
	}
	if safeHost(codexHost(), "anchor", "") {
		t.Error("accepted a login bind the record does not own")
	}
	if safeHost(codexHost(), "anchor", "/home/person/other") {
		t.Error("accepted a login bind of another directory")
	}
}

func TestWorkerMountsAcceptExactlyTheMaterializedLoginBind(t *testing.T) {
	if !safeMounts(codexPoints(), "anchor", "", codexDirectory) {
		t.Fatal("the materialized login bind was refused")
	}
	for name, change := range map[string]func([]container.MountPoint){
		"read-only":    func(m []container.MountPoint) { m[1].RW = false },
		"propagation":  func(m []container.MountPoint) { m[1].Propagation = mount.PropagationShared },
		"other source": func(m []container.MountPoint) { m[1].Source = "/home/person/.codex" },
		"named":        func(m []container.MountPoint) { m[1].Name = "n" },
		"driver":       func(m []container.MountPoint) { m[1].Driver = "local" },
		"volume":       func(m []container.MountPoint) { m[1].Type = mount.TypeVolume },
	} {
		points := codexPoints()
		change(points)
		if safeMounts(points, "anchor", "", codexDirectory) {
			t.Errorf("%s: accepted", name)
		}
	}
	if safeMounts(codexPoints(), "anchor", "", "") {
		t.Error("accepted a login mount the record does not own")
	}
	if safeMounts(codexPoints()[:1], "anchor", "", codexDirectory) {
		t.Error("accepted a missing login mount")
	}
	if safeMounts(append(codexPoints(), codexPoints()[1]), "anchor", "", codexDirectory) {
		t.Error("accepted a duplicated login mount")
	}
}

func TestObservationNamesTheLoginDirectoryOnlyWhenBothViewsAgree(t *testing.T) {
	inspect := func(h *container.HostConfig, points []container.MountPoint) port.Observation {
		var o port.Observation
		observeWorkerMounts(container.InspectResponse{HostConfig: h, Mounts: points}, false, &o)
		return o
	}
	o := inspect(codexHost(), codexPoints())
	if o.CodexLogin != codexDirectory || !o.AnchorExact || !o.CredentialExact || o.CredentialMounts != ([2]port.CredentialMount{}) {
		t.Fatalf("%#v", o)
	}
	for name, mutate := range map[string]func(*container.HostConfig, []container.MountPoint){
		"not materialized":  func(_ *container.HostConfig, m []container.MountPoint) { m[1].RW = false },
		"read-only request": func(h *container.HostConfig, _ []container.MountPoint) { h.Mounts[1].ReadOnly = true },
		"request with option": func(h *container.HostConfig, _ []container.MountPoint) {
			h.Mounts[1].BindOptions = &mount.BindOptions{}
		},
		"duplicate request": func(h *container.HostConfig, _ []container.MountPoint) {
			h.Mounts = append(h.Mounts, h.Mounts[1])
		},
	} {
		h, points := codexHost(), codexPoints()
		mutate(h, points)
		got := inspect(h, points)
		if got.CodexLogin == codexDirectory && got.AnchorExact {
			t.Errorf("%s: accepted", name)
		}
	}
	h := codexHost()
	h.Mounts = h.Mounts[:1]
	if got := inspect(h, codexPoints()); got.CodexLogin != "" || got.AnchorExact {
		t.Errorf("a login mount nobody requested was accepted: %#v", got)
	}
	if codexMounts("") != 0 || codexMounts(codexDirectory) != 1 {
		t.Error("login mount count changed")
	}
}
