// Command devcontainer is the fake devcontainer CLI the slice-97 scenarios put first on the
// product's PATH. It finds its report and journal beside its own executable, appends one
// record of the call it received to the journal, prints the report's stdout and exits
// with the report's code. It imports nothing from the product.
package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"
)

// verb is what slice-98's calls do: "up", "check" (the first exec after an up) and "exec".
type verb struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Code   int    `json:"code"`
	Hang   bool   `json:"hang"`
	// Echo (slice-105) makes the call write each line of its standard input to standard output and
	// standard error as it reads it, record what it read, and, when it read a line, wait for the
	// harness to create the file "release" beside the fake before it exits with Code.
	Echo bool `json:"echo"`
	// ACP (slice-116) makes the call a stand-in ACP agent: it answers each JSON-RPC request line of
	// its standard input as it reads it, and exits with Code at end of input.
	ACP bool `json:"acp"`
}

type report struct {
	Stdout string          `json:"stdout"`
	Code   int             `json:"code"`
	Verbs  map[string]verb `json:"verbs"`
	// RewriteAfterRead replaces the file named by --config once the configuration read has been
	// answered: the checkout changes after the approval was selected.
	RewriteAfterRead string `json:"rewrite_after_read,omitempty"`
	// RewriteFiles replaces each named file once the configuration read has been answered:
	// slice-111's local feature changes after the compare.
	RewriteFiles map[string]string `json:"rewrite_files,omitempty"`
	// AddedSets are the feature sets the read adds when it was given --additional-features, as the
	// real CLI lists them in featuresConfiguration and not in the merged configuration (slice-100).
	AddedSets []any `json:"added_sets,omitempty"`
	// CheckHome (slice-118) makes the check really run the command it was given, with this private
	// folder as HOME, and exit with that command's code.
	CheckHome string `json:"check_home,omitempty"`
	// Stdouts answers a configuration read of the named --workspace-folder with its own output
	// instead of Stdout (slice-102: two clones of one project report their own locations).
	Stdouts map[string]string `json:"stdouts,omitempty"`
}

// record is one call. The fields after DockerHost are slice-98's: which verb it was, whether
// standard input was /dev/null, and what the generated configuration and its run directory
// looked like while the call ran (the product removes them afterwards).
type record struct {
	Argv         []string `json:"argv"`
	Dir          string   `json:"dir"`
	Names        []string `json:"names"`
	DockerHost   string   `json:"docker_host"`
	Verb         string   `json:"verb,omitempty"`
	StdinNull    bool     `json:"stdin_null"`
	OverridePath string   `json:"override_path,omitempty"`
	Override     string   `json:"override,omitempty"`
	OverrideMode uint32   `json:"override_mode,omitempty"`
	DirMode      uint32   `json:"dir_mode,omitempty"`
	EnvMode      uint32   `json:"env_mode,omitempty"`
	EnvSize      int64    `json:"env_size"`
	EnvExists    bool     `json:"env_exists"`
	// slice-111: the folder the call was given and what lay beside the --config file while it ran.
	WorkspaceFolder string            `json:"workspace_folder,omitempty"`
	Config          string            `json:"config,omitempty"`
	ConfigFiles     map[string]string `json:"config_files,omitempty"`
	ConfigLinks     map[string]string `json:"config_links,omitempty"`
	// Lock is the lock file the CLI would read beside --config, as it lay while the call ran.
	Lock string `json:"lock,omitempty"`
	// slice-100: the SHA-256 of CLAUDE_CODE_OAUTH_TOKEN as the call saw it ("" when unset), never its
	// value, and the files of the run directory with their content while the call ran.
	TokenSHA string            `json:"token_sha,omitempty"`
	RunDir   map[string]string `json:"run_dir,omitempty"`
	// slice-108: the SHA-256 of every environment variable as the call saw it, never a value.
	EnvSHA map[string]string `json:"env_sha,omitempty"`
	// slice-117: the content of the files beside --config, to read what an install installs.
	ConfigText map[string]string `json:"config_text,omitempty"`
	// slice-109: the local features --additional-features named, with their files.
	LocalFeatures []localFeature `json:"local_features,omitempty"`
}

type localFeature struct {
	Key   string            `json:"key"`
	Dir   string            `json:"dir"`
	Files map[string]string `json:"files"`
}

func main() { os.Exit(run()) }

