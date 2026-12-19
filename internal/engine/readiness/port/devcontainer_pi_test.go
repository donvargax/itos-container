package port

import "testing"

func TestAFeatureNamesPiByItsLastPathElement(t *testing.T) {
	for key, want := range map[string]bool{
		"pi": true, "./pi": true, "ghcr.io/x/features/pi": true, "ghcr.io/x/features/pi:1": true,
		"ghcr.io/x/features/pi@sha256:abc": true, "localhost:5000/pi": true,
		"ghcr.io/x/features/pip:1": false, "ghcr.io/pi/node:1": false, "ghcr.io/x/api": false, "": false,
	} {
		if got := NamesPi(key); got != want {
			t.Errorf("NamesPi(%q) = %v", key, got)
		}
	}
}
