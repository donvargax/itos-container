package domain

import (
	"reflect"
	"strings"
	"testing"
	"time"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	manifestfake "github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	policyfake "github.com/donvargax/itos-container/internal/engine/policy/port/porttest"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port/porttest"
)

func fixture() (Inspector, port.Input, *porttest.Engine, *porttest.Checkout) {
	s := porttest.HealthySession()
	image := s.Images[porttest.Reference]
	image.Label = manifest.Label{}
	s.Images[porttest.Reference] = image
	e := &porttest.Engine{Session: s}
	c := &porttest.Checkout{Identity: port.CheckoutIdentity{Root: "/checkout", Device: "1", Inode: "2", GitDevice: "1", GitInode: "3"}}
	i := Inspector{
		Checkout: c, Engine: e,
		Policy: &policyfake.Source{Value: policy.Value{Kind: policy.Object, Fields: map[string]policy.Value{
			"version": {Kind: policy.Number, Number: policy.Decimal{Coefficient: "1", Exponent: "0"}}, "manifest": {Kind: policy.String, Text: "worker.json"},
		}}},
		Files: &manifestfake.Files{Data: map[string][]byte{"worker.json": []byte("manifest data")}},
		Parser: &manifestfake.Parser{Value: manifest.Value{Kind: manifest.Object, Fields: map[string]manifest.Value{
			"image": {Kind: manifest.String, Text: porttest.Reference}, "containerUser": {Kind: manifest.String, Text: "1000"}, "remoteUser": {Kind: manifest.String, Text: "1000"},
		}}},
		References: &manifestfake.References{Images: map[string]bool{porttest.Reference: true}},
		Digests:    porttest.Digests{porttest.Reference: porttest.Reference},
	}
	return i, port.Input{OS: "linux", Architecture: "amd64", Root: "/checkout", Host: s.Address}, e, c
}

func TestInspectSnapshot(t *testing.T) {
	i, input, e, c := fixture()
	e.Session.DeadlineValue = time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	result := i.Inspect(input)
	if !result.Ready || len(result.Issues) != 0 || *result.Checkout != c.Identity || result.Engine.ID != "engine-A" || result.Engine.Architecture != "amd64" || result.Image.Reference != porttest.Reference || !result.Manifest.Metadata.Checked || *result.Manifest.Metadata.Present {
		t.Fatalf("snapshot = %#v", result)
	}
	if c.Opened || !e.Session.Closed || e.Budget != 5*time.Second || e.Selection != input.Host || e.Root != input.Root || e.Session.InfoReads != 2 || !reflect.DeepEqual(e.Session.ImageReads, []string{porttest.Reference}) {
		t.Fatalf("capability lifecycle = %#v, %#v, %#v", c, e, e.Session)
	}
	if result.EngineDeadline != e.Session.DeadlineValue {
		t.Fatalf("engine deadline = %v, want the session deadline %v", result.EngineDeadline, e.Session.DeadlineValue)
	}
}

func TestImageRefusalRetainsTheEngineInspectionDeadline(t *testing.T) {
	i, input, engine, _ := fixture()
	deadline := time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	engine.Session.DeadlineValue = deadline
	delete(engine.Session.Images, porttest.Reference)

	got := i.Inspect(input)
	if got.Engine == nil || got.Ready || len(got.Issues) != 1 || got.Issues[0].Kind != port.ImageMissing {
		t.Fatalf("expected a validated engine with a missing image, got %#v", got)
	}
	if got.EngineDeadline != deadline {
		t.Fatalf("engine deadline = %v, want %v for the follow-up inspection", got.EngineDeadline, deadline)
	}
}

func TestCredentialAdmissionWithoutAnObserverFailsBeforeEffects(t *testing.T) {
	i, input, engine, checkout := fixture()
	i.AllowVersion3 = true
	got := i.Inspect(input)
	if got.Ready || got.Credentials == nil || len(got.Credentials.Issues) != 1 || got.Credentials.Issues[0].Rule != "state.unavailable" || engine.Opens != 0 || checkout.Opened {
		t.Fatalf("missing observer admitted input: %#v", got)
	}
}

