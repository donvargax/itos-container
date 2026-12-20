package features

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// sessionProbeBinary is the session contract assembly. It always compiles the
// checkout, so it keeps the production limits even in the engine tier, which the
// engine rows of the session contract rely on (see features/README.md).
func (w *world) sessionProbeBinary() (string, error) {
	return w.probeAssembly(w.root, sessionProbeSuffix)
}

// productProbeBinary is the assembly a scenario world runs as its product, with
// the account home its fixture isolates. In the engine tier it is compiled from
// the fixture tree beside the suite's product, like that product, so the world's
// native waits are the shortened ones; elsewhere it is the session assembly.
func (w *world) productProbeBinary() (string, error) {
	if source := productSource(w.root, w.bin); source != w.root {
		return w.probeAssembly(source, engineProbeSuffix)
	}
	return w.sessionProbeBinary()
}

func (w *world) probeAssembly(source, suffix string) (string, error) {
	// Standalone harness worlds have no suite binary. Keep their assemblies
	// beyond individual fixture cleanup, keyed by the source tree and role.
	path := filepath.Join(standaloneProbeDir, fmt.Sprintf("%x%s", sha256.Sum256([]byte(source)), suffix))
	// The suite binary lives outside every scenario's writable checkout and
	// survives their teardown. Reuse only the executable; requests, processes,
	// state, journals and coverage destinations remain scenario-specific.
	if filepath.IsAbs(w.bin) {
		path = probeProduct(w.bin) + suffix
	}
	covered := productCoverageRequested() || w.coverdir != ""
	if covered {
		path += "-cover"
	}
	// Portable manifest/approval fixtures also use this assembly. Their suite
	// path need not have an extension, while Windows executable lookup needs one.
	path += ".exe"
	return featureBinary(path, func(target string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", probeBuildArgs(target, covered)...)
		cmd.WaitDelay = time.Second
		cmd.Dir, cmd.Env = source, setEnv(sessionChildEnvironment(os.Environ()), "CGO_ENABLED", "0")
		data, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("build session test assembly: %w\n%s", err, data)
		}
		// The compile leaves many dirty blocks behind: write them out, so a product
		// call whose ten-second budget runs next does not wait on that journal.
		flushDisks()
		return nil
	})
}

// probeBuildArgs compiles the test assembly the way the suite's product is
// built. -trimpath keeps the source folder out of every compiled package's cache
// key, so the assembly reuses the packages that product build (and the other
// assembly) already compiled instead of compiling the whole module again. Without
// it each cold covered assembly costs about as much as the product build itself;
// the engine tier compiles two of them inside its measured step.
func probeBuildArgs(target string, covered bool) []string {
	args := []string{"test", "-c", "-trimpath", "./cmd/itos-container", "-o", target}
	if covered {
		args = append(args, "-cover", "-covermode=atomic", "-coverpkg=./...")
	}
	return args
}

func sessionChildEnvironment(env []string) []string {
	out := make([]string, 0, len(env))
	for _, value := range env {
		if strings.HasPrefix(value, "ITOS_CONTAINER_RED_SCENARIOS=") || strings.HasPrefix(value, "ITOS_CONTAINER_ENGINE_") || strings.HasPrefix(value, "DOCKER_") {
			continue
		}
		out = append(out, value)
	}
	return out
}
