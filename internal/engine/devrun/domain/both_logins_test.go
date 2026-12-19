package domain

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestARunWithBothLoginsMountsBothAndChecksBoth(t *testing.T) {
	r := newRig()
	r.files.PlanValue.AntigravityData = "/home/p/.gemini/antigravity-cli"
	r.files.PlanValue.CodexLogin = "/home/p/.codex-login"
	r.run(context.Background(), session.Streams{}, "true")
	args, _ := r.files.Written["runArgs"].([]any)
	var all []string
	for _, arg := range args {
		text, _ := arg.(string)
		all = append(all, text)
	}
	for _, target := range []string{port.AntigravityTarget, port.CodexLoginTarget} {
		if !strings.Contains(strings.Join(all, "\n"), "target="+target) {
			t.Errorf("runArgs lack %s: %v", target, all)
		}
	}
	check := r.cli.Calls[1].Args
	script := check[len(check)-1]
	if script != antigravityLink+" && "+codexHome {
		t.Fatalf("check = %q", check)
	}
	if runtime.GOOS != "linux" {
		return
	}
	home := t.TempDir()
	command := exec.Command("sh", "-c", script)
	command.Env = []string{"HOME=" + home, "CODEX_HOME=" + filepath.Join(home, ".codex"), "PATH=/usr/bin:/bin"}
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for link, target := range map[string]string{
		".gemini/antigravity-cli": port.AntigravityTarget,
		".codex/auth.json":        port.CodexLoginTarget + "/auth.json",
	} {
		if got, err := os.Readlink(filepath.Join(home, link)); err != nil || got != target {
			t.Errorf("%s leads to %q, %v", link, got, err)
		}
	}
}

func TestARunWithAllThreeLoginsSetsUpEachInOneCheckAndWarnsOfPi(t *testing.T) {
	r := newRig()
	r.files.PlanValue.AntigravityData = "/home/p/.gemini/antigravity-cli"
	r.files.PlanValue.CodexLogin = "/home/p/.codex-login"
	r.files.PlanValue.PiLogin = "/home/p/.pi/agent/auth.json"
	var errs strings.Builder
	r.run(context.Background(), session.Streams{Err: &errs}, "true")
	check := r.cli.Calls[1].Args
	want := []string{"--", "sh", "-c", antigravityLink + " && " + codexHome + " && " + linkPiLogin}
	if len(check) < 4 || !slices.Equal(check[len(check)-4:], want) {
		t.Errorf("check = %q", check)
	}
	if errs.String() != piLoginWarning {
		t.Errorf("stderr = %q", errs.String())
	}
}