func TestRepoDigestsDoNotSelectWorkerReadiness(t *testing.T) {
	for _, tc := range []struct {
		name       string
		requested  string
		candidates []string
	}{
		{"normalized", "canonical", []string{"other", "normalized"}},
		{"different repository", "canonical", []string{"other"}},
		{"invalid observation", "canonical", []string{"invalid"}},
		{"invalid request", "", []string{"invalid"}},
		{"none", "canonical", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, input, engine, _ := fixture()
			i.Digests = porttest.Digests{porttest.Reference: tc.requested, "normalized": "canonical", "other": "different"}
			image := engine.Session.Images[porttest.Reference]
			image.RepoDigests = tc.candidates
			engine.Session.Images[porttest.Reference] = image
			result := i.Inspect(input)
			if !result.Ready || len(result.Issues) != 0 || result.Image.Reference != porttest.Reference || !reflect.DeepEqual(engine.Session.ImageReads, []string{porttest.Reference}) {
				t.Fatalf("RepoDigests refused the image or the original reference was lost: %#v", result)
			}
		})
	}
}

func TestPrerequisitesStopBeforeEngine(t *testing.T) {
	for _, name := range []string{"darwin", "windows", "riscv64", "root", "policy", "manifest"} {
		t.Run(name, func(t *testing.T) {
			i, input, e, c := fixture()
			want := port.None
			switch name {
			case "darwin", "windows":
				input.OS = name
				want = port.HostUnsupported
			case "riscv64":
				input.Architecture = name
				want = port.HostUnsupported
			case "root":
				c.Failure = port.CheckoutPath
				want = port.CheckoutPath
			case "policy":
				i.Policy.(*policyfake.Source).Issues = []policy.Issue{{Kind: policy.Missing}}
				want = port.None
			case "manifest":
				i.Files.(*manifestfake.Files).Data = nil
				want = port.None
			}
			input.Context = "remote"
			result := i.Inspect(input)
			if result.Ready || e.Opens != 0 || c.Opened {
				t.Fatalf("unsafe prerequisite: %#v, %#v, %#v", result, e, c)
			}
			if !reflect.DeepEqual(result.IgnoredSettings, []string{"DOCKER_CONTEXT"}) {
				t.Fatalf("prerequisite refusal lost the ignored settings: %#v", result.IgnoredSettings)
			}
			if want != port.None && (len(result.Issues) != 1 || result.Issues[0].Kind != want) {
				t.Fatalf("issues = %#v, want %v", result.Issues, want)
			}
			if want == port.HostUnsupported && result.Checkout != nil {
				t.Fatal("unsupported host acquired checkout identity")
			}
		})
	}
	i, input, _, _ := fixture()
	input.Architecture = "arm64"
	for _, issue := range i.Inspect(input).Issues {
		if issue.Kind == port.HostUnsupported {
			t.Fatalf("linux arm64 refused as a host: %#v", issue)
		}
	}
}

func TestDockerContextVariablesAreRecordedNotRead(t *testing.T) {
	for _, tc := range []struct {
		name  string
		set   func(*port.Input)
		names []string
	}{
		{"none", func(*port.Input) {}, nil},
		{"context", func(in *port.Input) { in.Context = "default" }, []string{"DOCKER_CONTEXT"}},
		{"tls", func(in *port.Input) { in.TLSVerify = "1" }, []string{"DOCKER_TLS_VERIFY"}},
		{"cert", func(in *port.Input) { in.CertPath = "/unused" }, []string{"DOCKER_CERT_PATH"}},
		{"api", func(in *port.Input) { in.APIVersion = "1.44" }, []string{"DOCKER_API_VERSION"}},
		{"all in fixed order", func(in *port.Input) {
			in.APIVersion, in.CertPath, in.TLSVerify, in.Context = "1.44", "/unused", "1", "remote"
		}, []string{"DOCKER_CONTEXT", "DOCKER_TLS_VERIFY", "DOCKER_CERT_PATH", "DOCKER_API_VERSION"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, input, e, _ := fixture()
			tc.set(&input)
			result := i.Inspect(input)
			if !result.Ready || e.Opens != 1 || !reflect.DeepEqual(result.IgnoredSettings, tc.names) {
				t.Fatalf("result = %#v, opens %d, want names %v", result, e.Opens, tc.names)
			}
		})
	}
}

