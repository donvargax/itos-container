package devcontainer

import (
	"encoding/csv"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// mountSources are the bind sources of the merged configuration (mounts, workspaceMount, and the
// --mount and --volume flags of runArgs) that lie below the checkout root and whose links lead
// somewhere other than where they are written, so the approval binds where each source really
// resolves and the run mounts that place, not the link. A source outside the root is an explicit
// host mount and has no entry; one that resolves to where it is written has none either, as the
// path in the configuration already names it. A source that does not exist yet resolves through
// the links of its nearest existing parent.
func mountSources(root string, merged map[string]any) []port.MountSource {
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []port.MountSource
	for _, source := range bindSources(merged) {
		below, ok := strings.CutPrefix(source, root+"/")
		if !ok {
			continue
		}
		below = path.Clean("./" + below)
		if below == "." || below == ".." || strings.HasPrefix(below, "../") || seen[below] {
			continue
		}
		seen[below] = true
		resolved := resolve(filepath.Join(root, below))
		place := resolved
		if rel, err := filepath.Rel(real, resolved); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			place = filepath.ToSlash(rel)
		}
		if place != below {
			out = append(out, port.MountSource{Source: below, Resolved: place})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Source < out[j].Source })
	return out
}

// resolve is a path with every link followed, one that leads to a place that does not exist
// included: a link is read as it lies, so its destination is the place and what is missing below
// the last place that exists is kept as written. A path that loops through too many links is
// returned as it is.
func resolve(full string) string {
	parts, current, links := strings.Split(full, "/"), "/", 0
	for len(parts) > 0 {
		part := parts[0]
		parts = parts[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			current = filepath.Dir(current)
			continue
		}
		next := filepath.Join(current, part)
		info, err := os.Lstat(next)
		if err != nil {
			return filepath.Join(append([]string{next}, parts...)...)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			current = next
			continue
		}
		destination, err := os.Readlink(next)
		if links++; err != nil || links > maxLinks {
			return full
		}
		if filepath.IsAbs(destination) {
			current = "/"
		}
		parts = append(strings.Split(destination, "/"), parts...)
	}
	return current
}

// maxLinks is the most links a path may pass through, as the system's own limit.
const maxLinks = 40

// bindSources are the source texts of the configuration's mounts, as written.
func bindSources(merged map[string]any) []string {
	var out []string
	fields := func(text string) {
		reader := csv.NewReader(strings.NewReader(text))
		reader.LazyQuotes, reader.FieldsPerRecord = true, -1
		record, err := reader.Read()
		if err != nil {
			return
		}
		for _, field := range record {
			if name, value, ok := strings.Cut(field, "="); ok && (name == "source" || name == "src") {
				out = append(out, value)
			}
		}
	}
	mount := func(value any) {
		switch v := value.(type) {
		case string:
			fields(v)
		case map[string]any:
			for _, key := range []string{"source", "src"} {
				if text, ok := v[key].(string); ok {
					out = append(out, text)
				}
			}
		}
	}
	list, _ := merged["mounts"].([]any)
	for _, item := range list {
		mount(item)
	}
	if text, ok := merged["workspaceMount"].(string); ok {
		fields(text)
	}
	args, _ := merged["runArgs"].([]any)
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		if !joined && (name == "--mount" || name == "--volume" || name == "-v") && i+1 < len(args) {
			value, _ = args[i+1].(string)
			i++
		}
		switch name {
		case "--mount":
			fields(value)
		case "--volume", "-v":
			source, _, _ := strings.Cut(value, ":")
			out = append(out, source)
		}
	}
	return out
}

// envFiles are the host places the docker client or the engine reads from a run argument, each as the
// configuration spells it, where they really are: the files of --env-file, --label-file and the
// seccomp profile of --security-opt, the device of --device and of the five device limits, the files and
// socket paths of the log options that name one, and the device of a local volume's --mount, joined by
// "=" or as the next argument. They are opened as the kernel does, so ".." after a link leaves the
// folder the link leads to, where a mount's source is cleaned first, and the same text and its cleaned
// spelling can lead to two files: each spelling has its own entry. A place below the checkout root is
// held by its spelling after the root, resolved below the root or as a whole path; any other absolute
// place by its whole spelling. A place that lies where its spelling names has no entry. A relative
// spelling is read from "/", where the devcontainer CLI runs and hands the argument to docker, so it is
// held as that absolute path.
func envFiles(root string, merged map[string]any) []port.MountSource {
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []port.MountSource
	args, _ := merged["runArgs"].([]any)
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		if !joined && hostPlaceFlag(name) && i+1 < len(args) {
			value, _ = args[i+1].(string)
			i++
		}
		for _, value := range hostPlaces(name, value) {
			if !filepath.IsAbs(value) {
				// the devcontainer CLI runs from "/" and hands the argument to docker, which reads it there
				value = "/" + value
			}
			resolved := resolve(value)
			source, named := value, path.Clean(value)
			// below the root by its spelling: the kernel reads a run of slashes as one, so the spelling after
			// the root starts where the first name does and an outside path never shares its key
			if below, ok := strings.CutPrefix(value, root+"/"); ok && stays(strings.TrimLeft(below, "/")) {
				below = strings.TrimLeft(below, "/")
				source, named = below, path.Clean("./"+below)
				if rel, err := filepath.Rel(real, resolved); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					resolved = filepath.ToSlash(rel)
				}
			}
			if seen[source] {
				continue
			}
			seen[source] = true
			if resolved != named {
				out = append(out, port.MountSource{Source: source, Resolved: resolved})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Source < out[j].Source })
	return out
}

// stays is whether a spelling after the root names a place below it once cleaned: not the root itself
// and not through a ".." component, where a name that only starts with two dots is a name like any.
func stays(below string) bool {
	cleaned := path.Clean("./" + below)
	return cleaned != "." && cleaned != ".." && !strings.HasPrefix(cleaned, "../")
}
