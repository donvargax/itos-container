package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	approvaldisk "github.com/donvargax/itos-container/internal/engine/approval/disk"
	readinessport "github.com/donvargax/itos-container/internal/engine/readiness/port"
	readinesssource "github.com/donvargax/itos-container/internal/engine/readiness/source"
	"github.com/donvargax/itos-container/internal/slices/doctor/inspection"
)

func TestEveryCommandResolvesTheSelectedStateOnceThroughSharedPaths(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	target, link, home := filepath.Join(base, "target"), filepath.Join(base, "link"), filepath.Join(base, "home")
	for _, dir := range []string{target, home} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, xdg, want string }{
		{"selected link", link, target},
		{"empty with a linked HOME/.local", "", filepath.Join(base, "local-target", "state")},
		{"relative", "relative", "relative"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.xdg == "" {
				if err := os.Symlink(filepath.Join(base, "local-target"), filepath.Join(home, ".local")); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(filepath.Join(base, "local-target"), 0700); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Remove(filepath.Join(home, ".local")) })
			}
			t.Setenv("XDG_STATE_HOME", tc.xdg)
			t.Setenv("HOME", home)
			for _, command := range []string{"doctor", "approve", "run", "status", "stop"} {
				service, _ := approvalServices(command, nil, io.Discard, io.Discard)
				store, state := protectedState(service)
				if store.StateHome != tc.want {
					t.Fatalf("%s: store state %q, want %q", command, store.StateHome, tc.want)
				}
				if store.Paths == nil {
					t.Fatalf("%s: the store has no Paths", command)
				}
				sources := service.Readiness.(inspection.Readiness).Inspector.Sources.(readinesssource.Credentials)
				if sources.Paths != store.Paths {
					t.Fatalf("%s: credential sources hold another Paths instance", command)
				}
				want := readinesssource.SelectedState(tc.want, home)
				if sources.Input.State != want || state != want {
					t.Fatalf("%s: credential input state %q and inspection state %q, want %q", command, sources.Input.State, state, want)
				}
				if _, inspected := credentialInspection(store.Paths, readinessport.CredentialInput{State: state}); inspected.Observer.(readinesssource.Credentials).Paths != store.Paths {
					t.Fatalf("%s: credential inspection holds another Paths instance", command)
				}
			}
		})
	}
}

func TestRunsResolveThroughAPathsOfTheirOwn(t *testing.T) {
	first, _ := approvalServices("run", nil, io.Discard, io.Discard)
	second, _ := approvalServices("run", nil, io.Discard, io.Discard)
	if first.Store.(approvaldisk.Store).Paths == second.Store.(approvaldisk.Store).Paths {
		t.Fatal("two commands share one Paths memory")
	}
}
