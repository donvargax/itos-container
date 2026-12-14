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

func TestSlice102MountTextKeepsEachFieldsSpellingQuotesIncluded(t *testing.T) {
	root, workspace := "/r", "/workspace"
	for in, want := range map[string]string{
		"type=bind,source=/r/src/lib,target=/opt/lib":   "type=bind,source=" + slice102RootToken + "/src/lib,target=/opt/lib",
		`type=bind,"source=/r/src/lib",target=/opt/lib`: `type=bind,"source=` + slice102RootToken + `/src/lib",target=/opt/lib`,
		`"type=bind",src=/r,"target=/workspace"`:        `"type=bind",src=` + slice102RootToken + `,"target=` + slice102WorkspaceToken + `"`,
		`type=bind,"source=/r,x",target=/t`:             `type=bind,"source=/r,x",target=/t`,
		`type=bind,"source=/r/a,b/c",target=/t`:         `type=bind,"source=` + slice102RootToken + `/a,b/c",target=/t`,
		`type=bind,"source=/r/a,b/../../x",target=/t`:   `type=bind,"source=/r/a,b/../../x",target=/t`,
		"type=bind,source=/r/a (b)/../../x,target=/t":   "type=bind,source=/r/a (b)/../../x,target=/t",
		"type=bind\nsource=/r":                          "type=bind\nsource=" + slice102RootToken,
		"":                                              "",
		`type=bind,"source=/r/a,target=/r/b`:            `type=bind,"source=` + slice102RootToken + `/a,target=` + slice102RootToken + `/b`,
	} {
		if got := slice102MountText(in, root, workspace); got != want {
			t.Errorf("slice102MountText(%q) = %q, want %q", in, got, want)
		}
	}
}
