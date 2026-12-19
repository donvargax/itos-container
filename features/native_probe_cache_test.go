package features

import (
	"os"
	"testing"
)

func probeExecutable(goos string, mode os.FileMode) bool {
	return goos == "windows" || mode.Perm()&0100 != 0
}

func TestProbeExecutable(t *testing.T) {
	for _, tc := range []struct {
		goos string
		mode os.FileMode
		want bool
	}{
		{"linux", 0700, true},
		{"linux", 0611, false},
		{"windows", 0600, true},
	} {
		if got := probeExecutable(tc.goos, tc.mode); got != tc.want {
			t.Errorf("probeExecutable(%q, %#o) = %t, want %t", tc.goos, tc.mode, got, tc.want)
		}
	}
}
