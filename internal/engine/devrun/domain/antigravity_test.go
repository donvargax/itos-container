package domain

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port"
)

func TestAnAgyRunMountsTheDataDirectoryAndLinksItBeforeTheCommand(t *testing.T) {
	r := newRig()
	r.files.PlanValue.AntigravityData = "/home/p/.gemini/antigravity-cli"
	r.run(context.Background(), session.Streams{}, "agy")
	args, _ := r.files.Written["runArgs"].([]any)
	mount := "--mount=type=bind,source=/home/p/.gemini/antigravity-cli,target=/run/itos-container/credentials/agy-login"
	if len(args) == 0 || args[len(args)-1] != mount {
		t.Errorf("runArgs = %v", args)
	}
	if len(r.cli.Calls) != 3 {
		t.Fatalf("calls = %v", r.cli.Calls)
	}
	check := r.cli.Calls[1].Args
	if n := len(check); check[n-3] != "sh" || check[n-2] != "-c" || !strings.HasSuffix(check[n-1], `ln -sfn /run/itos-container/credentials/agy-login "$link"`) || !strings.Contains(check[n-1], `rmdir "$link"`) {
		t.Errorf("check = %q", check)
	}
}

func TestARunWithoutTheGrantAddsNoMountAndChecksWithTrue(t *testing.T) {
	config := map[string]any{"runArgs": []any{"a"}}
	if got := antigravity(port.Plan{}, config); !slices.Equal(got, []string{"true"}) || len(config["runArgs"].([]any)) != 1 {
		t.Errorf("check %q, config %v", got, config)
	}
}
