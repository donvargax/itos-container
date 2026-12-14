package domain

import (
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// workspaceVariable is how a configuration names the checkout in a bind source.
const workspaceVariable = "${localWorkspaceFolder}"

// Redirect is the project with the source of each bind mount the approval resolved through a link
// written as the place it approved. It reads the same shapes the inspection did: an entry of mounts
// (a string of comma-delimited fields, or an object), workspaceMount, and the --mount, --volume and
// -v flags of runArgs, joined by "=" or with the value as the next argument. Only a source that is
// the whole of a bind mount's source field and names an approved entry is changed, whether it
// starts with the variable ${localWorkspaceFolder} or with the root and however its "." and ".."
// components are spelled; every other field, argument and key stays as written. Sources the
// approval holds no entry for are left alone: the path itself is what was approved. A source that
// only a feature or the image holds is not in the project and so is not changed here.
func Redirect(project map[string]any, root string, sources []port.MountSource) map[string]any {
	if len(sources) == 0 {
		return project
	}
	places := make(map[string]string, len(sources))
	for _, source := range sources {
		place := source.Resolved
		if !strings.HasPrefix(place, "/") {
			place = root + "/" + place
		}
		places[source.Source] = place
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
	mount := func(value any) any {
		switch v := value.(type) {
		case string:
			return redirectFields(v, place)
		case map[string]any:
			out := make(map[string]any, len(v))
			for key, item := range v {
				out[key] = item
				if text, ok := item.(string); ok && (key == "source" || key == "src") && place(text) != "" {
					out[key] = place(text)
				}
			}
			return out
		}
		return value
	}
	out := make(map[string]any, len(project))
	for key, value := range project {
		out[key] = value
	}
	if list, ok := project["mounts"].([]any); ok {
		mounts := make([]any, len(list))
		for i, item := range list {
			mounts[i] = mount(item)
		}
		out["mounts"] = mounts
	}
	if text, ok := project["workspaceMount"].(string); ok {
		out["workspaceMount"] = redirectFields(text, place)
	}
	if list, ok := project["runArgs"].([]any); ok {
		args := append([]any{}, list...)
		for i := 0; i < len(args); i++ {
			text, _ := args[i].(string)
			name, value, joined := strings.Cut(text, "=")
			at := i
			if !joined && (name == "--mount" || name == "--volume" || name == "-v") && i+1 < len(args) {
				next, isText := args[i+1].(string)
				if !isText {
					continue
				}
				value, at = next, i+1
				i++
			}
			var changed string
			switch name {
			case "--mount":
				changed = redirectFields(value, place)
			case "--volume", "-v":
				changed = redirectVolume(value, place)
			default:
				continue
			}
			if joined {
				changed = name + "=" + changed
			}
			args[at] = changed
		}
		out["runArgs"] = args
	}
	return out
}

// redirectVolume is a --volume value with its source, the text before the first ":", redirected.
func redirectVolume(value string, place func(string) string) string {
	source, rest, found := strings.Cut(value, ":")
	if to := place(source); to != "" && !strings.Contains(to, ":") && found {
		return to + ":" + rest
	}
	return value
}

// redirectFields is a comma-delimited mount with the source or src field redirected. Each field
// stays as it was written, quotes included, except the one that is changed: it is written with
// the approved place, in double quotes when the place holds a comma, a quote or a line break.
func redirectFields(text string, place func(string) string) string {
	var out strings.Builder
	for start := 0; start <= len(text); {
		end, value := field(text, start)
		raw := text[start:end]
		if name, source, ok := strings.Cut(value, "="); ok && (name == "source" || name == "src") {
			if to := place(source); to != "" {
				raw = quoted(name + "=" + to)
			}
		}
		out.WriteString(raw)
		if end < len(text) {
			out.WriteByte(',')
		}
		start = end + 1
	}
	return out.String()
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
