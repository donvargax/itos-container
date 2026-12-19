package features

import (
	"os"
	"time"
)

func controlAwaitFile(path string) error {
	return overlapAwait("control-state transaction barrier", 12*time.Second, func() bool { data, _ := os.ReadFile(path); return string(data) == "ready" })
}