func run() int {
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: no executable path:", err)
		return 70
	}
	dir := filepath.Dir(self)
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: no working directory:", err)
		return 70
	}
	var names []string
	dockerHost, tokenSHA := "", ""
	envSHA := map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if name == "" {
			continue
		}
		names = append(names, name)
		sum := sha256.Sum256([]byte(value))
		envSHA[name] = fmt.Sprintf("%x", sum)
		if name == "DOCKER_HOST" {
			dockerHost = value
		}
		if name == "CLAUDE_CODE_OAUTH_TOKEN" {
			sum := sha256.Sum256([]byte(value))
			tokenSHA = fmt.Sprintf("%x", sum)
		}
	}
	sort.Strings(names)
	rec := record{Argv: os.Args[1:], Dir: filepath.ToSlash(wd), Names: names, DockerHost: dockerHost, TokenSHA: tokenSHA, EnvSHA: envSHA}
	name := verbName(dir, os.Args[1:])
	rec.Verb = name
	if null, err := os.Stat(os.DevNull); err == nil {
		if in, err := os.Stdin.Stat(); err == nil {
			rec.StdinNull = os.SameFile(in, null)
		}
	}
	for i, a := range os.Args[1:] {
		if a == "--override-config" && i+2 < len(os.Args) {
			observeOverride(&rec, os.Args[i+2])
		}
		if a == "--workspace-folder" && i+2 < len(os.Args) {
			rec.WorkspaceFolder = os.Args[i+2]
		}
		if a == "--config" && i+2 < len(os.Args) {
			rec.Config = os.Args[i+2]
			rec.Lock = observeLock(os.Args[i+2])
			// The nearest folder named ".devcontainer" above the configuration: its tree is the
			// CLI's own boundary for local features, and a nested configuration sits inside it.
			for dir := filepath.Dir(os.Args[i+2]); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
				if filepath.Base(dir) == ".devcontainer" {
					rec.ConfigFiles = observeFolder(dir)
					rec.ConfigLinks = observeLinks(dir)
					rec.ConfigText = observeText(dir, rec.ConfigFiles)
					break
				}
			}
		}
	}
	rec.LocalFeatures = observeLocalFeatures(os.Args[1:])
	line, err := json.Marshal(rec)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: cannot encode the call:", err)
		return 70
	}
	journal, err := os.OpenFile(filepath.Join(dir, "journal"), os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: cannot open the journal:", err)
		return 70
	}
	// A row may run the product under umask 0777, which this process inherits: the next call must
	// still open the journal. Only the journal's mode is set; the mask stays as the product left it.
	if err := journal.Chmod(0o600); err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: cannot set the journal's mode:", err)
		return 70
	}
	_, werr := journal.Write(append(line, '\n'))
	if cerr := journal.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: cannot write the journal:", werr)
		return 70
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: no report:", err)
		return 70
	}
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		fmt.Fprintln(os.Stderr, "fake devcontainer: bad report:", err)
		return 70
	}
	if name == "check" && r.CheckHome != "" {
		return runCheck(r.CheckHome, os.Args[1:])
	}
	if v, ok := r.Verbs[name]; ok {
		_, _ = os.Stderr.WriteString(v.Stderr)
		if _, err := os.Stdout.WriteString(v.Stdout); err != nil {
			return 70
		}
		if v.Echo {
			return echoStdin(dir, v.Code)
		}
		if v.ACP {
			return serveACP(v.Code)
		}
		if v.Hang {
			stop := make(chan os.Signal, 1)
			signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
			<-stop
			return 130
		}
		return v.Code
	}
	// Only the configuration read answers with the report's output; up, the check and the command say nothing unless a verb is scripted.
	if name == "read-configuration" {
		stdout := r.Stdout
		for i, a := range os.Args[1:] {
			if a == "--workspace-folder" && i+2 < len(os.Args) {
				if own, ok := r.Stdouts[os.Args[i+2]]; ok {
					stdout = own
				}
			}
		}
		if len(r.AddedSets) > 0 && slices.Contains(os.Args[1:], "--additional-features") {
			stdout = addSets(stdout, r.AddedSets)
		}
		if _, err := os.Stdout.WriteString(stdout); err != nil {
			return 70
		}
		for path, content := range r.RewriteFiles {
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				fmt.Fprintln(os.Stderr, "fake devcontainer: cannot rewrite a file:", err)
				return 70
			}
		}
		if r.RewriteAfterRead != "" {
			for i, a := range os.Args[1:] {
				if a == "--config" && i+2 < len(os.Args) {
					if err := os.WriteFile(os.Args[i+2], []byte(r.RewriteAfterRead), 0o600); err != nil {
						fmt.Fprintln(os.Stderr, "fake devcontainer: cannot rewrite the configuration:", err)
						return 70
					}
				}
			}
		}
	}
	return r.Code
}

