package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestProjectIdentityNamesNoneOrRefusesAPathThatIsNotACheckout(t *testing.T) {
	if got, err := projectIdentity(""); got != nil || err != nil {
		t.Fatalf("no project named = %v, %v", got, err)
	}
	for name, path := range map[string]string{
		"relative":     "main",
		"missing":      filepath.Join(t.TempDir(), "absent"),
		"not checkout": t.TempDir(),
	} {
		if got, err := projectIdentity(path); got != nil || !errors.Is(err, errProject) {
			t.Errorf("%s: %v, %v", name, got, err)
		}
	}
	if namedProject(nil) != nil {
		t.Error("no named identity was invented")
	}
}
