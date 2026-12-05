package porttest

import (
	"path"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

// PathsWorld builds the layout a case resolves. Root is an absolute directory
// that holds no link. A fake has nothing to build, and learns each expectation
// from Resolves.
type PathsWorld interface {
	Root() string
	Dir(dir string)
	File(file string)
	Link(link, target string)
	Retarget(link, target string)
	Resolves(input, want string)
}

// PathsContract holds a Paths fake and the disk adapter to the same answers.
func PathsContract(t *testing.T, fixture func(t *testing.T) (port.Paths, PathsWorld)) {
	t.Helper()
	cases := []struct {
		name  string
		build func(w PathsWorld) (input, want string)
	}{
		{"a path without links returns itself", func(w PathsWorld) (string, string) {
			dir := path.Join(w.Root(), "plain", "state")
			w.Dir(dir)
			return dir, dir
		}},
		{"an absolute link returns its target", func(w PathsWorld) (string, string) {
			target, link := path.Join(w.Root(), "target"), path.Join(w.Root(), "link")
			w.Dir(target)
			w.Link(link, target)
			return link, target
		}},
		{"an ancestor link returns the target below it", func(w PathsWorld) (string, string) {
			real, link := path.Join(w.Root(), "real"), path.Join(w.Root(), "linked")
			w.Dir(path.Join(real, "state"))
			w.Link(link, real)
			return path.Join(link, "state"), path.Join(real, "state")
		}},
		{"a chain of relative links returns the final target", func(w PathsWorld) (string, string) {
			target := path.Join(w.Root(), "chain-target")
			w.Dir(target)
			w.Link(path.Join(w.Root(), "chain-middle"), "chain-target")
			w.Link(path.Join(w.Root(), "chain-start"), "chain-middle")
			return path.Join(w.Root(), "chain-start"), target
		}},
		{"a missing tail is kept below the resolved prefix", func(w PathsWorld) (string, string) {
			target := path.Join(w.Root(), "tail-target")
			w.Dir(target)
			w.Link(path.Join(w.Root(), "tail-link"), target)
			return path.Join(w.Root(), "tail-link", "new", "deeper"), path.Join(target, "new", "deeper")
		}},
		{"a dangling link returns its input", func(w PathsWorld) (string, string) {
			link := path.Join(w.Root(), "dangling")
			w.Link(link, path.Join(w.Root(), "absent"))
			return link, link
		}},
		{"a path below a dangling link returns its input", func(w PathsWorld) (string, string) {
			link := path.Join(w.Root(), "dangling-parent")
			w.Link(link, path.Join(w.Root(), "absent-parent"))
			return path.Join(link, "state"), path.Join(link, "state")
		}},
		{"a link loop returns its input", func(w PathsWorld) (string, string) {
			w.Link(path.Join(w.Root(), "loop-a"), "loop-b")
			w.Link(path.Join(w.Root(), "loop-b"), "loop-a")
			return path.Join(w.Root(), "loop-a"), path.Join(w.Root(), "loop-a")
		}},
		{"a link to a file returns its input", func(w PathsWorld) (string, string) {
			file := path.Join(w.Root(), "state-file")
			w.File(file)
			link := path.Join(w.Root(), "file-link")
			w.Link(link, file)
			return link, link
		}},
		{"a path with a parent reference returns its input", func(w PathsWorld) (string, string) {
			real, link := path.Join(w.Root(), "dotdot-real"), path.Join(w.Root(), "dotdot-link")
			w.Dir(path.Join(real, "inner"))
			w.Dir(path.Join(real, "state"))
			w.Dir(path.Join(w.Root(), "state"))
			w.Link(link, path.Join(real, "inner"))
			input := link + "/../state"
			return input, input
		}},
		{"a relative input returns itself", func(w PathsWorld) (string, string) { return "relative/state", "relative/state" }},
		{"an empty input returns itself", func(w PathsWorld) (string, string) { return "", "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			paths, world := fixture(t)
			input, want := tc.build(world)
			world.Resolves(input, want)
			if got := paths.Resolve(input); got != want {
				t.Fatalf("Resolve(%q) = %q, want %q", input, got, want)
			}
		})
	}
	t.Run("a second call after the link is retargeted returns the first result", func(t *testing.T) {
		paths, world := fixture(t)
		first, second, link := path.Join(world.Root(), "first"), path.Join(world.Root(), "second"), path.Join(world.Root(), "moving")
		world.Dir(first)
		world.Dir(second)
		world.Link(link, first)
		world.Resolves(link, first)
		if got := paths.Resolve(link); got != first {
			t.Fatalf("first Resolve = %q, want %q", got, first)
		}
		world.Retarget(link, second)
		if got := paths.Resolve(link); got != first {
			t.Fatalf("second Resolve = %q, want the first result %q", got, first)
		}
	})
}
