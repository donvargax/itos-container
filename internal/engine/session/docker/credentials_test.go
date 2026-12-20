package docker

import (
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"

	sp "github.com/donvargax/itos-container/internal/engine/session/port"
)

// Recovery observes the requested and materialized mounts an earlier start left on a worker.
func TestInspectRecoversOnlyExactWorkerMounts(t *testing.T) {
	anchor, id := "itos-container-anchor-"+strings.Repeat("a", 64), strings.Repeat("c", 64)
	home := "itos-container-home-" + strings.Repeat("b", 64)
	directory := "/dev/shm/itos-container-" + strings.Repeat("d", 32)
	credential := sp.CredentialMount{Kind: "claude-token", Source: directory + "/claude-token", Target: sp.CredentialTarget("claude-token")}
	volume := func(source, target string) mount.Mount {
		return mount.Mount{Type: mount.TypeVolume, Source: source, Target: target, VolumeOptions: &mount.VolumeOptions{NoCopy: true}}
	}
	for name, defect := range map[string]func(*container.InspectResponse){
		"exact":              nil,
		"requested source":   func(v *container.InspectResponse) { v.HostConfig.Mounts[2].Source = "/elsewhere" },
		"requested writable": func(v *container.InspectResponse) { v.HostConfig.Mounts[2].ReadOnly = false },
		"requested duplicate": func(v *container.InspectResponse) {
			v.HostConfig.Mounts = append(v.HostConfig.Mounts, v.HostConfig.Mounts[1])
		},
		"materialized source":   func(v *container.InspectResponse) { v.Mounts[2].Source = "/elsewhere" },
		"materialized writable": func(v *container.InspectResponse) { v.Mounts[2].RW = true },
		"materialized missing":  func(v *container.InspectResponse) { v.Mounts = v.Mounts[:2] },
	} {
		t.Run(name, func(t *testing.T) {
			e, b, a, _ := seededFixture(t)
			b.Home = true
			v := a.seedContainer(id, "worker", b.ImageID, "running", nil)
			v.HostConfig = &container.HostConfig{Mounts: []mount.Mount{volume(anchor, "/workspace"), volume(home, "/home/itos"), {Type: mount.TypeBind, Source: credential.Source, Target: credential.Target, ReadOnly: true}}}
			v.Mounts = []container.MountPoint{
				{Type: mount.TypeVolume, Name: anchor, Driver: "local", Destination: "/workspace", RW: true},
				{Type: mount.TypeVolume, Name: home, Driver: "local", Destination: "/home/itos", RW: true},
				{Type: mount.TypeBind, Source: credential.Source, Destination: credential.Target},
			}
			if defect != nil {
				defect(v)
			}
			c, f := e.OpenRun(t.Context(), b)
			if f != "" {
				t.Fatal(f)
			}
			defer c.Close()
			o, status := c.Inspect(t.Context(), id)
			if status != sp.Observed {
				t.Fatal(status)
			}
			if defect != nil {
				if o.AnchorExact || o.HomeExact || o.CredentialExact {
					t.Fatal("altered mounts acquired recovery authority", o)
				}
			} else if !o.AnchorExact || o.AnchorName != anchor || !o.HomeExact || o.HomeName != home || !o.CredentialExact ||
				o.CredentialMounts[sp.CredentialIndex(credential.Kind)] != credential {
				t.Fatal("inspection did not recover the workspace, home and credential mounts", o)
			}
		})
	}
}
