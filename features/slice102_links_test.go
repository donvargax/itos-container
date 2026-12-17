package features

// slice-102's link steps (approval.feature, ID-APPROVAL-123 and -124): a bind source below the
// checkout that is, or lies below, a link resolves elsewhere. The oracle here finds each such source
// in the configuration the fake CLI reports and resolves it with the operating system's own link
// resolution, never with the product's code. A source that resolves to the place it is written at is
// represented by no entry: the bound path itself, "<checkout root>/<source>" in the configuration,
// already names it.

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cucumber/godog"
)

// slice102Bind is one member of the configuration the clones bind, as written in a step.
type slice102Bind struct{ member, value string }

func (w *world) slice102LinkSteps(sc *godog.ScenarioContext) {
	sc.Step(`^each clone's devcontainer\.json and merged configuration bind "(.*)", where \{root\} is that clone's own checkout root$`, func(text string) error {
		member, value, ok := strings.Cut(text, ": ")
		if !ok {
			return fmt.Errorf("want <member>: <value>, got %q", text)
		}
		return w.slice102Bind([]slice102Bind{{member, value}})
	})
	sc.Step(`^each clone's devcontainer\.json and merged configuration bind the runArgs "([^"]*)" and "([^"]*)", where \{root\} is that clone's own checkout root$`, func(first, second string) error {
		return w.slice102Bind([]slice102Bind{{"runArgs", first}, {"runArgs", second}})
	})
	sc.Step(`^each clone's devcontainer\.json binds "([^"]*)" and "([^"]*)", where \{host\} is a folder outside both clones$`, func(first, second string) error {
		return w.slice102Bind([]slice102Bind{{"mounts", first}, {"mounts", second}})
	})
	sc.Step(`^the person approves the main clone at a terminal$`, func() error {
		s := w.slice102()
		if err := w.slice102Use(s.main); err != nil {
			return err
		}
		w.approval.extra = nil
		if err := w.approvalTerminal("plain", "y", "", ""); err != nil {
			return err
		}
		if w.exit != 0 {
			return fmt.Errorf("the person's approval of the main clone ended with %d\n%s", w.exit, w.report())
		}
		return nil
	})
	sc.Step(`^each clone's devcontainer\.json holds the runArg "(.*)"$`, func(arg string) error {
		return w.slice102Bind([]slice102Bind{{"runArgs", arg}})
	})
	sc.Step(`^each clone's merged configuration also holds the bind mount "(.*)" that devcontainer\.json does not$`, func(mount string) error {
		s := w.slice102()
		text := strings.ReplaceAll(mount, "{host}", w.slice102Host())
		for i, template := range s.templates {
			if template.member != "mounts" {
				continue
			}
			var held []any
			if err := json.Unmarshal([]byte(template.value), &held); err != nil {
				return err
			}
			encoded, err := json.Marshal(append(held, text))
			if err != nil {
				return err
			}
			s.templates[i].value = string(encoded)
			return w.slice102Publish()
		}
		return fmt.Errorf("no mounts are bound yet")
	})
	sc.Step(`^in the clone shared is made a link to a host folder whose name holds a colon$`, func() error {
		s := w.slice102()
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		s.mark = len(calls)
		folder := filepath.Join(w.dir, "slice-102-host:one")
		if err := writeManifestFixture(filepath.Join(folder, "a.txt"), []byte("host\n"), 0o600); err != nil {
			return err
		}
		if err := slice102Link(s.clone, folder); err != nil {
			return err
		}
		return w.slice102Publish()
	})
	sc.Step(`^the generated runArgs hold no volume of shared$`, func() error {
		held, err := w.slice102Generated("runArgs")
		if err != nil {
			return err
		}
		for _, arg := range held {
			if strings.HasPrefix(arg, "--volume") || arg == "-v" || strings.HasPrefix(arg, "-v=") {
				return fmt.Errorf("the generated runArgs hold the volume %q: %q", arg, held)
			}
		}
		return nil
	})
	sc.Step(`^the generated (mounts|runArgs|workspaceMount) holds? "(.*)"$`, func(member, text string) error {
		held, err := w.slice102Generated(member)
		if err != nil {
			return err
		}
		// "a" then "b" then "c": the items one after another
		var want []string
		for _, item := range strings.Split(text, `" then "`) {
			if item != "" { // an empty item, as an example may leave one, names nothing to follow
				want = append(want, w.slice102Place(item))
			}
		}
	next:
		for i := range held {
			for k, item := range want {
				if i+k >= len(held) || !slice102Same(held[i+k], item) {
					continue next
				}
			}
			return nil
		}
		return fmt.Errorf("the generated %s %q do not hold %q one after another", member, held, want)
	})
	sc.Step(`^each clone's devcontainer\.json and merged configuration hold "([^"]*)" as (.*), where \$\{localWorkspaceFolder\} is that clone's own checkout root$`, func(member, text string) error {
		return w.slice102BindValue(member, text)
	})
	sc.Step(`^in each clone shared is a link to a host folder named "([^"]*)"$`, func(name string) error {
		s := w.slice102()
		folder := filepath.Join(w.dir, name)
		if err := writeManifestFixture(filepath.Join(folder, "a.txt"), []byte("host\n"), 0o600); err != nil {
			return err
		}
		for _, root := range []string{s.main, s.clone} {
			if err := slice102Link(root, folder); err != nil {
				return err
			}
		}
		return w.slice102Publish()
	})
	sc.Step(`^the generated mounts hold no mount at "([^"]*)"$`, func(target string) error {
		held, err := w.slice102Generated("mounts")
		if err != nil {
			return err
		}
		for _, mount := range held {
			if fields, err := slice102Fields(mount); err == nil && fields["target"] == target {
				return fmt.Errorf("the generated mounts hold %q at %s", mount, target)
			}
		}
		return nil
	})
	sc.Step(`^in each clone shared is a link to "([^"]*)"$`, func(target string) error {
		s := w.slice102()
		target = strings.ReplaceAll(target, "{host}", w.slice102Host())
		for _, root := range []string{s.main, s.clone} {
			if err := slice102Link(root, target); err != nil {
				return err
			}
		}
		return w.slice102Publish()
	})
	sc.Step(`^the host file "([^"]*)" is a link to "([^"]*)"$`, func(name, target string) error {
		return w.slice102HostLink(name, target)
	})
	sc.Step(`^in the clone shared is made a link to a host folder outside the checkout$`, func() error {
		s := w.slice102()
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		s.mark = len(calls)
		return w.slice102Redirect("a host folder outside the checkout")
	})
	sc.Step(`^the devcontainer CLI was called as "up" with the mount sources "([^"]*)" at "([^"]*)" and "([^"]*)" at "([^"]*)"$`, func(first, firstTarget, second, secondTarget string) error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		var up *slice98Call
		for i := range calls {
			if calls[i].Verb == "up" {
				up = &calls[i]
			}
		}
		if up == nil {
			return fmt.Errorf("the devcontainer CLI was never called as up")
		}
		var generated struct{ Mounts []string }
		if err := json.Unmarshal([]byte(up.Override), &generated); err != nil {
			return fmt.Errorf("the generated configuration %q: %w", up.Override, err)
		}
		held := map[string]string{}
		for _, mount := range generated.Mounts {
			fields, err := slice102Fields(mount)
			if err != nil {
				return err
			}
			held[fields["target"]] = fields["source"]
		}
		for _, want := range [][2]string{{firstTarget, first}, {secondTarget, second}} {
			source := w.slice102Place(want[1])
			if held[want[0]] != source {
				return fmt.Errorf("the generated mounts bind %q at %s, want %q (all: %v)", held[want[0]], want[0], source, held)
			}
		}
		return nil
	})
	sc.Step(`^the devcontainer CLI was never called as "up" or "exec" after the link was made$`, func() error {
		calls, err := w.slice98After()
		if err != nil {
			return err
		}
		if len(calls) != w.slice102().mark {
			return fmt.Errorf("the devcontainer CLI was called %d times after the link was made, first as %q", len(calls)-w.slice102().mark, calls[w.slice102().mark].Verb)
		}
		return nil
	})
}

