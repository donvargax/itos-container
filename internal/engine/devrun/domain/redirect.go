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
		// cleaned is a place as the docker client cleans it, with the variable written out to find it and
		// put back in what is kept, so a place in the container stays as written when it can
		cleaned := func(written string) (kept, full string) {
			full = written
			switch {
			case written == workspaceVariable:
				full = root
			case strings.HasPrefix(written, workspaceVariable+"/"):
				full = root + written[len(workspaceVariable):]
			}
			full = lexClean(full)
			kept = full
			if strings.HasPrefix(written, workspaceVariable) {
				if full == root {
					kept = workspaceVariable
				} else if rest, ok := strings.CutPrefix(full, root+"/"); ok {
					kept = workspaceVariable + "/" + rest
				}
			}
			return kept, full
		}
		args, err := redirectArgs(list, place, file, cleaned)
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

// redirectArgs is runArgs with the source of each --mount, --volume and -v redirected, and the place of
// each host place the docker client or the engine reads (the flags hostPlaceFlag names) given as the
// approval resolved it.
func redirectArgs(list []any, place, file func(string) string, cleaned func(string) (string, string)) ([]any, error) {
	args := append([]any{}, list...)
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		at := i
		if !joined && (name == "--mount" || name == "--volume" || name == "-v" || hostPlaceFlag(name)) && i+1 < len(args) {
			next, isText := args[i+1].(string)
			if !isText {
				continue
			}
			value, at = next, i+1
			i++
		}
		switch name {
		case "--mount":
			changed, ok := redirectFields(value, place)
			if device, found := redirectDevice(changed, file); found {
				changed, ok = device, true
			}
			if ok {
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
		default:
			if changed, ok := redirectPlace(name, value, file, cleaned); ok {
				args[at] = joinedName(name, changed, joined)
			}
		}
	}
	return args, nil
}

// hostPlaceFlag is whether the value of a run argument may name a place the docker client or the engine
// reads on the host, other than a mount's source.
func hostPlaceFlag(name string) bool {
	switch name {
	case "--env-file", "--label-file", "--security-opt", "--device", "--log-opt":
		return true
	}
	return deviceLimit(name)
}

// deviceLimit is whether a flag limits a device: its value is the device's place, a colon and the limit.
func deviceLimit(name string) bool {
	switch name {
	case "--blkio-weight-device", "--device-read-bps", "--device-read-iops", "--device-write-bps", "--device-write-iops":
		return true
	}
	return false
}

// redirectPlace is the value of a flag with the host place it names given as approved, and whether it
// was. What names no place, or a place the approval holds no entry for, stays as written.
func redirectPlace(name, value string, file func(string) string, cleaned func(string) (string, string)) (string, bool) {
	switch {
	case name == "--env-file", name == "--label-file":
		if to := file(value); to != "" {
			return to, true
		}
	case name == "--security-opt":
		if head, profile, ok := seccompProfile(value); ok {
			if to := file(profile); to != "" {
				if head == "seccomp:" && strings.Contains(to, "=") {
					head = "seccomp=" // the client splits at the first "=", so a place holding one needs it
				}
				return head + to, true
			}
		}
	case name == "--device":
		return redirectDeviceFlag(value, file, cleaned)
	case deviceLimit(name):
		host, rest, found := strings.Cut(value, ":")
		if to := file(host); to != "" && host != "" {
			if found {
				return to + ":" + rest, true
			}
			return to, true
		}
	case name == "--log-opt":
		key, option, found := strings.Cut(value, "=")
		switch {
		case found && logFileKeys[key]:
			if to := file(option); to != "" {
				return key + "=" + to, true
			}
		case found:
			head, raw, _, ok := socketAddress(key, option)
			if !ok {
				break
			}
			if decoded, ok := unescapePath(raw); ok {
				if to := file(decoded); to != "" {
					return key + "=" + head + escapePath(to), true
				}
			}
		}
	}
	return value, false
}

// redirectDeviceFlag is a --device value with its host place given as approved. The value is then
// written in full, host:place in the container:permissions, as the docker client would have read it
// from the value as written: a place in the container the value names none of is the place as the
// client cleans it, the permissions rwm where it names none. A place holding a colon thus makes a value
// the docker client refuses itself.
func redirectDeviceFlag(value string, file func(string) string, cleaned func(string) (string, string)) (string, bool) {
	if strings.Contains(value, "=") && !strings.HasPrefix(value, "/") || strings.Count(value, ":") > 2 {
		return value, false
	}
	split := strings.SplitN(value, ":", 3)
	if split[0] == "" {
		return value, false
	}
	var inside, permissions, lookup string
	switch {
	case len(split) == 1 || len(split) == 2 && deviceMode(split[1]):
		kept, full := cleaned(split[0])
		lookup, inside, permissions = full, kept, "rwm"
		if len(split) == 2 {
			permissions = split[1]
		}
	case len(split) == 2:
		inside, _ = cleaned(split[1])
		lookup, permissions = split[0], "rwm"
	default:
		lookup, inside, permissions = split[0], split[1], split[2]
	}
	to := file(lookup)
	if to == "" {
		return value, false
	}
	return to + ":" + inside + ":" + permissions, true
}

