package domain_test

import (
	"reflect"
	"testing"

	"github.com/donvargax/itos-container/internal/engine/manifest/domain"
	"github.com/donvargax/itos-container/internal/engine/manifest/port"
	"github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
)

func str(text string) port.Value { return port.Value{Kind: port.String, Text: text} }
func obj(fields map[string]port.Value) port.Value {
	return port.Value{Kind: port.Object, Fields: fields}
}
func arr(values ...port.Value) port.Value { return port.Value{Kind: port.Array, Elements: values} }

func inspect(fields map[string]port.Value) (port.Result, *porttest.Files, *porttest.Parser, *porttest.References) {
	files := &porttest.Files{Data: map[string][]byte{"config/worker.json": []byte("unmodified")}, Directories: map[string]bool{"src/nested": true}}
	parser := &porttest.Parser{Value: obj(fields)}
	refs := &porttest.References{Images: map[string]bool{"literal-image": true}}
	return domain.Inspect("config/worker.json", files, parser, refs), files, parser, refs
}

func TestDefaultAndExplicitSettings(t *testing.T) {
	got, files, parser, refs := inspect(map[string]port.Value{"image": str("literal-image")})
	want := &port.Settings{Image: "literal-image", WorkspaceFolder: "/workspace", ContainerEnv: map[string]string{}, Configuration: obj(map[string]port.Value{"image": str("literal-image")})}
	if !reflect.DeepEqual(got.Effective, want) || len(got.Issues) != 0 || got.Path != "config/worker.json" || got.Image != "literal-image" {
		t.Fatalf("defaults: %#v", got)
	}
	if !reflect.DeepEqual(files.Reads, []string{"config/worker.json"}) || len(files.DirectoryReads) != 0 || !reflect.DeepEqual(parser.Calls, []porttest.ParseCall{{Data: "unmodified"}}) || !reflect.DeepEqual(refs.Calls, []string{"literal-image"}) {
		t.Fatal(files, parser, refs)
	}
	if got.Metadata.Checked || got.Metadata.Present != nil || len(got.Metadata.Unused) != 0 {
		t.Fatal("file validation claimed metadata inspection")
	}
	name := "display"
	file := map[string]port.Value{
		"image": str("literal-image"), "name": str(name), "workspaceFolder": str("/workspace/src/nested"),
		"containerEnv": obj(map[string]port.Value{"APP_2": str("$HOST $(literal) `literal`\n"), "_lower": str("")}),
	}
	got, files, _, _ = inspect(file)
	want = &port.Settings{Name: &name, Image: "literal-image", WorkspaceFolder: "/workspace/src/nested", ContainerEnv: map[string]string{"APP_2": "$HOST $(literal) `literal`\n", "_lower": ""}, Configuration: obj(file)}
	if !reflect.DeepEqual(got.Effective, want) || !reflect.DeepEqual(files.DirectoryReads, []string{"src/nested"}) {
		t.Fatalf("explicit: %#v, %v", got, files.DirectoryReads)
	}
}

func TestExplicitWorkspaceRoot(t *testing.T) {
	got, files, _, _ := inspect(map[string]port.Value{
		"image": str("literal-image"), "workspaceFolder": str("/workspace"),
	})
	want := &port.Settings{Image: "literal-image", WorkspaceFolder: "/workspace", ContainerEnv: map[string]string{}, Configuration: obj(map[string]port.Value{"image": str("literal-image"), "workspaceFolder": str("/workspace")})}
	if !reflect.DeepEqual(got.Effective, want) || len(got.Issues) != 0 {
		t.Fatalf("explicit workspace root: %#v", got)
	}
	if len(files.DirectoryReads) != 0 {
		t.Fatalf("workspace root queried a checkout subdirectory: %v", files.DirectoryReads)
	}
}

func TestWorkspaceSyntaxRefusedBeforeDirectoryLookup(t *testing.T) {
	for _, tc := range []struct {
		name, folder string
	}{
		{"missing prefix", "src/nested"},
		{"backslash", "/workspace/src\\nested"},
		{"NUL", "/workspace/src\x00nested"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := &porttest.Files{
				Data: map[string][]byte{"worker.json": []byte("unmodified")},
				// Existing directories must not make invalid workspace syntax valid.
				Directories: map[string]bool{"src/nested": true, "src\\nested": true},
			}
			parser := &porttest.Parser{Value: obj(map[string]port.Value{
				"image": str("literal-image"), "workspaceFolder": str(tc.folder),
			})}
			refs := &porttest.References{Images: map[string]bool{"literal-image": true}}
			got := domain.Inspect("worker.json", files, parser, refs)
			want := []port.Issue{{Kind: port.Workspace, Path: []string{"workspaceFolder"}}}
			if got.Effective != nil || !reflect.DeepEqual(got.Issues, want) {
				t.Fatalf("invalid workspace %q: got %#v; want %v", tc.folder, got, want)
			}
			if len(files.DirectoryReads) != 0 {
				t.Fatalf("invalid workspace reached directory lookup: %q", files.DirectoryReads)
			}
		})
	}
}