// slice102Place is a text of a step with the host folder and the folder shared links to written out.
func (w *world) slice102Place(text string) string {
	s := w.slice102()
	if strings.Contains(text, "{the folder shared links to") {
		if place, err := slice102LinkPlace(s.clone); err == nil {
			text = strings.ReplaceAll(text, "{the folder shared links to, escaped for a URL}", slice102Escaped(place))
			text = strings.ReplaceAll(text, "{the folder shared links to}", place)
		}
	}
	return strings.NewReplacer("{host}", w.slice102Host(), "{clone}", s.clone).Replace(text)
}

// slice102Same is whether a generated item is the text: the same string, or the same object where
// the text is one.
func slice102Same(item, text string) bool {
	if item == text {
		return true
	}
	if !strings.HasPrefix(text, "{") {
		return false
	}
	var a, b any
	if json.Unmarshal([]byte(item), &a) != nil || json.Unmarshal([]byte(text), &b) != nil {
		return false
	}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// slice102BindValue makes member of each clone's devcontainer.json the JSON text as written, and of
// each clone's merged configuration the same with that clone's own root where the variable stands.
func (w *world) slice102BindValue(member, text string) error {
	s, d := w.slice102(), w.doctor
	value, err := slice102Decode(text)
	if err != nil {
		return err
	}
	for _, root := range []string{s.main, s.clone} {
		for _, folder := range []string{"shared", "src/lib", "src/other"} {
			if err := writeManifestFixture(filepath.Join(root, folder, "a.txt"), []byte(folder+"\n"), 0o600); err != nil {
				return err
			}
		}
	}
	d.manifest[member] = value
	s.templates = append(s.templates, slice102Template{member, strings.ReplaceAll(text, "${localWorkspaceFolder}", "{root}")})
	for _, root := range []string{s.main, s.clone} {
		if err := writeManifestFixture(filepath.Join(root, ".devcontainer/devcontainer.json"), approvalJSON(d.manifest), 0o600); err != nil {
			return err
		}
	}
	return w.slice102Publish()
}

// slice102Generated is the strings of one list member (mounts or runArgs) of the generated
// configuration the last up was given; an object mount is read as the string the CLI builds for it.
func (w *world) slice102Generated(member string) ([]string, error) {
	calls, err := w.slice98After()
	if err != nil {
		return nil, err
	}
	var override string
	for _, call := range calls {
		if call.Verb == "up" {
			override = call.Override
		}
	}
	if override == "" {
		return nil, fmt.Errorf("the devcontainer CLI was never called as up")
	}
	var generated map[string]any
	if err := json.Unmarshal([]byte(override), &generated); err != nil {
		return nil, err
	}
	var out []string
	list, ok := generated[member].([]any)
	if !ok {
		list = []any{generated[member]}
	}
	for _, item := range list {
		switch v := item.(type) {
		case string:
			out = append(out, v)
		case map[string]any:
			encoded, _ := json.Marshal(v)
			out = append(out, string(encoded))
		}
	}
	return out, nil
}

// slice102Host is the folder outside both clones that a link or an explicit mount names.
func (w *world) slice102Host() string { return filepath.Join(w.dir, "slice-102-host") }

// slice102Bind writes the members as the clones' own devcontainer.json holds them, with the
// variable ${localWorkspaceFolder} where the root stands, and as each clone's merged configuration
// holds them, with that clone's own root. The folders the sources name are made in both clones.
func (w *world) slice102Bind(binds []slice102Bind) error {
	s, d := w.slice102(), w.doctor
	for _, folder := range []string{w.slice102Host()} {
		if err := writeManifestFixture(filepath.Join(folder, "a.txt"), []byte("host\n"), 0o600); err != nil {
			return err
		}
	}
	for _, root := range []string{s.main, s.clone} {
		for _, folder := range []string{"shared", "src/lib", "src/other"} {
			if err := writeManifestFixture(filepath.Join(root, folder, "a.txt"), []byte(folder+"\n"), 0o600); err != nil {
				return err
			}
		}
	}
	merged := map[string][]any{}
	file := map[string][]any{}
	for _, bind := range binds {
		text := strings.ReplaceAll(strings.ReplaceAll(bind.value, "${localWorkspaceFolder}", "{root}"), "{host}", w.slice102Host())
		var value any = text
		if strings.HasPrefix(text, "{") {
			object := map[string]any{}
			if err := json.Unmarshal([]byte(text), &object); err != nil {
				return err
			}
			value = object
		}
		merged[bind.member] = append(merged[bind.member], value)
		file[bind.member] = append(file[bind.member], slice102Variable(value))
	}
	for member, values := range file {
		var inFile, inMerged any = values, merged[member]
		if member == "workspaceMount" {
			inFile, inMerged = values[0], merged[member][0]
		}
		d.manifest[member] = inFile
		encoded, err := json.Marshal(inMerged)
		if err != nil {
			return err
		}
		s.templates = append(s.templates, slice102Template{member, string(encoded)})
	}
	for _, root := range []string{s.main, s.clone} {
		if err := writeManifestFixture(filepath.Join(root, ".devcontainer/devcontainer.json"), approvalJSON(d.manifest), 0o600); err != nil {
			return err
		}
	}
	return w.slice102Publish()
}

// slice102Variable is a value with the root written as the variable the file holds.
func slice102Variable(value any) any {
	switch v := value.(type) {
	case string:
		return strings.ReplaceAll(v, "{root}", "${localWorkspaceFolder}")
	case map[string]any:
		out := map[string]any{}
		for key, item := range v {
			out[key] = slice102Variable(item)
		}
		return out
	}
	return value
}

// slice102Link makes root's shared folder a link to target, relative to the root, or a path.
func slice102Link(root, target string) error {
	if err := os.RemoveAll(filepath.Join(root, "shared")); err != nil {
		return err
	}
	return os.Symlink(target, filepath.Join(root, "shared"))
}

// slice102Redirect makes the clone's shared another link.
func (w *world) slice102Redirect(where string) error {
	target := strings.ReplaceAll(strings.Trim(where, `"`), "{host}", w.slice102Host())
	if where == "a host folder outside the checkout" {
		target = w.slice102Host()
	}
	if err := slice102Link(w.slice102().clone, target); err != nil {
		return err
	}
	return w.slice102Publish()
}

// slice102Fields is the fields of a comma-delimited mount string as the CSV it is.
func slice102Fields(text string) (map[string]string, error) {
	reader := csv.NewReader(strings.NewReader(text))
	reader.LazyQuotes, reader.FieldsPerRecord = true, -1
	record, err := reader.Read()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, field := range record {
		name, value, _ := strings.Cut(field, "=")
		switch name {
		case "src":
			name = "source"
		case "dst", "destination":
			name = "target"
		}
		out[name] = value
	}
	return out, nil
}

// slice102BindSources are the sources of the bind mounts a configuration holds in mounts,
// workspaceMount and runArgs (--mount and --volume, joined by "=" or as the next argument).
func slice102BindSources(configuration any) []string {
	object, _ := configuration.(map[string]any)
	var out []string
	csvSource := func(text string) {
		if fields, err := slice102Fields(text); err == nil && fields["source"] != "" {
			out = append(out, fields["source"])
		}
	}
	mount := func(value any) {
		switch v := value.(type) {
		case string:
			csvSource(v)
		case map[string]any:
			for _, key := range []string{"source", "src"} {
				if text, ok := v[key].(string); ok {
					out = append(out, text)
				}
			}
		}
	}
	list, _ := object["mounts"].([]any)
	for _, item := range list {
		mount(item)
	}
	if text, ok := object["workspaceMount"].(string); ok {
		csvSource(text)
	}
	args, _ := object["runArgs"].([]any)
	for i := 0; i < len(args); i++ {
		text, _ := args[i].(string)
		name, value, joined := strings.Cut(text, "=")
		if !joined && (name == "--mount" || name == "--volume" || name == "-v") && i+1 < len(args) {
			value, _ = args[i+1].(string)
			i++
		}
		switch name {
		case "--mount":
			csvSource(value)
		case "--volume", "-v":
			source, _, _ := strings.Cut(value, ":")
			out = append(out, source)
		}
	}
	return out
}

// slice102MountSources are the entries /devcontainer/mountSources holds for root: each bind source
// at or below the root whose links lead somewhere other than where it is written, by its path below
// the root and by where it resolves (below the root relative to it, elsewhere the whole path). A
// source that resolves to where it is written has no entry. One that does not exist has none either.
func slice102MountSources(root string, configuration any) ([]map[string]any, error) {
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []map[string]any
	for _, source := range slice102BindSources(configuration) {
		below, ok := strings.CutPrefix(source, root+"/")
		if !ok {
			continue
		}
		below = filepath.ToSlash(filepath.Clean(below))
		if below == "." || below == ".." || strings.HasPrefix(below, "../") {
			continue // the root itself, or a path that leaves it: an explicit host path, bound as written
		}
		resolved := slice102Resolve(filepath.Join(root, below))
		place := resolved
		if rel, err := filepath.Rel(real, resolved); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
			place = filepath.ToSlash(rel)
		}
		if place == below || seen[below] {
			continue
		}
		seen[below] = true
		out = append(out, map[string]any{"source": below, "resolved": place})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["source"].(string) < out[j]["source"].(string) })
	return out, nil
}