// deviceMode is whether text is a set of the permissions r, w and m, each at most once.
func deviceMode(text string) bool {
	if text == "" {
		return false
	}
	seen := map[rune]bool{}
	for _, c := range text {
		if c != 'r' && c != 'w' && c != 'm' || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}

// lexClean is a path as the docker client cleans it: repeated slashes and "." dropped, each ".." taken
// against the name before it, and a ".." above the top of an absolute path dropped.
func lexClean(text string) string {
	cleaned := cleanRelative(text)
	if strings.HasPrefix(text, "/") {
		for cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			cleaned = strings.TrimPrefix(strings.TrimPrefix(cleaned, ".."), "/")
		}
		return "/" + cleaned
	}
	if cleaned == "" {
		return "."
	}
	return cleaned
}

// seccompProfile is the head ("seccomp=" or "seccomp:") and the profile file of a --security-opt value
// that names one: the docker client splits at the first "=" and, with none, at the first ":", and
// reads a file for any seccomp value other than the built-in names.
func seccompProfile(option string) (head, profile string, ok bool) {
	key, value, found := strings.Cut(option, "=")
	head = key + "="
	if !found {
		key, value, found = strings.Cut(option, ":")
		head = key + ":"
	}
	if !found || key != "seccomp" || value == "" || value == "unconfined" || value == "builtin" {
		return "", "", false
	}
	return head, value, true
}

// logFileKeys are the log options whose value is a file the engine reads.
var logFileKeys = map[string]bool{"syslog-tls-ca-cert": true, "syslog-tls-cert": true, "syslog-tls-key": true, "splunk-capath": true}

// socketAddress splits the value of a log option that may name a Unix socket: its head (the scheme and
// the authority), the raw path as the URL holds it, and the rest from a "?" or "#", which the engine
// does not read. The options and schemes are those whose driver reads the path of the URL: syslog-address
// with unix or unixgram, fluentd-address with unix.
func socketAddress(key, value string) (head, raw, tail string, ok bool) {
	var schemes []string
	switch key {
	case "syslog-address":
		schemes = []string{"unix", "unixgram"}
	case "fluentd-address":
		schemes = []string{"unix"}
	}
	for _, scheme := range schemes {
		// the URL reader folds the case of the scheme, and takes a path after a colon alone as well,
		// which the syslog driver reads and the fluentd driver, which wants "://", does not
		if len(value) <= len(scheme) || !strings.EqualFold(value[:len(scheme)], scheme) || value[len(scheme)] != ':' {
			continue
		}
		rest := value[len(scheme)+1:]
		if cut := strings.IndexAny(rest, "?#"); cut >= 0 {
			rest, tail = rest[:cut], rest[cut:]
		}
		if after, found := strings.CutPrefix(rest, "//"); found {
			authority := strings.IndexByte(after, '/')
			if strings.HasPrefix(after, workspaceVariable) {
				authority = 0 // the variable stands for a path from "/", written out when the CLI reads it
			}
			if authority < 0 {
				return "", "", "", false
			}
			return value[:len(scheme)+3] + after[:authority], after[authority:], tail, true
		}
		if key == "syslog-address" && (strings.HasPrefix(rest, "/") || strings.HasPrefix(rest, workspaceVariable)) {
			return value[:len(scheme)+1], rest, tail, true
		}
		return "", "", "", false
	}
	return "", "", "", false
}

// unescapePath is a URL path with each "%XX" read as the byte it stands for, and false where one is
// not well formed.
func unescapePath(raw string) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '%' {
			out.WriteByte(raw[i])
			continue
		}
		if i+2 >= len(raw) {
			return "", false
		}
		high, okHigh := hexValue(raw[i+1])
		low, okLow := hexValue(raw[i+2])
		if !okHigh || !okLow {
			return "", false
		}
		out.WriteByte(high<<4 | low)
		i += 2
	}
	return out.String(), true
}

func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// escapePath is a place written into the path of a URL: every byte but a letter, a digit and "-._~/"
// in percent form, so a space, "?", "#" and "%" read back as themselves.
func escapePath(place string) string {
	const digits = "0123456789ABCDEF"
	var out strings.Builder
	for i := 0; i < len(place); i++ {
		c := place[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~/", c) >= 0 {
			out.WriteByte(c)
			continue
		}
		out.WriteByte('%')
		out.WriteByte(digits[c>>4])
		out.WriteByte(digits[c&15])
	}
	return out.String()
}

// redirectDevice is a --mount value of a volume of the local driver whose device option names a place on
// the host, "volume-opt=device=" and a path from "/" for a file system that is not a remote one (nfs,
// cifs), with that place given as approved, and whether it was changed.
func redirectDevice(text string, file func(string) string) (string, bool) {
	kind, driver, system := "volume", "", ""
	for start := 0; start <= len(text); {
		end, value := field(text, start)
		if name, option, ok := strings.Cut(value, "="); ok {
			switch strings.ToLower(name) { // the docker client folds the case of a mount's keys
			case "type":
				kind = strings.ToLower(option)
			case "volume-driver":
				driver = option
			case "volume-opt":
				if key, setting, _ := strings.Cut(option, "="); key == "type" {
					system = setting
				}
			}
		}
		start = end + 1
	}
	if kind != "volume" || driver != "" && driver != "local" || strings.HasPrefix(system, "nfs") || system == "cifs" {
		return text, false
	}
	var out strings.Builder
	changed := false
	for start := 0; start <= len(text); {
		end, value := field(text, start)
		raw := text[start:end]
		if name, option, ok := strings.Cut(value, "="); ok && strings.ToLower(name) == "volume-opt" {
			if device, ok := strings.CutPrefix(option, "device="); ok && (strings.HasPrefix(device, "/") || strings.HasPrefix(device, workspaceVariable+"/")) {
				if to := file(device); to != "" {
					raw, changed = quoted(name+"=device="+to), true
				}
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
