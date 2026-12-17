package domain

import (
	"fmt"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// workspaceVariable is how a configuration names the checkout in a bind source.
const workspaceVariable = "${localWorkspaceFolder}"

// Redirect is the project with the source of each bind mount the approval resolved through a link
// written as the place it approved. It reads the same shapes the inspection did: an entry of mounts
// (a string of comma-delimited fields, or an object), workspaceMount, and the --mount, --volume and
// -v flags of runArgs and the value of its --env-file, joined by "=" or with the value as the next argument. Only a source that is
// the whole of a bind mount's source field and names an approved entry is changed, whether it
// starts with the variable ${localWorkspaceFolder} or with the root and however its "." and ".."
// components are spelled; every other field, argument and key stays as written. Sources the
// approval holds no entry for are left alone: the path itself is what was approved.
//
// Two forms cannot hold the approved place and are written as the equivalent one that can: an object
// mount whose place needs quoting (the CLI builds its text without quotes) becomes a string, and a
// --volume whose place holds a colon becomes a --mount, with the options of the volume that a mount
// holds too. A volume with the SELinux label z or Z cannot be written either way and is refused with
// an error that names the way on; one with any other option a mount has no spelling for stays as
// written.
//
// inherited are the mounts of the approved merged configuration, which the CLI re-merges from the
// image's metadata and the features at every up and keeps the last mount of each target, the
// configuration's own last. One of them that holds a redirected source and whose target the
// project's mounts do not hold is added as a string with only its source changed, so it replaces
// the inherited one that follows the link.
func Redirect(project map[string]any, root string, sources, envFiles []port.MountSource, inherited []any) (map[string]any, error) {
	if len(sources) == 0 && len(envFiles) == 0 {
		return project, nil
	}
	places := make(map[string]string, len(sources))
	for _, source := range sources {
		place := source.Resolved
		if !strings.HasPrefix(place, "/") {
			place = root + "/" + place
		}
		places[source.Source] = place
	}
	files := make(map[string]string, len(envFiles))
	for _, file := range envFiles {
		place := file.Resolved
		if !strings.HasPrefix(place, "/") {
			place = root + "/" + place
		}
		files[file.Source] = place
	}
	// file is the approved place of an --env-file value as the configuration writes it, or "" when none:
	// held by its spelling after the root, or by the whole path, which a relative spelling reads from "/".
	file := func(value string) string {
		full := value
		switch {
		case strings.HasPrefix(value, workspaceVariable+"/"):
			full = root + value[len(workspaceVariable):]
		case !strings.HasPrefix(value, "/"):
			full = "/" + value
		}
		if rest, ok := strings.CutPrefix(full, root+"/"); ok && files[strings.TrimLeft(rest, "/")] != "" {
			return files[strings.TrimLeft(rest, "/")]
		}
		return files[full]
	}
	// place is the approved place of a source as the configuration writes it, or "" when none.
	place := func(source string) string {
		for _, prefix := range []string{workspaceVariable + "/", root + "/"} {
			if rest, ok := strings.CutPrefix(source, prefix); ok {
				if found, ok := places[cleanRelative(rest)]; ok {
					return found
				}
			}
		}
		return ""
	}
	out := make(map[string]any, len(project))
	for key, value := range project {
		out[key] = value
	}
	var held []any
	if list, ok := project["mounts"].([]any); ok {
		held = make([]any, len(list))
		for i, item := range list {
			held[i], _ = redirectMount(item, place)
		}
		out["mounts"] = held
	}
	targets := map[string]bool{}
	for _, item := range held {
		targets[targetOf(item)] = true
	}
	for _, item := range inherited {
		if changed, ok := redirectMount(item, place); ok && !targets[targetOf(changed)] {
			targets[targetOf(changed)] = true
			held = append(held, asText(changed))
			out["mounts"] = held
		}
	}
	if text, ok := project["workspaceMount"].(string); ok {
		out["workspaceMount"], _ = redirectFields(text, place)
	}
	if list, ok := project["runArgs"].([]any); ok {
		args, err := redirectArgs(list, place, file)
		if err != nil {
			return nil, err
		}
		out["runArgs"] = args
	}
	return out, nil
}

// redirectMount is a mount of mounts with its source redirected, and whether it was.
func redirectMount(value any, place func(string) string) (any, bool) {
	switch v := value.(type) {
	case string:
		return redirectFields(v, place)
	case map[string]any:
		out := make(map[string]any, len(v))
		changed := false
		for key, item := range v {
			out[key] = item
			if text, ok := item.(string); ok && (key == "source" || key == "src") && place(text) != "" {
				out[key], changed = place(text), true
			}
		}
		if text, _ := out["source"].(string); changed && quoted("source="+text) != "source="+text {
			return asText(out), true
		}
		if text, _ := out["src"].(string); changed && quoted("src="+text) != "src="+text {
			return asText(out), true
		}
		return out, changed
	}
	return value, false
}

// asText is an object mount as the string of fields the object means, quoting a field that needs it.
func asText(value any) any {
	object, ok := value.(map[string]any)
	if !ok {
		return value
	}
	source, _ := object["source"].(string)
	if source == "" {
		source, _ = object["src"].(string)
	}
	kind, _ := object["type"].(string)
	target, _ := object["target"].(string)
	return strings.Join([]string{quoted("type=" + kind), quoted("source=" + source), quoted("target=" + target)}, ",")
}

// targetOf is the target of a mount, "" when it names none.
func targetOf(value any) string {
	switch v := value.(type) {
	case string:
		for start := 0; start <= len(v); {
			end, held := field(v, start)
			if name, target, ok := strings.Cut(held, "="); ok && (name == "target" || name == "dst" || name == "destination") {
				return target
			}
			start = end + 1
		}
	case map[string]any:
		target, _ := v["target"].(string)
		return target
	}
	return ""
}

// redirectArgs is runArgs with the source of each --mount, --volume and -v redirected.
func redirectArgs(list []any, place, file func(string) string) ([]any, error) {
	args := append([]any{}, list...)
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		at := i
		if !joined && (name == "--mount" || name == "--volume" || name == "-v" || name == "--env-file") && i+1 < len(args) {
			next, isText := args[i+1].(string)
			if !isText {
				continue
			}
			value, at = next, i+1
			i++
		}
		switch name {
		case "--env-file":
			if to := file(value); to != "" {
				args[at] = joinedName(name, to, joined)
			}
		case "--mount":
			if changed, ok := redirectFields(value, place); ok {
				args[at] = joinedName(name, changed, joined)
			}
		case "--volume", "-v":
			changed, ok, err := redirectVolume(value, place)
			if err != nil {
				return nil, err
			}
			if ok {
				if strings.HasPrefix(changed, "type=bind,") {
					// the volume became a mount, whose flag is the one before its value or its own name
					if joined {
						args[at] = "--mount=" + changed
					} else {
						args[at-1], args[at] = "--mount", changed
					}
				} else {
					args[at] = joinedName(name, changed, joined)
				}
			}
		}
	}
	return args, nil
}

