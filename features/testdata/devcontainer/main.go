// Command devcontainer is the fake devcontainer CLI the slice-97 scenarios put first on the
// product's PATH. It finds its report and journal beside its own executable, appends one
// record of the call it received to the journal, prints the report's stdout and exits
// with the report's code. It imports nothing from the product.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// verb is what slice-98's calls do: "up", "check" (the first exec after an up) and "exec".
type verb struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Code   int    `json:"code"`
	Hang   bool   `json:"hang"`
}

type report struct {
	Stdout string          `json:"stdout"`
	Code   int             `json:"code"`
	Verbs  map[string]verb `json:"verbs"`
	// RewriteAfterRead replaces the file named by --config once the configuration read has been
	// answered: the checkout changes after the approval was selected.
	RewriteAfterRead string `json:"rewrite_after_read,omitempty"`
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
	dockerHost := ""
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if name == "" {
			continue
		}
		names = append(names, name)
		if name == "DOCKER_HOST" {
			dockerHost = value
		}
	}
	sort.Strings(names)
	rec := record{Argv: os.Args[1:], Dir: filepath.ToSlash(wd), Names: names, DockerHost: dockerHost}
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
	}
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
	if v, ok := r.Verbs[name]; ok {
		_, _ = os.Stderr.WriteString(v.Stderr)
		if _, err := os.Stdout.WriteString(v.Stdout); err != nil {
			return 70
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
		if _, err := os.Stdout.WriteString(r.Stdout); err != nil {
			return 70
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

// verbName tells a call apart: the first exec after the last up is the check.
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
		if json.Unmarshal(line, &earlier) != nil || len(earlier.Argv) == 0 {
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
	if info, err := os.Stat(filepath.Join(filepath.Dir(path), "environment")); err == nil {
		rec.EnvExists, rec.EnvMode, rec.EnvSize = true, uint32(info.Mode().Perm()), info.Size()
	}
}
