package canonical

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"

	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// feature is one feature set the CLI resolved. digest is the content the entry
// binds and is null where the CLI reports none; path and resolved are a local
// feature folder as the CLI named it and with its links resolved.
type feature struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	Digest   *string `json:"digest"`
	Path     *string `json:"path"`
	Resolved *string `json:"resolved"`
}

// devcontainer is the member slice-97 adds: the merged configuration with every
// number as its literal text, one entry per feature set, and the lock file's digest.
type devcontainer struct {
	Configuration json.RawMessage `json:"configuration"`
	Features      []feature       `json:"features"`
	Lock          *string         `json:"lock"`
	// MountSources are the bind sources below the root whose links lead elsewhere than where they
	// are written (slice-102, #181): the source below the root, and where it resolves, below the
	// root or as a whole path. A source that resolves to where it is written has no entry, since
	// the configuration's own "<checkout root>/<source>" already binds it.
	MountSources []mountSource `json:"mountSources,omitempty"`
	// EnvFiles are the host files that an --env-file names whose real place is not the one the spelling
	// names (#181): each as the configuration spells it, below the root or as a whole path, and where
	// the engine reads it. The spelling is kept as written, ".." included, for it may lead elsewhere
	// than its cleaned form does.
	EnvFiles []mountSource `json:"envFiles,omitempty"`
}

type mountSource struct {
	Source   string `json:"source"`
	Resolved string `json:"resolved"`
}

// The tokens the bound configuration holds where the checkout's root and the container's workspace
// folder stood, so that two clones of one project report the same configuration (slice-102).
const (
	rootToken      = "<checkout root>"
	workspaceToken = "<workspace folder>"
)

// member is the candidate's devcontainer member, or none when no CLI was read. Nothing in it is
// the location of the checkout: the root and the workspace folder inside the configuration's
// strings are tokens, its configFilePath is left out, and a local feature is its folder's path
// below the root and where its links lead, with the digest of what the folder holds.
func member(read *readiness.Devcontainer, root, workspace string) *devcontainer {
	if read == nil {
		return nil
	}
	features := make([]feature, 0, len(read.Features))
	for _, f := range read.Features {
		entry := feature{ID: f.ID, Type: f.Type, Digest: f.Digest}
		// The path is where the configuration says the folder lies, which is where the run copies it;
		// the resolved folder is where its links lead, whose content the digest binds.
		if f.Path != nil {
			below := belowRoot(root, *f.Path)
			entry.Path = &below
		}
		if f.Resolved != nil {
			below := belowRoot(root, *f.Resolved)
			entry.Resolved = &below
		}
		features = append(features, entry)
	}
	slices.SortFunc(features, compareFeatures)
	var mounts []mountSource
	for _, m := range read.MountSources {
		mounts = append(mounts, mountSource{m.Source, m.Resolved})
	}
	slices.SortFunc(mounts, func(a, b mountSource) int { return strings.Compare(a.Source, b.Source) })
	var files []mountSource
	for _, m := range read.EnvFiles {
		files = append(files, mountSource{m.Source, m.Resolved})
	}
	slices.SortFunc(files, func(a, b mountSource) int { return strings.Compare(a.Source, b.Source) })
	return &devcontainer{Configuration: location(read.Configuration, root, workspace), Features: features, Lock: read.Lock, MountSources: mounts, EnvFiles: files}
}

// belowRoot is a folder's path relative to the root, or the path itself where it lies outside it.
func belowRoot(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}
	return filepath.ToSlash(rel)
}

// location takes the location of the checkout out of a configuration's text, numbers kept as written.
func location(text, root, workspace string) json.RawMessage {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return json.RawMessage(text)
	}
	if object, ok := value.(map[string]any); ok {
		delete(object, "configFilePath")
	}
	out, _ := json.Marshal(tokens(value, root, workspace)) // decoded from JSON, so it encodes
	return out
}

func tokens(value any, root, workspace string) any {
	switch v := value.(type) {
	case string:
		return replacePaths(v, root, workspace)
	case []any:
		for i, item := range v {
			v[i] = tokens(item, root, workspace)
		}
	case map[string]any:
		for key, item := range v {
			if key == "mounts" || key == "workspaceMount" {
				v[key] = mountTokens(item, root, workspace)
				continue
			}
			if list, ok := item.([]any); ok && key == "runArgs" {
				v[key] = runArgsTokens(list, root, workspace)
				continue
			}
			v[key] = tokens(item, root, workspace)
		}
	}
	return value
}

