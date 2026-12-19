package main

import (
	"runtime/debug"
	"testing"
)

func TestCoverageFolderIsGivenOnlyToACoverageBuildWithAnAbsoluteFolder(t *testing.T) {
	covered := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "-trimpath", Value: "true"}, {Key: "-cover", Value: "true"}}}
	plain := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "-cover", Value: "false"}, {Key: "-trimpath", Value: "true"}}}
	for _, tc := range []struct {
		name   string
		info   *debug.BuildInfo
		known  bool
		folder string
		want   string
	}{
		{"a coverage build and an absolute folder", covered, true, "/run/cover", "/run/cover"},
		{"a build without coverage", plain, true, "/run/cover", ""},
		{"a build with no -cover setting", &debug.BuildInfo{}, true, "/run/cover", ""},
		{"no build information", nil, false, "/run/cover", ""},
		{"no folder", covered, true, "", ""},
		{"a relative folder", covered, true, "cover", ""},
	} {
		if got := buildCoverage(tc.info, tc.known, tc.folder); got != tc.want {
			t.Errorf("%s: folder %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestOwnCoverageNamesNothingWithoutGOCOVERDIR(t *testing.T) {
	t.Setenv("GOCOVERDIR", "")
	if got := ownCoverage(); got != "" {
		t.Errorf("folder %q, want none", got)
	}
}
