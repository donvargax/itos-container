package features

// slice-102's fixture (continued from slice102_steps_test.go): what the fake CLI reports for each clone,
// and the oracle's location-free settings.

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// slice102Report is the merged configuration and the feature sets the fake answers a read of root with.
func (w *world) slice102Report(root string) (map[string]any, []devcontainerSet, error) {
	s, dc := w.slice102(), w.dc()
	merged := map[string]any{}
	base, err := slice102Decode(string(approvalJSON(dc.merged)))
	if err != nil {
		return nil, nil, err
	}
	for member, value := range base.(map[string]any) {
		merged[member] = value
	}
	for _, template := range s.templates {
		value, err := slice102Decode(w.slice102Expanded(template.value, root))
		if err != nil {
			return nil, nil, err
		}
		merged[template.member] = value
	}
	for member, value := range s.extra[root] {
		merged[member] = value
	}
	sets := slices.Clone(dc.sets)
	if rel := s.features[root]; rel != "" {
		folder, err := filepath.EvalSymlinks(filepath.Join(root, rel))
		if err != nil {
			return nil, nil, err
		}
		sets = append(sets, devcontainerSet{id: "./" + filepath.Base(rel), kind: "file-path", path: folder})
	}
	return merged, sets, nil
}

// slice102Swap makes root's report the fake's, until the returned function puts the shared one back.
func (w *world) slice102Swap(root string) func() {
	dc := w.dc()
	merged, sets := dc.merged, dc.sets
	if report, own, err := w.slice102Report(root); err == nil {
		dc.merged, dc.sets = report, own
	}
	return func() { dc.merged, dc.sets = merged, sets }
}

// slice102Stdouts is what the fake prints for a read of each clone.
func (w *world) slice102Stdouts() map[string]string {
	s := w.slice102World
	if s == nil {
		return nil
	}
	out := map[string]string{}
	for _, root := range s.roots() {
		restore := w.slice102Swap(root)
		out[root] = w.devcontainerStdout()
		restore()
	}
	return out
}

// slice102Delimiters end a path inside a longer text: they separate fields, options and quotes.
const slice102Delimiters = " \t\r\n,;:=\"'`|&()<>"

func slice102PathChar(c byte) bool { return !strings.ContainsRune(slice102Delimiters, rune(c)) }

// slice102Below is whether the remainder of a path after the root, written from its "/", stays inside
// the root once its dot segments are resolved. A path that leaves through a parent component does not
// count even where it comes back in: the clean path is taken relative to the root, so it cannot.
func slice102Below(rest string) bool {
	p := path.Clean("." + rest)
	return p != ".." && !strings.HasPrefix(p, "../")
}

// slice102Spans are the places in text where path stands as a whole path: not after a path
// character, and followed by the end, a delimiter, or a "/" whose remainder up to the next delimiter
// stays below it. They are read in the text as written.
func slice102Spans(text, path string) [][2]int {
	var spans [][2]int
	for from := 0; ; {
		at := strings.Index(text[from:], path)
		if at < 0 {
			return spans
		}
		at += from
		end := at + len(path)
		rest := text[end:]
		if cut := strings.IndexAny(rest, slice102Delimiters); cut >= 0 {
			rest = rest[:cut]
		}
		if (at == 0 || !slice102PathChar(text[at-1])) && (end == len(text) || !slice102PathChar(text[end]) || text[end] == '/' && slice102Below(rest)) {
			spans = append(spans, [2]int{at, end})
			from = end
			continue
		}
		from = at + 1
	}
}

// slice102Literal is a run of "<" before the name of a token.
var slice102Literal = regexp.MustCompile(`<+(checkout root>|workspace folder>)`)

// slice102Escape writes each literal "<" before a token's name twice, and so before a token that
// follows the text, so that the one "<" of a real token makes the run odd and no literal text, whose
// run is even, stands for a location.
func slice102Escape(text string, beforeToken bool) string {
	text = slice102Literal.ReplaceAllStringFunc(text, func(found string) string {
		run := len(found) - len(strings.TrimLeft(found, "<"))
		return strings.Repeat("<", run) + found
	})
	if beforeToken {
		trailing := len(text) - len(strings.TrimRight(text, "<"))
		text += strings.Repeat("<", trailing)
	}
	return text
}

