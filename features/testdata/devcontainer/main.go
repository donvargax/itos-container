// Command devcontainer is the fake devcontainer CLI the slice-97 scenarios put first on the
// product's PATH. It finds its report and journal beside its own executable, appends one
// record of the call it received to the journal, prints the report's stdout and exits
// with the report's code. It imports nothing from the product.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type report struct {
	Stdout string `json:"stdout"`
	Code   int    `json:"code"`
}

type record struct {
	Argv       []string `json:"argv"`
	Dir        string   `json:"dir"`
	Names      []string `json:"names"`
	DockerHost string   `json:"docker_host"`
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
	line, err := json.Marshal(record{Argv: os.Args[1:], Dir: filepath.ToSlash(wd), Names: names, DockerHost: dockerHost})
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
	if _, err := os.Stdout.WriteString(r.Stdout); err != nil {
		return 70
	}
	return r.Code
}