// runCheck runs the command of an exec call, which follows the value of --id-label, on this host
// with home as HOME.
func runCheck(home string, argv []string) int {
	at := slices.Index(argv, "--id-label")
	if at < 0 || at+2 >= len(argv) {
		fmt.Fprintln(os.Stderr, "fake devcontainer: no command to check")
		return 70
	}
	// The command and what it runs are looked up on this PATH, not on the one the fake was given.
	if err := os.Setenv("PATH", "/usr/bin:/bin"); err != nil {
		return 70
	}
	command := exec.Command(argv[at+2], argv[at+3:]...)
	command.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "fake devcontainer: cannot run the check:", err)
		return 70
	}
	return 0
}

// addSets appends sets to the feature sets of a read's answer.
func addSets(stdout string, sets []any) string {
	var object map[string]any
	if json.Unmarshal([]byte(stdout), &object) != nil {
		return stdout
	}
	config, _ := object["featuresConfiguration"].(map[string]any)
	if config == nil {
		config = map[string]any{}
		object["featuresConfiguration"] = config
	}
	existing, _ := config["featureSets"].([]any)
	config["featureSets"] = append(existing, sets...)
	data, err := json.Marshal(object)
	if err != nil {
		return stdout
	}
	return string(data)
}

// idLabel is the label a call was given with --id-label: the run it belongs to.
func idLabel(argv []string) string {
	for i, a := range argv {
		if a == "--id-label" && i+1 < len(argv) {
			return argv[i+1]
		}
	}
	return ""
}

// verbName tells a call apart: the first exec after the last up of the same run is the check. Runs
// that overlap share the journal, so each is counted by its own label.
func verbName(dir string, argv []string) string {
	if len(argv) == 0 {
		return ""
	}
	if argv[0] != "exec" {
		return argv[0]
	}
	data, _ := os.ReadFile(filepath.Join(dir, "journal"))
	execs := 0
	for _, line := range bytes.Split(data, []byte("\n")) {
		var earlier record
		if json.Unmarshal(line, &earlier) != nil || len(earlier.Argv) == 0 || idLabel(earlier.Argv) != idLabel(argv) {
			continue
		}
		switch earlier.Argv[0] {
		case "up":
			execs = 0
		case "exec":
			execs++
		}
	}
	if execs == 0 {
		return "check"
	}
	return "exec"
}

// observeOverride reads the generated configuration, its run directory and the
// /etc/environment file beside it, as they are while the call runs.
func observeOverride(rec *record, path string) {
	rec.OverridePath = path
	if data, err := os.ReadFile(path); err == nil {
		rec.Override = string(data)
	}
	if info, err := os.Stat(path); err == nil {
		rec.OverrideMode = uint32(info.Mode().Perm())
	}
	if info, err := os.Stat(filepath.Dir(path)); err == nil {
		rec.DirMode = uint32(info.Mode().Perm())
	}
	rec.RunDir = map[string]string{}
	if entries, err := os.ReadDir(filepath.Dir(path)); err == nil {
		for _, entry := range entries {
			if data, err := os.ReadFile(filepath.Join(filepath.Dir(path), entry.Name())); err == nil {
				rec.RunDir[entry.Name()] = string(data)
			}
		}
	}
	if info, err := os.Stat(filepath.Join(filepath.Dir(path), "environment")); err == nil {
		rec.EnvExists, rec.EnvMode, rec.EnvSize = true, uint32(info.Mode().Perm()), info.Size()
	}
}