// slice102Both puts each token where its path stands, the places found in the text as written, so a
// token already put never hides or makes a place; the root's place wins where two meet.
func slice102Both(text, root, workspace string) string {
	type place struct {
		span  [2]int
		token string
	}
	var places []place
	if root != "" {
		for _, span := range slice102Spans(text, root) {
			places = append(places, place{span, slice102RootToken})
		}
	}
	if workspace != "" {
		for _, span := range slice102Spans(text, workspace) {
			overlaps := false
			for _, other := range places {
				overlaps = overlaps || span[0] < other.span[1] && other.span[0] < span[1]
			}
			if !overlaps {
				places = append(places, place{span, slice102WorkspaceToken})
			}
		}
	}
	sort.Slice(places, func(i, j int) bool { return places[i].span[0] < places[j].span[0] })
	var out strings.Builder
	last := 0
	for _, p := range places {
		out.WriteString(slice102Escape(text[last:p.span[0]], true))
		out.WriteString(p.token)
		last = p.span[1]
	}
	out.WriteString(slice102Escape(text[last:], false))
	return out.String()
}

// slice102Source is a mount's source: one whole path to the end of its field, the root's token where
// it is the root or lies below it, and the text as written otherwise.
func slice102Source(value, root, workspace string) string {
	switch {
	case value == root:
		return slice102RootToken
	case strings.HasPrefix(value, root+"/") && slice102Below(value[len(root):]):
		return slice102RootToken + slice102Escape(value[len(root):], false)
	}
	return slice102Both(value, "", workspace) // a source outside the root keeps the root as written
}

// slice102MountFields splits a mount string at the commas outside double quotes, each field as
// written, and says whether the text is one line whose quotes all close.
func slice102MountFields(text string) ([]string, bool) {
	var fields []string
	quoted, start := false, 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '"':
			quoted = !quoted
		case ',':
			if !quoted {
				fields = append(fields, text[start:i])
				start = i + 1
			}
		case '\r', '\n':
			return nil, false
		}
	}
	return append(fields, text[start:]), !quoted && text != ""
}

// slice102MountText reads a mount string as the comma separated fields it is: the source or src
// field, quoted or not, is one whole path however many commas and spaces it holds, and every other
// field is replaced as a text. Each field keeps its own spelling, quotes included.
func slice102MountText(text, root, workspace string) string {
	plain := func(s string) string { return slice102Both(s, root, workspace) }
	fields, ok := slice102MountFields(text)
	if !ok {
		return plain(text)
	}
	for i, raw := range fields {
		inner, wrapped := raw, len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"'
		if wrapped {
			inner = strings.ReplaceAll(raw[1:len(raw)-1], `""`, `"`)
		}
		key, value, found := strings.Cut(inner, "=")
		if !found || key != "source" && key != "src" || strings.Contains(raw, `"`) && !wrapped {
			fields[i] = plain(raw)
			continue
		}
		replaced := key + "=" + slice102Source(value, root, workspace)
		switch {
		case replaced == inner:
		case wrapped:
			fields[i] = `"` + strings.ReplaceAll(replaced, `"`, `""`) + `"`
		default:
			fields[i] = replaced
		}
	}
	return strings.Join(fields, ",")
}

// slice102RunArgs are the run arguments with the source of each --mount, --volume and -v (joined by
// "=", or the next argument) read as a mount's is: the whole of its field.
func slice102RunArgs(arguments []any, root, workspace string) []any {
	out := make([]any, len(arguments))
	value := func(flag, text string) string {
		switch flag {
		case "--mount":
			return slice102MountText(text, root, workspace)
		case "--env-file", "--label-file":
			return slice102Source(text, root, workspace)
		case "--security-opt":
			for _, prefix := range []string{"seccomp=", "seccomp:"} {
				if profile, found := strings.CutPrefix(text, prefix); found && profile != "unconfined" && profile != "builtin" {
					return prefix + slice102Source(profile, root, workspace)
				}
			}
			return slice102Both(text, root, workspace)
		}
		source, rest, found := strings.Cut(text, ":")
		if !found {
			return slice102Both(text, root, workspace)
		}
		return slice102Source(source, root, workspace) + ":" + slice102Both(rest, root, workspace)
	}
	isFlag := func(name string) bool {
		return name == "--mount" || name == "--volume" || name == "-v" || name == "--env-file" || name == "--label-file" || name == "--security-opt"
	}
	flag := ""
	for i, argument := range arguments {
		text, ok := argument.(string)
		name, rest, joined := strings.Cut(text, "=")
		switch {
		case !ok:
			out[i] = slice102Normalize(argument, root, workspace)
		case flag != "":
			out[i], flag = value(flag, text), ""
		case joined && isFlag(name):
			out[i] = name + "=" + value(name, rest)
		case !joined && isFlag(text) && i+1 < len(arguments):
			out[i], flag = text, text
			if _, next := arguments[i+1].(string); !next {
				flag = ""
			}
		default:
			out[i] = slice102Both(text, root, workspace)
		}
	}
	return out
}

