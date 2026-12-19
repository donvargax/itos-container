package features

import (
	"os"
	"testing"
	"time"
)

func TestLifecycleGuardSleeper(t *testing.T) {
	if os.Getenv("SLICE_12_GUARD_SLEEPER") != "1" {
		return
	}
	time.Sleep(10 * time.Second)
}