func TestIgnoredSettingsAreRecordedBeforeAnyRefusal(t *testing.T) {
	i, input, e, c := fixture()
	input.Context = "remote"
	c.Failure = port.CheckoutPath
	result := i.Inspect(input)
	if result.Ready || e.Opens != 0 || !reflect.DeepEqual(result.IgnoredSettings, []string{"DOCKER_CONTEXT"}) {
		t.Fatalf("early refusal lost the report: %#v", result)
	}
	i, input, _, _ = fixture()
	i.AllowVersion3 = true
	input.Context = "remote"
	input.Root = strings.Repeat("a", 4096)
	result = i.Inspect(input)
	if len(result.Issues) != 1 || result.Issues[0].Kind != port.CheckoutRoot || !reflect.DeepEqual(result.IgnoredSettings, []string{"DOCKER_CONTEXT"}) {
		t.Fatalf("root refusal lost the report: %#v", result)
	}
}

func TestEngineAndImageFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		want   port.Failure
		change func(*porttest.Engine, *porttest.Checkout)
	}{
		{"open", port.EngineUnavailable, func(e *porttest.Engine, _ *porttest.Checkout) { e.Failure = port.EngineUnavailable }},
		{"version", port.EngineInspect, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.VersionFailure = port.EngineInspect }},
		{"api", port.EngineAPI, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.VersionData.Minimum = "1.57" }},
		{"info", port.EngineTimeout, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.InfoFailure = port.EngineTimeout }},
		{"identity", port.EngineIdentityMissing, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.InfoData.ID = " " }},
		{"platform", port.EnginePlatform, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.VersionData.OS = "windows" }},
		{"image", port.ImageMissing, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.Images = nil }},
		{"socket", port.EngineChanged, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.Changed = true }},
		{"daemon", port.EngineChanged, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.LaterInfo = &port.Info{ID: "engine-B"} }},
		{"recheck", port.EngineInspect, func(e *porttest.Engine, _ *porttest.Checkout) { e.Session.LaterInfoFailure = port.EngineInspect }},
		{"checkout", port.CheckoutChanged, func(_ *porttest.Engine, c *porttest.Checkout) { c.Changed = true }},
		{"layout", port.CheckoutLayout, func(_ *porttest.Engine, c *porttest.Checkout) { c.InspectFailure = port.CheckoutLayout }},
		{"hard link", port.CheckoutHardlink, func(_ *porttest.Engine, c *porttest.Checkout) {
			c.LinkCounts = map[string]uint64{".git/hooks/pre-commit": 2}
		}},
		{"unreadable subtree", port.CheckoutUnavailable, func(_ *porttest.Engine, c *porttest.Checkout) { c.Unreadable = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, input, e, c := fixture()
			tc.change(e, c)
			result := i.Inspect(input)
			if result.Ready || len(result.Issues) != 1 || result.Issues[0].Kind != tc.want {
				t.Fatalf("result = %#v, want %v", result, tc.want)
			}
			if c.Opened || (e.Opens != 0 && e.Failure == port.None && !e.Session.Closed) {
				t.Fatal("leaked inspection pin/session")
			}
			if (tc.want == port.CheckoutHardlink || tc.want == port.CheckoutUnavailable) && e.Opens != 0 {
				t.Fatal("unsafe file layout reached engine")
			}
		})
	}
}