// observeLocalFeatures reads the folder of each --additional-features key that is a path. A relative
// key is looked for beside the configuration the call was given and below the workspace folder's
// .devcontainer; one found in neither has no directory and no files.
func observeLocalFeatures(argv []string) []localFeature {
	options := map[string]string{}
	for i := 0; i+1 < len(argv); i++ {
		options[argv[i]] = argv[i+1]
	}
	var features map[string]any
	_ = json.Unmarshal([]byte(options["--additional-features"]), &features)
	var out []localFeature
	for key := range features {
		if !strings.HasPrefix(key, ".") && !filepath.IsAbs(key) {
			continue
		}
		feature := localFeature{Key: key, Files: map[string]string{}}
		candidates := []string{key}
		if !filepath.IsAbs(key) {
			candidates = []string{
				filepath.Join(options["--workspace-folder"], ".devcontainer", key),
				filepath.Join(filepath.Dir(options["--config"]), key),
				filepath.Join(filepath.Dir(options["--override-config"]), key),
			}
		}
		for _, dir := range candidates {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			feature.Dir = dir
			for _, entry := range entries {
				if data, err := os.ReadFile(filepath.Join(dir, entry.Name())); err == nil {
					feature.Files[entry.Name()] = string(data)
				}
			}
			break
		}
		out = append(out, feature)
	}
	return out
}

// observeFolder lists every regular file below dir, links followed, as its path relative to dir
// and "mode:sha256 of the content", so a row can compare a copy with the folder it was made from.
func observeFolder(dir string) map[string]string {
	out := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		sum := sha256.Sum256(data)
		out[filepath.ToSlash(rel)] = fmt.Sprintf("%o:%x", info.Mode().Perm(), sum)
		return nil
	})
	return out
}

// observeText is the content of each listed file below dir.
func observeText(dir string, files map[string]string) map[string]string {
	out := map[string]string{}
	for name := range files {
		if data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name))); err == nil {
			out[name] = string(data)
		}
	}
	return out
}

// observeLinks lists every symbolic link below dir, never followed, as its path relative to dir and
// its target's text.
func observeLinks(dir string) map[string]string {
	out := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.Type()&os.ModeSymlink == 0 {
			return nil
		}
		target, err := os.Readlink(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		out[filepath.ToSlash(rel)] = target
		return nil
	})
	return out
}

// observeLock is the lock file beside a configuration, named as the CLI names it, or "" when the
// folder holds none.
func observeLock(config string) string {
	name := "devcontainer-lock.json"
	if strings.HasPrefix(filepath.Base(config), ".") {
		name = ".devcontainer-lock.json"
	}
	path := filepath.Join(filepath.Dir(config), name)
	// Only a regular file is opened: a named pipe with no writer would block the open for good.
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

// serveACP is slice-116's agent. Its session id is fresh to this process, so a prompt answered in it
// was answered by the process that answered session/new. Each request gets one diagnostic line on
// standard error.
func serveACP(code int) int {
	session := "session-" + rand.Text()
	in := bufio.NewReader(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	send := func(id json.RawMessage, key string, value any) {
		_ = out.Encode(map[string]any{"jsonrpc": "2.0", "id": id, key: value})
	}
	for {
		line, err := in.ReadBytes('\n')
		var request struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				SessionID string `json:"sessionId"`
			} `json:"params"`
		}
		if json.Unmarshal(line, &request) == nil {
			fmt.Fprintln(os.Stderr, "diagnostic "+request.Method)
			switch {
			case request.Method == "initialize":
				send(request.ID, "result", map[string]any{"protocolVersion": 1})
			case request.Method == "session/new":
				send(request.ID, "result", map[string]any{"sessionId": session})
			case request.Method == "session/prompt" && request.Params.SessionID == session:
				_ = out.Encode(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{
					"sessionId": session,
					"update":    map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": "synthetic reply"}},
				}})
				send(request.ID, "result", map[string]any{"stopReason": "end_turn"})
			default:
				send(request.ID, "error", map[string]any{"code": -32602, "message": "unknown session or method"})
			}
		}
		if err != nil {
			return code
		}
	}
}

// echoStdin is slice-105's command: it echoes each line of standard input at once, writes what it
// read to "stdin-read" beside the fake, and, after end of input, waits for "release" if any line
// came. A call with no input exits at once, so a missing stdin fails the row's assertion and not a
// timeout.
func echoStdin(dir string, code int) int {
	in := bufio.NewReader(os.Stdin)
	var got []byte
	lines := 0
	for {
		line, err := in.ReadString('\n')
		if line != "" {
			got = append(got, line...)
			lines++
			_, _ = os.Stdout.WriteString(line)
			_, _ = os.Stderr.WriteString(line)
		}
		if err != nil {
			break
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "stdin-read"), got, 0o600); err != nil {
		return 70
	}
	if lines == 0 {
		return code
	}
	for i := 0; i < 6000; i++ {
		if _, err := os.Stat(filepath.Join(dir, "release")); err == nil {
			return code
		}
		time.Sleep(10 * time.Millisecond)
	}
	return 71
}
