package disk

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The install script runs in the image build, which is Linux. Its commands are stubs that log what
// ran, and sha256sum fails, so the script stops after the download.
func TestTheDownloadUsesANodeOnlyWhenItHasFetch(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the script is the image build's")
	}
	for name, c := range map[string]struct {
		probe      string // node's exit code when asked whether it has fetch
		want, lack string
	}{
		"a node without fetch gets curl from apt": {probe: "1", want: "apt-get install -y --no-install-recommends curl\ncurl\n", lack: "node download"},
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
			command := exec.Command("/bin/sh", "-c", "set -eu\nsum=a\n"+agyScript)
			command.Env = []string{"PATH=" + bin, "LOG=" + log, "BIN=" + bin}
			out, err := command.CombinedOutput()
			ran, read := os.ReadFile(log)
			if err == nil || read != nil || !strings.HasSuffix(string(ran), c.want) || strings.Contains(string(ran), c.lack) {
				t.Errorf("ran %q, %v, script %v: %s", ran, read, err, out)
			}
		})
	}
}