func TestIndependentImageDefectsAndUnusableImage(t *testing.T) {
	for _, kind := range []string{"independent", "missing id", "invalid id", "missing config", "metadata"} {
		t.Run(kind, func(t *testing.T) {
			i, input, e, _ := fixture()
			image := e.Session.Images[porttest.Reference]
			switch kind {
			case "independent":
				image.RepoDigests = nil
				image.Architecture = "arm64"
				image.User = "root"
			case "missing id":
				image.ID = ""
			case "invalid id":
				image.ID = "sha256:" + strings.Repeat("z", 64)
			case "missing config":
				image.ConfigPresent = false
			case "metadata":
				image.Label = manifest.Label{Present: true, Text: "not-an-array"}
			}
			e.Session.Images[porttest.Reference] = image
			result := i.Inspect(input)
			if result.Ready {
				t.Fatal("unusable image accepted")
			}
			switch kind {
			case "independent":
				want := []port.Issue{{Kind: port.ImagePlatform, Subject: porttest.Reference}}
				if !reflect.DeepEqual(result.Issues, want) {
					t.Fatalf("issues = %#v", result.Issues)
				}
			case "metadata":
				if result.Manifest.Effective != nil || !result.Manifest.Metadata.Checked || result.Manifest.Issues[0].Kind != manifest.MetadataFailure {
					t.Fatal(result.Manifest)
				}
			default:
				if result.Issues[0].Kind != port.ImageInspect || result.Manifest.Metadata.Checked || result.Image != nil {
					t.Fatal(result)
				}
			}
		})
	}
}

func TestImageUserDoesNotSelectWorkerIdentity(t *testing.T) {
	for _, user := range []string{"", "root", "0:0", "2000:3000", "worker"} {
		inspector, input, engine, _ := fixture()
		image := engine.Session.Images[porttest.Reference]
		image.User = user
		engine.Session.Images[porttest.Reference] = image
		if result := inspector.Inspect(input); !result.Ready {
			t.Fatalf("image user %q affected readiness: %#v", user, result)
		}
	}
}

func TestAPIRangeIncludesNegotiatedVersion(t *testing.T) {
	valid := porttest.HealthySession().VersionData
	if !compatibleAPI(valid) {
		t.Fatal(valid)
	}
	for _, tc := range []struct{ field, value string }{
		{"minimum", "1.57"}, {"minimum", ""}, {"minimum", "9.98"}, {"maximum", "1.39"},
		{"used", "1.39"}, {"used", "1.57"}, {"used", "1.-1"}, {"used", "1.99999999999999999999999"},
		{"sdkmin", "1.57"}, {"sdkmax", "1.39"},
	} {
		v := valid
		switch tc.field {
		case "minimum":
			v.Minimum = tc.value
		case "maximum":
			v.Maximum = tc.value
		case "used":
			v.Negotiated = tc.value
		case "sdkmin":
			v.SDKMinimum = tc.value
		case "sdkmax":
			v.SDKMaximum = tc.value
		}
		if compatibleAPI(v) {
			t.Fatalf("accepted %#v", v)
		}
	}
}

func TestRecoveryEngineValidationRequiresCompatibleAPI(t *testing.T) {
	healthy := porttest.HealthySession()
	if failure := ValidateEngine(healthy.VersionData, healthy.InfoData); failure != port.None {
		t.Fatal("healthy recovery engine refused", failure)
	}
	tooNew, tooOld := healthy.VersionData, healthy.VersionData
	tooNew.Minimum = "1.57"
	tooOld.Negotiated = "1.39"
	for _, version := range []port.Version{{}, tooNew, tooOld} {
		if failure := ValidateEngine(version, healthy.InfoData); failure != port.EngineAPI {
			t.Fatalf("recovery API validation = %v, want %v", failure, port.EngineAPI)
		}
	}
	foreign := healthy.InfoData
	foreign.OS = "windows"
	if failure := ValidateEngine(healthy.VersionData, foreign); failure != port.EnginePlatform {
		t.Fatal("compatible API bypassed engine platform validation", failure)
	}
}

