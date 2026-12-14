package features

import "testing"

func TestSlice102BelowKeepsAPathThatLeavesTheRootEvenWhereItComesBack(t *testing.T) {
	for rest, want := range map[string]bool{
		"":                  true,
		"/":                 true,
		"/a/b":              true,
		"/a/./b":            true,
		"/a/../b":           true,
		"/a/..":             true,
		"/..":               false,
		"/../x":             false,
		"/../project/src":   false,
		"/a/../../x":        false,
		"/./../sibling":     false,
		"/..cache/tool":     true,
		"/a/../../project/": false,
	} {
		if got := slice102Below(rest); got != want {
			t.Errorf("slice102Below(%q) = %v, want %v", rest, got, want)
		}
	}
}
