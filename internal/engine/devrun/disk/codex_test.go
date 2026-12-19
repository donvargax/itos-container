package disk

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// The install script runs in the image build, which is Linux. Its commands are stubs that log what
// ran, and sha256sum fails, so the script stops after the download.
func TestTheCodexDownloadUsesANodeOnlyWhenItHasFetch(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the script is the image build's")
	}
	for name, c := range map[string]struct {
		probe      string // node's exit code when asked whether it has fetch
		want, lack string
	}{
		"a node without fetch gets curl from apt": {probe: "1", want: "apt-get install -y --no-install-recommends ca-certificates curl\ncurl\n", lack: "node download"},
		"a node with fetch downloads":             {probe: "0", want: "node download\n", lack: "curl"},
	} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			log := filepath.Join(bin, "log")
			for tool, body := range map[string]string{
				"node":      `[ $# -eq 2 ] && exit ` + c.probe + `; echo "node download" >>"$LOG"`,
				"apt-get":   `echo "apt-get $*" >>"$LOG"; printf '#!/bin/sh\necho curl >>"$LOG"\n' >"$BIN/curl"; /bin/chmod 700 "$BIN/curl"`,
				"mktemp":    `echo "$BIN/tarball"`,
				"sha256sum": `exit 1`,
			} {
				if err := os.WriteFile(filepath.Join(bin, tool), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			command := exec.Command("/bin/sh", "-c", "set -eu\nversion=1\nsum=a\n"+codexScript)
			command.Env = []string{"PATH=" + bin, "LOG=" + log, "BIN=" + bin}
			out, err := command.CombinedOutput()
			ran, read := os.ReadFile(log)
			if err == nil || read != nil || !strings.HasSuffix(string(ran), c.want) || strings.Contains(string(ran), c.lack) {
				t.Errorf("ran %q, %v, script %v: %s", ran, read, err, out)
			}
		})
	}
}

func TestAnInstallTakesAFolderNoLocalFeatureIsOrLiesIn(t *testing.T) {
	for name, c := range map[string]struct {
		locals    []string
		configDir string
		want      string
	}{
		"no local":                   {nil, ".", "itos-container-codex"},
		"the same name":              {[]string{"itos-container-codex"}, ".", "itos-container-codex-2"},
		"a folder below it":          {[]string{"itos-container-codex/inner"}, ".", "itos-container-codex-2"},
		"the next number too":        {[]string{"itos-container-codex", "itos-container-codex-2/inner"}, ".", "itos-container-codex-3"},
		"the name at another depth":  {[]string{"tools/itos-container-codex"}, ".", "itos-container-codex"},
		"a longer name":              {[]string{"itos-container-codex-x"}, ".", "itos-container-codex"},
		"beside a nested config":     {[]string{"sub/itos-container-codex"}, "sub", "itos-container-codex-2"},
		"not beside a nested config": {[]string{"itos-container-codex"}, "sub", "itos-container-codex"},
	} {
		var locals []port.Local
		for _, relative := range c.locals {
			locals = append(locals, port.Local{Relative: filepath.FromSlash(relative)})
		}
		if got := freeName("itos-container-codex", locals, c.configDir); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