func TestEngineProductsAreReportedWithoutRefusingReadinessOrRecovery(t *testing.T) {
	for _, tc := range []struct{ product, operatingSystem, want string }{
		{"Docker Engine - Community", "Linux", "Docker Engine - Community"},
		{"Docker Engine - Enterprise", "Linux", "Docker Engine - Enterprise"},
		{"unknown engine", "Linux", "unknown engine"},
		{"  Custom Engine \t", "Linux", "Custom Engine"},
		{"", "Debian GNU/Linux 12", "unknown"},
		{" \t\n", "Linux", "unknown"},
		{"DOCKER DESKTOP", "Linux", "Docker Desktop"},
		{"RANCHER", "Linux", "Rancher Desktop"},
		{"Podman Engine", "Linux", "Podman"},
		{"Docker Engine - Community", "docker desktop", "Docker Desktop"},
		{"Docker Engine - Community", "RANCHER DESKTOP", "Rancher Desktop"},
		{"Docker Engine - Community", "PODMAN", "Podman"},
		{"Podman Engine", "Docker Desktop", "Docker Desktop"},
		{"Podman Engine", "Rancher Desktop", "Rancher Desktop"},
		{"docker", "desktop", "docker"},
	} {
		t.Run(tc.product+"/"+tc.operatingSystem, func(t *testing.T) {
			i, input, e, _ := fixture()
			e.Session.VersionData.Product = tc.product
			e.Session.InfoData.OperatingSystem = tc.operatingSystem
			got := i.Inspect(input)
			if !got.Ready || len(got.Issues) != 0 || got.Engine == nil || got.Engine.Product != tc.want {
				t.Fatalf("product %q on %q: inspection = %#v, engine = %#v, want product %q", tc.product, tc.operatingSystem, got, got.Engine, tc.want)
			}
			if failure := ValidateEngine(e.Session.VersionData, e.Session.InfoData); failure != port.None {
				t.Fatalf("product %q on %q refused recovery: %v", tc.product, tc.operatingSystem, failure)
			}
		})
	}
}

func TestLocalCheckpointRetainsPinAndCanRefuseEngine(t *testing.T) {
	for _, accept := range []bool{false, true} {
		inspector, input, engine, checkout := fixture()
		calls := 0
		result := inspector.InspectBeforeEngine(input, func(local port.Result) bool {
			calls++
			if !checkout.Opened || engine.Selection != "" || local.Checkout == nil || local.Engine != nil || local.Image != nil || local.Ready {
				t.Fatal("checkpoint was not local and pinned")
			}
			return accept
		})
		if calls != 1 || result.Ready != accept || checkout.Opened {
			t.Fatalf("checkpoint lifecycle: %d %#v", calls, result)
		}
		if !accept && (engine.Selection != "" || engine.Session.InfoReads != 0) {
			t.Fatal("refused checkpoint contacted engine")
		}
	}
}

type admittingObserver struct{}

func (admittingObserver) Boundary() port.CredentialResult { return port.CredentialResult{} }
func (admittingObserver) Inspect([]policy.Credential) port.CredentialResult {
	return port.CredentialResult{}
}

func codexFixture() (Inspector, port.Input, *porttest.Engine, *manifestfake.Files) {
	i, input, e, _ := fixture()
	i.Policy = &policyfake.Source{Value: policy.Value{Kind: policy.Object, Fields: map[string]policy.Value{
		"version": {Kind: policy.Number, Number: policy.Decimal{Coefficient: "1", Exponent: "0"}}, "manifest": {Kind: policy.String, Text: "worker.json"},
		"home": {Kind: policy.Object, Fields: map[string]policy.Value{"storage": {Kind: policy.String, Text: "volume"}, "harness": {Kind: policy.String, Text: "codex"}}},
	}}}
	files := i.Files.(*manifestfake.Files)
	return i, input, e, files
}

func TestInspectionAndApprovalReadACodexHarnessAndReserveItsName(t *testing.T) {
	i, input, _, _ := codexFixture()
	i.AllowVersion3 = true
	i.Sources = admittingObserver{}
	i.Parser = &manifestfake.Parser{Value: manifest.Value{Kind: manifest.Object, Fields: map[string]manifest.Value{
		"image": {Kind: manifest.String, Text: porttest.Reference}, "containerUser": {Kind: manifest.String, Text: "1000"}, "remoteUser": {Kind: manifest.String, Text: "1000"},
		"containerEnv": {Kind: manifest.Object, Fields: map[string]manifest.Value{"Codex_Home": {Kind: manifest.String, Text: "/x"}}},
	}}}
	got := i.Inspect(input)
	if got.Policy == nil || got.Policy.Policy == nil || got.Policy.Policy.Home.Harness != "codex" || len(got.Policy.Issues) != 0 {
		t.Fatalf("doctor did not read the harness: %#v", got.Policy)
	}
	if got.Ready || got.Manifest == nil || !reflect.DeepEqual(got.Manifest.Issues, []manifest.Issue{{Kind: manifest.Reserved, Path: []string{"containerEnv", "Codex_Home"}}}) {
		t.Fatalf("CODEX_HOME is not reserved: %#v", got.Manifest)
	}
}