func TestEnvironmentNameBoundaries(t *testing.T) {
	for _, name := range []string{"A", "Z", "a", "z", "_", "APP0", "APP9", "APP9_MODE"} {
		t.Run(name, func(t *testing.T) {
			got, _, _, _ := inspect(map[string]port.Value{
				"image":        str("literal-image"),
				"containerEnv": obj(map[string]port.Value{name: str("literal")}),
			})
			if len(got.Issues) != 0 || got.Effective == nil {
				t.Fatalf("valid environment name %q rejected: %#v", name, got)
			}
			if want := (map[string]string{name: "literal"}); !reflect.DeepEqual(got.Effective.ContainerEnv, want) {
				t.Fatalf("environment = %v; want %v", got.Effective.ContainerEnv, want)
			}
		})
	}
	for _, name := range []string{"0APP", "9APP", "@APP", "[APP", "`APP", "{APP", "APP/", "APP:"} {
		t.Run(name, func(t *testing.T) {
			got, _, _, _ := inspect(map[string]port.Value{
				"image":        str("literal-image"),
				"containerEnv": obj(map[string]port.Value{name: str("literal")}),
			})
			want := []port.Issue{{Kind: port.InvalidValue, Path: []string{"containerEnv", name}}}
			if got.Effective != nil || !reflect.DeepEqual(got.Issues, want) {
				t.Fatalf("invalid environment name %q: got %#v; want %v", name, got, want)
			}
		})
	}
}

func TestRepresentationAndReadFailuresShortCircuit(t *testing.T) {
	for _, failure := range []port.Failure{port.Missing, port.Path} {
		files := &porttest.Files{Failures: map[string]port.Failure{"selected": failure}}
		parser, refs := &porttest.Parser{}, &porttest.References{}
		got := domain.Inspect("selected", files, parser, refs)
		if !reflect.DeepEqual(got.Issues, []port.Issue{{Kind: failure}}) || got.Effective != nil || len(parser.Calls) != 0 || len(refs.Calls) != 0 {
			t.Fatal(got, parser, refs)
		}
	}
	files := &porttest.Files{Data: map[string][]byte{"selected": []byte("raw")}}
	parser := &porttest.Parser{Issues: []port.Issue{{Kind: port.Duplicate, Path: []string{"x"}}}}
	refs := &porttest.References{}
	got := domain.Inspect("selected", files, parser, refs)
	if !reflect.DeepEqual(got.Issues, parser.Issues) || len(refs.Calls) != 0 {
		t.Fatal(got, refs)
	}
	parser.Issues = nil
	got = domain.Inspect("selected", files, parser, refs)
	if !reflect.DeepEqual(got.Issues, []port.Issue{{Kind: port.InvalidValue}}) || len(refs.Calls) != 0 {
		t.Fatal(got, refs)
	}
	got, _, _, _ = inspect(map[string]port.Value{})
	if !reflect.DeepEqual(got.Issues, []port.Issue{{Kind: port.Image, Path: []string{"image"}}}) {
		t.Fatal(got)
	}
}