func slice102MountValue(value any, root, workspace string) any {
	switch v := value.(type) {
	case string:
		return slice102MountText(v, root, workspace)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = slice102MountValue(item, root, workspace)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, item := range v {
			if source, ok := item.(string); ok && (key == "source" || key == "src") {
				out[key] = slice102Source(source, root, workspace)
				continue
			}
			out[key] = slice102Normalize(item, root, workspace)
		}
		return out
	}
	return slice102Normalize(value, root, workspace)
}

func slice102Normalize(value any, root, workspace string) any {
	switch v := value.(type) {
	case string:
		return slice102Both(v, root, workspace)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = slice102Normalize(item, root, workspace)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for key, item := range v {
			if key == "mounts" || key == "workspaceMount" {
				out[key] = slice102MountValue(item, root, workspace)
				continue
			}
			if arguments, ok := item.([]any); ok && key == "runArgs" {
				out[key] = slice102RunArgs(arguments, root, workspace)
				continue
			}
			out[key] = slice102Normalize(item, root, workspace)
		}
		return out
	}
	return value
}

// slice102Settings turns the oracle's schema 1 candidate for the checkout that is run into the
// location-free schema 2: no checkout member, no configFilePath, the checkout root and the container
// workspace folder as tokens, and a local feature by its path relative to the checkout root.
func (w *world) slice102Settings() error {
	a, d := w.approval, w.doctor
	root, err := filepath.EvalSymlinks(d.checkout)
	if err != nil {
		return err
	}
	a.settings["schema"] = 2
	delete(a.settings, "checkout")
	workspace, _ := a.settings["manifest"].(map[string]any)["workspaceFolder"].(string)
	member := a.settings["devcontainer"].(map[string]any)
	configuration := slice102Normalize(member["configuration"], root, workspace)
	if object, ok := configuration.(map[string]any); ok {
		delete(object, "configFilePath")
	}
	sources, err := slice102MountSources(root, member["configuration"])
	if err != nil {
		return err
	}
	if len(sources) > 0 {
		member["mountSources"] = sources
	}
	member["configuration"] = configuration
	for _, entry := range member["features"].([]map[string]any) {
		if entry["type"] != "file-path" {
			continue
		}
		// the feature is bound by where the configuration names it and by where its links lead: each
		// below the checkout by its path relative to it, a folder outside it by its own path
		for _, key := range []string{"path", "resolved"} {
			located, _ := entry[key].(string)
			rel, err := filepath.Rel(root, located)
			if err == nil && (rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
				rel, err = filepath.Rel(d.checkout, located)
			}
			if err != nil {
				return err
			}
			if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				rel = located
			}
			entry[key] = filepath.ToSlash(rel)
		}
	}
	return nil
}

