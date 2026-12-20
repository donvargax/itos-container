package features

import (
	"bytes"
	"testing"
)

func TestOfflineRuntimeGuard(t *testing.T) {
	t.Setenv("ITOS_CONTAINER_ENGINE_TESTS", "0")
	w := &world{}
	if err := w.offlineFixture("argv"); err == nil || w.offline != nil || w.doctor != nil {
		t.Fatal("offline fixture initialized outside the guarded CI tier")
	}
}

func TestOfflineTrustedProbeCompilesWithoutAnEngine(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	w := &world{root: root, dir: t.TempDir(), doctor: &doctorWorld{checkout: t.TempDir()}}
	if err := w.buildOfflineProbe(); err != nil {
		t.Fatal(err)
	}
	// Compilation is the only local operation: the trusted probe itself must
	// execute inside the worker, never as a stand-in for runtime evidence.
}

func TestOfflineArgumentOracleRejectsAbsentOrChangedWorkload(t *testing.T) {
	w := &world{offline: &offlineRuntime{arguments: []string{"", "two words", "\t\n", "雪", "*", "--", "--json"}}}
	correct := append([]byte("slice-10:argv\x00"), offlineFrames(w.offline.arguments)...)
	w.offline.stdout = correct
	if err := w.offlineArguments(); err != nil {
		t.Fatal(err)
	}
	for _, report := range [][]byte{nil, []byte("approval matched\n"), correct[:len(correct)-1], append([]byte("controller\n"), correct...), append(bytes.Clone(correct), '\n'), append([]byte("slice-10:argv\x00"), offlineFrames([]string{"two words", "", "\t\n", "雪", "*", "--", "--json"})...)} {
		w.offline.stdout = report
		if w.offlineArguments() == nil {
			t.Fatal("absent, changed, reordered or contaminated argv report passed")
		}
	}
}