func TestArchitecturesAreAcceptedWhenTheEngineAndImageAgree(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		version, info, image, host string
		wantEngine                 string
		wantIssue                  port.Failure
		wantImageIssue             bool
	}{
		{name: "amd64", version: "amd64", info: "x86_64", image: "amd64", host: "amd64", wantEngine: "amd64"},
		{name: "arm64 spelled aarch64", version: "arm64", info: "aarch64", image: "arm64", host: "arm64", wantEngine: "arm64"},
		{name: "arm64 spelled arm64", version: "arm64", info: "arm64", image: "arm64", host: "amd64", wantEngine: "arm64"},
		{name: "arm64 engine with an amd64 image", version: "arm64", info: "aarch64", image: "amd64", host: "amd64", wantEngine: "arm64", wantImageIssue: true},
		{name: "amd64 engine with an arm64 image", version: "amd64", info: "x86_64", image: "arm64", host: "amd64", wantEngine: "amd64", wantImageIssue: true},
		{name: "engine halves disagree", version: "arm64", info: "x86_64", image: "arm64", host: "amd64", wantIssue: port.EnginePlatform},
		{name: "unaccepted engine", version: "riscv64", info: "riscv64", image: "riscv64", host: "amd64", wantIssue: port.EnginePlatform},
		{name: "empty engine", version: "", info: "", image: "", host: "amd64", wantIssue: port.EnginePlatform},
		{name: "unaccepted image", version: "arm64", info: "aarch64", image: "riscv64", host: "arm64", wantEngine: "arm64", wantImageIssue: true},
		{name: "unaccepted host", version: "amd64", info: "x86_64", image: "amd64", host: "riscv64", wantIssue: port.HostUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, input, e, _ := fixture()
			e.Session.VersionData.Architecture, e.Session.InfoData.Architecture = tc.version, tc.info
			image := e.Session.Images[porttest.Reference]
			image.Architecture = tc.image
			e.Session.Images[porttest.Reference] = image
			input.Architecture = tc.host
			result := i.Inspect(input)
			switch {
			case tc.wantIssue != port.None:
				if result.Ready || len(result.Issues) != 1 || result.Issues[0].Kind != tc.wantIssue {
					t.Fatalf("result = %#v, want %v", result, tc.wantIssue)
				}
			case tc.wantImageIssue:
				if result.Ready || len(result.Issues) != 1 || result.Issues[0].Kind != port.ImagePlatform || result.Engine.Architecture != tc.wantEngine {
					t.Fatalf("result = %#v, want the image platform refused", result)
				}
			default:
				if !result.Ready || len(result.Issues) != 0 || result.Engine.Architecture != tc.wantEngine || result.Image.Architecture != tc.image {
					t.Fatalf("result = %#v, want ready on %s", result, tc.wantEngine)
				}
			}
		})
	}
}

func TestRecoveryEngineValidationAcceptsMatchingArchitectures(t *testing.T) {
	for _, tc := range []struct {
		version, info string
		want          port.Failure
	}{
		{"amd64", "x86_64", port.None},
		{"arm64", "aarch64", port.None},
		{"arm64", "arm64", port.None},
		{"arm64", "x86_64", port.EnginePlatform},
		{"riscv64", "riscv64", port.EnginePlatform},
	} {
		session := porttest.HealthySession()
		session.VersionData.Architecture, session.InfoData.Architecture = tc.version, tc.info
		if got := ValidateEngine(session.VersionData, session.InfoData); got != tc.want {
			t.Errorf("version %q, info %q: %v, want %v", tc.version, tc.info, got, tc.want)
		}
	}
}