// mountTokens is a mount, or the list of them, with the source of each held as one whole path to the
// end of its field: a string mount's source or src field, read as the CSV it is, or an object mount's
// source or src. Every other field is replaced as any text is.
func mountTokens(value any, root, workspace string) any {
	switch v := value.(type) {
	case string:
		return mountText(v, root, workspace)
	case []any:
		for i, item := range v {
			v[i] = mountTokens(item, root, workspace)
		}
	case map[string]any:
		for key, item := range v {
			if source, ok := item.(string); ok && (key == "source" || key == "src") {
				v[key] = sourceToken(source, root, workspace)
				continue
			}
			v[key] = tokens(item, root, workspace)
		}
	default:
		return tokens(value, root, workspace)
	}
	return value
}

// runArgsTokens is the run arguments with the source of each --mount, --volume and -v, joined by "="
// or as the next argument, read as a mount's is: one whole path to the end of its field. A volume's
// source is the text before its first colon. A host place that the docker client or the engine reads
// is one whole path as well: the value of --env-file, --label-file, the profile file of --security-opt
// seccomp, the part of a --device or of a device limit before its first colon, the files and socket
// addresses of the log options that name one, and the device of a local volume's --mount. A socket
// address holds its path as a URL does, up to a "?" or "#".
func runArgsTokens(list []any, root, workspace string) []any {
	flagged := func(name string) bool {
		switch name {
		case "--mount", "--volume", "-v", "--env-file", "--label-file", "--security-opt", "--device", "--log-opt":
			return true
		}
		return deviceLimit(name)
	}
	value := func(flag, text string) string {
		switch flag {
		case "--mount":
			return mountText(text, root, workspace)
		case "--env-file", "--label-file":
			return sourceToken(text, root, workspace)
		case "--security-opt":
			if head, profile, ok := seccompProfile(text); ok {
				return head + sourceToken(profile, root, workspace)
			}
			return replacePaths(text, root, workspace)
		case "--device":
			if isCDIDevice(text) {
				return replacePaths(text, root, workspace)
			}
			return devicePlaceToken(text, root, workspace)
		case "--log-opt":
			key, option, found := strings.Cut(text, "=")
			switch {
			case found && logFileKeys[key]:
				return key + "=" + sourceToken(option, root, workspace)
			case found:
				if head, path, tail, ok := socketAddress(key, option); ok {
					return key + "=" + head + sourceToken(path, root, workspace) + replacePaths(tail, root, workspace)
				}
			}
			return replacePaths(text, root, workspace)
		case "--volume", "-v":
		default:
			if deviceLimit(flag) {
				return devicePlaceToken(text, root, workspace)
			}
		}
		source, rest, found := strings.Cut(text, ":")
		if !found {
			return replacePaths(text, root, workspace)
		}
		return sourceToken(source, root, workspace) + ":" + replacePaths(rest, root, workspace)
	}
	flag := ""
	for i, item := range list {
		text, isText := item.(string)
		name, rest, joined := strings.Cut(text, "=")
		switch {
		case !isText:
			list[i], flag = tokens(item, root, workspace), ""
		case flag != "":
			list[i], flag = value(flag, text), ""
		case joined && flagged(name):
			list[i] = name + "=" + value(name, rest)
		case !joined && flagged(text):
			flag = text
		default:
			list[i] = replacePaths(text, root, workspace)
		}
	}
	return list
}

// devicePlaceToken is a device value, the host place before its first colon held as one whole path.
func devicePlaceToken(text, root, workspace string) string {
	host, rest, found := strings.Cut(text, ":")
	if !found {
		return sourceToken(host, root, workspace)
	}
	return sourceToken(host, root, workspace) + ":" + replacePaths(rest, root, workspace)
}

// deviceLimit is whether a flag limits a device: its value is the device's place, a colon and the limit.
func deviceLimit(name string) bool {
	switch name {
	case "--blkio-weight-device", "--device-read-bps", "--device-read-iops", "--device-write-bps", "--device-write-iops":
		return true
	}
	return false
}

// isCDIDevice is whether a --device value names a device by a vendor and a class ("vendor/class=name")
// rather than by a place on the host.
func isCDIDevice(text string) bool {
	return strings.Contains(text, "=") && !strings.HasPrefix(text, "/")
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
// the authority, "unix://" in the usual form), the raw path as the URL holds it, and the rest from a
// "?" or "#", which the engine does not read. The engine reads the path of the URL, so the options
// and schemes are those whose driver does: syslog-address with unix or unixgram, fluentd-address with unix.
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
			if authority < 0 {
				return "", "", "", false
			}
			return value[:len(scheme)+3] + after[:authority], after[authority:], tail, true
		}
		if key == "syslog-address" && (strings.HasPrefix(rest, "/")) {
			return value[:len(scheme)+1], rest, tail, true
		}
		return "", "", "", false
	}
	return "", "", "", false
}

