package features

// slice-108's steps (run.feature ID-TURN-01 to 06; the real-engine row, harness-home.feature
// ID-TURN-08, is in slice108_engine_test.go). A caller that resumes a harness session names its
// per-turn directories with --mount and its variables with --env. The Givens make synthetic
// directories and variable values; a scenario's text names them as placeholders: "<dir NAME>" is
// the directory NAME, "<checkout>" the approved checkout's root, "<checkout parent>" its parent
// folder and "<checkout sibling>" a directory beside it whose name starts with the checkout's.

import (
	"crypto/rand"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/cucumber/godog"
)

type slice108Run struct {
	exit   int
	stderr string
}

type slice108World struct {
	dirs    map[string]string // the synthetic caller directories by name
	sibling string
	values  map[string]string // the synthetic values run's own environment holds, by name
	runs    []slice108Run
	approve bool // the real-engine row's approval was made
	outputs []string
}

func (w *world) slice108() *slice108World {
	if w.slice108World == nil {
		w.slice108World = &slice108World{dirs: map[string]string{}, values: map[string]string{}}
	}
	return w.slice108World
}

// slice108Names is the variable names run's own environment holds for the row, sorted.
func (w *world) slice108Names() []string {
	if w.slice108World == nil {
		return nil
	}
	var names []string
	for name := range w.slice108World.values {
		if name != "CLAUDE_CONFIG_DIR" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// slice108Env adds the variables the row put in run's own environment.
func (w *world) slice108Env(env []string) []string {
	if w.slice108World == nil {
		return env
	}
	for name, value := range w.slice108World.values {
		env = append(env, name+"="+value)
	}
	return env
}

// slice108RunsWith is the plain "runs with" step: the row's placeholders expanded, and the run's end
// recorded for the rows that run twice.
func (w *world) slice108RunsWith(args string) error {
	args = w.slice108Text(args)
	w.lastArgs = args
	err := w.runWith(w.env(), args)
	if w.slice108World != nil {
		w.slice108World.runs = append(w.slice108World.runs, slice108Run{w.exit, w.stderr})
	}
	return err
}

// slice108Root is the approved checkout's root.
func (w *world) slice108Root() string {
	if w.approval != nil {
		if root, _ := object(w.approval.settings["checkout"])["root"].(string); root != "" {
			return root
		}
	}
	if w.doctor != nil {
		if root, err := filepath.EvalSymlinks(w.doctor.checkout); err == nil {
			return root
		}
	}
	return ""
}

var (
	slice108Dir  = regexp.MustCompile(`<dir ([^>]*)>`)
	slice108Bind = regexp.MustCompile(`<bind ([^>]*)>`)
)

// slice108Text replaces the row's placeholders; a text of a row with none is unchanged.
func (w *world) slice108Text(text string) string {
	if !strings.Contains(text, "<") {
		return text
	}
	root := w.slice108Root()
	if root != "" {
		text = strings.ReplaceAll(text, "<checkout parent>", filepath.Dir(root))
		if w.slice108World != nil && w.slice108World.sibling != "" {
			text = strings.ReplaceAll(text, "<checkout sibling>", w.slice108World.sibling)
		}
		text = strings.ReplaceAll(text, "<checkout>", root)
	}
	if w.slice108World == nil {
		return text
	}
	text = slice108Bind.ReplaceAllStringFunc(text, func(m string) string {
		dir, ok := w.slice108World.dirs[slice108Bind.FindStringSubmatch(m)[1]]
		if !ok {
			return m
		}
		var out strings.Builder
		writer := csv.NewWriter(&out)
		_ = writer.Write([]string{"type=bind", "source=" + dir, "target=" + dir})
		writer.Flush()
		return strings.TrimSuffix(out.String(), "\n")
	})
	return slice108Dir.ReplaceAllStringFunc(text, func(m string) string {
		if dir, ok := w.slice108World.dirs[slice108Dir.FindStringSubmatch(m)[1]]; ok {
			return dir
		}
		return m
	})
}

func (w *world) slice108Steps(sc *godog.ScenarioContext) {
	sc.Step(`^synthetic caller directories ("[^"]*"(?: and "[^"]*")*) exist under the isolated host state$`, func(list string) error {
		dir, err := os.MkdirTemp("", "itos-container-s108-")
		if err != nil {
			return err
		}
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			dir = resolved
		}
		w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(dir) })
		for _, m := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(list, -1) {
			path := filepath.Join(dir, m[1])
			if err := os.Mkdir(path, 0o700); err != nil {
				return err
			}
			w.slice108().dirs[m[1]] = path
		}
		return nil
	})
	sc.Step(`^a synthetic caller directory named like the checkout with a suffix exists beside it$`, func() error {
		path := w.slice108Root() + "-turn"
		if err := os.Mkdir(path, 0o700); err != nil {
			return err
		}
		w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(path) })
		w.slice108().sibling = path
		return nil
	})
	sc.Step(`^run's own environment holds "([^"]*)" as a synthetic value(?: and "([^"]*)" as another)?$`, func(first, second string) error {
		for _, name := range []string{first, second} {
			if name == "" {
				continue
			}
			var random [16]byte
			if _, err := rand.Read(random[:]); err != nil {
				return err
			}
			w.slice108().values[name] = fmt.Sprintf("itos-synthetic-turn-value-%x", random)
		}
		return nil
	})

	sc.Step(`^every call after the read had in "runArgs" "([^"]*)" then "([^"]*)" after the project's "--init" and the product's layer$`, w.slice108RunArgs)
	sc.Step(`^no generated configuration set a "mounts" entry for either directory$`, func() error {
		overrides, err := w.slice98Overrides()
		if err != nil {
			return err
		}
		for i, over := range overrides {
			for _, entry := range slice98List(over["mounts"]) {
				if text := fmt.Sprint(entry); w.slice108Mentions(text) {
					return fmt.Errorf("call %d's mounts holds %q, the caller's directory", i+1, text)
				}
			}
		}
		return nil
	})
	sc.Step(`^no bind of either directory was read-only$`, func() error {
		overrides, err := w.slice98Overrides()
		if err != nil {
			return err
		}
		for i, over := range overrides {
			for _, entry := range slice98List(over["runArgs"]) {
				text, _ := entry.(string)
				if w.slice108Mentions(text) && (strings.Contains(text, "readonly") || strings.Contains(text, ",ro")) {
					return fmt.Errorf("call %d bound a caller directory read-only: %q", i+1, text)
				}
			}
		}
		return nil
	})
	sc.Step(`^the checkout's path was the target of exactly one bind in each generated configuration, counting its workspaceMount and its runArgs$`, func() error {
		overrides, err := w.slice98Overrides()
		if err != nil {
			return err
		}
		root := w.slice108Root()
		for i, over := range overrides {
			n := 0
			if mount, _ := over["workspaceMount"].(string); strings.HasSuffix(mount, ",target="+root) {
				n++
			}
			for _, entry := range slice98List(over["runArgs"]) {
				if text, _ := entry.(string); strings.HasPrefix(text, "--mount=type=bind,") && strings.HasSuffix(text, ",target="+root) {
					n++
				}
			}
			if n != 1 {
				return fmt.Errorf("call %d bound %s %d times, want once: workspaceMount %v, runArgs %v", i+1, root, n, over["workspaceMount"], over["runArgs"])
			}
		}
		return nil
	})

	sc.Step(`^the generated configuration the devcontainer CLI was given set remoteEnv "([^"]*)" to exactly "([^"]*)" and "([^"]*)" to exactly "([^"]*)"$`, func(a, aValue, b, bValue string) error {
		over, _, _, err := w.slice98Override()
		if err != nil {
			return err
		}
		env, _ := over["remoteEnv"].(map[string]any)
		if env[a] != aValue || env[b] != bValue {
			return fmt.Errorf("remoteEnv %s is %v and %s is %v, want %q and %q", a, env[a], b, env[b], aValue, bValue)
		}
		return nil
	})
	sc.Step(`^both "exec" calls had in their environment "([^"]*)" and "([^"]*)" holding the synthetic values, and the "up" call neither$`, func(a, b string) error {
		calls, err := w.slice100Three()
		if err != nil {
			return err
		}
		for _, name := range []string{a, b} {
			want := slice100SHA(w.slice108().values[name])
			if _, ok := calls[0].EnvSHA[name]; ok {
				return fmt.Errorf("the up call had %s in its environment", name)
			}
			for _, c := range calls[1:] {
				if got := c.EnvSHA[name]; got != want {
					return fmt.Errorf("the %s call's %s hashes to %q, want the synthetic value's %q", c.Verb, name, got, want)
				}
			}
		}
		return nil
	})

	sc.Step(`^no devcontainer call had the value of "([^"]*)" in an argument or in its working directory$`, func(name string) error {
		value := w.slice108().values[name]
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		for _, c := range calls {
			if strings.Contains(strings.Join(c.Argv, "\x00")+"\x00"+c.Dir, value) {
				return fmt.Errorf("the %s call named the value in its arguments or working directory", c.Verb)
			}
		}
		return nil
	})
	sc.Step(`^the generated configuration and every other file in the run's directory did not hold the whole value of "([^"]*)" while the calls ran$`, func(name string) error {
		value := w.slice108().values[name]
		calls, err := w.slice98After()
		if err != nil || len(calls) == 0 {
			return fmt.Errorf("the devcontainer CLI was never called after its read (%v)", err)
		}
		for _, c := range calls {
			if len(c.RunDir) < 2 {
				return fmt.Errorf("the %s call's run directory held %d files: the observation saw nothing to scan", c.Verb, len(c.RunDir))
			}
			if strings.Contains(c.Override, value) {
				return fmt.Errorf("the generated configuration held the value")
			}
			for file, content := range c.RunDir {
				if strings.Contains(content, value) {
					return fmt.Errorf("the run directory's %q held the value", file)
				}
			}
		}
		return nil
	})
	sc.Step(`^the run's standard output and error, the control state and the checkout did not hold the whole value of "([^"]*)"$`, func(name string) error {
		value := w.slice108().values[name]
		if strings.Contains(w.stdout+"\n"+w.stderr, value) {
			return fmt.Errorf("the run's output held the value")
		}
		for _, root := range []string{w.slice98StateRoot(), w.doctor.checkout} {
			err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
					return nil
				}
				if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), value) {
					return fmt.Errorf("%s holds the value", path)
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})

	sc.Step(`^both runs exited with code 0 and neither asked for approval$`, func() error {
		runs := w.slice108().runs
		if len(runs) != 2 {
			return fmt.Errorf("the row ran the product %d times, want 2", len(runs))
		}
		for i, r := range runs {
			if r.exit != 0 || strings.Contains(r.stderr, "needs approval") {
				return fmt.Errorf("run %d exited %d\n%s", i+1, r.exit, r.stderr)
			}
		}
		return nil
	})
	sc.Step(`^the seeded approval record is unchanged at generation "([^"]*)"$`, w.approvalStored)
	w.slice108EngineSteps(sc)
}

// slice108Mentions is whether the text holds one of the row's caller directories.
func (w *world) slice108Mentions(text string) bool {
	for _, dir := range w.slice108().dirs {
		if strings.Contains(text, dir) {
			return true
		}
	}
	return false
}

// slice108RunArgs reads each call's runArgs: the project's "--init" first, the product's layer, and
// then the two binds, one after the other.
func (w *world) slice108RunArgs(first, second string) error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	first, second = w.slice108Text(first), w.slice108Text(second)
	for i, over := range overrides {
		args := make([]string, 0)
		for _, a := range slice98List(over["runArgs"]) {
			text, _ := a.(string)
			args = append(args, text)
		}
		layer := slices.IndexFunc(args, func(a string) bool { return strings.HasSuffix(a, ",target=/etc/environment") })
		at := slices.Index(args, first)
		if len(args) == 0 || args[0] != "--init" || layer < 0 || at <= layer || at+1 >= len(args) || args[at+1] != second {
			return fmt.Errorf("call %d's runArgs %q lack %q then %q after \"--init\" and the layer", i+1, args, first, second)
		}
	}
	return nil
}