func TestFieldRefusals(t *testing.T) {
	for _, tc := range []struct {
		key   string
		value port.Value
		kind  port.Failure
		path  string
	}{
		{"image", port.Value{}, port.Image, "/image"}, {"image", str("not-pinned"), port.Image, "/image"},
		{"name", str(""), port.InvalidValue, "/name"}, {"name", str("x\x7f"), port.InvalidValue, "/name"}, {"name", str("x\n"), port.InvalidValue, "/name"}, {"name", port.Value{}, port.InvalidValue, "/name"},
		{"workspaceFolder", port.Value{}, port.InvalidValue, "/workspaceFolder"}, {"workspaceFolder", str("relative"), port.Workspace, "/workspaceFolder"}, {"workspaceFolder", str("/workspace/a\\b"), port.Workspace, "/workspaceFolder"}, {"workspaceFolder", str("/workspace/a\x00b"), port.Workspace, "/workspaceFolder"}, {"workspaceFolder", str("/workspace/../a"), port.Workspace, "/workspaceFolder"}, {"workspaceFolder", str("/workspace/./a"), port.Workspace, "/workspaceFolder"}, {"workspaceFolder", str("/workspace/a/"), port.Workspace, "/workspaceFolder"}, {"workspaceFolder", str("/workspace/missing"), port.Workspace, "/workspaceFolder"},
		{"containerEnv", port.Value{}, port.InvalidValue, "/containerEnv"}, {"containerEnv", obj(map[string]port.Value{"MODE": {Kind: port.Boolean}}), port.InvalidValue, "/containerEnv/MODE"}, {"containerEnv", obj(map[string]port.Value{"MODE": str("x\x00")}), port.InvalidValue, "/containerEnv/MODE"}, {"containerEnv", obj(map[string]port.Value{"": str("x")}), port.InvalidValue, "/containerEnv/"}, {"containerEnv", obj(map[string]port.Value{"9MODE": str("x")}), port.InvalidValue, "/containerEnv/9MODE"}, {"containerEnv", obj(map[string]port.Value{"APP-MODE": str("x")}), port.InvalidValue, "/containerEnv/APP-MODE"}, {"containerEnv", obj(map[string]port.Value{"http_proxy": str("")}), port.Reserved, "/containerEnv/http_proxy"}, {"containerEnv", obj(map[string]port.Value{"OpEnAi_model": str("")}), port.Reserved, "/containerEnv/OpEnAi_model"},
		{"build", obj(map[string]port.Value{"dockerfile": str("Dockerfile")}), port.Unsupported, "/build"}, {"dockerFile", str("Dockerfile"), port.Unsupported, "/dockerFile"}, {"dockerComposeFile", str("compose.yaml"), port.Unsupported, "/dockerComposeFile"},
		{"image", obj(map[string]port.Value{"part": arr(str("${HOST}"))}), port.Interpolation, "/image/part/0"},
		{"containerEnv", str("${HOST}"), port.Interpolation, "/containerEnv"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			fields := map[string]port.Value{"image": str("literal-image"), tc.key: tc.value}
			got, _, _, _ := inspect(fields)
			if got.Effective != nil || len(got.Issues) != 1 || got.Issues[0].Kind != tc.kind || port.Pointer(got.Issues[0].Path) != tc.path {
				t.Fatalf("got %#v; want %v at %s", got, tc.kind, tc.path)
			}
		})
	}
}

func TestIndependentProblemsSurviveInterpolation(t *testing.T) {
	got, _, _, _ := inspect(map[string]port.Value{"image": str("literal-image"), "containerEnv": obj(map[string]port.Value{"APP": str("${HOST}"), "MODE": {}, "PATH": str("")}), "build": {}})
	want := []port.Issue{{Kind: port.Unsupported, Path: []string{"build"}}, {Kind: port.Interpolation, Path: []string{"containerEnv", "APP"}}, {Kind: port.InvalidValue, Path: []string{"containerEnv", "MODE"}}, {Kind: port.Reserved, Path: []string{"containerEnv", "PATH"}}}
	if !reflect.DeepEqual(got.Issues, want) || got.Effective != nil {
		t.Fatalf("%#v", got)
	}
}

func TestEveryKeyIsAcceptedAndTheSettingsHoldTheWholeFile(t *testing.T) {
	file := map[string]port.Value{
		"image":             str("literal-image"),
		"features":          obj(map[string]port.Value{"./local": obj(map[string]port.Value{"flag": {Kind: port.Boolean, Text: "true"}})}),
		"privileged":        {Kind: port.Boolean, Text: "true"},
		"runArgs":           arr(str("--init")),
		"mounts":            arr(str("type=volume,target=/v")),
		"capAdd":            arr(str("SYS_PTRACE")),
		"postCreateCommand": str("npm ci"),
		"initializeCommand": arr(str("echo"), str("host")),
		"remoteUser":        str("vscode"),
		"containerUser":     str("node"),
		"customizations":    obj(map[string]port.Value{"anyEditor": obj(map[string]port.Value{})}),
		"x-unknown":         {Kind: port.Number, Text: "1e3"},
	}
	got, _, _, _ := inspect(file)
	if len(got.Issues) != 0 || got.Effective == nil {
		t.Fatalf("a key was refused: %#v", got.Issues)
	}
	if !reflect.DeepEqual(got.Effective.Configuration, obj(file)) {
		t.Fatalf("the settings hold %#v, not the whole file", got.Effective.Configuration)
	}
	if got.Effective.Image != "literal-image" || len(got.Unused) != 0 {
		t.Fatalf("effective %#v, unused %v", got.Effective, got.Unused)
	}
}

func TestBuildKeysStayRefusedAtTheKey(t *testing.T) {
	for _, key := range []string{"build", "dockerFile", "dockerComposeFile"} {
		got, _, _, _ := inspect(map[string]port.Value{"image": str("literal-image"), key: str("x")})
		want := []port.Issue{{Kind: port.Unsupported, Path: []string{key}}}
		if got.Effective != nil || !reflect.DeepEqual(got.Issues, want) {
			t.Errorf("%s: %#v", key, got)
		}
	}
}