// mountText replaces within a mount string field by field, keeping every field's spelling, quotes
// included. A text the CSV reader refuses, or that spans lines, is replaced as plain text.
func mountText(text, root, workspace string) string {
	plain := func(s string) string { return replacePaths(s, root, workspace) }
	reader := csv.NewReader(strings.NewReader(text))
	reader.LazyQuotes, reader.FieldsPerRecord = true, -1
	fields, err := reader.Read()
	if err != nil || strings.ContainsAny(text, "\r\n") {
		return plain(text)
	}
	var out strings.Builder
	for i, field := range fields {
		_, column := reader.FieldPos(i)
		start, end := column-1, len(text)
		if i+1 < len(fields) {
			_, next := reader.FieldPos(i + 1)
			end = next - 2 // the comma before the next field
		}
		raw := text[start:end]
		if i > 0 {
			out.WriteByte(',')
		}
		key, value, ok := strings.Cut(field, "=")
		if device, found := strings.CutPrefix(value, "device="); ok && strings.ToLower(key) == "volume-opt" && found && strings.HasPrefix(device, "/") {
			// the device of a local volume's option is a place on the host, held whole as a source is
			replaced := key + "=device=" + sourceToken(device, root, workspace)
			switch {
			case replaced == field:
				out.WriteString(raw)
			case raw == field:
				out.WriteString(replaced)
			case len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"':
				out.WriteString(`"` + strings.ReplaceAll(replaced, `"`, `""`) + `"`)
			default:
				out.WriteString(plain(raw))
			}
			continue
		}
		if !ok || key != "source" && key != "src" {
			out.WriteString(plain(raw))
			continue
		}
		replaced := key + "=" + sourceToken(value, root, workspace)
		switch {
		case replaced == field:
			out.WriteString(raw)
		case raw == field:
			out.WriteString(replaced)
		case len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"':
			out.WriteString(`"` + strings.ReplaceAll(replaced, `"`, `""`) + `"`)
		default:
			out.WriteString(plain(raw))
		}
	}
	return out.String()
}

// sourceToken is a source taken as one whole path: the root's token where it is the root or lies below
// it, the text as written where it is anything else, the way out through a parent component included.
func sourceToken(source, root, workspace string) string {
	switch {
	case source == root:
		return rootToken
	case root != "" && strings.HasPrefix(source, root+"/") && staysBelowWhole(source[len(root):]):
		return rootToken + replacePaths(source[len(root):], "", "")
	}
	return replacePaths(source, "", workspace) // a source outside the root keeps the root as written
}

// replacePaths puts the root's token and the workspace folder's token where each stands as a whole
// path in the text as written: a token already put never hides a place or makes one, so with the
// workspace folder /app the path <root>/app keeps its subpath. The root's place wins where two meet.
func replacePaths(text, root, workspace string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		switch {
		case wholePathAt(text, i, root):
			out.WriteString(rootToken)
			i += len(root)
		case wholePathAt(text, i, workspace):
			out.WriteString(workspaceToken)
			i += len(workspace)
		case text[i] == '<':
			// A run of literal "<" before a token's name, the name of a text that only looks like a
			// token or a token put here, is written with each "<" twice, so that the run of a real
			// token, which has one more, is odd and a run before a literal name is even.
			end := i
			for end < len(text) && text[end] == '<' {
				end++
			}
			out.WriteString(strings.Repeat("<", end-i))
			if namesAToken(text, end, root, workspace) {
				out.WriteString(strings.Repeat("<", end-i))
			}
			i = end
		default:
			out.WriteByte(text[i])
			i++
		}
	}
	return out.String()
}

// namesAToken is whether a name of a token, or a place that becomes a token, stands in text at i.
func namesAToken(text string, i int, root, workspace string) bool {
	return strings.HasPrefix(text[i:], rootToken[1:]) || strings.HasPrefix(text[i:], workspaceToken[1:]) ||
		wholePathAt(text, i, root) || wholePathAt(text, i, workspace)
}

// wholePathAt is whether path stands in text at i as a whole path: not after a path character, and
// followed by the end, a delimiter, or "/" with a remainder that stays below it. So "<root>-other", a
// name the root only starts and a remainder that leaves through a parent component keep their text:
// they denote other host paths, and a real change beside the path stays.
func wholePathAt(text string, i int, path string) bool {
	if path == "" || !strings.HasPrefix(text[i:], path) || i > 0 && pathCharacter(rune(text[i-1])) {
		return false
	}
	end := i + len(path)
	return end == len(text) || !pathCharacter(rune(text[end])) || text[end] == '/' && staysBelow(text[end:])
}