// slice102Edit is one edit to the clone alone. A local feature is made in both clones first, and the
// main clone's approval is seeded again with it.
func (w *world) slice102Edit(edit string) error {
	s, d := w.slice102(), w.doctor
	set := func(member string, value any) error {
		if s.extra[s.clone] == nil {
			s.extra[s.clone] = map[string]any{}
		}
		s.extra[s.clone][member] = value
		return w.slice102Publish()
	}
	mount := func(text string) error { return set("mounts", []any{w.slice102Expanded(text, s.clone)}) }
	switch {
	case edit == `add "--cap-add=SYS_PTRACE" to runArgs`:
		return set("runArgs", []any{"--cap-add=SYS_PTRACE"})
	case edit == "set privileged to true":
		return set("privileged", true)
	case edit == `change the mount's target to "/opt/other"`:
		return mount(`type=bind,source={root}/src/lib,target=/opt/other`)
	case edit == `add ",readonly" after the mount's target`:
		return mount(slice102Mount + ",readonly")
	case edit == "write the main clone's root as the mount's source":
		return set("mounts", []any{"type=bind,source=" + s.main + "/src/lib,target=/opt/lib"})
	case strings.HasPrefix(edit, "set containerEnv "):
		// set containerEnv <member> to "<text>": the clone's own values, one of them the text as written
		member, text, _ := strings.Cut(strings.TrimPrefix(edit, "set containerEnv "), " to ")
		var env map[string]any
		for _, template := range s.templates {
			if template.member == "containerEnv" {
				value, err := slice102Decode(w.slice102Expanded(template.value, s.clone))
				if err != nil {
					return err
				}
				env = value.(map[string]any)
			}
		}
		env[member] = strings.Trim(text, `"`)
		return set("containerEnv", env)
	case strings.HasPrefix(edit, "write the runArgs ") && strings.HasSuffix(edit, " in both clones"):
		// the same arguments in each clone, {root} being that clone's own root
		text := strings.TrimSuffix(strings.TrimPrefix(edit, "write the runArgs "), " in both clones")
		for _, root := range []string{s.main, s.clone} {
			value, err := slice102Decode(w.slice102Expanded(text, root))
			if err != nil {
				return err
			}
			if s.extra[root] == nil {
				s.extra[root] = map[string]any{}
			}
			s.extra[root]["runArgs"] = value
		}
		if err := w.slice102Publish(); err != nil {
			return err
		}
		return w.slice102SeedMain()
	case strings.HasPrefix(edit, `write "`) && strings.HasSuffix(edit, `" in both clones`):
		// the same spelling in each clone, so only where it lies decides whether the clones still agree
		text := strings.TrimSuffix(strings.TrimPrefix(edit, `write "`), `" in both clones`)
		for _, root := range []string{s.main, s.clone} {
			var value any = w.slice102Expanded(text, root)
			if strings.HasPrefix(text, "{") {
				var object map[string]any
				if err := json.Unmarshal([]byte(value.(string)), &object); err != nil {
					return err
				}
				value = object
			}
			if s.extra[root] == nil {
				s.extra[root] = map[string]any{}
			}
			s.extra[root]["mounts"] = []any{value}
		}
		if err := w.slice102Publish(); err != nil {
			return err
		}
		return w.slice102SeedMain()
	case strings.HasPrefix(edit, `write "`) && strings.HasSuffix(edit, `"`):
		return mount(strings.TrimSuffix(strings.TrimPrefix(edit, `write "`), `"`))
	case edit == "change a byte of a file in shared":
		file, err := os.OpenFile(filepath.Join(s.clone, "shared", "a.txt"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		_, werr := file.WriteString("edit\n")
		if cerr := file.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return werr
		}
		return w.slice102Publish()
	case strings.HasPrefix(edit, "write other content to the host file "):
		name := strings.Trim(strings.TrimPrefix(edit, "write other content to the host file "), `"`)
		return os.WriteFile(filepath.Join(w.slice102Host(), name), []byte("other content\n"), 0o600)
	case strings.HasPrefix(edit, "make the host file ") && strings.Contains(edit, " a link to "):
		name, target, _ := strings.Cut(strings.TrimPrefix(edit, "make the host file "), " a link to ")
		return w.slice102HostLink(strings.Trim(name, `"`), strings.Trim(target, `"`))
	case strings.HasPrefix(edit, "make shared a link to "):
		return w.slice102Redirect(strings.Trim(strings.TrimPrefix(edit, "make shared a link to "), `"`))
	case edit == "change a byte of the local feature's install.sh", edit == "move the local feature to another folder in the checkout":
		const rel = ".devcontainer/itos-feature"
		d.manifest["features"] = map[string]any{"./itos-feature": map[string]any{}}
		for _, root := range []string{s.main, s.clone} {
			folder := filepath.Join(root, rel)
			if err := writeManifestFixture(filepath.Join(folder, "devcontainer-feature.json"), []byte(`{"id":"itos-feature","version":"1.0.0"}`), 0o600); err != nil {
				return err
			}
			if err := writeManifestFixture(filepath.Join(folder, "install.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
				return err
			}
			if err := writeManifestFixture(filepath.Join(root, ".devcontainer/devcontainer.json"), approvalJSON(d.manifest), 0o600); err != nil {
				return err
			}
			s.features[root] = rel
		}
		if err := w.slice102Publish(); err != nil {
			return err
		}
		if err := w.slice102SeedMain(); err != nil {
			return err
		}
		folder := filepath.Join(s.clone, rel)
		if edit == "move the local feature to another folder in the checkout" {
			// The manifest keeps its name for the feature; the folder it names is a link to the new one.
			moved := filepath.Join(s.clone, ".devcontainer/moved-feature")
			if err := os.Rename(folder, moved); err != nil {
				return err
			}
			if err := os.Symlink("moved-feature", folder); err != nil {
				return err
			}
		} else {
			file, err := os.OpenFile(filepath.Join(folder, "install.sh"), os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, werr := file.WriteString("# edit\n")
			if cerr := file.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				return werr
			}
		}
		return w.slice102Publish()
	}
	return fmt.Errorf("unknown edit %q", edit)
}