func TestImageLookupByIDOnlyAfterNotFound(t *testing.T) {
	id := "sha256:" + strings.Repeat("a", 64)
	for _, tc := range []struct {
		name      string
		prepare   func(*porttest.Session)
		digests   porttest.Digests
		reads     []string
		issue     port.Failure
		ready     bool
		imageID   string
		reference string
	}{
		{"found by reference", func(*porttest.Session) {}, nil, []string{porttest.Reference}, port.None, true, "sha256:" + strings.Repeat("b", 64), porttest.Reference},
		{"found by ID", func(s *porttest.Session) {
			image := s.Images[porttest.Reference]
			image.RepoDigests = nil
			delete(s.Images, porttest.Reference)
			s.Images[id] = image
		}, nil, []string{porttest.Reference, id}, port.None, true, "sha256:" + strings.Repeat("b", 64), porttest.Reference},
		{"missing under both", func(s *porttest.Session) { delete(s.Images, porttest.Reference) }, nil, []string{porttest.Reference, id}, port.ImageMissing, false, "", ""},
		{"reference without a usable digest", func(s *porttest.Session) { delete(s.Images, porttest.Reference) }, porttest.Digests{}, []string{porttest.Reference}, port.ImageMissing, false, "", ""},
		{"digest that is no image ID", func(s *porttest.Session) { delete(s.Images, porttest.Reference) }, porttest.Digests{porttest.Reference: "worker@sha256:short"}, []string{porttest.Reference}, port.ImageMissing, false, "", ""},
		{"other failure of the reference", func(s *porttest.Session) { s.ImageFailure = port.ImageInspect }, nil, []string{porttest.Reference}, port.ImageInspect, false, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, input, engine, _ := fixture()
			tc.prepare(engine.Session)
			if tc.digests != nil {
				i.Digests = tc.digests
			}
			result := i.Inspect(input)
			if result.Ready != tc.ready || !reflect.DeepEqual(engine.Session.ImageReads, tc.reads) {
				t.Fatalf("ready %v, reads %v: %#v", result.Ready, engine.Session.ImageReads, result)
			}
			if tc.issue != port.None && !reflect.DeepEqual(result.Issues, []port.Issue{{Kind: tc.issue, Subject: porttest.Reference}}) {
				t.Fatalf("issues = %#v", result.Issues)
			}
			if tc.ready && (result.Image.Reference != tc.reference || result.Image.ID != tc.imageID) {
				t.Fatalf("image = %#v", result.Image)
			}
		})
	}
}

func TestSecondImageLookupFailureKeepsItsClassification(t *testing.T) {
	i, input, engine, _ := fixture()
	delete(engine.Session.Images, porttest.Reference)
	first := true
	// The fake answers the first read from its map; fail only the second.
	engine.Session.AfterImage = func() {
		if first {
			first = false
			engine.Session.ImageFailure = port.EngineTimeout
		}
	}
	result := i.Inspect(input)
	if result.Ready || len(result.Issues) == 0 || result.Issues[0].Kind != port.EngineTimeout || !reflect.DeepEqual(engine.Session.ImageReads, []string{porttest.Reference, "sha256:" + strings.Repeat("a", 64)}) {
		t.Fatalf("second lookup failure = %#v reads %v", result.Issues, engine.Session.ImageReads)
	}
}

// A checkout root of 4095 bytes is the longest the kernel names, and reaches the checkout pin; one
// byte more is refused before any pin.
func TestACheckoutRootOf4095BytesReachesThePinAnd4096IsRefused(t *testing.T) {
	for _, tc := range []struct {
		length  int
		refused bool
	}{{4095, false}, {4096, true}} {
		i, input, _, checkout := fixture()
		i.AllowVersion3 = true
		input.Root = "/" + strings.Repeat("r", tc.length-1)
		got := i.Inspect(input)
		refused := len(got.Issues) == 1 && got.Issues[0].Kind == port.CheckoutRoot
		if refused != tc.refused {
			t.Errorf("root of %d bytes: refused %v, want %v: %#v", tc.length, refused, tc.refused, got.Issues)
		}
		if tc.refused && checkout.Opened {
			t.Errorf("root of %d bytes reached the checkout", tc.length)
		}
	}
}