// slice102Resolve is a path with every link followed. A link whose destination does not exist leads to
// that destination, and what is missing below the last place that exists is kept as written.
func slice102Resolve(full string) string {
	for hops := 0; hops < 40; hops++ {
		if real, err := filepath.EvalSymlinks(full); err == nil {
			return real
		}
		missing, dir := "", full
		for {
			if _, err := os.Lstat(dir); err == nil || dir == filepath.Dir(dir) {
				break
			}
			missing = filepath.Join(filepath.Base(dir), missing)
			dir = filepath.Dir(dir)
		}
		info, err := os.Lstat(dir)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			if real, err := filepath.EvalSymlinks(dir); err == nil {
				return filepath.Join(real, missing)
			}
			return full
		}
		destination, err := os.Readlink(dir)
		if err != nil {
			return full
		}
		if !filepath.IsAbs(destination) {
			parent, err := filepath.EvalSymlinks(filepath.Dir(dir))
			if err != nil {
				return full
			}
			destination = filepath.Join(parent, destination)
		}
		full = filepath.Join(destination, missing)
	}
	return full
}

// slice102HostLink makes a file of the host folder, which lies outside both clones, a link to target.
func (w *world) slice102HostLink(name, target string) error {
	host := w.slice102Host()
	if err := os.MkdirAll(host, 0o700); err != nil {
		return err
	}
	link := filepath.Join(host, name)
	if err := os.RemoveAll(link); err != nil {
		return err
	}
	return os.Symlink(strings.ReplaceAll(target, "{host}", host), link)
}

// slice102Escaped is a place written in a URL: every byte but a letter, a digit and "-._~/" in percent
// form, as the one way a place with a space, "?", "#" or "%" stands in the path of a URL.
func slice102Escaped(place string) string {
	var out strings.Builder
	for i := 0; i < len(place); i++ {
		c := place[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~/", c) >= 0 {
			out.WriteByte(c)
			continue
		}
		fmt.Fprintf(&out, "%%%02X", c)
	}
	return out.String()
}

// slice102LinkPlace is where shared of a clone leads: the resolved folder, or where its link names when
// that does not exist yet.
func slice102LinkPlace(clone string) (string, error) {
	link := filepath.Join(clone, "shared")
	if place, err := filepath.EvalSymlinks(link); err == nil {
		return place, nil
	}
	target, err := os.Readlink(link)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(target) {
		parent, err := filepath.EvalSymlinks(clone)
		if err != nil {
			return "", err
		}
		target = filepath.Join(parent, target)
	}
	return filepath.Clean(target), nil
}