// staysBelow is whether the path remainder, up to the next delimiter, never leaves the folder it
// starts in through a parent component.
func staysBelow(rest string) bool {
	if end := strings.IndexFunc(rest, func(r rune) bool { return !pathCharacter(r) }); end >= 0 {
		rest = rest[:end]
	}
	return staysBelowWhole(rest)
}

// staysBelowWhole is the same for a remainder that is taken whole: a path that leaves and comes back
// in still leaves.
func staysBelowWhole(rest string) bool {
	depth := 0
	for _, part := range strings.Split(rest, "/") {
		switch part {
		case "", ".":
		case "..":
			if depth--; depth < 0 {
				return false
			}
		default:
			depth++
		}
	}
	return true
}

// pathCharacter is any character that continues a path: all but the ones that separate fields,
// options and quoting in a mount or a command.
func pathCharacter(c rune) bool {
	return !strings.ContainsRune(" \t\r\n,;:=\"'`|&()<>", c)
}

// validDevcontainer accepts a record's member only in the shape the product writes.
func validDevcontainer(d *devcontainer, schema int) bool {
	if d == nil {
		return true
	}
	if !object(d.Configuration) || d.Features == nil || (d.Lock != nil && !sha(*d.Lock)) {
		return false
	}
	if schema == 1 && len(d.MountSources)+len(d.EnvFiles) > 0 {
		return false
	}
	for i, f := range d.EnvFiles {
		// the spelling is kept as written, ".." included, so only where it starts is held to the root
		cleaned := filepath.Clean(f.Source)
		if f.Source == "" || (!filepath.IsAbs(f.Source) && !cleanBelow(&cleaned)) || !cleanBelow(&f.Resolved) || f.Source == f.Resolved || (i > 0 && d.EnvFiles[i-1].Source >= f.Source) {
			return false
		}
	}
	for i, m := range d.MountSources {
		if !cleanBelow(&m.Source) || filepath.IsAbs(m.Source) || !cleanBelow(&m.Resolved) || m.Source == m.Resolved || (i > 0 && d.MountSources[i-1].Source >= m.Source) {
			return false
		}
	}
	for i, f := range d.Features {
		if i > 0 && compareFeatures(d.Features[i-1], f) > 0 {
			return false
		}
		switch f.Type {
		case "oci":
			if f.Digest == nil || !sha(*f.Digest) || f.Path != nil || f.Resolved != nil {
				return false
			}
		case "file-path":
			if f.Digest == nil || !sha(*f.Digest) {
				return false
			}
			if schema == 1 && (!cleanAbsolute(f.Path) || !cleanAbsolute(f.Resolved)) {
				return false
			}
			if schema == 2 && (!cleanBelow(f.Path) || !cleanBelow(f.Resolved)) {
				return false
			}
		case "direct-tarball", "github-repo", "local-cache":
			if f.Digest != nil || f.Path != nil || f.Resolved != nil {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// object is whether the text is a JSON object.
func object(raw json.RawMessage) bool {
	text := bytes.TrimSpace(raw)
	return len(text) > 1 && text[0] == '{' && json.Valid(text)
}

// cleanBelow is a clean path below the root, or the clean absolute path of a folder outside it.
func cleanBelow(path *string) bool {
	if path == nil || *path == "" || filepath.Clean(*path) != *path {
		return false
	}
	return filepath.IsAbs(*path) || (*path != ".." && !strings.HasPrefix(*path, ".."+string(filepath.Separator)))
}

func cleanAbsolute(path *string) bool {
	return path != nil && filepath.IsAbs(*path) && filepath.Clean(*path) == *path
}

// compareFeatures is the canonical order: id, then type, then digest (null
// first), then path, all by bytes.
func compareFeatures(a, b feature) int {
	if c := strings.Compare(a.ID, b.ID); c != 0 {
		return c
	}
	if c := strings.Compare(a.Type, b.Type); c != 0 {
		return c
	}
	if c := compareOptional(a.Digest, b.Digest); c != 0 {
		return c
	}
	if c := compareOptional(a.Path, b.Path); c != 0 {
		return c
	}
	return compareOptional(a.Resolved, b.Resolved)
}

// compareOptional puts none before every text.
func compareOptional(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return strings.Compare(*a, *b)
}