func joinedName(name, value string, joined bool) string {
	if joined {
		return name + "=" + value
	}
	return value
}

// redirectVolume is a --volume value, source:target and options, with its source redirected. Where
// the approved place holds a colon the value cannot name it, so it is written as the equivalent
// mount, or left alone when an option has no spelling in a mount.
func redirectVolume(value string, place func(string) string) (string, bool, error) {
	source, rest, found := strings.Cut(value, ":")
	to := place(source)
	if to == "" || !found {
		return value, false, nil
	}
	if !strings.Contains(to, ":") {
		return to + ":" + rest, true, nil
	}
	target, options, _ := strings.Cut(rest, ":")
	parts := []string{"type=bind", quoted("source=" + to), quoted("target=" + target)}
	for _, option := range strings.Split(options, ",") {
		switch option {
		case "", "rw":
		case "ro":
			parts = append(parts, "readonly")
		case "shared", "rshared", "slave", "rslave", "private", "rprivate":
			parts = append(parts, "bind-propagation="+option)
		case "cached", "consistent", "delegated":
			parts = append(parts, "consistency="+option)
		case "z", "Z":
			return "", false, fmt.Errorf("the approved place %q of the volume %q holds a colon, which a volume cannot name and a mount cannot label with the SELinux option %s; rename the folder or drop the option", to, value, option)
		default:
			return value, false, nil
		}
	}
	return strings.Join(parts, ","), true, nil
}

// redirectFields is a comma-delimited mount with the source or src field redirected. Each field
// stays as it was written, quotes included, except the one that is changed: it is written with
// the approved place, in double quotes when the place holds a comma, a quote or a line break.
func redirectFields(text string, place func(string) string) (string, bool) {
	var out strings.Builder
	changed := false
	for start := 0; start <= len(text); {
		end, value := field(text, start)
		raw := text[start:end]
		if name, source, ok := strings.Cut(value, "="); ok && (name == "source" || name == "src") {
			if to := place(source); to != "" {
				raw, changed = quoted(name+"="+to), true
			}
		}
		out.WriteString(raw)
		if end < len(text) {
			out.WriteByte(',')
		}
		start = end + 1
	}
	return out.String(), changed
}

// field is the end of the field of text that starts at start, before its comma or at the end of
// the text, and its value: a field in double quotes holds its commas, and "" in it is one quote; a
// quote that is not doubled and does not end the field is itself.
func field(text string, start int) (end int, value string) {
	if start >= len(text) || text[start] != '"' {
		end = strings.IndexByte(text[start:], ',')
		if end < 0 {
			return len(text), text[start:]
		}
		return start + end, text[start : start+end]
	}
	var held strings.Builder
	for i := start + 1; i < len(text); i++ {
		switch {
		case text[i] != '"':
			held.WriteByte(text[i])
		case i+1 < len(text) && text[i+1] == '"':
			held.WriteByte('"')
			i++
		case i+1 == len(text) || text[i+1] == ',':
			return i + 1, held.String()
		default:
			held.WriteByte('"')
		}
	}
	return len(text), held.String()
}

// quoted is a field in double quotes when its text holds a comma, a quote or a line break.
func quoted(text string) string {
	if !strings.ContainsAny(text, ",\"\r\n") {
		return text
	}
	return `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
}

// cleanRelative is a path below the root with its empty and "." components dropped and each ".."
// taken against the one before it, as the inspection cleaned it. One that leaves the root keeps
// its leading "..", so it names no entry.
func cleanRelative(path string) string {
	var parts []string
	for _, part := range strings.Split(path, "/") {
		switch {
		case part == "" || part == ".":
		case part == ".." && len(parts) > 0 && parts[len(parts)-1] != "..":
			parts = parts[:len(parts)-1]
		default:
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "/")
}
